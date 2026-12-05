package application

import (
	"context"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/switch247/ticket-sales-and-event-booking-system/api/internal/domain"
	"github.com/switch247/ticket-sales-and-event-booking-system/api/pkg/crypto"
)

// StaffUseCase exposes staff (POS/scanner) account creation and event assignment.
type StaffUseCase interface {
	CreateStaffAccount(ctx context.Context, actorID uuid.UUID, role domain.Role, in CreateStaffInput) (*domain.User, error)
	// ListStaffByOrganizer returns staff accounts belonging to an organizer.
	ListStaffByOrganizer(ctx context.Context, organizerID uuid.UUID) ([]*domain.User, error)
	AssignStaffToEvent(ctx context.Context, actorID uuid.UUID, eventID, staffUserID uuid.UUID) (*domain.EventAssignment, error)
	// UnassignStaffFromEvent removes a staff member's assignment to an event.
	UnassignStaffFromEvent(ctx context.Context, actorID uuid.UUID, eventID, staffUserID uuid.UUID) error
	ListEventStaff(ctx context.Context, eventID uuid.UUID) ([]*domain.EventAssignment, error)
	// ListEventStaffByUser returns the events a staff member is assigned to.
	ListEventStaffByUser(ctx context.Context, userID uuid.UUID) ([]*domain.EventAssignment, error)
	// ListMyStaffEventDetails returns full event details for events the
	// authenticated staff member is assigned to.
	ListMyStaffEventDetails(ctx context.Context, userID uuid.UUID) ([]*domain.Event, error)
	UpdateStaffAccount(ctx context.Context, actorID uuid.UUID, actorRole domain.Role, staffUserID uuid.UUID, in UpdateStaffInput) (*domain.User, error)
}

type CreateStaffInput struct {
	Name        string
	Email       string
	Password    string
	OrganizerID uuid.UUID
}

type UpdateStaffInput struct {
	Name     *string
	Status   *domain.UserStatus
	Password *string
}

type staffUseCase struct {
	userRepo       domain.UserRepository
	organizerRepo  domain.OrganizerRepository
	eventRepo      domain.EventRepository
	assignmentRepo domain.EventAssignmentRepository
	sessionRepo    domain.SessionRepository
}

type StaffUseCaseOption func(*staffUseCase)

func WithStaffSessionRepo(sr domain.SessionRepository) StaffUseCaseOption {
	return func(s *staffUseCase) {
		s.sessionRepo = sr
	}
}

// NewStaffUseCase constructs the staff service.
func NewStaffUseCase(
	userRepo domain.UserRepository,
	organizerRepo domain.OrganizerRepository,
	eventRepo domain.EventRepository,
	assignmentRepo domain.EventAssignmentRepository,
	opts ...StaffUseCaseOption,
) StaffUseCase {
	uc := &staffUseCase{
		userRepo:       userRepo,
		organizerRepo:  organizerRepo,
		eventRepo:      eventRepo,
		assignmentRepo: assignmentRepo,
	}
	for _, opt := range opts {
		opt(uc)
	}
	return uc
}

func (s *staffUseCase) CreateStaffAccount(ctx context.Context, actorID uuid.UUID, role domain.Role, in CreateStaffInput) (*domain.User, error) {
	if !role.IsStaff() {
		return nil, domain.NewValidation(map[string]string{"role": "only pos or scanner roles are allowed"})
	}
	if strings.TrimSpace(in.Name) == "" {
		return nil, domain.NewValidation(map[string]string{"name": "name is required"})
	}
	if strings.TrimSpace(in.Email) == "" {
		return nil, domain.NewValidation(map[string]string{"email": "email is required"})
	}
	if strings.TrimSpace(in.Password) == "" {
		return nil, domain.NewValidation(map[string]string{"password": "password is required"})
	}

	// Determine the organizer for this staff account
	var organizerID uuid.UUID
	actor, err := s.userRepo.FindByID(ctx, actorID)
	if err != nil {
		return nil, err
	}

	if in.OrganizerID != uuid.Nil {
		// Only admin can specify a different organizer
		if actor.Role != domain.RoleAdmin {
			return nil, domain.NewForbidden("only administrators can assign staff to another organizer")
		}
		organizerID = in.OrganizerID
		// Verify the target organizer exists
		if _, err := s.organizerRepo.FindByUserID(ctx, organizerID); err != nil {
			return nil, domain.NewValidation(map[string]string{"organizer_id": "organizer not found"})
		}
	} else {
		// Actor must be an organizer creating staff for themselves.
		// Staff accounts point organizer_id at the organizer PROFILE id.
		if actor.Role != domain.RoleOrganizer {
			return nil, domain.NewForbidden("only organizers can create staff accounts for themselves")
		}
		profile, err := s.organizerRepo.FindByUserID(ctx, actorID)
		if err != nil {
			return nil, err
		}
		organizerID = profile.ID
	}

	// Check email uniqueness
	if _, err := s.userRepo.FindByEmail(ctx, in.Email); err == nil {
		return nil, domain.NewConflict("user", "an account with this email already exists")
	}

	hash, err := crypto.HashPassword(in.Password)
	if err != nil {
		return nil, domain.NewBadRequest("failed to hash password")
	}

	staffUser := &domain.User{
		ID:                 uuid.New(),
		Name:               strings.TrimSpace(in.Name),
		Email:              strings.ToLower(strings.TrimSpace(in.Email)),
		PasswordHash:       hash,
		Role:               role,
		Status:             domain.UserStatusActive,
		OrganizerID:        &organizerID,
		MustChangePassword: true,
		CreatedAt:          time.Now().UTC(),
		UpdatedAt:          time.Now().UTC(),
	}

	if err := s.userRepo.Create(ctx, staffUser); err != nil {
		return nil, err
	}
	return staffUser, nil
}

func (s *staffUseCase) ListStaffByOrganizer(ctx context.Context, organizerID uuid.UUID) ([]*domain.User, error) {
	if _, err := s.organizerRepo.FindByID(ctx, organizerID); err != nil {
		return nil, err
	}
	return s.userRepo.ListByOrganizer(ctx, organizerID)
}

func (s *staffUseCase) UnassignStaffFromEvent(ctx context.Context, actorID uuid.UUID, eventID, staffUserID uuid.UUID) error {
	event, err := s.eventRepo.FindByID(ctx, eventID)
	if err != nil {
		return err
	}

	staffUser, err := s.userRepo.FindByID(ctx, staffUserID)
	if err != nil {
		return err
	}
	if !staffUser.Role.IsStaff() {
		return domain.NewValidation(map[string]string{"staff_user_id": "user is not a staff account"})
	}

	actor, err := s.userRepo.FindByID(ctx, actorID)
	if err != nil {
		return err
	}
	switch actor.Role {
	case domain.RoleAdmin:
		// admin can unassign any staff from any event
	case domain.RoleOrganizer:
		if event.OrganizerID != actorID {
			return domain.NewForbidden("you do not own this event")
		}
		if staffUser.OrganizerID == nil || *staffUser.OrganizerID != actorID {
			return domain.NewForbidden("you can only unassign your own staff accounts")
		}
	default:
		return domain.NewForbidden("insufficient permissions")
	}

	if err := s.assignmentRepo.DeleteByEventAndUser(ctx, eventID, staffUserID); err != nil {
		return err
	}
	return nil
}

func (s *staffUseCase) AssignStaffToEvent(ctx context.Context, actorID uuid.UUID, eventID, staffUserID uuid.UUID) (*domain.EventAssignment, error) {
	event, err := s.eventRepo.FindByID(ctx, eventID)
	if err != nil {
		return nil, err
	}

	staffUser, err := s.userRepo.FindByID(ctx, staffUserID)
	if err != nil {
		return nil, err
	}
	if !staffUser.Role.IsStaff() {
		return nil, domain.NewValidation(map[string]string{"staff_user_id": "user is not a staff account"})
	}

	// Authorization: admin can assign any staff; organizer can assign their own staff to their own events
	actor, err := s.userRepo.FindByID(ctx, actorID)
	if err != nil {
		return nil, err
	}
	switch actor.Role {
	case domain.RoleAdmin:
		// admin can assign any staff to any event
	case domain.RoleOrganizer:
		if event.OrganizerID != actorID {
			return nil, domain.NewForbidden("you do not own this event")
		}
		if staffUser.OrganizerID == nil || *staffUser.OrganizerID != actorID {
			return nil, domain.NewForbidden("you can only assign your own staff accounts")
		}
	default:
		return nil, domain.NewForbidden("insufficient permissions")
	}

	exists, err := s.assignmentRepo.Exists(ctx, eventID, staffUserID, staffUser.Role)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, domain.NewConflict("event_assignment", "staff member is already assigned to this event")
	}

	assignment := &domain.EventAssignment{
		ID:             uuid.New(),
		EventID:        eventID,
		UserID:         staffUserID,
		AssignmentRole: staffUser.Role,
		AssignedBy:     actorID,
		CreatedAt:      time.Now().UTC(),
	}

	if err := s.assignmentRepo.Create(ctx, assignment); err != nil {
		return nil, err
	}
	return assignment, nil
}

func (s *staffUseCase) ListEventStaff(ctx context.Context, eventID uuid.UUID) ([]*domain.EventAssignment, error) {
	if _, err := s.eventRepo.FindByID(ctx, eventID); err != nil {
		return nil, err
	}
	return s.assignmentRepo.ListByEvent(ctx, eventID)
}

func (s *staffUseCase) ListEventStaffByUser(ctx context.Context, userID uuid.UUID) ([]*domain.EventAssignment, error) {
	if _, err := s.userRepo.FindByID(ctx, userID); err != nil {
		return nil, err
	}
	return s.assignmentRepo.ListByUser(ctx, userID)
}

func (s *staffUseCase) ListMyStaffEventDetails(ctx context.Context, userID uuid.UUID) ([]*domain.Event, error) {
	assignments, err := s.assignmentRepo.ListByUser(ctx, userID)
	if err != nil {
		return nil, err
	}
	if len(assignments) == 0 {
		return []*domain.Event{}, nil
	}
	var events []*domain.Event
	for _, a := range assignments {
		event, err := s.eventRepo.FindByID(ctx, a.EventID)
		if err != nil {
			continue
		}
		events = append(events, event)
	}
	return events, nil
}

func (s *staffUseCase) UpdateStaffAccount(ctx context.Context, actorID uuid.UUID, actorRole domain.Role, staffUserID uuid.UUID, in UpdateStaffInput) (*domain.User, error) {
	if actorRole != domain.RoleAdmin && actorRole != domain.RoleOrganizer {
		return nil, domain.NewForbidden("only administrators and organizers can update staff accounts")
	}

	staffUser, err := s.userRepo.FindByID(ctx, staffUserID)
	if err != nil {
		return nil, err
	}
	if !staffUser.Role.IsStaff() {
		return nil, domain.NewNotFound("staff_user", staffUserID)
	}

	if actorRole == domain.RoleOrganizer {
		profile, err := s.organizerRepo.FindByUserID(ctx, actorID)
		if err != nil {
			return nil, err
		}
		if staffUser.OrganizerID == nil || *staffUser.OrganizerID != profile.ID {
			return nil, domain.NewNotFound("staff_user", staffUserID)
		}
	}

	revokeSessions := false
	if in.Name != nil {
		trimmed := strings.TrimSpace(*in.Name)
		if len(trimmed) < 2 || len(trimmed) > 150 {
			return nil, domain.NewValidation(map[string]string{"name": "must be between 2 and 150 characters"})
		}
		staffUser.Name = trimmed
	}
	if in.Status != nil {
		if *in.Status != domain.UserStatusActive && *in.Status != domain.UserStatusSuspended {
			return nil, domain.NewValidation(map[string]string{"status": "must be active or suspended"})
		}
		if staffUser.Status != *in.Status && *in.Status == domain.UserStatusSuspended {
			revokeSessions = true
		}
		staffUser.Status = *in.Status
	}
	if in.Password != nil {
		pw := *in.Password
		if len(pw) < 8 || len(pw) > 128 {
			return nil, domain.NewValidation(map[string]string{"password": "must be between 8 and 128 characters"})
		}
		hash, err := crypto.HashPassword(pw)
		if err != nil {
			return nil, domain.NewBadRequest("failed to hash password")
		}
		staffUser.PasswordHash = hash
		staffUser.MustChangePassword = true
		revokeSessions = true
	}

	if err := s.userRepo.Update(ctx, staffUser); err != nil {
		return nil, err
	}
	if revokeSessions && s.sessionRepo != nil {
		_ = s.sessionRepo.DeleteByUserID(ctx, staffUser.ID)
	}
	return staffUser, nil
}
