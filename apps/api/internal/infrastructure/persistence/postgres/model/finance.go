package model

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"time"

	"github.com/switch247/ticket-sales-and-event-booking-system/api/internal/domain"
	"github.com/google/uuid"
)

// JSONMap persists map[string]any into PostgreSQL JSONB columns.
type JSONMap map[string]any

func (j JSONMap) Value() (driver.Value, error) {
	if j == nil {
		return "{}", nil
	}
	b, err := json.Marshal(j)
	if err != nil {
		return nil, err
	}
	return string(b), nil
}

func (j *JSONMap) Scan(value any) error {
	if value == nil {
		*j = map[string]any{}
		return nil
	}
	var bytes []byte
	switch v := value.(type) {
	case []byte:
		bytes = v
	case string:
		bytes = []byte(v)
	default:
		return fmt.Errorf("unsupported JSONMap scan type %T", value)
	}
	if len(bytes) == 0 {
		*j = map[string]any{}
		return nil
	}
	var out map[string]any
	if err := json.Unmarshal(bytes, &out); err != nil {
		// Handle legacy '[]' empty array gracefully
		*j = map[string]any{}
		return nil
	}
	*j = out
	return nil
}

// PlatformSettingsModel maps to platform_settings.
type PlatformSettingsModel struct {
	ID                      int16      `gorm:"type:smallint;primaryKey;default:1"`
	DefaultCurrency         string     `gorm:"type:char(3);not null;default:'ETB'"`
	PlatformFeeBPS          int        `gorm:"column:platform_fee_bps;type:integer;not null;default:500"`
	PayoutFeeBPS            int        `gorm:"column:payout_fee_bps;type:integer;not null;default:0"`
	Timezone                string     `gorm:"type:varchar(64);not null;default:'Africa/Addis_Ababa'"`
	SupportEmail            *string    `gorm:"type:varchar(255)"`
	PayoutAccountSchema     JSONMap    `gorm:"column:payout_account_schema;type:jsonb;not null"`
	RefundEnabledForOnline  bool       `gorm:"column:refund_enabled_for_online;not null;default:true"`
	RefundEnabledForPOS     bool       `gorm:"column:refund_enabled_for_pos;not null;default:false"`
	RefundMinTakePercentBPS int        `gorm:"column:refund_min_take_percent_bps;type:integer;not null;default:500"`
	POSCanScan              bool       `gorm:"column:pos_can_scan;not null;default:false"`
	ExchangeRates           JSONMap    `gorm:"column:exchange_rates;type:jsonb;not null"`
	UpdatedBy               *uuid.UUID `gorm:"type:uuid"`
	UpdatedAt               time.Time  `gorm:"type:timestamptz;not null"`
}

func (PlatformSettingsModel) TableName() string {
	return "platform_settings"
}

func (m *PlatformSettingsModel) ToDomain() *domain.PlatformSettings {
	if m == nil {
		return nil
	}
	schema := map[string]any{}
	if m.PayoutAccountSchema != nil {
		schema = map[string]any(m.PayoutAccountSchema)
	}
	rates := domain.DefaultExchangeRates()
	if len(m.ExchangeRates) > 0 {
		parsed := make(map[string]float64, len(m.ExchangeRates))
		for k, v := range m.ExchangeRates {
			if num, ok := v.(float64); ok && num > 0 {
				parsed[k] = num
			}
		}
		if len(parsed) > 0 {
			rates = parsed
		}
	}
	return &domain.PlatformSettings{
		ID:                      m.ID,
		DefaultCurrency:         m.DefaultCurrency,
		PlatformFeeBPS:          m.PlatformFeeBPS,
		PayoutFeeBPS:            m.PayoutFeeBPS,
		Timezone:                m.Timezone,
		SupportEmail:            m.SupportEmail,
		PayoutAccountSchema:     schema,
		RefundEnabledForOnline:  m.RefundEnabledForOnline,
		RefundEnabledForPOS:     m.RefundEnabledForPOS,
		RefundMinTakePercentBPS: m.RefundMinTakePercentBPS,
		POSCanScan:              m.POSCanScan,
		ExchangeRates:           rates,
		UpdatedBy:               m.UpdatedBy,
		UpdatedAt:               m.UpdatedAt,
	}
}

// PayoutAccountModel maps to payout_accounts.
type PayoutAccountModel struct {
	ID                     uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	OrganizerID            uuid.UUID `gorm:"type:uuid;not null;index"`
	AccountType            string    `gorm:"type:varchar(20);not null;default:'bank'"`
	Label                  string    `gorm:"type:varchar(120);not null"`
	AccountName            string    `gorm:"type:varchar(200);not null"`
	AccountNumberEncrypted string    `gorm:"type:text;not null"`
	AccountNumberLast4     string    `gorm:"type:char(4);not null"`
	BankCode               *string   `gorm:"type:varchar(40)"`
	BankName               *string   `gorm:"type:varchar(120)"`
	Details                JSONMap   `gorm:"type:jsonb;not null"`
	IsDefault              bool      `gorm:"not null;default:false"`
	Status                 string    `gorm:"type:varchar(20);not null;default:'active'"`
	CreatedAt              time.Time `gorm:"type:timestamptz;not null"`
	UpdatedAt              time.Time `gorm:"type:timestamptz;not null"`
}

func (PayoutAccountModel) TableName() string {
	return "payout_accounts"
}

func (m *PayoutAccountModel) ToDomain() *domain.PayoutAccount {
	if m == nil {
		return nil
	}
	details := map[string]any{}
	if m.Details != nil {
		details = map[string]any(m.Details)
	}
	return &domain.PayoutAccount{
		ID:                     m.ID,
		OrganizerID:            m.OrganizerID,
		AccountType:            domain.PayoutAccountType(m.AccountType),
		Label:                  m.Label,
		AccountName:            m.AccountName,
		AccountNumberEncrypted: m.AccountNumberEncrypted,
		AccountNumberLast4:     m.AccountNumberLast4,
		BankCode:               m.BankCode,
		BankName:               m.BankName,
		Details:                details,
		IsDefault:              m.IsDefault,
		Status:                 domain.PayoutAccountStatus(m.Status),
		CreatedAt:              m.CreatedAt,
		UpdatedAt:              m.UpdatedAt,
	}
}

func FromDomainPayoutAccount(a *domain.PayoutAccount) *PayoutAccountModel {
	if a == nil {
		return nil
	}
	details := JSONMap(a.Details)
	if details == nil {
		details = JSONMap{}
	}
	return &PayoutAccountModel{
		ID:                     a.ID,
		OrganizerID:            a.OrganizerID,
		AccountType:            string(a.AccountType),
		Label:                  a.Label,
		AccountName:            a.AccountName,
		AccountNumberEncrypted: a.AccountNumberEncrypted,
		AccountNumberLast4:     a.AccountNumberLast4,
		BankCode:               a.BankCode,
		BankName:               a.BankName,
		Details:                details,
		IsDefault:              a.IsDefault,
		Status:                 string(a.Status),
		CreatedAt:              a.CreatedAt,
		UpdatedAt:              a.UpdatedAt,
	}
}

// PayoutRequestModel maps to payout_requests.
type PayoutRequestModel struct {
	ID              uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	OrganizerID     uuid.UUID  `gorm:"type:uuid;not null;index"`
	PayoutAccountID uuid.UUID  `gorm:"type:uuid;not null"`
	AmountMinor     int64      `gorm:"type:bigint;not null"`
	Currency        string     `gorm:"type:char(3);not null;default:'ETB'"`
	Status          string     `gorm:"type:varchar(20);not null;default:'pending';index"`
	AdminNotes      *string    `gorm:"type:text"`
	DisbursementRef *string    `gorm:"type:varchar(120)"`
	FailureReason   *string    `gorm:"type:text"`
	RequestedAt     time.Time  `gorm:"type:timestamptz;not null"`
	ReviewedBy      *uuid.UUID `gorm:"type:uuid"`
	ReviewedAt      *time.Time `gorm:"type:timestamptz"`
	IdempotencyKey  *string    `gorm:"type:varchar(120);uniqueIndex"`
	CreatedAt       time.Time  `gorm:"type:timestamptz;not null"`
	UpdatedAt       time.Time  `gorm:"type:timestamptz;not null"`
}

func (PayoutRequestModel) TableName() string {
	return "payout_requests"
}

func (m *PayoutRequestModel) ToDomain() *domain.PayoutRequest {
	if m == nil {
		return nil
	}
	return &domain.PayoutRequest{
		ID:              m.ID,
		OrganizerID:     m.OrganizerID,
		PayoutAccountID: m.PayoutAccountID,
		AmountMinor:     m.AmountMinor,
		Currency:        m.Currency,
		Status:          domain.PayoutStatus(m.Status),
		AdminNotes:      m.AdminNotes,
		DisbursementRef: m.DisbursementRef,
		FailureReason:   m.FailureReason,
		RequestedAt:     m.RequestedAt,
		ReviewedBy:      m.ReviewedBy,
		ReviewedAt:      m.ReviewedAt,
		IdempotencyKey:  m.IdempotencyKey,
		CreatedAt:       m.CreatedAt,
		UpdatedAt:       m.UpdatedAt,
	}
}

// LedgerTransactionModel maps to ledger_transactions.
type LedgerTransactionModel struct {
	ID          uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	Kind        string    `gorm:"type:varchar(20);not null"`
	SourceType  string    `gorm:"type:varchar(40);not null"`
	SourceID    uuid.UUID `gorm:"type:uuid;not null"`
	Description string    `gorm:"type:text;not null;default:''"`
	CreatedAt   time.Time `gorm:"type:timestamptz;not null"`
}

func (LedgerTransactionModel) TableName() string {
	return "ledger_transactions"
}

// LedgerEntryModel maps to ledger_entries.
type LedgerEntryModel struct {
	ID            uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	TransactionID uuid.UUID  `gorm:"type:uuid;not null;index"`
	AccountType   string     `gorm:"type:varchar(30);not null;index"`
	OrganizerID   *uuid.UUID `gorm:"type:uuid;index"`
	AmountMinor   int64      `gorm:"type:bigint;not null"`
	Currency      string     `gorm:"type:char(3);not null;default:'ETB'"`
	CreatedAt     time.Time  `gorm:"type:timestamptz;not null"`
}

func (LedgerEntryModel) TableName() string {
	return "ledger_entries"
}

// OrganizerBalanceModel maps to organizer_balances.
type OrganizerBalanceModel struct {
	OrganizerID          uuid.UUID `gorm:"type:uuid;primaryKey"`
	Currency             string    `gorm:"type:char(3);primaryKey;not null;default:'ETB'"`
	BalanceMinor         int64     `gorm:"type:bigint;not null;default:0"`
	ReservedMinor        int64     `gorm:"type:bigint;not null;default:0"`
	LifetimeGrossMinor   int64     `gorm:"type:bigint;not null;default:0"`
	LifetimeFeesMinor    int64     `gorm:"type:bigint;not null;default:0"`
	LifetimePayoutsMinor int64     `gorm:"type:bigint;not null;default:0"`
	UpdatedAt            time.Time `gorm:"type:timestamptz;not null"`
}

func (OrganizerBalanceModel) TableName() string {
	return "organizer_balances"
}

func (m *OrganizerBalanceModel) ToDomain() *domain.OrganizerBalance {
	if m == nil {
		return nil
	}
	return &domain.OrganizerBalance{
		OrganizerID:          m.OrganizerID,
		Currency:             m.Currency,
		BalanceMinor:         m.BalanceMinor,
		ReservedMinor:        m.ReservedMinor,
		LifetimeGrossMinor:   m.LifetimeGrossMinor,
		LifetimeFeesMinor:    m.LifetimeFeesMinor,
		LifetimePayoutsMinor: m.LifetimePayoutsMinor,
		UpdatedAt:            m.UpdatedAt,
	}
}
