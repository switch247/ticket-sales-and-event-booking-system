package application_test

import (
	"context"
	"crypto/rand"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/switch247/ticket-sales-and-event-booking-system/api/internal/application"
	"github.com/switch247/ticket-sales-and-event-booking-system/api/internal/domain"
)

func TestBookingDomainLogic(t *testing.T) {
	t.Run("TicketType IsOnSale and ValidateQuantity", func(t *testing.T) {
		now := time.Now().UTC()
		tt := &domain.TicketType{
			ID:            uuid.New(),
			EventID:       uuid.New(),
			Name:          "General Admission",
			PriceMinor:    100000, // 1000 ETB
			QuantityTotal: 10,
			QuantitySold:  5,
			SaleStart:     now.Add(-1 * time.Hour),
			SaleEnd:       now.Add(24 * time.Hour),
			MaxPerOrder:   4,
			Status:        domain.TicketTypeActive,
		}

		assert.True(t, tt.IsOnSale(now))
		assert.Equal(t, 5, tt.Remaining())

		// Valid quantity
		require.NoError(t, tt.ValidateQuantity(3))

		// Exceeds max per order (remaining=5, max=4, qty=5)
		err := tt.ValidateQuantity(5)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "maximum allowed")

		// Exceeds remaining but within max_per_order: max=10, remaining=5, qty=6
		tt2 := &domain.TicketType{
			ID:            uuid.New(),
			EventID:       uuid.New(),
			Name:          "GA",
			PriceMinor:    100000,
			QuantityTotal: 10,
			QuantitySold:  5,
			SaleStart:     now.Add(-1 * time.Hour),
			SaleEnd:       now.Add(24 * time.Hour),
			MaxPerOrder:   10,
			Status:        domain.TicketTypeActive,
		}
		err = tt2.ValidateQuantity(6)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "not enough tickets remaining")

		// Zero quantity
		err = tt.ValidateQuantity(0)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "greater than zero")
	})

	t.Run("TicketType NotOnSale outside window", func(t *testing.T) {
		now := time.Now().UTC()
		tt := &domain.TicketType{
			ID:            uuid.New(),
			EventID:       uuid.New(),
			Name:          "Early Bird",
			PriceMinor:    50000,
			QuantityTotal: 100,
			QuantitySold:  0,
			SaleStart:     now.Add(24 * time.Hour), // starts tomorrow
			SaleEnd:       now.Add(48 * time.Hour),
			MaxPerOrder:   10,
			Status:        domain.TicketTypeActive,
		}

		assert.False(t, tt.IsOnSale(now))
	})

	t.Run("TicketType Inactive", func(t *testing.T) {
		now := time.Now().UTC()
		tt := &domain.TicketType{
			ID:            uuid.New(),
			EventID:       uuid.New(),
			Name:          "Inactive",
			PriceMinor:    50000,
			QuantityTotal: 100,
			QuantitySold:  0,
			SaleStart:     now.Add(-1 * time.Hour),
			SaleEnd:       now.Add(24 * time.Hour),
			MaxPerOrder:   10,
			Status:        domain.TicketTypeInactive,
		}

		assert.False(t, tt.IsOnSale(now))
	})

	t.Run("Event IsSellable", func(t *testing.T) {
		now := time.Now().UTC()
		event := &domain.Event{
			ID:       uuid.New(),
			Title:    "Test Event",
			Status:   domain.EventPublished,
			StartAt:  now.Add(-1 * time.Hour),
			EndAt:    now.Add(24 * time.Hour),
			Timezone: "Africa/Addis_Ababa",
		}

		assert.True(t, event.IsSellable(now))

		// Draft event
		event.Status = domain.EventDraft
		assert.False(t, event.IsSellable(now))

		// Cancelled event
		event.Status = domain.EventCancelled
		assert.False(t, event.IsSellable(now))

		// Past event
		event.Status = domain.EventPublished
		event.EndAt = now.Add(-1 * time.Hour)
		assert.False(t, event.IsSellable(now))
	})

	t.Run("Booking IsPaid", func(t *testing.T) {
		booking := &domain.Booking{Status: domain.BookingPending}
		assert.False(t, booking.IsPaid())

		booking.Status = domain.BookingPaid
		assert.True(t, booking.IsPaid())

		booking.Status = domain.BookingCancelled
		assert.False(t, booking.IsPaid())
	})

	t.Run("Ticket Status transitions", func(t *testing.T) {
		ticket := &domain.Ticket{
			ID:           uuid.New(),
			TicketNumber: "TKT-123",
			QRToken:      "qr-token-123",
			Status:       domain.TicketValid,
		}
		assert.Equal(t, domain.TicketValid, ticket.Status)

		ticket.Status = domain.TicketUsed
		assert.Equal(t, domain.TicketUsed, ticket.Status)
	})

	t.Run("Unique QR tokens", func(t *testing.T) {
		// Generate two QR tokens via crypto/rand and verify they differ
		b1 := make([]byte, 32)
		b2 := make([]byte, 32)
		_, err := rand.Read(b1)
		require.NoError(t, err)
		_, err = rand.Read(b2)
		require.NoError(t, err)
		assert.NotEqual(t, b1, b2)
	})

	t.Run("Errors are comparable with errors.Is", func(t *testing.T) {
		assert.True(t, errors.Is(domain.NewNotFound("booking", uuid.New()), domain.ErrNotFound))
		assert.True(t, errors.Is(domain.NewForbidden("denied"), domain.ErrForbidden))
		assert.True(t, errors.Is(domain.NewConflict("ticket", "used"), domain.ErrConflict))
		assert.True(t, errors.Is(domain.NewValidation(map[string]string{"x": "y"}), domain.ErrValidation))
	})
}

func TestTicketStatusConstants(t *testing.T) {
	assert.Equal(t, domain.TicketStatus("valid"), domain.TicketValid)
	assert.Equal(t, domain.TicketStatus("used"), domain.TicketUsed)
	assert.Equal(t, domain.TicketStatus("cancelled"), domain.TicketCancelled)
	assert.Equal(t, domain.TicketStatus("refunded"), domain.TicketRefunded)
}

func TestBookingStatusConstants(t *testing.T) {
	assert.Equal(t, domain.BookingStatus("pending"), domain.BookingPending)
	assert.Equal(t, domain.BookingStatus("paid"), domain.BookingPaid)
	assert.Equal(t, domain.BookingStatus("cancelled"), domain.BookingCancelled)
	assert.Equal(t, domain.BookingStatus("expired"), domain.BookingExpired)
	assert.Equal(t, domain.BookingStatus("refunded"), domain.BookingRefunded)
}

func TestSalesChannelConstants(t *testing.T) {
	assert.Equal(t, domain.SalesChannel("online"), domain.ChannelOnline)
	assert.Equal(t, domain.SalesChannel("pos"), domain.ChannelPOS)
}

func TestRoleConstants(t *testing.T) {
	assert.True(t, domain.RolePOS.IsStaff())
	assert.True(t, domain.RoleScanner.IsStaff())
	assert.False(t, domain.RoleAttendee.IsStaff())
	assert.False(t, domain.RoleAdmin.IsStaff())
	assert.False(t, domain.RoleOrganizer.IsStaff())
}

func TestPaymentMethodConstants(t *testing.T) {
	assert.Equal(t, domain.PaymentMethod("online"), domain.PaymentOnline)
	assert.Equal(t, domain.PaymentMethod("cash"), domain.PaymentCash)
}

func TestCheckInMethodConstants(t *testing.T) {
	assert.Equal(t, domain.CheckInMethod("qr"), domain.CheckInQR)
	assert.Equal(t, domain.CheckInMethod("manual"), domain.CheckInManual)
}

// Verify that mock implementations satisfy the repository interfaces
var _ domain.BookingRepository = (*MockBookingRepository)(nil)
var _ domain.TicketRepository = (*MockTicketRepository)(nil)

func TestBookingUseCase_ValidateTicketWithRole(t *testing.T) {
	ctx := context.Background()
	ticketID := uuid.New()
	bookingID := uuid.New()
	eventID := uuid.New()
	scannerID := uuid.New()
	qrToken := "qr-token-rbac-test"

	ticket := &domain.Ticket{
		ID:        ticketID,
		BookingID: bookingID,
		EventID:   eventID,
		QRToken:   qrToken,
		Status:    domain.TicketValid,
	}
	booking := &domain.Booking{
		ID:      bookingID,
		EventID: eventID,
		Status:  domain.BookingPaid,
	}

	t.Run("attendee is forbidden", func(t *testing.T) {
		uc := application.NewBookingUseCase(nil, nil, nil, nil, nil, nil, nil, nil)
		_, _, err := uc.ValidateTicketWithRole(ctx, qrToken, uuid.New(), domain.RoleAttendee)
		assert.ErrorIs(t, err, domain.ErrForbidden)
	})

	t.Run("unassigned scanner is forbidden", func(t *testing.T) {
		ticketRepo := new(MockTicketRepository)
		assignRepo := new(MockEventAssignmentRepository)
		uc := application.NewBookingUseCase(nil, ticketRepo, nil, nil, assignRepo, nil, nil, nil)

		ticketRepo.On("FindByQRToken", ctx, qrToken).Return(ticket, nil).Once()
		assignRepo.On("Exists", ctx, eventID, scannerID, domain.RoleScanner).Return(false, nil).Once()

		_, _, err := uc.ValidateTicketWithRole(ctx, qrToken, scannerID, domain.RoleScanner)
		assert.ErrorIs(t, err, domain.ErrForbidden)
	})

	t.Run("assigned scanner succeeds", func(t *testing.T) {
		ticketRepo := new(MockTicketRepository)
		bookingRepo := new(MockBookingRepository)
		assignRepo := new(MockEventAssignmentRepository)
		uc := application.NewBookingUseCase(bookingRepo, ticketRepo, nil, nil, assignRepo, nil, nil, nil)

		ticketRepo.On("FindByQRToken", ctx, qrToken).Return(ticket, nil).Once()
		assignRepo.On("Exists", ctx, eventID, scannerID, domain.RoleScanner).Return(true, nil).Once()
		bookingRepo.On("FindByID", ctx, bookingID).Return(booking, nil).Once()

		gotTicket, gotBooking, err := uc.ValidateTicketWithRole(ctx, qrToken, scannerID, domain.RoleScanner)
		require.NoError(t, err)
		assert.Equal(t, ticketID, gotTicket.ID)
		assert.Equal(t, bookingID, gotBooking.ID)
	})
}
