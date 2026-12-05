package application

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/switch247/ticket-sales-and-event-booking-system/api/internal/domain"
	"github.com/switch247/ticket-sales-and-event-booking-system/api/internal/worker"
	"github.com/switch247/ticket-sales-and-event-booking-system/api/pkg/metrics"
)

// BookingUseCase exposes booking, payment, ticket, and POS/scan operations.
type BookingUseCase interface {
	CreateBooking(ctx context.Context, userID *uuid.UUID, in CreateBookingInput) (*domain.Booking, error)
	PayBooking(ctx context.Context, bookingID uuid.UUID, actorID uuid.UUID, actorRole domain.Role, in PayBookingInput) (*domain.Booking, error)
	GetBooking(ctx context.Context, bookingID uuid.UUID, userID uuid.UUID) (*domain.Booking, error)
	ListBookings(ctx context.Context, userID uuid.UUID, page, limit int) ([]*domain.Booking, int64, error)
	ListTickets(ctx context.Context, userID uuid.UUID, page, limit int) ([]*domain.Ticket, int64, error)
	ListTicketsByBooking(ctx context.Context, bookingID uuid.UUID) ([]*domain.Ticket, error)
	ListBookingItems(ctx context.Context, bookingID uuid.UUID) ([]*domain.BookingItem, error)
	ListPaymentsByBooking(ctx context.Context, bookingID uuid.UUID) ([]*domain.Payment, error)
	GetEvent(ctx context.Context, eventID uuid.UUID) (*domain.Event, error)
	ValidateTicket(ctx context.Context, qrToken string) (*domain.Ticket, *domain.Booking, error)
	ValidateTicketWithRole(ctx context.Context, qrToken string, actorID uuid.UUID, actorRole domain.Role) (*domain.Ticket, *domain.Booking, error)
	CheckInTicket(ctx context.Context, qrToken string, scannerID uuid.UUID) (*domain.Ticket, error)
	CheckInTicketWithRole(ctx context.Context, qrToken string, actorID uuid.UUID, actorRole domain.Role) (*domain.Ticket, error)
	CreatePOSSale(ctx context.Context, posUserID uuid.UUID, actorRole domain.Role, in CreatePOSSaleInput) (*domain.Booking, error)
	// RefundBooking reverses a paid booking (organizer/admin for their events).
	RefundBooking(ctx context.Context, bookingID uuid.UUID, actorID uuid.UUID, actorRole domain.Role) (*domain.Booking, error)
	// RequestRefund creates a refund request (attendee).
	RequestRefund(ctx context.Context, userID uuid.UUID, bookingID uuid.UUID) (*domain.RefundRequest, error)
	// ReleaseExpiredReservations marks pending bookings past their reservation window
	// as expired and restores their reserved ticket inventory.
	ReleaseExpiredReservations(ctx context.Context, now time.Time) (int64, error)
	// SettlePaymentWebhook settles or records failure for a pending online booking
	// when an external payment aggregator posts a signed webhook callback.
	SettlePaymentWebhook(ctx context.Context, bookingID uuid.UUID, provider, providerRef string, status domain.PaymentStatus, failureReason string, processedAt time.Time) error
}

type CreateBookingInput struct {
	EventID        uuid.UUID
	TicketTypeID   uuid.UUID
	Quantity       int
	IdempotencyKey *string
	CustomerName   *string
	CustomerPhone  *string
}

type PayBookingInput struct {
	Method          domain.PaymentMethod
	IdempotencyKey  *string
	Provider        string
	PayerPhone      string
	SimulateOutcome domain.SimulatedPaymentOutcome
}

type CreatePOSSaleInput struct {
	EventID        uuid.UUID
	TicketTypeID   uuid.UUID
	Quantity       int
	IdempotencyKey *string
	CustomerName   *string
	CustomerPhone  *string
}

type bookingUseCase struct {
	bookingRepo     domain.BookingRepository
	ticketRepo      domain.TicketRepository
	eventRepo       domain.EventRepository
	ttRepo          domain.TicketTypeRepository
	assignmentRepo  domain.EventAssignmentRepository
	settingsRepo    domain.PlatformSettingsRepository
	paymentRepo     domain.PaymentRepository
	organizerRepo   domain.OrganizerRepository
	userRepo        domain.UserRepository
	paymentGateway  domain.PaymentGateway
	refundRepo      domain.RefundRequestRepository
	emailDispatcher worker.EmailDispatcher
	bookingTx       domain.BookingTxRepository
}

// NewBookingUseCase constructs the booking service with sensible defaults for settings and simulated gateway.
func NewBookingUseCase(
	bookingRepo domain.BookingRepository,
	ticketRepo domain.TicketRepository,
	eventRepo domain.EventRepository,
	ttRepo domain.TicketTypeRepository,
	assignmentRepo domain.EventAssignmentRepository,
	refundRepo domain.RefundRequestRepository,
	emailDispatcher worker.EmailDispatcher,
	bookingTx domain.BookingTxRepository,
	opts ...BookingUseCaseOption,
) BookingUseCase {
	uc := &bookingUseCase{
		bookingRepo:     bookingRepo,
		ticketRepo:      ticketRepo,
		eventRepo:       eventRepo,
		ttRepo:          ttRepo,
		assignmentRepo:  assignmentRepo,
		refundRepo:      refundRepo,
		emailDispatcher: emailDispatcher,
		bookingTx:       bookingTx,
	}
	if bookingTx != nil {
		uc.settingsRepo = bookingTx.SettingsRepo()
		uc.paymentRepo = bookingTx.PaymentRepo()
		uc.organizerRepo = bookingTx.OrganizerRepo()
		uc.userRepo = bookingTx.UserRepo()
	}
	for _, opt := range opts {
		opt(uc)
	}
	return uc
}

// BookingUseCaseOption configures optional dependencies on BookingUseCase.
type BookingUseCaseOption func(*bookingUseCase)

func WithPaymentGateway(gw domain.PaymentGateway) BookingUseCaseOption {
	return func(u *bookingUseCase) {
		if gw != nil {
			u.paymentGateway = gw
		}
	}
}

func WithPlatformSettingsRepo(repo domain.PlatformSettingsRepository) BookingUseCaseOption {
	return func(u *bookingUseCase) {
		if repo != nil {
			u.settingsRepo = repo
		}
	}
}

func WithRefundRepo(repo domain.RefundRequestRepository) BookingUseCaseOption {
	return func(u *bookingUseCase) {
		if repo != nil {
			u.refundRepo = repo
		}
	}
}

func WithEmailDispatcher(dispatcher worker.EmailDispatcher) BookingUseCaseOption {
	return func(u *bookingUseCase) {
		if dispatcher != nil {
			u.emailDispatcher = dispatcher
		}
	}
}

func (u *bookingUseCase) currentFeeConfig(ctx context.Context) (int, string) {
	if u.settingsRepo != nil {
		if s, err := u.settingsRepo.Get(ctx); err == nil && s != nil {
			currency := s.DefaultCurrency
			if currency == "" {
				currency = "ETB"
			}
			return s.PlatformFeeBPS, currency
		}
	}
	return 500, "ETB"
}

func (u *bookingUseCase) CreateBooking(ctx context.Context, userID *uuid.UUID, in CreateBookingInput) (*domain.Booking, error) {
	// Idempotent booking creation if key already exists for the same user
	if in.IdempotencyKey != nil && strings.TrimSpace(*in.IdempotencyKey) != "" {
		key := strings.TrimSpace(*in.IdempotencyKey)
		in.IdempotencyKey = &key
		if existing, err := u.bookingTx.FindByIdempotencyKey(ctx, key); err == nil && existing != nil {
			if userID != nil && existing.UserID != nil && *existing.UserID == *userID {
				return existing, nil
			}
			return nil, domain.NewConflict("booking", "idempotency key already used")
		}
	}

	// Validate event exists and is sellable
	event, err := u.eventRepo.FindByID(ctx, in.EventID)
	if err != nil {
		return nil, err
	}
	if !event.IsSellable(time.Now().UTC()) {
		return nil, domain.NewConflict("event", "event is not available for booking")
	}

	// Validate ticket type exists and belongs to the event
	ticketType, err := u.ttRepo.FindByID(ctx, in.TicketTypeID)
	if err != nil {
		return nil, err
	}
	if ticketType.EventID != in.EventID {
		return nil, domain.NewValidation(map[string]string{"ticket_type_id": "ticket type does not belong to this event"})
	}
	if err := ticketType.ValidateQuantity(in.Quantity); err != nil {
		return nil, err
	}

	feeBPS, currency := u.currentFeeConfig(ctx)
	if ticketType.Currency != "" {
		currency = ticketType.Currency
	}

	now := time.Now().UTC()
	expiresAt := now.Add(15 * time.Minute)

	subtotal := ticketType.PriceMinor * int64(in.Quantity)
	feeMinor := domain.CalculateFee(subtotal, feeBPS)

	booking := &domain.Booking{
		ID:               uuid.New(),
		Reference:        generateReference(),
		UserID:           userID,
		EventID:          in.EventID,
		Channel:          domain.ChannelOnline,
		Status:           domain.BookingPending,
		SubtotalMinor:    subtotal,
		PlatformFeeMinor: feeMinor,
		TotalMinor:       subtotal,
		Currency:         currency,
		IdempotencyKey:   in.IdempotencyKey,
		CustomerName:     in.CustomerName,
		CustomerPhone:    in.CustomerPhone,
		ExpiresAt:        &expiresAt,
		CreatedAt:        now,
		UpdatedAt:        now,
	}

	items := []*domain.BookingItem{
		{
			ID:             uuid.New(),
			BookingID:      booking.ID,
			TicketTypeID:   in.TicketTypeID,
			Quantity:       in.Quantity,
			UnitPriceMinor: ticketType.PriceMinor,
			LineTotalMinor: subtotal,
			CreatedAt:      now,
		},
	}

	if err := u.bookingTx.CreateOnlineBookingTx(ctx, in.TicketTypeID, in.Quantity, booking, items); err != nil {
		return nil, err
	}
	metrics.BookingsCreatedTotal.WithLabelValues(string(domain.ChannelOnline)).Inc()

	return booking, nil
}

func (u *bookingUseCase) PayBooking(ctx context.Context, bookingID uuid.UUID, actorID uuid.UUID, actorRole domain.Role, in PayBookingInput) (*domain.Booking, error) {
	booking, err := u.bookingRepo.FindByID(ctx, bookingID)
	if err != nil {
		return nil, err
	}

	// Authorization: admins/organizers/staff can pay any booking; attendees only their own
	isStaffOrAdmin := actorRole == domain.RoleAdmin || actorRole == domain.RoleOrganizer || actorRole.IsStaff()
	if !isStaffOrAdmin {
		if booking.UserID == nil || *booking.UserID != actorID {
			return nil, domain.NewForbidden("you do not own this booking")
		}
		if in.Method == domain.PaymentCash {
			return nil, domain.NewForbidden("cash payments are only permitted through POS staff")
		}
	}

	if booking.Status != domain.BookingPending {
		return nil, domain.NewConflict("booking", "booking is not in a payable state")
	}

	now := time.Now().UTC()
	if booking.ExpiresAt != nil && now.After(*booking.ExpiresAt) {
		return nil, domain.NewConflict("booking", "booking reservation has expired")
	}

	event, err := u.eventRepo.FindByID(ctx, booking.EventID)
	if err != nil {
		return nil, err
	}

	var idempotencyKey *string
	var idempotencyStr string
	if in.IdempotencyKey != nil && strings.TrimSpace(*in.IdempotencyKey) != "" {
		k := strings.TrimSpace(*in.IdempotencyKey)
		idempotencyKey = &k
		idempotencyStr = k

		// Prevent reusing a payment idempotency key across attempts
		if existingPay, err := u.paymentRepo.FindByIdempotencyKey(ctx, k); err == nil && existingPay != nil {
			if existingPay.BookingID != bookingID {
				return nil, domain.NewConflict("payment", "idempotency key already used for another booking")
			}
			if existingPay.Status == domain.PaymentSucceeded {
				return nil, domain.NewConflict("booking", "booking is not in a payable state")
			}
			// Previous attempt with the same key failed; return same failure reason without recharging.
			reason := "previous payment attempt failed"
			if existingPay.FailureReason != nil && *existingPay.FailureReason != "" {
				reason = *existingPay.FailureReason
			}
			return nil, domain.NewPaymentFailed("DUPLICATE_FAILED_ATTEMPT", reason)
		}
	}

	payerPhone := strings.TrimSpace(in.PayerPhone)
	if payerPhone == "" && booking.CustomerPhone != nil {
		payerPhone = *booking.CustomerPhone
	}

	// Execute charge through the PaymentGateway abstraction (in-process simulator or external HTTP mock).
	chargeResult, err := u.chargeOrDefault(ctx, domain.ChargeRequest{
		BookingID:        booking.ID,
		BookingReference: booking.Reference,
		AmountMinor:      booking.TotalMinor,
		Currency:         booking.Currency,
		Method:           in.Method,
		Provider:         in.Provider,
		IdempotencyKey:   idempotencyStr,
		PayerPhone:       payerPhone,
		SimulateOutcome:  in.SimulateOutcome,
	})
	if err != nil {
		return nil, err
	}

	processedAt := chargeResult.ProcessedAt
	if processedAt.IsZero() {
		processedAt = time.Now().UTC()
	}

	// Hosted aggregator flow: payment is pending user action at checkout_url.
	if chargeResult.Status == domain.PaymentPending {
		pendingPay := &domain.Payment{
			ID:             uuid.New(),
			BookingID:      bookingID,
			Method:         in.Method,
			Status:         domain.PaymentPending,
			AmountMinor:    booking.TotalMinor,
			Currency:       booking.Currency,
			Provider:       chargeResult.Provider,
			IdempotencyKey: idempotencyKey,
			CreatedAt:      processedAt,
			UpdatedAt:      processedAt,
		}
		if dbErr := u.bookingTx.RecordPaymentAttempt(ctx, pendingPay); dbErr != nil {
			return nil, dbErr
		}
		if chargeResult.CheckoutURL != "" {
			url := chargeResult.CheckoutURL
			booking.CheckoutURL = &url
		}
		return booking, nil
	}

	// If the payment failed, record the immutable failed attempt and keep the booking pending for retry.
	if chargeResult.Status != domain.PaymentSucceeded {
		reason := chargeResult.FailureReason
		if reason == "" {
			reason = "payment was declined by the gateway"
		}
		failedPay := &domain.Payment{
			ID:             uuid.New(),
			BookingID:      bookingID,
			Method:         in.Method,
			Status:         domain.PaymentFailed,
			AmountMinor:    booking.TotalMinor,
			Currency:       booking.Currency,
			Provider:       chargeResult.Provider,
			IdempotencyKey: idempotencyKey,
			FailureReason:  &reason,
			CreatedAt:      processedAt,
			UpdatedAt:      processedAt,
		}
		if dbErr := u.bookingTx.RecordPaymentAttempt(ctx, failedPay); dbErr != nil {
			return nil, dbErr
		}
		metrics.PaymentsProcessedTotal.WithLabelValues(chargeResult.Provider, string(domain.PaymentFailed)).Inc()
		return nil, domain.NewPaymentFailed(chargeResult.FailureCode, reason)
	}

	payRecord := &domain.Payment{
		ID:             uuid.New(),
		BookingID:      bookingID,
		Method:         in.Method,
		Status:         domain.PaymentSucceeded,
		AmountMinor:    booking.TotalMinor,
		Currency:       booking.Currency,
		Provider:       chargeResult.Provider,
		IdempotencyKey: idempotencyKey,
		PaidAt:         &processedAt,
		CreatedAt:      processedAt,
		UpdatedAt:      processedAt,
	}
	updatedBooking, err := u.bookingTx.CompletePaymentTx(ctx, bookingID, event.OrganizerID, payRecord, processedAt, func() (string, string, error) {
		qrToken, genErr := generateQRToken()
		if genErr != nil {
			return "", "", genErr
		}
		return generateTicketNumber(), qrToken, nil
	})
	if err != nil {
		return nil, err
	}
	metrics.PaymentsProcessedTotal.WithLabelValues(chargeResult.Provider, string(domain.PaymentSucceeded)).Inc()

	// Dispatch ticket sale confirmation email for online bookings.
	if u.emailDispatcher != nil && booking.UserID != nil {
		go func() {
			ctx := context.Background()
			user, err := u.userRepo.FindByID(ctx, *booking.UserID)
			if err != nil || user.Email == "" {
				return
			}
			tickets, err := u.ticketRepo.ListByBooking(ctx, booking.ID)
			if err != nil {
				return
			}
			if len(tickets) == 0 {
				return
			}
			// Send one email per ticket (each with its own QR token).
			for _, t := range tickets {
				_ = u.emailDispatcher.DispatchTicketSaleEmail(
					ctx,
					user.Email,
					user.Name,
					event.Title,
					event.Venue,
					event.StartAt.Format("Jan 2, 2006 15:04"),
					t.TicketNumber,
					t.QRToken,
					booking.Reference,
					fmt.Sprintf("%s %d", booking.Currency, booking.TotalMinor/100),
				)
			}
		}()
	}

	return updatedBooking, nil
}

func (u *bookingUseCase) GetBooking(ctx context.Context, bookingID uuid.UUID, userID uuid.UUID) (*domain.Booking, error) {
	booking, err := u.bookingRepo.FindByID(ctx, bookingID)
	if err != nil {
		return nil, err
	}
	if booking.UserID != nil && *booking.UserID != userID {
		return nil, domain.NewForbidden("you do not own this booking")
	}
	return booking, nil
}

func (u *bookingUseCase) ListBookings(ctx context.Context, userID uuid.UUID, page, limit int) ([]*domain.Booking, int64, error) {
	return u.bookingRepo.ListByUser(ctx, userID, page, limit)
}

func (u *bookingUseCase) ListTickets(ctx context.Context, userID uuid.UUID, page, limit int) ([]*domain.Ticket, int64, error) {
	return u.ticketRepo.ListByUser(ctx, userID, page, limit)
}

func (u *bookingUseCase) ListTicketsByBooking(ctx context.Context, bookingID uuid.UUID) ([]*domain.Ticket, error) {
	return u.ticketRepo.ListByBooking(ctx, bookingID)
}

func (u *bookingUseCase) ListBookingItems(ctx context.Context, bookingID uuid.UUID) ([]*domain.BookingItem, error) {
	return u.bookingRepo.ListItemsByBooking(ctx, bookingID)
}

func (u *bookingUseCase) ListPaymentsByBooking(ctx context.Context, bookingID uuid.UUID) ([]*domain.Payment, error) {
	return u.paymentRepo.ListByBooking(ctx, bookingID)
}

func (u *bookingUseCase) GetEvent(ctx context.Context, eventID uuid.UUID) (*domain.Event, error) {
	return u.eventRepo.FindByID(ctx, eventID)
}

func (u *bookingUseCase) ValidateTicket(ctx context.Context, qrToken string) (*domain.Ticket, *domain.Booking, error) {
	ticket, err := u.ticketRepo.FindByQRToken(ctx, qrToken)
	if err != nil {
		return nil, nil, err
	}
	booking, err := u.bookingRepo.FindByID(ctx, ticket.BookingID)
	if err != nil {
		return nil, nil, err
	}

	if ticket.Status != domain.TicketValid {
		return ticket, booking, domain.NewConflict("ticket", "ticket is not valid for entry")
	}
	return ticket, booking, nil
}

func (u *bookingUseCase) ValidateTicketWithRole(ctx context.Context, qrToken string, actorID uuid.UUID, actorRole domain.Role) (*domain.Ticket, *domain.Booking, error) {
	if actorRole != domain.RoleAdmin && actorRole != domain.RoleOrganizer && actorRole != domain.RoleScanner && actorRole != domain.RolePOS {
		return nil, nil, domain.NewForbidden("only authorized gate staff can validate tickets")
	}

	if actorRole == domain.RolePOS && u.settingsRepo != nil {
		settings, err := u.settingsRepo.Get(ctx)
		if err != nil {
			return nil, nil, err
		}
		if !settings.POSCanScan {
			return nil, nil, domain.NewForbidden("POS scanning is disabled by administrator")
		}
	}

	ticket, err := u.ticketRepo.FindByQRToken(ctx, qrToken)
	if err != nil {
		return nil, nil, err
	}

	switch actorRole {
	case domain.RoleOrganizer:
		ev, err := u.eventRepo.FindByID(ctx, ticket.EventID)
		if err != nil {
			return nil, nil, err
		}
		profile, err := u.organizerRepo.FindByUserID(ctx, actorID)
		if err != nil || ev.OrganizerID != profile.ID {
			return nil, nil, domain.NewForbidden("you do not own this event")
		}
	case domain.RoleScanner, domain.RolePOS:
		assigned, err := u.assignmentRepo.Exists(ctx, ticket.EventID, actorID, actorRole)
		if err != nil {
			return nil, nil, err
		}
		if !assigned && actorRole == domain.RolePOS {
			assigned, err = u.assignmentRepo.Exists(ctx, ticket.EventID, actorID, domain.RoleScanner)
			if err != nil {
				return nil, nil, err
			}
		}
		if !assigned {
			return nil, nil, domain.NewForbidden("you are not assigned to this event")
		}
	}

	booking, err := u.bookingRepo.FindByID(ctx, ticket.BookingID)
	if err != nil {
		return nil, nil, err
	}
	if ticket.Status != domain.TicketValid {
		return ticket, booking, domain.NewConflict("ticket", "ticket is not valid for entry")
	}
	return ticket, booking, nil
}

func (u *bookingUseCase) CheckInTicket(ctx context.Context, qrToken string, scannerID uuid.UUID) (*domain.Ticket, error) {
	return u.CheckInTicketWithRole(ctx, qrToken, scannerID, domain.RoleScanner)
}

func (u *bookingUseCase) CheckInTicketWithRole(ctx context.Context, qrToken string, actorID uuid.UUID, actorRole domain.Role) (*domain.Ticket, error) {
	if actorRole == domain.RolePOS {
		settings, err := u.settingsRepo.Get(ctx)
		if err != nil {
			return nil, err
		}
		if !settings.POSCanScan {
			return nil, domain.NewForbidden("POS scanning is disabled by administrator")
		}
	} else if actorRole != domain.RoleScanner {
		return nil, domain.NewForbidden("only scanners can check in tickets")
	}

	ticket, err := u.ticketRepo.FindByQRToken(ctx, qrToken)
	if err != nil {
		return nil, err
	}

	// Verify staff member is assigned to this event (scanner or POS when enabled)
	assigned, err := u.assignmentRepo.Exists(ctx, ticket.EventID, actorID, actorRole)
	if err != nil {
		return nil, err
	}
	if !assigned && actorRole == domain.RolePOS {
		assigned, err = u.assignmentRepo.Exists(ctx, ticket.EventID, actorID, domain.RoleScanner)
		if err != nil {
			return nil, err
		}
	}
	if !assigned {
		return nil, domain.NewForbidden("staff member is not assigned to this event")
	}

	scannerID := actorID
	now := time.Now().UTC()
	checked, err := u.bookingTx.CheckInTicketTx(ctx, ticket.ID, scannerID, domain.CheckInQR, now)
	if err != nil {
		metrics.CheckInsTotal.WithLabelValues("rejected").Inc()
		return nil, err
	}
	metrics.CheckInsTotal.WithLabelValues("success").Inc()
	return checked, nil
}

func (u *bookingUseCase) CreatePOSSale(ctx context.Context, posUserID uuid.UUID, actorRole domain.Role, in CreatePOSSaleInput) (*domain.Booking, error) {
	// Validate event exists and is sellable
	event, err := u.eventRepo.FindByID(ctx, in.EventID)
	if err != nil {
		return nil, err
	}
	if !event.IsSellable(time.Now().UTC()) {
		return nil, domain.NewConflict("event", "event is not available for booking")
	}

	// Enforce POS assignment / organizer ownership
	switch actorRole {
	case domain.RolePOS:
		assigned, err := u.assignmentRepo.Exists(ctx, in.EventID, posUserID, domain.RolePOS)
		if err != nil {
			return nil, err
		}
		if !assigned {
			return nil, domain.NewForbidden("POS staff is not assigned to this event")
		}
	case domain.RoleOrganizer:
		profile, err := u.organizerRepo.FindByUserID(ctx, posUserID)
		if err != nil {
			return nil, err
		}
		if event.OrganizerID != profile.ID {
			return nil, domain.NewForbidden("you do not own this event")
		}
	case domain.RoleAdmin:
		// allowed
	default:
		return nil, domain.NewForbidden("only assigned POS staff, event organizer, or admin can create POS sales")
	}

	// Idempotent POS sale check
	if in.IdempotencyKey != nil && strings.TrimSpace(*in.IdempotencyKey) != "" {
		k := strings.TrimSpace(*in.IdempotencyKey)
		in.IdempotencyKey = &k
		if existing, err := u.bookingTx.FindByIdempotencyKey(ctx, k); err == nil && existing != nil {
			if existing.POSUserID != nil && *existing.POSUserID == posUserID {
				return existing, nil
			}
			return nil, domain.NewConflict("booking", "idempotency key already used")
		}
	}

	// Validate ticket type
	ticketType, err := u.ttRepo.FindByID(ctx, in.TicketTypeID)
	if err != nil {
		return nil, err
	}
	if ticketType.EventID != in.EventID {
		return nil, domain.NewValidation(map[string]string{"ticket_type_id": "ticket type does not belong to this event"})
	}
	if err := ticketType.ValidateQuantity(in.Quantity); err != nil {
		return nil, err
	}

	feeBPS, currency := u.currentFeeConfig(ctx)
	if ticketType.Currency != "" {
		currency = ticketType.Currency
	}

	now := time.Now().UTC()
	subtotal := ticketType.PriceMinor * int64(in.Quantity)
	feeMinor := domain.CalculateFee(subtotal, feeBPS)

	booking := &domain.Booking{
		ID:               uuid.New(),
		Reference:        generateReference(),
		UserID:           nil, // walk-in customer
		EventID:          in.EventID,
		Channel:          domain.ChannelPOS,
		Status:           domain.BookingPaid, // POS cash sales settle immediately
		SubtotalMinor:    subtotal,
		PlatformFeeMinor: feeMinor,
		TotalMinor:       subtotal,
		Currency:         currency,
		POSUserID:        &posUserID,
		CustomerName:     in.CustomerName,
		CustomerPhone:    in.CustomerPhone,
		IdempotencyKey:   in.IdempotencyKey,
		PaidAt:           &now,
		CreatedAt:        now,
		UpdatedAt:        now,
	}

	// Record cash settlement through payment gateway for consistent provider audit trail
	chargeResult, err := u.chargeOrDefault(ctx, domain.ChargeRequest{
		BookingID:        booking.ID,
		BookingReference: booking.Reference,
		AmountMinor:      booking.TotalMinor,
		Currency:         booking.Currency,
		Method:           domain.PaymentCash,
		Provider:         "cash",
	})
	if err != nil {
		return nil, err
	}
	if chargeResult.Status != domain.PaymentSucceeded {
		return nil, domain.NewPaymentFailed(chargeResult.FailureCode, chargeResult.FailureReason)
	}

	items := []*domain.BookingItem{
		{
			ID:             uuid.New(),
			BookingID:      booking.ID,
			TicketTypeID:   in.TicketTypeID,
			Quantity:       in.Quantity,
			UnitPriceMinor: ticketType.PriceMinor,
			LineTotalMinor: subtotal,
			CreatedAt:      now,
		},
	}

	payRecord := &domain.Payment{
		ID:          uuid.New(),
		BookingID:   booking.ID,
		Method:      domain.PaymentCash,
		Status:      domain.PaymentSucceeded,
		AmountMinor: booking.TotalMinor,
		Currency:    booking.Currency,
		Provider:    chargeResult.Provider,
		PaidAt:      &now,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	tickets := make([]*domain.Ticket, 0, in.Quantity)
	for i := 0; i < in.Quantity; i++ {
		qrToken, genErr := generateQRToken()
		if genErr != nil {
			return nil, genErr
		}
		tickets = append(tickets, &domain.Ticket{
			ID:           uuid.New(),
			TicketNumber: generateTicketNumber(),
			QRToken:      qrToken,
			BookingID:    booking.ID,
			EventID:      in.EventID,
			TicketTypeID: in.TicketTypeID,
			Status:       domain.TicketValid,
			IssuedAt:     now,
			CreatedAt:    now,
			UpdatedAt:    now,
		})
	}
	err = u.bookingTx.CreatePOSSaleTx(ctx, in.TicketTypeID, in.Quantity, event.OrganizerID, booking, items, payRecord, tickets)
	if err != nil {
		return nil, err
	}
	metrics.BookingsCreatedTotal.WithLabelValues(string(domain.ChannelPOS)).Inc()
	metrics.PaymentsProcessedTotal.WithLabelValues(chargeResult.Provider, string(domain.PaymentSucceeded)).Inc()

	return booking, nil
}

func (u *bookingUseCase) RefundBooking(ctx context.Context, bookingID uuid.UUID, actorID uuid.UUID, actorRole domain.Role) (*domain.Booking, error) {
	booking, err := u.bookingRepo.FindByID(ctx, bookingID)
	if err != nil {
		return nil, err
	}

	if booking.Status != domain.BookingPaid {
		return nil, domain.NewConflict("booking", "only paid bookings can be refunded")
	}

	// Authorization: admin can refund any booking; organizer can refund bookings for their own events.
	if actorRole != domain.RoleAdmin {
		event, err := u.eventRepo.FindByID(ctx, booking.EventID)
		if err != nil {
			return nil, err
		}
		var organizerID uuid.UUID
		profile, profErr := u.organizerRepo.FindByUserID(ctx, actorID)
		if profErr != nil {
			return nil, profErr
		}
		organizerID = profile.ID
		if event.OrganizerID != organizerID {
			return nil, domain.NewForbidden("you do not own this event")
		}
	}

	event, err := u.eventRepo.FindByID(ctx, booking.EventID)
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	return u.bookingTx.RefundBookingTx(ctx, bookingID, event.OrganizerID, now)
}

func (u *bookingUseCase) RequestRefund(ctx context.Context, userID uuid.UUID, bookingID uuid.UUID) (*domain.RefundRequest, error) {
	booking, err := u.bookingRepo.FindByID(ctx, bookingID)
	if err != nil {
		return nil, err
	}

	if booking.UserID == nil || *booking.UserID != userID {
		return nil, domain.NewForbidden("you do not own this booking")
	}

	if booking.Status != domain.BookingPaid {
		return nil, domain.NewConflict("booking", "only paid bookings can be refunded")
	}

	event, err := u.eventRepo.FindByID(ctx, booking.EventID)
	if err != nil {
		return nil, err
	}

	settings, err := u.settingsRepo.Get(ctx)
	if err != nil {
		return nil, err
	}

	if !settings.RefundEnabledForOnline {
		return nil, domain.NewConflict("refund", "online refund requests are not enabled")
	}

	// Check if a refund request already exists for this booking
	existing, err := u.refundRepo.FindByBooking(ctx, bookingID)
	if err == nil && existing != nil {
		return existing, nil
	}

	now := time.Now().UTC()
	platformFeeBPS := settings.PlatformFeeBPS
	if platformFeeBPS < 0 {
		platformFeeBPS = 0
	}
	if platformFeeBPS > 10000 {
		platformFeeBPS = 10000
	}

	platformFeeKept := domain.CalculateFee(booking.TotalMinor, platformFeeBPS)
	refundToAttendee := booking.TotalMinor - platformFeeKept

	req := &domain.RefundRequest{
		ID:                    uuid.New(),
		BookingID:             booking.ID,
		UserID:                userID,
		OrganizerID:           event.OrganizerID,
		AmountMinor:           booking.TotalMinor,
		Currency:              booking.Currency,
		PlatformFeeKeptMinor:  platformFeeKept,
		RefundToAttendeeMinor: refundToAttendee,
		Status:                domain.RefundPending,
		RequestedAt:           now,
		CreatedAt:             now,
		UpdatedAt:             now,
	}

	if err := u.refundRepo.Create(ctx, req); err != nil {
		return nil, err
	}
	return req, nil
}

func (u *bookingUseCase) ReleaseExpiredReservations(ctx context.Context, now time.Time) (int64, error) {
	expired, err := u.bookingRepo.ListExpired(ctx, now)
	if err != nil {
		return 0, err
	}
	var released int64
	for _, b := range expired {
		ok, err := u.bookingTx.ReleaseExpiredBookingTx(ctx, b.ID, now)
		if err != nil {
			return released, err
		}
		if ok {
			released++
		}
	}
	return released, nil
}

func (u *bookingUseCase) SettlePaymentWebhook(ctx context.Context, bookingID uuid.UUID, provider, providerRef string, status domain.PaymentStatus, failureReason string, processedAt time.Time) error {
	booking, err := u.bookingRepo.FindByID(ctx, bookingID)
	if err != nil {
		return err
	}
	if booking.Status == domain.BookingPaid {
		return nil // idempotent webhook delivery
	}
	if booking.Status != domain.BookingPending {
		return domain.NewConflict("booking", "booking is not in a pending state")
	}
	if processedAt.IsZero() {
		processedAt = time.Now().UTC()
	}
	if provider == "" {
		provider = "http"
	}

	if status != domain.PaymentSucceeded {
		reason := strings.TrimSpace(failureReason)
		if reason == "" {
			reason = "payment was declined by the aggregator"
		}
		failedPay := &domain.Payment{
			ID:            uuid.New(),
			BookingID:     bookingID,
			Method:        domain.PaymentOnline,
			Status:        domain.PaymentFailed,
			AmountMinor:   booking.TotalMinor,
			Currency:      booking.Currency,
			Provider:      provider,
			FailureReason: &reason,
			CreatedAt:     processedAt,
			UpdatedAt:     processedAt,
		}
		if err := u.bookingTx.RecordPaymentAttempt(ctx, failedPay); err != nil {
			return err
		}
		metrics.PaymentsProcessedTotal.WithLabelValues(provider, string(domain.PaymentFailed)).Inc()
		return nil
	}

	event, err := u.eventRepo.FindByID(ctx, booking.EventID)
	if err != nil {
		return err
	}
	payRecord := &domain.Payment{
		ID:          uuid.New(),
		BookingID:   bookingID,
		Method:      domain.PaymentOnline,
		Status:      domain.PaymentSucceeded,
		AmountMinor: booking.TotalMinor,
		Currency:    booking.Currency,
		Provider:    provider,
		PaidAt:      &processedAt,
		CreatedAt:   processedAt,
		UpdatedAt:   processedAt,
	}
	_, err = u.bookingTx.CompletePaymentTx(ctx, bookingID, event.OrganizerID, payRecord, processedAt, func() (string, string, error) {
		qrToken, genErr := generateQRToken()
		if genErr != nil {
			return "", "", genErr
		}
		return generateTicketNumber(), qrToken, nil
	})
	if err != nil {
		return err
	}
	metrics.PaymentsProcessedTotal.WithLabelValues(provider, string(domain.PaymentSucceeded)).Inc()
	return nil
}

func (u *bookingUseCase) chargeOrDefault(ctx context.Context, req domain.ChargeRequest) (*domain.ChargeResult, error) {
	if u.paymentGateway != nil {
		return u.paymentGateway.Charge(ctx, req)
	}
	provider := req.Provider
	if provider == "" {
		provider = "simulated"
	}
	return &domain.ChargeResult{
		Status:            domain.PaymentSucceeded,
		Provider:          provider,
		ProviderReference: fmt.Sprintf("sim-default-%s", req.BookingReference),
		ProcessedAt:       time.Now().UTC(),
	}, nil
}

func generateReference() string {
	b := make([]byte, 6)
	if _, err := rand.Read(b); err != nil {
		return "TF" + strings.ToUpper(uuid.NewString()[:10])
	}
	return "TF" + strings.ToUpper(hex.EncodeToString(b))
}

func generateTicketNumber() string {
	return "TKT-" + strings.ToUpper(uuid.NewString()[:12])
}

func generateQRToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}
