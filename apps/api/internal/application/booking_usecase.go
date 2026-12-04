package application

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/brothers-it/ticket-platform/api/internal/domain"
	"github.com/brothers-it/ticket-platform/api/internal/infrastructure/persistence/postgres"
	"github.com/brothers-it/ticket-platform/api/internal/infrastructure/persistence/postgres/model"
	"github.com/brothers-it/ticket-platform/api/internal/worker"
	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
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
	bookingRepo    domain.BookingRepository
	ticketRepo     domain.TicketRepository
	eventRepo      domain.EventRepository
	ttRepo         domain.TicketTypeRepository
	assignmentRepo domain.EventAssignmentRepository
	settingsRepo   domain.PlatformSettingsRepository
	paymentRepo    domain.PaymentRepository
	organizerRepo  domain.OrganizerRepository
	userRepo       domain.UserRepository
	paymentGateway domain.PaymentGateway
	refundRepo     domain.RefundRequestRepository
	emailDispatcher worker.EmailDispatcher
	db             *gorm.DB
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
	db *gorm.DB,
	opts ...BookingUseCaseOption,
) BookingUseCase {
	uc := &bookingUseCase{
		bookingRepo:    bookingRepo,
		ticketRepo:     ticketRepo,
		eventRepo:      eventRepo,
		ttRepo:         ttRepo,
		assignmentRepo: assignmentRepo,
		settingsRepo:   postgres.NewPlatformSettingsRepository(db),
		paymentRepo:    postgres.NewPaymentRepository(db),
		organizerRepo:  postgres.NewOrganizerRepository(db),
		userRepo:       postgres.NewUserRepository(db),
		refundRepo:     refundRepo,
		emailDispatcher: emailDispatcher,
		db:             db,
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
		var existing model.BookingModel
		if err := u.db.WithContext(ctx).Where("idempotency_key = ?", key).First(&existing).Error; err == nil {
			if userID != nil && existing.UserID != nil && *existing.UserID == *userID {
				return existing.ToDomain(), nil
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

	err = u.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// Lock the ticket type row to prevent oversell (SELECT ... FOR UPDATE)
		var ttModel model.TicketTypeModel
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("id = ?", in.TicketTypeID).
			First(&ttModel).Error; err != nil {
			return err
		}

		tt := ttModel.ToDomain()
		if err := tt.ValidateQuantity(in.Quantity); err != nil {
			return err
		}

		bookingM := model.BookingModel{
			ID:               booking.ID,
			Reference:        booking.Reference,
			UserID:           booking.UserID,
			EventID:          booking.EventID,
			Channel:          string(booking.Channel),
			Status:           string(booking.Status),
			SubtotalMinor:    booking.SubtotalMinor,
			PlatformFeeMinor: booking.PlatformFeeMinor,
			TotalMinor:       booking.TotalMinor,
			Currency:         booking.Currency,
			POSUserID:        booking.POSUserID,
			CustomerName:     booking.CustomerName,
			CustomerPhone:    booking.CustomerPhone,
			IdempotencyKey:   booking.IdempotencyKey,
			ExpiresAt:        booking.ExpiresAt,
			PaidAt:           booking.PaidAt,
			CancelledAt:      booking.CancelledAt,
			CreatedAt:        booking.CreatedAt,
			UpdatedAt:        booking.UpdatedAt,
		}
		if err := tx.WithContext(ctx).Create(&bookingM).Error; err != nil {
			return err
		}
		*booking = *bookingM.ToDomain()

		itemModels := make([]model.BookingItemModel, 0, len(items))
		for _, it := range items {
			itemModels = append(itemModels, model.BookingItemModel{
				ID:             it.ID,
				BookingID:      it.BookingID,
				TicketTypeID:   it.TicketTypeID,
				Quantity:       it.Quantity,
				UnitPriceMinor: it.UnitPriceMinor,
				LineTotalMinor: it.LineTotalMinor,
				CreatedAt:      it.CreatedAt,
			})
		}
		if len(itemModels) > 0 {
			if err := tx.WithContext(ctx).Create(&itemModels).Error; err != nil {
				return err
			}
		}

		// Increment sold inventory within the same transaction
		if err := u.incrementSoldInTx(tx, ctx, in.TicketTypeID, in.Quantity); err != nil {
			return err
		}

		return nil
	})
	if err != nil {
		if errors.Is(err, domain.ErrConflict) {
			return nil, err
		}
		return nil, err
	}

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
	chargeResult, err := u.paymentGateway.Charge(ctx, domain.ChargeRequest{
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

	// If the payment failed, record the immutable failed attempt and keep the booking pending for retry.
	if chargeResult.Status != domain.PaymentSucceeded {
		reason := chargeResult.FailureReason
		if reason == "" {
			reason = "payment was declined by the gateway"
		}
		failedPay := model.PaymentModel{
			ID:             uuid.New(),
			BookingID:      bookingID,
			Method:         string(in.Method),
			Status:         string(domain.PaymentFailed),
			AmountMinor:    booking.TotalMinor,
			Currency:       booking.Currency,
			Provider:       chargeResult.Provider,
			IdempotencyKey: idempotencyKey,
			FailureReason:  &reason,
			CreatedAt:      processedAt,
			UpdatedAt:      processedAt,
		}
		if dbErr := u.db.WithContext(ctx).Create(&failedPay).Error; dbErr != nil {
			return nil, dbErr
		}
		return nil, domain.NewPaymentFailed(chargeResult.FailureCode, reason)
	}

	var updatedBooking *domain.Booking
	err = u.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// Lock booking row FOR UPDATE so concurrent payments cannot race.
		var bm model.BookingModel
		if err := tx.WithContext(ctx).
			Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("id = ?", bookingID).
			First(&bm).Error; err != nil {
			return err
		}
		if domain.BookingStatus(bm.Status) != domain.BookingPending {
			return domain.NewConflict("booking", "booking is not in a payable state")
		}

		// Create succeeded payment record
		payModel := model.PaymentModel{
			ID:             uuid.New(),
			BookingID:      bookingID,
			Method:         string(in.Method),
			Status:         string(domain.PaymentSucceeded),
			AmountMinor:    bm.TotalMinor,
			Currency:       bm.Currency,
			Provider:       chargeResult.Provider,
			IdempotencyKey: idempotencyKey,
			PaidAt:         &processedAt,
			CreatedAt:      processedAt,
			UpdatedAt:      processedAt,
		}
		if err := tx.WithContext(ctx).Create(&payModel).Error; err != nil {
			return err
		}

		// Update booking status to paid
		res := tx.WithContext(ctx).
			Model(&model.BookingModel{}).
			Where("id = ? AND status = ?", bookingID, string(domain.BookingPending)).
			Updates(map[string]any{
				"status":     string(domain.BookingPaid),
				"paid_at":    processedAt,
				"updated_at": processedAt,
			})
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return domain.NewConflict("booking", "booking is not in a payable state")
		}

		bm.Status = string(domain.BookingPaid)
		bm.PaidAt = &processedAt
		bm.UpdatedAt = processedAt
		updatedBooking = bm.ToDomain()

		// Fetch booking items to generate one ticket per unit of quantity
		var itemModels []model.BookingItemModel
		if err := tx.WithContext(ctx).Where("booking_id = ?", bookingID).Find(&itemModels).Error; err != nil {
			return err
		}

		var ticketModels []model.TicketModel
		for _, im := range itemModels {
			for i := 0; i < im.Quantity; i++ {
				qrToken, err := generateQRToken()
				if err != nil {
					return err
				}
				ticketModels = append(ticketModels, model.TicketModel{
					ID:           uuid.New(),
					TicketNumber: generateTicketNumber(),
					QRToken:      qrToken,
					BookingID:    bookingID,
					EventID:      bm.EventID,
					TicketTypeID: im.TicketTypeID,
					Status:       string(domain.TicketValid),
					IssuedAt:     processedAt,
					CreatedAt:    processedAt,
					UpdatedAt:    processedAt,
				})
			}
		}
		if len(ticketModels) > 0 {
			if err := tx.WithContext(ctx).Create(&ticketModels).Error; err != nil {
				return err
			}
		}

		// Post balanced double-entry sale transaction & update organizer balance snapshot atomically.
		if err := postgres.PostSaleLedgerTx(tx, ctx, updatedBooking, event.OrganizerID); err != nil {
			return err
		}

		return nil
	})
	if err != nil {
		return nil, err
	}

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
	var checkedIn *domain.Ticket

	// Atomic single-transaction check-in: guarantees two concurrent scanners never both succeed.
	err = u.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var tm model.TicketModel
		if err := tx.WithContext(ctx).
			Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("id = ?", ticket.ID).
			First(&tm).Error; err != nil {
			return err
		}
		if domain.TicketStatus(tm.Status) != domain.TicketValid {
			return domain.NewConflict("ticket", "ticket is not valid for check-in")
		}

		res := tx.WithContext(ctx).
			Model(&model.TicketModel{}).
			Where("id = ? AND status = ?", tm.ID, string(domain.TicketValid)).
			Updates(map[string]any{
				"status":     string(domain.TicketUsed),
				"used_at":    &now,
				"used_by":    &scannerID,
				"updated_at": now,
			})
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return domain.NewConflict("ticket", "ticket is not valid for check-in")
		}

		checkIn := &model.CheckInModel{
			ID:          uuid.New(),
			TicketID:    tm.ID,
			EventID:     tm.EventID,
			ScannerID:   scannerID,
			Method:      string(domain.CheckInQR),
			CheckedInAt: now,
			CreatedAt:   now,
		}
		if err := tx.WithContext(ctx).Create(&checkIn).Error; err != nil {
			return err
		}

		tm.Status = string(domain.TicketUsed)
		tm.UsedAt = &now
		tm.UsedBy = &scannerID
		tm.UpdatedAt = now
		checkedIn = tm.ToDomain()
		return nil
	})
	if err != nil {
		return nil, err
	}

	return checkedIn, nil
}

func (u *bookingUseCase) incrementSoldInTx(tx *gorm.DB, ctx context.Context, ticketTypeID uuid.UUID, quantity int) error {
	res := tx.WithContext(ctx).
		Model(&model.TicketTypeModel{}).
		Where("id = ? AND quantity_sold + ? <= quantity_total", ticketTypeID, quantity).
		UpdateColumn("quantity_sold", gorm.Expr("quantity_sold + ?", quantity))
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return domain.NewConflict("ticket_type", "not enough tickets remaining")
	}
	return nil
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
		var existing model.BookingModel
		if err := u.db.WithContext(ctx).Where("idempotency_key = ?", k).First(&existing).Error; err == nil {
			if existing.POSUserID != nil && *existing.POSUserID == posUserID {
				return existing.ToDomain(), nil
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
	chargeResult, err := u.paymentGateway.Charge(ctx, domain.ChargeRequest{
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

	err = u.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// Lock ticket type row
		var ttModel model.TicketTypeModel
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("id = ?", in.TicketTypeID).
			First(&ttModel).Error; err != nil {
			return err
		}
		tt := ttModel.ToDomain()
		if err := tt.ValidateQuantity(in.Quantity); err != nil {
			return err
		}

		bookingM := model.BookingModel{
			ID:               booking.ID,
			Reference:        booking.Reference,
			UserID:           booking.UserID,
			EventID:          booking.EventID,
			Channel:          string(booking.Channel),
			Status:           string(booking.Status),
			SubtotalMinor:    booking.SubtotalMinor,
			PlatformFeeMinor: booking.PlatformFeeMinor,
			TotalMinor:       booking.TotalMinor,
			Currency:         booking.Currency,
			POSUserID:        booking.POSUserID,
			CustomerName:     booking.CustomerName,
			CustomerPhone:    booking.CustomerPhone,
			IdempotencyKey:   booking.IdempotencyKey,
			ExpiresAt:        booking.ExpiresAt,
			PaidAt:           booking.PaidAt,
			CancelledAt:      booking.CancelledAt,
			CreatedAt:        booking.CreatedAt,
			UpdatedAt:        booking.UpdatedAt,
		}
		if err := tx.WithContext(ctx).Create(&bookingM).Error; err != nil {
			return err
		}
		*booking = *bookingM.ToDomain()

		itemModels := make([]model.BookingItemModel, 0, len(items))
		for _, it := range items {
			itemModels = append(itemModels, model.BookingItemModel{
				ID:             it.ID,
				BookingID:      it.BookingID,
				TicketTypeID:   it.TicketTypeID,
				Quantity:       it.Quantity,
				UnitPriceMinor: it.UnitPriceMinor,
				LineTotalMinor: it.LineTotalMinor,
				CreatedAt:      it.CreatedAt,
			})
		}
		if len(itemModels) > 0 {
			if err := tx.WithContext(ctx).Create(&itemModels).Error; err != nil {
				return err
			}
		}

		if err := u.incrementSoldInTx(tx, ctx, in.TicketTypeID, in.Quantity); err != nil {
			return err
		}

		payModel := model.PaymentModel{
			ID:          uuid.New(),
			BookingID:   booking.ID,
			Method:      string(domain.PaymentCash),
			Status:      string(domain.PaymentSucceeded),
			AmountMinor: booking.TotalMinor,
			Currency:    booking.Currency,
			Provider:    chargeResult.Provider,
			PaidAt:      &now,
			CreatedAt:   now,
			UpdatedAt:   now,
		}
		if err := tx.WithContext(ctx).Create(&payModel).Error; err != nil {
			return err
		}

		ticketModels := make([]model.TicketModel, 0, in.Quantity)
		for i := 0; i < in.Quantity; i++ {
			qrToken, err := generateQRToken()
			if err != nil {
				return err
			}
			ticketModels = append(ticketModels, model.TicketModel{
				ID:           uuid.New(),
				TicketNumber: generateTicketNumber(),
				QRToken:      qrToken,
				BookingID:    booking.ID,
				EventID:      in.EventID,
				TicketTypeID: in.TicketTypeID,
				Status:       string(domain.TicketValid),
				IssuedAt:     now,
				CreatedAt:    now,
				UpdatedAt:    now,
			})
		}
		if len(ticketModels) > 0 {
			if err := tx.WithContext(ctx).Create(&ticketModels).Error; err != nil {
				return err
			}
		}

		// Post balanced double-entry cash sale ledger transaction & update organizer balance.
		if err := postgres.PostSaleLedgerTx(tx, ctx, booking, event.OrganizerID); err != nil {
			return err
		}

		return nil
	})
	if err != nil {
		return nil, err
	}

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

	now := time.Now().UTC()
	var refundedBooking *domain.Booking

	err = u.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// Lock the booking row so concurrent refunds are serialized.
		var bm model.BookingModel
		if err := tx.WithContext(ctx).
			Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("id = ?", bookingID).
			First(&bm).Error; err != nil {
			return err
		}
		if domain.BookingStatus(bm.Status) != domain.BookingPaid {
			return domain.NewConflict("booking", "booking is not in a refundable state")
		}

		// Mark the booking refunded.
		res := tx.WithContext(ctx).
			Model(&model.BookingModel{}).
			Where("id = ? AND status = ?", bookingID, string(domain.BookingPaid)).
			Updates(map[string]any{
				"status":      string(domain.BookingRefunded),
				"cancelled_at": &now,
				"updated_at":   now,
			})
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return domain.NewConflict("booking", "booking is not in a refundable state")
		}
		bm.Status = string(domain.BookingRefunded)
		bm.CancelledAt = &now
		bm.UpdatedAt = now
		refundedBooking = bm.ToDomain()

		// Mark all tickets for the booking as refunded.
		if err := tx.WithContext(ctx).
			Model(&model.TicketModel{}).
			Where("booking_id = ? AND status = ?", bookingID, string(domain.TicketValid)).
			Updates(map[string]any{
				"status":     string(domain.TicketRefunded),
				"updated_at": now,
			}).Error; err != nil {
			return err
		}

		// Restore ticket-type inventory for the refunded quantity.
		var itemModels []model.BookingItemModel
		if err := tx.WithContext(ctx).Where("booking_id = ?", bookingID).Find(&itemModels).Error; err != nil {
			return err
		}
		for _, im := range itemModels {
			if err := tx.WithContext(ctx).
				Model(&model.TicketTypeModel{}).
				Where("id = ? AND quantity_sold - ? >= 0", im.TicketTypeID, im.Quantity).
				UpdateColumn("quantity_sold", gorm.Expr("quantity_sold - ?", im.Quantity)).Error; err != nil {
				return err
			}
		}

		event, err := u.eventRepo.FindByID(ctx, booking.EventID)
		if err != nil {
			return err
		}
		// Post balanced double-entry refund ledger and adjust organizer balance.
		if err := postgres.PostRefundLedgerTx(tx, ctx, refundedBooking, event.OrganizerID); err != nil {
			return err
		}

		return nil
	})
	if err != nil {
		return nil, err
	}

	return refundedBooking, nil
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
		ID:                   uuid.New(),
		BookingID:            booking.ID,
		UserID:               userID,
		OrganizerID:          event.OrganizerID,
		AmountMinor:          booking.TotalMinor,
		Currency:             booking.Currency,
		PlatformFeeKeptMinor: platformFeeKept,
		RefundToAttendeeMinor: refundToAttendee,
		Status:               domain.RefundPending,
		RequestedAt:          now,
		CreatedAt:            now,
		UpdatedAt:            now,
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
		if err := u.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
			res := tx.WithContext(ctx).
				Model(&model.BookingModel{}).
				Where("id = ? AND status = ?", b.ID, string(domain.BookingPending)).
				Updates(map[string]any{
					"status":      string(domain.BookingExpired),
					"cancelled_at": &now,
					"updated_at":   now,
				})
			if res.Error != nil {
				return res.Error
			}
			if res.RowsAffected == 0 {
				return nil // already processed by another worker
			}

			var itemModels []model.BookingItemModel
			if err := tx.WithContext(ctx).Where("booking_id = ?", b.ID).Find(&itemModels).Error; err != nil {
				return err
			}
			for _, im := range itemModels {
				if err := tx.WithContext(ctx).
					Model(&model.TicketTypeModel{}).
					Where("id = ? AND quantity_sold - ? >= 0", im.TicketTypeID, im.Quantity).
					UpdateColumn("quantity_sold", gorm.Expr("quantity_sold - ?", im.Quantity)).Error; err != nil {
					return err
				}
			}
			released++
			return nil
		}); err != nil {
			return released, err
		}
	}
	return released, nil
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
