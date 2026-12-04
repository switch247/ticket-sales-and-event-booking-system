package domain

import (
	"context"
	"time"

	"github.com/google/uuid"
)

// Role defines the authorization category of a platform user.
type Role string

const (
	RoleAdmin     Role = "admin"
	RoleOrganizer Role = "organizer"
	RoleAttendee  Role = "attendee"
	RolePOS       Role = "pos"
	RoleScanner   Role = "scanner"
)

// IsValid reports whether the role is known to the platform.
func (r Role) IsValid() bool {
	switch r {
	case RoleAdmin, RoleOrganizer, RoleAttendee, RolePOS, RoleScanner:
		return true
	default:
		return false
	}
}

// IsStaff reports whether the role is a staff account owned by an organizer.
func (r Role) IsStaff() bool {
	return r == RolePOS || r == RoleScanner
}

// UserStatus describes whether an account may authenticate.
type UserStatus string

const (
	UserStatusActive    UserStatus = "active"
	UserStatusSuspended UserStatus = "suspended"
	UserStatusPending   UserStatus = "pending"
)

// User represents the core domain identity model.
// It contains zero ORM or framework tags to preserve domain purity.
type User struct {
	ID                 uuid.UUID
	Name               string
	Email              string
	Phone              *string
	PasswordHash       string
	Role               Role
	Status             UserStatus
	OrganizerID        *uuid.UUID // set for POS and scanner accounts
	MustChangePassword bool
	PreferredLocale    string
	LastLoginAt        *time.Time
	CreatedAt          time.Time
	UpdatedAt          time.Time
	DeletedAt          *time.Time
}

// IsDeleted checks if the user account has been soft-deleted.
func (u *User) IsDeleted() bool {
	return u.DeletedAt != nil
}

// CanAuthenticate reports whether the account is active and not deleted.
func (u *User) CanAuthenticate() bool {
	return !u.IsDeleted() && u.Status == UserStatusActive
}

// UserRepository specifies the persistence contract for user entities.
type UserRepository interface {
	Create(ctx context.Context, user *User) error
	FindByID(ctx context.Context, id uuid.UUID) (*User, error)
	FindByEmail(ctx context.Context, email string) (*User, error)
	// ListByOrganizer returns users (staff accounts) owned by the given organizer.
	ListByOrganizer(ctx context.Context, organizerID uuid.UUID) ([]*User, error)
	Update(ctx context.Context, user *User) error
	AnonymizeAndDelete(ctx context.Context, id uuid.UUID, anonymizedEmail string) error
}
