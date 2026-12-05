package model

import (
	"time"

	"github.com/google/uuid"
	"github.com/switch247/ticket-sales-and-event-booking-system/api/internal/domain"
)

// PasswordResetTokenModel represents the persistence schema for password recovery tokens.
type PasswordResetTokenModel struct {
	ID        uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	UserID    uuid.UUID  `gorm:"type:uuid;not null;index"`
	TokenHash string     `gorm:"type:varchar(255);not null;uniqueIndex"`
	ExpiresAt time.Time  `gorm:"type:timestamptz;not null;index"`
	UsedAt    *time.Time `gorm:"type:timestamptz"`
	CreatedAt time.Time  `gorm:"type:timestamptz;not null"`
}

func (PasswordResetTokenModel) TableName() string {
	return "password_reset_tokens"
}

// ToDomain maps the persistence model to the pure domain PasswordResetToken entity.
func (m *PasswordResetTokenModel) ToDomain() *domain.PasswordResetToken {
	if m == nil {
		return nil
	}

	return &domain.PasswordResetToken{
		ID:        m.ID,
		UserID:    m.UserID,
		TokenHash: m.TokenHash,
		ExpiresAt: m.ExpiresAt,
		UsedAt:    m.UsedAt,
		CreatedAt: m.CreatedAt,
	}
}

// FromDomainPasswordResetToken converts a domain PasswordResetToken entity into a GORM model.
func FromDomainPasswordResetToken(t *domain.PasswordResetToken) *PasswordResetTokenModel {
	if t == nil {
		return nil
	}

	return &PasswordResetTokenModel{
		ID:        t.ID,
		UserID:    t.UserID,
		TokenHash: t.TokenHash,
		ExpiresAt: t.ExpiresAt,
		UsedAt:    t.UsedAt,
		CreatedAt: t.CreatedAt,
	}
}
