package application

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/switch247/ticket-sales-and-event-booking-system/api/internal/domain"
	"github.com/switch247/ticket-sales-and-event-booking-system/api/internal/worker"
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
	Delete(ctx context.Context, eventID, organizerID uuid.UUID) error
}

type eventUseCase struct {
	eventRepo       domain.EventRepository
	bookingRepo     domain.BookingRepository
	bookingUC       BookingUseCase
	userRepo        domain.UserRepository
	emailDispatcher worker.EmailDispatcher
}

// EventUseCaseOption configures optional dependencies on EventUseCase.
type EventUseCaseOption func(*eventUseCase)

// WithEventCancellationDeps enables automatic online refunds and cancellation emails when cancelling events.
func WithEventCancellationDeps(bookingRepo domain.BookingRepository, bookingUC BookingUseCase, userRepo domain.UserRepository, emailDispatcher worker.EmailDispatcher) EventUseCaseOption {
	return func(e *eventUseCase) {
		e.bookingRepo = bookingRepo
		e.bookingUC = bookingUC
		e.userRepo = userRepo
		e.emailDispatcher = emailDispatcher
	}
}

// NewEventUseCase constructs the event service.
func NewEventUseCase(eventRepo domain.EventRepository, opts ...EventUseCaseOption) EventUseCase {
	uc := &eventUseCase{eventRepo: eventRepo}
	for _, opt := range opts {
		if opt != nil {
			opt(uc)
		}
	}
	return uc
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

	coverImageURL, err := validateOptionalCoverImage(in.CoverImage)
	if err != nil {
		return nil, err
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
		CoverImageURL: coverImageURL,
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
	e.refundPaidBookingsOnCancel(ctx, event)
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
	if !event.EndAt.After(time.Now().UTC()) {
		return nil, domain.NewConflict("event", "cannot cancel an event after its end date has passed")
	}
	now := time.Now().UTC()
	event.Status = domain.EventCancelled
	event.CancelledAt = &now
	if err := e.eventRepo.Update(ctx, event); err != nil {
		return nil, err
	}
	e.refundPaidBookingsOnCancel(ctx, event)
	return event, nil
}

func (e *eventUseCase) refundPaidBookingsOnCancel(ctx context.Context, event *domain.Event) {
	if e.bookingRepo == nil || e.bookingUC == nil || event == nil {
		return
	}
	rows, err := e.bookingRepo.ListPaidOnlineByEvent(ctx, event.ID)
	if err != nil {
		return
	}
	for _, b := range rows {
		if _, err := e.bookingUC.RefundBooking(ctx, b.ID, uuid.Nil, domain.RoleAdmin); err != nil {
			continue
		}
		if b.UserID != nil && e.emailDispatcher != nil && e.userRepo != nil {
			if attendee, uErr := e.userRepo.FindByID(ctx, *b.UserID); uErr == nil && attendee.Email != "" {
				refundStr := fmt.Sprintf("%.2f %s", float64(b.TotalMinor)/100.0, b.Currency)
				_ = e.emailDispatcher.DispatchEventCancelledEmail(
					ctx,
					attendee.Email,
					attendee.Name,
					event.Title,
					event.Venue,
					event.StartAt.Format("Jan 02, 2006 15:04 MST"),
					b.Reference,
					refundStr,
				)
			}
		}
	}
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
		coverImageURL, err := validateOptionalCoverImage(in.CoverImage)
		if err != nil {
			return nil, err
		}
		event.CoverImageURL = coverImageURL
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

func (e *eventUseCase) Delete(ctx context.Context, eventID, organizerID uuid.UUID) error {
	event, err := e.eventRepo.FindByID(ctx, eventID)
	if err != nil {
		return err
	}
	if event.OrganizerID != organizerID {
		return domain.NewForbidden("you do not own this event")
	}
	if event.Status != domain.EventDraft {
		return domain.NewConflict("event", "only draft events can be deleted")
	}
	return e.eventRepo.Delete(ctx, eventID)
}

func validateOptionalCoverImage(raw *string) (*string, error) {
	if raw == nil {
		return nil, nil
	}
	trimmed := strings.TrimSpace(*raw)
	if trimmed == "" {
		return nil, nil
	}
	parsed, err := url.ParseRequestURI(trimmed)
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" {
		return nil, domain.NewValidation(map[string]string{
			"cover_image": "cover_image must be a valid http or https URL",
		})
	}
	return &trimmed, nil
}
