package application

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/switch247/ticket-sales-and-event-booking-system/api/internal/domain"
)

// TicketTypeUseCase exposes ticket type management for organizers and public listing.
type TicketTypeUseCase interface {
	Create(ctx context.Context, eventID, organizerID uuid.UUID, in CreateTicketTypeInput) (*domain.TicketType, error)
	Update(ctx context.Context, ticketTypeID, organizerID uuid.UUID, in UpdateTicketTypeInput) (*domain.TicketType, error)
	ListByEvent(ctx context.Context, eventID uuid.UUID) ([]*domain.TicketType, error)
	Get(ctx context.Context, ticketTypeID uuid.UUID) (*domain.TicketType, error)
}

type ticketTypeUseCase struct {
	ticketTypeRepo domain.TicketTypeRepository
	eventRepo      domain.EventRepository
}

// NewTicketTypeUseCase constructs the ticket type service.
func NewTicketTypeUseCase(ticketTypeRepo domain.TicketTypeRepository, eventRepo domain.EventRepository) TicketTypeUseCase {
	return &ticketTypeUseCase{ticketTypeRepo: ticketTypeRepo, eventRepo: eventRepo}
}

type CreateTicketTypeInput struct {
	Name          string
	Description   *string
	PriceMinor    int64
	Currency      string
	QuantityTotal int
	SaleStart     time.Time
	SaleEnd       time.Time
	MaxPerOrder   int
	SortOrder     int
}

type UpdateTicketTypeInput struct {
	Name          *string
	Description   *string
	PriceMinor    *int64
	Currency      *string
	QuantityTotal *int
	SaleStart     *time.Time
	SaleEnd       *time.Time
	MaxPerOrder   *int
	Status        *domain.TicketTypeStatus
	SortOrder     *int
}

func (t *ticketTypeUseCase) Create(ctx context.Context, eventID, organizerID uuid.UUID, in CreateTicketTypeInput) (*domain.TicketType, error) {
	if strings.TrimSpace(in.Name) == "" {
		return nil, domain.NewValidation(map[string]string{"name": "name is required"})
	}
	if in.PriceMinor < 0 {
		return nil, domain.NewValidation(map[string]string{"price_minor": "price must be non-negative"})
	}
	if in.QuantityTotal <= 0 {
		return nil, domain.NewValidation(map[string]string{"quantity_total": "quantity must be greater than zero"})
	}
	if !in.SaleEnd.After(in.SaleStart) {
		return nil, domain.NewValidation(map[string]string{"sale_end": "sale end must be after sale start"})
	}
	if in.Currency == "" {
		in.Currency = "ETB"
	}
	if in.MaxPerOrder <= 0 {
		in.MaxPerOrder = 10
	}

	event, err := t.eventRepo.FindByID(ctx, eventID)
	if err != nil {
		return nil, err
	}
	if event.OrganizerID != organizerID {
		return nil, domain.NewForbidden("you do not own this event")
	}
	if event.Status == domain.EventCancelled {
		return nil, domain.NewConflict("event", "cannot add ticket types to a cancelled event")
	}

	ticketType := &domain.TicketType{
		ID:            uuid.New(),
		EventID:       eventID,
		Name:          strings.TrimSpace(in.Name),
		Description:   in.Description,
		PriceMinor:    in.PriceMinor,
		Currency:      in.Currency,
		QuantityTotal: in.QuantityTotal,
		QuantitySold:  0,
		SaleStart:     in.SaleStart,
		SaleEnd:       in.SaleEnd,
		MaxPerOrder:   in.MaxPerOrder,
		Status:        domain.TicketTypeActive,
		SortOrder:     in.SortOrder,
		CreatedAt:     time.Now().UTC(),
		UpdatedAt:     time.Now().UTC(),
	}

	if err := t.ticketTypeRepo.Create(ctx, ticketType); err != nil {
		if errors.Is(err, domain.ErrConflict) {
			return nil, domain.NewConflict("ticket_type", "a ticket type with this name already exists for this event")
		}
		return nil, err
	}
	return ticketType, nil
}

func (t *ticketTypeUseCase) Update(ctx context.Context, ticketTypeID, organizerID uuid.UUID, in UpdateTicketTypeInput) (*domain.TicketType, error) {
	ticketType, err := t.ticketTypeRepo.FindByID(ctx, ticketTypeID)
	if err != nil {
		return nil, err
	}
	event, err := t.eventRepo.FindByID(ctx, ticketType.EventID)
	if err != nil {
		return nil, err
	}
	if event.OrganizerID != organizerID {
		return nil, domain.NewForbidden("you do not own this event")
	}
	if event.Status == domain.EventCancelled {
		return nil, domain.NewConflict("event", "cannot update ticket types for a cancelled event")
	}

	if in.Name != nil {
		if strings.TrimSpace(*in.Name) == "" {
			return nil, domain.NewValidation(map[string]string{"name": "name is required"})
		}
		ticketType.Name = *in.Name
	}
	if in.Description != nil {
		ticketType.Description = in.Description
	}
	if in.PriceMinor != nil {
		if *in.PriceMinor < 0 {
			return nil, domain.NewValidation(map[string]string{"price_minor": "price must be non-negative"})
		}
		ticketType.PriceMinor = *in.PriceMinor
	}
	if in.Currency != nil {
		ticketType.Currency = *in.Currency
	}
	if in.QuantityTotal != nil {
		if *in.QuantityTotal <= 0 {
			return nil, domain.NewValidation(map[string]string{"quantity_total": "quantity must be greater than zero"})
		}
		if *in.QuantityTotal < ticketType.QuantitySold {
			return nil, domain.NewValidation(map[string]string{"quantity_total": "cannot reduce total below sold count"})
		}
		ticketType.QuantityTotal = *in.QuantityTotal
	}
	if in.SaleStart != nil {
		ticketType.SaleStart = *in.SaleStart
	}
	if in.SaleEnd != nil {
		ticketType.SaleEnd = *in.SaleEnd
	}
	if !ticketType.SaleEnd.After(ticketType.SaleStart) {
		return nil, domain.NewValidation(map[string]string{"sale_end": "sale end must be after sale start"})
	}
	if in.MaxPerOrder != nil {
		if *in.MaxPerOrder <= 0 {
			return nil, domain.NewValidation(map[string]string{"max_per_order": "max per order must be greater than zero"})
		}
		ticketType.MaxPerOrder = *in.MaxPerOrder
	}
	if in.Status != nil {
		ticketType.Status = *in.Status
	}
	if in.SortOrder != nil {
		ticketType.SortOrder = *in.SortOrder
	}
	ticketType.UpdatedAt = time.Now().UTC()

	if err := t.ticketTypeRepo.Update(ctx, ticketType); err != nil {
		return nil, err
	}
	return ticketType, nil
}

func (t *ticketTypeUseCase) ListByEvent(ctx context.Context, eventID uuid.UUID) ([]*domain.TicketType, error) {
	return t.ticketTypeRepo.ListByEvent(ctx, eventID)
}

func (t *ticketTypeUseCase) Get(ctx context.Context, ticketTypeID uuid.UUID) (*domain.TicketType, error) {
	return t.ticketTypeRepo.FindByID(ctx, ticketTypeID)
}
