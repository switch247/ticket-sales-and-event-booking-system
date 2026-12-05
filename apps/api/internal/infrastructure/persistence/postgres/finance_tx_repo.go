package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/switch247/ticket-sales-and-event-booking-system/api/internal/domain"
	"github.com/switch247/ticket-sales-and-event-booking-system/api/internal/infrastructure/persistence/postgres/model"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type financeTxRepo struct {
	db           *gorm.DB
	bookingRepo  domain.BookingRepository
	eventRepo    domain.EventRepository
	settingsRepo domain.PlatformSettingsRepository
}

// NewFinanceTxRepository creates a transactional repository for payout and refund workflows.
func NewFinanceTxRepository(
	db *gorm.DB,
	bookingRepo domain.BookingRepository,
	eventRepo domain.EventRepository,
	settingsRepo domain.PlatformSettingsRepository,
) domain.FinanceTxRepository {
	return &financeTxRepo{
		db:           db,
		bookingRepo:  bookingRepo,
		eventRepo:    eventRepo,
		settingsRepo: settingsRepo,
	}
}

func (r *financeTxRepo) CreatePayoutRequestTx(
	ctx context.Context,
	organizerID, payoutAccountID uuid.UUID,
	amountMinor int64,
	defaultCurrency string,
	idempotencyKey *string,
) (*domain.PayoutRequest, error) {
	var created *domain.PayoutRequest
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		bal, err := EnsureOrganizerBalanceTx(tx, ctx, organizerID, defaultCurrency)
		if err != nil {
			return err
		}

		available := bal.BalanceMinor - bal.ReservedMinor
		now := time.Now().UTC()
		req := &domain.PayoutRequest{
			ID:              uuid.New(),
			OrganizerID:     organizerID,
			PayoutAccountID: payoutAccountID,
			AmountMinor:     amountMinor,
			Currency:        bal.Currency,
			Status:          domain.PayoutPending,
			RequestedAt:     now,
			IdempotencyKey:  idempotencyKey,
			CreatedAt:       now,
			UpdatedAt:       now,
		}
		if err := req.ValidateAmount(available); err != nil {
			return err
		}

		// Reserve funds atomically so concurrent payout requests cannot over-draw available balance.
		res := tx.WithContext(ctx).Model(&model.OrganizerBalanceModel{}).
			Where("organizer_id = ? AND currency = ? AND reserved_minor + ? <= balance_minor", organizerID, defaultCurrency, amountMinor).
			Updates(map[string]any{
				"reserved_minor": gorm.Expr("reserved_minor + ?", amountMinor),
				"updated_at":     now,
			})
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return domain.NewConflict("payout", "requested amount exceeds available balance")
		}

		m := model.PayoutRequestModel{
			ID:              req.ID,
			OrganizerID:     req.OrganizerID,
			PayoutAccountID: req.PayoutAccountID,
			AmountMinor:     req.AmountMinor,
			Currency:        req.Currency,
			Status:          string(req.Status),
			RequestedAt:     req.RequestedAt,
			IdempotencyKey:  req.IdempotencyKey,
			CreatedAt:       req.CreatedAt,
			UpdatedAt:       req.UpdatedAt,
		}
		if err := tx.WithContext(ctx).Create(&m).Error; err != nil {
			return err
		}
		created = m.ToDomain()
		return nil
	})
	if err != nil {
		return nil, err
	}
	return created, nil
}

func (r *financeTxRepo) CancelPayoutRequestTx(ctx context.Context, organizerID, requestID uuid.UUID) (*domain.PayoutRequest, error) {
	var updated *domain.PayoutRequest
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var m model.PayoutRequestModel
		if err := tx.WithContext(ctx).
			Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("id = ?", requestID).
			First(&m).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return domain.NewNotFound("payout_request", requestID)
			}
			return err
		}
		if m.OrganizerID != organizerID {
			return domain.NewForbidden("you do not own this payout request")
		}
		if domain.PayoutStatus(m.Status) != domain.PayoutPending {
			return domain.NewConflict("payout", "only pending payout requests can be cancelled")
		}

		if _, err := EnsureOrganizerBalanceTx(tx, ctx, m.OrganizerID, m.Currency); err != nil {
			return err
		}

		now := time.Now().UTC()
		if err := tx.WithContext(ctx).Model(&model.OrganizerBalanceModel{}).
			Where("organizer_id = ? AND currency = ?", m.OrganizerID, m.Currency).
			Updates(map[string]any{
				"reserved_minor": gorm.Expr("GREATEST(0, reserved_minor - ?)", m.AmountMinor),
				"updated_at":     now,
			}).Error; err != nil {
			return err
		}

		if err := tx.WithContext(ctx).Model(&model.PayoutRequestModel{}).
			Where("id = ? AND status = ?", requestID, string(domain.PayoutPending)).
			Updates(map[string]any{
				"status":     string(domain.PayoutCancelled),
				"updated_at": now,
			}).Error; err != nil {
			return err
		}

		m.Status = string(domain.PayoutCancelled)
		m.UpdatedAt = now
		updated = m.ToDomain()
		return nil
	})
	if err != nil {
		return nil, err
	}
	return updated, nil
}

func (r *financeTxRepo) ApprovePayoutRequestTx(ctx context.Context, adminID, requestID uuid.UUID, payoutFeeBPS int, notes *string) (*domain.PayoutRequest, error) {
	var approved *domain.PayoutRequest
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var m model.PayoutRequestModel
		if err := tx.WithContext(ctx).
			Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("id = ?", requestID).
			First(&m).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return domain.NewNotFound("payout_request", requestID)
			}
			return err
		}
		if domain.PayoutStatus(m.Status) != domain.PayoutPending {
			return domain.NewConflict("payout", "payout request is no longer pending")
		}

		bal, err := EnsureOrganizerBalanceTx(tx, ctx, m.OrganizerID, m.Currency)
		if err != nil {
			return err
		}
		if bal.BalanceMinor < m.AmountMinor || bal.ReservedMinor < m.AmountMinor {
			return domain.NewConflict("payout", "organizer balance is insufficient to finalize payout")
		}

		now := time.Now().UTC()
		res := tx.WithContext(ctx).Model(&model.PayoutRequestModel{}).
			Where("id = ? AND status = ?", requestID, string(domain.PayoutPending)).
			Updates(map[string]any{
				"status":      string(domain.PayoutApproved),
				"admin_notes": notes,
				"reviewed_by": adminID,
				"reviewed_at": now,
				"updated_at":  now,
			})
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return domain.NewConflict("payout", "payout request is no longer pending")
		}

		// Deduct balance & release reservation, accumulate lifetime_payouts_minor
		if err := tx.WithContext(ctx).Model(&model.OrganizerBalanceModel{}).
			Where("organizer_id = ? AND currency = ?", m.OrganizerID, m.Currency).
			Updates(map[string]any{
				"balance_minor":          gorm.Expr("balance_minor - ?", m.AmountMinor),
				"reserved_minor":         gorm.Expr("reserved_minor - ?", m.AmountMinor),
				"lifetime_payouts_minor": gorm.Expr("lifetime_payouts_minor + ?", m.AmountMinor),
				"updated_at":             now,
			}).Error; err != nil {
			return err
		}

		m.Status = string(domain.PayoutApproved)
		m.AdminNotes = notes
		m.ReviewedBy = &adminID
		m.ReviewedAt = &now
		m.UpdatedAt = now
		approved = m.ToDomain()

		payoutFee := domain.CalculateFee(approved.AmountMinor, payoutFeeBPS)
		if err := PostPayoutLedgerTx(tx, ctx, approved, payoutFee); err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return approved, nil
}

func (r *financeTxRepo) StartPayoutProcessingTx(ctx context.Context, adminID, requestID uuid.UUID, notes *string) (*domain.PayoutRequest, error) {
	var processing *domain.PayoutRequest
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var m model.PayoutRequestModel
		if err := tx.WithContext(ctx).
			Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("id = ?", requestID).
			First(&m).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return domain.NewNotFound("payout_request", requestID)
			}
			return err
		}
		if domain.PayoutStatus(m.Status) != domain.PayoutPending {
			return domain.NewConflict("payout", "payout request is no longer pending")
		}
		bal, err := EnsureOrganizerBalanceTx(tx, ctx, m.OrganizerID, m.Currency)
		if err != nil {
			return err
		}
		if bal.BalanceMinor < m.AmountMinor || bal.ReservedMinor < m.AmountMinor {
			return domain.NewConflict("payout", "organizer balance is insufficient to process payout")
		}

		now := time.Now().UTC()
		res := tx.WithContext(ctx).Model(&model.PayoutRequestModel{}).
			Where("id = ? AND status = ?", requestID, string(domain.PayoutPending)).
			Updates(map[string]any{
				"status":      string(domain.PayoutProcessing),
				"admin_notes": notes,
				"reviewed_by": adminID,
				"reviewed_at": now,
				"updated_at":  now,
			})
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return domain.NewConflict("payout", "payout request is no longer pending")
		}

		m.Status = string(domain.PayoutProcessing)
		m.AdminNotes = notes
		m.ReviewedBy = &adminID
		m.ReviewedAt = &now
		m.UpdatedAt = now
		processing = m.ToDomain()
		return nil
	})
	if err != nil {
		return nil, err
	}
	return processing, nil
}

func (r *financeTxRepo) FinalizePayoutApprovedTx(ctx context.Context, requestID uuid.UUID, payoutFeeBPS int, disbursementRef string) (*domain.PayoutRequest, error) {
	var approved *domain.PayoutRequest
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var m model.PayoutRequestModel
		if err := tx.WithContext(ctx).
			Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("id = ?", requestID).
			First(&m).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return domain.NewNotFound("payout_request", requestID)
			}
			return err
		}
		if domain.PayoutStatus(m.Status) != domain.PayoutProcessing {
			return domain.NewConflict("payout", "payout request is not processing")
		}
		bal, err := EnsureOrganizerBalanceTx(tx, ctx, m.OrganizerID, m.Currency)
		if err != nil {
			return err
		}
		if bal.BalanceMinor < m.AmountMinor || bal.ReservedMinor < m.AmountMinor {
			return domain.NewConflict("payout", "organizer balance is insufficient to finalize payout")
		}

		now := time.Now().UTC()
		var refPtr *string
		if disbursementRef != "" {
			refPtr = &disbursementRef
		}
		if err := tx.WithContext(ctx).Model(&model.PayoutRequestModel{}).
			Where("id = ? AND status = ?", requestID, string(domain.PayoutProcessing)).
			Updates(map[string]any{
				"status":           string(domain.PayoutApproved),
				"disbursement_ref": refPtr,
				"failure_reason":   nil,
				"updated_at":       now,
			}).Error; err != nil {
			return err
		}

		if err := tx.WithContext(ctx).Model(&model.OrganizerBalanceModel{}).
			Where("organizer_id = ? AND currency = ?", m.OrganizerID, m.Currency).
			Updates(map[string]any{
				"balance_minor":          gorm.Expr("balance_minor - ?", m.AmountMinor),
				"reserved_minor":         gorm.Expr("reserved_minor - ?", m.AmountMinor),
				"lifetime_payouts_minor": gorm.Expr("lifetime_payouts_minor + ?", m.AmountMinor),
				"updated_at":             now,
			}).Error; err != nil {
			return err
		}

		m.Status = string(domain.PayoutApproved)
		m.DisbursementRef = refPtr
		m.FailureReason = nil
		m.UpdatedAt = now
		approved = m.ToDomain()

		payoutFee := domain.CalculateFee(approved.AmountMinor, payoutFeeBPS)
		return PostPayoutLedgerTx(tx, ctx, approved, payoutFee)
	})
	if err != nil {
		return nil, err
	}
	return approved, nil
}

func (r *financeTxRepo) FailPayoutProcessingTx(ctx context.Context, requestID uuid.UUID, failureReason string) (*domain.PayoutRequest, error) {
	var failed *domain.PayoutRequest
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var m model.PayoutRequestModel
		if err := tx.WithContext(ctx).
			Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("id = ?", requestID).
			First(&m).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return domain.NewNotFound("payout_request", requestID)
			}
			return err
		}
		if domain.PayoutStatus(m.Status) != domain.PayoutProcessing {
			return domain.NewConflict("payout", "payout request is not processing")
		}
		if _, err := EnsureOrganizerBalanceTx(tx, ctx, m.OrganizerID, m.Currency); err != nil {
			return err
		}

		now := time.Now().UTC()
		reasonPtr := &failureReason
		if err := tx.WithContext(ctx).Model(&model.PayoutRequestModel{}).
			Where("id = ? AND status = ?", requestID, string(domain.PayoutProcessing)).
			Updates(map[string]any{
				"status":         string(domain.PayoutFailed),
				"failure_reason": reasonPtr,
				"updated_at":     now,
			}).Error; err != nil {
			return err
		}

		if err := tx.WithContext(ctx).Model(&model.OrganizerBalanceModel{}).
			Where("organizer_id = ? AND currency = ?", m.OrganizerID, m.Currency).
			Updates(map[string]any{
				"reserved_minor": gorm.Expr("GREATEST(0, reserved_minor - ?)", m.AmountMinor),
				"updated_at":     now,
			}).Error; err != nil {
			return err
		}

		m.Status = string(domain.PayoutFailed)
		m.FailureReason = reasonPtr
		m.UpdatedAt = now
		failed = m.ToDomain()
		return nil
	})
	if err != nil {
		return nil, err
	}
	return failed, nil
}

func (r *financeTxRepo) RejectPayoutRequestTx(ctx context.Context, adminID, requestID uuid.UUID, notes *string) (*domain.PayoutRequest, error) {
	var rejected *domain.PayoutRequest
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var m model.PayoutRequestModel
		if err := tx.WithContext(ctx).
			Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("id = ?", requestID).
			First(&m).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return domain.NewNotFound("payout_request", requestID)
			}
			return err
		}
		if domain.PayoutStatus(m.Status) != domain.PayoutPending {
			return domain.NewConflict("payout", "payout request is no longer pending")
		}

		if _, err := EnsureOrganizerBalanceTx(tx, ctx, m.OrganizerID, m.Currency); err != nil {
			return err
		}

		now := time.Now().UTC()
		res := tx.WithContext(ctx).Model(&model.PayoutRequestModel{}).
			Where("id = ? AND status = ?", requestID, string(domain.PayoutPending)).
			Updates(map[string]any{
				"status":      string(domain.PayoutRejected),
				"admin_notes": notes,
				"reviewed_by": adminID,
				"reviewed_at": now,
				"updated_at":  now,
			})
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return domain.NewConflict("payout", "payout request is no longer pending")
		}

		// Release reserved balance (balance_minor stays intact)
		if err := tx.WithContext(ctx).Model(&model.OrganizerBalanceModel{}).
			Where("organizer_id = ? AND currency = ?", m.OrganizerID, m.Currency).
			Updates(map[string]any{
				"reserved_minor": gorm.Expr("GREATEST(0, reserved_minor - ?)", m.AmountMinor),
				"updated_at":     now,
			}).Error; err != nil {
			return err
		}

		m.Status = string(domain.PayoutRejected)
		m.AdminNotes = notes
		m.ReviewedBy = &adminID
		m.ReviewedAt = &now
		m.UpdatedAt = now
		rejected = m.ToDomain()
		return nil
	})
	if err != nil {
		return nil, err
	}
	return rejected, nil
}

func (r *financeTxRepo) ApproveRefundRequestTx(ctx context.Context, adminID, requestID uuid.UUID, notes *string) (*domain.RefundApprovalResult, error) {
	var out *domain.RefundApprovalResult
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var m model.RefundRequestModel
		if err := tx.WithContext(ctx).
			Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("id = ?", requestID).
			First(&m).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return domain.NewNotFound("refund_request", requestID)
			}
			return err
		}

		if domain.RefundStatus(m.Status) != domain.RefundPending {
			return domain.NewConflict("refund_request", "refund request is no longer pending")
		}

		booking, err := r.bookingRepo.FindByID(ctx, m.BookingID)
		if err != nil {
			return err
		}

		if booking.Status != domain.BookingPaid {
			return domain.NewConflict("booking", "booking is not in a paid state")
		}

		event, err := r.eventRepo.FindByID(ctx, booking.EventID)
		if err != nil {
			return err
		}

		settings, err := r.settingsRepo.Get(ctx)
		if err != nil {
			return err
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

		// Mark tickets as refunded
		if err := tx.WithContext(ctx).
			Model(&model.TicketModel{}).
			Where("booking_id = ? AND status = ?", booking.ID, string(domain.TicketValid)).
			Updates(map[string]any{
				"status":     string(domain.TicketRefunded),
				"updated_at": now,
			}).Error; err != nil {
			return err
		}

		// Restore inventory
		var itemModels []model.BookingItemModel
		if err := tx.WithContext(ctx).Where("booking_id = ?", booking.ID).Find(&itemModels).Error; err != nil {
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

		// Post refund ledger
		if err := PostRefundLedgerTx(tx, ctx, booking, event.OrganizerID); err != nil {
			return err
		}

		// Update refund request
		res := tx.WithContext(ctx).Model(&model.RefundRequestModel{}).
			Where("id = ? AND status = ?", requestID, string(domain.RefundPending)).
			Updates(map[string]any{
				"status":      string(domain.RefundApproved),
				"admin_notes": notes,
				"reviewed_by": adminID,
				"reviewed_at": now,
				"updated_at":  now,
			})
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return domain.NewConflict("refund_request", "refund request is no longer pending")
		}

		m.Status = string(domain.RefundApproved)
		m.AdminNotes = notes
		m.ReviewedBy = &adminID
		m.ReviewedAt = &now
		m.UpdatedAt = now
		out = &domain.RefundApprovalResult{
			Refund:           m.ToDomain(),
			Booking:          booking,
			Event:            event,
			RefundToAttendee: refundToAttendee,
			PlatformFeeKept:  platformFeeKept,
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (r *financeTxRepo) RejectRefundRequestTx(ctx context.Context, adminID, requestID uuid.UUID, notes *string) (*domain.RefundRequest, error) {
	var rejected *domain.RefundRequest
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var m model.RefundRequestModel
		if err := tx.WithContext(ctx).
			Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("id = ?", requestID).
			First(&m).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return domain.NewNotFound("refund_request", requestID)
			}
			return err
		}

		if domain.RefundStatus(m.Status) != domain.RefundPending {
			return domain.NewConflict("refund_request", "refund request is no longer pending")
		}

		now := time.Now().UTC()
		res := tx.WithContext(ctx).Model(&model.RefundRequestModel{}).
			Where("id = ? AND status = ?", requestID, string(domain.RefundPending)).
			Updates(map[string]any{
				"status":      string(domain.RefundRejected),
				"admin_notes": notes,
				"reviewed_by": adminID,
				"reviewed_at": now,
				"updated_at":  now,
			})
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return domain.NewConflict("refund_request", "refund request is no longer pending")
		}

		m.Status = string(domain.RefundRejected)
		m.AdminNotes = notes
		m.ReviewedBy = &adminID
		m.ReviewedAt = &now
		m.UpdatedAt = now
		rejected = m.ToDomain()
		return nil
	})
	if err != nil {
		return nil, err
	}
	return rejected, nil
}
