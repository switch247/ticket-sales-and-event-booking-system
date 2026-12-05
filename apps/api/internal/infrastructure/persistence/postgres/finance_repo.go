package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/switch247/ticket-sales-and-event-booking-system/api/internal/domain"
	"github.com/switch247/ticket-sales-and-event-booking-system/api/internal/infrastructure/persistence/postgres/model"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// --- Platform Settings Repository ---

type platformSettingsRepo struct {
	db *gorm.DB
}

func NewPlatformSettingsRepository(db *gorm.DB) domain.PlatformSettingsRepository {
	return &platformSettingsRepo{db: db}
}

func (r *platformSettingsRepo) Get(ctx context.Context) (*domain.PlatformSettings, error) {
	var m model.PlatformSettingsModel
	err := r.db.WithContext(ctx).Where("id = ?", 1).First(&m).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			defaultSchema := model.JSONMap(domain.DefaultPayoutAccountSchema())
			if execErr := r.db.WithContext(ctx).Exec(
				`INSERT INTO platform_settings (id, payout_account_schema) VALUES (1, ?::jsonb) ON CONFLICT (id) DO NOTHING`,
				defaultSchema,
			).Error; execErr != nil {
				return nil, fmt.Errorf("failed to initialize platform settings: %w", execErr)
			}
			if retryErr := r.db.WithContext(ctx).Where("id = ?", 1).First(&m).Error; retryErr != nil {
				return nil, fmt.Errorf("failed to load platform settings: %w", retryErr)
			}
		} else {
			return nil, fmt.Errorf("failed to get platform settings: %w", err)
		}
	}
	res := m.ToDomain()
	if len(res.PayoutAccountSchema) == 0 {
		res.PayoutAccountSchema = domain.DefaultPayoutAccountSchema()
	}
	if len(res.ExchangeRates) == 0 {
		res.ExchangeRates = domain.DefaultExchangeRates()
	}
	return res, nil
}

func (r *platformSettingsRepo) Update(ctx context.Context, s *domain.PlatformSettings) error {
	now := time.Now().UTC()
	ratesMap := make(model.JSONMap, len(s.ExchangeRates))
	for k, v := range s.ExchangeRates {
		ratesMap[k] = v
	}
	updates := map[string]any{
		"default_currency":            s.DefaultCurrency,
		"platform_fee_bps":            s.PlatformFeeBPS,
		"payout_fee_bps":              s.PayoutFeeBPS,
		"timezone":                    s.Timezone,
		"support_email":               s.SupportEmail,
		"payout_account_schema":       model.JSONMap(s.PayoutAccountSchema),
		"exchange_rates":              ratesMap,
		"refund_enabled_for_online":   s.RefundEnabledForOnline,
		"refund_enabled_for_pos":      s.RefundEnabledForPOS,
		"refund_min_take_percent_bps": s.RefundMinTakePercentBPS,
		"pos_can_scan":                s.POSCanScan,
		"updated_by":                  s.UpdatedBy,
		"updated_at":                  now,
	}
	res := r.db.WithContext(ctx).Model(&model.PlatformSettingsModel{}).Where("id = ?", 1).Updates(updates)
	if res.Error != nil {
		return fmt.Errorf("failed to update platform settings: %w", res.Error)
	}
	s.UpdatedAt = now
	return nil
}

// --- Payment Repository ---

type paymentRepo struct {
	db *gorm.DB
}

func NewPaymentRepository(db *gorm.DB) domain.PaymentRepository {
	return &paymentRepo{db: db}
}

func (r *paymentRepo) ListByBooking(ctx context.Context, bookingID uuid.UUID) ([]*domain.Payment, error) {
	var rows []model.PaymentModel
	if err := r.db.WithContext(ctx).
		Where("booking_id = ?", bookingID).
		Order("created_at DESC").
		Find(&rows).Error; err != nil {
		return nil, fmt.Errorf("failed to list payments: %w", err)
	}
	out := make([]*domain.Payment, 0, len(rows))
	for i := range rows {
		out = append(out, rows[i].ToDomain())
	}
	return out, nil
}

func (r *paymentRepo) FindByIdempotencyKey(ctx context.Context, key string) (*domain.Payment, error) {
	var m model.PaymentModel
	err := r.db.WithContext(ctx).Where("idempotency_key = ?", key).First(&m).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, domain.NewNotFound("payment", key)
		}
		return nil, fmt.Errorf("failed to find payment by idempotency key: %w", err)
	}
	return m.ToDomain(), nil
}

// --- Payout Repository ---

type payoutRepo struct {
	db *gorm.DB
}

func NewPayoutRepository(db *gorm.DB) domain.PayoutRepository {
	return &payoutRepo{db: db}
}

func (r *payoutRepo) CreateAccount(ctx context.Context, account *domain.PayoutAccount) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if account.IsDefault {
			if err := tx.Model(&model.PayoutAccountModel{}).
				Where("organizer_id = ? AND is_default = TRUE AND status = ?", account.OrganizerID, string(domain.PayoutAccountActive)).
				Update("is_default", false).Error; err != nil {
				return fmt.Errorf("failed to clear previous default payout account: %w", err)
			}
		}
		m := model.FromDomainPayoutAccount(account)
		if err := tx.Create(m).Error; err != nil {
			return fmt.Errorf("failed to create payout account: %w", err)
		}
		*account = *m.ToDomain()
		return nil
	})
}

func (r *payoutRepo) FindAccountByID(ctx context.Context, id uuid.UUID) (*domain.PayoutAccount, error) {
	var m model.PayoutAccountModel
	err := r.db.WithContext(ctx).Where("id = ?", id).First(&m).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, domain.NewNotFound("payout_account", id)
		}
		return nil, fmt.Errorf("failed to find payout account: %w", err)
	}
	return m.ToDomain(), nil
}

func (r *payoutRepo) ListAccounts(ctx context.Context, organizerID uuid.UUID) ([]*domain.PayoutAccount, error) {
	var rows []model.PayoutAccountModel
	if err := r.db.WithContext(ctx).
		Where("organizer_id = ? AND status = ?", organizerID, string(domain.PayoutAccountActive)).
		Order("is_default DESC, created_at DESC").
		Find(&rows).Error; err != nil {
		return nil, fmt.Errorf("failed to list payout accounts: %w", err)
	}
	out := make([]*domain.PayoutAccount, 0, len(rows))
	for i := range rows {
		out = append(out, rows[i].ToDomain())
	}
	return out, nil
}

func (r *payoutRepo) DeactivateAccount(ctx context.Context, organizerID, accountID uuid.UUID) error {
	res := r.db.WithContext(ctx).
		Model(&model.PayoutAccountModel{}).
		Where("id = ? AND organizer_id = ? AND status = ?", accountID, organizerID, string(domain.PayoutAccountActive)).
		Updates(map[string]any{
			"status":     string(domain.PayoutAccountInactive),
			"is_default": false,
			"updated_at": time.Now().UTC(),
		})
	if res.Error != nil {
		return fmt.Errorf("failed to deactivate payout account: %w", res.Error)
	}
	if res.RowsAffected == 0 {
		return domain.NewNotFound("payout_account", accountID)
	}
	return nil
}

func (r *payoutRepo) CreateRequest(ctx context.Context, req *domain.PayoutRequest) error {
	m := model.PayoutRequestModel{
		ID:              req.ID,
		OrganizerID:     req.OrganizerID,
		PayoutAccountID: req.PayoutAccountID,
		AmountMinor:     req.AmountMinor,
		Currency:        req.Currency,
		Status:          string(req.Status),
		AdminNotes:      req.AdminNotes,
		RequestedAt:     req.RequestedAt,
		ReviewedBy:      req.ReviewedBy,
		ReviewedAt:      req.ReviewedAt,
		IdempotencyKey:  req.IdempotencyKey,
		CreatedAt:       req.CreatedAt,
		UpdatedAt:       req.UpdatedAt,
	}
	if err := r.db.WithContext(ctx).Create(&m).Error; err != nil {
		return fmt.Errorf("failed to create payout request: %w", err)
	}
	*req = *m.ToDomain()
	return nil
}

func (r *payoutRepo) FindRequestByID(ctx context.Context, id uuid.UUID) (*domain.PayoutRequest, error) {
	var m model.PayoutRequestModel
	err := r.db.WithContext(ctx).Where("id = ?", id).First(&m).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, domain.NewNotFound("payout_request", id)
		}
		return nil, fmt.Errorf("failed to find payout request: %w", err)
	}
	return m.ToDomain(), nil
}

func (r *payoutRepo) FindRequestByIdempotencyKey(ctx context.Context, key string) (*domain.PayoutRequest, error) {
	var m model.PayoutRequestModel
	err := r.db.WithContext(ctx).Where("idempotency_key = ?", key).First(&m).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, domain.NewNotFound("payout_request", key)
		}
		return nil, fmt.Errorf("failed to find payout request by idempotency key: %w", err)
	}
	return m.ToDomain(), nil
}

func (r *payoutRepo) ListRequestsByOrganizer(ctx context.Context, organizerID uuid.UUID, page, limit int) ([]*domain.PayoutRequest, int64, error) {
	page, limit = normalizePagination(page, limit)
	query := r.db.WithContext(ctx).Model(&model.PayoutRequestModel{}).Where("organizer_id = ?", organizerID)

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to count organizer payout requests: %w", err)
	}

	var rows []model.PayoutRequestModel
	if err := query.Order("requested_at DESC").Offset((page - 1) * limit).Limit(limit).Find(&rows).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to list organizer payout requests: %w", err)
	}

	out := make([]*domain.PayoutRequest, 0, len(rows))
	for i := range rows {
		out = append(out, rows[i].ToDomain())
	}
	return out, total, nil
}

func (r *payoutRepo) ListAllRequests(ctx context.Context, status string, page, limit int) ([]*domain.PayoutRequest, int64, error) {
	page, limit = normalizePagination(page, limit)
	query := r.db.WithContext(ctx).Model(&model.PayoutRequestModel{})
	if status != "" {
		query = query.Where("status = ?", status)
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to count payout requests: %w", err)
	}

	var rows []model.PayoutRequestModel
	if err := query.Order("requested_at DESC").Offset((page - 1) * limit).Limit(limit).Find(&rows).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to list payout requests: %w", err)
	}

	out := make([]*domain.PayoutRequest, 0, len(rows))
	for i := range rows {
		out = append(out, rows[i].ToDomain())
	}
	return out, total, nil
}

// --- Transactional Ledger Posting Helpers ---

// EnsureOrganizerBalanceTx ensures an organizer_balances row exists and locks it FOR UPDATE.
func EnsureOrganizerBalanceTx(tx *gorm.DB, ctx context.Context, organizerID uuid.UUID, currency string) (*model.OrganizerBalanceModel, error) {
	if currency == "" {
		currency = "ETB"
	}
	if err := tx.WithContext(ctx).Exec(`
		INSERT INTO organizer_balances (organizer_id, currency)
		VALUES (?, ?)
		ON CONFLICT (organizer_id, currency) DO NOTHING
	`, organizerID, currency).Error; err != nil {
		return nil, fmt.Errorf("ensure organizer balance row: %w", err)
	}

	var bal model.OrganizerBalanceModel
	if err := tx.WithContext(ctx).
		Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("organizer_id = ? AND currency = ?", organizerID, currency).
		First(&bal).Error; err != nil {
		return nil, fmt.Errorf("lock organizer balance row: %w", err)
	}
	return &bal, nil
}

// PostSaleLedgerTx atomically writes a balanced double-entry sale transaction and updates
// the organizer's balance snapshot. It is idempotent per (kind='sale', source_type='booking', source_id).
func PostSaleLedgerTx(
	tx *gorm.DB,
	ctx context.Context,
	booking *domain.Booking,
	organizerID uuid.UUID,
) error {
	bal, err := EnsureOrganizerBalanceTx(tx, ctx, organizerID, booking.Currency)
	if err != nil {
		return err
	}

	gross := booking.TotalMinor
	fee := booking.PlatformFeeMinor
	if fee < 0 {
		fee = 0
	}
	if fee > gross {
		fee = gross
	}
	net := gross - fee

	if gross == 0 {
		// Free ticket booking: no financial entries needed (ledger_entries enforces amount_minor <> 0).
		return nil
	}

	clearingAccount := domain.AccountOnlineClearing
	if booking.Channel == domain.ChannelPOS {
		clearingAccount = domain.AccountCashClearing
	}

	now := time.Now().UTC()
	txModel := model.LedgerTransactionModel{
		ID:          uuid.New(),
		Kind:        string(domain.LedgerSale),
		SourceType:  "booking",
		SourceID:    booking.ID,
		Description: fmt.Sprintf("Ticket sale %s (%s)", booking.Reference, booking.Channel),
		CreatedAt:   now,
	}
	if err := tx.WithContext(ctx).Create(&txModel).Error; err != nil {
		return fmt.Errorf("create sale ledger transaction: %w", err)
	}

	entries := make([]model.LedgerEntryModel, 0, 3)
	// Debit clearing account (-gross)
	entries = append(entries, model.LedgerEntryModel{
		ID:            uuid.New(),
		TransactionID: txModel.ID,
		AccountType:   string(clearingAccount),
		OrganizerID:   nil,
		AmountMinor:   -gross,
		Currency:      booking.Currency,
		CreatedAt:     now,
	})
	// Credit organizer payable (+net)
	if net > 0 {
		orgID := organizerID
		entries = append(entries, model.LedgerEntryModel{
			ID:            uuid.New(),
			TransactionID: txModel.ID,
			AccountType:   string(domain.AccountOrganizerPayable),
			OrganizerID:   &orgID,
			AmountMinor:   net,
			Currency:      booking.Currency,
			CreatedAt:     now,
		})
	}
	// Credit platform revenue (+fee)
	if fee > 0 {
		entries = append(entries, model.LedgerEntryModel{
			ID:            uuid.New(),
			TransactionID: txModel.ID,
			AccountType:   string(domain.AccountPlatformRevenue),
			OrganizerID:   nil,
			AmountMinor:   fee,
			Currency:      booking.Currency,
			CreatedAt:     now,
		})
	}

	// Verify double-entry invariant before writing
	var sum int64
	for _, e := range entries {
		sum += e.AmountMinor
	}
	if sum != 0 {
		return fmt.Errorf("unbalanced sale ledger transaction: sum=%d", sum)
	}

	if err := tx.WithContext(ctx).Create(&entries).Error; err != nil {
		return fmt.Errorf("create sale ledger entries: %w", err)
	}

	if err := tx.WithContext(ctx).Model(&model.OrganizerBalanceModel{}).
		Where("organizer_id = ? AND currency = ?", bal.OrganizerID, bal.Currency).
		Updates(map[string]any{
			"balance_minor":        gorm.Expr("balance_minor + ?", net),
			"lifetime_gross_minor": gorm.Expr("lifetime_gross_minor + ?", gross),
			"lifetime_fees_minor":  gorm.Expr("lifetime_fees_minor + ?", fee),
			"updated_at":           now,
		}).Error; err != nil {
		return fmt.Errorf("update organizer balance on sale: %w", err)
	}
	return nil
}

// PostPayoutLedgerTx atomically records a balanced double-entry payout transaction on admin approval.
func PostPayoutLedgerTx(
	tx *gorm.DB,
	ctx context.Context,
	req *domain.PayoutRequest,
	payoutFeeMinor int64,
) error {
	if payoutFeeMinor < 0 {
		payoutFeeMinor = 0
	}
	if payoutFeeMinor > req.AmountMinor {
		payoutFeeMinor = req.AmountMinor
	}
	disbursed := req.AmountMinor - payoutFeeMinor

	now := time.Now().UTC()
	txModel := model.LedgerTransactionModel{
		ID:          uuid.New(),
		Kind:        string(domain.LedgerPayout),
		SourceType:  "payout_request",
		SourceID:    req.ID,
		Description: fmt.Sprintf("Approved organizer payout %s", req.ID.String()[:8]),
		CreatedAt:   now,
	}
	if err := tx.WithContext(ctx).Create(&txModel).Error; err != nil {
		return fmt.Errorf("create payout ledger transaction: %w", err)
	}

	orgID := req.OrganizerID
	entries := make([]model.LedgerEntryModel, 0, 3)
	// Debit organizer payable (-amount)
	entries = append(entries, model.LedgerEntryModel{
		ID:            uuid.New(),
		TransactionID: txModel.ID,
		AccountType:   string(domain.AccountOrganizerPayable),
		OrganizerID:   &orgID,
		AmountMinor:   -req.AmountMinor,
		Currency:      req.Currency,
		CreatedAt:     now,
	})
	// Credit payout clearing (+disbursed)
	if disbursed > 0 {
		entries = append(entries, model.LedgerEntryModel{
			ID:            uuid.New(),
			TransactionID: txModel.ID,
			AccountType:   string(domain.AccountPayoutClearing),
			OrganizerID:   nil,
			AmountMinor:   disbursed,
			Currency:      req.Currency,
			CreatedAt:     now,
		})
	}
	// Credit platform revenue (+payoutFeeMinor) if configured
	if payoutFeeMinor > 0 {
		entries = append(entries, model.LedgerEntryModel{
			ID:            uuid.New(),
			TransactionID: txModel.ID,
			AccountType:   string(domain.AccountPlatformRevenue),
			OrganizerID:   nil,
			AmountMinor:   payoutFeeMinor,
			Currency:      req.Currency,
			CreatedAt:     now,
		})
	}

	var sum int64
	for _, e := range entries {
		sum += e.AmountMinor
	}
	if sum != 0 {
		return fmt.Errorf("unbalanced payout ledger transaction: sum=%d", sum)
	}

	if err := tx.WithContext(ctx).Create(&entries).Error; err != nil {
		return fmt.Errorf("create payout ledger entries: %w", err)
	}
	return nil
}

// PostRefundLedgerTx atomically records a balanced double-entry refund transaction
// that reverses a prior sale: debits organizer payable and platform revenue, credits
// the clearing account. It also decrements lifetime gross/fees on the organizer balance.
func PostRefundLedgerTx(
	tx *gorm.DB,
	ctx context.Context,
	booking *domain.Booking,
	organizerID uuid.UUID,
) error {
	bal, err := EnsureOrganizerBalanceTx(tx, ctx, organizerID, booking.Currency)
	if err != nil {
		return err
	}

	gross := booking.TotalMinor
	fee := booking.PlatformFeeMinor
	if fee < 0 {
		fee = 0
	}
	if fee > gross {
		fee = gross
	}
	net := gross - fee

	if gross == 0 {
		return nil
	}

	clearingAccount := domain.AccountOnlineClearing
	if booking.Channel == domain.ChannelPOS {
		clearingAccount = domain.AccountCashClearing
	}

	now := time.Now().UTC()
	txModel := model.LedgerTransactionModel{
		ID:          uuid.New(),
		Kind:        string(domain.LedgerRefund),
		SourceType:  "booking",
		SourceID:    booking.ID,
		Description: fmt.Sprintf("Ticket refund %s (%s)", booking.Reference, booking.Channel),
		CreatedAt:   now,
	}
	if err := tx.WithContext(ctx).Create(&txModel).Error; err != nil {
		return fmt.Errorf("create refund ledger transaction: %w", err)
	}

	orgID := organizerID
	entries := make([]model.LedgerEntryModel, 0, 3)
	// Debit organizer payable (-net)
	if net > 0 {
		entries = append(entries, model.LedgerEntryModel{
			ID:            uuid.New(),
			TransactionID: txModel.ID,
			AccountType:   string(domain.AccountOrganizerPayable),
			OrganizerID:   &orgID,
			AmountMinor:   -net,
			Currency:      booking.Currency,
			CreatedAt:     now,
		})
	}
	// Debit platform revenue (-fee)
	if fee > 0 {
		entries = append(entries, model.LedgerEntryModel{
			ID:            uuid.New(),
			TransactionID: txModel.ID,
			AccountType:   string(domain.AccountPlatformRevenue),
			OrganizerID:   nil,
			AmountMinor:   -fee,
			Currency:      booking.Currency,
			CreatedAt:     now,
		})
	}
	// Credit clearing (+gross)
	entries = append(entries, model.LedgerEntryModel{
		ID:            uuid.New(),
		TransactionID: txModel.ID,
		AccountType:   string(clearingAccount),
		OrganizerID:   nil,
		AmountMinor:   gross,
		Currency:      booking.Currency,
		CreatedAt:     now,
	})

	var sum int64
	for _, e := range entries {
		sum += e.AmountMinor
	}
	if sum != 0 {
		return fmt.Errorf("unbalanced refund ledger transaction: sum=%d", sum)
	}

	if err := tx.WithContext(ctx).Create(&entries).Error; err != nil {
		return fmt.Errorf("create refund ledger entries: %w", err)
	}

	if err := tx.WithContext(ctx).Model(&model.OrganizerBalanceModel{}).
		Where("organizer_id = ? AND currency = ?", bal.OrganizerID, bal.Currency).
		Updates(map[string]any{
			"balance_minor":        gorm.Expr("balance_minor - ?", net),
			"lifetime_gross_minor": gorm.Expr("lifetime_gross_minor - ?", gross),
			"lifetime_fees_minor":  gorm.Expr("lifetime_fees_minor - ?", fee),
			"updated_at":           now,
		}).Error; err != nil {
		return fmt.Errorf("update organizer balance on refund: %w", err)
	}
	return nil
}

// --- Ledger & Reporting Repository ---

type ledgerRepo struct {
	db *gorm.DB
}

func NewLedgerRepository(db *gorm.DB) domain.LedgerRepository {
	return &ledgerRepo{db: db}
}

func (r *ledgerRepo) ListOrganizerBalances(ctx context.Context, organizerID uuid.UUID) ([]*domain.OrganizerBalance, error) {
	var rows []model.OrganizerBalanceModel
	if err := r.db.WithContext(ctx).
		Where("organizer_id = ?", organizerID).
		Order("currency ASC").
		Find(&rows).Error; err != nil {
		return nil, fmt.Errorf("failed to list organizer balances: %w", err)
	}
	out := make([]*domain.OrganizerBalance, 0, len(rows))
	for i := range rows {
		out = append(out, rows[i].ToDomain())
	}
	return out, nil
}

func (r *ledgerRepo) GetOrganizerBalance(ctx context.Context, organizerID uuid.UUID) (*domain.OrganizerBalance, error) {
	settings, _ := NewPlatformSettingsRepository(r.db).Get(ctx)
	defaultCur := "ETB"
	if settings != nil && settings.DefaultCurrency != "" {
		defaultCur = settings.DefaultCurrency
	}

	var m model.OrganizerBalanceModel
	err := r.db.WithContext(ctx).Where("organizer_id = ? AND currency = ?", organizerID, defaultCur).First(&m).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			err = r.db.WithContext(ctx).Where("organizer_id = ?", organizerID).Order("currency ASC").First(&m).Error
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return &domain.OrganizerBalance{
					OrganizerID: organizerID,
					Currency:    defaultCur,
					UpdatedAt:   time.Now().UTC(),
				}, nil
			}
		}
		if err != nil {
			return nil, fmt.Errorf("failed to get organizer balance: %w", err)
		}
	}
	return m.ToDomain(), nil
}

type ledgerEntryJoinRow struct {
	ID              uuid.UUID
	TransactionID   uuid.UUID
	TransactionKind string
	SourceType      string
	SourceID        uuid.UUID
	Description     string
	AccountType     string
	OrganizerID     *uuid.UUID
	AmountMinor     int64
	Currency        string
	CreatedAt       time.Time
}

func (r *ledgerRepo) ListEntriesByOrganizer(ctx context.Context, organizerID uuid.UUID, page, limit int) ([]*domain.LedgerEntryDetail, int64, error) {
	page, limit = normalizePagination(page, limit)

	var total int64
	if err := r.db.WithContext(ctx).
		Model(&model.LedgerEntryModel{}).
		Where("organizer_id = ?", organizerID).
		Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("count organizer ledger entries: %w", err)
	}

	var rows []ledgerEntryJoinRow
	if err := r.db.WithContext(ctx).Raw(`
		SELECT
			e.id,
			e.transaction_id,
			t.kind AS transaction_kind,
			t.source_type,
			t.source_id,
			t.description,
			e.account_type,
			e.organizer_id,
			e.amount_minor,
			e.currency,
			e.created_at
		FROM ledger_entries e
		JOIN ledger_transactions t ON t.id = e.transaction_id
		WHERE e.organizer_id = ?
		ORDER BY e.created_at DESC
		LIMIT ? OFFSET ?
	`, organizerID, limit, (page-1)*limit).Scan(&rows).Error; err != nil {
		return nil, 0, fmt.Errorf("list organizer ledger entries: %w", err)
	}

	return mapLedgerJoinRows(rows), total, nil
}

func (r *ledgerRepo) ListAllEntries(ctx context.Context, page, limit int) ([]*domain.LedgerEntryDetail, int64, error) {
	page, limit = normalizePagination(page, limit)

	var total int64
	if err := r.db.WithContext(ctx).Model(&model.LedgerEntryModel{}).Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("count ledger entries: %w", err)
	}

	var rows []ledgerEntryJoinRow
	if err := r.db.WithContext(ctx).Raw(`
		SELECT
			e.id,
			e.transaction_id,
			t.kind AS transaction_kind,
			t.source_type,
			t.source_id,
			t.description,
			e.account_type,
			e.organizer_id,
			e.amount_minor,
			e.currency,
			e.created_at
		FROM ledger_entries e
		JOIN ledger_transactions t ON t.id = e.transaction_id
		ORDER BY e.created_at DESC
		LIMIT ? OFFSET ?
	`, limit, (page-1)*limit).Scan(&rows).Error; err != nil {
		return nil, 0, fmt.Errorf("list all ledger entries: %w", err)
	}

	return mapLedgerJoinRows(rows), total, nil
}

func mapLedgerJoinRows(rows []ledgerEntryJoinRow) []*domain.LedgerEntryDetail {
	out := make([]*domain.LedgerEntryDetail, 0, len(rows))
	for _, row := range rows {
		out = append(out, &domain.LedgerEntryDetail{
			ID:              row.ID,
			TransactionID:   row.TransactionID,
			TransactionKind: domain.LedgerTransactionKind(row.TransactionKind),
			SourceType:      row.SourceType,
			SourceID:        row.SourceID,
			Description:     row.Description,
			AccountType:     domain.LedgerAccount(row.AccountType),
			OrganizerID:     row.OrganizerID,
			AmountMinor:     row.AmountMinor,
			Currency:        row.Currency,
			CreatedAt:       row.CreatedAt,
		})
	}
	return out
}

func (r *ledgerRepo) ReconcileOrganizer(ctx context.Context, organizerID uuid.UUID) (*domain.ReconciliationReport, error) {
	report := &domain.ReconciliationReport{}

	// 1. Check all transactions sum to zero
	if err := r.db.WithContext(ctx).Raw(`
		SELECT COUNT(*) FROM (
			SELECT transaction_id
			FROM ledger_entries
			GROUP BY transaction_id
			HAVING SUM(amount_minor) <> 0
		) imbalanced
	`).Scan(&report.ImbalancedTransactionCount).Error; err != nil {
		return nil, fmt.Errorf("check imbalanced ledger transactions: %w", err)
	}
	report.AllTransactionsBalanced = report.ImbalancedTransactionCount == 0

	// 2. Sum organizer_payable in ledger_entries
	if err := r.db.WithContext(ctx).Raw(`
		SELECT COALESCE(SUM(amount_minor), 0)
		FROM ledger_entries
		WHERE account_type = ? AND organizer_id = ?
	`, string(domain.AccountOrganizerPayable), organizerID).Scan(&report.OrganizerLedgerPayableMinor).Error; err != nil {
		return nil, fmt.Errorf("sum organizer ledger payable: %w", err)
	}

	// 3. Snapshot balance from organizer_balances
	bal, err := r.GetOrganizerBalance(ctx, organizerID)
	if err != nil {
		return nil, err
	}
	report.OrganizerSnapshotBalanceMinor = bal.BalanceMinor

	// 4. Platform revenue total
	if err := r.db.WithContext(ctx).Raw(`
		SELECT COALESCE(SUM(amount_minor), 0)
		FROM ledger_entries
		WHERE account_type = ?
	`, string(domain.AccountPlatformRevenue)).Scan(&report.TotalPlatformRevenueMinor).Error; err != nil {
		return nil, fmt.Errorf("sum platform revenue: %w", err)
	}

	report.IsReconciled = report.AllTransactionsBalanced &&
		report.OrganizerLedgerPayableMinor == report.OrganizerSnapshotBalanceMinor
	return report, nil
}

func (r *ledgerRepo) ReconcilePlatform(ctx context.Context) (*domain.ReconciliationReport, error) {
	report := &domain.ReconciliationReport{}

	if err := r.db.WithContext(ctx).Raw(`
		SELECT COUNT(*) FROM (
			SELECT transaction_id
			FROM ledger_entries
			GROUP BY transaction_id
			HAVING SUM(amount_minor) <> 0
		) imbalanced
	`).Scan(&report.ImbalancedTransactionCount).Error; err != nil {
		return nil, fmt.Errorf("check imbalanced ledger transactions: %w", err)
	}
	report.AllTransactionsBalanced = report.ImbalancedTransactionCount == 0

	if err := r.db.WithContext(ctx).Raw(`
		SELECT COALESCE(SUM(amount_minor), 0)
		FROM ledger_entries
		WHERE account_type = ?
	`, string(domain.AccountOrganizerPayable)).Scan(&report.OrganizerLedgerPayableMinor).Error; err != nil {
		return nil, fmt.Errorf("sum platform organizer payable: %w", err)
	}

	if err := r.db.WithContext(ctx).Raw(`
		SELECT COALESCE(SUM(balance_minor), 0)
		FROM organizer_balances
	`).Scan(&report.OrganizerSnapshotBalanceMinor).Error; err != nil {
		return nil, fmt.Errorf("sum organizer balances snapshot: %w", err)
	}

	if err := r.db.WithContext(ctx).Raw(`
		SELECT COALESCE(SUM(amount_minor), 0)
		FROM ledger_entries
		WHERE account_type = ?
	`, string(domain.AccountPlatformRevenue)).Scan(&report.TotalPlatformRevenueMinor).Error; err != nil {
		return nil, fmt.Errorf("sum platform revenue: %w", err)
	}

	report.IsReconciled = report.AllTransactionsBalanced &&
		report.OrganizerLedgerPayableMinor == report.OrganizerSnapshotBalanceMinor
	return report, nil
}

func (r *ledgerRepo) GetOrganizerDashboard(ctx context.Context, organizerID uuid.UUID) (*domain.OrganizerDashboard, error) {
	settings, _ := NewPlatformSettingsRepository(r.db).Get(ctx)
	defaultCur := "ETB"
	rates := domain.DefaultExchangeRates()
	if settings != nil {
		if settings.DefaultCurrency != "" {
			defaultCur = settings.DefaultCurrency
		}
		if len(settings.ExchangeRates) > 0 {
			rates = settings.ExchangeRates
		}
	}

	balances, err := r.ListOrganizerBalances(ctx, organizerID)
	if err != nil {
		return nil, err
	}

	dash := &domain.OrganizerDashboard{
		OrganizerID:      organizerID,
		Currency:         defaultCur,
		CurrencyBalances: make([]domain.CurrencyBalanceSummary, 0, len(balances)),
		Events:           []domain.EventSalesSummary{},
	}
	for _, b := range balances {
		dash.CurrencyBalances = append(dash.CurrencyBalances, domain.CurrencyBalanceSummary{
			Currency:             b.Currency,
			BalanceMinor:         b.BalanceMinor,
			ReservedMinor:        b.ReservedMinor,
			AvailableMinor:       b.Available(),
			LifetimeGrossMinor:   b.LifetimeGrossMinor,
			LifetimeFeesMinor:    b.LifetimeFeesMinor,
			LifetimePayoutsMinor: b.LifetimePayoutsMinor,
		})
		dash.BalanceMinor += domain.ConvertMinor(b.BalanceMinor, b.Currency, defaultCur, rates)
		dash.ReservedMinor += domain.ConvertMinor(b.ReservedMinor, b.Currency, defaultCur, rates)
		dash.AvailableMinor += domain.ConvertMinor(b.Available(), b.Currency, defaultCur, rates)
		dash.LifetimeGrossMinor += domain.ConvertMinor(b.LifetimeGrossMinor, b.Currency, defaultCur, rates)
		dash.LifetimeFeesMinor += domain.ConvertMinor(b.LifetimeFeesMinor, b.Currency, defaultCur, rates)
		dash.LifetimePayoutsMinor += domain.ConvertMinor(b.LifetimePayoutsMinor, b.Currency, defaultCur, rates)
	}
	dash.NetPayableMinor = dash.LifetimeGrossMinor - dash.LifetimeFeesMinor

	type eventCounts struct {
		Total     int64
		Published int64
	}
	var ec eventCounts
	if err := r.db.WithContext(ctx).Raw(`
		SELECT
			COUNT(*) AS total,
			COUNT(*) FILTER (WHERE status = 'published') AS published
		FROM events
		WHERE organizer_id = ?
	`, organizerID).Scan(&ec).Error; err != nil {
		return nil, fmt.Errorf("organizer dashboard events count: %w", err)
	}
	dash.EventsTotal = ec.Total
	dash.EventsPublished = ec.Published

	type bookingStats struct {
		OnlineCount int64
		POSCount    int64
	}
	var bs bookingStats
	if err := r.db.WithContext(ctx).Raw(`
		SELECT
			COUNT(*) FILTER (WHERE b.channel = 'online') AS online_count,
			COUNT(*) FILTER (WHERE b.channel = 'pos') AS pos_count
		FROM bookings b
		JOIN events e ON e.id = b.event_id
		WHERE e.organizer_id = ? AND b.status = 'paid'
	`, organizerID).Scan(&bs).Error; err != nil {
		return nil, fmt.Errorf("organizer dashboard booking stats: %w", err)
	}
	dash.OnlineBookingsCount = bs.OnlineCount
	dash.POSBookingsCount = bs.POSCount

	type ticketStats struct {
		Sold      int64
		CheckedIn int64
	}
	var ts ticketStats
	if err := r.db.WithContext(ctx).Raw(`
		SELECT
			COUNT(*) AS sold,
			COUNT(*) FILTER (WHERE t.status = 'used') AS checked_in
		FROM tickets t
		JOIN events e ON e.id = t.event_id
		WHERE e.organizer_id = ?
	`, organizerID).Scan(&ts).Error; err != nil {
		return nil, fmt.Errorf("organizer dashboard ticket stats: %w", err)
	}
	dash.TicketsSold = ts.Sold
	dash.TicketsCheckedIn = ts.CheckedIn

	type payoutSummary struct {
		PendingCount  int64
		PendingMinor  int64
		ApprovedCount int64
		ApprovedMinor int64
	}
	var pp payoutSummary
	if err := r.db.WithContext(ctx).Raw(`
		SELECT
			COUNT(*) FILTER (WHERE status = 'pending') AS pending_count,
			COALESCE(SUM(amount_minor) FILTER (WHERE status = 'pending'), 0) AS pending_minor,
			COUNT(*) FILTER (WHERE status = 'approved') AS approved_count,
			COALESCE(SUM(amount_minor) FILTER (WHERE status = 'approved'), 0) AS approved_minor
		FROM payout_requests
		WHERE organizer_id = ?
	`, organizerID).Scan(&pp).Error; err != nil {
		return nil, fmt.Errorf("organizer dashboard payouts: %w", err)
	}
	dash.PendingPayoutsCount = pp.PendingCount
	dash.PendingPayoutsMinor = pp.PendingMinor
	dash.ApprovedPayoutsCount = pp.ApprovedCount
	dash.ApprovedPayoutsMinor = pp.ApprovedMinor

	type eventRow struct {
		EventID          uuid.UUID
		Title            string
		Status           string
		StartAt          time.Time
		TicketsTotal     int64
		TicketsSold      int64
		TicketsCheckedIn int64
		OnlineSalesCount int64
		POSSalesCount    int64
		GrossMinor       int64
		FeesMinor        int64
	}
	var evRows []eventRow
	if err := r.db.WithContext(ctx).Raw(`
		SELECT
			e.id AS event_id,
			e.title,
			e.status,
			e.start_at,
			COALESCE((SELECT SUM(tt.quantity_total) FROM ticket_types tt WHERE tt.event_id = e.id), 0) AS tickets_total,
			COALESCE((SELECT COUNT(*) FROM tickets t WHERE t.event_id = e.id), 0) AS tickets_sold,
			COALESCE((SELECT COUNT(*) FROM tickets t WHERE t.event_id = e.id AND t.status = 'used'), 0) AS tickets_checked_in,
			COALESCE((SELECT COUNT(*) FROM bookings b WHERE b.event_id = e.id AND b.status = 'paid' AND b.channel = 'online'), 0) AS online_sales_count,
			COALESCE((SELECT COUNT(*) FROM bookings b WHERE b.event_id = e.id AND b.status = 'paid' AND b.channel = 'pos'), 0) AS pos_sales_count,
			COALESCE((SELECT SUM(b.total_minor) FROM bookings b WHERE b.event_id = e.id AND b.status = 'paid'), 0) AS gross_minor,
			COALESCE((SELECT SUM(b.platform_fee_minor) FROM bookings b WHERE b.event_id = e.id AND b.status = 'paid'), 0) AS fees_minor
		FROM events e
		WHERE e.organizer_id = ?
		ORDER BY e.start_at DESC
	`, organizerID).Scan(&evRows).Error; err != nil {
		return nil, fmt.Errorf("organizer dashboard event breakdown: %w", err)
	}

	for _, er := range evRows {
		dash.Events = append(dash.Events, domain.EventSalesSummary{
			EventID:          er.EventID,
			Title:            er.Title,
			Status:           domain.EventStatus(er.Status),
			StartAt:          er.StartAt,
			TicketsTotal:     er.TicketsTotal,
			TicketsSold:      er.TicketsSold,
			TicketsCheckedIn: er.TicketsCheckedIn,
			OnlineSalesCount: er.OnlineSalesCount,
			POSSalesCount:    er.POSSalesCount,
			GrossMinor:       er.GrossMinor,
			FeesMinor:        er.FeesMinor,
			NetMinor:         er.GrossMinor - er.FeesMinor,
		})
	}

	return dash, nil
}

func (r *ledgerRepo) GetAdminDashboard(ctx context.Context) (*domain.AdminDashboard, error) {
	dash := &domain.AdminDashboard{
		Currency:         "ETB",
		CurrencyBalances: []domain.CurrencyBalanceSummary{},
	}

	settings, _ := NewPlatformSettingsRepository(r.db).Get(ctx)
	rates := domain.DefaultExchangeRates()
	if settings != nil {
		if settings.DefaultCurrency != "" {
			dash.Currency = settings.DefaultCurrency
		}
		if len(settings.ExchangeRates) > 0 {
			rates = settings.ExchangeRates
		}
	}

	_ = r.db.WithContext(ctx).Raw(`SELECT COUNT(*) FROM users WHERE deleted_at IS NULL`).Scan(&dash.TotalUsers).Error

	type orgCounts struct {
		Total    int64
		Pending  int64
		Approved int64
	}
	var oc orgCounts
	if err := r.db.WithContext(ctx).Raw(`
		SELECT
			COUNT(*) AS total,
			COUNT(*) FILTER (WHERE approval_status = 'pending') AS pending,
			COUNT(*) FILTER (WHERE approval_status = 'approved') AS approved
		FROM organizer_profiles
	`).Scan(&oc).Error; err != nil {
		return nil, fmt.Errorf("admin dashboard organizer counts: %w", err)
	}
	dash.TotalOrganizers = oc.Total
	dash.PendingOrganizers = oc.Pending
	dash.ApprovedOrganizers = oc.Approved

	type evCounts struct {
		Total     int64
		Published int64
	}
	var ec evCounts
	if err := r.db.WithContext(ctx).Raw(`
		SELECT
			COUNT(*) AS total,
			COUNT(*) FILTER (WHERE status = 'published') AS published
		FROM events
	`).Scan(&ec).Error; err != nil {
		return nil, fmt.Errorf("admin dashboard event counts: %w", err)
	}
	dash.TotalEvents = ec.Total
	dash.PublishedEvents = ec.Published

	type saleCounts struct {
		TotalPaid  int64
		Online     int64
		POS        int64
		GrossMinor int64
	}
	var sc saleCounts
	if err := r.db.WithContext(ctx).Raw(`
		SELECT
			COUNT(*) AS total_paid,
			COUNT(*) FILTER (WHERE channel = 'online') AS online,
			COUNT(*) FILTER (WHERE channel = 'pos') AS pos,
			COALESCE(SUM(total_minor), 0) AS gross_minor
		FROM bookings
		WHERE status = 'paid'
	`).Scan(&sc).Error; err != nil {
		return nil, fmt.Errorf("admin dashboard sales counts: %w", err)
	}
	dash.TotalPaidBookings = sc.TotalPaid
	dash.OnlineBookingsCount = sc.Online
	dash.POSBookingsCount = sc.POS
	dash.GrossSalesMinor = sc.GrossMinor

	type tkCounts struct {
		Issued    int64
		CheckedIn int64
	}
	var tc tkCounts
	if err := r.db.WithContext(ctx).Raw(`
		SELECT
			COUNT(*) AS issued,
			COUNT(*) FILTER (WHERE status = 'used') AS checked_in
		FROM tickets
	`).Scan(&tc).Error; err != nil {
		return nil, fmt.Errorf("admin dashboard ticket counts: %w", err)
	}
	dash.TicketsIssued = tc.Issued
	dash.TicketsSold = tc.Issued
	dash.TicketsCheckedIn = tc.CheckedIn

	type payoutStats struct {
		PendingCount  int64
		PendingMinor  int64
		ApprovedCount int64
		RejectedCount int64
		ApprovedMinor int64
	}
	var ps payoutStats
	if err := r.db.WithContext(ctx).Raw(`
		SELECT
			COUNT(*) FILTER (WHERE status = 'pending') AS pending_count,
			COALESCE(SUM(amount_minor) FILTER (WHERE status = 'pending'), 0) AS pending_minor,
			COUNT(*) FILTER (WHERE status = 'approved') AS approved_count,
			COUNT(*) FILTER (WHERE status = 'rejected') AS rejected_count,
			COALESCE(SUM(amount_minor) FILTER (WHERE status = 'approved'), 0) AS approved_minor
		FROM payout_requests
	`).Scan(&ps).Error; err != nil {
		return nil, fmt.Errorf("admin dashboard payout stats: %w", err)
	}
	dash.PendingPayoutsCount = ps.PendingCount
	dash.PendingPayoutsMinor = ps.PendingMinor
	dash.ApprovedPayoutsCount = ps.ApprovedCount
	dash.RejectedPayoutsCount = ps.RejectedCount
	dash.ApprovedPayoutsTotalMinor = ps.ApprovedMinor

	recon, err := r.ReconcilePlatform(ctx)
	if err != nil {
		return nil, err
	}
	dash.LedgerReconciled = recon.IsReconciled

	// Per-currency platform balance breakdown & converted totals
	type curBalanceRow struct {
		Currency             string
		BalanceMinor         int64
		ReservedMinor        int64
		LifetimeGrossMinor   int64
		LifetimeFeesMinor    int64
		LifetimePayoutsMinor int64
	}
	var cbRows []curBalanceRow
	if err := r.db.WithContext(ctx).Raw(`
		SELECT
			currency,
			COALESCE(SUM(balance_minor), 0) AS balance_minor,
			COALESCE(SUM(reserved_minor), 0) AS reserved_minor,
			COALESCE(SUM(lifetime_gross_minor), 0) AS lifetime_gross_minor,
			COALESCE(SUM(lifetime_fees_minor), 0) AS lifetime_fees_minor,
			COALESCE(SUM(lifetime_payouts_minor), 0) AS lifetime_payouts_minor
		FROM organizer_balances
		GROUP BY currency
		ORDER BY currency ASC
	`).Scan(&cbRows).Error; err != nil {
		return nil, fmt.Errorf("admin dashboard currency balances: %w", err)
	}

	var convertedGross, convertedFees, convertedPayable int64
	for _, cb := range cbRows {
		dash.CurrencyBalances = append(dash.CurrencyBalances, domain.CurrencyBalanceSummary{
			Currency:             cb.Currency,
			BalanceMinor:         cb.BalanceMinor,
			ReservedMinor:        cb.ReservedMinor,
			AvailableMinor:       cb.BalanceMinor - cb.ReservedMinor,
			LifetimeGrossMinor:   cb.LifetimeGrossMinor,
			LifetimeFeesMinor:    cb.LifetimeFeesMinor,
			LifetimePayoutsMinor: cb.LifetimePayoutsMinor,
		})
		convertedGross += domain.ConvertMinor(cb.LifetimeGrossMinor, cb.Currency, dash.Currency, rates)
		convertedFees += domain.ConvertMinor(cb.LifetimeFeesMinor, cb.Currency, dash.Currency, rates)
		convertedPayable += domain.ConvertMinor(cb.BalanceMinor, cb.Currency, dash.Currency, rates)
	}
	if len(cbRows) > 0 {
		dash.GrossSalesMinor = convertedGross
		dash.PlatformRevenueMinor = convertedFees
		dash.OrganizerPayableMinor = convertedPayable
	} else {
		dash.PlatformRevenueMinor = recon.TotalPlatformRevenueMinor
		dash.OrganizerPayableMinor = recon.OrganizerSnapshotBalanceMinor
	}

	return dash, nil
}

func (r *ledgerRepo) ListAllSales(ctx context.Context, filter domain.AdminSaleFilter) ([]*domain.Booking, int64, error) {
	page, limit := normalizePagination(filter.Page, filter.Limit)
	query := r.db.WithContext(ctx).Model(&model.BookingModel{})
	if filter.OrganizerID != nil {
		query = query.Joins("JOIN events e ON e.id = bookings.event_id").Where("e.organizer_id = ?", *filter.OrganizerID)
	}
	if filter.Channel != "" {
		query = query.Where("bookings.channel = ?", filter.Channel)
	}
	if filter.Status != "" {
		query = query.Where("bookings.status = ?", filter.Status)
	}
	if filter.EventID != nil {
		query = query.Where("bookings.event_id = ?", *filter.EventID)
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("count all sales: %w", err)
	}
	var rows []model.BookingModel
	if err := query.Select("bookings.*").Order("bookings.created_at DESC").Offset((page - 1) * limit).Limit(limit).Find(&rows).Error; err != nil {
		return nil, 0, fmt.Errorf("list all sales: %w", err)
	}
	bookingIDs := make([]uuid.UUID, 0, len(rows))
	for i := range rows {
		bookingIDs = append(bookingIDs, rows[i].ID)
	}
	type ticketAgg struct {
		BookingID uuid.UUID
		Total     int64
		CheckedIn int64
	}
	aggByBooking := make(map[uuid.UUID]ticketAgg)
	if len(bookingIDs) > 0 {
		var aggs []ticketAgg
		if err := r.db.WithContext(ctx).Raw(`
			SELECT
				booking_id,
				COUNT(*) AS total,
				COUNT(*) FILTER (WHERE status = 'used') AS checked_in
			FROM tickets
			WHERE booking_id IN ?
			GROUP BY booking_id
		`, bookingIDs).Scan(&aggs).Error; err == nil {
			for _, a := range aggs {
				aggByBooking[a.BookingID] = a
			}
		}
	}
	out := make([]*domain.Booking, 0, len(rows))
	for i := range rows {
		b := rows[i].ToDomain()
		if agg, ok := aggByBooking[b.ID]; ok {
			b.TicketsTotal = agg.Total
			b.TicketsCheckedIn = agg.CheckedIn
		}
		out = append(out, b)
	}
	return out, total, nil
}

func (r *ledgerRepo) ListPOSSales(ctx context.Context, posUserID *uuid.UUID, eventID *uuid.UUID, page, limit int) ([]*domain.Booking, int64, error) {
	page, limit = normalizePagination(page, limit)
	query := r.db.WithContext(ctx).Model(&model.BookingModel{}).Where("channel = ?", string(domain.ChannelPOS))
	if posUserID != nil {
		query = query.Where("pos_user_id = ?", *posUserID)
	}
	if eventID != nil {
		query = query.Where("event_id = ?", *eventID)
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("count POS sales: %w", err)
	}
	var rows []model.BookingModel
	if err := query.Order("created_at DESC").Offset((page - 1) * limit).Limit(limit).Find(&rows).Error; err != nil {
		return nil, 0, fmt.Errorf("list POS sales: %w", err)
	}
	bookingIDs := make([]uuid.UUID, 0, len(rows))
	for i := range rows {
		bookingIDs = append(bookingIDs, rows[i].ID)
	}
	ticketsByBooking := make(map[uuid.UUID][]*domain.Ticket)
	if len(bookingIDs) > 0 {
		var tModels []model.TicketModel
		if err := r.db.WithContext(ctx).Where("booking_id IN ?", bookingIDs).Order("created_at ASC").Find(&tModels).Error; err == nil {
			for i := range tModels {
				t := tModels[i].ToDomain()
				ticketsByBooking[t.BookingID] = append(ticketsByBooking[t.BookingID], t)
			}
		}
	}
	out := make([]*domain.Booking, 0, len(rows))
	for i := range rows {
		b := rows[i].ToDomain()
		b.Tickets = ticketsByBooking[b.ID]
		out = append(out, b)
	}
	return out, total, nil
}

func (r *ledgerRepo) ListAllEvents(ctx context.Context, status string, page, limit int) ([]*domain.Event, int64, error) {
	page, limit = normalizePagination(page, limit)
	query := r.db.WithContext(ctx).Model(&model.EventModel{})
	if status != "" {
		query = query.Where("status = ?", status)
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("count all events: %w", err)
	}
	var rows []model.EventModel
	if err := query.Order("created_at DESC").Offset((page - 1) * limit).Limit(limit).Find(&rows).Error; err != nil {
		return nil, 0, fmt.Errorf("list all events: %w", err)
	}
	out := make([]*domain.Event, 0, len(rows))
	for i := range rows {
		out = append(out, rows[i].ToDomain())
	}
	return out, total, nil
}

func (r *ledgerRepo) ListAllUsers(ctx context.Context, role string, page, limit int) ([]*domain.User, int64, error) {
	page, limit = normalizePagination(page, limit)
	query := r.db.WithContext(ctx).Model(&model.UserModel{}).Where("deleted_at IS NULL")
	if role != "" {
		query = query.Where("role = ?", role)
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("count all users: %w", err)
	}
	var rows []model.UserModel
	if err := query.Order("created_at DESC").Offset((page - 1) * limit).Limit(limit).Find(&rows).Error; err != nil {
		return nil, 0, fmt.Errorf("list all users: %w", err)
	}
	out := make([]*domain.User, 0, len(rows))
	for i := range rows {
		out = append(out, rows[i].ToDomain())
	}
	return out, total, nil
}

func (r *ledgerRepo) ListEventAttendance(ctx context.Context, eventID uuid.UUID, page, limit int) ([]*domain.AttendanceRecord, int64, error) {
	page, limit = normalizePagination(page, limit)

	var total int64
	if err := r.db.WithContext(ctx).Model(&model.CheckInModel{}).Where("event_id = ?", eventID).Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("count event attendance: %w", err)
	}

	type attRow struct {
		CheckInID     uuid.UUID
		TicketID      uuid.UUID
		TicketNumber  string
		EventID       uuid.UUID
		BookingRef    string
		CustomerName  *string
		CustomerPhone *string
		ScannerID     uuid.UUID
		ScannerName   *string
		ScannerEmail  *string
		Method        string
		CheckedInAt   time.Time
	}
	var rows []attRow
	if err := r.db.WithContext(ctx).Raw(`
		SELECT
			ci.id AS check_in_id,
			ci.ticket_id,
			t.ticket_number,
			ci.event_id,
			b.reference AS booking_ref,
			b.customer_name,
			b.customer_phone,
			ci.scanner_id,
			su.name AS scanner_name,
			su.email AS scanner_email,
			ci.method,
			ci.checked_in_at
		FROM check_ins ci
		JOIN tickets t ON t.id = ci.ticket_id
		JOIN bookings b ON b.id = t.booking_id
		LEFT JOIN users su ON su.id = ci.scanner_id
		WHERE ci.event_id = ?
		ORDER BY ci.checked_in_at DESC
		LIMIT ? OFFSET ?
	`, eventID, limit, (page-1)*limit).Scan(&rows).Error; err != nil {
		return nil, 0, fmt.Errorf("list event attendance: %w", err)
	}

	out := make([]*domain.AttendanceRecord, 0, len(rows))
	for _, row := range rows {
		out = append(out, &domain.AttendanceRecord{
			CheckInID:     row.CheckInID,
			TicketID:      row.TicketID,
			TicketNumber:  row.TicketNumber,
			EventID:       row.EventID,
			BookingRef:    row.BookingRef,
			CustomerName:  row.CustomerName,
			CustomerPhone: row.CustomerPhone,
			ScannerID:     row.ScannerID,
			ScannerName:   row.ScannerName,
			ScannerEmail:  row.ScannerEmail,
			Method:        domain.CheckInMethod(row.Method),
			CheckedInAt:   row.CheckedInAt,
		})
	}
	return out, total, nil
}

func (r *ledgerRepo) ListEventCheckInConflicts(ctx context.Context, eventID uuid.UUID, page, limit int) ([]*domain.CheckInConflictRecord, int64, error) {
	page, limit = normalizePagination(page, limit)

	var total int64
	if err := r.db.WithContext(ctx).Raw(`SELECT COUNT(*) FROM check_in_conflicts WHERE event_id = ?`, eventID).Scan(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("count event check-in conflicts: %w", err)
	}

	type conflictRow struct {
		ID                  uuid.UUID
		TicketID            uuid.UUID
		TicketNumber        string
		EventID             uuid.UUID
		ScannerID           uuid.UUID
		ScannerName         *string
		ScannerEmail        *string
		AttemptedAt         time.Time
		ExistingCheckedInAt *time.Time
		ExistingScannerID   *uuid.UUID
		ExistingScannerName *string
		Reason              string
		CreatedAt           time.Time
	}
	var rows []conflictRow
	if err := r.db.WithContext(ctx).Raw(`
		SELECT
			cc.id,
			cc.ticket_id,
			t.ticket_number,
			cc.event_id,
			cc.scanner_id,
			su.name AS scanner_name,
			su.email AS scanner_email,
			cc.attempted_at,
			cc.existing_checked_in_at,
			cc.existing_scanner_id,
			eu.name AS existing_scanner_name,
			cc.reason,
			cc.created_at
		FROM check_in_conflicts cc
		JOIN tickets t ON t.id = cc.ticket_id
		LEFT JOIN users su ON su.id = cc.scanner_id
		LEFT JOIN users eu ON eu.id = cc.existing_scanner_id
		WHERE cc.event_id = ?
		ORDER BY cc.created_at DESC
		LIMIT ? OFFSET ?
	`, eventID, limit, (page-1)*limit).Scan(&rows).Error; err != nil {
		return nil, 0, fmt.Errorf("list event check-in conflicts: %w", err)
	}

	out := make([]*domain.CheckInConflictRecord, 0, len(rows))
	for _, row := range rows {
		out = append(out, &domain.CheckInConflictRecord{
			ID:                  row.ID,
			TicketID:            row.TicketID,
			TicketNumber:        row.TicketNumber,
			EventID:             row.EventID,
			ScannerID:           row.ScannerID,
			ScannerName:         row.ScannerName,
			ScannerEmail:        row.ScannerEmail,
			AttemptedAt:         row.AttemptedAt,
			ExistingCheckedInAt: row.ExistingCheckedInAt,
			ExistingScannerID:   row.ExistingScannerID,
			ExistingScannerName: row.ExistingScannerName,
			Reason:              row.Reason,
			CreatedAt:           row.CreatedAt,
		})
	}
	return out, total, nil
}

func normalizePagination(page, limit int) (int, int) {
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 20
	}
	return page, limit
}

// --- Refund Request Repository ---

type refundRequestRepo struct {
	db *gorm.DB
}

func NewRefundRequestRepository(db *gorm.DB) domain.RefundRequestRepository {
	return &refundRequestRepo{db: db}
}

func (r *refundRequestRepo) Create(ctx context.Context, req *domain.RefundRequest) error {
	m := model.RefundRequestModel{
		ID:                    req.ID,
		BookingID:             req.BookingID,
		UserID:                req.UserID,
		OrganizerID:           req.OrganizerID,
		AmountMinor:           req.AmountMinor,
		Currency:              req.Currency,
		PlatformFeeKeptMinor:  req.PlatformFeeKeptMinor,
		RefundToAttendeeMinor: req.RefundToAttendeeMinor,
		Status:                string(req.Status),
		AdminNotes:            req.AdminNotes,
		RequestedAt:           req.RequestedAt,
		CreatedAt:             req.CreatedAt,
		UpdatedAt:             req.UpdatedAt,
	}
	if err := r.db.WithContext(ctx).Create(&m).Error; err != nil {
		return fmt.Errorf("failed to create refund request: %w", err)
	}
	*req = *m.ToDomain()
	return nil
}

func (r *refundRequestRepo) FindByID(ctx context.Context, id uuid.UUID) (*domain.RefundRequest, error) {
	var m model.RefundRequestModel
	if err := r.db.WithContext(ctx).Where("id = ?", id).First(&m).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, domain.NewNotFound("refund_request", id)
		}
		return nil, fmt.Errorf("failed to find refund request by id: %w", err)
	}
	return m.ToDomain(), nil
}

func (r *refundRequestRepo) FindByBooking(ctx context.Context, bookingID uuid.UUID) (*domain.RefundRequest, error) {
	var m model.RefundRequestModel
	if err := r.db.WithContext(ctx).Where("booking_id = ?", bookingID).First(&m).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, domain.NewNotFound("refund_request", bookingID)
		}
		return nil, fmt.Errorf("failed to find refund request by booking: %w", err)
	}
	return m.ToDomain(), nil
}

func (r *refundRequestRepo) ListByOrganizer(ctx context.Context, organizerID uuid.UUID, page, limit int) ([]*domain.RefundRequest, int64, error) {
	page, limit = normalizePagination(page, limit)
	query := r.db.WithContext(ctx).Model(&model.RefundRequestModel{}).Where("organizer_id = ?", organizerID)

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("count refund requests: %w", err)
	}

	var rows []model.RefundRequestModel
	if err := query.Order("requested_at DESC").Offset((page - 1) * limit).Limit(limit).Find(&rows).Error; err != nil {
		return nil, 0, fmt.Errorf("list refund requests: %w", err)
	}
	out := make([]*domain.RefundRequest, 0, len(rows))
	for i := range rows {
		out = append(out, rows[i].ToDomain())
	}
	return out, total, nil
}

func (r *refundRequestRepo) ListAll(ctx context.Context, status string, page, limit int) ([]*domain.RefundRequest, int64, error) {
	page, limit = normalizePagination(page, limit)
	query := r.db.WithContext(ctx).Model(&model.RefundRequestModel{})
	if status != "" {
		query = query.Where("status = ?", status)
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("count all refund requests: %w", err)
	}

	var rows []model.RefundRequestModel
	if err := query.Order("requested_at DESC").Offset((page - 1) * limit).Limit(limit).Find(&rows).Error; err != nil {
		return nil, 0, fmt.Errorf("list all refund requests: %w", err)
	}
	out := make([]*domain.RefundRequest, 0, len(rows))
	for i := range rows {
		out = append(out, rows[i].ToDomain())
	}
	return out, total, nil
}

func (r *refundRequestRepo) Update(ctx context.Context, req *domain.RefundRequest) error {
	m := model.RefundRequestModel{
		ID:                    req.ID,
		BookingID:             req.BookingID,
		UserID:                req.UserID,
		OrganizerID:           req.OrganizerID,
		AmountMinor:           req.AmountMinor,
		Currency:              req.Currency,
		PlatformFeeKeptMinor:  req.PlatformFeeKeptMinor,
		RefundToAttendeeMinor: req.RefundToAttendeeMinor,
		Status:                string(req.Status),
		AdminNotes:            req.AdminNotes,
		RequestedAt:           req.RequestedAt,
		ReviewedBy:            req.ReviewedBy,
		ReviewedAt:            req.ReviewedAt,
		UpdatedAt:             req.UpdatedAt,
	}
	if err := r.db.WithContext(ctx).Save(&m).Error; err != nil {
		return fmt.Errorf("failed to update refund request: %w", err)
	}
	*req = *m.ToDomain()
	return nil
}
