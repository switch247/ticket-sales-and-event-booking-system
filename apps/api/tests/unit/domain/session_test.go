package domain_test

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/switch247/ticket-sales-and-event-booking-system/api/internal/domain"
)

func TestSession_IsExpired(t *testing.T) {
	activeSession := &domain.Session{
		ID:        uuid.New(),
		UserID:    uuid.New(),
		ExpiresAt: time.Now().UTC().Add(1 * time.Hour),
	}
	assert.False(t, activeSession.IsExpired())

	expiredSession := &domain.Session{
		ID:        uuid.New(),
		UserID:    uuid.New(),
		ExpiresAt: time.Now().UTC().Add(-1 * time.Hour),
	}
	assert.True(t, expiredSession.IsExpired())
}
