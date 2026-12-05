package domain_test

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/switch247/ticket-sales-and-event-booking-system/api/internal/domain"
)

func TestRole_IsValid(t *testing.T) {
	assert.True(t, domain.RoleAttendee.IsValid())
	assert.True(t, domain.RoleOrganizer.IsValid())
	assert.True(t, domain.RoleAdmin.IsValid())
	assert.False(t, domain.Role("unknown").IsValid())
	assert.False(t, domain.Role("").IsValid())
}

func TestUser_IsDeleted(t *testing.T) {
	user := &domain.User{
		ID:        uuid.New(),
		Name:      "Jane Doe",
		Email:     "jane@example.com",
		Role:      domain.RoleAttendee,
		CreatedAt: time.Now(),
	}
	assert.False(t, user.IsDeleted())

	now := time.Now()
	user.DeletedAt = &now
	assert.True(t, user.IsDeleted())
}
