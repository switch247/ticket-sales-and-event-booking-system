package application_test

import (
	"context"
	"testing"

	"github.com/switch247/ticket-sales-and-event-booking-system/api/internal/application"
	"github.com/switch247/ticket-sales-and-event-booking-system/api/internal/domain"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestOrganizerUseCase_UpdateMe(t *testing.T) {
	ctx := context.Background()
	userID := uuid.New()
	profile := &domain.OrganizerProfile{
		ID:             uuid.New(),
		UserID:         userID,
		BusinessName:   "Old Name",
		ApprovalStatus: domain.OrganizerApproved,
	}

	orgRepo := new(MockOrganizerRepository)
	orgRepo.On("FindByUserID", ctx, userID).Return(profile, nil)
	orgRepo.On("Update", ctx, mock.AnythingOfType("*domain.OrganizerProfile")).Return(nil)

	uc := application.NewOrganizerUseCase(orgRepo)
	phone := "+251911223344"
	updated, err := uc.UpdateMe(ctx, userID, application.UpdateOrganizerProfileInput{
		BusinessName:  "New Events PLC",
		BusinessPhone: &phone,
	})
	assert.NoError(t, err)
	assert.Equal(t, "New Events PLC", updated.BusinessName)
	assert.Equal(t, domain.OrganizerApproved, updated.ApprovalStatus)
	orgRepo.AssertExpectations(t)
}

func TestStaffUseCase_UpdateStaffAccount_OwnershipAndSuspend(t *testing.T) {
	ctx := context.Background()
	orgUserID := uuid.New()
	orgProfileID := uuid.New()
	otherProfileID := uuid.New()
	staffID := uuid.New()

	t.Run("cross_organizer_returns_not_found", func(t *testing.T) {
		userRepo := new(MockUserRepository)
		orgRepo := new(MockOrganizerRepository)
		sessRepo := new(MockSessionRepository)

		userRepo.On("FindByID", ctx, staffID).Return(&domain.User{
			ID:          staffID,
			Role:        domain.RolePOS,
			Status:      domain.UserStatusActive,
			OrganizerID: &otherProfileID,
		}, nil)
		orgRepo.On("FindByUserID", ctx, orgUserID).Return(&domain.OrganizerProfile{
			ID:     orgProfileID,
			UserID: orgUserID,
		}, nil)

		uc := application.NewStaffUseCase(userRepo, orgRepo, new(MockEventRepository), nil, application.WithStaffSessionRepo(sessRepo))
		st := domain.UserStatusSuspended
		_, err := uc.UpdateStaffAccount(ctx, orgUserID, domain.RoleOrganizer, staffID, application.UpdateStaffInput{
			Status: &st,
		})
		assert.ErrorIs(t, err, domain.ErrNotFound)
	})

	t.Run("suspend_revokes_sessions", func(t *testing.T) {
		userRepo := new(MockUserRepository)
		orgRepo := new(MockOrganizerRepository)
		sessRepo := new(MockSessionRepository)

		userRepo.On("FindByID", ctx, staffID).Return(&domain.User{
			ID:          staffID,
			Role:        domain.RoleScanner,
			Status:      domain.UserStatusActive,
			OrganizerID: &orgProfileID,
		}, nil)
		orgRepo.On("FindByUserID", ctx, orgUserID).Return(&domain.OrganizerProfile{
			ID:     orgProfileID,
			UserID: orgUserID,
		}, nil)
		userRepo.On("Update", ctx, mock.AnythingOfType("*domain.User")).Return(nil)
		sessRepo.On("DeleteByUserID", ctx, staffID).Return(nil)

		uc := application.NewStaffUseCase(userRepo, orgRepo, new(MockEventRepository), nil, application.WithStaffSessionRepo(sessRepo))
		st := domain.UserStatusSuspended
		updated, err := uc.UpdateStaffAccount(ctx, orgUserID, domain.RoleOrganizer, staffID, application.UpdateStaffInput{
			Status: &st,
		})
		assert.NoError(t, err)
		assert.Equal(t, domain.UserStatusSuspended, updated.Status)
		sessRepo.AssertExpectations(t)
	})
}
