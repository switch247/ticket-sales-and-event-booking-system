package application

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"strings"
	"time"

	"github.com/brothers-it/ticket-platform/api/internal/domain"
	"github.com/brothers-it/ticket-platform/api/internal/infrastructure/persistence/postgres/model"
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
	GetEvent(ctx context.Context, eventID uuid.UUID) (*domain.Event, error)
	ValidateTicket(ctx context.Context, qrToken string) (*domain.Ticket, *domain.Booking, error)
	CheckInTicket(ctx context.Context, qrToken string, scannerID uuid.UUID) (*domain.Ticket, error)
	CreatePOSSale(ctx context.Context, posUserID uuid.UUID, in CreatePOSSaleInput) (*domain.Booking, error)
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
	Method         domain.PaymentMethod
	IdempotencyKey *string
	Provider       string
}

type CreatePOSSaleInput struct {
	EventID       uuid.UUID
	TicketTypeID  uuid.UUID
	Quantity      int
	CustomerName  *string
	CustomerPhone *string
}

type bookingUseCase struct {
	bookingRepo    domain.BookingRepository
	ticketRepo     domain.TicketRepository
	eventRepo      domain.EventRepository
	ttRepo         domain.TicketTypeRepository
	assignmentRepo domain.EventAssignmentRepository
	db             *gorm.DB
}

// NewBookingUseCase constructs the booking service.
func NewBookingUseCase(
	bookingRepo domain.BookingRepository,
	ticketRepo domain.TicketRepository,
	eventRepo domain.EventRepository,
	ttRepo domain.TicketTypeRepository,
	assignmentRepo domain.EventAssignmentRepository,
	db *gorm.DB,
) BookingUseCase {
	return &bookingUseCase{
		bookingRepo:    bookingRepo,
		ticketRepo:     ticketRepo,
		eventRepo:      eventRepo,
		ttRepo:         ttRepo,
		assignmentRepo: assignmentRepo,
		db:             db,
	}
}

func (u *bookingUseCase) CreateBooking(ctx context.Context, userID *uuid.UUID, in CreateBookingInput) (*domain.Booking, error) {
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

	now := time.Now().UTC()
	expiresAt := now.Add(15 * time.Minute)

	booking := &domain.Booking{
		ID:             uuid.New(),
		Reference:      generateReference(),
		UserID:         userID,
		EventID:        in.EventID,
		Channel:        domain.ChannelOnline,
		Status:         domain.BookingPending,
		Currency:       "ETB",
		IdempotencyKey: in.IdempotencyKey,
		CustomerName:   in.CustomerName,
		CustomerPhone:  in.CustomerPhone,
		ExpiresAt:      &expiresAt,
		CreatedAt:      now,
		UpdatedAt:      now,
	}

	items := []*domain.BookingItem{
		{
			ID:             uuid.New(),
			BookingID:      booking.ID,
			TicketTypeID:   in.TicketTypeID,
			Quantity:       in.Quantity,
			UnitPriceMinor: ticketType.PriceMinor,
			LineTotalMinor: ticketType.PriceMinor * int64(in.Quantity),
			CreatedAt:      now,
		},
	}

	booking.SubtotalMinor = items[0].LineTotalMinor
	booking.PlatformFeeMinor = 0
	booking.TotalMinor = booking.SubtotalMinor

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

		// Create booking and items within the same transaction (using tx directly)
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
	}

	if booking.Status != domain.BookingPending {
		return nil, domain.NewConflict("booking", "booking is not in a payable state")
	}

	now := time.Now().UTC()

	payment := &domain.Payment{
		ID:             uuid.New(),
		BookingID:      bookingID,
		Method:         in.Method,
		Status:         domain.PaymentSucceeded, // simulated payment always succeeds
		AmountMinor:    booking.TotalMinor,
		Currency:       booking.Currency,
		Provider:       in.Provider,
		IdempotencyKey: in.IdempotencyKey,
		PaidAt:         &now,
		CreatedAt:      now,
		UpdatedAt:      now,
	}

	// Update booking to paid
	booking.Status = domain.BookingPaid
	booking.PaidAt = &now
	booking.UpdatedAt = now

	err = u.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// Create payment record within the same transaction (using tx directly)
		payModel := model.PaymentModel{
			ID:             payment.ID,
			BookingID:      payment.BookingID,
			Method:         string(payment.Method),
			Status:         string(payment.Status),
			AmountMinor:    payment.AmountMinor,
			Currency:       payment.Currency,
			Provider:       payment.Provider,
			IdempotencyKey: payment.IdempotencyKey,
			FailureReason:  payment.FailureReason,
			PaidAt:         payment.PaidAt,
			CreatedAt:      payment.CreatedAt,
			UpdatedAt:      payment.UpdatedAt,
		}
		if err := tx.WithContext(ctx).Create(&payModel).Error; err != nil {
			return err
		}

		// Update booking status to paid (only if still pending)
		if err := tx.WithContext(ctx).
			Model(&domain.Booking{}).
			Where("id = ? AND status = ?", bookingID, domain.BookingPending).
			Updates(map[string]any{
				"status":     domain.BookingPaid,
				"paid_at":    now,
				"updated_at": now,
			}).Error; err != nil {
			return err
		}

		// Fetch booking items to know ticket types and quantities
		var itemModels []model.BookingItemModel
		if err := tx.WithContext(ctx).Where("booking_id = ?", bookingID).Find(&itemModels).Error; err != nil {
			return err
		}

		// Generate tickets: one per unit of quantity
		var tickets []*domain.Ticket
		for _, im := range itemModels {
			for i := 0; i < im.Quantity; i++ {
				qrToken, err := generateQRToken()
				if err != nil {
					return err
				}
				tickets = append(tickets, &domain.Ticket{
					ID:           uuid.New(),
					TicketNumber: generateTicketNumber(),
					QRToken:      qrToken,
					BookingID:    bookingID,
					EventID:      booking.EventID,
					TicketTypeID: im.TicketTypeID,
					Status:       domain.TicketValid,
					IssuedAt:     now,
					CreatedAt:    now,
					UpdatedAt:    now,
				})
			}
		}

		if len(tickets) > 0 {
			ticketModels := make([]model.TicketModel, 0, len(tickets))
			for _, tk := range tickets {
				ticketModels = append(ticketModels, model.TicketModel{
					ID:           tk.ID,
					TicketNumber: tk.TicketNumber,
					QRToken:      tk.QRToken,
					BookingID:    tk.BookingID,
					EventID:      tk.EventID,
					TicketTypeID: tk.TicketTypeID,
					Status:       string(tk.Status),
					IssuedAt:     tk.IssuedAt,
					UsedAt:       tk.UsedAt,
					UsedBy:       tk.UsedBy,
					CreatedAt:    tk.CreatedAt,
					UpdatedAt:    tk.UpdatedAt,
				})
			}
			if err := tx.WithContext(ctx).Create(&ticketModels).Error; err != nil {
				return err
			}
		}

		return nil
	})
	if err != nil {
		return nil, err
	}

	return booking, nil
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
	ticket, err := u.ticketRepo.FindByQRToken(ctx, qrToken)
	if err != nil {
		return nil, err
	}

	if ticket.Status != domain.TicketValid {
		return nil, domain.NewConflict("ticket", "ticket is not valid for check-in")
	}

	// Verify scanner is assigned to this event
	assigned, err := u.assignmentRepo.Exists(ctx, ticket.EventID, scannerID, domain.RoleScanner)
	if err != nil {
		return nil, err
	}
	if !assigned {
		return nil, domain.NewForbidden("scanner is not assigned to this event")
	}

	now := time.Now().UTC()
	if err := u.ticketRepo.MarkUsed(ctx, ticket.ID, scannerID); err != nil {
		return nil, err
	}

	// Create check-in record within same transaction
	err = u.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		checkIn := &model.CheckInModel{
			ID:          uuid.New(),
			TicketID:    ticket.ID,
			EventID:     ticket.EventID,
			ScannerID:   scannerID,
			Method:      string(domain.CheckInQR),
			CheckedInAt: now,
			CreatedAt:   now,
		}
		if err := tx.WithContext(ctx).Create(&checkIn).Error; err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	ticket.Status = domain.TicketUsed
	ticket.UsedAt = &now
	ticket.UsedBy = &scannerID
	ticket.UpdatedAt = now
	return ticket, nil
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

func (u *bookingUseCase) CreatePOSSale(ctx context.Context, posUserID uuid.UUID, in CreatePOSSaleInput) (*domain.Booking, error) {
	// Validate event exists and is sellable
	event, err := u.eventRepo.FindByID(ctx, in.EventID)
	if err != nil {
		return nil, err
	}
	if !event.IsSellable(time.Now().UTC()) {
		return nil, domain.NewConflict("event", "event is not available for booking")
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

	now := time.Now().UTC()

	booking := &domain.Booking{
		ID:            uuid.New(),
		Reference:     generateReference(),
		UserID:        nil, // walk-in customer
		EventID:       in.EventID,
		Channel:       domain.ChannelPOS,
		Status:        domain.BookingPaid, // POS sales are immediately paid (cash)
		POSUserID:     &posUserID,
		Currency:      "ETB",
		CustomerName:  in.CustomerName,
		CustomerPhone: in.CustomerPhone,
		PaidAt:        &now,
		CreatedAt:     now,
		UpdatedAt:     now,
	}

	items := []*domain.BookingItem{
		{
			ID:             uuid.New(),
			BookingID:      booking.ID,
			TicketTypeID:   in.TicketTypeID,
			Quantity:       in.Quantity,
			UnitPriceMinor: ticketType.PriceMinor,
			LineTotalMinor: ticketType.PriceMinor * int64(in.Quantity),
			CreatedAt:      now,
		},
	}

	booking.SubtotalMinor = items[0].LineTotalMinor
	booking.PlatformFeeMinor = 0
	booking.TotalMinor = booking.SubtotalMinor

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

		// Create booking and items within the same transaction (using tx directly)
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

		// Create cash payment within the same transaction
		payModel := model.PaymentModel{
			ID:          uuid.New(),
			BookingID:   booking.ID,
			Method:      string(domain.PaymentCash),
			Status:      string(domain.PaymentSucceeded),
			AmountMinor: booking.TotalMinor,
			Currency:    booking.Currency,
			Provider:    "cash",
			PaidAt:      &now,
			CreatedAt:   now,
			UpdatedAt:   now,
		}
		if err := tx.WithContext(ctx).Create(&payModel).Error; err != nil {
			return err
		}

		// Generate tickets immediately within the same transaction
		var tickets []*domain.Ticket
		for i := 0; i < in.Quantity; i++ {
			qrToken, err := generateQRToken()
			if err != nil {
				return err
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
		if len(tickets) > 0 {
			ticketModels := make([]model.TicketModel, 0, len(tickets))
			for _, tk := range tickets {
				ticketModels = append(ticketModels, model.TicketModel{
					ID:           tk.ID,
					TicketNumber: tk.TicketNumber,
					QRToken:      tk.QRToken,
					BookingID:    tk.BookingID,
					EventID:      tk.EventID,
					TicketTypeID: tk.TicketTypeID,
					Status:       string(tk.Status),
					IssuedAt:     tk.IssuedAt,
					UsedAt:       tk.UsedAt,
					UsedBy:       tk.UsedBy,
					CreatedAt:    tk.CreatedAt,
					UpdatedAt:    tk.UpdatedAt,
				})
			}
			if err := tx.WithContext(ctx).Create(&ticketModels).Error; err != nil {
				return err
			}
		}

		return nil
	})
	if err != nil {
		return nil, err
	}

	return booking, nil
}

func generateReference() string {
	b := make([]byte, 6)
	if _, err := rand.Read(b); err != nil {
		return "TF" + strings.ToUpper(uuid.NewString()[:10])
	}
	return "TF" + hex.EncodeToString(b)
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
