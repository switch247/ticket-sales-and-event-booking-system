package application

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/brothers-it/ticket-platform/api/internal/domain"
	"github.com/brothers-it/ticket-platform/api/internal/infrastructure/persistence/postgres"
	"github.com/brothers-it/ticket-platform/api/internal/infrastructure/persistence/postgres/model"
	"github.com/brothers-it/ticket-platform/api/internal/worker"
	"github.com/brothers-it/ticket-platform/api/pkg/crypto"
	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// FinanceUseCase manages platform settings, organizer payout accounts, payout requests,
// double-entry ledger queries, reconciliation, and organizer/admin dashboards.
type FinanceUseCase interface {
	// Platform settings
	GetSettings(ctx context.Context) (*domain.PlatformSettings, error)
	UpdateSettings(ctx context.Context, adminID uuid.UUID, in UpdatePlatformSettingsInput) (*domain.PlatformSettings, error)

	// Organizer payout accounts
	CreatePayoutAccount(ctx context.Context, organizerUserID uuid.UUID, in CreatePayoutAccountInput) (*domain.PayoutAccount, error)
	ListPayoutAccounts(ctx context.Context, organizerUserID uuid.UUID) ([]*domain.PayoutAccount, error)
	DeactivatePayoutAccount(ctx context.Context, organizerUserID, accountID uuid.UUID) error

	// Organizer balance, ledger & payout requests
	GetOrganizerBalance(ctx context.Context, organizerUserID uuid.UUID) (*domain.OrganizerBalance, error)
	ListOrganizerLedger(ctx context.Context, organizerUserID uuid.UUID, page, limit int) ([]*domain.LedgerEntryDetail, int64, error)
	ReconcileOrganizer(ctx context.Context, organizerUserID uuid.UUID) (*domain.ReconciliationReport, error)
	CreatePayoutRequest(ctx context.Context, organizerUserID uuid.UUID, in CreatePayoutRequestInput) (*domain.PayoutRequest, error)
	ListOrganizerPayoutRequests(ctx context.Context, organizerUserID uuid.UUID, page, limit int) ([]*domain.PayoutRequest, int64, error)
	CancelPayoutRequest(ctx context.Context, organizerUserID, requestID uuid.UUID) (*domain.PayoutRequest, error)
	GetOrganizerDashboard(ctx context.Context, organizerUserID uuid.UUID) (*domain.OrganizerDashboard, error)
	ListOrganizerEventSales(ctx context.Context, organizerUserID, eventID uuid.UUID, channel string, page, limit int) ([]*domain.Booking, int64, error)

	// Admin finance, payouts, ledger & management
	GetOrganizerDashboardByProfileID(ctx context.Context, profileID uuid.UUID) (*domain.OrganizerDashboard, error)
	ListOrganizerPayoutsByProfileID(ctx context.Context, profileID uuid.UUID, page, limit int) ([]*domain.PayoutRequest, int64, error)
	ListAllPayoutRequests(ctx context.Context, status string, page, limit int) ([]*domain.PayoutRequest, int64, error)
	ApprovePayoutRequest(ctx context.Context, adminID, requestID uuid.UUID, notes *string) (*domain.PayoutRequest, error)
	RejectPayoutRequest(ctx context.Context, adminID, requestID uuid.UUID, notes *string) (*domain.PayoutRequest, error)
	ListAllLedger(ctx context.Context, page, limit int) ([]*domain.LedgerEntryDetail, int64, error)
	ReconcilePlatform(ctx context.Context) (*domain.ReconciliationReport, error)
	GetAdminDashboard(ctx context.Context) (*domain.AdminDashboard, error)
	ListAdminSales(ctx context.Context, filter domain.AdminSaleFilter) ([]*domain.Booking, int64, error)
	ListAdminEvents(ctx context.Context, status string, page, limit int) ([]*domain.Event, int64, error)
	ListAdminUsers(ctx context.Context, role string, page, limit int) ([]*domain.User, int64, error)
	UpdateAdminUser(ctx context.Context, adminID, targetUserID uuid.UUID, in UpdateAdminUserInput) (*domain.User, error)

	// POS & attendance reporting
	ListPOSSales(ctx context.Context, actorID uuid.UUID, actorRole domain.Role, eventID *uuid.UUID, page, limit int) ([]*domain.Booking, int64, error)
	ListEventAttendance(ctx context.Context, actorID uuid.UUID, actorRole domain.Role, eventID uuid.UUID, page, limit int) ([]*domain.AttendanceRecord, int64, error)

	// Refund requests
	CreateRefundRequest(ctx context.Context, userID uuid.UUID, bookingID uuid.UUID) (*domain.RefundRequest, error)
	ListRefundRequestsByOrganizer(ctx context.Context, organizerID uuid.UUID, page, limit int) ([]*domain.RefundRequest, int64, error)
	ListAllRefundRequests(ctx context.Context, status string, page, limit int) ([]*domain.RefundRequest, int64, error)
	ApproveRefundRequest(ctx context.Context, adminID, requestID uuid.UUID, notes *string) (*domain.RefundRequest, error)
	RejectRefundRequest(ctx context.Context, adminID, requestID uuid.UUID, notes *string) (*domain.RefundRequest, error)
	GetRefundRequestByID(ctx context.Context, id uuid.UUID) (*domain.RefundRequest, error)
	// Helpers
	GetOrganizerProfileByUserID(ctx context.Context, userID uuid.UUID) (*domain.OrganizerProfile, error)
}

type UpdatePlatformSettingsInput struct {
	DefaultCurrency             *string
	PlatformFeeBPS              *int
	PayoutFeeBPS                *int
	Timezone                    *string
	SupportEmail                *string
	PayoutAccountSchema         map[string]any
	RefundEnabledForOnline    *bool
	RefundEnabledForPOS       *bool
	RefundMinTakePercentBPS   *int
	POSCanScan                *bool
}

type CreatePayoutAccountInput struct {
	AccountType   domain.PayoutAccountType
	Label         string
	AccountName   string
	AccountNumber string
	Institution   string // bank_code or provider_code from platform_settings.payout_account_schema
	Details       map[string]any
	IsDefault     bool
}

type CreatePayoutRequestInput struct {
	PayoutAccountID uuid.UUID
	AmountMinor     int64
	IdempotencyKey  *string
}

type UpdateAdminUserInput struct {
	Role   *domain.Role
	Status *domain.UserStatus
}

type financeUseCase struct {
	settingsRepo   domain.PlatformSettingsRepository
	payoutRepo     domain.PayoutRepository
	ledgerRepo     domain.LedgerRepository
	organizerRepo  domain.OrganizerRepository
	userRepo       domain.UserRepository
	eventRepo      domain.EventRepository
	assignmentRepo domain.EventAssignmentRepository
	bookingRepo    domain.BookingRepository
	ticketRepo     domain.TicketRepository
	refundRepo     domain.RefundRequestRepository
	emailDispatcher worker.EmailDispatcher
	db             *gorm.DB
	encKey         []byte
}

// NewFinanceUseCase constructs the P9 finance, payouts, and reporting service.
func NewFinanceUseCase(
	settingsRepo domain.PlatformSettingsRepository,
	payoutRepo domain.PayoutRepository,
	ledgerRepo domain.LedgerRepository,
	organizerRepo domain.OrganizerRepository,
	userRepo domain.UserRepository,
	eventRepo domain.EventRepository,
	assignmentRepo domain.EventAssignmentRepository,
	bookingRepo domain.BookingRepository,
	ticketRepo domain.TicketRepository,
	refundRepo domain.RefundRequestRepository,
	emailDispatcher worker.EmailDispatcher,
	db *gorm.DB,
	encryptionSecret string,
) FinanceUseCase {
	return &financeUseCase{
		settingsRepo:   settingsRepo,
		payoutRepo:     payoutRepo,
		ledgerRepo:     ledgerRepo,
		organizerRepo:  organizerRepo,
		userRepo:       userRepo,
		eventRepo:      eventRepo,
		assignmentRepo: assignmentRepo,
		bookingRepo:    bookingRepo,
		ticketRepo:     ticketRepo,
		refundRepo:     refundRepo,
		emailDispatcher: emailDispatcher,
		db:             db,
		encKey:         crypto.DeriveAES256Key(encryptionSecret),
	}
}

func (u *financeUseCase) resolveApprovedOrganizer(ctx context.Context, userID uuid.UUID) (*domain.OrganizerProfile, error) {
	profile, err := u.organizerRepo.FindByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}
	if !profile.IsApproved() {
		return nil, domain.NewForbidden("organizer account is not approved")
	}
	return profile, nil
}

// --- Platform Settings ---

func (u *financeUseCase) GetSettings(ctx context.Context) (*domain.PlatformSettings, error) {
	return u.settingsRepo.Get(ctx)
}

func (u *financeUseCase) UpdateSettings(ctx context.Context, adminID uuid.UUID, in UpdatePlatformSettingsInput) (*domain.PlatformSettings, error) {
	settings, err := u.settingsRepo.Get(ctx)
	if err != nil {
		return nil, err
	}

	validationErrs := map[string]string{}
	if in.DefaultCurrency != nil {
		cur := strings.ToUpper(strings.TrimSpace(*in.DefaultCurrency))
		if len(cur) != 3 {
			validationErrs["default_currency"] = "must be a 3-letter ISO currency code"
		} else {
			settings.DefaultCurrency = cur
		}
	}
	if in.PlatformFeeBPS != nil {
		if *in.PlatformFeeBPS < 0 || *in.PlatformFeeBPS > 10000 {
			validationErrs["platform_fee_bps"] = "must be between 0 and 10000"
		} else {
			settings.PlatformFeeBPS = *in.PlatformFeeBPS
		}
	}
	if in.PayoutFeeBPS != nil {
		if *in.PayoutFeeBPS < 0 || *in.PayoutFeeBPS > 10000 {
			validationErrs["payout_fee_bps"] = "must be between 0 and 10000"
		} else {
			settings.PayoutFeeBPS = *in.PayoutFeeBPS
		}
	}
	if in.Timezone != nil {
		tz := strings.TrimSpace(*in.Timezone)
		if tz == "" {
			validationErrs["timezone"] = "cannot be empty"
		} else if _, err := time.LoadLocation(tz); err != nil {
			validationErrs["timezone"] = "invalid IANA timezone"
		} else {
			settings.Timezone = tz
		}
	}
	if in.SupportEmail != nil {
		email := strings.TrimSpace(*in.SupportEmail)
		if email == "" {
			settings.SupportEmail = nil
		} else {
			settings.SupportEmail = &email
		}
	}
	if in.PayoutAccountSchema != nil {
		settings.PayoutAccountSchema = in.PayoutAccountSchema
	}
	if in.RefundEnabledForOnline != nil {
		settings.RefundEnabledForOnline = *in.RefundEnabledForOnline
	}
	if in.RefundEnabledForPOS != nil {
		settings.RefundEnabledForPOS = *in.RefundEnabledForPOS
	}
	if in.RefundMinTakePercentBPS != nil {
		if *in.RefundMinTakePercentBPS < 0 || *in.RefundMinTakePercentBPS > 10000 {
			validationErrs["refund_min_take_percent_bps"] = "must be between 0 and 10000"
		} else {
			settings.RefundMinTakePercentBPS = *in.RefundMinTakePercentBPS
		}
	}
	if in.POSCanScan != nil {
		settings.POSCanScan = *in.POSCanScan
	}

	if len(validationErrs) > 0 {
		return nil, domain.NewValidation(validationErrs)
	}

	settings.UpdatedBy = &adminID
	if err := u.settingsRepo.Update(ctx, settings); err != nil {
		return nil, err
	}
	return settings, nil
}

// --- Payout Accounts ---

func (u *financeUseCase) CreatePayoutAccount(ctx context.Context, organizerUserID uuid.UUID, in CreatePayoutAccountInput) (*domain.PayoutAccount, error) {
	profile, err := u.resolveApprovedOrganizer(ctx, organizerUserID)
	if err != nil {
		return nil, err
	}

	errs := map[string]string{}
	if !in.AccountType.IsValid() {
		errs["account_type"] = "must be 'bank' or 'wallet'"
	}
	label := strings.TrimSpace(in.Label)
	accountName := strings.TrimSpace(in.AccountName)
	accountNumber := strings.TrimSpace(in.AccountNumber)
	institutionCode := strings.ToLower(strings.TrimSpace(in.Institution))

	if label == "" {
		errs["label"] = "label is required"
	}
	if accountName == "" {
		errs["account_name"] = "account holder name is required"
	}
	if len(accountNumber) < 4 {
		errs["account_number"] = "account or wallet number must be at least 4 characters"
	}
	if institutionCode == "" {
		errs["institution_code"] = "bank or wallet provider code is required"
	}
	if len(errs) > 0 {
		return nil, domain.NewValidation(errs)
	}

	settings, err := u.settingsRepo.Get(ctx)
	if err != nil {
		return nil, err
	}
	institutionName, ok := settings.ResolveInstitution(in.AccountType, institutionCode)
	if !ok {
		return nil, domain.NewValidation(map[string]string{
			"institution_code": "unsupported institution code for the selected account_type",
		})
	}

	encrypted, err := crypto.EncryptString(accountNumber, u.encKey)
	if err != nil {
		return nil, err
	}

	details := map[string]any{}
	for k, v := range in.Details {
		details[k] = v
	}
	if in.AccountType == domain.PayoutAccountTypeWallet {
		details["provider_code"] = institutionCode
		details["provider_name"] = institutionName
	} else {
		details["bank_code"] = institutionCode
		details["bank_name"] = institutionName
	}

	existing, err := u.payoutRepo.ListAccounts(ctx, profile.ID)
	if err != nil {
		return nil, err
	}
	isDefault := in.IsDefault || len(existing) == 0

	now := time.Now().UTC()
	account := &domain.PayoutAccount{
		ID:                     uuid.New(),
		OrganizerID:            profile.ID,
		AccountType:            in.AccountType,
		Label:                  label,
		AccountName:            accountName,
		AccountNumberEncrypted: encrypted,
		AccountNumberLast4:     crypto.Last4(accountNumber),
		BankCode:               &institutionCode,
		BankName:               &institutionName,
		Details:                details,
		IsDefault:              isDefault,
		Status:                 domain.PayoutAccountActive,
		CreatedAt:              now,
		UpdatedAt:              now,
	}

	if err := u.payoutRepo.CreateAccount(ctx, account); err != nil {
		return nil, err
	}
	return account, nil
}

func (u *financeUseCase) ListPayoutAccounts(ctx context.Context, organizerUserID uuid.UUID) ([]*domain.PayoutAccount, error) {
	profile, err := u.organizerRepo.FindByUserID(ctx, organizerUserID)
	if err != nil {
		return nil, err
	}
	return u.payoutRepo.ListAccounts(ctx, profile.ID)
}

func (u *financeUseCase) DeactivatePayoutAccount(ctx context.Context, organizerUserID, accountID uuid.UUID) error {
	profile, err := u.resolveApprovedOrganizer(ctx, organizerUserID)
	if err != nil {
		return err
	}
	return u.payoutRepo.DeactivateAccount(ctx, profile.ID, accountID)
}

// --- Organizer Balance, Ledger & Payout Requests ---

func (u *financeUseCase) GetOrganizerBalance(ctx context.Context, organizerUserID uuid.UUID) (*domain.OrganizerBalance, error) {
	profile, err := u.organizerRepo.FindByUserID(ctx, organizerUserID)
	if err != nil {
		return nil, err
	}
	return u.ledgerRepo.GetOrganizerBalance(ctx, profile.ID)
}

func (u *financeUseCase) ListOrganizerLedger(ctx context.Context, organizerUserID uuid.UUID, page, limit int) ([]*domain.LedgerEntryDetail, int64, error) {
	profile, err := u.organizerRepo.FindByUserID(ctx, organizerUserID)
	if err != nil {
		return nil, 0, err
	}
	return u.ledgerRepo.ListEntriesByOrganizer(ctx, profile.ID, page, limit)
}

func (u *financeUseCase) ReconcileOrganizer(ctx context.Context, organizerUserID uuid.UUID) (*domain.ReconciliationReport, error) {
	profile, err := u.organizerRepo.FindByUserID(ctx, organizerUserID)
	if err != nil {
		return nil, err
	}
	return u.ledgerRepo.ReconcileOrganizer(ctx, profile.ID)
}

func (u *financeUseCase) CreatePayoutRequest(ctx context.Context, organizerUserID uuid.UUID, in CreatePayoutRequestInput) (*domain.PayoutRequest, error) {
	profile, err := u.resolveApprovedOrganizer(ctx, organizerUserID)
	if err != nil {
		return nil, err
	}

	if in.AmountMinor <= 0 {
		return nil, domain.NewBadRequest("payout amount must be greater than zero")
	}

	// Idempotency check before locking
	if in.IdempotencyKey != nil && strings.TrimSpace(*in.IdempotencyKey) != "" {
		key := strings.TrimSpace(*in.IdempotencyKey)
		in.IdempotencyKey = &key
		existing, err := u.payoutRepo.FindRequestByIdempotencyKey(ctx, key)
		if err == nil && existing != nil {
			if existing.OrganizerID != profile.ID {
				return nil, domain.NewConflict("payout", "idempotency key already used")
			}
			return existing, nil
		}
	}

	account, err := u.payoutRepo.FindAccountByID(ctx, in.PayoutAccountID)
	if err != nil {
		return nil, err
	}
	if account.OrganizerID != profile.ID {
		return nil, domain.NewForbidden("payout account does not belong to your organizer profile")
	}
	if account.Status != domain.PayoutAccountActive {
		return nil, domain.NewConflict("payout_account", "payout account is inactive")
	}

	settings, err := u.settingsRepo.Get(ctx)
	if err != nil {
		return nil, err
	}

	var created *domain.PayoutRequest
	err = u.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		bal, err := postgres.EnsureOrganizerBalanceTx(tx, ctx, profile.ID, settings.DefaultCurrency)
		if err != nil {
			return err
		}

		available := bal.BalanceMinor - bal.ReservedMinor
		now := time.Now().UTC()
		req := &domain.PayoutRequest{
			ID:              uuid.New(),
			OrganizerID:     profile.ID,
			PayoutAccountID: account.ID,
			AmountMinor:     in.AmountMinor,
			Currency:        bal.Currency,
			Status:          domain.PayoutPending,
			RequestedAt:     now,
			IdempotencyKey:  in.IdempotencyKey,
			CreatedAt:       now,
			UpdatedAt:       now,
		}
		if err := req.ValidateAmount(available); err != nil {
			return err
		}

		// Reserve funds atomically so concurrent payout requests cannot over-draw available balance.
		res := tx.WithContext(ctx).Model(&model.OrganizerBalanceModel{}).
			Where("organizer_id = ? AND reserved_minor + ? <= balance_minor", profile.ID, in.AmountMinor).
			Updates(map[string]any{
				"reserved_minor": gorm.Expr("reserved_minor + ?", in.AmountMinor),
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

func (u *financeUseCase) ListOrganizerPayoutRequests(ctx context.Context, organizerUserID uuid.UUID, page, limit int) ([]*domain.PayoutRequest, int64, error) {
	profile, err := u.organizerRepo.FindByUserID(ctx, organizerUserID)
	if err != nil {
		return nil, 0, err
	}
	return u.payoutRepo.ListRequestsByOrganizer(ctx, profile.ID, page, limit)
}

func (u *financeUseCase) CancelPayoutRequest(ctx context.Context, organizerUserID, requestID uuid.UUID) (*domain.PayoutRequest, error) {
	profile, err := u.resolveApprovedOrganizer(ctx, organizerUserID)
	if err != nil {
		return nil, err
	}

	var updated *domain.PayoutRequest
	err = u.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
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
		if m.OrganizerID != profile.ID {
			return domain.NewForbidden("you do not own this payout request")
		}
		if domain.PayoutStatus(m.Status) != domain.PayoutPending {
			return domain.NewConflict("payout", "only pending payout requests can be cancelled")
		}

		if _, err := postgres.EnsureOrganizerBalanceTx(tx, ctx, m.OrganizerID, m.Currency); err != nil {
			return err
		}

		now := time.Now().UTC()
		if err := tx.WithContext(ctx).Model(&model.OrganizerBalanceModel{}).
			Where("organizer_id = ?", m.OrganizerID).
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

func (u *financeUseCase) GetOrganizerDashboard(ctx context.Context, organizerUserID uuid.UUID) (*domain.OrganizerDashboard, error) {
	profile, err := u.organizerRepo.FindByUserID(ctx, organizerUserID)
	if err != nil {
		return nil, err
	}
	return u.ledgerRepo.GetOrganizerDashboard(ctx, profile.ID)
}

func (u *financeUseCase) ListOrganizerEventSales(ctx context.Context, organizerUserID, eventID uuid.UUID, channel string, page, limit int) ([]*domain.Booking, int64, error) {
	profile, err := u.organizerRepo.FindByUserID(ctx, organizerUserID)
	if err != nil {
		return nil, 0, err
	}
	event, err := u.eventRepo.FindByID(ctx, eventID)
	if err != nil {
		return nil, 0, err
	}
	if event.OrganizerID != profile.ID {
		return nil, 0, domain.NewNotFound("event", eventID)
	}
	return u.ledgerRepo.ListAllSales(ctx, domain.AdminSaleFilter{
		EventID: &eventID,
		Channel: strings.TrimSpace(channel),
		Page:    page,
		Limit:   limit,
	})
}

func (u *financeUseCase) GetOrganizerDashboardByProfileID(ctx context.Context, profileID uuid.UUID) (*domain.OrganizerDashboard, error) {
	if _, err := u.organizerRepo.FindByID(ctx, profileID); err != nil {
		return nil, err
	}
	return u.ledgerRepo.GetOrganizerDashboard(ctx, profileID)
}

func (u *financeUseCase) ListOrganizerPayoutsByProfileID(ctx context.Context, profileID uuid.UUID, page, limit int) ([]*domain.PayoutRequest, int64, error) {
	if _, err := u.organizerRepo.FindByID(ctx, profileID); err != nil {
		return nil, 0, err
	}
	return u.payoutRepo.ListRequestsByOrganizer(ctx, profileID, page, limit)
}

// --- Admin Finance & Management ---

func (u *financeUseCase) ListAllPayoutRequests(ctx context.Context, status string, page, limit int) ([]*domain.PayoutRequest, int64, error) {
	return u.payoutRepo.ListAllRequests(ctx, strings.TrimSpace(status), page, limit)
}

func (u *financeUseCase) ApprovePayoutRequest(ctx context.Context, adminID, requestID uuid.UUID, notes *string) (*domain.PayoutRequest, error) {
	settings, err := u.settingsRepo.Get(ctx)
	if err != nil {
		return nil, err
	}

	var approved *domain.PayoutRequest
	err = u.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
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

		bal, err := postgres.EnsureOrganizerBalanceTx(tx, ctx, m.OrganizerID, m.Currency)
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
			Where("organizer_id = ?", m.OrganizerID).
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

		payoutFee := domain.CalculateFee(approved.AmountMinor, settings.PayoutFeeBPS)
		if err := postgres.PostPayoutLedgerTx(tx, ctx, approved, payoutFee); err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return approved, nil
}

func (u *financeUseCase) RejectPayoutRequest(ctx context.Context, adminID, requestID uuid.UUID, notes *string) (*domain.PayoutRequest, error) {
	var rejected *domain.PayoutRequest
	err := u.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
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

		if _, err := postgres.EnsureOrganizerBalanceTx(tx, ctx, m.OrganizerID, m.Currency); err != nil {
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
			Where("organizer_id = ?", m.OrganizerID).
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

func (u *financeUseCase) ListAllLedger(ctx context.Context, page, limit int) ([]*domain.LedgerEntryDetail, int64, error) {
	return u.ledgerRepo.ListAllEntries(ctx, page, limit)
}

func (u *financeUseCase) ReconcilePlatform(ctx context.Context) (*domain.ReconciliationReport, error) {
	return u.ledgerRepo.ReconcilePlatform(ctx)
}

func (u *financeUseCase) GetAdminDashboard(ctx context.Context) (*domain.AdminDashboard, error) {
	return u.ledgerRepo.GetAdminDashboard(ctx)
}

func (u *financeUseCase) ListAdminSales(ctx context.Context, filter domain.AdminSaleFilter) ([]*domain.Booking, int64, error) {
	return u.ledgerRepo.ListAllSales(ctx, filter)
}

func (u *financeUseCase) ListAdminEvents(ctx context.Context, status string, page, limit int) ([]*domain.Event, int64, error) {
	return u.ledgerRepo.ListAllEvents(ctx, strings.TrimSpace(status), page, limit)
}

func (u *financeUseCase) ListAdminUsers(ctx context.Context, role string, page, limit int) ([]*domain.User, int64, error) {
	return u.ledgerRepo.ListAllUsers(ctx, strings.TrimSpace(role), page, limit)
}

func (u *financeUseCase) UpdateAdminUser(ctx context.Context, adminID, targetUserID uuid.UUID, in UpdateAdminUserInput) (*domain.User, error) {
	user, err := u.userRepo.FindByID(ctx, targetUserID)
	if err != nil {
		return nil, err
	}
	if adminID == targetUserID && in.Status != nil && *in.Status != domain.UserStatusActive {
		return nil, domain.NewConflict("user", "administrators cannot suspend their own account")
	}

	if in.Role != nil {
		if !in.Role.IsValid() {
			return nil, domain.NewValidation(map[string]string{"role": "invalid role"})
		}
		user.Role = *in.Role
	}
	if in.Status != nil {
		switch *in.Status {
		case domain.UserStatusActive, domain.UserStatusSuspended, domain.UserStatusPending:
			user.Status = *in.Status
		default:
			return nil, domain.NewValidation(map[string]string{"status": "invalid status"})
		}
	}

	if err := u.userRepo.Update(ctx, user); err != nil {
		return nil, err
	}
	return user, nil
}

// GetOrganizerProfileByUserID returns the organizer profile owned by a user.
func (u *financeUseCase) GetOrganizerProfileByUserID(ctx context.Context, userID uuid.UUID) (*domain.OrganizerProfile, error) {
	return u.organizerRepo.FindByUserID(ctx, userID)
}

// --- Refund Requests ---

func (u *financeUseCase) CreateRefundRequest(ctx context.Context, userID uuid.UUID, bookingID uuid.UUID) (*domain.RefundRequest, error) {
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

	profile, err := u.organizerRepo.FindByUserID(ctx, event.OrganizerID)
	if err != nil {
		return nil, err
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
		ID:                     uuid.New(),
		BookingID:              booking.ID,
		UserID:                 userID,
		OrganizerID:            profile.ID,
		AmountMinor:            booking.TotalMinor,
		Currency:               booking.Currency,
		PlatformFeeKeptMinor:   platformFeeKept,
		RefundToAttendeeMinor:  refundToAttendee,
		Status:                 domain.RefundPending,
		RequestedAt:            now,
		CreatedAt:              now,
		UpdatedAt:              now,
	}

	if err := u.refundRepo.Create(ctx, req); err != nil {
		return nil, err
	}
	return req, nil
}

func (u *financeUseCase) ListRefundRequestsByOrganizer(ctx context.Context, organizerID uuid.UUID, page, limit int) ([]*domain.RefundRequest, int64, error) {
	return u.refundRepo.ListByOrganizer(ctx, organizerID, page, limit)
}

func (u *financeUseCase) ListAllRefundRequests(ctx context.Context, status string, page, limit int) ([]*domain.RefundRequest, int64, error) {
	return u.refundRepo.ListAll(ctx, strings.TrimSpace(status), page, limit)
}

func (u *financeUseCase) GetRefundRequestByID(ctx context.Context, id uuid.UUID) (*domain.RefundRequest, error) {
	return u.refundRepo.FindByID(ctx, id)
}

func (u *financeUseCase) ApproveRefundRequest(ctx context.Context, adminID, requestID uuid.UUID, notes *string) (*domain.RefundRequest, error) {
	var approved *domain.RefundRequest
	err := u.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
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

		booking, err := u.bookingRepo.FindByID(ctx, m.BookingID)
		if err != nil {
			return err
		}

		if booking.Status != domain.BookingPaid {
			return domain.NewConflict("booking", "booking is not in a paid state")
		}

		event, err := u.eventRepo.FindByID(ctx, booking.EventID)
		if err != nil {
			return err
		}

		settings, err := u.settingsRepo.Get(ctx)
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
		if err := postgres.PostRefundLedgerTx(tx, ctx, booking, event.OrganizerID); err != nil {
			return err
		}

		// Update refund request
		res := tx.WithContext(ctx).Model(&model.RefundRequestModel{}).
			Where("id = ? AND status = ?", requestID, string(domain.RefundPending)).
			Updates(map[string]any{
				"status":       string(domain.RefundApproved),
				"admin_notes":  notes,
				"reviewed_by":  adminID,
				"reviewed_at":  now,
				"updated_at":   now,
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
		approved = m.ToDomain()

		// Send refund email to attendee
		go func() {
			reqCtx := context.Background()
			user, err := u.userRepo.FindByID(reqCtx, *booking.UserID)
			if err != nil || user.Email == "" {
				return
			}
			tickets, err := u.ticketRepo.ListByBooking(reqCtx, booking.ID)
			if err != nil || len(tickets) == 0 {
				return
			}
			t := tickets[0]
			_ = u.emailDispatcher.DispatchRefundEmail(
				reqCtx,
				user.Email,
				user.Name,
				event.Title,
				event.Venue,
				event.StartAt.Format("Jan 2, 2006 15:04"),
				t.TicketNumber,
				t.QRToken,
				booking.Reference,
				fmt.Sprintf("%s %d", booking.Currency, refundToAttendee),
				fmt.Sprintf("%s %d", booking.Currency, platformFeeKept),
			)
		}()

		return nil
	})
	if err != nil {
		return nil, err
	}
	return approved, nil
}

func (u *financeUseCase) RejectRefundRequest(ctx context.Context, adminID, requestID uuid.UUID, notes *string) (*domain.RefundRequest, error) {
	var rejected *domain.RefundRequest
	err := u.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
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

	// Send rejection email
	go func() {
		reqCtx := context.Background()
		booking, err := u.bookingRepo.FindByID(reqCtx, rejected.BookingID)
		if err != nil {
			return
		}
		user, err := u.userRepo.FindByID(reqCtx, *booking.UserID)
		if err != nil || user.Email == "" {
			return
		}
		event, err := u.eventRepo.FindByID(reqCtx, booking.EventID)
		if err != nil {
			return
		}
		tickets, err := u.ticketRepo.ListByBooking(reqCtx, booking.ID)
		if err != nil || len(tickets) == 0 {
			return
		}
		t := tickets[0]
		_ = u.emailDispatcher.DispatchRefundEmail(
			reqCtx,
			user.Email,
			user.Name,
			event.Title,
			event.Venue,
			event.StartAt.Format("Jan 2, 2006 15:04"),
			t.TicketNumber,
			t.QRToken,
			booking.Reference,
			"0",
			"0",
		)
	}()

	return rejected, nil
}

// --- POS & Attendance Reporting ---

func (u *financeUseCase) ListPOSSales(ctx context.Context, actorID uuid.UUID, actorRole domain.Role, eventID *uuid.UUID, page, limit int) ([]*domain.Booking, int64, error) {
	if actorRole == domain.RolePOS {
		return u.ledgerRepo.ListPOSSales(ctx, &actorID, eventID, page, limit)
	}
	if actorRole == domain.RoleOrganizer {
		if eventID != nil {
			ev, err := u.eventRepo.FindByID(ctx, *eventID)
			if err != nil {
				return nil, 0, err
			}
			profile, err := u.organizerRepo.FindByUserID(ctx, actorID)
			if err != nil {
				return nil, 0, err
			}
			if ev.OrganizerID != profile.ID {
				return nil, 0, domain.NewForbidden("you do not own this event")
			}
		}
		return u.ledgerRepo.ListPOSSales(ctx, nil, eventID, page, limit)
	}
	if actorRole == domain.RoleAdmin {
		return u.ledgerRepo.ListPOSSales(ctx, nil, eventID, page, limit)
	}
	return nil, 0, domain.NewForbidden("insufficient permissions to list POS sales")
}

func (u *financeUseCase) ListEventAttendance(ctx context.Context, actorID uuid.UUID, actorRole domain.Role, eventID uuid.UUID, page, limit int) ([]*domain.AttendanceRecord, int64, error) {
	ev, err := u.eventRepo.FindByID(ctx, eventID)
	if err != nil {
		return nil, 0, err
	}
	switch actorRole {
	case domain.RoleAdmin:
		// allowed
	case domain.RoleOrganizer:
		profile, err := u.organizerRepo.FindByUserID(ctx, actorID)
		if err != nil {
			return nil, 0, err
		}
		if ev.OrganizerID != profile.ID {
			return nil, 0, domain.NewForbidden("you do not own this event")
		}
	case domain.RoleScanner, domain.RolePOS:
		assigned, err := u.assignmentRepo.IsStaff(ctx, eventID, actorID)
		if err != nil {
			return nil, 0, err
		}
		if !assigned {
			return nil, 0, domain.NewForbidden("staff account is not assigned to this event")
		}
	default:
		return nil, 0, domain.NewForbidden("insufficient permissions to view attendance")
	}

	return u.ledgerRepo.ListEventAttendance(ctx, eventID, page, limit)
}
