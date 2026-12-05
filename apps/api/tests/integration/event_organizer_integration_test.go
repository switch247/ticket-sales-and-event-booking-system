package integration_test

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/switch247/ticket-sales-and-event-booking-system/api/internal/application"
	"github.com/switch247/ticket-sales-and-event-booking-system/api/internal/domain"
	"github.com/switch247/ticket-sales-and-event-booking-system/api/internal/infrastructure/persistence/postgres"
	"github.com/switch247/ticket-sales-and-event-booking-system/api/tests/testutil"
)

func TestIntegration_OrganizerEventOwnershipAndLifecycle(t *testing.T) {
	db := testutil.SetupTestDB(t)
	testutil.CleanTables(t, db)
	ctx := context.Background()

	_, org1ProfileID, eventID, _ := seedOrganizerAndEvent(t, db)

	// Second organizer who must not modify org1's event
	org2UserID := uuid.New()
	require.NoError(t, db.WithContext(ctx).Exec(`
		INSERT INTO users (id, email, name, password_hash, role, status, must_change_password, created_at, updated_at)
		VALUES ($1, $2, $3, 'hash', 'organizer', 'active', false, NOW(), NOW())
	`, org2UserID, "other-org@test.local", "Other Organizer").Error)
	org2ProfileID := uuid.New()
	require.NoError(t, db.WithContext(ctx).Exec(`
		INSERT INTO organizer_profiles (id, user_id, business_name, approval_status, created_at, updated_at)
		VALUES ($1, $2, 'Other Org', 'approved', NOW(), NOW())
	`, org2ProfileID, org2UserID).Error)

	eventRepo := postgres.NewEventRepository(db)
	eventUC := application.NewEventUseCase(eventRepo)

	// Other organizer cannot update org1's event
	newTitle := "Hijacked Title"
	_, err := eventUC.Update(ctx, eventID, org2ProfileID, application.UpdateEventInput{Title: &newTitle})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "do not own")

	// Owner can update and cancel their own published event
	updatedTitle := "Verified Addis Jazz Night"
	updated, err := eventUC.Update(ctx, eventID, org1ProfileID, application.UpdateEventInput{Title: &updatedTitle})
	require.NoError(t, err)
	assert.Equal(t, updatedTitle, updated.Title)
	assert.Equal(t, org1ProfileID, updated.OrganizerID)

	cancelled, err := eventUC.Cancel(ctx, eventID, org1ProfileID)
	require.NoError(t, err)
	assert.Equal(t, domain.EventCancelled, cancelled.Status)
}

func TestIntegration_BookingRefundRestoresInventoryAndLedger(t *testing.T) {
	db := testutil.SetupTestDB(t)
	testutil.CleanTables(t, db)
	ctx := context.Background()

	orgUserID, _, eventID, ticketTypeID := seedOrganizerAndEvent(t, db)

	attendeeID := uuid.New()
	require.NoError(t, db.WithContext(ctx).Exec(`
		INSERT INTO users (id, email, name, password_hash, role, status, must_change_password, created_at, updated_at)
		VALUES ($1, $2, $3, 'hash', 'attendee', 'active', false, NOW(), NOW())
	`, attendeeID, "refund-buyer@test.local", "Refund Buyer").Error)

	bookingRepo := postgres.NewBookingRepository(db)
	ticketRepo := postgres.NewTicketRepository(db)
	eventRepo := postgres.NewEventRepository(db)
	ttRepo := postgres.NewTicketTypeRepository(db)
	assignmentRepo := postgres.NewEventAssignmentRepository(db)
	bookingUC := application.NewBookingUseCase(bookingRepo, ticketRepo, eventRepo, ttRepo, assignmentRepo, nil, nil, postgres.NewBookingTxRepository(db))

	idem := "refund-booking-key-1"
	booking, err := bookingUC.CreateBooking(ctx, &attendeeID, application.CreateBookingInput{
		EventID:        eventID,
		TicketTypeID:   ticketTypeID,
		Quantity:       2,
		IdempotencyKey: &idem,
	})
	require.NoError(t, err)

	paid, err := bookingUC.PayBooking(ctx, booking.ID, attendeeID, domain.RoleAttendee, application.PayBookingInput{
		Method:         domain.PaymentOnline,
		IdempotencyKey: &idem,
		Provider:       "simulated",
	})
	require.NoError(t, err)
	assert.Equal(t, domain.BookingPaid, paid.Status)

	// Refund by organizer restores inventory and keeps ledger balanced
	refunded, err := bookingUC.RefundBooking(ctx, paid.ID, orgUserID, domain.RoleOrganizer)
	require.NoError(t, err)
	assert.Equal(t, domain.BookingRefunded, refunded.Status)

	tt, err := ttRepo.FindByID(ctx, ticketTypeID)
	require.NoError(t, err)
	assert.Equal(t, 0, tt.QuantitySold)

	ledgerRepo := postgres.NewLedgerRepository(db)
	report, err := ledgerRepo.ReconcilePlatform(ctx)
	require.NoError(t, err)
	assert.True(t, report.IsReconciled)
	assert.Equal(t, int64(0), report.OrganizerLedgerPayableMinor)
	_ = time.Second
}
