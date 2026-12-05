package model

import (
	"time"

	"github.com/google/uuid"
	"github.com/switch247/ticket-sales-and-event-booking-system/api/internal/domain"
)

// SessionModel represents the persistence schema for active refresh token sessions.
type SessionModel struct {
	ID        uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	UserID    uuid.UUID `gorm:"type:uuid;not null;index"`
	TokenHash string    `gorm:"type:varchar(255);not null;uniqueIndex"`
	UserAgent string    `gorm:"type:text"`
	IPAddress string    `gorm:"type:varchar(45)"`
	ExpiresAt time.Time `gorm:"type:timestamptz;not null;index"`
	CreatedAt time.Time `gorm:"type:timestamptz;not null"`
}

func (SessionModel) TableName() string {
	return "sessions"
}

// ToDomain maps the persistence model to the pure domain Session entity.
func (m *SessionModel) ToDomain() *domain.Session {
	if m == nil {
		return nil
	}

	return &domain.Session{
		ID:        m.ID,
		UserID:    m.UserID,
		TokenHash: m.TokenHash,
		UserAgent: m.UserAgent,
		IPAddress: m.IPAddress,
		ExpiresAt: m.ExpiresAt,
		CreatedAt: m.CreatedAt,
	}
}

// FromDomainSession converts a domain Session entity into a GORM model.
func FromDomainSession(s *domain.Session) *SessionModel {
	if s == nil {
		return nil
	}

	return &SessionModel{
		ID:        s.ID,
		UserID:    s.UserID,
		TokenHash: s.TokenHash,
		UserAgent: s.UserAgent,
		IPAddress: s.IPAddress,
		ExpiresAt: s.ExpiresAt,
		CreatedAt: s.CreatedAt,
	}
}
