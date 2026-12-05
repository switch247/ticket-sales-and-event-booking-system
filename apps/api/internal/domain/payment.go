package domain

import (
	"context"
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

// SimulatedPaymentOutcome allows deterministic testing of payment gateway responses.
type SimulatedPaymentOutcome string

const (
	OutcomeSucceed           SimulatedPaymentOutcome = "succeed"
	OutcomeDeclined          SimulatedPaymentOutcome = "declined"
	OutcomeInsufficientFunds SimulatedPaymentOutcome = "insufficient_funds"
	OutcomeTimeout           SimulatedPaymentOutcome = "timeout"
	OutcomeNetworkError      SimulatedPaymentOutcome = "network_error"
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

// ChargeRequest describes an authorization/capture request sent to a PaymentGateway.
type ChargeRequest struct {
	BookingID        uuid.UUID               `json:"booking_id"`
	BookingReference string                  `json:"booking_reference"`
	AmountMinor      int64                   `json:"amount_minor"`
	Currency         string                  `json:"currency"`
	Method           PaymentMethod           `json:"method"`
	Provider         string                  `json:"provider"`
	IdempotencyKey   string                  `json:"idempotency_key,omitempty"`
	PayerPhone       string                  `json:"payer_phone,omitempty"`
	SimulateOutcome  SimulatedPaymentOutcome `json:"simulate_outcome,omitempty"`
	ReturnURL        string                  `json:"return_url,omitempty"`
}

// ChargeResult is the provider outcome returned by a PaymentGateway.
type ChargeResult struct {
	Status            PaymentStatus `json:"status"`
	Provider          string        `json:"provider"`
	ProviderReference string        `json:"provider_reference"`
	CheckoutURL       string        `json:"checkout_url,omitempty"`
	FailureCode       string        `json:"failure_code,omitempty"`
	FailureReason     string        `json:"failure_reason,omitempty"`
	ProcessedAt       time.Time     `json:"processed_at"`
}

// DisburseRequest describes an outbound payout transfer to an organizer's account.
type DisburseRequest struct {
	PayoutRequestID uuid.UUID `json:"payout_request_id"`
	AmountMinor     int64     `json:"amount_minor"`
	Currency        string    `json:"currency"`
	Provider        string    `json:"provider"`
	SimulateOutcome string    `json:"simulate_outcome,omitempty"`
}

// DisburseResult is the provider outcome for an outbound payout disbursement.
type DisburseResult struct {
	Succeeded         bool      `json:"succeeded"`
	ProviderReference string    `json:"provider_reference"`
	FailureReason     string    `json:"failure_reason,omitempty"`
	ProcessedAt       time.Time `json:"processed_at"`
}

// PaymentGateway abstracts payment execution so the in-process simulator can be
// replaced with an external HTTP mock or live Ethiopian gateway (Telebirr, Chapa, CBE Birr)
// without changing booking business logic.
type PaymentGateway interface {
	Charge(ctx context.Context, req ChargeRequest) (*ChargeResult, error)
	Disburse(ctx context.Context, req DisburseRequest) (*DisburseResult, error)
}

// PaymentRepository provides read/write access to payment attempts.
type PaymentRepository interface {
	ListByBooking(ctx context.Context, bookingID uuid.UUID) ([]*Payment, error)
	FindByIdempotencyKey(ctx context.Context, key string) (*Payment, error)
}
