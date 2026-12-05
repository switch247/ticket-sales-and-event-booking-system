package domain_test

import (
	"testing"
	"time"

	"github.com/switch247/ticket-sales-and-event-booking-system/api/internal/domain"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

func TestPasswordResetToken_ExpiryAndUsage(t *testing.T) {
	token := &domain.PasswordResetToken{
		ID:        uuid.New(),
		UserID:    uuid.New(),
		ExpiresAt: time.Now().UTC().Add(1 * time.Hour),
	}
	assert.False(t, token.IsExpired())
	assert.False(t, token.IsUsed())

	now := time.Now().UTC()
	token.UsedAt = &now
	assert.True(t, token.IsUsed())

	expiredToken := &domain.PasswordResetToken{
		ID:        uuid.New(),
		UserID:    uuid.New(),
		ExpiresAt: time.Now().UTC().Add(-10 * time.Minute),
	}
	assert.True(t, expiredToken.IsExpired())
}
