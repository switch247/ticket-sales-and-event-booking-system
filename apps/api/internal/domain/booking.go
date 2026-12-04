package domain

import (
	"context"
	"time"

	"github.com/google/uuid"
)

// SalesChannel distinguishes online and point-of-sale purchases.
type SalesChannel string

const (
	ChannelOnline SalesChannel = "online"
	ChannelPOS    SalesChannel = "pos"
)

// BookingStatus tracks the lifecycle of a booking.
type BookingStatus string

const (
	BookingPending   BookingStatus = "pending"
	BookingPaid      BookingStatus = "paid"
	BookingCancelled BookingStatus = "cancelled"
	BookingExpired   BookingStatus = "expired"
	BookingRefunded  BookingStatus = "refunded"
)

// Booking is the customer purchase header. Money values are immutable snapshots.
type Booking struct {
	ID               uuid.UUID
	Reference        string
	UserID           *uuid.UUID // nil for walk-in POS customers
	EventID          uuid.UUID
	Channel          SalesChannel
	Status           BookingStatus
	SubtotalMinor    int64
	PlatformFeeMinor int64
	TotalMinor       int64
	Currency         string
	POSUserID        *uuid.UUID
	CustomerName     *string
	CustomerPhone    *string
	IdempotencyKey   *string
	ExpiresAt        *time.Time
	PaidAt           *time.Time
	CancelledAt      *time.Time
	CreatedAt        time.Time
	UpdatedAt        time.Time
}

// IsPaid reports whether tickets may be issued for the booking.
func (b *Booking) IsPaid() bool {
	return b.Status == BookingPaid
}

// BookingItem is a priced ticket-type line on a booking.
type BookingItem struct {
	ID             uuid.UUID
	BookingID      uuid.UUID
	TicketTypeID   uuid.UUID
	Quantity       int
	UnitPriceMinor int64
	LineTotalMinor int64
	CreatedAt      time.Time
}

// BookingRepository is the persistence contract for bookings.
type BookingRepository interface {
	Create(ctx context.Context, booking *Booking, items []*BookingItem) error
	FindByID(ctx context.Context, id uuid.UUID) (*Booking, error)
	ListByUser(ctx context.Context, userID uuid.UUID, page, limit int) ([]*Booking, int64, error)
	ListByEvent(ctx context.Context, eventID uuid.UUID, page, limit int) ([]*Booking, int64, error)
	// ListExpired returns pending bookings whose reservation has expired.
	ListExpired(ctx context.Context, now time.Time) ([]*Booking, error)
	ListItemsByBooking(ctx context.Context, bookingID uuid.UUID) ([]*BookingItem, error)
}
