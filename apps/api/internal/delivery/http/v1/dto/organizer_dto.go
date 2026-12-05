package dto

import (
	"time"

	"github.com/google/uuid"
	"github.com/switch247/ticket-sales-and-event-booking-system/api/internal/domain"
)

// OrganizerProfileResponse exposes an organizer profile without internal review metadata.
type OrganizerProfileResponse struct {
	ID                 uuid.UUID                      `json:"id"`
	UserID             uuid.UUID                      `json:"user_id"`
	BusinessName       string                         `json:"business_name"`
	BusinessPhone      *string                        `json:"business_phone,omitempty"`
	TaxID              *string                        `json:"tax_id,omitempty"`
	Description        *string                        `json:"description,omitempty"`
	LogoURL            *string                        `json:"logo_url,omitempty"`
	VerificationDocURL *string                        `json:"verification_doc_url,omitempty"`
	ApprovalStatus     domain.OrganizerApprovalStatus `json:"approval_status"`
	RejectionReason    *string                        `json:"rejection_reason,omitempty"`
	ApprovedBy         *uuid.UUID                     `json:"approved_by,omitempty"`
	ApprovedAt         *time.Time                     `json:"approved_at,omitempty"`
	CreatedAt          time.Time                      `json:"created_at"`
}

// ToOrganizerProfileResponse maps a domain profile to its API representation.
func ToOrganizerProfileResponse(p *domain.OrganizerProfile) OrganizerProfileResponse {
	if p == nil {
		return OrganizerProfileResponse{}
	}
	return OrganizerProfileResponse{
		ID:                 p.ID,
		UserID:             p.UserID,
		BusinessName:       p.BusinessName,
		BusinessPhone:      p.BusinessPhone,
		TaxID:              p.TaxID,
		Description:        p.Description,
		LogoURL:            p.LogoURL,
		VerificationDocURL: p.VerificationDocURL,
		ApprovalStatus:     p.ApprovalStatus,
		RejectionReason:    p.RejectionReason,
		ApprovedBy:         p.ApprovedBy,
		ApprovedAt:         p.ApprovedAt,
		CreatedAt:          p.CreatedAt,
	}
}

// RejectOrganizerRequest carries the admin decision reason.
type RejectOrganizerRequest struct {
	Reason string `json:"reason" binding:"required,min=3,max=1000"`
}

// UpdateOrganizerProfileRequest is used by an organizer to edit their business profile.
type UpdateOrganizerProfileRequest struct {
	BusinessName  string  `json:"business_name" binding:"required,min=2,max=200"`
	BusinessPhone *string `json:"business_phone" binding:"omitempty,max=30"`
	TaxID         *string `json:"tax_id" binding:"omitempty,max=60"`
	Description   *string `json:"description" binding:"omitempty,max=2000"`
}
