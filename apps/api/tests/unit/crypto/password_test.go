package crypto_test

import (
	"testing"

	"github.com/switch247/ticket-sales-and-event-booking-system/api/pkg/crypto"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestHashAndComparePassword(t *testing.T) {
	password := "SecureP@ssw0rd!123"

	hash, err := crypto.HashPassword(password)
	require.NoError(t, err)
	assert.NotEmpty(t, hash)
	assert.NotEqual(t, password, hash)

	// Valid password check
	err = crypto.ComparePassword(hash, password)
	assert.NoError(t, err)

	// Wrong password check
	err = crypto.ComparePassword(hash, "wrong-password")
	assert.Error(t, err)
}

func TestRandomTokenAndHash(t *testing.T) {
	token1, err := crypto.GenerateRandomToken(32)
	require.NoError(t, err)
	assert.Len(t, token1, 64) // 32 bytes in hex = 64 characters

	token2, err := crypto.GenerateRandomToken(32)
	require.NoError(t, err)
	assert.NotEqual(t, token1, token2)

	// Deterministic token hashing
	h1 := crypto.HashToken(token1)
	h2 := crypto.HashToken(token1)
	assert.Equal(t, h1, h2)
	assert.Len(t, h1, 64) // SHA-256 hex length

	// Default length fallback when <= 0
	tokenDefault, err := crypto.GenerateRandomToken(0)
	require.NoError(t, err)
	assert.Len(t, tokenDefault, 64)

	// Oversized password error (bcrypt max password length is 72 bytes)
	hugePassword := string(make([]byte, 100))
	_, err = crypto.HashPassword(hugePassword)
	assert.Error(t, err)
}
