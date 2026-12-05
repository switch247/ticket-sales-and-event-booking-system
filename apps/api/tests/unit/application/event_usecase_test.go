package application_test

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"github.com/switch247/ticket-sales-and-event-booking-system/api/internal/application"
	"github.com/switch247/ticket-sales-and-event-booking-system/api/internal/domain"
)

func TestEventUseCase_Create(t *testing.T) {
	ctx := context.Background()

	t.Run("success", func(t *testing.T) {
		repo := new(MockEventRepository)
		uc := application.NewEventUseCase(repo)
		organizerID := uuid.New()

		repo.On("Create", ctx, mock.MatchedBy(func(e *domain.Event) bool {
			return e.OrganizerID == organizerID &&
				e.Title == "Summer Concert" &&
				e.Status == domain.EventDraft &&
				e.CreatedBy == organizerID
		})).Run(func(args mock.Arguments) {
			e := args.Get(1).(*domain.Event)
			e.ID = uuid.New()
		}).Return(nil)

		event, err := uc.Create(ctx, organizerID, organizerID, application.CreateEventInput{
			Title:       "Summer Concert",
			Slug:        "summer-concert",
			Description: "A great summer concert",
			Category:    domain.CategoryConcert,
			Venue:       "National Stadium",
			StartAt:     time.Now().Add(24 * time.Hour),
			EndAt:       time.Now().Add(48 * time.Hour),
			Timezone:    "Africa/Addis_Ababa",
		})

		require.NoError(t, err)
		assert.Equal(t, "Summer Concert", event.Title)
		assert.Equal(t, domain.EventDraft, event.Status)
		repo.AssertExpectations(t)
	})

	t.Run("validation_errors", func(t *testing.T) {
		repo := new(MockEventRepository)
		uc := application.NewEventUseCase(repo)
		organizerID := uuid.New()

		tests := []struct {
			name string
			in   application.CreateEventInput
		}{
			{"empty title", application.CreateEventInput{Slug: "s", Category: domain.CategoryConcert, Venue: "v", StartAt: time.Now(), EndAt: time.Now().Add(time.Hour)}},
			{"empty slug", application.CreateEventInput{Title: "T", Category: domain.CategoryConcert, Venue: "v", StartAt: time.Now(), EndAt: time.Now().Add(time.Hour)}},
			{"empty venue", application.CreateEventInput{Title: "T", Slug: "s", Category: domain.CategoryConcert, StartAt: time.Now(), EndAt: time.Now().Add(time.Hour)}},
			{"invalid category", application.CreateEventInput{Title: "T", Slug: "s", Description: "d", Category: "invalid", Venue: "v", StartAt: time.Now(), EndAt: time.Now().Add(time.Hour)}},
			{"end before start", application.CreateEventInput{Title: "T", Slug: "s", Description: "d", Category: domain.CategoryConcert, Venue: "v", StartAt: time.Now().Add(time.Hour), EndAt: time.Now()}},
		}

		for _, tt := range tests {
			_, err := uc.Create(ctx, organizerID, organizerID, tt.in)
			assert.Error(t, err, tt.name)
		}
		repo.AssertNotCalled(t, "Create", mock.Anything, mock.Anything)
	})
}

func TestEventUseCase_PublishCancel(t *testing.T) {
	ctx := context.Background()

	t.Run("publish draft event", func(t *testing.T) {
		repo := new(MockEventRepository)
		uc := application.NewEventUseCase(repo)
		eventID := uuid.New()
		organizerID := uuid.New()

		event := &domain.Event{ID: eventID, OrganizerID: organizerID, Status: domain.EventDraft}
		repo.On("CanPublish", ctx, eventID, organizerID).Return(event, nil)
		repo.On("Update", ctx, mock.MatchedBy(func(e *domain.Event) bool {
			return e.ID == eventID && e.Status == domain.EventPublished && e.PublishedAt != nil
		})).Return(nil)

		result, err := uc.Publish(ctx, eventID, organizerID)
		require.NoError(t, err)
		assert.Equal(t, domain.EventPublished, result.Status)
		assert.NotNil(t, result.PublishedAt)
	})

	t.Run("publish non-draft event fails", func(t *testing.T) {
		repo := new(MockEventRepository)
		uc := application.NewEventUseCase(repo)
		eventID := uuid.New()
		organizerID := uuid.New()

		repo.On("CanPublish", ctx, eventID, organizerID).Return(nil, domain.NewConflict("event", "only draft events can be published"))

		_, err := uc.Publish(ctx, eventID, organizerID)
		assert.ErrorIs(t, err, domain.ErrConflict)
	})

	t.Run("cancel published event", func(t *testing.T) {
		repo := new(MockEventRepository)
		uc := application.NewEventUseCase(repo)
		eventID := uuid.New()
		organizerID := uuid.New()

		event := &domain.Event{ID: eventID, OrganizerID: organizerID, Status: domain.EventPublished}
		repo.On("CanCancel", ctx, eventID, organizerID).Return(event, nil)
		repo.On("Update", ctx, mock.MatchedBy(func(e *domain.Event) bool {
			return e.ID == eventID && e.Status == domain.EventCancelled && e.CancelledAt != nil
		})).Return(nil)

		result, err := uc.Cancel(ctx, eventID, organizerID)
		require.NoError(t, err)
		assert.Equal(t, domain.EventCancelled, result.Status)
		assert.NotNil(t, result.CancelledAt)
	})
}

func TestEventUseCase_ListPublished(t *testing.T) {
	ctx := context.Background()

	t.Run("returns paginated public catalog", func(t *testing.T) {
		repo := new(MockEventRepository)
		uc := application.NewEventUseCase(repo)

		filter := domain.EventFilter{Search: "concert", Category: domain.CategoryConcert, Page: 1, Limit: 10}
		repo.On("ListPublished", ctx, filter).Return([]*domain.Event{{ID: uuid.New(), Status: domain.EventPublished}}, int64(1), nil)

		events, total, err := uc.ListPublished(ctx, filter)
		require.NoError(t, err)
		assert.Len(t, events, 1)
		assert.Equal(t, int64(1), total)
	})
}

func TestTicketTypeUseCase_Create(t *testing.T) {
	ctx := context.Background()

	t.Run("success", func(t *testing.T) {
		ticketRepo := new(MockTicketTypeRepository)
		eventRepo := new(MockEventRepository)
		uc := application.NewTicketTypeUseCase(ticketRepo, eventRepo)
		eventID := uuid.New()
		organizerID := uuid.New()

		event := &domain.Event{ID: eventID, OrganizerID: organizerID, Status: domain.EventDraft}
		eventRepo.On("FindByID", ctx, eventID).Return(event, nil)
		ticketRepo.On("Create", ctx, mock.MatchedBy(func(t *domain.TicketType) bool {
			return t.EventID == eventID &&
				t.Name == "VIP" &&
				t.PriceMinor == 50000 &&
				t.QuantityTotal == 100
		})).Run(func(args mock.Arguments) {
			t := args.Get(1).(*domain.TicketType)
			t.ID = uuid.New()
		}).Return(nil)

		saleStart := time.Now().Add(time.Hour)
		saleEnd := time.Now().Add(24 * time.Hour)

		tt, err := uc.Create(ctx, eventID, organizerID, application.CreateTicketTypeInput{
			Name:          "VIP",
			PriceMinor:    50000,
			QuantityTotal: 100,
			SaleStart:     saleStart,
			SaleEnd:       saleEnd,
			MaxPerOrder:   5,
		})

		require.NoError(t, err)
		assert.Equal(t, "VIP", tt.Name)
		assert.Equal(t, domain.TicketTypeActive, tt.Status)
		ticketRepo.AssertExpectations(t)
	})

	t.Run("organizer_mismatch_forbidden", func(t *testing.T) {
		ticketRepo := new(MockTicketTypeRepository)
		eventRepo := new(MockEventRepository)
		uc := application.NewTicketTypeUseCase(ticketRepo, eventRepo)
		eventID := uuid.New()
		organizerID := uuid.New()
		otherID := uuid.New()

		event := &domain.Event{ID: eventID, OrganizerID: otherID}
		eventRepo.On("FindByID", ctx, eventID).Return(event, nil)

		_, err := uc.Create(ctx, eventID, organizerID, application.CreateTicketTypeInput{
			Name:          "VIP",
			PriceMinor:    50000,
			QuantityTotal: 100,
			SaleStart:     time.Now().Add(time.Hour),
			SaleEnd:       time.Now().Add(24 * time.Hour),
		})
		assert.ErrorIs(t, err, domain.ErrForbidden)
	})

	t.Run("validation_errors", func(t *testing.T) {
		ticketRepo := new(MockTicketTypeRepository)
		eventRepo := new(MockEventRepository)
		uc := application.NewTicketTypeUseCase(ticketRepo, eventRepo)
		eventID := uuid.New()
		organizerID := uuid.New()

		event := &domain.Event{ID: eventID, OrganizerID: organizerID}
		eventRepo.On("FindByID", ctx, eventID).Return(event, nil)

		tests := []struct {
			name string
			in   application.CreateTicketTypeInput
		}{
			{"empty name", application.CreateTicketTypeInput{PriceMinor: 100, QuantityTotal: 10, SaleStart: time.Now(), SaleEnd: time.Now().Add(time.Hour)}},
			{"negative price", application.CreateTicketTypeInput{Name: "T", PriceMinor: -1, QuantityTotal: 10, SaleStart: time.Now(), SaleEnd: time.Now().Add(time.Hour)}},
			{"zero quantity", application.CreateTicketTypeInput{Name: "T", PriceMinor: 100, QuantityTotal: 0, SaleStart: time.Now(), SaleEnd: time.Now().Add(time.Hour)}},
			{"sale end before start", application.CreateTicketTypeInput{Name: "T", PriceMinor: 100, QuantityTotal: 10, SaleStart: time.Now().Add(time.Hour), SaleEnd: time.Now()}},
		}

		for _, tt := range tests {
			_, err := uc.Create(ctx, eventID, organizerID, tt.in)
			assert.Error(t, err, tt.name)
		}
		eventRepo.AssertNotCalled(t, "FindByID", mock.Anything, mock.Anything)
	})
}

func TestStaffUseCase_CreateStaffAccount(t *testing.T) {
	ctx := context.Background()

	t.Run("organizer creates own staff", func(t *testing.T) {
		userRepo := new(MockUserRepository)
		orgRepo := new(MockOrganizerRepository)
		eventRepo := new(MockEventRepository)
		assignmentRepo := new(MockEventAssignmentRepository)
		uc := application.NewStaffUseCase(userRepo, orgRepo, eventRepo, assignmentRepo)
		organizerID := uuid.New()
		orgProfileID := uuid.New()

		userRepo.On("FindByID", ctx, organizerID).Return(&domain.User{ID: organizerID, Role: domain.RoleOrganizer}, nil)
		orgRepo.On("FindByUserID", ctx, organizerID).Return(&domain.OrganizerProfile{ID: orgProfileID, UserID: organizerID}, nil)
		userRepo.On("FindByEmail", ctx, "staff@example.com").Return(nil, domain.ErrNotFound)
		userRepo.On("Create", ctx, mock.MatchedBy(func(u *domain.User) bool {
			return u.Role == domain.RolePOS && *u.OrganizerID == orgProfileID
		})).Run(func(args mock.Arguments) {
			u := args.Get(1).(*domain.User)
			u.ID = uuid.New()
		}).Return(nil)

		staff, err := uc.CreateStaffAccount(ctx, organizerID, domain.RolePOS, application.CreateStaffInput{
			Name:     "John Doe",
			Email:    "staff@example.com",
			Password: "SecurePass123!",
		})

		require.NoError(t, err)
		assert.Equal(t, domain.RolePOS, staff.Role)
		assert.Equal(t, "John Doe", staff.Name)
	})

	t.Run("admin creates staff for another organizer", func(t *testing.T) {
		userRepo := new(MockUserRepository)
		orgRepo := new(MockOrganizerRepository)
		eventRepo := new(MockEventRepository)
		assignmentRepo := new(MockEventAssignmentRepository)
		uc := application.NewStaffUseCase(userRepo, orgRepo, eventRepo, assignmentRepo)
		adminID := uuid.New()
		organizerID := uuid.New()

		userRepo.On("FindByID", ctx, adminID).Return(&domain.User{ID: adminID, Role: domain.RoleAdmin}, nil)
		orgRepo.On("FindByUserID", ctx, organizerID).Return(&domain.OrganizerProfile{UserID: organizerID}, nil)
		userRepo.On("FindByEmail", ctx, "staff2@example.com").Return(nil, domain.ErrNotFound)
		userRepo.On("Create", ctx, mock.Anything).Return(nil)

		_, err := uc.CreateStaffAccount(ctx, adminID, domain.RoleScanner, application.CreateStaffInput{
			Name:        "Jane Doe",
			Email:       "staff2@example.com",
			Password:    "SecurePass123!",
			OrganizerID: organizerID,
		})
		require.NoError(t, err)
	})

	t.Run("non_admin_cannot_specify_organizer", func(t *testing.T) {
		userRepo := new(MockUserRepository)
		orgRepo := new(MockOrganizerRepository)
		eventRepo := new(MockEventRepository)
		assignmentRepo := new(MockEventAssignmentRepository)
		uc := application.NewStaffUseCase(userRepo, orgRepo, eventRepo, assignmentRepo)
		organizerID := uuid.New()
		otherOrgID := uuid.New()

		userRepo.On("FindByID", ctx, organizerID).Return(&domain.User{ID: organizerID, Role: domain.RoleOrganizer}, nil)

		_, err := uc.CreateStaffAccount(ctx, organizerID, domain.RolePOS, application.CreateStaffInput{
			Name:        "John Doe",
			Email:       "staff@example.com",
			Password:    "SecurePass123!",
			OrganizerID: otherOrgID,
		})
		assert.ErrorIs(t, err, domain.ErrForbidden)
	})

	t.Run("duplicate_email_conflict", func(t *testing.T) {
		userRepo := new(MockUserRepository)
		orgRepo := new(MockOrganizerRepository)
		eventRepo := new(MockEventRepository)
		assignmentRepo := new(MockEventAssignmentRepository)
		uc := application.NewStaffUseCase(userRepo, orgRepo, eventRepo, assignmentRepo)
		organizerID := uuid.New()

		userRepo.On("FindByID", ctx, organizerID).Return(&domain.User{ID: organizerID, Role: domain.RoleOrganizer}, nil)
		orgRepo.On("FindByUserID", ctx, organizerID).Return(&domain.OrganizerProfile{UserID: organizerID}, nil)
		userRepo.On("FindByEmail", ctx, "dup@example.com").Return(&domain.User{}, nil)

		_, err := uc.CreateStaffAccount(ctx, organizerID, domain.RolePOS, application.CreateStaffInput{
			Name:     "John Doe",
			Email:    "dup@example.com",
			Password: "SecurePass123!",
		})
		assert.ErrorIs(t, err, domain.ErrConflict)
	})
}

func TestStaffUseCase_AssignStaffToEvent(t *testing.T) {
	ctx := context.Background()

	t.Run("organizer assigns own staff to own event", func(t *testing.T) {
		userRepo := new(MockUserRepository)
		orgRepo := new(MockOrganizerRepository)
		eventRepo := new(MockEventRepository)
		assignmentRepo := new(MockEventAssignmentRepository)
		uc := application.NewStaffUseCase(userRepo, orgRepo, eventRepo, assignmentRepo)
		organizerID := uuid.New()
		eventID := uuid.New()
		staffID := uuid.New()

		userRepo.On("FindByID", ctx, organizerID).Return(&domain.User{ID: organizerID, Role: domain.RoleOrganizer}, nil)
		eventRepo.On("FindByID", ctx, eventID).Return(&domain.Event{ID: eventID, OrganizerID: organizerID}, nil)
		userRepo.On("FindByID", ctx, staffID).Return(&domain.User{ID: staffID, Role: domain.RolePOS, OrganizerID: &organizerID}, nil)
		assignmentRepo.On("Exists", ctx, eventID, staffID, domain.RolePOS).Return(false, nil)
		assignmentRepo.On("Create", ctx, mock.MatchedBy(func(a *domain.EventAssignment) bool {
			return a.EventID == eventID && a.UserID == staffID && a.AssignedBy == organizerID
		})).Run(func(args mock.Arguments) {
			a := args.Get(1).(*domain.EventAssignment)
			a.ID = uuid.New()
		}).Return(nil)

		assignment, err := uc.AssignStaffToEvent(ctx, organizerID, eventID, staffID)
		require.NoError(t, err)
		assert.Equal(t, eventID, assignment.EventID)
		assert.Equal(t, staffID, assignment.UserID)
	})

	t.Run("non_staff_user_rejected", func(t *testing.T) {
		userRepo := new(MockUserRepository)
		orgRepo := new(MockOrganizerRepository)
		eventRepo := new(MockEventRepository)
		assignmentRepo := new(MockEventAssignmentRepository)
		uc := application.NewStaffUseCase(userRepo, orgRepo, eventRepo, assignmentRepo)
		organizerID := uuid.New()
		eventID := uuid.New()
		attendeeID := uuid.New()

		userRepo.On("FindByID", ctx, organizerID).Return(&domain.User{ID: organizerID, Role: domain.RoleOrganizer}, nil)
		eventRepo.On("FindByID", ctx, eventID).Return(&domain.Event{ID: eventID, OrganizerID: organizerID}, nil)
		userRepo.On("FindByID", ctx, attendeeID).Return(&domain.User{ID: attendeeID, Role: domain.RoleAttendee}, nil)

		_, err := uc.AssignStaffToEvent(ctx, organizerID, eventID, attendeeID)
		assert.Error(t, err)
	})
}

func TestEventUseCase_Update_ClearCoverImage(t *testing.T) {
	ctx := context.Background()
	eventRepo := new(MockEventRepository)
	uc := application.NewEventUseCase(eventRepo)

	eventID := uuid.New()
	organizerID := uuid.New()
	existingURL := "https://cdn.example.com/old.jpg"
	existing := &domain.Event{
		ID:            eventID,
		OrganizerID:   organizerID,
		Title:         "Sample",
		Status:        domain.EventDraft,
		StartAt:       time.Now().Add(24 * time.Hour),
		EndAt:         time.Now().Add(48 * time.Hour),
		CoverImageURL: &existingURL,
	}

	t.Run("clears cover image on empty string", func(t *testing.T) {
		eventRepo.On("FindByID", ctx, eventID).Return(existing, nil).Once()
		eventRepo.On("Update", ctx, mock.MatchedBy(func(ev *domain.Event) bool {
			return ev.ID == eventID && ev.CoverImageURL == nil
		})).Return(nil).Once()

		empty := ""
		updated, err := uc.Update(ctx, eventID, organizerID, application.UpdateEventInput{
			CoverImage: &empty,
		})
		require.NoError(t, err)
		assert.Nil(t, updated.CoverImageURL)
		eventRepo.AssertExpectations(t)
	})

	t.Run("rejects invalid non-empty cover image URL", func(t *testing.T) {
		eventRepo.On("FindByID", ctx, eventID).Return(existing, nil).Once()
		bad := "not-a-url"
		_, err := uc.Update(ctx, eventID, organizerID, application.UpdateEventInput{
			CoverImage: &bad,
		})
		assert.Error(t, err)
	})
}

func TestEventUseCase_Delete_Draft(t *testing.T) {
	ctx := context.Background()
	eventID := uuid.New()
	organizerID := uuid.New()

	t.Run("deletes draft owned by organizer", func(t *testing.T) {
		eventRepo := new(MockEventRepository)
		uc := application.NewEventUseCase(eventRepo)
		eventRepo.On("FindByID", ctx, eventID).Return(&domain.Event{
			ID:          eventID,
			OrganizerID: organizerID,
			Status:      domain.EventDraft,
		}, nil).Once()
		eventRepo.On("Delete", ctx, eventID).Return(nil).Once()

		err := uc.Delete(ctx, eventID, organizerID)
		require.NoError(t, err)
		eventRepo.AssertExpectations(t)
	})

	t.Run("rejects deleting published event", func(t *testing.T) {
		eventRepo := new(MockEventRepository)
		uc := application.NewEventUseCase(eventRepo)
		eventRepo.On("FindByID", ctx, eventID).Return(&domain.Event{
			ID:          eventID,
			OrganizerID: organizerID,
			Status:      domain.EventPublished,
		}, nil).Once()

		err := uc.Delete(ctx, eventID, organizerID)
		assert.ErrorIs(t, err, domain.ErrConflict)
	})

	t.Run("rejects deleting another organizer draft", func(t *testing.T) {
		eventRepo := new(MockEventRepository)
		uc := application.NewEventUseCase(eventRepo)
		eventRepo.On("FindByID", ctx, eventID).Return(&domain.Event{
			ID:          eventID,
			OrganizerID: uuid.New(),
			Status:      domain.EventDraft,
		}, nil).Once()

		err := uc.Delete(ctx, eventID, organizerID)
		assert.ErrorIs(t, err, domain.ErrForbidden)
	})
}

var _ = time.Time{}
