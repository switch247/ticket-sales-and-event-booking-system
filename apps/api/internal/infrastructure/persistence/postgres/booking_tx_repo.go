package postgres

import (
	"context"
	"fmt"
	"time"

	"github.com/switch247/ticket-sales-and-event-booking-system/api/internal/domain"
	"github.com/switch247/ticket-sales-and-event-booking-system/api/internal/infrastructure/persistence/postgres/model"
	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type bookingTxRepo struct {
	db            *gorm.DB
	settingsRepo  domain.PlatformSettingsRepository
	paymentRepo   domain.PaymentRepository
	organizerRepo domain.OrganizerRepository
	userRepo      domain.UserRepository
}

// NewBookingTxRepository constructs a GORM-backed transactional booking repository.
func NewBookingTxRepository(db *gorm.DB) domain.BookingTxRepository {
	return &bookingTxRepo{
		db:            db,
		settingsRepo:  NewPlatformSettingsRepository(db),
		paymentRepo:   NewPaymentRepository(db),
		organizerRepo: NewOrganizerRepository(db),
		userRepo:      NewUserRepository(db),
	}
}

func (r *bookingTxRepo) SettingsRepo() domain.PlatformSettingsRepository { return r.settingsRepo }
func (r *bookingTxRepo) PaymentRepo() domain.PaymentRepository           { return r.paymentRepo }
func (r *bookingTxRepo) OrganizerRepo() domain.OrganizerRepository       { return r.organizerRepo }
func (r *bookingTxRepo) UserRepo() domain.UserRepository                 { return r.userRepo }

func (r *bookingTxRepo) FindByIdempotencyKey(ctx context.Context, key string) (*domain.Booking, error) {
	var existing model.BookingModel
	if err := r.db.WithContext(ctx).Where("idempotency_key = ?", key).First(&existing).Error; err != nil {
		return nil, err
	}
	return existing.ToDomain(), nil
}

func (r *bookingTxRepo) CreateOnlineBookingTx(ctx context.Context, ticketTypeID uuid.UUID, quantity int, booking *domain.Booking, items []*domain.BookingItem) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var ttModel model.TicketTypeModel
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("id = ?", ticketTypeID).
			First(&ttModel).Error; err != nil {
			return err
		}

		tt := ttModel.ToDomain()
		if err := tt.ValidateQuantity(quantity); err != nil {
			return err
		}

		bookingM := toBookingModel(booking)
		if err := tx.WithContext(ctx).Create(&bookingM).Error; err != nil {
			return err
		}
		*booking = *bookingM.ToDomain()

		itemModels := toBookingItemModels(items)
		if len(itemModels) > 0 {
			if err := tx.WithContext(ctx).Create(&itemModels).Error; err != nil {
				return err
			}
		}

		return incrementSoldInTx(tx, ctx, ticketTypeID, quantity)
	})
}

func (r *bookingTxRepo) RecordPaymentAttempt(ctx context.Context, p *domain.Payment) error {
	pm := model.PaymentModel{
		ID:             p.ID,
		BookingID:      p.BookingID,
		Method:         string(p.Method),
		Status:         string(p.Status),
		AmountMinor:    p.AmountMinor,
		Currency:       p.Currency,
		Provider:       p.Provider,
		IdempotencyKey: p.IdempotencyKey,
		FailureReason:  p.FailureReason,
		PaidAt:         p.PaidAt,
		CreatedAt:      p.CreatedAt,
		UpdatedAt:      p.UpdatedAt,
	}
	return r.db.WithContext(ctx).Create(&pm).Error
}

func (r *bookingTxRepo) CompletePaymentTx(
	ctx context.Context,
	bookingID, organizerID uuid.UUID,
	payment *domain.Payment,
	now time.Time,
	ticketGen func() (ticketNumber, qrToken string, err error),
) (*domain.Booking, error) {
	var updatedBooking *domain.Booking
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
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

		payModel := model.PaymentModel{
			ID:             payment.ID,
			BookingID:      payment.BookingID,
			Method:         string(payment.Method),
			Status:         string(payment.Status),
			AmountMinor:    bm.TotalMinor,
			Currency:       bm.Currency,
			Provider:       payment.Provider,
			IdempotencyKey: payment.IdempotencyKey,
			PaidAt:         payment.PaidAt,
			CreatedAt:      payment.CreatedAt,
			UpdatedAt:      payment.UpdatedAt,
		}
		if err := tx.WithContext(ctx).Create(&payModel).Error; err != nil {
			return err
		}

		res := tx.WithContext(ctx).
			Model(&model.BookingModel{}).
			Where("id = ? AND status = ?", bookingID, string(domain.BookingPending)).
			Updates(map[string]any{
				"status":     string(domain.BookingPaid),
				"paid_at":    now,
				"updated_at": now,
			})
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return domain.NewConflict("booking", "booking is not in a payable state")
		}

		bm.Status = string(domain.BookingPaid)
		bm.PaidAt = &now
		bm.UpdatedAt = now
		updatedBooking = bm.ToDomain()

		var itemModels []model.BookingItemModel
		if err := tx.WithContext(ctx).Where("booking_id = ?", bookingID).Find(&itemModels).Error; err != nil {
			return err
		}

		var ticketModels []model.TicketModel
		for _, im := range itemModels {
			for i := 0; i < im.Quantity; i++ {
				ticketNumber, qrToken, genErr := ticketGen()
				if genErr != nil {
					return genErr
				}
				ticketModels = append(ticketModels, model.TicketModel{
					ID:           uuid.New(),
					TicketNumber: ticketNumber,
					QRToken:      qrToken,
					BookingID:    bookingID,
					EventID:      bm.EventID,
					TicketTypeID: im.TicketTypeID,
					Status:       string(domain.TicketValid),
					IssuedAt:     now,
					CreatedAt:    now,
					UpdatedAt:    now,
				})
			}
		}
		if len(ticketModels) > 0 {
			if err := tx.WithContext(ctx).Create(&ticketModels).Error; err != nil {
				return err
			}
		}

		return PostSaleLedgerTx(tx, ctx, updatedBooking, organizerID)
	})
	if err != nil {
		return nil, err
	}
	return updatedBooking, nil
}

func (r *bookingTxRepo) CheckInTicketTx(ctx context.Context, ticketID, scannerID uuid.UUID, method domain.CheckInMethod, now time.Time) (*domain.Ticket, error) {
	var checkedIn *domain.Ticket
	var conflictInfo *struct {
		EventID         uuid.UUID
		ExistingUsedAt  *time.Time
		ExistingScanner *uuid.UUID
		Reason          string
	}
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var tm model.TicketModel
		if err := tx.WithContext(ctx).
			Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("id = ?", ticketID).
			First(&tm).Error; err != nil {
			return err
		}
		if domain.TicketStatus(tm.Status) != domain.TicketValid {
			reason := "invalid_status_" + tm.Status
			msg := "ticket is not valid for check-in"
			if domain.TicketStatus(tm.Status) == domain.TicketUsed {
				reason = "duplicate_scan"
				msg = "ticket already checked in"
			}
			conflictInfo = &struct {
				EventID         uuid.UUID
				ExistingUsedAt  *time.Time
				ExistingScanner *uuid.UUID
				Reason          string
			}{
				EventID:         tm.EventID,
				ExistingUsedAt:  tm.UsedAt,
				ExistingScanner: tm.UsedBy,
				Reason:          reason,
			}
			return domain.NewConflict("ticket", msg)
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
			Method:      string(method),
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
		if conflictInfo != nil {
			_ = r.db.WithContext(ctx).Exec(`
				INSERT INTO check_in_conflicts
					(ticket_id, event_id, scanner_id, attempted_at, existing_checked_in_at, existing_scanner_id, reason)
				VALUES (?, ?, ?, ?, ?, ?, ?)
			`, ticketID, conflictInfo.EventID, scannerID, now, conflictInfo.ExistingUsedAt, conflictInfo.ExistingScanner, conflictInfo.Reason).Error
		}
		return nil, err
	}
	return checkedIn, nil
}

func (r *bookingTxRepo) CreatePOSSaleTx(
	ctx context.Context,
	ticketTypeID uuid.UUID,
	quantity int,
	organizerID uuid.UUID,
	booking *domain.Booking,
	items []*domain.BookingItem,
	payment *domain.Payment,
	tickets []*domain.Ticket,
) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var ttModel model.TicketTypeModel
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("id = ?", ticketTypeID).
			First(&ttModel).Error; err != nil {
			return err
		}
		tt := ttModel.ToDomain()
		if err := tt.ValidateQuantity(quantity); err != nil {
			return err
		}

		bookingM := toBookingModel(booking)
		if err := tx.WithContext(ctx).Create(&bookingM).Error; err != nil {
			return err
		}
		*booking = *bookingM.ToDomain()

		itemModels := toBookingItemModels(items)
		if len(itemModels) > 0 {
			if err := tx.WithContext(ctx).Create(&itemModels).Error; err != nil {
				return err
			}
		}

		if err := incrementSoldInTx(tx, ctx, ticketTypeID, quantity); err != nil {
			return err
		}

		payModel := model.PaymentModel{
			ID:          payment.ID,
			BookingID:   booking.ID,
			Method:      string(payment.Method),
			Status:      string(payment.Status),
			AmountMinor: payment.AmountMinor,
			Currency:    payment.Currency,
			Provider:    payment.Provider,
			PaidAt:      payment.PaidAt,
			CreatedAt:   payment.CreatedAt,
			UpdatedAt:   payment.UpdatedAt,
		}
		if err := tx.WithContext(ctx).Create(&payModel).Error; err != nil {
			return err
		}

		ticketModels := make([]model.TicketModel, 0, len(tickets))
		for _, tk := range tickets {
			ticketModels = append(ticketModels, model.TicketModel{
				ID:           tk.ID,
				TicketNumber: tk.TicketNumber,
				QRToken:      tk.QRToken,
				BookingID:    booking.ID,
				EventID:      tk.EventID,
				TicketTypeID: tk.TicketTypeID,
				Status:       string(tk.Status),
				IssuedAt:     tk.IssuedAt,
				CreatedAt:    tk.CreatedAt,
				UpdatedAt:    tk.UpdatedAt,
			})
		}
		if len(ticketModels) > 0 {
			if err := tx.WithContext(ctx).Create(&ticketModels).Error; err != nil {
				return err
			}
		}

		return PostSaleLedgerTx(tx, ctx, booking, organizerID)
	})
}

func (r *bookingTxRepo) RefundBookingTx(ctx context.Context, bookingID, organizerID uuid.UUID, now time.Time) (*domain.Booking, error) {
	var refundedBooking *domain.Booking
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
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

		res := tx.WithContext(ctx).
			Model(&model.BookingModel{}).
			Where("id = ? AND status = ?", bookingID, string(domain.BookingPaid)).
			Updates(map[string]any{
				"status":       string(domain.BookingRefunded),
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

		if err := tx.WithContext(ctx).
			Model(&model.TicketModel{}).
			Where("booking_id = ? AND status = ?", bookingID, string(domain.TicketValid)).
			Updates(map[string]any{
				"status":     string(domain.TicketRefunded),
				"updated_at": now,
			}).Error; err != nil {
			return err
		}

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

		return PostRefundLedgerTx(tx, ctx, refundedBooking, organizerID)
	})
	if err != nil {
		return nil, err
	}
	return refundedBooking, nil
}

func (r *bookingTxRepo) ReleaseExpiredBookingTx(ctx context.Context, bookingID uuid.UUID, now time.Time) (bool, error) {
	var released bool
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		res := tx.WithContext(ctx).
			Model(&model.BookingModel{}).
			Where("id = ? AND status = ?", bookingID, string(domain.BookingPending)).
			Updates(map[string]any{
				"status":       string(domain.BookingExpired),
				"cancelled_at": &now,
				"updated_at":   now,
			})
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return nil
		}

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
		released = true
		return nil
	})
	return released, err
}

func incrementSoldInTx(tx *gorm.DB, ctx context.Context, ticketTypeID uuid.UUID, quantity int) error {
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

func toBookingModel(booking *domain.Booking) model.BookingModel {
	return model.BookingModel{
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
}

func toBookingItemModels(items []*domain.BookingItem) []model.BookingItemModel {
	out := make([]model.BookingItemModel, 0, len(items))
	for _, it := range items {
		out = append(out, model.BookingItemModel{
			ID:             it.ID,
			BookingID:      it.BookingID,
			TicketTypeID:   it.TicketTypeID,
			Quantity:       it.Quantity,
			UnitPriceMinor: it.UnitPriceMinor,
			LineTotalMinor: it.LineTotalMinor,
			CreatedAt:      it.CreatedAt,
		})
	}
	return out
}

// Ensure fmt is used if needed in future error wrapping.
var _ = fmt.Sprintf
