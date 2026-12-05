package domain

import (
	"context"
	"time"

	"github.com/google/uuid"
)

// EventCategory is the public classification of an event.
type EventCategory string

const (
	CategoryConcert    EventCategory = "concert"
	CategoryConference EventCategory = "conference"
	CategoryWorkshop   EventCategory = "workshop"
	CategorySports     EventCategory = "sports"
	CategoryFestival   EventCategory = "festival"
	CategoryOther      EventCategory = "other"
)

func (c EventCategory) IsValid() bool {
	switch c {
	case CategoryConcert, CategoryConference, CategoryWorkshop, CategorySports, CategoryFestival, CategoryOther:
		return true
	default:
		return false
	}
}

// EventStatus controls whether an event is visible and sellable.
type EventStatus string

const (
	EventDraft     EventStatus = "draft"
	EventPublished EventStatus = "published"
	EventCancelled EventStatus = "cancelled"
)

// Event is an organizer-owned event with one or more ticket types.
type Event struct {
	ID              uuid.UUID
	OrganizerID     uuid.UUID
	Title           string
	Slug            string
	Description     string
	Category        EventCategory
	Venue           string
	City            string
	Country         string
	LocationURL     *string
	StartAt         time.Time
	EndAt           time.Time
	Timezone        string
	Currency        string // settlement currency for the event (e.g. ETB, USD, EUR)
	CoverImageURL   *string
	IsFeatured      bool
	FeaturedUntil   *time.Time
	IsTrending      bool
	PopularityScore int64
	MinAge          int
	Tags            []string
	ShortCode       *string
	Status          EventStatus
	PublishedAt     *time.Time
	CancelledAt     *time.Time
	CreatedBy       uuid.UUID
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

// CanEdit reports whether event content may still be changed.
func (e *Event) CanEdit() bool {
	return e.Status != EventCancelled
}

// IsSellable reports whether tickets may be sold for the event.
func (e *Event) IsSellable(now time.Time) bool {
	return e.Status == EventPublished && now.Before(e.EndAt)
}

// IsExpired reports whether the event end time has passed.
func (e *Event) IsExpired(now time.Time) bool {
	return !now.Before(e.EndAt)
}

// IsActivelyFeatured reports whether the event is currently featured (unexpired).
func (e *Event) IsActivelyFeatured(now time.Time) bool {
	if !e.IsFeatured {
		return false
	}
	return e.FeaturedUntil == nil || e.FeaturedUntil.After(now)
}

// EventFilter is the public catalog query.
type EventFilter struct {
	Search         string
	Category       EventCategory
	From           *time.Time
	To             *time.Time
	MinPriceMinor  *int64
	MaxPriceMinor  *int64
	AgeLimit       *int
	Sort           string
	IncludeExpired bool
	Page           int
	Limit          int
}

// EventRepository is the persistence contract for events.
type EventRepository interface {
	Create(ctx context.Context, event *Event) error
	FindByID(ctx context.Context, id uuid.UUID) (*Event, error)
	FindBySlug(ctx context.Context, slug string) (*Event, error)
	Update(ctx context.Context, event *Event) error
	Delete(ctx context.Context, id uuid.UUID) error
	ListPublished(ctx context.Context, filter EventFilter) ([]*Event, int64, error)
	ListByOrganizer(ctx context.Context, organizerID uuid.UUID, filter EventFilter) ([]*Event, int64, error)
	CanPublish(ctx context.Context, eventID, organizerID uuid.UUID) (*Event, error)
	CanCancel(ctx context.Context, eventID, organizerID uuid.UUID) (*Event, error)
	ExpirePastEvents(ctx context.Context, now time.Time) (int64, error)
	RefreshTrendingScores(ctx context.Context, topN int) error
}
