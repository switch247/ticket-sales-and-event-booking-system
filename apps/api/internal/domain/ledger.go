package domain

import (
	"time"

	"github.com/google/uuid"
)

// LedgerAccount identifies the financial side of a double-entry posting.
type LedgerAccount string

const (
	AccountOrganizerPayable LedgerAccount = "organizer_payable"
	AccountPlatformRevenue  LedgerAccount = "platform_revenue"
	AccountOnlineClearing   LedgerAccount = "online_clearing"
	AccountCashClearing     LedgerAccount = "cash_clearing"
	AccountPayoutClearing   LedgerAccount = "payout_clearing"
)

// LedgerTransactionKind classifies a financial event.
type LedgerTransactionKind string

const (
	LedgerSale       LedgerTransactionKind = "sale"
	LedgerPayout     LedgerTransactionKind = "payout"
	LedgerRefund     LedgerTransactionKind = "refund"
	LedgerAdjustment LedgerTransactionKind = "adjustment"
)

// LedgerTransaction groups balanced entries produced by one business event.
type LedgerTransaction struct {
	ID          uuid.UUID
	Kind        LedgerTransactionKind
	SourceType  string
	SourceID    uuid.UUID
	Description string
	CreatedAt   time.Time
}

// LedgerEntry is one signed side of a ledger transaction.
// Positive amounts credit the account; negative amounts debit it.
type LedgerEntry struct {
	ID            uuid.UUID
	TransactionID uuid.UUID
	AccountType   LedgerAccount
	OrganizerID   *uuid.UUID
	AmountMinor   int64
	Currency      string
	CreatedAt     time.Time
}

// OrganizerBalance is a transactionally-maintained snapshot of an organizer's ledger.
type OrganizerBalance struct {
	OrganizerID          uuid.UUID
	Currency             string
	BalanceMinor         int64
	ReservedMinor        int64
	LifetimeGrossMinor   int64
	LifetimeFeesMinor    int64
	LifetimePayoutsMinor int64
	UpdatedAt            time.Time
}

// Available returns funds not already reserved by pending payout requests.
func (b *OrganizerBalance) Available() int64 {
	return b.BalanceMinor - b.ReservedMinor
}
