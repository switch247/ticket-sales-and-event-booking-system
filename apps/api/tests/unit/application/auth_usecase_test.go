package application_test

import (
	"context"
	"testing"
	"time"

	"github.com/switch247/ticket-sales-and-event-booking-system/api/internal/application"
	"github.com/switch247/ticket-sales-and-event-booking-system/api/internal/domain"
	"github.com/switch247/ticket-sales-and-event-booking-system/api/pkg/crypto"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func setupAuthUseCase() (
	application.AuthUseCase,
	*MockUserRepository,
	*MockSessionRepository,
	*MockPasswordResetTokenRepository,
	*MockJWTManager,
	*MockEmailDispatcher,
) {
	uc, userRepo, sessRepo, prtRepo, jwtMgr, dispatcher, _ := setupAuthUseCaseWithOrganizer()
	return uc, userRepo, sessRepo, prtRepo, jwtMgr, dispatcher
}

func setupAuthUseCaseWithOrganizer() (
	application.AuthUseCase,
	*MockUserRepository,
	*MockSessionRepository,
	*MockPasswordResetTokenRepository,
	*MockJWTManager,
	*MockEmailDispatcher,
	*MockOrganizerRepository,
) {
	userRepo := new(MockUserRepository)
	organizerRepo := new(MockOrganizerRepository)
	sessRepo := new(MockSessionRepository)
	prtRepo := new(MockPasswordResetTokenRepository)
	jwtMgr := new(MockJWTManager)
	dispatcher := new(MockEmailDispatcher)

	uc := application.NewAuthUseCase(
		userRepo,
		organizerRepo,
		sessRepo,
		prtRepo,
		jwtMgr,
		dispatcher,
		15*time.Minute,
		7*24*time.Hour,
	)

	return uc, userRepo, sessRepo, prtRepo, jwtMgr, dispatcher, organizerRepo
}

func TestAuthUseCase_Signup(t *testing.T) {
	ctx := context.Background()

	t.Run("success", func(t *testing.T) {
		uc, userRepo, sessRepo, _, jwtMgr, dispatcher := setupAuthUseCase()

		input := application.SignupInput{
			Name:      "Alice",
			Email:     "Alice@Example.com",
			Password:  "password123",
			Role:      domain.RoleAttendee,
			UserAgent: "TestAgent",
			IPAddress: "127.0.0.1",
		}

		userRepo.On("FindByEmail", ctx, "alice@example.com").Return(nil, domain.ErrNotFound)
		userRepo.On("Create", ctx, mock.MatchedBy(func(u *domain.User) bool {
			return u.Email == "alice@example.com" && u.Name == "Alice" && u.Role == domain.RoleAttendee
		})).Return(nil)

		jwtMgr.On("Generate", mock.Anything, "alice@example.com", domain.RoleAttendee, 15*time.Minute).
			Return("mock_access_token", "jti_123", nil)

		sessRepo.On("Create", ctx, mock.MatchedBy(func(s *domain.Session) bool {
			return s.UserAgent == "TestAgent" && s.IPAddress == "127.0.0.1"
		})).Return(nil)

		dispatcher.On("DispatchWelcomeEmail", ctx, "alice@example.com", "Alice").Return(nil)

		res, err := uc.Signup(ctx, input)
		require.NoError(t, err)
		assert.Equal(t, "alice@example.com", res.User.Email)
		assert.Equal(t, "mock_access_token", res.AccessToken)
		assert.NotEmpty(t, res.RefreshToken)

		userRepo.AssertExpectations(t)
		sessRepo.AssertExpectations(t)
		jwtMgr.AssertExpectations(t)
	})

	t.Run("organizer_creates_pending_profile", func(t *testing.T) {
		uc, userRepo, sessRepo, _, jwtMgr, dispatcher, organizerRepo := setupAuthUseCaseWithOrganizer()

		userID := uuid.New()
		userRepo.On("FindByEmail", ctx, "owner@example.com").Return(nil, domain.ErrNotFound)
		userRepo.On("Create", ctx, mock.Anything).
			Run(func(args mock.Arguments) {
				args.Get(1).(*domain.User).ID = userID
			}).Return(nil)
		organizerRepo.On("Create", ctx, mock.MatchedBy(func(p *domain.OrganizerProfile) bool {
			return p.UserID == userID &&
				p.BusinessName == "Owner Events" &&
				p.ApprovalStatus == domain.OrganizerPending
		})).Return(nil)

		jwtMgr.On("Generate", userID, "owner@example.com", domain.RoleOrganizer, 15*time.Minute).
			Return("owner_token", "jti_owner", nil)
		sessRepo.On("Create", ctx, mock.Anything).Return(nil)
		dispatcher.On("DispatchWelcomeEmail", ctx, "owner@example.com", "Owner").Return(nil)

		res, err := uc.Signup(ctx, application.SignupInput{
			Name:         "Owner",
			Email:        "owner@example.com",
			Password:     "password123",
			Role:         domain.RoleOrganizer,
			BusinessName: "Owner Events",
		})

		require.NoError(t, err)
		assert.Equal(t, userID, res.User.ID)
		organizerRepo.AssertExpectations(t)
	})

	t.Run("organizer_profile_failure_rolls_back_identity", func(t *testing.T) {
		uc, userRepo, _, _, _, _, organizerRepo := setupAuthUseCaseWithOrganizer()

		userID := uuid.New()
		userRepo.On("FindByEmail", ctx, "owner2@example.com").Return(nil, domain.ErrNotFound)
		userRepo.On("Create", ctx, mock.Anything).
			Run(func(args mock.Arguments) {
				args.Get(1).(*domain.User).ID = userID
			}).Return(nil)
		organizerRepo.On("Create", ctx, mock.Anything).Return(domain.ErrInternal)
		userRepo.On("AnonymizeAndDelete", ctx, userID, mock.Anything).Return(nil)

		_, err := uc.Signup(ctx, application.SignupInput{
			Name:     "Owner Two",
			Email:    "owner2@example.com",
			Password: "password123",
			Role:     domain.RoleOrganizer,
		})

		require.Error(t, err)
		userRepo.AssertCalled(t, "AnonymizeAndDelete", ctx, userID, mock.Anything)
	})

	t.Run("duplicate_email_conflict", func(t *testing.T) {
		uc, userRepo, _, _, _, _ := setupAuthUseCase()

		existingUser := &domain.User{
			ID:    uuid.New(),
			Email: "alice@example.com",
		}

		userRepo.On("FindByEmail", ctx, "alice@example.com").Return(existingUser, nil)

		res, err := uc.Signup(ctx, application.SignupInput{
			Email:    "alice@example.com",
			Password: "pass",
		})

		assert.Error(t, err)
		assert.Nil(t, res)
		assert.ErrorIs(t, err, domain.ErrConflict)
	})

	t.Run("invalid_role", func(t *testing.T) {
		uc, _, _, _, _, _ := setupAuthUseCase()

		res, err := uc.Signup(ctx, application.SignupInput{
			Email:    "invalid@example.com",
			Password: "pass",
			Role:     domain.Role("superuser"),
		})

		assert.Error(t, err)
		assert.Nil(t, res)
		assert.ErrorIs(t, err, domain.ErrValidation)
	})
}

func TestAuthUseCase_Login(t *testing.T) {
	ctx := context.Background()

	t.Run("success", func(t *testing.T) {
		uc, userRepo, sessRepo, _, jwtMgr, _ := setupAuthUseCase()

		hash, _ := crypto.HashPassword("secret123")
		user := &domain.User{
			ID:           uuid.New(),
			Email:        "bob@example.com",
			PasswordHash: hash,
			Role:         domain.RoleOrganizer,
			Status:       domain.UserStatusActive,
		}

		userRepo.On("FindByEmail", ctx, "bob@example.com").Return(user, nil)
		userRepo.On("Update", ctx, mock.Anything).Return(nil)
		jwtMgr.On("Generate", user.ID, "bob@example.com", domain.RoleOrganizer, 15*time.Minute).
			Return("token_abc", "jti_456", nil)
		sessRepo.On("Create", ctx, mock.Anything).Return(nil)

		res, err := uc.Login(ctx, application.LoginInput{
			Email:    "BOB@EXAMPLE.COM",
			Password: "secret123",
		})

		require.NoError(t, err)
		assert.Equal(t, "token_abc", res.AccessToken)
		assert.Equal(t, user.ID, res.User.ID)
	})

	t.Run("anti_enumeration_unknown_user", func(t *testing.T) {
		uc, userRepo, _, _, _, _ := setupAuthUseCase()

		userRepo.On("FindByEmail", ctx, "nobody@example.com").Return(nil, domain.ErrNotFound)

		res, err := uc.Login(ctx, application.LoginInput{
			Email:    "nobody@example.com",
			Password: "any",
		})

		assert.Error(t, err)
		assert.Nil(t, res)
		assert.ErrorIs(t, err, domain.ErrUnauthorized)
		assert.Contains(t, err.Error(), "invalid email or password")
	})

	t.Run("anti_enumeration_wrong_password", func(t *testing.T) {
		uc, userRepo, _, _, _, _ := setupAuthUseCase()

		hash, _ := crypto.HashPassword("correct_password")
		user := &domain.User{
			ID:           uuid.New(),
			Email:        "bob@example.com",
			PasswordHash: hash,
		}

		userRepo.On("FindByEmail", ctx, "bob@example.com").Return(user, nil)

		res, err := uc.Login(ctx, application.LoginInput{
			Email:    "bob@example.com",
			Password: "wrong_password",
		})

		assert.Error(t, err)
		assert.Nil(t, res)
		assert.ErrorIs(t, err, domain.ErrUnauthorized)
		assert.Contains(t, err.Error(), "invalid email or password")
	})
}

func TestAuthUseCase_Refresh_And_Rotation(t *testing.T) {
	ctx := context.Background()

	t.Run("successful_rotation", func(t *testing.T) {
		uc, userRepo, sessRepo, _, jwtMgr, _ := setupAuthUseCase()

		rawToken := "old_refresh_token"
		tokenHash := crypto.HashToken(rawToken)
		userID := uuid.New()
		sessID := uuid.New()

		session := &domain.Session{
			ID:        sessID,
			UserID:    userID,
			TokenHash: tokenHash,
			ExpiresAt: time.Now().UTC().Add(24 * time.Hour),
		}

		user := &domain.User{
			ID:     userID,
			Email:  "active@example.com",
			Role:   domain.RoleAttendee,
			Status: domain.UserStatusActive,
		}

		sessRepo.On("FindByTokenHash", ctx, tokenHash).Return(session, nil)
		userRepo.On("FindByID", ctx, userID).Return(user, nil)
		sessRepo.On("DeleteByID", ctx, sessID).Return(nil)
		jwtMgr.On("Generate", userID, "active@example.com", domain.RoleAttendee, 15*time.Minute).
			Return("new_access_token", "jti_new", nil)
		sessRepo.On("Create", ctx, mock.Anything).Return(nil)

		res, err := uc.Refresh(ctx, rawToken, "Agent", "1.1.1.1")
		require.NoError(t, err)
		assert.Equal(t, "new_access_token", res.AccessToken)
		assert.NotEqual(t, rawToken, res.RefreshToken)

		sessRepo.AssertExpectations(t)
	})

	t.Run("expired_session", func(t *testing.T) {
		uc, _, sessRepo, _, _, _ := setupAuthUseCase()

		rawToken := "expired_token"
		tokenHash := crypto.HashToken(rawToken)
		sessID := uuid.New()

		session := &domain.Session{
			ID:        sessID,
			TokenHash: tokenHash,
			ExpiresAt: time.Now().UTC().Add(-1 * time.Hour),
		}

		sessRepo.On("FindByTokenHash", ctx, tokenHash).Return(session, nil)
		sessRepo.On("DeleteByID", ctx, sessID).Return(nil)

		res, err := uc.Refresh(ctx, rawToken, "", "")
		assert.Error(t, err)
		assert.Nil(t, res)
		assert.ErrorIs(t, err, domain.ErrUnauthorized)
	})
}

func TestAuthUseCase_PasswordRecovery(t *testing.T) {
	ctx := context.Background()

	t.Run("forgot_password_anti_enumeration", func(t *testing.T) {
		uc, userRepo, _, _, _, _ := setupAuthUseCase()

		userRepo.On("FindByEmail", ctx, "missing@example.com").Return(nil, domain.ErrNotFound)

		// Must return nil without leaking non-existence
		err := uc.ForgotPassword(ctx, "missing@example.com")
		assert.NoError(t, err)
	})

	t.Run("forgot_password_dispatches_email", func(t *testing.T) {
		uc, userRepo, _, prtRepo, _, dispatcher := setupAuthUseCase()

		user := &domain.User{
			ID:    uuid.New(),
			Email: "valid@example.com",
		}

		userRepo.On("FindByEmail", ctx, "valid@example.com").Return(user, nil)
		prtRepo.On("Create", ctx, mock.MatchedBy(func(token *domain.PasswordResetToken) bool {
			return token.UserID == user.ID
		})).Return(nil)
		dispatcher.On("DispatchPasswordResetEmail", ctx, "valid@example.com", mock.Anything).Return(nil)

		err := uc.ForgotPassword(ctx, "valid@example.com")
		assert.NoError(t, err)

		prtRepo.AssertExpectations(t)
		dispatcher.AssertExpectations(t)
	})

	t.Run("reset_password_success", func(t *testing.T) {
		uc, userRepo, sessRepo, prtRepo, _, _ := setupAuthUseCase()

		rawToken := "reset_token_secret"
		tokenHash := crypto.HashToken(rawToken)
		userID := uuid.New()
		tokenID := uuid.New()

		prt := &domain.PasswordResetToken{
			ID:        tokenID,
			UserID:    userID,
			TokenHash: tokenHash,
			ExpiresAt: time.Now().UTC().Add(30 * time.Minute),
		}

		user := &domain.User{
			ID:    userID,
			Email: "reset@example.com",
		}

		prtRepo.On("FindByTokenHash", ctx, tokenHash).Return(prt, nil)
		userRepo.On("FindByID", ctx, userID).Return(user, nil)
		userRepo.On("Update", ctx, mock.MatchedBy(func(u *domain.User) bool {
			return u.ID == userID && u.PasswordHash != ""
		})).Return(nil)
		prtRepo.On("MarkAsUsed", ctx, tokenID).Return(nil)
		sessRepo.On("DeleteByUserID", ctx, userID).Return(nil)

		err := uc.ResetPassword(ctx, application.ResetPasswordInput{
			Token:       rawToken,
			NewPassword: "new_super_secret",
		})
		assert.NoError(t, err)

		userRepo.AssertExpectations(t)
		prtRepo.AssertExpectations(t)
		sessRepo.AssertExpectations(t)
	})

	t.Run("reset_password_expired_or_used", func(t *testing.T) {
		uc, _, _, prtRepo, _, _ := setupAuthUseCase()

		rawToken := "expired_token"
		tokenHash := crypto.HashToken(rawToken)

		// 1. Not found
		prtRepo.On("FindByTokenHash", ctx, tokenHash).Return(nil, domain.ErrNotFound).Once()
		err := uc.ResetPassword(ctx, application.ResetPasswordInput{Token: rawToken, NewPassword: "new_password"})
		assert.Error(t, err)

		// 2. Already used
		prtRepo.On("FindByTokenHash", ctx, tokenHash).Return(&domain.PasswordResetToken{
			TokenHash: tokenHash,
			UsedAt:    &time.Time{},
			ExpiresAt: time.Now().Add(10 * time.Minute),
		}, nil).Once()
		err = uc.ResetPassword(ctx, application.ResetPasswordInput{Token: rawToken, NewPassword: "new_password"})
		assert.Error(t, err)

		// 3. Expired
		prtRepo.On("FindByTokenHash", ctx, tokenHash).Return(&domain.PasswordResetToken{
			TokenHash: tokenHash,
			ExpiresAt: time.Now().Add(-10 * time.Minute),
		}, nil).Once()
		err = uc.ResetPassword(ctx, application.ResetPasswordInput{Token: rawToken, NewPassword: "new_password"})
		assert.Error(t, err)
	})
}

func TestAuthUseCase_Logout(t *testing.T) {
	ctx := context.Background()

	t.Run("success", func(t *testing.T) {
		uc, _, sessRepo, _, _, _ := setupAuthUseCase()
		sessionID := uuid.New()

		sessRepo.On("DeleteByID", ctx, sessionID).Return(nil)

		err := uc.Logout(ctx, sessionID)
		assert.NoError(t, err)
		sessRepo.AssertExpectations(t)
	})
}

func TestAuthUseCase_Me_AndUpdateMe(t *testing.T) {
	ctx := context.Background()
	userID := uuid.New()
	user := &domain.User{
		ID:    userID,
		Name:  "Original Name",
		Email: "user@test.local",
		Role:  domain.RoleAttendee,
	}

	t.Run("me_success", func(t *testing.T) {
		uc, userRepo, _, _, _, _ := setupAuthUseCase()
		userRepo.On("FindByID", ctx, userID).Return(user, nil)

		res, err := uc.Me(ctx, userID)
		require.NoError(t, err)
		assert.Equal(t, "Original Name", res.Name)
	})

	t.Run("me_not_found", func(t *testing.T) {
		uc, userRepo, _, _, _, _ := setupAuthUseCase()
		unknownID := uuid.New()
		userRepo.On("FindByID", ctx, unknownID).Return(nil, domain.ErrNotFound)

		res, err := uc.Me(ctx, unknownID)
		assert.ErrorIs(t, err, domain.ErrNotFound)
		assert.Nil(t, res)
	})

	t.Run("update_me_success", func(t *testing.T) {
		uc, userRepo, _, _, _, _ := setupAuthUseCase()
		userRepo.On("FindByID", ctx, userID).Return(user, nil)
		userRepo.On("Update", ctx, mock.MatchedBy(func(u *domain.User) bool {
			return u.Name == "New Name"
		})).Return(nil)

		updated, err := uc.UpdateMe(ctx, userID, application.UpdateMeInput{
			Name: "New Name",
		})
		require.NoError(t, err)
		assert.Equal(t, "New Name", updated.Name)
	})
}

func TestAuthUseCase_ChangePassword(t *testing.T) {
	ctx := context.Background()
	userID := uuid.New()
	oldHash, _ := crypto.HashPassword("OldSecret123")
	user := &domain.User{
		ID:           userID,
		PasswordHash: oldHash,
	}

	t.Run("success", func(t *testing.T) {
		uc, userRepo, sessRepo, _, _, _ := setupAuthUseCase()
		userRepo.On("FindByID", ctx, userID).Return(user, nil)
		userRepo.On("Update", ctx, mock.Anything).Return(nil)
		sessRepo.On("DeleteByUserID", ctx, userID).Return(nil)

		err := uc.ChangePassword(ctx, application.ChangePasswordInput{
			UserID:          userID,
			CurrentPassword: "OldSecret123",
			NewPassword:     "BrandNewPassword123",
		})
		assert.NoError(t, err)
	})

	t.Run("wrong_current_password", func(t *testing.T) {
		uc, userRepo, _, _, _, _ := setupAuthUseCase()
		userRepo.On("FindByID", ctx, userID).Return(user, nil)

		err := uc.ChangePassword(ctx, application.ChangePasswordInput{
			UserID:          userID,
			CurrentPassword: "IncorrectPassword",
			NewPassword:     "BrandNewPassword123",
		})
		assert.Error(t, err)
	})
}

func TestAuthUseCase_DeleteAccount(t *testing.T) {
	ctx := context.Background()
	userID := uuid.New()

	t.Run("success", func(t *testing.T) {
		uc, userRepo, sessRepo, _, _, _ := setupAuthUseCase()
		userRepo.On("FindByID", ctx, userID).Return(&domain.User{ID: userID, Role: domain.RoleAttendee}, nil)
		userRepo.On("AnonymizeAndDelete", ctx, userID, mock.Anything).Return(nil)
		sessRepo.On("DeleteByUserID", ctx, userID).Return(nil)

		err := uc.DeleteAccount(ctx, userID)
		assert.NoError(t, err)
		userRepo.AssertExpectations(t)
		sessRepo.AssertExpectations(t)
	})

	t.Run("forbidden_non_attendee", func(t *testing.T) {
		uc, userRepo, _, _, _, _ := setupAuthUseCase()
		orgID := uuid.New()
		userRepo.On("FindByID", ctx, orgID).Return(&domain.User{ID: orgID, Role: domain.RoleOrganizer}, nil)

		err := uc.DeleteAccount(ctx, orgID)
		assert.ErrorIs(t, err, domain.ErrForbidden)
		userRepo.AssertExpectations(t)
	})

	t.Run("not_found", func(t *testing.T) {
		uc, userRepo, _, _, _, _ := setupAuthUseCase()
		unknownID := uuid.New()
		userRepo.On("FindByID", ctx, unknownID).Return((*domain.User)(nil), domain.ErrNotFound)

		err := uc.DeleteAccount(ctx, unknownID)
		assert.ErrorIs(t, err, domain.ErrNotFound)
	})
}

func TestAuthUseCase_ConstructorDefaultTTLs(t *testing.T) {
	userRepo := new(MockUserRepository)
	sessRepo := new(MockSessionRepository)
	prtRepo := new(MockPasswordResetTokenRepository)
	jwtMgr := new(MockJWTManager)
	dispatcher := new(MockEmailDispatcher)

	uc := application.NewAuthUseCase(userRepo, new(MockOrganizerRepository), sessRepo, prtRepo, jwtMgr, dispatcher, 0, 0)
	assert.NotNil(t, uc)
}

func TestAuthUseCase_ErrorsAndEdges(t *testing.T) {
	ctx := context.Background()

	t.Run("signup_duplicate_email_conflict", func(t *testing.T) {
		uc, userRepo, _, _, _, _ := setupAuthUseCase()
		existingUser := &domain.User{Email: "dup@test.local"}
		userRepo.On("FindByEmail", ctx, "dup@test.local").Return(existingUser, nil)

		_, err := uc.Signup(ctx, application.SignupInput{
			Email:    "dup@test.local",
			Password: "securepassword123",
			Role:     domain.RoleAttendee,
		})
		assert.ErrorIs(t, err, domain.ErrConflict)
	})

	t.Run("signup_create_error", func(t *testing.T) {
		uc, userRepo, _, _, _, _ := setupAuthUseCase()
		userRepo.On("FindByEmail", ctx, "err@test.local").Return(nil, domain.ErrNotFound)
		userRepo.On("Create", ctx, mock.Anything).Return(assert.AnError)

		_, err := uc.Signup(ctx, application.SignupInput{
			Email:    "err@test.local",
			Password: "securepassword123",
			Role:     domain.RoleAttendee,
		})
		assert.Error(t, err)
	})

	t.Run("login_user_not_found", func(t *testing.T) {
		uc, userRepo, _, _, _, _ := setupAuthUseCase()
		userRepo.On("FindByEmail", ctx, "ghost@test.local").Return(nil, domain.ErrNotFound)

		_, err := uc.Login(ctx, application.LoginInput{Email: "ghost@test.local", Password: "any"})
		assert.ErrorIs(t, err, domain.ErrUnauthorized)
	})

	t.Run("login_deleted_user_unauthorized", func(t *testing.T) {
		uc, userRepo, _, _, _, _ := setupAuthUseCase()
		deletedTime := time.Now()
		delUser := &domain.User{Email: "del@test.local", DeletedAt: &deletedTime}
		userRepo.On("FindByEmail", ctx, "del@test.local").Return(delUser, nil)

		_, err := uc.Login(ctx, application.LoginInput{Email: "del@test.local", Password: "any"})
		assert.ErrorIs(t, err, domain.ErrUnauthorized)
	})

	t.Run("refresh_session_not_found", func(t *testing.T) {
		uc, _, sessRepo, _, _, _ := setupAuthUseCase()
		sessRepo.On("FindByTokenHash", ctx, mock.Anything).Return(nil, domain.ErrNotFound)

		_, err := uc.Refresh(ctx, "invalid_tok", "agent", "ip")
		assert.ErrorIs(t, err, domain.ErrUnauthorized)
	})

	t.Run("refresh_session_expired", func(t *testing.T) {
		uc, _, sessRepo, _, _, _ := setupAuthUseCase()
		expiredSess := &domain.Session{
			ID:        uuid.New(),
			UserID:    uuid.New(),
			ExpiresAt: time.Now().Add(-time.Hour),
		}
		sessRepo.On("FindByTokenHash", ctx, mock.Anything).Return(expiredSess, nil)
		sessRepo.On("DeleteByID", ctx, expiredSess.ID).Return(nil)

		_, err := uc.Refresh(ctx, "expired_tok", "agent", "ip")
		assert.ErrorIs(t, err, domain.ErrUnauthorized)
	})

	t.Run("forgot_password_deleted_user_returns_nil", func(t *testing.T) {
		uc, userRepo, _, _, _, _ := setupAuthUseCase()
		deletedTime := time.Now()
		delUser := &domain.User{Email: "del2@test.local", DeletedAt: &deletedTime}
		userRepo.On("FindByEmail", ctx, "del2@test.local").Return(delUser, nil)

		err := uc.ForgotPassword(ctx, "del2@test.local")
		assert.NoError(t, err)
	})

	t.Run("reset_password_token_not_found", func(t *testing.T) {
		uc, _, _, prtRepo, _, _ := setupAuthUseCase()
		prtRepo.On("FindByTokenHash", ctx, mock.Anything).Return(nil, domain.ErrNotFound)

		err := uc.ResetPassword(ctx, application.ResetPasswordInput{Token: "unknown", NewPassword: "new"})
		assert.Error(t, err)
	})

	t.Run("reset_password_token_expired", func(t *testing.T) {
		uc, _, _, prtRepo, _, _ := setupAuthUseCase()
		expiredToken := &domain.PasswordResetToken{
			ID:        uuid.New(),
			UserID:    uuid.New(),
			ExpiresAt: time.Now().Add(-time.Hour),
		}
		prtRepo.On("FindByTokenHash", ctx, mock.Anything).Return(expiredToken, nil)

		err := uc.ResetPassword(ctx, application.ResetPasswordInput{Token: "exp", NewPassword: "new"})
		assert.Error(t, err)
	})

	t.Run("reset_password_user_deleted", func(t *testing.T) {
		uc, userRepo, _, prtRepo, _, _ := setupAuthUseCase()
		uID := uuid.New()
		activeToken := &domain.PasswordResetToken{
			ID:        uuid.New(),
			UserID:    uID,
			ExpiresAt: time.Now().Add(time.Hour),
		}
		deletedTime := time.Now()
		delUser := &domain.User{ID: uID, DeletedAt: &deletedTime}

		prtRepo.On("FindByTokenHash", ctx, mock.Anything).Return(activeToken, nil)
		userRepo.On("FindByID", ctx, uID).Return(delUser, nil)

		err := uc.ResetPassword(ctx, application.ResetPasswordInput{Token: "valid", NewPassword: "new"})
		assert.Error(t, err)
	})

	t.Run("update_me_not_found", func(t *testing.T) {
		uc, userRepo, _, _, _, _ := setupAuthUseCase()
		missingID := uuid.New()
		userRepo.On("FindByID", ctx, missingID).Return(nil, domain.ErrNotFound)

		_, err := uc.UpdateMe(ctx, missingID, application.UpdateMeInput{Name: "Name"})
		assert.ErrorIs(t, err, domain.ErrNotFound)
	})

	t.Run("change_password_not_found", func(t *testing.T) {
		uc, userRepo, _, _, _, _ := setupAuthUseCase()
		missingID := uuid.New()
		userRepo.On("FindByID", ctx, missingID).Return(nil, domain.ErrNotFound)

		err := uc.ChangePassword(ctx, application.ChangePasswordInput{UserID: missingID, CurrentPassword: "a", NewPassword: "b"})
		assert.ErrorIs(t, err, domain.ErrNotFound)
	})

	t.Run("change_password_update_error", func(t *testing.T) {
		uc, userRepo, _, _, _, _ := setupAuthUseCase()
		uid := uuid.New()
		oldHash, _ := crypto.HashPassword("Current123")
		user := &domain.User{ID: uid, PasswordHash: oldHash}
		userRepo.On("FindByID", ctx, uid).Return(user, nil)
		userRepo.On("Update", ctx, mock.Anything).Return(assert.AnError)

		err := uc.ChangePassword(ctx, application.ChangePasswordInput{UserID: uid, CurrentPassword: "Current123", NewPassword: "NewSecurePassword123"})
		assert.Error(t, err)
	})

	t.Run("update_me_repo_error", func(t *testing.T) {
		uc, userRepo, _, _, _, _ := setupAuthUseCase()
		uid := uuid.New()
		user := &domain.User{ID: uid, Name: "Old"}
		userRepo.On("FindByID", ctx, uid).Return(user, nil)
		userRepo.On("Update", ctx, mock.Anything).Return(assert.AnError)

		_, err := uc.UpdateMe(ctx, uid, application.UpdateMeInput{Name: "New"})
		assert.Error(t, err)
	})

	t.Run("reset_password_mark_as_used_error", func(t *testing.T) {
		uc, userRepo, _, prtRepo, _, _ := setupAuthUseCase()
		uID := uuid.New()
		tokenID := uuid.New()
		activeToken := &domain.PasswordResetToken{
			ID:        tokenID,
			UserID:    uID,
			ExpiresAt: time.Now().Add(time.Hour),
		}
		user := &domain.User{ID: uID}

		prtRepo.On("FindByTokenHash", ctx, mock.Anything).Return(activeToken, nil)
		userRepo.On("FindByID", ctx, uID).Return(user, nil)
		userRepo.On("Update", ctx, mock.Anything).Return(nil)
		prtRepo.On("MarkAsUsed", ctx, tokenID).Return(assert.AnError)

		err := uc.ResetPassword(ctx, application.ResetPasswordInput{Token: "valid", NewPassword: "newpassword123"})
		assert.Error(t, err)
	})

	t.Run("signup_jwt_generate_error", func(t *testing.T) {
		uc, userRepo, _, _, jwtMgr, _ := setupAuthUseCase()
		userRepo.On("FindByEmail", ctx, "jwt_err@test.local").Return(nil, domain.ErrNotFound)
		userRepo.On("Create", ctx, mock.Anything).Return(nil)
		jwtMgr.On("Generate", mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return("", "", assert.AnError)

		_, err := uc.Signup(ctx, application.SignupInput{
			Email:    "jwt_err@test.local",
			Password: "securepassword123",
			Role:     domain.RoleAttendee,
		})
		assert.Error(t, err)
	})

	t.Run("signup_session_create_error", func(t *testing.T) {
		uc, userRepo, sessRepo, _, jwtMgr, _ := setupAuthUseCase()
		userRepo.On("FindByEmail", ctx, "sess_err@test.local").Return(nil, domain.ErrNotFound)
		userRepo.On("Create", ctx, mock.Anything).Return(nil)
		jwtMgr.On("Generate", mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return("token", "jti", nil)
		sessRepo.On("Create", ctx, mock.Anything).Return(assert.AnError)

		_, err := uc.Signup(ctx, application.SignupInput{
			Email:    "sess_err@test.local",
			Password: "securepassword123",
			Role:     domain.RoleAttendee,
		})
		assert.Error(t, err)
	})
}
