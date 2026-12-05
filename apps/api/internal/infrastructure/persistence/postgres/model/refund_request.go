package model

import (
	"time"

	"github.com/google/uuid"
	"github.com/switch247/ticket-sales-and-event-booking-system/api/internal/domain"
)

// RefundRequestModel represents the persistence schema for refund requests.
type RefundRequestModel struct {
	ID                    uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	BookingID             uuid.UUID  `gorm:"type:uuid;not null;index"`
	UserID                uuid.UUID  `gorm:"type:uuid;not null;index"`
	OrganizerID           uuid.UUID  `gorm:"type:uuid;not null;index"`
	AmountMinor           int64      `gorm:"type:bigint;not null"`
	Currency              string     `gorm:"type:char(3);not null;default:'ETB'"`
	PlatformFeeKeptMinor  int64      `gorm:"type:bigint;not null;default:0"`
	RefundToAttendeeMinor int64      `gorm:"type:bigint;not null;default:0"`
	Status                string     `gorm:"type:varchar(20);not null;default:'pending';index"`
	AdminNotes            *string    `gorm:"type:text"`
	RequestedAt           time.Time  `gorm:"type:timestamptz;not null"`
	ReviewedBy            *uuid.UUID `gorm:"type:uuid;index"`
	ReviewedAt            *time.Time `gorm:"type:timestamptz"`
	CreatedAt             time.Time  `gorm:"type:timestamptz;not null"`
	UpdatedAt             time.Time  `gorm:"type:timestamptz;not null"`
}

func (RefundRequestModel) TableName() string {
	return "refund_requests"
}

// ToDomain maps the GORM persistence model to the pure business domain entity.
func (m *RefundRequestModel) ToDomain() *domain.RefundRequest {
	if m == nil {
		return nil
	}
	return &domain.RefundRequest{
		ID:                    m.ID,
		BookingID:             m.BookingID,
		UserID:                m.UserID,
		OrganizerID:           m.OrganizerID,
		AmountMinor:           m.AmountMinor,
		Currency:              m.Currency,
		PlatformFeeKeptMinor:  m.PlatformFeeKeptMinor,
		RefundToAttendeeMinor: m.RefundToAttendeeMinor,
		Status:                domain.RefundStatus(m.Status),
		AdminNotes:            m.AdminNotes,
		RequestedAt:           m.RequestedAt,
		ReviewedBy:            m.ReviewedBy,
		ReviewedAt:            m.ReviewedAt,
		CreatedAt:             m.CreatedAt,
		UpdatedAt:             m.UpdatedAt,
	}
}

// FromDomainRefundRequest creates a GORM persistence model from a domain RefundRequest entity.
func FromDomainRefundRequest(r *domain.RefundRequest) *RefundRequestModel {
	if r == nil {
		return nil
	}
	return &RefundRequestModel{
		ID:                    r.ID,
		BookingID:             r.BookingID,
		UserID:                r.UserID,
		OrganizerID:           r.OrganizerID,
		AmountMinor:           r.AmountMinor,
		Currency:              r.Currency,
		PlatformFeeKeptMinor:  r.PlatformFeeKeptMinor,
		RefundToAttendeeMinor: r.RefundToAttendeeMinor,
		Status:                string(r.Status),
		AdminNotes:            r.AdminNotes,
		RequestedAt:           r.RequestedAt,
		ReviewedBy:            r.ReviewedBy,
		ReviewedAt:            r.ReviewedAt,
		CreatedAt:             r.CreatedAt,
		UpdatedAt:             r.UpdatedAt,
	}
}
