package model

import (
	"time"

	"github.com/switch247/ticket-sales-and-event-booking-system/api/internal/domain"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// UserModel represents the persistence schema for users in PostgreSQL.
type UserModel struct {
	ID                 uuid.UUID      `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	Name               string         `gorm:"type:varchar(150);not null"`
	Email              string         `gorm:"type:varchar(255);not null"`
	Phone              *string        `gorm:"type:varchar(30)"`
	PasswordHash       string         `gorm:"type:varchar(255);not null"`
	Role               string         `gorm:"type:varchar(20);not null"`
	Status             string         `gorm:"type:varchar(20);not null;default:active"`
	OrganizerID        *uuid.UUID     `gorm:"type:uuid;index"`
	MustChangePassword bool           `gorm:"not null;default:false"`
	PreferredLocale    string         `gorm:"type:varchar(10);not null;default:'en'"`
	LastLoginAt        *time.Time     `gorm:"type:timestamptz"`
	CreatedAt          time.Time      `gorm:"not null"`
	UpdatedAt          time.Time      `gorm:"not null"`
	DeletedAt          gorm.DeletedAt `gorm:"index"`
}

func (UserModel) TableName() string {
	return "users"
}

// ToDomain maps the GORM persistence model to the pure business domain entity.
func (m *UserModel) ToDomain() *domain.User {
	if m == nil {
		return nil
	}

	var deletedAt *time.Time
	if m.DeletedAt.Valid {
		t := m.DeletedAt.Time
		deletedAt = &t
	}

	return &domain.User{
		ID:                 m.ID,
		Name:               m.Name,
		Email:              m.Email,
		Phone:              m.Phone,
		PasswordHash:       m.PasswordHash,
		Role:               domain.Role(m.Role),
		Status:             domain.UserStatus(m.Status),
		OrganizerID:        m.OrganizerID,
		MustChangePassword: m.MustChangePassword,
		PreferredLocale:    m.PreferredLocale,
		LastLoginAt:        m.LastLoginAt,
		CreatedAt:          m.CreatedAt,
		UpdatedAt:          m.UpdatedAt,
		DeletedAt:          deletedAt,
	}
}

// FromDomainUser creates a GORM persistence model from a domain User entity.
func FromDomainUser(u *domain.User) *UserModel {
	if u == nil {
		return nil
	}

	var deletedAt gorm.DeletedAt
	if u.DeletedAt != nil {
		deletedAt = gorm.DeletedAt{Time: *u.DeletedAt, Valid: true}
	}

	status := string(u.Status)
	if status == "" {
		status = string(domain.UserStatusActive)
	}

	locale := u.PreferredLocale
	if locale == "" {
		locale = "en"
	}

	return &UserModel{
		ID:                 u.ID,
		Name:               u.Name,
		Email:              u.Email,
		Phone:              u.Phone,
		PasswordHash:       u.PasswordHash,
		Role:               string(u.Role),
		Status:             status,
		OrganizerID:        u.OrganizerID,
		MustChangePassword: u.MustChangePassword,
		PreferredLocale:    locale,
		LastLoginAt:        u.LastLoginAt,
		CreatedAt:          u.CreatedAt,
		UpdatedAt:          u.UpdatedAt,
		DeletedAt:          deletedAt,
	}
}
