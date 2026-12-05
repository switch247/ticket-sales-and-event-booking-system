package domain

import (
	"context"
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

// LedgerEntryDetail enriches a ledger entry with parent transaction metadata.
type LedgerEntryDetail struct {
	ID              uuid.UUID
	TransactionID   uuid.UUID
	TransactionKind LedgerTransactionKind
	SourceType      string
	SourceID        uuid.UUID
	Description     string
	AccountType     LedgerAccount
	OrganizerID     *uuid.UUID
	AmountMinor     int64
	Currency        string
	CreatedAt       time.Time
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

// ReconciliationReport verifies double-entry ledger invariants against snapshots.
type ReconciliationReport struct {
	AllTransactionsBalanced       bool
	ImbalancedTransactionCount    int64
	OrganizerLedgerPayableMinor   int64
	OrganizerSnapshotBalanceMinor int64
	TotalPlatformRevenueMinor     int64
	IsReconciled                  bool
}

// EventSalesSummary aggregates sales and attendance metrics for a single event.
type EventSalesSummary struct {
	EventID          uuid.UUID
	Title            string
	Status           EventStatus
	StartAt          time.Time
	TicketsTotal     int64
	TicketsSold      int64
	TicketsCheckedIn int64
	OnlineSalesCount int64
	POSSalesCount    int64
	GrossMinor       int64
	FeesMinor        int64
	NetMinor         int64
}

// CurrencyBalanceSummary represents an organizer or platform balance snapshot in one currency.
type CurrencyBalanceSummary struct {
	Currency             string
	BalanceMinor         int64
	ReservedMinor        int64
	AvailableMinor       int64
	LifetimeGrossMinor   int64
	LifetimeFeesMinor    int64
	LifetimePayoutsMinor int64
}

// OrganizerDashboard aggregates financial, sales, and attendance KPIs for an organizer.
type OrganizerDashboard struct {
	OrganizerID          uuid.UUID
	Currency             string
	BalanceMinor         int64
	ReservedMinor        int64
	AvailableMinor       int64
	LifetimeGrossMinor   int64
	LifetimeFeesMinor    int64
	NetPayableMinor      int64
	LifetimePayoutsMinor int64
	CurrencyBalances     []CurrencyBalanceSummary
	EventsTotal          int64
	EventsPublished      int64
	TicketsSold          int64
	TicketsCheckedIn     int64
	OnlineBookingsCount  int64
	POSBookingsCount     int64
	PendingPayoutsCount  int64
	PendingPayoutsMinor  int64
	ApprovedPayoutsCount int64
	ApprovedPayoutsMinor int64
	Events               []EventSalesSummary
}

// AdminDashboard aggregates platform-wide KPIs for administrators.
type AdminDashboard struct {
	Currency                  string
	CurrencyBalances          []CurrencyBalanceSummary
	TotalUsers                int64
	TotalOrganizers           int64
	PendingOrganizers         int64
	ApprovedOrganizers        int64
	TotalEvents               int64
	PublishedEvents           int64
	TotalPaidBookings         int64
	OnlineBookingsCount       int64
	POSBookingsCount          int64
	TicketsIssued             int64
	TicketsSold               int64
	TicketsCheckedIn          int64
	GrossSalesMinor           int64
	PlatformRevenueMinor      int64
	OrganizerPayableMinor     int64
	PendingPayoutsCount       int64
	PendingPayoutsMinor       int64
	ApprovedPayoutsCount      int64
	RejectedPayoutsCount      int64
	ApprovedPayoutsTotalMinor int64
	LedgerReconciled          bool
}

// AttendanceRecord represents a checked-in ticket for gate/organizer attendance lists.
type AttendanceRecord struct {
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
	Method        CheckInMethod
	CheckedInAt   time.Time
}

// CheckInConflictRecord represents a duplicate or invalid gate check-in attempt.
type CheckInConflictRecord struct {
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

// AdminSaleFilter filters platform-wide sales listings.
type AdminSaleFilter struct {
	Channel     string
	Status      string
	EventID     *uuid.UUID
	OrganizerID *uuid.UUID
	Page        int
	Limit       int
}

// LedgerRepository provides read/reporting access to balances, ledger entries, and dashboards.
type LedgerRepository interface {
	GetOrganizerBalance(ctx context.Context, organizerID uuid.UUID) (*OrganizerBalance, error)
	ListOrganizerBalances(ctx context.Context, organizerID uuid.UUID) ([]*OrganizerBalance, error)
	ListEntriesByOrganizer(ctx context.Context, organizerID uuid.UUID, page, limit int) ([]*LedgerEntryDetail, int64, error)
	ListAllEntries(ctx context.Context, page, limit int) ([]*LedgerEntryDetail, int64, error)
	ReconcileOrganizer(ctx context.Context, organizerID uuid.UUID) (*ReconciliationReport, error)
	ReconcilePlatform(ctx context.Context) (*ReconciliationReport, error)
	GetOrganizerDashboard(ctx context.Context, organizerID uuid.UUID) (*OrganizerDashboard, error)
	GetAdminDashboard(ctx context.Context) (*AdminDashboard, error)
	ListAllSales(ctx context.Context, filter AdminSaleFilter) ([]*Booking, int64, error)
	ListPOSSales(ctx context.Context, posUserID *uuid.UUID, eventID *uuid.UUID, page, limit int) ([]*Booking, int64, error)
	ListAllEvents(ctx context.Context, status string, page, limit int) ([]*Event, int64, error)
	ListAllUsers(ctx context.Context, role string, page, limit int) ([]*User, int64, error)
	ListEventAttendance(ctx context.Context, eventID uuid.UUID, page, limit int) ([]*AttendanceRecord, int64, error)
	ListEventCheckInConflicts(ctx context.Context, eventID uuid.UUID, page, limit int) ([]*CheckInConflictRecord, int64, error)
}

// RefundApprovalResult holds the domain entities produced when approving a refund request.
type RefundApprovalResult struct {
	Refund           *RefundRequest
	Booking          *Booking
	Event            *Event
	RefundToAttendee int64
	PlatformFeeKept  int64
}

// FinanceTxRepository encapsulates atomic multi-table finance and refund transactions.
type FinanceTxRepository interface {
	CreatePayoutRequestTx(ctx context.Context, organizerID, payoutAccountID uuid.UUID, amountMinor int64, defaultCurrency string, idempotencyKey *string) (*PayoutRequest, error)
	CancelPayoutRequestTx(ctx context.Context, organizerID, requestID uuid.UUID) (*PayoutRequest, error)
	ApprovePayoutRequestTx(ctx context.Context, adminID, requestID uuid.UUID, payoutFeeBPS int, notes *string) (*PayoutRequest, error)
	StartPayoutProcessingTx(ctx context.Context, adminID, requestID uuid.UUID, notes *string) (*PayoutRequest, error)
	FinalizePayoutApprovedTx(ctx context.Context, requestID uuid.UUID, payoutFeeBPS int, disbursementRef string) (*PayoutRequest, error)
	FailPayoutProcessingTx(ctx context.Context, requestID uuid.UUID, failureReason string) (*PayoutRequest, error)
	RejectPayoutRequestTx(ctx context.Context, adminID, requestID uuid.UUID, notes *string) (*PayoutRequest, error)
	ApproveRefundRequestTx(ctx context.Context, adminID, requestID uuid.UUID, notes *string) (*RefundApprovalResult, error)
	RejectRefundRequestTx(ctx context.Context, adminID, requestID uuid.UUID, notes *string) (*RefundRequest, error)
}
