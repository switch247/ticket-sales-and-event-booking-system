package domain

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
)

// TicketTypeStatus controls whether a ticket type can be sold.
type TicketTypeStatus string

const (
	TicketTypeActive   TicketTypeStatus = "active"
	TicketTypeInactive TicketTypeStatus = "inactive"
)

// TicketType is a priced inventory bucket belonging to an event.
type TicketType struct {
	ID            uuid.UUID
	EventID       uuid.UUID
	Name          string
	Description   *string
	PriceMinor    int64
	Currency      string
	QuantityTotal int
	QuantitySold  int
	SaleStart     time.Time
	SaleEnd       time.Time
	MaxPerOrder   int
	Status        TicketTypeStatus
	SortOrder     int
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

// Remaining returns unsold inventory.
func (t *TicketType) Remaining() int {
	return t.QuantityTotal - t.QuantitySold
}

// IsOnSale reports whether the ticket type is active and inside its sale window.
func (t *TicketType) IsOnSale(now time.Time) bool {
	return t.Status == TicketTypeActive &&
		!now.Before(t.SaleStart) &&
		!now.After(t.SaleEnd) &&
		t.Remaining() > 0
}

// ValidateQuantity checks purchase quantity against inventory and per-order limits.
func (t *TicketType) ValidateQuantity(quantity int) error {
	if quantity <= 0 {
		return NewBadRequest("quantity must be greater than zero")
	}
	if quantity > t.MaxPerOrder {
		return NewBadRequest("quantity exceeds the maximum allowed per purchase")
	}
	if quantity > t.Remaining() {
		return NewConflict("ticket_type", "not enough tickets remaining")
	}
	return nil
}

// ErrInvalidSaleWindow indicates a sale outside the configured window.
var ErrInvalidSaleWindow = errors.New("ticket sales are not open")

// TicketTypeRepository is the persistence contract for ticket types.
type TicketTypeRepository interface {
	Create(ctx context.Context, ticketType *TicketType) error
	FindByID(ctx context.Context, id uuid.UUID) (*TicketType, error)
	ListByEvent(ctx context.Context, eventID uuid.UUID) ([]*TicketType, error)
	Update(ctx context.Context, ticketType *TicketType) error
}
