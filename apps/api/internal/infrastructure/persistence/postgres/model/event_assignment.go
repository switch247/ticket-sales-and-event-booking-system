package model

import (
	"time"

	"github.com/google/uuid"
	"github.com/switch247/ticket-sales-and-event-booking-system/api/internal/domain"
)

// EventAssignmentModel represents the persistence schema for event staff assignments.
type EventAssignmentModel struct {
	ID             uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	EventID        uuid.UUID `gorm:"type:uuid;not null;index"`
	UserID         uuid.UUID `gorm:"type:uuid;not null;index"`
	AssignmentRole string    `gorm:"type:varchar(20);not null"`
	AssignedBy     uuid.UUID `gorm:"type:uuid;not null"`
	CreatedAt      time.Time `gorm:"type:timestamptz;not null"`
}

func (EventAssignmentModel) TableName() string {
	return "event_assignments"
}

// ToDomain maps the GORM persistence model to the pure business domain entity.
func (m *EventAssignmentModel) ToDomain() *domain.EventAssignment {
	if m == nil {
		return nil
	}
	return &domain.EventAssignment{
		ID:             m.ID,
		EventID:        m.EventID,
		UserID:         m.UserID,
		AssignmentRole: domain.Role(m.AssignmentRole),
		AssignedBy:     m.AssignedBy,
		CreatedAt:      m.CreatedAt,
	}
}

// FromDomainEventAssignment creates a GORM persistence model from a domain EventAssignment entity.
func FromDomainEventAssignment(a *domain.EventAssignment) *EventAssignmentModel {
	if a == nil {
		return nil
	}
	return &EventAssignmentModel{
		ID:             a.ID,
		EventID:        a.EventID,
		UserID:         a.UserID,
		AssignmentRole: string(a.AssignmentRole),
		AssignedBy:     a.AssignedBy,
		CreatedAt:      a.CreatedAt,
	}
}
