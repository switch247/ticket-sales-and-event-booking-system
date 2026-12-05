package application_test

import (
	"context"
	"testing"
	"time"

	"github.com/switch247/ticket-sales-and-event-booking-system/api/internal/application"
	"github.com/switch247/ticket-sales-and-event-booking-system/api/internal/domain"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestOrganizerUseCase_List(t *testing.T) {
	ctx := context.Background()
	repo := new(MockOrganizerRepository)
	uc := application.NewOrganizerUseCase(repo)

	t.Run("defaults_to_pending", func(t *testing.T) {
		repo.On("List", ctx, domain.OrganizerPending, 1, 20).
			Return([]*domain.OrganizerProfile{{ID: uuid.New()}}, int64(1), nil).Once()

		items, total, err := uc.List(ctx, "", 1, 20)
		require.NoError(t, err)
		assert.Len(t, items, 1)
		assert.Equal(t, int64(1), total)
	})

	t.Run("supports_all_filter", func(t *testing.T) {
		repo.On("List", ctx, domain.OrganizerApprovalStatus(""), 1, 20).
			Return([]*domain.OrganizerProfile{{ID: uuid.New()}}, int64(1), nil).Once()

		items, total, err := uc.List(ctx, domain.OrganizerApprovalStatus("all"), 1, 20)
		require.NoError(t, err)
		assert.Len(t, items, 1)
		assert.Equal(t, int64(1), total)
	})

	t.Run("rejects_unknown_status", func(t *testing.T) {
		_, _, err := uc.List(ctx, domain.OrganizerApprovalStatus("unknown"), 1, 20)
		assert.ErrorIs(t, err, domain.ErrValidation)
	})
}

func TestOrganizerUseCase_Approve(t *testing.T) {
	ctx := context.Background()

	t.Run("pending_becomes_approved", func(t *testing.T) {
		repo := new(MockOrganizerRepository)
		uc := application.NewOrganizerUseCase(repo)
		profile := &domain.OrganizerProfile{ID: uuid.New(), ApprovalStatus: domain.OrganizerPending}
		adminID := uuid.New()

		repo.On("FindByID", ctx, profile.ID).Return(profile, nil)
		repo.On("Update", ctx, mock.MatchedBy(func(p *domain.OrganizerProfile) bool {
			return p.ApprovalStatus == domain.OrganizerApproved &&
				p.ApprovedBy != nil && *p.ApprovedBy == adminID &&
				p.ApprovedAt != nil && p.RejectionReason == nil
		})).Return(nil)

		res, err := uc.Approve(ctx, profile.ID, adminID)
		require.NoError(t, err)
		assert.Equal(t, domain.OrganizerApproved, res.ApprovalStatus)
		assert.NotNil(t, res.ApprovedAt)
	})

	t.Run("rejects_non_pending", func(t *testing.T) {
		repo := new(MockOrganizerRepository)
		uc := application.NewOrganizerUseCase(repo)
		profile := &domain.OrganizerProfile{ID: uuid.New(), ApprovalStatus: domain.OrganizerApproved}
		repo.On("FindByID", ctx, profile.ID).Return(profile, nil)

		_, err := uc.Approve(ctx, profile.ID, uuid.New())
		assert.ErrorIs(t, err, domain.ErrConflict)
	})
}

func TestOrganizerUseCase_Reject(t *testing.T) {
	ctx := context.Background()

	t.Run("requires_reason", func(t *testing.T) {
		repo := new(MockOrganizerRepository)
		uc := application.NewOrganizerUseCase(repo)

		_, err := uc.Reject(ctx, uuid.New(), uuid.New(), "   ")
		assert.ErrorIs(t, err, domain.ErrValidation)
		repo.AssertNotCalled(t, "FindByID", mock.Anything, mock.Anything)
	})

	t.Run("pending_becomes_rejected", func(t *testing.T) {
		repo := new(MockOrganizerRepository)
		uc := application.NewOrganizerUseCase(repo)
		profile := &domain.OrganizerProfile{ID: uuid.New(), ApprovalStatus: domain.OrganizerPending}
		adminID := uuid.New()

		repo.On("FindByID", ctx, profile.ID).Return(profile, nil)
		repo.On("Update", ctx, mock.MatchedBy(func(p *domain.OrganizerProfile) bool {
			return p.ApprovalStatus == domain.OrganizerRejected &&
				p.RejectionReason != nil && *p.RejectionReason == "incomplete documents" &&
				p.ApprovedAt == nil
		})).Return(nil)

		res, err := uc.Reject(ctx, profile.ID, adminID, "  incomplete documents  ")
		require.NoError(t, err)
		assert.Equal(t, domain.OrganizerRejected, res.ApprovalStatus)
		assert.Equal(t, "incomplete documents", *res.RejectionReason)
	})

	t.Run("rejects_non_pending", func(t *testing.T) {
		repo := new(MockOrganizerRepository)
		uc := application.NewOrganizerUseCase(repo)
		profile := &domain.OrganizerProfile{
			ID:             uuid.New(),
			ApprovalStatus: domain.OrganizerRejected,
			ApprovedAt:     ptrTime(time.Now()),
		}
		repo.On("FindByID", ctx, profile.ID).Return(profile, nil)

		_, err := uc.Reject(ctx, profile.ID, uuid.New(), "again")
		assert.ErrorIs(t, err, domain.ErrConflict)
	})
}

func ptrTime(t time.Time) *time.Time { return &t }
