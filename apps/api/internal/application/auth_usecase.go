package application

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/switch247/ticket-sales-and-event-booking-system/api/internal/domain"
	"github.com/switch247/ticket-sales-and-event-booking-system/api/internal/worker"
	"github.com/switch247/ticket-sales-and-event-booking-system/api/pkg/crypto"
)

// TokenGenerator issues signed access tokens for authenticated sessions.
type TokenGenerator interface {
	Generate(userID uuid.UUID, email string, role domain.Role, ttl time.Duration) (tokenString string, jti string, err error)
}

// AuthUseCase defines the business interface for identity, sessions, and recovery.
type AuthUseCase interface {
	Signup(ctx context.Context, in SignupInput) (*AuthResult, error)
	Login(ctx context.Context, in LoginInput) (*AuthResult, error)
	Logout(ctx context.Context, sessionID uuid.UUID) error
	Refresh(ctx context.Context, rawRefreshToken string, userAgent, ipAddress string) (*AuthResult, error)
	ForgotPassword(ctx context.Context, email string) error
	ResetPassword(ctx context.Context, in ResetPasswordInput) error
	Me(ctx context.Context, userID uuid.UUID) (*domain.User, error)
	UpdateMe(ctx context.Context, userID uuid.UUID, in UpdateMeInput) (*domain.User, error)
	ChangePassword(ctx context.Context, in ChangePasswordInput) error
	DeleteAccount(ctx context.Context, userID uuid.UUID) error
}

type authUseCase struct {
	userRepo      domain.UserRepository
	organizerRepo domain.OrganizerRepository
	sessionRepo   domain.SessionRepository
	prtRepo       domain.PasswordResetTokenRepository
	jwtManager    TokenGenerator
	worker        worker.EmailDispatcher
	accessTTL     time.Duration
	refreshTTL    time.Duration
}

// NewAuthUseCase instantiates a concrete AuthUseCase implementation.
func NewAuthUseCase(
	userRepo domain.UserRepository,
	organizerRepo domain.OrganizerRepository,
	sessionRepo domain.SessionRepository,
	prtRepo domain.PasswordResetTokenRepository,
	jwtManager TokenGenerator,
	worker worker.EmailDispatcher,
	accessTTL time.Duration,
	refreshTTL time.Duration,
) AuthUseCase {
	if accessTTL <= 0 {
		accessTTL = 15 * time.Minute
	}
	if refreshTTL <= 0 {
		refreshTTL = 7 * 24 * time.Hour
	}
	return &authUseCase{
		userRepo:      userRepo,
		organizerRepo: organizerRepo,
		sessionRepo:   sessionRepo,
		prtRepo:       prtRepo,
		jwtManager:    jwtManager,
		worker:        worker,
		accessTTL:     accessTTL,
		refreshTTL:    refreshTTL,
	}
}

func (a *authUseCase) Signup(ctx context.Context, in SignupInput) (*AuthResult, error) {
	name := strings.TrimSpace(in.Name)
	email := strings.ToLower(strings.TrimSpace(in.Email))

	if in.Role == "" {
		in.Role = domain.RoleAttendee
	}
	// Public self-registration is limited to attendees and organizers.
	// Staff (POS/scanner) and administrators are created by their organizer/admin.
	if in.Role != domain.RoleAttendee && in.Role != domain.RoleOrganizer {
		return nil, domain.NewBadRequest("invalid self-registration role")
	}

	// Check for active existing user with same email
	existing, err := a.userRepo.FindByEmail(ctx, email)
	if err == nil && existing != nil && !existing.IsDeleted() {
		return nil, domain.NewConflict("email", "email is already registered")
	}

	// Hash password with bcrypt cost 12
	hashedPassword, err := crypto.HashPassword(in.Password)
	if err != nil {
		return nil, fmt.Errorf("failed to hash password: %w", err)
	}

	user := &domain.User{
		Name:         name,
		Email:        email,
		PasswordHash: hashedPassword,
		Role:         in.Role,
		Status:       domain.UserStatusActive,
	}

	if err := a.userRepo.Create(ctx, user); err != nil {
		return nil, fmt.Errorf("failed to create user: %w", err)
	}

	// Organizers need a business profile in the pending approval queue before
	// they can publish events. If profile creation fails, roll the new identity
	// back so the email address is not left in an unusable state.
	if user.Role == domain.RoleOrganizer {
		businessName := strings.TrimSpace(in.BusinessName)
		if businessName == "" {
			businessName = name
		}
		profile := &domain.OrganizerProfile{
			UserID:             user.ID,
			BusinessName:       businessName,
			BusinessPhone:      in.BusinessPhone,
			TaxID:              in.TaxID,
			Description:        in.Description,
			VerificationDocURL: in.VerificationDocURL,
			ApprovalStatus:     domain.OrganizerPending,
		}
		if err := a.organizerRepo.Create(ctx, profile); err != nil {
			_ = a.userRepo.AnonymizeAndDelete(ctx, user.ID, fmt.Sprintf("failed_signup_%s@anonymized.local", user.ID.String()))
			return nil, fmt.Errorf("failed to create organizer profile: %w", err)
		}
	}

	// Issue tokens and session
	res, err := a.issueTokens(ctx, user, in.UserAgent, in.IPAddress)
	if err != nil {
		return nil, err
	}

	// Dispatch asynchronous welcome notification
	_ = a.worker.DispatchWelcomeEmail(ctx, user.Email, user.Name)

	return res, nil
}

func (a *authUseCase) Login(ctx context.Context, in LoginInput) (*AuthResult, error) {
	email := strings.ToLower(strings.TrimSpace(in.Email))

	user, err := a.userRepo.FindByEmail(ctx, email)
	if err != nil {
		// Anti-enumeration: return identical unauthorized error for non-existent users
		return nil, domain.NewUnauthorized("invalid email or password")
	}
	if !user.CanAuthenticate() {
		return nil, domain.NewUnauthorized("invalid email or password")
	}

	if err := crypto.ComparePassword(user.PasswordHash, in.Password); err != nil {
		return nil, domain.NewUnauthorized("invalid email or password")
	}

	now := time.Now().UTC()
	user.LastLoginAt = &now
	if err := a.userRepo.Update(ctx, user); err != nil {
		return nil, fmt.Errorf("failed to record login time: %w", err)
	}

	return a.issueTokens(ctx, user, in.UserAgent, in.IPAddress)
}

func (a *authUseCase) Logout(ctx context.Context, sessionID uuid.UUID) error {
	return a.sessionRepo.DeleteByID(ctx, sessionID)
}

func (a *authUseCase) Refresh(ctx context.Context, rawRefreshToken string, userAgent, ipAddress string) (*AuthResult, error) {
	tokenHash := crypto.HashToken(rawRefreshToken)

	session, err := a.sessionRepo.FindByTokenHash(ctx, tokenHash)
	if err != nil {
		return nil, domain.NewUnauthorized("invalid or expired refresh token")
	}

	if session.IsExpired() {
		_ = a.sessionRepo.DeleteByID(ctx, session.ID)
		return nil, domain.NewUnauthorized("refresh token has expired")
	}

	user, err := a.userRepo.FindByID(ctx, session.UserID)
	if err != nil || !user.CanAuthenticate() {
		return nil, domain.NewUnauthorized("associated user account not found or inactive")
	}

	// Token rotation: delete old session and issue new pair
	_ = a.sessionRepo.DeleteByID(ctx, session.ID)

	return a.issueTokens(ctx, user, userAgent, ipAddress)
}

func (a *authUseCase) ForgotPassword(ctx context.Context, email string) error {
	cleanEmail := strings.ToLower(strings.TrimSpace(email))

	user, err := a.userRepo.FindByEmail(ctx, cleanEmail)
	if err != nil || user.IsDeleted() {
		// Anti-user enumeration: return success even if user not found
		return nil
	}

	rawToken, err := crypto.GenerateRandomToken(32)
	if err != nil {
		return fmt.Errorf("failed to generate reset token: %w", err)
	}

	tokenHash := crypto.HashToken(rawToken)
	resetToken := &domain.PasswordResetToken{
		UserID:    user.ID,
		TokenHash: tokenHash,
		ExpiresAt: time.Now().UTC().Add(1 * time.Hour),
	}

	if err := a.prtRepo.Create(ctx, resetToken); err != nil {
		return fmt.Errorf("failed to save password reset token: %w", err)
	}

	_ = a.worker.DispatchPasswordResetEmail(ctx, user.Email, rawToken)
	return nil
}

func (a *authUseCase) ResetPassword(ctx context.Context, in ResetPasswordInput) error {
	tokenHash := crypto.HashToken(in.Token)

	resetToken, err := a.prtRepo.FindByTokenHash(ctx, tokenHash)
	if err != nil {
		return domain.NewBadRequest("invalid or expired password reset token")
	}

	if resetToken.IsExpired() || resetToken.IsUsed() {
		return domain.NewBadRequest("password reset token is expired or has already been used")
	}

	user, err := a.userRepo.FindByID(ctx, resetToken.UserID)
	if err != nil || user.IsDeleted() {
		return domain.NewBadRequest("user associated with token no longer exists")
	}

	newHash, err := crypto.HashPassword(in.NewPassword)
	if err != nil {
		return fmt.Errorf("failed to hash new password: %w", err)
	}

	user.PasswordHash = newHash
	if err := a.userRepo.Update(ctx, user); err != nil {
		return fmt.Errorf("failed to update user password: %w", err)
	}

	if err := a.prtRepo.MarkAsUsed(ctx, resetToken.ID); err != nil {
		return fmt.Errorf("failed to mark reset token as used: %w", err)
	}

	// Invalidate all active user sessions upon password reset
	_ = a.sessionRepo.DeleteByUserID(ctx, user.ID)

	return nil
}

func (a *authUseCase) Me(ctx context.Context, userID uuid.UUID) (*domain.User, error) {
	return a.userRepo.FindByID(ctx, userID)
}

func (a *authUseCase) UpdateMe(ctx context.Context, userID uuid.UUID, in UpdateMeInput) (*domain.User, error) {
	user, err := a.userRepo.FindByID(ctx, userID)
	if err != nil {
		return nil, err
	}

	if strings.TrimSpace(in.Name) != "" {
		user.Name = strings.TrimSpace(in.Name)
	}
	if in.Phone != nil {
		user.Phone = in.Phone
	}
	if in.PreferredLocale != nil && (*in.PreferredLocale == "en" || *in.PreferredLocale == "am") {
		user.PreferredLocale = *in.PreferredLocale
	}
	if err := a.userRepo.Update(ctx, user); err != nil {
		return nil, err
	}

	return user, nil
}

func (a *authUseCase) ChangePassword(ctx context.Context, in ChangePasswordInput) error {
	user, err := a.userRepo.FindByID(ctx, in.UserID)
	if err != nil {
		return err
	}

	if err := crypto.ComparePassword(user.PasswordHash, in.CurrentPassword); err != nil {
		return domain.NewBadRequest("current password does not match")
	}

	newHash, err := crypto.HashPassword(in.NewPassword)
	if err != nil {
		return fmt.Errorf("failed to hash new password: %w", err)
	}

	user.PasswordHash = newHash
	if err := a.userRepo.Update(ctx, user); err != nil {
		return fmt.Errorf("failed to update password: %w", err)
	}

	// Revoke sessions on password change
	_ = a.sessionRepo.DeleteByUserID(ctx, user.ID)

	return nil
}

func (a *authUseCase) DeleteAccount(ctx context.Context, userID uuid.UUID) error {
	user, err := a.userRepo.FindByID(ctx, userID)
	if err != nil {
		return err
	}
	if user.Role != domain.RoleAttendee {
		return domain.NewForbidden("only attendee accounts may be self-deleted")
	}

	anonEmail := fmt.Sprintf("deleted_%s@anonymized.local", userID.String())

	if err := a.userRepo.AnonymizeAndDelete(ctx, userID, anonEmail); err != nil {
		return err
	}

	_ = a.sessionRepo.DeleteByUserID(ctx, userID)
	return nil
}

func (a *authUseCase) issueTokens(ctx context.Context, user *domain.User, userAgent, ipAddress string) (*AuthResult, error) {
	accessToken, _, err := a.jwtManager.Generate(user.ID, user.Email, user.Role, a.accessTTL)
	if err != nil {
		return nil, fmt.Errorf("failed to generate access token: %w", err)
	}

	rawRefreshToken, err := crypto.GenerateRandomToken(32)
	if err != nil {
		return nil, fmt.Errorf("failed to generate refresh token: %w", err)
	}

	session := &domain.Session{
		UserID:    user.ID,
		TokenHash: crypto.HashToken(rawRefreshToken),
		UserAgent: userAgent,
		IPAddress: ipAddress,
		ExpiresAt: time.Now().UTC().Add(a.refreshTTL),
	}

	if err := a.sessionRepo.Create(ctx, session); err != nil {
		return nil, fmt.Errorf("failed to store session: %w", err)
	}

	return &AuthResult{
		User:            user,
		AccessToken:     accessToken,
		AccessExpiresIn: int(a.accessTTL.Seconds()),
		RefreshToken:    rawRefreshToken,
		SessionID:       session.ID,
	}, nil
}
