package application

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/brothers-it/ticket-platform/api/internal/domain"
	"github.com/google/uuid"
)

// EventUseCase exposes event lifecycle operations for organizers and the public catalog.
type EventUseCase interface {
	Create(ctx context.Context, organizerID, createdBy uuid.UUID, in CreateEventInput) (*domain.Event, error)
	Publish(ctx context.Context, eventID, organizerID uuid.UUID) (*domain.Event, error)
	Cancel(ctx context.Context, eventID, organizerID uuid.UUID) (*domain.Event, error)
	AdminCancel(ctx context.Context, eventID uuid.UUID) (*domain.Event, error)
	AdminSetFeatured(ctx context.Context, eventID uuid.UUID, isFeatured bool, featuredUntil *time.Time) (*domain.Event, error)
	Get(ctx context.Context, eventID uuid.UUID) (*domain.Event, error)
	GetBySlug(ctx context.Context, slug string) (*domain.Event, error)
	ListPublished(ctx context.Context, filter domain.EventFilter) ([]*domain.Event, int64, error)
	ListByOrganizer(ctx context.Context, organizerID uuid.UUID, filter domain.EventFilter) ([]*domain.Event, int64, error)
	Update(ctx context.Context, eventID, organizerID uuid.UUID, in UpdateEventInput) (*domain.Event, error)
}

type eventUseCase struct {
	eventRepo domain.EventRepository
}

// NewEventUseCase constructs the event service.
func NewEventUseCase(eventRepo domain.EventRepository) EventUseCase {
	return &eventUseCase{eventRepo: eventRepo}
}

type CreateEventInput struct {
	Title       string
	Slug        string
	Description string
	Category    domain.EventCategory
	Venue       string
	StartAt     time.Time
	EndAt       time.Time
	Timezone    string
	Currency    string
	CoverImage  *string
}

type UpdateEventInput struct {
	Title       *string
	Description *string
	Category    *domain.EventCategory
	Venue       *string
	StartAt     *time.Time
	EndAt       *time.Time
	Timezone    *string
	Currency    *string
	CoverImage  *string
}

func (e *eventUseCase) Create(ctx context.Context, organizerID, createdBy uuid.UUID, in CreateEventInput) (*domain.Event, error) {
	if strings.TrimSpace(in.Title) == "" {
		return nil, domain.NewValidation(map[string]string{"title": "title is required"})
	}
	if strings.TrimSpace(in.Slug) == "" {
		return nil, domain.NewValidation(map[string]string{"slug": "slug is required"})
	}
	if strings.TrimSpace(in.Venue) == "" {
		return nil, domain.NewValidation(map[string]string{"venue": "venue is required"})
	}
	if !in.Category.IsValid() {
		return nil, domain.NewValidation(map[string]string{"category": "invalid category"})
	}
	if !in.EndAt.After(in.StartAt) {
		return nil, domain.NewValidation(map[string]string{"end_at": "end must be after start"})
	}
	if in.Timezone == "" {
		in.Timezone = "Africa/Addis_Ababa"
	}
	currency := strings.TrimSpace(in.Currency)
	if currency == "" {
		currency = "ETB"
	} else if len(currency) != 3 {
		return nil, domain.NewValidation(map[string]string{"currency": "currency must be a 3-letter ISO code"})
	}

	event := &domain.Event{
		ID:            uuid.New(),
		OrganizerID:   organizerID,
		Title:         strings.TrimSpace(in.Title),
		Slug:          strings.TrimSpace(in.Slug),
		Description:   strings.TrimSpace(in.Description),
		Category:      in.Category,
		Venue:         strings.TrimSpace(in.Venue),
		StartAt:       in.StartAt,
		EndAt:         in.EndAt,
		Timezone:      in.Timezone,
		Currency:      currency,
		CoverImageURL: in.CoverImage,
		Status:        domain.EventDraft,
		CreatedBy:     createdBy,
		CreatedAt:     time.Now().UTC(),
		UpdatedAt:     time.Now().UTC(),
	}

	if err := e.eventRepo.Create(ctx, event); err != nil {
		if errors.Is(err, domain.ErrConflict) {
			return nil, domain.NewConflict("event", "an event with this slug already exists")
		}
		return nil, err
	}
	return event, nil
}

func (e *eventUseCase) Publish(ctx context.Context, eventID, organizerID uuid.UUID) (*domain.Event, error) {
	event, err := e.eventRepo.CanPublish(ctx, eventID, organizerID)
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	event.Status = domain.EventPublished
	event.PublishedAt = &now
	if err := e.eventRepo.Update(ctx, event); err != nil {
		return nil, err
	}
	return event, nil
}

func (e *eventUseCase) Cancel(ctx context.Context, eventID, organizerID uuid.UUID) (*domain.Event, error) {
	event, err := e.eventRepo.CanCancel(ctx, eventID, organizerID)
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	event.Status = domain.EventCancelled
	event.CancelledAt = &now
	if err := e.eventRepo.Update(ctx, event); err != nil {
		return nil, err
	}
	return event, nil
}

func (e *eventUseCase) AdminCancel(ctx context.Context, eventID uuid.UUID) (*domain.Event, error) {
	event, err := e.eventRepo.FindByID(ctx, eventID)
	if err != nil {
		return nil, err
	}
	if event.Status == domain.EventCancelled {
		return nil, domain.NewConflict("event", "event is already cancelled")
	}
	now := time.Now().UTC()
	event.Status = domain.EventCancelled
	event.CancelledAt = &now
	if err := e.eventRepo.Update(ctx, event); err != nil {
		return nil, err
	}
	return event, nil
}

func (e *eventUseCase) AdminSetFeatured(ctx context.Context, eventID uuid.UUID, isFeatured bool, featuredUntil *time.Time) (*domain.Event, error) {
	event, err := e.eventRepo.FindByID(ctx, eventID)
	if err != nil {
		return nil, err
	}
	event.IsFeatured = isFeatured
	if isFeatured {
		event.FeaturedUntil = featuredUntil
	} else {
		event.FeaturedUntil = nil
	}
	event.UpdatedAt = time.Now().UTC()
	if err := e.eventRepo.Update(ctx, event); err != nil {
		return nil, err
	}
	return event, nil
}

func (e *eventUseCase) Get(ctx context.Context, eventID uuid.UUID) (*domain.Event, error) {
	return e.eventRepo.FindByID(ctx, eventID)
}

func (e *eventUseCase) GetBySlug(ctx context.Context, slug string) (*domain.Event, error) {
	return e.eventRepo.FindBySlug(ctx, slug)
}

func (e *eventUseCase) ListPublished(ctx context.Context, filter domain.EventFilter) ([]*domain.Event, int64, error) {
	return e.eventRepo.ListPublished(ctx, filter)
}

func (e *eventUseCase) ListByOrganizer(ctx context.Context, organizerID uuid.UUID, filter domain.EventFilter) ([]*domain.Event, int64, error) {
	return e.eventRepo.ListByOrganizer(ctx, organizerID, filter)
}

func (e *eventUseCase) Update(ctx context.Context, eventID, organizerID uuid.UUID, in UpdateEventInput) (*domain.Event, error) {
	event, err := e.eventRepo.FindByID(ctx, eventID)
	if err != nil {
		return nil, err
	}
	if event.OrganizerID != organizerID {
		return nil, domain.NewForbidden("you do not own this event")
	}
	if event.Status == domain.EventCancelled {
		return nil, domain.NewConflict("event", "cannot update a cancelled event")
	}

	if in.Title != nil {
		if strings.TrimSpace(*in.Title) == "" {
			return nil, domain.NewValidation(map[string]string{"title": "title is required"})
		}
		event.Title = *in.Title
	}
	if in.Description != nil {
		event.Description = *in.Description
	}
	if in.Category != nil {
		if !in.Category.IsValid() {
			return nil, domain.NewValidation(map[string]string{"category": "invalid category"})
		}
		event.Category = *in.Category
	}
	if in.Venue != nil {
		if strings.TrimSpace(*in.Venue) == "" {
			return nil, domain.NewValidation(map[string]string{"venue": "venue is required"})
		}
		event.Venue = *in.Venue
	}
	if in.StartAt != nil {
		event.StartAt = *in.StartAt
	}
	if in.EndAt != nil {
		event.EndAt = *in.EndAt
	}
	if !event.EndAt.After(event.StartAt) {
		return nil, domain.NewValidation(map[string]string{"end_at": "end must be after start"})
	}
	if in.Timezone != nil {
		event.Timezone = *in.Timezone
	}
	if in.Currency != nil {
		c := strings.TrimSpace(*in.Currency)
		if c != "" && len(c) != 3 {
			return nil, domain.NewValidation(map[string]string{"currency": "currency must be a 3-letter ISO code"})
		}
		if c == "" {
			c = "ETB"
		}
		event.Currency = c
	}
	if in.CoverImage != nil {
		event.CoverImageURL = in.CoverImage
	}
	event.UpdatedAt = time.Now().UTC()

	if err := e.eventRepo.Update(ctx, event); err != nil {
		if errors.Is(err, domain.ErrConflict) {
			return nil, domain.NewConflict("event", "an event with this slug already exists")
		}
		return nil, err
	}
	return event, nil
}
