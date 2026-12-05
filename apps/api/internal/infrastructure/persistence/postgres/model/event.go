package model

import (
	"time"

	"github.com/google/uuid"
	"github.com/switch247/ticket-sales-and-event-booking-system/api/internal/domain"
)

// EventModel represents the persistence schema for events in PostgreSQL.
type EventModel struct {
	ID              uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	OrganizerID     uuid.UUID  `gorm:"type:uuid;not null;index"`
	Title           string     `gorm:"type:varchar(200);not null"`
	Slug            string     `gorm:"type:varchar(220);not null;uniqueIndex"`
	Description     string     `gorm:"type:text;not null;default:''"`
	Category        string     `gorm:"type:varchar(20);not null;default:'other'"`
	Venue           string     `gorm:"type:varchar(255);not null"`
	City            string     `gorm:"type:varchar(120);not null;default:'Addis Ababa'"`
	Country         string     `gorm:"type:varchar(120);not null;default:'Ethiopia'"`
	LocationURL     *string    `gorm:"type:text"`
	StartAt         time.Time  `gorm:"type:timestamptz;not null"`
	EndAt           time.Time  `gorm:"type:timestamptz;not null"`
	Timezone        string     `gorm:"type:varchar(64);not null;default:'Africa/Addis_Ababa'"`
	Currency        string     `gorm:"type:char(3);not null;default:'ETB'"`
	CoverImageURL   *string    `gorm:"type:text"`
	IsFeatured      bool       `gorm:"not null;default:false"`
	FeaturedUntil   *time.Time `gorm:"type:timestamptz"`
	IsTrending      bool       `gorm:"not null;default:false"`
	PopularityScore int64      `gorm:"not null;default:0"`
	MinAge          int        `gorm:"not null;default:0"`
	Tags            []string   `gorm:"type:jsonb;serializer:json;not null;default:'[]'"`
	ShortCode       *string    `gorm:"type:varchar(16)"`
	Status          string     `gorm:"type:varchar(20);not null;default:'draft';index"`
	PublishedAt     *time.Time `gorm:"type:timestamptz"`
	CancelledAt     *time.Time `gorm:"type:timestamptz"`
	CreatedBy       uuid.UUID  `gorm:"type:uuid;not null"`
	CreatedAt       time.Time  `gorm:"type:timestamptz;not null"`
	UpdatedAt       time.Time  `gorm:"type:timestamptz;not null"`
}

func (EventModel) TableName() string {
	return "events"
}

// ToDomain maps the GORM persistence model to the pure business domain entity.
func (m *EventModel) ToDomain() *domain.Event {
	if m == nil {
		return nil
	}
	return &domain.Event{
		ID:              m.ID,
		OrganizerID:     m.OrganizerID,
		Title:           m.Title,
		Slug:            m.Slug,
		Description:     m.Description,
		Category:        domain.EventCategory(m.Category),
		Venue:           m.Venue,
		City:            m.City,
		Country:         m.Country,
		LocationURL:     m.LocationURL,
		StartAt:         m.StartAt,
		EndAt:           m.EndAt,
		Timezone:        m.Timezone,
		Currency:        m.Currency,
		CoverImageURL:   m.CoverImageURL,
		IsFeatured:      m.IsFeatured,
		FeaturedUntil:   m.FeaturedUntil,
		IsTrending:      m.IsTrending,
		PopularityScore: m.PopularityScore,
		MinAge:          m.MinAge,
		Tags:            m.Tags,
		ShortCode:       m.ShortCode,
		Status:          domain.EventStatus(m.Status),
		PublishedAt:     m.PublishedAt,
		CancelledAt:     m.CancelledAt,
		CreatedBy:       m.CreatedBy,
		CreatedAt:       m.CreatedAt,
		UpdatedAt:       m.UpdatedAt,
	}
}

// FromDomainEvent creates a GORM persistence model from a domain Event entity.
func FromDomainEvent(e *domain.Event) *EventModel {
	if e == nil {
		return nil
	}
	return &EventModel{
		ID:              e.ID,
		OrganizerID:     e.OrganizerID,
		Title:           e.Title,
		Slug:            e.Slug,
		Description:     e.Description,
		Category:        string(e.Category),
		Venue:           e.Venue,
		City:            e.City,
		Country:         e.Country,
		LocationURL:     e.LocationURL,
		StartAt:         e.StartAt,
		EndAt:           e.EndAt,
		Timezone:        e.Timezone,
		Currency:        e.Currency,
		CoverImageURL:   e.CoverImageURL,
		IsFeatured:      e.IsFeatured,
		FeaturedUntil:   e.FeaturedUntil,
		IsTrending:      e.IsTrending,
		PopularityScore: e.PopularityScore,
		MinAge:          e.MinAge,
		Tags:            e.Tags,
		ShortCode:       e.ShortCode,
		Status:          string(e.Status),
		PublishedAt:     e.PublishedAt,
		CancelledAt:     e.CancelledAt,
		CreatedBy:       e.CreatedBy,
		CreatedAt:       e.CreatedAt,
		UpdatedAt:       e.UpdatedAt,
	}
}
