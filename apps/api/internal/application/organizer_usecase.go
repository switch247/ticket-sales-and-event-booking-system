package application

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/switch247/ticket-sales-and-event-booking-system/api/internal/domain"
)

// OrganizerUseCase exposes organizer profile management and the admin approval queue.
type OrganizerUseCase interface {
	Me(ctx context.Context, userID uuid.UUID) (*domain.OrganizerProfile, error)
	UpdateMe(ctx context.Context, userID uuid.UUID, in UpdateOrganizerProfileInput) (*domain.OrganizerProfile, error)
	// FindOrganizer returns a single organizer profile by ID (administrators).
	FindOrganizer(ctx context.Context, organizerID uuid.UUID) (*domain.OrganizerProfile, error)
	// FindOrganizerByUserID returns the organizer profile owned by a user.
	FindOrganizerByUserID(ctx context.Context, userID uuid.UUID) (*domain.OrganizerProfile, error)
	List(ctx context.Context, status domain.OrganizerApprovalStatus, page, limit int) ([]*domain.OrganizerProfile, int64, error)
	Approve(ctx context.Context, organizerID, adminID uuid.UUID) (*domain.OrganizerProfile, error)
	Reject(ctx context.Context, organizerID, adminID uuid.UUID, reason string) (*domain.OrganizerProfile, error)
}

type organizerUseCase struct {
	organizerRepo domain.OrganizerRepository
}

// NewOrganizerUseCase constructs the organizer approval service.
func NewOrganizerUseCase(organizerRepo domain.OrganizerRepository) OrganizerUseCase {
	return &organizerUseCase{organizerRepo: organizerRepo}
}

type UpdateOrganizerProfileInput struct {
	BusinessName  string
	BusinessPhone *string
	TaxID         *string
	Description   *string
}

func (o *organizerUseCase) Me(ctx context.Context, userID uuid.UUID) (*domain.OrganizerProfile, error) {
	return o.organizerRepo.FindByUserID(ctx, userID)
}

func (o *organizerUseCase) UpdateMe(ctx context.Context, userID uuid.UUID, in UpdateOrganizerProfileInput) (*domain.OrganizerProfile, error) {
	name := strings.TrimSpace(in.BusinessName)
	if len(name) < 2 || len(name) > 200 {
		return nil, domain.NewValidation(map[string]string{"business_name": "must be between 2 and 200 characters"})
	}

	profile, err := o.organizerRepo.FindByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}

	profile.BusinessName = name
	profile.BusinessPhone = trimOptionalString(in.BusinessPhone)
	profile.TaxID = trimOptionalString(in.TaxID)
	profile.Description = trimOptionalString(in.Description)

	if err := o.organizerRepo.Update(ctx, profile); err != nil {
		return nil, err
	}
	return profile, nil
}

func trimOptionalString(s *string) *string {
	if s == nil {
		return nil
	}
	trimmed := strings.TrimSpace(*s)
	if trimmed == "" {
		return nil
	}
	return &trimmed
}

func (o *organizerUseCase) FindOrganizer(ctx context.Context, organizerID uuid.UUID) (*domain.OrganizerProfile, error) {
	return o.organizerRepo.FindByID(ctx, organizerID)
}

func (o *organizerUseCase) FindOrganizerByUserID(ctx context.Context, userID uuid.UUID) (*domain.OrganizerProfile, error) {
	return o.organizerRepo.FindByUserID(ctx, userID)
}

func (o *organizerUseCase) List(ctx context.Context, status domain.OrganizerApprovalStatus, page, limit int) ([]*domain.OrganizerProfile, int64, error) {
	trimmed := strings.TrimSpace(string(status))
	if trimmed == "" {
		status = domain.OrganizerPending
	} else if strings.EqualFold(trimmed, "all") {
		return o.organizerRepo.List(ctx, "", page, limit)
	}
	if !status.IsValid() {
		return nil, 0, domain.NewBadRequest("invalid organizer approval status")
	}
	return o.organizerRepo.List(ctx, status, page, limit)
}

func (o *organizerUseCase) Approve(ctx context.Context, organizerID, adminID uuid.UUID) (*domain.OrganizerProfile, error) {
	profile, err := o.organizerRepo.FindByID(ctx, organizerID)
	if err != nil {
		return nil, err
	}
	if profile.ApprovalStatus != domain.OrganizerPending {
		return nil, domain.NewConflict("organizer", "only pending organizers can be approved")
	}

	now := time.Now().UTC()
	profile.ApprovalStatus = domain.OrganizerApproved
	profile.ApprovedBy = &adminID
	profile.ApprovedAt = &now
	profile.RejectionReason = nil
	if err := o.organizerRepo.Update(ctx, profile); err != nil {
		return nil, err
	}
	return profile, nil
}

func (o *organizerUseCase) Reject(ctx context.Context, organizerID, adminID uuid.UUID, reason string) (*domain.OrganizerProfile, error) {
	reason = strings.TrimSpace(reason)
	if reason == "" {
		return nil, domain.NewValidation(map[string]string{"reason": "a rejection reason is required"})
	}

	profile, err := o.organizerRepo.FindByID(ctx, organizerID)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return nil, err
		}
		return nil, err
	}
	if profile.ApprovalStatus != domain.OrganizerPending {
		return nil, domain.NewConflict("organizer", "only pending organizers can be rejected")
	}

	profile.ApprovalStatus = domain.OrganizerRejected
	profile.RejectionReason = &reason
	profile.ApprovedBy = &adminID
	profile.ApprovedAt = nil
	if err := o.organizerRepo.Update(ctx, profile); err != nil {
		return nil, err
	}
	return profile, nil
}
