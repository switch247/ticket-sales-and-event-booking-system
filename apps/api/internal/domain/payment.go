package domain

import (
	"time"

	"github.com/google/uuid"
)

// PaymentMethod distinguishes simulated online payment from cash at a POS.
type PaymentMethod string

const (
	PaymentOnline PaymentMethod = "online"
	PaymentCash   PaymentMethod = "cash"
)

// PaymentStatus tracks a payment attempt.
type PaymentStatus string

const (
	PaymentPending   PaymentStatus = "pending"
	PaymentSucceeded PaymentStatus = "succeeded"
	PaymentFailed    PaymentStatus = "failed"
	PaymentRefunded  PaymentStatus = "refunded"
)

// Payment is an immutable record of a payment attempt.
type Payment struct {
	ID             uuid.UUID
	BookingID      uuid.UUID
	Method         PaymentMethod
	Status         PaymentStatus
	AmountMinor    int64
	Currency       string
	Provider       string
	IdempotencyKey *string
	FailureReason  *string
	PaidAt         *time.Time
	CreatedAt      time.Time
	UpdatedAt      time.Time
}
