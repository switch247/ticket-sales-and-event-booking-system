package domain

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
)

// PayoutAccountStatus controls whether an account can receive payouts.
type PayoutAccountStatus string

const (
	PayoutAccountActive   PayoutAccountStatus = "active"
	PayoutAccountInactive PayoutAccountStatus = "inactive"
)

// PayoutAccount is an organizer-owned destination for payout requests.
// Account fields are configurable; sensitive values are stored encrypted.
type PayoutAccount struct {
	ID                     uuid.UUID
	OrganizerID            uuid.UUID
	Label                  string
	AccountName            string
	AccountNumberEncrypted string
	AccountNumberLast4     string
	BankCode               *string
	BankName               *string
	Details                map[string]any
	IsDefault              bool
	Status                 PayoutAccountStatus
	CreatedAt              time.Time
	UpdatedAt              time.Time
}

// PayoutStatus tracks an organizer payout request.
type PayoutStatus string

const (
	PayoutPending   PayoutStatus = "pending"
	PayoutApproved  PayoutStatus = "approved"
	PayoutRejected  PayoutStatus = "rejected"
	PayoutCancelled PayoutStatus = "cancelled"
)

// PayoutRequest is an organizer request to withdraw available balance.
type PayoutRequest struct {
	ID              uuid.UUID
	OrganizerID     uuid.UUID
	PayoutAccountID uuid.UUID
	AmountMinor     int64
	Currency        string
	Status          PayoutStatus
	AdminNotes      *string
	RequestedAt     time.Time
	ReviewedBy      *uuid.UUID
	ReviewedAt      *time.Time
	IdempotencyKey  *string
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

// ValidateAmount checks the requested payout amount.
func (p *PayoutRequest) ValidateAmount(availableMinor int64) error {
	if p.AmountMinor <= 0 {
		return NewBadRequest("payout amount must be greater than zero")
	}
	if p.AmountMinor > availableMinor {
		return NewConflict("payout", "requested amount exceeds available balance")
	}
	return nil
}

// ErrPayoutNotPending indicates an operation on a non-pending payout.
var ErrPayoutNotPending = errors.New("payout request is no longer pending")

// PayoutRepository is the persistence contract for payout accounts and requests.
type PayoutRepository interface {
	CreateAccount(ctx context.Context, account *PayoutAccount) error
	ListAccounts(ctx context.Context, organizerID uuid.UUID) ([]*PayoutAccount, error)
	CreateRequest(ctx context.Context, request *PayoutRequest) error
	FindRequestByID(ctx context.Context, id uuid.UUID) (*PayoutRequest, error)
	ListRequestsByOrganizer(ctx context.Context, organizerID uuid.UUID, page, limit int) ([]*PayoutRequest, int64, error)
	ListAllRequests(ctx context.Context, page, limit int) ([]*PayoutRequest, int64, error)
}
