package jwt_test

import (
	"testing"
	"time"

	jwt5 "github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/switch247/ticket-sales-and-event-booking-system/api/internal/domain"
	"github.com/switch247/ticket-sales-and-event-booking-system/api/internal/infrastructure/jwt"
)

func TestJWTManager_GenerateAndVerify(t *testing.T) {
	secret := "a-very-long-secret-key-that-is-at-least-32-bytes-long"
	issuer := "ticketflow-test"

	mgr, err := jwt.NewManager(secret, issuer)
	require.NoError(t, err)

	userID := uuid.New()
	email := "chef@test.local"
	role := domain.RoleOrganizer

	tokenStr, jti, err := mgr.Generate(userID, email, role, 1*time.Hour)
	require.NoError(t, err)
	assert.NotEmpty(t, tokenStr)
	assert.NotEmpty(t, jti)

	// Verify valid token
	claims, err := mgr.Verify(tokenStr)
	require.NoError(t, err)
	assert.Equal(t, userID, claims.UserID)
	assert.Equal(t, email, claims.Email)
	assert.Equal(t, role, claims.Role)
	assert.Equal(t, jti, claims.ID)
	assert.Equal(t, issuer, claims.Issuer)

	// Verify expired token
	expiredToken, _, err := mgr.Generate(userID, email, role, -1*time.Minute)
	require.NoError(t, err)

	_, err = mgr.Verify(expiredToken)
	assert.Error(t, err)
	assert.ErrorIs(t, err, domain.ErrExpired)

	// Verify tampered token
	_, err = mgr.Verify(tokenStr + "corrupted")
	assert.Error(t, err)
	assert.ErrorIs(t, err, domain.ErrUnauthorized)
}

func TestJWTManager_InvalidSecretLength(t *testing.T) {
	_, err := jwt.NewManager("short-key", "issuer")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "at least 32 characters")
}

func TestJWTManager_DefaultIssuer(t *testing.T) {
	mgr, err := jwt.NewManager("a-very-long-secret-key-that-is-at-least-32-bytes-long", "")
	require.NoError(t, err)

	tokenStr, _, err := mgr.Generate(uuid.New(), "test@default.com", domain.RoleAttendee, time.Hour)
	require.NoError(t, err)

	claims, err := mgr.Verify(tokenStr)
	require.NoError(t, err)
	assert.Equal(t, "ticketflow-api", claims.Issuer)
}

func TestJWTManager_MalformedToken(t *testing.T) {
	mgr, err := jwt.NewManager("a-very-long-secret-key-that-is-at-least-32-bytes-long", "test")
	require.NoError(t, err)

	_, err = mgr.Verify("")
	assert.ErrorIs(t, err, domain.ErrUnauthorized)

	_, err = mgr.Verify("not.enough.parts.really")
	assert.ErrorIs(t, err, domain.ErrUnauthorized)
}

func TestJWTManager_NonHMACAlgorithm(t *testing.T) {
	mgr, err := jwt.NewManager("a-very-long-secret-key-that-is-at-least-32-bytes-long", "test")
	require.NoError(t, err)

	claims := jwt.Claims{
		UserID: uuid.New(),
		Email:  "none@test.local",
		Role:   domain.RoleAttendee,
	}
	token := jwt5.NewWithClaims(jwt5.SigningMethodNone, claims)
	tokenStr, _ := token.SignedString(jwt5.UnsafeAllowNoneSignatureType)

	_, err = mgr.Verify(tokenStr)
	assert.ErrorIs(t, err, domain.ErrUnauthorized)
}
