package model

import (
	"time"

	"github.com/google/uuid"
	"github.com/switch247/ticket-sales-and-event-booking-system/api/internal/domain"
)

// OrganizerProfileModel is the persistence schema for organizer business profiles.
type OrganizerProfileModel struct {
	ID                 uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	UserID             uuid.UUID  `gorm:"type:uuid;not null;uniqueIndex"`
	BusinessName       string     `gorm:"type:varchar(200);not null"`
	BusinessPhone      *string    `gorm:"type:varchar(30)"`
	TaxID              *string    `gorm:"type:varchar(60)"`
	Description        *string    `gorm:"type:text"`
	LogoURL            *string    `gorm:"type:text"`
	VerificationDocURL *string    `gorm:"type:text"`
	ApprovalStatus     string     `gorm:"type:varchar(20);not null;default:pending;index"`
	RejectionReason    *string    `gorm:"type:text"`
	ApprovedBy         *uuid.UUID `gorm:"type:uuid"`
	ApprovedAt         *time.Time `gorm:"type:timestamptz"`
	CreatedAt          time.Time  `gorm:"type:timestamptz;not null"`
	UpdatedAt          time.Time  `gorm:"type:timestamptz;not null"`
}

func (OrganizerProfileModel) TableName() string {
	return "organizer_profiles"
}

// ToDomain maps the persistence model to the pure organizer domain entity.
func (m *OrganizerProfileModel) ToDomain() *domain.OrganizerProfile {
	if m == nil {
		return nil
	}
	return &domain.OrganizerProfile{
		ID:                 m.ID,
		UserID:             m.UserID,
		BusinessName:       m.BusinessName,
		BusinessPhone:      m.BusinessPhone,
		TaxID:              m.TaxID,
		Description:        m.Description,
		LogoURL:            m.LogoURL,
		VerificationDocURL: m.VerificationDocURL,
		ApprovalStatus:     domain.OrganizerApprovalStatus(m.ApprovalStatus),
		RejectionReason:    m.RejectionReason,
		ApprovedBy:         m.ApprovedBy,
		ApprovedAt:         m.ApprovedAt,
		CreatedAt:          m.CreatedAt,
		UpdatedAt:          m.UpdatedAt,
	}
}

// FromDomainOrganizer converts a domain organizer profile into a GORM model.
func FromDomainOrganizer(o *domain.OrganizerProfile) *OrganizerProfileModel {
	if o == nil {
		return nil
	}
	status := string(o.ApprovalStatus)
	if status == "" {
		status = string(domain.OrganizerPending)
	}
	return &OrganizerProfileModel{
		ID:                 o.ID,
		UserID:             o.UserID,
		BusinessName:       o.BusinessName,
		BusinessPhone:      o.BusinessPhone,
		TaxID:              o.TaxID,
		Description:        o.Description,
		LogoURL:            o.LogoURL,
		VerificationDocURL: o.VerificationDocURL,
		ApprovalStatus:     status,
		RejectionReason:    o.RejectionReason,
		ApprovedBy:         o.ApprovedBy,
		ApprovedAt:         o.ApprovedAt,
		CreatedAt:          o.CreatedAt,
		UpdatedAt:          o.UpdatedAt,
	}
}
