package jwt

import (
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/switch247/ticket-sales-and-event-booking-system/api/internal/domain"
)

// Claims defines custom JWT claims embedded in access tokens.
type Claims struct {
	UserID uuid.UUID   `json:"user_id"`
	Email  string      `json:"email"`
	Role   domain.Role `json:"role"`
	jwt.RegisteredClaims
}

// Manager defines the interface for generating and validating JSON Web Tokens.
type Manager interface {
	Generate(userID uuid.UUID, email string, role domain.Role, ttl time.Duration) (tokenString string, jti string, err error)
	Verify(tokenString string) (*Claims, error)
}

type jwtManager struct {
	secretKey []byte
	issuer    string
}

// NewManager initializes a new JWT manager instance.
func NewManager(secretKey string, issuer string) (Manager, error) {
	if len(secretKey) < 32 {
		return nil, errors.New("jwt secret key must be at least 32 characters long")
	}
	if issuer == "" {
		issuer = "ticketflow-api"
	}
	return &jwtManager{
		secretKey: []byte(secretKey),
		issuer:    issuer,
	}, nil
}

// Generate creates a signed HMAC-SHA256 JWT with a unique JTI.
func (m *jwtManager) Generate(userID uuid.UUID, email string, role domain.Role, ttl time.Duration) (string, string, error) {
	jti := uuid.New().String()
	now := time.Now().UTC()

	claims := Claims{
		UserID: userID,
		Email:  email,
		Role:   role,
		RegisteredClaims: jwt.RegisteredClaims{
			ID:        jti,
			Issuer:    m.issuer,
			Subject:   userID.String(),
			IssuedAt:  jwt.NewNumericDate(now),
			NotBefore: jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(ttl)),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString(m.secretKey)
	if err != nil {
		return "", "", fmt.Errorf("failed to sign jwt: %w", err)
	}

	return tokenString, jti, nil
}

// Verify decodes and validates the signature and expiration of a JWT.
func (m *jwtManager) Verify(tokenString string) (*Claims, error) {
	parsedToken, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (any, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return m.secretKey, nil
	})

	if err != nil {
		if errors.Is(err, jwt.ErrTokenExpired) {
			return nil, domain.ErrExpired
		}
		return nil, domain.ErrUnauthorized
	}

	claims, ok := parsedToken.Claims.(*Claims)
	if !ok || !parsedToken.Valid {
		return nil, domain.ErrUnauthorized
	}

	return claims, nil
}
