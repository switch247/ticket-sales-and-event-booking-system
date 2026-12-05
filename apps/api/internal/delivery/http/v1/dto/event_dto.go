package dto

import (
	"time"

	"github.com/google/uuid"
	"github.com/switch247/ticket-sales-and-event-booking-system/api/internal/domain"
)

// EventResponse represents an event returned by the API.
type EventResponse struct {
	ID              uuid.UUID            `json:"id"`
	OrganizerID     uuid.UUID            `json:"organizer_id"`
	Title           string               `json:"title"`
	Slug            string               `json:"slug"`
	Description     string               `json:"description"`
	Category        domain.EventCategory `json:"category"`
	Venue           string               `json:"venue"`
	City            string               `json:"city"`
	Country         string               `json:"country"`
	LocationURL     *string              `json:"location_url,omitempty"`
	StartAt         time.Time            `json:"start_at"`
	EndAt           time.Time            `json:"end_at"`
	Timezone        string               `json:"timezone"`
	Currency        string               `json:"currency"`
	CoverImageURL   *string              `json:"cover_image_url,omitempty"`
	IsFeatured      bool                 `json:"is_featured"`
	FeaturedUntil   *time.Time           `json:"featured_until,omitempty"`
	IsTrending      bool                 `json:"is_trending"`
	PopularityScore int64                `json:"popularity_score"`
	IsExpired       bool                 `json:"is_expired"`
	MinAge          int                  `json:"min_age"`
	Tags            []string             `json:"tags,omitempty"`
	ShortCode       *string              `json:"short_code,omitempty"`
	Status          domain.EventStatus   `json:"status"`
	PublishedAt     *time.Time           `json:"published_at,omitempty"`
	CancelledAt     *time.Time           `json:"cancelled_at,omitempty"`
	CreatedBy       uuid.UUID            `json:"created_by"`
	CreatedAt       time.Time            `json:"created_at"`
	UpdatedAt       time.Time            `json:"updated_at"`
}

// ToEventResponse maps a domain event to its API representation.
func ToEventResponse(e *domain.Event) EventResponse {
	if e == nil {
		return EventResponse{}
	}
	now := time.Now().UTC()
	return EventResponse{
		ID:              e.ID,
		OrganizerID:     e.OrganizerID,
		Title:           e.Title,
		Slug:            e.Slug,
		Description:     e.Description,
		Category:        e.Category,
		Venue:           e.Venue,
		City:            e.City,
		Country:         e.Country,
		LocationURL:     e.LocationURL,
		StartAt:         e.StartAt,
		EndAt:           e.EndAt,
		Timezone:        e.Timezone,
		Currency:        e.Currency,
		CoverImageURL:   e.CoverImageURL,
		IsFeatured:      e.IsActivelyFeatured(now),
		FeaturedUntil:   e.FeaturedUntil,
		IsTrending:      e.IsTrending,
		PopularityScore: e.PopularityScore,
		IsExpired:       e.IsExpired(now),
		MinAge:          e.MinAge,
		Tags:            e.Tags,
		ShortCode:       e.ShortCode,
		Status:          e.Status,
		PublishedAt:     e.PublishedAt,
		CancelledAt:     e.CancelledAt,
		CreatedBy:       e.CreatedBy,
		CreatedAt:       e.CreatedAt,
		UpdatedAt:       e.UpdatedAt,
	}
}

// CreateEventRequest is the payload for creating an event.
type CreateEventRequest struct {
	Title       string  `json:"title" binding:"required,min=2,max=200"`
	Slug        string  `json:"slug" binding:"required,min=2,max=220"`
	Description string  `json:"description" binding:"required"`
	Category    string  `json:"category" binding:"required,oneof=concert conference workshop sports festival other"`
	Venue       string  `json:"venue" binding:"required,min=2,max=255"`
	StartAt     string  `json:"start_at" binding:"required"`
	EndAt       string  `json:"end_at" binding:"required"`
	Timezone    string  `json:"timezone" binding:"omitempty,max=64"`
	Currency    string  `json:"currency" binding:"omitempty,len=3"`
	CoverImage  *string `json:"cover_image" binding:"omitempty"`
}

// UpdateEventRequest is the payload for updating an event.
type UpdateEventRequest struct {
	Title       *string `json:"title" binding:"omitempty,min=2,max=200"`
	Description *string `json:"description" binding:"omitempty"`
	Category    *string `json:"category" binding:"omitempty,oneof=concert conference workshop sports festival other"`
	Venue       *string `json:"venue" binding:"omitempty,min=2,max=255"`
	StartAt     *string `json:"start_at" binding:"omitempty"`
	EndAt       *string `json:"end_at" binding:"omitempty"`
	Timezone    *string `json:"timezone" binding:"omitempty,max=64"`
	Currency    *string `json:"currency" binding:"omitempty,len=3"`
	CoverImage  *string `json:"cover_image" binding:"omitempty"`
}

// EventListResponse wraps paginated event results.
type EventListResponse struct {
	Items []EventResponse `json:"items"`
	Total int64           `json:"total"`
	Page  int             `json:"page"`
	Limit int             `json:"limit"`
}

// EventFilterRequest represents public catalog query parameters.
type EventFilterRequest struct {
	Search         string `form:"search"`
	Category       string `form:"category"`
	From           string `form:"from"`
	To             string `form:"to"`
	MinPrice       *int64 `form:"min_price"`
	MaxPrice       *int64 `form:"max_price"`
	AgeLimit       *int   `form:"age_limit"`
	Sort           string `form:"sort"`
	IncludeExpired bool   `form:"include_expired"`
	Page           int    `form:"page"`
	Limit          int    `form:"limit"`
}

// FeatureEventRequest sets or clears an event's time-limited featured status.
type FeatureEventRequest struct {
	IsFeatured    bool `json:"is_featured"`
	DurationHours int  `json:"duration_hours"`
}
