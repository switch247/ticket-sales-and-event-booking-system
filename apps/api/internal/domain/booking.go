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
	Tickets          []*Ticket
	TicketsTotal     int64
	TicketsCheckedIn int64
	CheckoutURL      *string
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
	ListPaidOnlineByEvent(ctx context.Context, eventID uuid.UUID) ([]*Booking, error)
	ListItemsByBooking(ctx context.Context, bookingID uuid.UUID) ([]*BookingItem, error)
}

// BookingTxRepository encapsulates atomic database transactions and row-locking
// operations for booking, payment, check-in, POS, refund, and expiration flows.
type BookingTxRepository interface {
	SettingsRepo() PlatformSettingsRepository
	PaymentRepo() PaymentRepository
	OrganizerRepo() OrganizerRepository
	UserRepo() UserRepository
	FindByIdempotencyKey(ctx context.Context, key string) (*Booking, error)
	CreateOnlineBookingTx(ctx context.Context, ticketTypeID uuid.UUID, quantity int, booking *Booking, items []*BookingItem) error
	RecordPaymentAttempt(ctx context.Context, p *Payment) error
	CompletePaymentTx(ctx context.Context, bookingID, organizerID uuid.UUID, payment *Payment, now time.Time, ticketGen func() (ticketNumber, qrToken string, err error)) (*Booking, error)
	CheckInTicketTx(ctx context.Context, ticketID, scannerID uuid.UUID, method CheckInMethod, now time.Time) (*Ticket, error)
	CreatePOSSaleTx(ctx context.Context, ticketTypeID uuid.UUID, quantity int, organizerID uuid.UUID, booking *Booking, items []*BookingItem, payment *Payment, tickets []*Ticket) error
	RefundBookingTx(ctx context.Context, bookingID, organizerID uuid.UUID, now time.Time) (*Booking, error)
	ReleaseExpiredBookingTx(ctx context.Context, bookingID uuid.UUID, now time.Time) (bool, error)
}
