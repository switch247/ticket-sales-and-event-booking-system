package domain

import (
	"context"
	"strings"
	"time"

	"github.com/google/uuid"
)

// PlatformSettings is the singleton configuration row owned by the administrator.
type PlatformSettings struct {
	ID                  int16
	DefaultCurrency     string
	PlatformFeeBPS      int
	PayoutFeeBPS        int
	Timezone            string
	SupportEmail        *string
	PayoutAccountSchema map[string]any
	UpdatedBy           *uuid.UUID
	UpdatedAt           time.Time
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
