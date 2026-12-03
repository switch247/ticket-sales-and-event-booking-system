package domain

import (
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
