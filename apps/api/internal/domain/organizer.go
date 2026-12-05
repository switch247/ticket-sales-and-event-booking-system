package domain

import (
	"context"
	"time"

	"github.com/google/uuid"
)

// OrganizerApprovalStatus controls whether an organizer may publish events.
type OrganizerApprovalStatus string

const (
	OrganizerPending   OrganizerApprovalStatus = "pending"
	OrganizerApproved  OrganizerApprovalStatus = "approved"
	OrganizerRejected  OrganizerApprovalStatus = "rejected"
	OrganizerSuspended OrganizerApprovalStatus = "suspended"
)

// OrganizerProfile is the business profile attached one-to-one to an organizer user.
type OrganizerProfile struct {
	ID                 uuid.UUID
	UserID             uuid.UUID
	BusinessName       string
	BusinessPhone      *string
	TaxID              *string
	Description        *string
	LogoURL            *string
	VerificationDocURL *string
	ApprovalStatus     OrganizerApprovalStatus
	RejectionReason    *string
	ApprovedBy         *uuid.UUID
	ApprovedAt         *time.Time
	CreatedAt          time.Time
	UpdatedAt          time.Time
}

// CanPublish reports whether the organizer is approved to sell tickets.
func (o *OrganizerProfile) CanPublish() bool {
	return o.ApprovalStatus == OrganizerApproved
}

// IsApproved reports whether the organizer profile is approved.
func (o *OrganizerProfile) IsApproved() bool {
	return o.ApprovalStatus == OrganizerApproved
}

// IsValid reports whether the approval status is known.
func (s OrganizerApprovalStatus) IsValid() bool {
	switch s {
	case OrganizerPending, OrganizerApproved, OrganizerRejected, OrganizerSuspended:
		return true
	default:
		return false
	}
}

// OrganizerRepository is the persistence contract for organizer profiles.
type OrganizerRepository interface {
	Create(ctx context.Context, profile *OrganizerProfile) error
	FindByID(ctx context.Context, id uuid.UUID) (*OrganizerProfile, error)
	FindByUserID(ctx context.Context, userID uuid.UUID) (*OrganizerProfile, error)
	Update(ctx context.Context, profile *OrganizerProfile) error
	List(ctx context.Context, status OrganizerApprovalStatus, page, limit int) ([]*OrganizerProfile, int64, error)
}
