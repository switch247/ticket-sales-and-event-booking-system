package domain

import (
	"context"
	"strings"
	"time"

	"github.com/google/uuid"
)

// PlatformSettings is the singleton configuration row owned by the administrator.
type PlatformSettings struct {
	ID                      int16
	DefaultCurrency         string
	PlatformFeeBPS          int
	PayoutFeeBPS            int
	Timezone                string
	SupportEmail            *string
	PayoutAccountSchema     map[string]any
	RefundEnabledForOnline  bool
	RefundEnabledForPOS     bool
	RefundMinTakePercentBPS int
	POSCanScan              bool
	ExchangeRates           map[string]float64
	UpdatedBy               *uuid.UUID
	UpdatedAt               time.Time
}

// DefaultExchangeRates returns baseline conversion rates relative to ETB (1 <CURRENCY> = X ETB).
func DefaultExchangeRates() map[string]float64 {
	return map[string]float64{
		"ETB": 1.0,
		"USD": 168.0,
		"EUR": 190.0,
		"GBP": 215.0,
	}
}

// ConvertMinor converts an integer minor-unit amount from fromCurrency to toCurrency
// using the configured rates map (rates relative to base currency, e.g. ETB = 1.0).
func ConvertMinor(amountMinor int64, fromCurrency, toCurrency string, rates map[string]float64) int64 {
	from := strings.ToUpper(strings.TrimSpace(fromCurrency))
	to := strings.ToUpper(strings.TrimSpace(toCurrency))
	if amountMinor == 0 || from == "" || to == "" || from == to {
		return amountMinor
	}
	fromRate := rates[from]
	toRate := rates[to]
	if fromRate <= 0 || toRate <= 0 {
		return amountMinor
	}
	converted := float64(amountMinor) * (fromRate / toRate)
	if converted >= 0 {
		return int64(converted + 0.5)
	}
	return int64(converted - 0.5)
}

// CalculateFee returns the integer platform fee for a gross amount.
// It uses half-up rounding on minor units and never returns a float.
func CalculateFee(grossMinor int64, feeBPS int) int64 {
	if grossMinor <= 0 || feeBPS <= 0 {
		return 0
	}
	// round((gross * bps) / 10000)
	numerator := grossMinor * int64(feeBPS)
	denominator := int64(10000)
	return (numerator + denominator/2) / denominator
}

// ResolveInstitution validates an institution code against the configured
// platform_settings.payout_account_schema ("banks" for bank, "wallets" for wallet)
// and returns the canonical institution name.
func (s *PlatformSettings) ResolveInstitution(accountType PayoutAccountType, code string) (string, bool) {
	if s == nil || s.PayoutAccountSchema == nil {
		return "", false
	}
	sourceKey := "banks"
	if accountType == PayoutAccountTypeWallet {
		sourceKey = "wallets"
	}
	rawList, ok := s.PayoutAccountSchema[sourceKey]
	if !ok {
		return "", false
	}
	items, ok := rawList.([]any)
	if !ok {
		return "", false
	}
	target := strings.ToLower(strings.TrimSpace(code))
	for _, item := range items {
		m, ok := item.(map[string]any)
		if !ok {
			continue
		}
		itemCode, _ := m["code"].(string)
		itemName, _ := m["name"].(string)
		if strings.ToLower(strings.TrimSpace(itemCode)) == target && target != "" {
			return itemName, true
		}
	}
	return "", false
}

// PlatformSettingsRepository manages the singleton platform configuration row.
type PlatformSettingsRepository interface {
	Get(ctx context.Context) (*PlatformSettings, error)
	Update(ctx context.Context, settings *PlatformSettings) error
}

// DefaultPayoutAccountSchema returns the default Ethiopian bank and mobile wallet schema
// matching migration 000008_payout_account_types.
func DefaultPayoutAccountSchema() map[string]any {
	return map[string]any{
		"version": 1,
		"types": []any{
			map[string]any{
				"value":              "bank",
				"label":              "Bank account",
				"institution_source": "banks",
				"fields": []any{
					map[string]any{"key": "bank_code", "label": "Bank", "type": "select", "required": true},
					map[string]any{"key": "account_name", "label": "Account holder name", "type": "text", "required": true},
					map[string]any{"key": "account_number", "label": "Account number", "type": "text", "required": true},
				},
			},
			map[string]any{
				"value":              "wallet",
				"label":              "Mobile wallet",
				"institution_source": "wallets",
				"fields": []any{
					map[string]any{"key": "provider_code", "label": "Wallet provider", "type": "select", "required": true},
					map[string]any{"key": "account_name", "label": "Wallet holder name", "type": "text", "required": true},
					map[string]any{"key": "account_number", "label": "Wallet number", "type": "text", "required": true},
				},
			},
		},
		"banks": []any{
			map[string]any{"code": "cbe", "name": "Commercial Bank of Ethiopia"},
			map[string]any{"code": "awash", "name": "Awash Bank"},
			map[string]any{"code": "dashen", "name": "Dashen Bank"},
			map[string]any{"code": "abyssinia", "name": "Bank of Abyssinia"},
			map[string]any{"code": "wegagen", "name": "Wegagen Bank"},
			map[string]any{"code": "united", "name": "United Bank"},
			map[string]any{"code": "nib", "name": "Nib International Bank"},
			map[string]any{"code": "coop_oromia", "name": "Cooperative Bank of Oromia"},
			map[string]any{"code": "lion", "name": "Lion International Bank"},
			map[string]any{"code": "zemen", "name": "Zemen Bank"},
			map[string]any{"code": "berhan", "name": "Berhan Bank"},
			map[string]any{"code": "abay", "name": "Abay Bank"},
			map[string]any{"code": "addis", "name": "Addis International Bank"},
			map[string]any{"code": "enat", "name": "Enat Bank"},
			map[string]any{"code": "hijra", "name": "Hijra Bank"},
			map[string]any{"code": "amhara", "name": "Amhara Bank"},
		},
		"wallets": []any{
			map[string]any{"code": "telebirr", "name": "Telebirr"},
			map[string]any{"code": "cbebirr", "name": "CBE Birr"},
			map[string]any{"code": "amole", "name": "Amole"},
			map[string]any{"code": "mpesa", "name": "M-Pesa"},
			map[string]any{"code": "ebirr", "name": "eBirr"},
		},
	}
}
