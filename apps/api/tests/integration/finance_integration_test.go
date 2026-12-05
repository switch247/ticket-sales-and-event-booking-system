package integration_test

import (
	"context"
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/switch247/ticket-sales-and-event-booking-system/api/internal/application"
	"github.com/switch247/ticket-sales-and-event-booking-system/api/internal/domain"
	"github.com/switch247/ticket-sales-and-event-booking-system/api/internal/infrastructure/payment"
	"github.com/switch247/ticket-sales-and-event-booking-system/api/internal/infrastructure/persistence/postgres"
	"github.com/switch247/ticket-sales-and-event-booking-system/api/tests/testutil"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func seedAdminUser(t *testing.T, db *gorm.DB) uuid.UUID {
	t.Helper()
	id := uuid.New()
	require.NoError(t, db.Exec(`
		INSERT INTO users (id, email, name, password_hash, role, status, must_change_password, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, false, $7, $8)
	`, id, "admin@test.local", "Admin User", "hash", string(domain.RoleAdmin), string(domain.UserStatusActive), time.Now().UTC(), time.Now().UTC()).Error)
	return id
}

func seedFinancePOSUser(t *testing.T, db *gorm.DB, organizerProfileID uuid.UUID, email string) uuid.UUID {
	t.Helper()
	id := uuid.New()
	require.NoError(t, db.Exec(`
		INSERT INTO users (id, email, name, password_hash, role, status, organizer_id, must_change_password, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, false, $8, $9)
	`, id, email, "POS Staff", "hash", string(domain.RolePOS), string(domain.UserStatusActive), &organizerProfileID, time.Now().UTC(), time.Now().UTC()).Error)
	return id
}

func buildFinanceAndBookingUCs(db *gorm.DB) (application.BookingUseCase, application.FinanceUseCase) {
	bookingRepo := postgres.NewBookingRepository(db)
	ticketRepo := postgres.NewTicketRepository(db)
	eventRepo := postgres.NewEventRepository(db)
	ttRepo := postgres.NewTicketTypeRepository(db)
	assignmentRepo := postgres.NewEventAssignmentRepository(db)
	settingsRepo := postgres.NewPlatformSettingsRepository(db)
	payoutRepo := postgres.NewPayoutRepository(db)
	ledgerRepo := postgres.NewLedgerRepository(db)
	organizerRepo := postgres.NewOrganizerRepository(db)
	userRepo := postgres.NewUserRepository(db)

	bookingUC := application.NewBookingUseCase(
		bookingRepo, ticketRepo, eventRepo, ttRepo, assignmentRepo, nil, nil, postgres.NewBookingTxRepository(db),
		application.WithPaymentGateway(payment.NewSimulatedGateway(0)),
		application.WithPlatformSettingsRepo(settingsRepo),
	)
	financeUC := application.NewFinanceUseCase(
		settingsRepo, payoutRepo, ledgerRepo, organizerRepo, userRepo, eventRepo, assignmentRepo, bookingRepo, ticketRepo, nil, nil, postgres.NewFinanceTxRepository(db, bookingRepo, eventRepo, settingsRepo), "test-encryption-secret",
	)
	return bookingUC, financeUC
}

func TestIntegration_ConcurrentOversellGoroutines(t *testing.T) {
	db := testutil.SetupTestDB(t)
	testutil.CleanTables(t, db)
	ctx := context.Background()

	_, _, eventID, ticketTypeID := seedOrganizerAndEvent(t, db)
	// Leave exactly 1 ticket remaining
	require.NoError(t, db.Exec("UPDATE ticket_types SET quantity_total = 5, quantity_sold = 4 WHERE id = ?", ticketTypeID).Error)

	bookingUC, _ := buildFinanceAndBookingUCs(db)

	const workers = 6
	var wg sync.WaitGroup
	var succeeded int64
	var failed int64

	for i := 0; i < workers; i++ {
		attendeeID := seedAttendeeUser(t, db, fmt.Sprintf("race-%d@test.local", i))
		wg.Add(1)
		go func(uid uuid.UUID) {
			defer wg.Done()
			_, err := bookingUC.CreateBooking(ctx, &uid, application.CreateBookingInput{
				EventID:      eventID,
				TicketTypeID: ticketTypeID,
				Quantity:     1,
			})
			if err == nil {
				atomic.AddInt64(&succeeded, 1)
			} else {
				atomic.AddInt64(&failed, 1)
			}
		}(attendeeID)
	}
	wg.Wait()

	assert.Equal(t, int64(1), succeeded, "exactly one goroutine should win the last ticket")
	assert.Equal(t, int64(workers-1), failed, "all remaining goroutines must fail without overselling")

	var sold int
	require.NoError(t, db.Raw("SELECT quantity_sold FROM ticket_types WHERE id = ?", ticketTypeID).Scan(&sold).Error)
	assert.Equal(t, 5, sold)
}

func TestIntegration_SimulatedPaymentFailureAndRetry(t *testing.T) {
	db := testutil.SetupTestDB(t)
	testutil.CleanTables(t, db)
	ctx := context.Background()

	organizerUserID, _, eventID, ticketTypeID := seedOrganizerAndEvent(t, db)
	attendeeID := seedAttendeeUser(t, db, "payfail@test.local")
	bookingUC, financeUC := buildFinanceAndBookingUCs(db)

	booking, err := bookingUC.CreateBooking(ctx, &attendeeID, application.CreateBookingInput{
		EventID:      eventID,
		TicketTypeID: ticketTypeID,
		Quantity:     2,
	})
	require.NoError(t, err)
	assert.Equal(t, int64(200000), booking.SubtotalMinor)
	assert.Equal(t, int64(10000), booking.PlatformFeeMinor) // 500 bps = 5%

	// 1. Attendee cannot pay cash
	_, err = bookingUC.PayBooking(ctx, booking.ID, attendeeID, domain.RoleAttendee, application.PayBookingInput{
		Method: domain.PaymentCash,
	})
	assert.ErrorIs(t, err, domain.ErrForbidden)

	// 2. Simulate insufficient funds via Telebirr
	failKey := "fail-attempt-1"
	_, err = bookingUC.PayBooking(ctx, booking.ID, attendeeID, domain.RoleAttendee, application.PayBookingInput{
		Method:          domain.PaymentOnline,
		Provider:        "telebirr",
		IdempotencyKey:  &failKey,
		SimulateOutcome: domain.OutcomeInsufficientFunds,
	})
	assert.ErrorIs(t, err, domain.ErrPaymentFailed)

	// Booking must remain pending, 0 tickets issued, balance still 0
	bAfterFail, err := bookingUC.GetBooking(ctx, booking.ID, attendeeID)
	require.NoError(t, err)
	assert.Equal(t, domain.BookingPending, bAfterFail.Status)
	tickets, err := bookingUC.ListTicketsByBooking(ctx, booking.ID)
	require.NoError(t, err)
	assert.Empty(t, tickets)
	bal, err := financeUC.GetOrganizerBalance(ctx, organizerUserID)
	require.NoError(t, err)
	assert.Equal(t, int64(0), bal.BalanceMinor)

	// Failed payment record must exist
	payments, err := bookingUC.ListPaymentsByBooking(ctx, booking.ID)
	require.NoError(t, err)
	require.Len(t, payments, 1)
	assert.Equal(t, domain.PaymentFailed, payments[0].Status)
	assert.Equal(t, "telebirr", payments[0].Provider)
	assert.NotNil(t, payments[0].FailureReason)

	// 3. Retry with new key and succeed via Chapa
	okKey := "succeed-attempt-2"
	paid, err := bookingUC.PayBooking(ctx, booking.ID, attendeeID, domain.RoleAttendee, application.PayBookingInput{
		Method:          domain.PaymentOnline,
		Provider:        "chapa",
		IdempotencyKey:  &okKey,
		SimulateOutcome: domain.OutcomeSucceed,
	})
	require.NoError(t, err)
	assert.Equal(t, domain.BookingPaid, paid.Status)

	payments, err = bookingUC.ListPaymentsByBooking(ctx, booking.ID)
	require.NoError(t, err)
	assert.Len(t, payments, 2)

	// Organizer net = 200,000 - 10,000 = 190,000 minor units
	bal, err = financeUC.GetOrganizerBalance(ctx, organizerUserID)
	require.NoError(t, err)
	assert.Equal(t, int64(190000), bal.BalanceMinor)
	assert.Equal(t, int64(200000), bal.LifetimeGrossMinor)
	assert.Equal(t, int64(10000), bal.LifetimeFeesMinor)
}

func TestIntegration_POSUnassignedDeniedAndSharedInventory(t *testing.T) {
	db := testutil.SetupTestDB(t)
	testutil.CleanTables(t, db)
	ctx := context.Background()

	organizerUserID, organizerProfileID, eventID, ticketTypeID := seedOrganizerAndEvent(t, db)
	assignedPOS := seedFinancePOSUser(t, db, organizerProfileID, "pos-assigned@test.local")
	unassignedPOS := seedFinancePOSUser(t, db, organizerProfileID, "pos-unassigned@test.local")
	attendeeID := seedAttendeeUser(t, db, "online-buyer@test.local")

	assignmentRepo := postgres.NewEventAssignmentRepository(db)
	require.NoError(t, assignmentRepo.Create(ctx, &domain.EventAssignment{
		ID:             uuid.New(),
		EventID:        eventID,
		UserID:         assignedPOS,
		AssignmentRole: domain.RolePOS,
		AssignedBy:     organizerUserID,
		CreatedAt:      time.Now().UTC(),
	}))

	bookingUC, financeUC := buildFinanceAndBookingUCs(db)

	// Unassigned POS must be denied
	_, err := bookingUC.CreatePOSSale(ctx, unassignedPOS, domain.RolePOS, application.CreatePOSSaleInput{
		EventID:      eventID,
		TicketTypeID: ticketTypeID,
		Quantity:     1,
	})
	assert.ErrorIs(t, err, domain.ErrForbidden)

	// Assigned POS sells 3 of 5 tickets
	posBooking, err := bookingUC.CreatePOSSale(ctx, assignedPOS, domain.RolePOS, application.CreatePOSSaleInput{
		EventID:      eventID,
		TicketTypeID: ticketTypeID,
		Quantity:     3,
		CustomerName: ptr("Walk-in Guest"),
	})
	require.NoError(t, err)
	assert.Equal(t, domain.ChannelPOS, posBooking.Channel)
	assert.Equal(t, domain.BookingPaid, posBooking.Status)
	assert.Equal(t, int64(300000), posBooking.SubtotalMinor)
	assert.Equal(t, int64(15000), posBooking.PlatformFeeMinor)

	// Online attendee tries to buy 3 -> fails because only 2 remain in shared inventory
	_, err = bookingUC.CreateBooking(ctx, &attendeeID, application.CreateBookingInput{
		EventID:      eventID,
		TicketTypeID: ticketTypeID,
		Quantity:     3,
	})
	assert.ErrorIs(t, err, domain.ErrConflict)

	// Online attendee buys remaining 2 -> succeeds
	onlineBooking, err := bookingUC.CreateBooking(ctx, &attendeeID, application.CreateBookingInput{
		EventID:      eventID,
		TicketTypeID: ticketTypeID,
		Quantity:     2,
	})
	require.NoError(t, err)
	assert.Equal(t, domain.ChannelOnline, onlineBooking.Channel)

	// POS sales history contains only the POS sale
	posSales, total, err := financeUC.ListPOSSales(ctx, assignedPOS, domain.RolePOS, &eventID, 1, 20)
	require.NoError(t, err)
	assert.Equal(t, int64(1), total)
	require.Len(t, posSales, 1)
	assert.Equal(t, posBooking.ID, posSales[0].ID)
}

func TestIntegration_ConcurrentScannerCheckIn(t *testing.T) {
	db := testutil.SetupTestDB(t)
	testutil.CleanTables(t, db)
	ctx := context.Background()

	organizerUserID, organizerProfileID, eventID, ticketTypeID := seedOrganizerAndEvent(t, db)
	attendeeID := seedAttendeeUser(t, db, "scanrace@test.local")
	scannerID := seedScannerUser(t, db, organizerProfileID)

	assignmentRepo := postgres.NewEventAssignmentRepository(db)
	require.NoError(t, assignmentRepo.Create(ctx, &domain.EventAssignment{
		ID:             uuid.New(),
		EventID:        eventID,
		UserID:         scannerID,
		AssignmentRole: domain.RoleScanner,
		AssignedBy:     organizerUserID,
		CreatedAt:      time.Now().UTC(),
	}))

	bookingUC, financeUC := buildFinanceAndBookingUCs(db)
	booking, err := bookingUC.CreateBooking(ctx, &attendeeID, application.CreateBookingInput{
		EventID:      eventID,
		TicketTypeID: ticketTypeID,
		Quantity:     1,
	})
	require.NoError(t, err)
	_, err = bookingUC.PayBooking(ctx, booking.ID, attendeeID, domain.RoleAttendee, application.PayBookingInput{
		Method:   domain.PaymentOnline,
		Provider: "simulated",
	})
	require.NoError(t, err)
	tickets, err := bookingUC.ListTicketsByBooking(ctx, booking.ID)
	require.NoError(t, err)
	qrToken := tickets[0].QRToken

	const scanners = 5
	var wg sync.WaitGroup
	var wins int64
	var conflicts int64
	for i := 0; i < scanners; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, err := bookingUC.CheckInTicket(ctx, qrToken, scannerID)
			if err == nil {
				atomic.AddInt64(&wins, 1)
			} else {
				atomic.AddInt64(&conflicts, 1)
			}
		}()
	}
	wg.Wait()

	assert.Equal(t, int64(1), wins, "exactly one concurrent scanner check-in must succeed")
	assert.Equal(t, int64(scanners-1), conflicts)

	attendance, total, err := financeUC.ListEventAttendance(ctx, scannerID, domain.RoleScanner, eventID, 1, 20)
	require.NoError(t, err)
	assert.Equal(t, int64(1), total)
	require.Len(t, attendance, 1)
	assert.Equal(t, tickets[0].ID, attendance[0].TicketID)
}

func TestIntegration_BalanceFeeSnapshotPayoutsAndLedgerReconciliation(t *testing.T) {
	db := testutil.SetupTestDB(t)
	testutil.CleanTables(t, db)
	ctx := context.Background()

	organizerUserID, _, eventID, ticketTypeID := seedOrganizerAndEvent(t, db)
	adminID := seedAdminUser(t, db)
	attendeeID := seedAttendeeUser(t, db, "finance-buyer@test.local")

	// Increase inventory for multiple sales
	require.NoError(t, db.Exec("UPDATE ticket_types SET quantity_total = 20 WHERE id = ?", ticketTypeID).Error)

	bookingUC, financeUC := buildFinanceAndBookingUCs(db)

	// Sale 1 at default 5% (500 bps): 2 tickets * 100,000 = 200,000 gross, 10,000 fee, 190,000 net
	b1, err := bookingUC.CreateBooking(ctx, &attendeeID, application.CreateBookingInput{
		EventID:      eventID,
		TicketTypeID: ticketTypeID,
		Quantity:     2,
	})
	require.NoError(t, err)
	_, err = bookingUC.PayBooking(ctx, b1.ID, attendeeID, domain.RoleAttendee, application.PayBookingInput{
		Method:   domain.PaymentOnline,
		Provider: "telebirr",
	})
	require.NoError(t, err)

	// Admin updates platform fee to 10% (1000 bps)
	newFee := 1000
	settings, err := financeUC.UpdateSettings(ctx, adminID, application.UpdatePlatformSettingsInput{
		PlatformFeeBPS: &newFee,
	})
	require.NoError(t, err)
	assert.Equal(t, 1000, settings.PlatformFeeBPS)

	// Historical booking b1 MUST preserve its original 5% fee snapshot (10,000)
	b1Reload, err := bookingUC.GetBooking(ctx, b1.ID, attendeeID)
	require.NoError(t, err)
	assert.Equal(t, int64(10000), b1Reload.PlatformFeeMinor)

	// Sale 2 at 10% (1000 bps): 1 ticket * 100,000 = 100,000 gross, 10,000 fee, 90,000 net
	b2, err := bookingUC.CreateBooking(ctx, &attendeeID, application.CreateBookingInput{
		EventID:      eventID,
		TicketTypeID: ticketTypeID,
		Quantity:     1,
	})
	require.NoError(t, err)
	assert.Equal(t, int64(10000), b2.PlatformFeeMinor)
	_, err = bookingUC.PayBooking(ctx, b2.ID, attendeeID, domain.RoleAttendee, application.PayBookingInput{
		Method:   domain.PaymentOnline,
		Provider: "cbebirr",
	})
	require.NoError(t, err)

	// Expected balance: 190,000 + 90,000 = 280,000; gross = 300,000; fees = 20,000
	bal, err := financeUC.GetOrganizerBalance(ctx, organizerUserID)
	require.NoError(t, err)
	assert.Equal(t, int64(280000), bal.BalanceMinor)
	assert.Equal(t, int64(280000), bal.Available())
	assert.Equal(t, int64(300000), bal.LifetimeGrossMinor)
	assert.Equal(t, int64(20000), bal.LifetimeFeesMinor)

	// Payout account schema validation: invalid institution rejected
	_, err = financeUC.CreatePayoutAccount(ctx, organizerUserID, application.CreatePayoutAccountInput{
		AccountType:   domain.PayoutAccountTypeBank,
		Label:         "Fake Bank",
		AccountName:   "Test Org",
		AccountNumber: "100012345678",
		Institution:   "nonexistent_bank",
	})
	assert.ErrorIs(t, err, domain.ErrValidation)

	// Valid Ethiopian bank account (CBE) & mobile wallet (Telebirr)
	bankAcc, err := financeUC.CreatePayoutAccount(ctx, organizerUserID, application.CreatePayoutAccountInput{
		AccountType:   domain.PayoutAccountTypeBank,
		Label:         "Primary CBE",
		AccountName:   "Test Org PLC",
		AccountNumber: "1000987654321",
		Institution:   "cbe",
		IsDefault:     true,
	})
	require.NoError(t, err)
	assert.Equal(t, "4321", bankAcc.AccountNumberLast4)
	assert.NotEqual(t, "1000987654321", bankAcc.AccountNumberEncrypted)
	assert.True(t, bankAcc.IsDefault)

	walletAcc, err := financeUC.CreatePayoutAccount(ctx, organizerUserID, application.CreatePayoutAccountInput{
		AccountType:   domain.PayoutAccountTypeWallet,
		Label:         "Telebirr Merchant",
		AccountName:   "Test Org PLC",
		AccountNumber: "+251911223344",
		Institution:   "telebirr",
		IsDefault:     false,
	})
	require.NoError(t, err)
	assert.Equal(t, domain.PayoutAccountTypeWallet, walletAcc.AccountType)
	assert.Equal(t, "3344", walletAcc.AccountNumberLast4)

	// Over-request payout (> 280,000) MUST fail
	_, err = financeUC.CreatePayoutRequest(ctx, organizerUserID, application.CreatePayoutRequestInput{
		PayoutAccountID: bankAcc.ID,
		AmountMinor:     280001,
	})
	assert.ErrorIs(t, err, domain.ErrConflict)

	// Request 100,000 -> reserves funds
	req1, err := financeUC.CreatePayoutRequest(ctx, organizerUserID, application.CreatePayoutRequestInput{
		PayoutAccountID: bankAcc.ID,
		AmountMinor:     100000,
		IdempotencyKey:  ptr("payout-idem-1"),
	})
	require.NoError(t, err)
	assert.Equal(t, domain.PayoutPending, req1.Status)

	// Duplicate idempotency key returns same request without double-reserving
	req1Dup, err := financeUC.CreatePayoutRequest(ctx, organizerUserID, application.CreatePayoutRequestInput{
		PayoutAccountID: bankAcc.ID,
		AmountMinor:     100000,
		IdempotencyKey:  ptr("payout-idem-1"),
	})
	require.NoError(t, err)
	assert.Equal(t, req1.ID, req1Dup.ID)

	bal, err = financeUC.GetOrganizerBalance(ctx, organizerUserID)
	require.NoError(t, err)
	assert.Equal(t, int64(280000), bal.BalanceMinor)
	assert.Equal(t, int64(100000), bal.ReservedMinor)
	assert.Equal(t, int64(180000), bal.Available())

	// Request 200,000 now fails because only 180,000 is available
	_, err = financeUC.CreatePayoutRequest(ctx, organizerUserID, application.CreatePayoutRequestInput{
		PayoutAccountID: walletAcc.ID,
		AmountMinor:     200000,
	})
	assert.ErrorIs(t, err, domain.ErrConflict)

	// Admin rejects req1 -> reservation released, balance untouched
	rejected, err := financeUC.RejectPayoutRequest(ctx, adminID, req1.ID, ptr("Verify bank branch"))
	require.NoError(t, err)
	assert.Equal(t, domain.PayoutRejected, rejected.Status)

	bal, err = financeUC.GetOrganizerBalance(ctx, organizerUserID)
	require.NoError(t, err)
	assert.Equal(t, int64(280000), bal.BalanceMinor)
	assert.Equal(t, int64(0), bal.ReservedMinor)
	assert.Equal(t, int64(280000), bal.Available())

	// Request 150,000 and test CONCURRENT duplicate approvals (5 goroutines -> exactly 1 succeeds!)
	req2, err := financeUC.CreatePayoutRequest(ctx, organizerUserID, application.CreatePayoutRequestInput{
		PayoutAccountID: walletAcc.ID,
		AmountMinor:     150000,
	})
	require.NoError(t, err)

	var wg sync.WaitGroup
	var approveWins int64
	var approveConflicts int64
	for i := 0; i < 5; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, err := financeUC.ApprovePayoutRequest(ctx, adminID, req2.ID, ptr("Disbursed via Telebirr"))
			if err == nil {
				atomic.AddInt64(&approveWins, 1)
			} else {
				atomic.AddInt64(&approveConflicts, 1)
			}
		}()
	}
	wg.Wait()

	assert.Equal(t, int64(1), approveWins, "duplicate concurrent payout approval must succeed only once")
	assert.Equal(t, int64(4), approveConflicts)

	// Balance after approval: 280,000 - 150,000 = 130,000; reserved = 0; lifetime_payouts = 150,000
	bal, err = financeUC.GetOrganizerBalance(ctx, organizerUserID)
	require.NoError(t, err)
	assert.Equal(t, int64(130000), bal.BalanceMinor)
	assert.Equal(t, int64(0), bal.ReservedMinor)
	assert.Equal(t, int64(150000), bal.LifetimePayoutsMinor)

	// Full double-entry ledger reconciliation MUST pass!
	orgRecon, err := financeUC.ReconcileOrganizer(ctx, organizerUserID)
	require.NoError(t, err)
	assert.True(t, orgRecon.AllTransactionsBalanced)
	assert.Equal(t, int64(0), orgRecon.ImbalancedTransactionCount)
	assert.Equal(t, int64(130000), orgRecon.OrganizerLedgerPayableMinor)
	assert.Equal(t, int64(130000), orgRecon.OrganizerSnapshotBalanceMinor)
	assert.Equal(t, int64(20000), orgRecon.TotalPlatformRevenueMinor)
	assert.True(t, orgRecon.IsReconciled)

	platRecon, err := financeUC.ReconcilePlatform(ctx)
	require.NoError(t, err)
	assert.True(t, platRecon.IsReconciled)

	// Organizer & Admin dashboards return consistent KPIs
	orgDash, err := financeUC.GetOrganizerDashboard(ctx, organizerUserID)
	require.NoError(t, err)
	assert.Equal(t, int64(130000), orgDash.AvailableMinor)
	assert.Equal(t, int64(3), orgDash.TicketsSold)
	assert.Equal(t, int64(2), orgDash.OnlineBookingsCount)
	require.Len(t, orgDash.Events, 1)
	assert.Equal(t, int64(300000), orgDash.Events[0].GrossMinor)

	adminDash, err := financeUC.GetAdminDashboard(ctx)
	require.NoError(t, err)
	assert.Equal(t, int64(300000), adminDash.GrossSalesMinor)
	assert.Equal(t, int64(20000), adminDash.PlatformRevenueMinor)
	assert.Equal(t, int64(130000), adminDash.OrganizerPayableMinor)
	assert.Equal(t, int64(150000), adminDash.ApprovedPayoutsTotalMinor)
	assert.True(t, adminDash.LedgerReconciled)
}
