package application

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/switch247/ticket-sales-and-event-booking-system/api/internal/domain"
	"github.com/switch247/ticket-sales-and-event-booking-system/api/internal/worker"
	"github.com/switch247/ticket-sales-and-event-booking-system/api/pkg/crypto"
	"github.com/switch247/ticket-sales-and-event-booking-system/api/pkg/metrics"
	"github.com/google/uuid"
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
	ListOrganizerBalances(ctx context.Context, organizerUserID uuid.UUID) ([]*domain.OrganizerBalance, error)
	ListOrganizerLedger(ctx context.Context, organizerUserID uuid.UUID, page, limit int) ([]*domain.LedgerEntryDetail, int64, error)
	ReconcileOrganizer(ctx context.Context, organizerUserID uuid.UUID) (*domain.ReconciliationReport, error)
	CreatePayoutRequest(ctx context.Context, organizerUserID uuid.UUID, in CreatePayoutRequestInput) (*domain.PayoutRequest, error)
	ListOrganizerPayoutRequests(ctx context.Context, organizerUserID uuid.UUID, page, limit int) ([]*domain.PayoutRequest, int64, error)
	CancelPayoutRequest(ctx context.Context, organizerUserID, requestID uuid.UUID) (*domain.PayoutRequest, error)
	GetOrganizerDashboard(ctx context.Context, organizerUserID uuid.UUID) (*domain.OrganizerDashboard, error)
	ListOrganizerEventSales(ctx context.Context, organizerUserID, eventID uuid.UUID, channel string, page, limit int) ([]*domain.Booking, int64, error)
	ListOrganizerSales(ctx context.Context, organizerUserID uuid.UUID, filter domain.AdminSaleFilter) ([]*domain.Booking, int64, error)

	// Admin finance, payouts, ledger & management
	GetOrganizerDashboardByProfileID(ctx context.Context, profileID uuid.UUID) (*domain.OrganizerDashboard, error)
	ListOrganizerPayoutsByProfileID(ctx context.Context, profileID uuid.UUID, page, limit int) ([]*domain.PayoutRequest, int64, error)
	ListAllPayoutRequests(ctx context.Context, status string, page, limit int) ([]*domain.PayoutRequest, int64, error)
	ApprovePayoutRequest(ctx context.Context, adminID, requestID uuid.UUID, notes *string) (*domain.PayoutRequest, error)
	ApprovePayoutRequestWithOutcome(ctx context.Context, adminID, requestID uuid.UUID, notes *string, simulateOutcome string, async bool) (*domain.PayoutRequest, error)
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
	ListEventCheckInConflicts(ctx context.Context, actorID uuid.UUID, actorRole domain.Role, eventID uuid.UUID, page, limit int) ([]*domain.CheckInConflictRecord, int64, error)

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
	ExchangeRates             map[string]float64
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
	Currency        *string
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
	ticketRepo      domain.TicketRepository
	refundRepo      domain.RefundRequestRepository
	emailDispatcher worker.EmailDispatcher
	financeTx       domain.FinanceTxRepository
	payoutGateway   domain.PaymentGateway
	encKey          []byte
}

// FinanceOption configures optional dependencies on FinanceUseCase.
type FinanceOption func(*financeUseCase)

// WithPayoutGateway wires a PaymentGateway for simulated/HTTP payout disbursement.
func WithPayoutGateway(gw domain.PaymentGateway) FinanceOption {
	return func(u *financeUseCase) {
		u.payoutGateway = gw
	}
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
	financeTx domain.FinanceTxRepository,
	encryptionSecret string,
	opts ...FinanceOption,
) FinanceUseCase {
	uc := &financeUseCase{
		settingsRepo:    settingsRepo,
		payoutRepo:      payoutRepo,
		ledgerRepo:      ledgerRepo,
		organizerRepo:   organizerRepo,
		userRepo:        userRepo,
		eventRepo:       eventRepo,
		assignmentRepo:  assignmentRepo,
		bookingRepo:     bookingRepo,
		ticketRepo:      ticketRepo,
		refundRepo:      refundRepo,
		emailDispatcher: emailDispatcher,
		financeTx:       financeTx,
		encKey:          crypto.DeriveAES256Key(encryptionSecret),
	}
	for _, opt := range opts {
		if opt != nil {
			opt(uc)
		}
	}
	return uc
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
	if in.ExchangeRates != nil {
		cleaned := make(map[string]float64, len(in.ExchangeRates))
		for k, v := range in.ExchangeRates {
			code := strings.ToUpper(strings.TrimSpace(k))
			if len(code) != 3 {
				validationErrs["exchange_rates"] = "all currency codes must be 3-letter ISO codes"
				break
			}
			if v <= 0 {
				validationErrs["exchange_rates"] = "all exchange rates must be greater than 0"
				break
			}
			cleaned[code] = v
		}
		if len(validationErrs) == 0 {
			settings.ExchangeRates = cleaned
		}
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

func (u *financeUseCase) ListOrganizerBalances(ctx context.Context, organizerUserID uuid.UUID) ([]*domain.OrganizerBalance, error) {
	profile, err := u.organizerRepo.FindByUserID(ctx, organizerUserID)
	if err != nil {
		return nil, err
	}
	return u.ledgerRepo.ListOrganizerBalances(ctx, profile.ID)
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

	currency := settings.DefaultCurrency
	if in.Currency != nil && strings.TrimSpace(*in.Currency) != "" {
		c := strings.ToUpper(strings.TrimSpace(*in.Currency))
		if len(c) != 3 {
			return nil, domain.NewValidation(map[string]string{"currency": "must be a 3-letter ISO currency code"})
		}
		currency = c
	}

	return u.financeTx.CreatePayoutRequestTx(ctx, profile.ID, account.ID, in.AmountMinor, currency, in.IdempotencyKey)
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

	return u.financeTx.CancelPayoutRequestTx(ctx, profile.ID, requestID)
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

func (u *financeUseCase) ListOrganizerSales(ctx context.Context, organizerUserID uuid.UUID, filter domain.AdminSaleFilter) ([]*domain.Booking, int64, error) {
	profile, err := u.organizerRepo.FindByUserID(ctx, organizerUserID)
	if err != nil {
		return nil, 0, err
	}
	filter.OrganizerID = &profile.ID
	filter.Channel = strings.TrimSpace(filter.Channel)
	filter.Status = strings.TrimSpace(filter.Status)
	return u.ledgerRepo.ListAllSales(ctx, filter)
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
	return u.ApprovePayoutRequestWithOutcome(ctx, adminID, requestID, notes, "", false)
}

func (u *financeUseCase) ApprovePayoutRequestWithOutcome(ctx context.Context, adminID, requestID uuid.UUID, notes *string, simulateOutcome string, async bool) (*domain.PayoutRequest, error) {
	settings, err := u.settingsRepo.Get(ctx)
	if err != nil {
		return nil, err
	}

	if u.payoutGateway == nil {
		return u.financeTx.ApprovePayoutRequestTx(ctx, adminID, requestID, settings.PayoutFeeBPS, notes)
	}

	processing, err := u.financeTx.StartPayoutProcessingTx(ctx, adminID, requestID, notes)
	if err != nil {
		return nil, err
	}

	provider := "bank"
	if acc, accErr := u.payoutRepo.FindAccountByID(ctx, processing.PayoutAccountID); accErr == nil && acc != nil {
		if acc.BankCode != nil && *acc.BankCode != "" {
			provider = *acc.BankCode
		} else {
			provider = string(acc.AccountType)
		}
	}

	settle := func(runCtx context.Context) (*domain.PayoutRequest, error) {
		res, disbErr := u.payoutGateway.Disburse(runCtx, domain.DisburseRequest{
			PayoutRequestID: processing.ID,
			AmountMinor:     processing.AmountMinor,
			Currency:        processing.Currency,
			Provider:        provider,
			SimulateOutcome: simulateOutcome,
		})
		if disbErr != nil {
			_, _ = u.financeTx.FailPayoutProcessingTx(runCtx, processing.ID, disbErr.Error())
			metrics.PayoutsTotal.WithLabelValues(string(domain.PayoutFailed)).Inc()
			return nil, disbErr
		}
		if !res.Succeeded {
			reason := res.FailureReason
			if reason == "" {
				reason = "simulated disbursement failed"
			}
			failed, failErr := u.financeTx.FailPayoutProcessingTx(runCtx, processing.ID, reason)
			if failErr == nil {
				metrics.PayoutsTotal.WithLabelValues(string(domain.PayoutFailed)).Inc()
			}
			return failed, failErr
		}
		approved, appErr := u.financeTx.FinalizePayoutApprovedTx(runCtx, processing.ID, settings.PayoutFeeBPS, res.ProviderReference)
		if appErr == nil {
			metrics.PayoutsTotal.WithLabelValues(string(domain.PayoutApproved)).Inc()
		}
		return approved, appErr
	}

	if async {
		go func() {
			time.Sleep(2 * time.Second)
			_, _ = settle(context.Background())
		}()
		return processing, nil
	}

	return settle(ctx)
}

func (u *financeUseCase) RejectPayoutRequest(ctx context.Context, adminID, requestID uuid.UUID, notes *string) (*domain.PayoutRequest, error) {
	rejected, err := u.financeTx.RejectPayoutRequestTx(ctx, adminID, requestID, notes)
	if err == nil {
		metrics.PayoutsTotal.WithLabelValues(string(domain.PayoutRejected)).Inc()
	}
	return rejected, err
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
	if adminID == targetUserID && in.Role != nil && *in.Role != user.Role {
		return nil, domain.NewConflict("user", "administrators cannot change their own role")
	}

	if in.Role != nil && *in.Role != user.Role {
		if !in.Role.IsValid() {
			return nil, domain.NewValidation(map[string]string{"role": "invalid role"})
		}

		// Guard 1: POS/Scanner staff require an organizer_id
		if (*in.Role == domain.RolePOS || *in.Role == domain.RoleScanner) && user.OrganizerID == nil {
			return nil, domain.NewConflict("user", "POS and scanner staff must belong to an organizer; create staff under an organizer instead")
		}

		// Guard 2: Demoting an organizer with active events or non-zero balances is blocked
		if user.Role == domain.RoleOrganizer {
			if profile, pErr := u.organizerRepo.FindByUserID(ctx, targetUserID); pErr == nil && profile != nil {
				_, evTotal, _ := u.eventRepo.ListByOrganizer(ctx, profile.ID, domain.EventFilter{Page: 1, Limit: 1})
				if evTotal > 0 {
					return nil, domain.NewConflict("user", "cannot change role of an organizer who owns events")
				}
				if bals, bErr := u.ledgerRepo.ListOrganizerBalances(ctx, profile.ID); bErr == nil {
					for _, b := range bals {
						if b.BalanceMinor > 0 || b.ReservedMinor > 0 {
							return nil, domain.NewConflict("user", "cannot change role of an organizer with a non-zero balance")
						}
					}
				}
			}
		}

		// Guard 3: Demoting from POS/Scanner clears event assignments and organizer_id
		if user.Role.IsStaff() && !(*in.Role).IsStaff() {
			if assignments, aErr := u.assignmentRepo.ListByUser(ctx, targetUserID); aErr == nil {
				for _, a := range assignments {
					_ = u.assignmentRepo.Delete(ctx, a.ID)
				}
			}
			user.OrganizerID = nil
		}

		// Guard 4: Promoting to organizer ensures an organizer_profiles row exists
		if *in.Role == domain.RoleOrganizer {
			if _, pErr := u.organizerRepo.FindByUserID(ctx, targetUserID); errors.Is(pErr, domain.ErrNotFound) {
				_ = u.organizerRepo.Create(ctx, &domain.OrganizerProfile{
					UserID:         user.ID,
					BusinessName:   user.Name,
					ApprovalStatus: domain.OrganizerPending,
				})
			}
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
	res, err := u.financeTx.ApproveRefundRequestTx(ctx, adminID, requestID, notes)
	if err != nil {
		return nil, err
	}

	// Send refund email to attendee
	go func() {
		if res.Booking.UserID == nil {
			return
		}
		reqCtx := context.Background()
		user, err := u.userRepo.FindByID(reqCtx, *res.Booking.UserID)
		if err != nil || user.Email == "" {
			return
		}
		tickets, err := u.ticketRepo.ListByBooking(reqCtx, res.Booking.ID)
		if err != nil || len(tickets) == 0 {
			return
		}
		t := tickets[0]
		_ = u.emailDispatcher.DispatchRefundEmail(
			reqCtx,
			user.Email,
			user.Name,
			res.Event.Title,
			res.Event.Venue,
			res.Event.StartAt.Format("Jan 2, 2006 15:04"),
			t.TicketNumber,
			t.QRToken,
			res.Booking.Reference,
			fmt.Sprintf("%s %d", res.Booking.Currency, res.RefundToAttendee),
			fmt.Sprintf("%s %d", res.Booking.Currency, res.PlatformFeeKept),
		)
	}()

	return res.Refund, nil
}

func (u *financeUseCase) RejectRefundRequest(ctx context.Context, adminID, requestID uuid.UUID, notes *string) (*domain.RefundRequest, error) {
	rejected, err := u.financeTx.RejectRefundRequestTx(ctx, adminID, requestID, notes)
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

func (u *financeUseCase) authorizeEventAttendanceView(ctx context.Context, actorID uuid.UUID, actorRole domain.Role, eventID uuid.UUID) error {
	ev, err := u.eventRepo.FindByID(ctx, eventID)
	if err != nil {
		return err
	}
	switch actorRole {
	case domain.RoleAdmin:
		return nil
	case domain.RoleOrganizer:
		profile, err := u.organizerRepo.FindByUserID(ctx, actorID)
		if err != nil {
			return err
		}
		if ev.OrganizerID != profile.ID {
			return domain.NewForbidden("you do not own this event")
		}
		return nil
	case domain.RoleScanner, domain.RolePOS:
		assigned, err := u.assignmentRepo.IsStaff(ctx, eventID, actorID)
		if err != nil {
			return err
		}
		if !assigned {
			return domain.NewForbidden("staff account is not assigned to this event")
		}
		return nil
	default:
		return domain.NewForbidden("insufficient permissions to view attendance")
	}
}

func (u *financeUseCase) ListEventAttendance(ctx context.Context, actorID uuid.UUID, actorRole domain.Role, eventID uuid.UUID, page, limit int) ([]*domain.AttendanceRecord, int64, error) {
	if err := u.authorizeEventAttendanceView(ctx, actorID, actorRole, eventID); err != nil {
		return nil, 0, err
	}
	return u.ledgerRepo.ListEventAttendance(ctx, eventID, page, limit)
}

func (u *financeUseCase) ListEventCheckInConflicts(ctx context.Context, actorID uuid.UUID, actorRole domain.Role, eventID uuid.UUID, page, limit int) ([]*domain.CheckInConflictRecord, int64, error) {
	if err := u.authorizeEventAttendanceView(ctx, actorID, actorRole, eventID); err != nil {
		return nil, 0, err
	}
	return u.ledgerRepo.ListEventCheckInConflicts(ctx, eventID, page, limit)
}
