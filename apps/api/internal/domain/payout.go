package domain

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
)

// PayoutAccountType distinguishes bank accounts from mobile wallets.
type PayoutAccountType string

const (
	PayoutAccountTypeBank   PayoutAccountType = "bank"
	PayoutAccountTypeWallet PayoutAccountType = "wallet"
)

func (t PayoutAccountType) IsValid() bool {
	return t == PayoutAccountTypeBank || t == PayoutAccountTypeWallet
}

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
	AccountType            PayoutAccountType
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
	PayoutPending    PayoutStatus = "pending"
	PayoutProcessing PayoutStatus = "processing"
	PayoutApproved   PayoutStatus = "approved"
	PayoutRejected   PayoutStatus = "rejected"
	PayoutCancelled  PayoutStatus = "cancelled"
	PayoutFailed     PayoutStatus = "failed"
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
	DisbursementRef *string
	FailureReason   *string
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

// RefundStatus tracks an attendee refund request.
type RefundStatus string

const (
	RefundPending   RefundStatus = "pending"
	RefundApproved  RefundStatus = "approved"
	RefundRejected  RefundStatus = "rejected"
	RefundCancelled RefundStatus = "cancelled"
)

// RefundRequest is an attendee request to refund a paid booking.
type RefundRequest struct {
	ID                    uuid.UUID
	BookingID             uuid.UUID
	UserID                uuid.UUID
	OrganizerID           uuid.UUID
	AmountMinor           int64
	Currency              string
	PlatformFeeKeptMinor  int64
	RefundToAttendeeMinor int64
	Status                RefundStatus
	AdminNotes            *string
	RequestedAt           time.Time
	ReviewedBy            *uuid.UUID
	ReviewedAt            *time.Time
	CreatedAt             time.Time
	UpdatedAt             time.Time
}

// RefundRequestRepository is the persistence contract for refund requests.
type RefundRequestRepository interface {
	Create(ctx context.Context, request *RefundRequest) error
	FindByID(ctx context.Context, id uuid.UUID) (*RefundRequest, error)
	FindByBooking(ctx context.Context, bookingID uuid.UUID) (*RefundRequest, error)
	ListByOrganizer(ctx context.Context, organizerID uuid.UUID, page, limit int) ([]*RefundRequest, int64, error)
	ListAll(ctx context.Context, status string, page, limit int) ([]*RefundRequest, int64, error)
	Update(ctx context.Context, request *RefundRequest) error
}

// PayoutRepository is the persistence contract for payout accounts and requests.
type PayoutRepository interface {
	CreateAccount(ctx context.Context, account *PayoutAccount) error
	FindAccountByID(ctx context.Context, id uuid.UUID) (*PayoutAccount, error)
	ListAccounts(ctx context.Context, organizerID uuid.UUID) ([]*PayoutAccount, error)
	DeactivateAccount(ctx context.Context, organizerID, accountID uuid.UUID) error
	CreateRequest(ctx context.Context, request *PayoutRequest) error
	FindRequestByID(ctx context.Context, id uuid.UUID) (*PayoutRequest, error)
	FindRequestByIdempotencyKey(ctx context.Context, key string) (*PayoutRequest, error)
	ListRequestsByOrganizer(ctx context.Context, organizerID uuid.UUID, page, limit int) ([]*PayoutRequest, int64, error)
	ListAllRequests(ctx context.Context, status string, page, limit int) ([]*PayoutRequest, int64, error)
}
