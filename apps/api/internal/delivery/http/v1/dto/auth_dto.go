package dto

import (
	"time"

	"github.com/google/uuid"
	"github.com/switch247/ticket-sales-and-event-booking-system/api/internal/domain"
)

// SignupRequest represents public user registration payload.
type SignupRequest struct {
	Name               string  `json:"name" binding:"required,min=2,max=150"`
	Email              string  `json:"email" binding:"required,email,max=255"`
	Password           string  `json:"password" binding:"required,min=8,max=128"`
	Role               string  `json:"role" binding:"omitempty,oneof=attendee organizer"`
	BusinessName       string  `json:"business_name" binding:"omitempty,min=2,max=200"`
	BusinessPhone      *string `json:"business_phone" binding:"omitempty,max=30"`
	TaxID              *string `json:"tax_id" binding:"omitempty,max=60"`
	Description        *string `json:"description" binding:"omitempty,max=2000"`
	VerificationDocURL *string `json:"verification_doc_url" binding:"omitempty,max=1000"`
}

// LoginRequest represents credentials for authentication.
type LoginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

// ForgotPasswordRequest contains email for password reset dispatch.
type ForgotPasswordRequest struct {
	Email string `json:"email" binding:"required,email"`
}

// ResetPasswordRequest contains reset token and new credentials.
type ResetPasswordRequest struct {
	Token       string `json:"token" binding:"required"`
	NewPassword string `json:"new_password" binding:"required,min=8,max=128"`
}

// ChangePasswordRequest represents password update payload for authenticated users.
type ChangePasswordRequest struct {
	CurrentPassword string `json:"current_password" binding:"required"`
	NewPassword     string `json:"new_password" binding:"required,min=8,max=128"`
}

// UpdateProfileRequest holds user profile update attributes.
type UpdateProfileRequest struct {
	Name            string  `json:"name" binding:"omitempty,min=2,max=150"`
	Phone           *string `json:"phone" binding:"omitempty,max=30"`
	PreferredLocale *string `json:"preferred_locale" binding:"omitempty,oneof=en am"`
}

// UserResponse represents safe user details exposed to clients.
type UserResponse struct {
	ID                 uuid.UUID         `json:"id"`
	Name               string            `json:"name"`
	Email              string            `json:"email"`
	Phone              *string           `json:"phone,omitempty"`
	Role               domain.Role       `json:"role"`
	Status             domain.UserStatus `json:"status"`
	OrganizerID        *uuid.UUID        `json:"organizer_id,omitempty"`
	MustChangePassword bool              `json:"must_change_password"`
	PreferredLocale    string            `json:"preferred_locale"`
	CreatedAt          time.Time         `json:"created_at"`
}

// AuthResponse returns session access tokens and user profile.
type AuthResponse struct {
	User        UserResponse `json:"user"`
	AccessToken string       `json:"access_token"`
	ExpiresIn   int          `json:"expires_in"` // in seconds
}

// ToUserResponse maps domain.User entity to safe UserResponse DTO.
func ToUserResponse(u *domain.User) UserResponse {
	if u == nil {
		return UserResponse{}
	}
	locale := u.PreferredLocale
	if locale == "" {
		locale = "en"
	}
	return UserResponse{
		ID:                 u.ID,
		Name:               u.Name,
		Email:              u.Email,
		Phone:              u.Phone,
		Role:               u.Role,
		Status:             u.Status,
		OrganizerID:        u.OrganizerID,
		MustChangePassword: u.MustChangePassword,
		PreferredLocale:    locale,
		CreatedAt:          u.CreatedAt,
	}
}
