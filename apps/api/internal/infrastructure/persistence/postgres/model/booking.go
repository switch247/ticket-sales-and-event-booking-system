package model

import (
	"time"

	"github.com/switch247/ticket-sales-and-event-booking-system/api/internal/domain"
	"github.com/google/uuid"
)

// BookingModel represents the persistence schema for bookings in PostgreSQL.
type BookingModel struct {
	ID               uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	Reference        string     `gorm:"type:varchar(32);not null;uniqueIndex"`
	UserID           *uuid.UUID `gorm:"type:uuid;index"`
	EventID          uuid.UUID  `gorm:"type:uuid;not null;index"`
	Channel          string     `gorm:"type:varchar(10);not null"`
	Status           string     `gorm:"type:varchar(20);not null;default:'pending';index"`
	SubtotalMinor    int64      `gorm:"type:bigint;not null"`
	PlatformFeeMinor int64      `gorm:"type:bigint;not null;default:0"`
	TotalMinor       int64      `gorm:"type:bigint;not null"`
	Currency         string     `gorm:"type:char(3);not null;default:'ETB'"`
	POSUserID        *uuid.UUID `gorm:"type:uuid;index"`
	CustomerName     *string    `gorm:"type:varchar(150)"`
	CustomerPhone    *string    `gorm:"type:varchar(30)"`
	IdempotencyKey   *string    `gorm:"type:varchar(120);uniqueIndex"`
	ExpiresAt        *time.Time `gorm:"type:timestamptz"`
	PaidAt           *time.Time `gorm:"type:timestamptz"`
	CancelledAt      *time.Time `gorm:"type:timestamptz"`
	CreatedAt        time.Time  `gorm:"type:timestamptz;not null"`
	UpdatedAt        time.Time  `gorm:"type:timestamptz;not null"`
}

func (BookingModel) TableName() string {
	return "bookings"
}

func (m *BookingModel) ToDomain() *domain.Booking {
	if m == nil {
		return nil
	}
	return &domain.Booking{
		ID:               m.ID,
		Reference:        m.Reference,
		UserID:           m.UserID,
		EventID:          m.EventID,
		Channel:          domain.SalesChannel(m.Channel),
		Status:           domain.BookingStatus(m.Status),
		SubtotalMinor:    m.SubtotalMinor,
		PlatformFeeMinor: m.PlatformFeeMinor,
		TotalMinor:       m.TotalMinor,
		Currency:         m.Currency,
		POSUserID:        m.POSUserID,
		CustomerName:     m.CustomerName,
		CustomerPhone:    m.CustomerPhone,
		IdempotencyKey:   m.IdempotencyKey,
		ExpiresAt:        m.ExpiresAt,
		PaidAt:           m.PaidAt,
		CancelledAt:      m.CancelledAt,
		CreatedAt:        m.CreatedAt,
		UpdatedAt:        m.UpdatedAt,
	}
}

// BookingItemModel represents the persistence schema for booking items.
type BookingItemModel struct {
	ID             uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	BookingID      uuid.UUID `gorm:"type:uuid;not null;index"`
	TicketTypeID   uuid.UUID `gorm:"type:uuid;not null;index"`
	Quantity       int       `gorm:"type:integer;not null"`
	UnitPriceMinor int64     `gorm:"type:bigint;not null"`
	LineTotalMinor int64     `gorm:"type:bigint;not null"`
	CreatedAt      time.Time `gorm:"type:timestamptz;not null"`
}

func (BookingItemModel) TableName() string {
	return "booking_items"
}

func (m *BookingItemModel) ToDomain() *domain.BookingItem {
	if m == nil {
		return nil
	}
	return &domain.BookingItem{
		ID:             m.ID,
		BookingID:      m.BookingID,
		TicketTypeID:   m.TicketTypeID,
		Quantity:       m.Quantity,
		UnitPriceMinor: m.UnitPriceMinor,
		LineTotalMinor: m.LineTotalMinor,
		CreatedAt:      m.CreatedAt,
	}
}
