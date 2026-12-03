package application

import (
	"context"
	"strings"
	"time"

	"github.com/brothers-it/ticket-platform/api/internal/domain"
	"github.com/brothers-it/ticket-platform/api/pkg/crypto"
	"github.com/google/uuid"
)

// StaffUseCase exposes staff (POS/scanner) account creation and event assignment.
type StaffUseCase interface {
	CreateStaffAccount(ctx context.Context, actorID uuid.UUID, role domain.Role, in CreateStaffInput) (*domain.User, error)
	AssignStaffToEvent(ctx context.Context, actorID uuid.UUID, eventID, staffUserID uuid.UUID) (*domain.EventAssignment, error)
	ListEventStaff(ctx context.Context, eventID uuid.UUID) ([]*domain.EventAssignment, error)
}

type CreateStaffInput struct {
	Name        string
	Email       string
	Password    string
	OrganizerID uuid.UUID
}

type staffUseCase struct {
	userRepo       domain.UserRepository
	organizerRepo  domain.OrganizerRepository
	eventRepo      domain.EventRepository
	assignmentRepo domain.EventAssignmentRepository
}

// NewStaffUseCase constructs the staff service.
func NewStaffUseCase(
	userRepo domain.UserRepository,
	organizerRepo domain.OrganizerRepository,
	eventRepo domain.EventRepository,
	assignmentRepo domain.EventAssignmentRepository,
) StaffUseCase {
	return &staffUseCase{
		userRepo:       userRepo,
		organizerRepo:  organizerRepo,
		eventRepo:      eventRepo,
		assignmentRepo: assignmentRepo,
	}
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
	} else {
		// Actor must be an organizer creating staff for themselves
		if actor.Role != domain.RoleOrganizer {
			return nil, domain.NewForbidden("only organizers can create staff accounts for themselves")
		}
		organizerID = actorID
	}

	// Verify organizer exists
	if _, err := s.organizerRepo.FindByUserID(ctx, organizerID); err != nil {
		return nil, domain.NewValidation(map[string]string{"organizer_id": "organizer not found"})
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
