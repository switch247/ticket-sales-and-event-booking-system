package model

import (
	"time"

	"github.com/google/uuid"
	"github.com/switch247/ticket-sales-and-event-booking-system/api/internal/domain"
)

// PaymentModel represents the persistence schema for payments in PostgreSQL.
type PaymentModel struct {
	ID             uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	BookingID      uuid.UUID  `gorm:"type:uuid;not null;index"`
	Method         string     `gorm:"type:varchar(10);not null"`
	Status         string     `gorm:"type:varchar(20);not null;default:'pending';index"`
	AmountMinor    int64      `gorm:"type:bigint;not null"`
	Currency       string     `gorm:"type:char(3);not null;default:'ETB'"`
	Provider       string     `gorm:"type:varchar(40);not null;default:'simulated'"`
	IdempotencyKey *string    `gorm:"type:varchar(120);uniqueIndex"`
	FailureReason  *string    `gorm:"type:text"`
	PaidAt         *time.Time `gorm:"type:timestamptz"`
	CreatedAt      time.Time  `gorm:"type:timestamptz;not null"`
	UpdatedAt      time.Time  `gorm:"type:timestamptz;not null"`
}

func (PaymentModel) TableName() string {
	return "payments"
}

func (m *PaymentModel) ToDomain() *domain.Payment {
	if m == nil {
		return nil
	}
	return &domain.Payment{
		ID:             m.ID,
		BookingID:      m.BookingID,
		Method:         domain.PaymentMethod(m.Method),
		Status:         domain.PaymentStatus(m.Status),
		AmountMinor:    m.AmountMinor,
		Currency:       m.Currency,
		Provider:       m.Provider,
		IdempotencyKey: m.IdempotencyKey,
		FailureReason:  m.FailureReason,
		PaidAt:         m.PaidAt,
		CreatedAt:      m.CreatedAt,
		UpdatedAt:      m.UpdatedAt,
	}
}

// CheckInModel represents the persistence schema for check-ins in PostgreSQL.
type CheckInModel struct {
	ID          uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	TicketID    uuid.UUID `gorm:"type:uuid;not null;uniqueIndex"`
	EventID     uuid.UUID `gorm:"type:uuid;not null;index"`
	ScannerID   uuid.UUID `gorm:"type:uuid;not null;index"`
	Method      string    `gorm:"type:varchar(10);not null;default:'qr'"`
	CheckedInAt time.Time `gorm:"type:timestamptz;not null"`
	CreatedAt   time.Time `gorm:"type:timestamptz;not null"`
}

func (CheckInModel) TableName() string {
	return "check_ins"
}

func (m *CheckInModel) ToDomain() *domain.CheckIn {
	if m == nil {
		return nil
	}
	return &domain.CheckIn{
		ID:          m.ID,
		TicketID:    m.TicketID,
		EventID:     m.EventID,
		ScannerID:   m.ScannerID,
		Method:      domain.CheckInMethod(m.Method),
		CheckedInAt: m.CheckedInAt,
		CreatedAt:   m.CreatedAt,
	}
}

// TicketModel represents the persistence schema for tickets in PostgreSQL.
type TicketModel struct {
	ID           uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	TicketNumber string     `gorm:"type:varchar(40);not null;uniqueIndex"`
	QRToken      string     `gorm:"type:varchar(128);not null;uniqueIndex"`
	BookingID    uuid.UUID  `gorm:"type:uuid;not null;index"`
	EventID      uuid.UUID  `gorm:"type:uuid;not null;index"`
	TicketTypeID uuid.UUID  `gorm:"type:uuid;not null"`
	Status       string     `gorm:"type:varchar(20);not null;default:'valid';index"`
	IssuedAt     time.Time  `gorm:"type:timestamptz;not null"`
	UsedAt       *time.Time `gorm:"type:timestamptz"`
	UsedBy       *uuid.UUID `gorm:"type:uuid;index"`
	CreatedAt    time.Time  `gorm:"type:timestamptz;not null"`
	UpdatedAt    time.Time  `gorm:"type:timestamptz;not null"`
}

func (TicketModel) TableName() string {
	return "tickets"
}

func (m *TicketModel) ToDomain() *domain.Ticket {
	if m == nil {
		return nil
	}
	return &domain.Ticket{
		ID:           m.ID,
		TicketNumber: m.TicketNumber,
		QRToken:      m.QRToken,
		BookingID:    m.BookingID,
		EventID:      m.EventID,
		TicketTypeID: m.TicketTypeID,
		Status:       domain.TicketStatus(m.Status),
		IssuedAt:     m.IssuedAt,
		UsedAt:       m.UsedAt,
		UsedBy:       m.UsedBy,
		CreatedAt:    m.CreatedAt,
		UpdatedAt:    m.UpdatedAt,
	}
}

func FromDomainTicket(t *domain.Ticket) *TicketModel {
	if t == nil {
		return nil
	}
	return &TicketModel{
		ID:           t.ID,
		TicketNumber: t.TicketNumber,
		QRToken:      t.QRToken,
		BookingID:    t.BookingID,
		EventID:      t.EventID,
		TicketTypeID: t.TicketTypeID,
		Status:       string(t.Status),
		IssuedAt:     t.IssuedAt,
		UsedAt:       t.UsedAt,
		UsedBy:       t.UsedBy,
		CreatedAt:    t.CreatedAt,
		UpdatedAt:    t.UpdatedAt,
	}
}
