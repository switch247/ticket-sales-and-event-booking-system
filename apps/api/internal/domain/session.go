package domain

import (
	"context"
	"time"

	"github.com/google/uuid"
)

// Session represents an active authenticated user session with a rotated refresh token.
type Session struct {
	ID        uuid.UUID
	UserID    uuid.UUID
	TokenHash string // bcrypt hash of refresh token
	UserAgent string
	IPAddress string
	ExpiresAt time.Time
	CreatedAt time.Time
}

// IsExpired checks if the session validity window has passed.
func (s *Session) IsExpired() bool {
	return time.Now().UTC().After(s.ExpiresAt)
}

// SessionRepository specifies the persistence operations for user sessions.
type SessionRepository interface {
	Create(ctx context.Context, session *Session) error
	FindByTokenHash(ctx context.Context, tokenHash string) (*Session, error)
	DeleteByID(ctx context.Context, id uuid.UUID) error
	DeleteByUserID(ctx context.Context, userID uuid.UUID) error
	DeleteByTokenHash(ctx context.Context, tokenHash string) error
}
