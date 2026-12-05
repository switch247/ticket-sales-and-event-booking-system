package integration_test

import (
	"context"
	"testing"
	"time"

	"github.com/switch247/ticket-sales-and-event-booking-system/api/internal/application"
	"github.com/switch247/ticket-sales-and-event-booking-system/api/internal/delivery/http/v1/dto"
	"github.com/switch247/ticket-sales-and-event-booking-system/api/internal/domain"
	"github.com/switch247/ticket-sales-and-event-booking-system/api/internal/infrastructure/persistence/postgres"
	"github.com/switch247/ticket-sales-and-event-booking-system/api/tests/testutil"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

// seedOrganizerAndEvent creates an organizer user, profile, published event, and ticket type.
// Returns organizer user ID, organizer profile ID, event ID, ticket type ID.
func seedOrganizerAndEvent(t *testing.T, db *gorm.DB) (uuid.UUID, uuid.UUID, uuid.UUID, uuid.UUID) {
	t.Helper()
	ctx := context.Background()

	// Create organizer user
	organizerUserID := uuid.New()
	if err := db.WithContext(ctx).Exec(`
		INSERT INTO users (id, email, name, password_hash, role, status, organizer_id, must_change_password, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
	`, organizerUserID, "organizer@test.local", "Test Organizer", "hash", string(domain.RoleOrganizer), string(domain.UserStatusActive), nil, true, time.Now().UTC(), time.Now().UTC()).Error; err != nil {
		t.Fatalf("failed to create organizer user: %v", err)
	}

	// Create organizer profile
	organizerProfileID := uuid.New()
	if err := db.WithContext(ctx).Exec(`
		INSERT INTO organizer_profiles (id, user_id, business_name, approval_status, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6)
	`, organizerProfileID, organizerUserID, "Test Org", string(domain.OrganizerApproved), time.Now().UTC(), time.Now().UTC()).Error; err != nil {
		t.Fatalf("failed to create organizer profile: %v", err)
	}

	// Create event
	eventID := uuid.New()
	startAt := time.Now().UTC().Add(24 * time.Hour)
	endAt := startAt.Add(3 * time.Hour)
	if err := db.WithContext(ctx).Exec(`
		INSERT INTO events (id, organizer_id, title, slug, description, category, venue, start_at, end_at, timezone, cover_image_url, status, published_at, created_by, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16)
	`, eventID, organizerProfileID, "Test Event", "test-event-123", "A test event", string(domain.CategoryConcert), "Test Venue", startAt, endAt, "Africa/Addis_Ababa", nil, string(domain.EventPublished), &startAt, organizerUserID, time.Now().UTC(), time.Now().UTC()).Error; err != nil {
		t.Fatalf("failed to create event: %v", err)
	}

	// Create ticket type
	ticketTypeID := uuid.New()
	ticketSaleStart := time.Now().UTC().Add(-1 * time.Hour)
	ticketSaleEnd := time.Now().UTC().Add(48 * time.Hour)
	if err := db.WithContext(ctx).Exec(`
		INSERT INTO ticket_types (id, event_id, name, description, price_minor, currency, quantity_total, quantity_sold, sale_start, sale_end, max_per_order, status, sort_order, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15)
	`, ticketTypeID, eventID, "General Admission", "GA ticket", 100000, "ETB", 5, 0, ticketSaleStart, ticketSaleEnd, 4, string(domain.TicketTypeActive), 0, time.Now().UTC(), time.Now().UTC()).Error; err != nil {
		t.Fatalf("failed to create ticket type: %v", err)
	}

	return organizerUserID, organizerProfileID, eventID, ticketTypeID
}

func seedAttendeeUser(t *testing.T, db *gorm.DB, email string) uuid.UUID {
	t.Helper()
	ctx := context.Background()

	// Check if attendee already exists (idempotent across tests)
	var existingID string
	err := db.WithContext(ctx).Raw("SELECT id FROM users WHERE email = ? LIMIT 1", email).Scan(&existingID).Error
	if err == nil && existingID != "" {
		parsed, parseErr := uuid.Parse(existingID)
		if parseErr == nil {
			return parsed
		}
	}

	userID := uuid.New()
	if err := db.WithContext(ctx).Exec(`
		INSERT INTO users (id, email, name, password_hash, role, status, organizer_id, must_change_password, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
	`, userID, email, "Test Attendee", "hash", string(domain.RoleAttendee), string(domain.UserStatusActive), nil, true, time.Now().UTC(), time.Now().UTC()).Error; err != nil {
		t.Fatalf("failed to create attendee user: %v", err)
	}
	return userID
}

func seedScannerUser(t *testing.T, db *gorm.DB, organizerID uuid.UUID) uuid.UUID {
	t.Helper()
	ctx := context.Background()
	userID := uuid.New()
	if err := db.WithContext(ctx).Exec(`
		INSERT INTO users (id, email, name, password_hash, role, status, organizer_id, must_change_password, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
	`, userID, "scanner@test.local", "Test Scanner", "hash", string(domain.RoleScanner), string(domain.UserStatusActive), &organizerID, true, time.Now().UTC(), time.Now().UTC()).Error; err != nil {
		t.Fatalf("failed to create scanner user: %v", err)
	}
	return userID
}

func seedPOSUser(t *testing.T, db *gorm.DB, organizerID uuid.UUID) uuid.UUID {
	t.Helper()
	ctx := context.Background()
	userID := uuid.New()
	if err := db.WithContext(ctx).Exec(`
		INSERT INTO users (id, email, name, password_hash, role, status, organizer_id, must_change_password, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
	`, userID, "pos@test.local", "Test POS", "hash", string(domain.RolePOS), string(domain.UserStatusActive), &organizerID, true, time.Now().UTC(), time.Now().UTC()).Error; err != nil {
		t.Fatalf("failed to create POS user: %v", err)
	}
	return userID
}

func TestIntegration_OversellPrevention(t *testing.T) {
	db := testutil.SetupTestDB(t)
	testutil.CleanTables(t, db)
	ctx := context.Background()

	_, _, eventID, ticketTypeID := seedOrganizerAndEvent(t, db)
	attendeeID := seedAttendeeUser(t, db, "attendee@test.local")

	// Set inventory to exactly 1 remaining (quantity_total=5, quantity_sold=4)
	if err := db.WithContext(ctx).Exec("UPDATE ticket_types SET quantity_sold = 4 WHERE id = ?", ticketTypeID).Error; err != nil {
		t.Fatalf("failed to set inventory: %v", err)
	}

	bookingRepo := postgres.NewBookingRepository(db)
	ticketRepo := postgres.NewTicketRepository(db)
	eventRepo := postgres.NewEventRepository(db)
	ttRepo := postgres.NewTicketTypeRepository(db)
	assignmentRepo := postgres.NewEventAssignmentRepository(db)

	bookingUC := application.NewBookingUseCase(bookingRepo, ticketRepo, eventRepo, ttRepo, assignmentRepo, nil, nil, postgres.NewBookingTxRepository(db))

	// First booking for the last ticket should succeed
	b1, err := bookingUC.CreateBooking(ctx, &attendeeID, application.CreateBookingInput{
		EventID:      eventID,
		TicketTypeID: ticketTypeID,
		Quantity:     1,
	})
	require.NoError(t, err)
	assert.Equal(t, domain.BookingPending, b1.Status)

	// Second booking for the same last ticket should fail (oversell prevented)
	_, err = bookingUC.CreateBooking(ctx, &attendeeID, application.CreateBookingInput{
		EventID:      eventID,
		TicketTypeID: ticketTypeID,
		Quantity:     1,
	})
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "not enough tickets remaining")

	// Verify inventory: quantity_sold should be 5 (4 original + 1 sold)
	var tt domain.TicketType
	if err := db.WithContext(ctx).First(&tt, "id = ?", ticketTypeID).Error; err != nil {
		t.Fatalf("failed to fetch ticket type: %v", err)
	}
	assert.Equal(t, 5, tt.QuantitySold, "quantity_sold should be 5 after one successful booking")
}

func TestIntegration_DuplicatePaymentPrevention(t *testing.T) {
	db := testutil.SetupTestDB(t)
	testutil.CleanTables(t, db)
	ctx := context.Background()

	_, _, eventID, ticketTypeID := seedOrganizerAndEvent(t, db)
	attendeeID := seedAttendeeUser(t, db, "attendee@test.local")

	bookingRepo := postgres.NewBookingRepository(db)
	ticketRepo := postgres.NewTicketRepository(db)
	eventRepo := postgres.NewEventRepository(db)
	ttRepo := postgres.NewTicketTypeRepository(db)
	assignmentRepo := postgres.NewEventAssignmentRepository(db)

	bookingUC := application.NewBookingUseCase(bookingRepo, ticketRepo, eventRepo, ttRepo, assignmentRepo, nil, nil, postgres.NewBookingTxRepository(db))

	// Create a booking
	idempotencyKey := "dup-pay-key-1"
	booking, err := bookingUC.CreateBooking(ctx, &attendeeID, application.CreateBookingInput{
		EventID:        eventID,
		TicketTypeID:   ticketTypeID,
		Quantity:       1,
		IdempotencyKey: &idempotencyKey,
	})
	require.NoError(t, err)
	assert.Equal(t, domain.BookingPending, booking.Status)

	// First payment should succeed
	payInput := application.PayBookingInput{
		Method:         domain.PaymentOnline,
		IdempotencyKey: &idempotencyKey,
		Provider:       "simulated",
	}
	paidBooking, err := bookingUC.PayBooking(ctx, booking.ID, attendeeID, domain.RoleAttendee, payInput)
	require.NoError(t, err)
	assert.Equal(t, domain.BookingPaid, paidBooking.Status)

	// Second payment on the same booking should fail (already paid)
	_, err = bookingUC.PayBooking(ctx, booking.ID, attendeeID, domain.RoleAttendee, payInput)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "not in a payable state")
}

func TestIntegration_UnauthorizedBookingAccess(t *testing.T) {
	db := testutil.SetupTestDB(t)
	testutil.CleanTables(t, db)
	ctx := context.Background()

	_, _, eventID, ticketTypeID := seedOrganizerAndEvent(t, db)
	attendee1 := seedAttendeeUser(t, db, "attendee1@test.local")
	attendee2 := seedAttendeeUser(t, db, "attendee2@test.local")

	bookingRepo := postgres.NewBookingRepository(db)
	ticketRepo := postgres.NewTicketRepository(db)
	eventRepo := postgres.NewEventRepository(db)
	ttRepo := postgres.NewTicketTypeRepository(db)
	assignmentRepo := postgres.NewEventAssignmentRepository(db)

	bookingUC := application.NewBookingUseCase(bookingRepo, ticketRepo, eventRepo, ttRepo, assignmentRepo, nil, nil, postgres.NewBookingTxRepository(db))

	// Attendee 1 creates a booking
	booking, err := bookingUC.CreateBooking(ctx, &attendee1, application.CreateBookingInput{
		EventID:      eventID,
		TicketTypeID: ticketTypeID,
		Quantity:     1,
	})
	require.NoError(t, err)

	// Attendee 2 tries to access attendee 1's booking
	_, err = bookingUC.GetBooking(ctx, booking.ID, attendee2)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "do not own this booking")
}

func TestIntegration_QRTicketGeneration(t *testing.T) {
	db := testutil.SetupTestDB(t)
	testutil.CleanTables(t, db)
	ctx := context.Background()

	_, _, eventID, ticketTypeID := seedOrganizerAndEvent(t, db)
	attendeeID := seedAttendeeUser(t, db, "attendee@test.local")

	bookingRepo := postgres.NewBookingRepository(db)
	ticketRepo := postgres.NewTicketRepository(db)
	eventRepo := postgres.NewEventRepository(db)
	ttRepo := postgres.NewTicketTypeRepository(db)
	assignmentRepo := postgres.NewEventAssignmentRepository(db)

	bookingUC := application.NewBookingUseCase(bookingRepo, ticketRepo, eventRepo, ttRepo, assignmentRepo, nil, nil, postgres.NewBookingTxRepository(db))

	// Create and pay for a booking with quantity=3
	idempotencyKey := "qr-test-key"
	booking, err := bookingUC.CreateBooking(ctx, &attendeeID, application.CreateBookingInput{
		EventID:        eventID,
		TicketTypeID:   ticketTypeID,
		Quantity:       3,
		IdempotencyKey: &idempotencyKey,
	})
	require.NoError(t, err)

	_, err = bookingUC.PayBooking(ctx, booking.ID, attendeeID, domain.RoleAttendee, application.PayBookingInput{
		Method:         domain.PaymentOnline,
		IdempotencyKey: &idempotencyKey,
		Provider:       "simulated",
	})
	require.NoError(t, err)

	// Fetch tickets for this booking
	tickets, err := bookingUC.ListTicketsByBooking(ctx, booking.ID)
	require.NoError(t, err)
	assert.Equal(t, 3, len(tickets), "should generate 3 tickets for quantity=3")

	// All tickets should have unique QR tokens
	seen := make(map[string]bool)
	for _, tk := range tickets {
		assert.NotEmpty(t, tk.QRToken, "ticket should have a QR token")
		assert.Equal(t, domain.TicketValid, tk.Status, "ticket should be valid")
		assert.False(t, seen[tk.QRToken], "QR token should be unique")
		seen[tk.QRToken] = true
	}

	// FindByQRToken should work
	found, err := ticketRepo.FindByQRToken(ctx, tickets[0].QRToken)
	require.NoError(t, err)
	assert.Equal(t, tickets[0].ID, found.ID)
}

func TestIntegration_ScannerCheckInDuplicatePrevention(t *testing.T) {
	db := testutil.SetupTestDB(t)
	testutil.CleanTables(t, db)
	ctx := context.Background()

	organizerUserID, organizerProfileID, eventID, ticketTypeID := seedOrganizerAndEvent(t, db)
	attendeeID := seedAttendeeUser(t, db, "attendee@test.local")
	scannerID := seedScannerUser(t, db, organizerProfileID)

	// Assign scanner to the event
	assignmentRepo := postgres.NewEventAssignmentRepository(db)
	assignment := &domain.EventAssignment{
		ID:             uuid.New(),
		EventID:        eventID,
		UserID:         scannerID,
		AssignmentRole: domain.RoleScanner,
		AssignedBy:     organizerUserID, // references users.id
		CreatedAt:      time.Now().UTC(),
	}
	require.NoError(t, assignmentRepo.Create(ctx, assignment))

	bookingRepo := postgres.NewBookingRepository(db)
	ticketRepo := postgres.NewTicketRepository(db)
	eventRepo := postgres.NewEventRepository(db)
	ttRepo := postgres.NewTicketTypeRepository(db)

	bookingUC := application.NewBookingUseCase(bookingRepo, ticketRepo, eventRepo, ttRepo, assignmentRepo, nil, nil, postgres.NewBookingTxRepository(db))

	// Create and pay for a booking
	idempotencyKey := "scan-test-key"
	booking, err := bookingUC.CreateBooking(ctx, &attendeeID, application.CreateBookingInput{
		EventID:        eventID,
		TicketTypeID:   ticketTypeID,
		Quantity:       1,
		IdempotencyKey: &idempotencyKey,
	})
	require.NoError(t, err)

	_, err = bookingUC.PayBooking(ctx, booking.ID, attendeeID, domain.RoleAttendee, application.PayBookingInput{
		Method:         domain.PaymentOnline,
		IdempotencyKey: &idempotencyKey,
		Provider:       "simulated",
	})
	require.NoError(t, err)

	tickets, err := bookingUC.ListTicketsByBooking(ctx, booking.ID)
	require.NoError(t, err)
	assert.Equal(t, 1, len(tickets))
	qrToken := tickets[0].QRToken

	// First check-in should succeed
	checkedIn, err := bookingUC.CheckInTicket(ctx, qrToken, scannerID)
	require.NoError(t, err)
	assert.Equal(t, domain.TicketUsed, checkedIn.Status)

	// Second check-in on same ticket should fail (duplicate prevention)
	_, err = bookingUC.CheckInTicket(ctx, qrToken, scannerID)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "already checked in")
}

func TestIntegration_ScannerNotAssignedDenied(t *testing.T) {
	db := testutil.SetupTestDB(t)
	testutil.CleanTables(t, db)
	ctx := context.Background()

	_, organizerProfileID, eventID, ticketTypeID := seedOrganizerAndEvent(t, db)
	attendeeID := seedAttendeeUser(t, db, "attendee@test.local")
	scannerID := seedScannerUser(t, db, organizerProfileID)
	// NOTE: scanner is NOT assigned to this event

	bookingRepo := postgres.NewBookingRepository(db)
	ticketRepo := postgres.NewTicketRepository(db)
	eventRepo := postgres.NewEventRepository(db)
	ttRepo := postgres.NewTicketTypeRepository(db)
	assignmentRepo := postgres.NewEventAssignmentRepository(db)

	bookingUC := application.NewBookingUseCase(bookingRepo, ticketRepo, eventRepo, ttRepo, assignmentRepo, nil, nil, postgres.NewBookingTxRepository(db))

	// Create and pay for a booking
	idempotencyKey := "scan-unauth-key"
	booking, err := bookingUC.CreateBooking(ctx, &attendeeID, application.CreateBookingInput{
		EventID:        eventID,
		TicketTypeID:   ticketTypeID,
		Quantity:       1,
		IdempotencyKey: &idempotencyKey,
	})
	require.NoError(t, err)

	_, err = bookingUC.PayBooking(ctx, booking.ID, attendeeID, domain.RoleAttendee, application.PayBookingInput{
		Method:         domain.PaymentOnline,
		IdempotencyKey: &idempotencyKey,
		Provider:       "simulated",
	})
	require.NoError(t, err)

	tickets, err := bookingUC.ListTicketsByBooking(ctx, booking.ID)
	require.NoError(t, err)
	qrToken := tickets[0].QRToken

	// Scanner not assigned to event -> check-in should be denied
	_, err = bookingUC.CheckInTicket(ctx, qrToken, scannerID)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "not assigned to this event")
}

func TestIntegration_POSSale(t *testing.T) {
	db := testutil.SetupTestDB(t)
	testutil.CleanTables(t, db)
	ctx := context.Background()

	organizerUserID, organizerProfileID, eventID, ticketTypeID := seedOrganizerAndEvent(t, db)
	posUserID := uuid.New()
	require.NoError(t, db.WithContext(ctx).Exec(`
		INSERT INTO users (id, email, name, password_hash, role, status, organizer_id, must_change_password, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
	`, posUserID, "pos@test.local", "Test POS", "hash", string(domain.RolePOS), string(domain.UserStatusActive), &organizerProfileID, true, time.Now().UTC(), time.Now().UTC()).Error)

	bookingRepo := postgres.NewBookingRepository(db)
	ticketRepo := postgres.NewTicketRepository(db)
	eventRepo := postgres.NewEventRepository(db)
	ttRepo := postgres.NewTicketTypeRepository(db)
	assignmentRepo := postgres.NewEventAssignmentRepository(db)

	require.NoError(t, assignmentRepo.Create(ctx, &domain.EventAssignment{
		ID:             uuid.New(),
		EventID:        eventID,
		UserID:         posUserID,
		AssignmentRole: domain.RolePOS,
		AssignedBy:     organizerUserID,
		CreatedAt:      time.Now().UTC(),
	}))

	bookingUC := application.NewBookingUseCase(bookingRepo, ticketRepo, eventRepo, ttRepo, assignmentRepo, nil, nil, postgres.NewBookingTxRepository(db))

	// POS sale (cash, immediate tickets)
	booking, err := bookingUC.CreatePOSSale(ctx, posUserID, domain.RolePOS, application.CreatePOSSaleInput{
		EventID:      eventID,
		TicketTypeID: ticketTypeID,
		Quantity:     2,
	})
	require.NoError(t, err)
	assert.Equal(t, domain.ChannelPOS, booking.Channel)
	assert.Equal(t, domain.BookingPaid, booking.Status)
	assert.NotNil(t, booking.POSUserID)
	assert.Equal(t, posUserID, *booking.POSUserID)

	// Tickets should be generated immediately
	tickets, err := bookingUC.ListTicketsByBooking(ctx, booking.ID)
	require.NoError(t, err)
	assert.Equal(t, 2, len(tickets))
	for _, tk := range tickets {
		assert.Equal(t, domain.TicketValid, tk.Status)
	}
}

func TestBookingDTOMapping(t *testing.T) {
	now := time.Now().UTC()
	bookingID := uuid.New()
	ticketTypeID := uuid.New()
	eventID := uuid.UUID{}
	copy(eventID[:], bookingID[:])

	booking := &domain.Booking{
		ID:               bookingID,
		Reference:        "TF123456",
		EventID:          eventID,
		Channel:          domain.ChannelOnline,
		Status:           domain.BookingPaid,
		SubtotalMinor:    100000,
		PlatformFeeMinor: 0,
		TotalMinor:       100000,
		Currency:         "ETB",
		CustomerName:     ptr("John Doe"),
		CustomerPhone:    ptr("+251911234567"),
		PaidAt:           &now,
	}

	items := []*domain.BookingItem{
		{
			TicketTypeID:   ticketTypeID,
			Quantity:       2,
			UnitPriceMinor: 50000,
			LineTotalMinor: 100000,
		},
	}

	tickets := []*domain.Ticket{
		{
			ID:           uuid.New(),
			TicketNumber: "TKT-001",
			QRToken:      "qr-abc123",
			Status:       domain.TicketValid,
			IssuedAt:     now,
		},
		{
			ID:           uuid.New(),
			TicketNumber: "TKT-002",
			QRToken:      "qr-def456",
			Status:       domain.TicketValid,
			IssuedAt:     now,
		},
	}

	resp := dto.ToBookingResponse(booking, items, tickets)

	assert.Equal(t, bookingID, resp.ID)
	assert.Equal(t, "TF123456", resp.Reference)
	assert.Equal(t, domain.BookingPaid, resp.Status)
	assert.Equal(t, int64(100000), resp.TotalMinor)
	assert.Equal(t, 1, len(resp.Items))
	assert.Equal(t, ticketTypeID, resp.Items[0].TicketTypeID)
	assert.Equal(t, 2, resp.Items[0].Quantity)
	assert.Equal(t, int64(50000), resp.Items[0].UnitPriceMinor)
	assert.Equal(t, int64(100000), resp.Items[0].LineTotalMinor)
	assert.Equal(t, 2, len(resp.Tickets))
	assert.Equal(t, "TKT-001", resp.Tickets[0].TicketNumber)
	assert.Equal(t, "qr-abc123", resp.Tickets[0].QRToken)
}

func ptr(s string) *string { return &s }
