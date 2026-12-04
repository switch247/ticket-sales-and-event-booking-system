package model

import (
	"time"

	"github.com/brothers-it/ticket-platform/api/internal/domain"
	"github.com/google/uuid"
)

// EventModel represents the persistence schema for events in PostgreSQL.
type EventModel struct {
	ID            uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	OrganizerID   uuid.UUID  `gorm:"type:uuid;not null;index"`
	Title         string     `gorm:"type:varchar(200);not null"`
	Slug          string     `gorm:"type:varchar(220);not null;uniqueIndex"`
	Description   string     `gorm:"type:text;not null;default:''"`
	Category      string     `gorm:"type:varchar(20);not null;default:'other'"`
	Venue         string     `gorm:"type:varchar(255);not null"`
	StartAt       time.Time  `gorm:"type:timestamptz;not null"`
	EndAt         time.Time  `gorm:"type:timestamptz;not null"`
	Timezone      string     `gorm:"type:varchar(64);not null;default:'Africa/Addis_Ababa'"`
	Currency      string     `gorm:"type:char(3);not null;default:'ETB'"`
	CoverImageURL *string    `gorm:"type:text"`
	Status        string     `gorm:"type:varchar(20);not null;default:'draft';index"`
	PublishedAt   *time.Time `gorm:"type:timestamptz"`
	CancelledAt   *time.Time `gorm:"type:timestamptz"`
	CreatedBy     uuid.UUID  `gorm:"type:uuid;not null"`
	CreatedAt     time.Time  `gorm:"type:timestamptz;not null"`
	UpdatedAt     time.Time  `gorm:"type:timestamptz;not null"`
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
		ID:            m.ID,
		OrganizerID:   m.OrganizerID,
		Title:         m.Title,
		Slug:          m.Slug,
		Description:   m.Description,
		Category:      domain.EventCategory(m.Category),
		Venue:         m.Venue,
		StartAt:       m.StartAt,
		EndAt:         m.EndAt,
		Timezone:      m.Timezone,
		Currency:      m.Currency,
		CoverImageURL: m.CoverImageURL,
		Status:        domain.EventStatus(m.Status),
		PublishedAt:   m.PublishedAt,
		CancelledAt:   m.CancelledAt,
		CreatedBy:     m.CreatedBy,
		CreatedAt:     m.CreatedAt,
		UpdatedAt:     m.UpdatedAt,
	}
}

// FromDomainEvent creates a GORM persistence model from a domain Event entity.
func FromDomainEvent(e *domain.Event) *EventModel {
	if e == nil {
		return nil
	}
	return &EventModel{
		ID:            e.ID,
		OrganizerID:   e.OrganizerID,
		Title:         e.Title,
		Slug:          e.Slug,
		Description:   e.Description,
		Category:      string(e.Category),
		Venue:         e.Venue,
		StartAt:       e.StartAt,
		EndAt:         e.EndAt,
		Timezone:      e.Timezone,
		Currency:      e.Currency,
		CoverImageURL: e.CoverImageURL,
		Status:        string(e.Status),
		PublishedAt:   e.PublishedAt,
		CancelledAt:   e.CancelledAt,
		CreatedBy:     e.CreatedBy,
		CreatedAt:     e.CreatedAt,
		UpdatedAt:     e.UpdatedAt,
	}
}
