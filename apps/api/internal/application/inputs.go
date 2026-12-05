package application

import (
	"github.com/google/uuid"
	"github.com/switch247/ticket-sales-and-event-booking-system/api/internal/domain"
)

// SignupInput encapsulates the required parameters for registering a new user.
type SignupInput struct {
	Name               string
	Email              string
	Password           string
	Role               domain.Role
	BusinessName       string
	BusinessPhone      *string
	TaxID              *string
	Description        *string
	VerificationDocURL *string
	UserAgent          string
	IPAddress          string
}

// LoginInput contains credentials for user authentication.
type LoginInput struct {
	Email     string
	Password  string
	UserAgent string
	IPAddress string
}

// AuthResult holds authentication output including domain user and issued tokens.
type AuthResult struct {
	User            *domain.User
	AccessToken     string
	AccessExpiresIn int // in seconds
	RefreshToken    string
	SessionID       uuid.UUID
}

// ResetPasswordInput contains recovery parameters for resetting credentials.
type ResetPasswordInput struct {
	Token       string
	NewPassword string
}

// ChangePasswordInput contains parameters for updating an active user's credentials.
type ChangePasswordInput struct {
	UserID          uuid.UUID
	CurrentPassword string
	NewPassword     string
}

// UpdateMeInput holds editable profile fields.
type UpdateMeInput struct {
	Name            string
	Phone           *string
	PreferredLocale *string
}
