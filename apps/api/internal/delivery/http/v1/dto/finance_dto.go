package dto

import (
	"time"

	"github.com/google/uuid"
	"github.com/switch247/ticket-sales-and-event-booking-system/api/internal/domain"
)

// PlatformSettingsResponse represents platform configuration returned to admins/clients.
type PlatformSettingsResponse struct {
	DefaultCurrency         string             `json:"default_currency"`
	PlatformFeeBPS          int                `json:"platform_fee_bps"`
	PayoutFeeBPS            int                `json:"payout_fee_bps"`
	Timezone                string             `json:"timezone"`
	SupportEmail            *string            `json:"support_email,omitempty"`
	PayoutAccountSchema     map[string]any     `json:"payout_account_schema"`
	RefundEnabledForOnline  bool               `json:"refund_enabled_for_online"`
	RefundEnabledForPOS     bool               `json:"refund_enabled_for_pos"`
	RefundMinTakePercentBPS int                `json:"refund_min_take_percent_bps"`
	POSCanScan              bool               `json:"pos_can_scan"`
	ExchangeRates           map[string]float64 `json:"exchange_rates"`
	UpdatedAt               time.Time          `json:"updated_at"`
}

// UpdatePlatformSettingsRequest updates platform settings (admin only).
type UpdatePlatformSettingsRequest struct {
	DefaultCurrency         *string            `json:"default_currency" binding:"omitempty,len=3"`
	PlatformFeeBPS          *int               `json:"platform_fee_bps" binding:"omitempty,gte=0,lte=10000"`
	PayoutFeeBPS            *int               `json:"payout_fee_bps" binding:"omitempty,gte=0,lte=10000"`
	Timezone                *string            `json:"timezone" binding:"omitempty,min=2,max=64"`
	SupportEmail            *string            `json:"support_email" binding:"omitempty,max=255"`
	PayoutAccountSchema     map[string]any     `json:"payout_account_schema"`
	RefundEnabledForOnline  *bool              `json:"refund_enabled_for_online"`
	RefundEnabledForPOS     *bool              `json:"refund_enabled_for_pos"`
	RefundMinTakePercentBPS *int               `json:"refund_min_take_percent_bps" binding:"omitempty,gte=0,lte=10000"`
	POSCanScan              *bool              `json:"pos_can_scan"`
	ExchangeRates           map[string]float64 `json:"exchange_rates"`
}

// CreatePayoutAccountRequest creates an organizer bank or wallet payout destination.
type CreatePayoutAccountRequest struct {
	AccountType     string         `json:"account_type" binding:"required,oneof=bank wallet"`
	Label           string         `json:"label" binding:"required,min=2,max=120"`
	AccountName     string         `json:"account_name" binding:"required,min=2,max=200"`
	AccountNumber   string         `json:"account_number" binding:"required,min=4,max=64"`
	InstitutionCode string         `json:"institution_code" binding:"required,min=2,max=40"`
	Details         map[string]any `json:"details"`
	IsDefault       bool           `json:"is_default"`
}

// PayoutAccountResponse masks sensitive account numbers, returning only last4.
type PayoutAccountResponse struct {
	ID                 uuid.UUID                  `json:"id"`
	OrganizerID        uuid.UUID                  `json:"organizer_id"`
	AccountType        domain.PayoutAccountType   `json:"account_type"`
	Label              string                     `json:"label"`
	AccountName        string                     `json:"account_name"`
	AccountNumberLast4 string                     `json:"account_number_last4"`
	BankCode           *string                    `json:"bank_code,omitempty"`
	BankName           *string                    `json:"bank_name,omitempty"`
	Details            map[string]any             `json:"details"`
	IsDefault          bool                       `json:"is_default"`
	Status             domain.PayoutAccountStatus `json:"status"`
	CreatedAt          time.Time                  `json:"created_at"`
}

// CreatePayoutRequestPayload requests a payout from available balance.
type CreatePayoutRequestPayload struct {
	PayoutAccountID string  `json:"payout_account_id" binding:"required,uuid"`
	AmountMinor     int64   `json:"amount_minor" binding:"required,gt=0"`
	Currency        *string `json:"currency" binding:"omitempty,len=3"`
	IdempotencyKey  *string `json:"idempotency_key" binding:"omitempty,max=120"`
}

// ReviewPayoutRequest carries optional admin notes and disbursement simulation options.
type ReviewPayoutRequest struct {
	AdminNotes      *string `json:"admin_notes" binding:"omitempty,max=500"`
	SimulateOutcome string  `json:"simulate_outcome" binding:"omitempty,oneof=succeed bank_timeout account_mismatch"`
	Async           bool    `json:"async"`
}

// PayoutRequestResponse represents a payout withdrawal request.
type PayoutRequestResponse struct {
	ID              uuid.UUID           `json:"id"`
	OrganizerID     uuid.UUID           `json:"organizer_id"`
	PayoutAccountID uuid.UUID           `json:"payout_account_id"`
	AmountMinor     int64               `json:"amount_minor"`
	Currency        string              `json:"currency"`
	Status          domain.PayoutStatus `json:"status"`
	AdminNotes      *string             `json:"admin_notes,omitempty"`
	DisbursementRef *string             `json:"disbursement_ref,omitempty"`
	FailureReason   *string             `json:"failure_reason,omitempty"`
	RequestedAt     time.Time           `json:"requested_at"`
	ReviewedBy      *uuid.UUID          `json:"reviewed_by,omitempty"`
	ReviewedAt      *time.Time          `json:"reviewed_at,omitempty"`
	CreatedAt       time.Time           `json:"created_at"`
}

// OrganizerBalanceResponse exposes balance, reserved, and available amounts.
type OrganizerBalanceResponse struct {
	OrganizerID          uuid.UUID `json:"organizer_id"`
	Currency             string    `json:"currency"`
	BalanceMinor         int64     `json:"balance_minor"`
	ReservedMinor        int64     `json:"reserved_minor"`
	AvailableMinor       int64     `json:"available_minor"`
	LifetimeGrossMinor   int64     `json:"lifetime_gross_minor"`
	LifetimeFeesMinor    int64     `json:"lifetime_fees_minor"`
	LifetimePayoutsMinor int64     `json:"lifetime_payouts_minor"`
	UpdatedAt            time.Time `json:"updated_at"`
}

// LedgerEntryResponse represents one line in a double-entry transaction.
type LedgerEntryResponse struct {
	ID              uuid.UUID                    `json:"id"`
	TransactionID   uuid.UUID                    `json:"transaction_id"`
	TransactionKind domain.LedgerTransactionKind `json:"transaction_kind"`
	SourceType      string                       `json:"source_type"`
	SourceID        uuid.UUID                    `json:"source_id"`
	Description     string                       `json:"description"`
	AccountType     domain.LedgerAccount         `json:"account_type"`
	OrganizerID     *uuid.UUID                   `json:"organizer_id,omitempty"`
	AmountMinor     int64                        `json:"amount_minor"`
	Currency        string                       `json:"currency"`
	CreatedAt       time.Time                    `json:"created_at"`
}

// ReconciliationResponse reports double-entry ledger consistency.
type ReconciliationResponse struct {
	AllTransactionsBalanced       bool  `json:"all_transactions_balanced"`
	ImbalancedTransactionCount    int64 `json:"imbalanced_transaction_count"`
	OrganizerLedgerPayableMinor   int64 `json:"organizer_ledger_payable_minor"`
	OrganizerSnapshotBalanceMinor int64 `json:"organizer_snapshot_balance_minor"`
	TotalPlatformRevenueMinor     int64 `json:"total_platform_revenue_minor"`
	IsReconciled                  bool  `json:"is_reconciled"`
}

// EventSalesSummaryResponse summarizes sales/attendance for one event.
type EventSalesSummaryResponse struct {
	EventID          uuid.UUID          `json:"event_id"`
	Title            string             `json:"title"`
	Status           domain.EventStatus `json:"status"`
	StartAt          time.Time          `json:"start_at"`
	TicketsTotal     int64              `json:"tickets_total"`
	TicketsSold      int64              `json:"tickets_sold"`
	TicketsCheckedIn int64              `json:"tickets_checked_in"`
	OnlineSalesCount int64              `json:"online_sales_count"`
	POSSalesCount    int64              `json:"pos_sales_count"`
	GrossMinor       int64              `json:"gross_minor"`
	FeesMinor        int64              `json:"fees_minor"`
	NetMinor         int64              `json:"net_minor"`
}

// CurrencyBalanceSummaryResponse represents a per-currency balance breakdown.
type CurrencyBalanceSummaryResponse struct {
	Currency             string `json:"currency"`
	BalanceMinor         int64  `json:"balance_minor"`
	ReservedMinor        int64  `json:"reserved_minor"`
	AvailableMinor       int64  `json:"available_minor"`
	LifetimeGrossMinor   int64  `json:"lifetime_gross_minor"`
	LifetimeFeesMinor    int64  `json:"lifetime_fees_minor"`
	LifetimePayoutsMinor int64  `json:"lifetime_payouts_minor"`
}

// OrganizerDashboardResponse aggregates organizer KPIs.
type OrganizerDashboardResponse struct {
	OrganizerID          uuid.UUID                        `json:"organizer_id"`
	Currency             string                           `json:"currency"`
	BalanceMinor         int64                            `json:"balance_minor"`
	ReservedMinor        int64                            `json:"reserved_minor"`
	AvailableMinor       int64                            `json:"available_minor"`
	LifetimeGrossMinor   int64                            `json:"lifetime_gross_minor"`
	LifetimeFeesMinor    int64                            `json:"lifetime_fees_minor"`
	NetPayableMinor      int64                            `json:"net_payable_minor"`
	LifetimePayoutsMinor int64                            `json:"lifetime_payouts_minor"`
	CurrencyBalances     []CurrencyBalanceSummaryResponse `json:"currency_balances"`
	EventsTotal          int64                            `json:"events_total"`
	EventsPublished      int64                            `json:"events_published"`
	TicketsSold          int64                            `json:"tickets_sold"`
	TicketsCheckedIn     int64                            `json:"tickets_checked_in"`
	OnlineBookingsCount  int64                            `json:"online_bookings_count"`
	POSBookingsCount     int64                            `json:"pos_bookings_count"`
	PendingPayoutsCount  int64                            `json:"pending_payouts_count"`
	PendingPayoutsMinor  int64                            `json:"pending_payouts_minor"`
	ApprovedPayoutsCount int64                            `json:"approved_payouts_count"`
	ApprovedPayoutsMinor int64                            `json:"approved_payouts_minor"`
	Events               []EventSalesSummaryResponse      `json:"events"`
}

// AdminDashboardResponse aggregates platform-wide KPIs.
type AdminDashboardResponse struct {
	Currency                  string                           `json:"currency"`
	CurrencyBalances          []CurrencyBalanceSummaryResponse `json:"currency_balances"`
	TotalUsers                int64                            `json:"total_users"`
	TotalOrganizers           int64                            `json:"total_organizers"`
	PendingOrganizers         int64                            `json:"pending_organizers"`
	ApprovedOrganizers        int64                            `json:"approved_organizers"`
	TotalEvents               int64                            `json:"total_events"`
	PublishedEvents           int64                            `json:"published_events"`
	TotalPaidBookings         int64                            `json:"total_paid_bookings"`
	OnlineBookingsCount       int64                            `json:"online_bookings_count"`
	POSBookingsCount          int64                            `json:"pos_bookings_count"`
	TicketsIssued             int64                            `json:"tickets_issued"`
	TicketsSold               int64                            `json:"tickets_sold"`
	TicketsCheckedIn          int64                            `json:"tickets_checked_in"`
	GrossSalesMinor           int64                            `json:"gross_sales_minor"`
	PlatformRevenueMinor      int64                            `json:"platform_revenue_minor"`
	OrganizerPayableMinor     int64                            `json:"organizer_payable_minor"`
	PendingPayoutsCount       int64                            `json:"pending_payouts_count"`
	PendingPayoutsMinor       int64                            `json:"pending_payouts_minor"`
	ApprovedPayoutsCount      int64                            `json:"approved_payouts_count"`
	RejectedPayoutsCount      int64                            `json:"rejected_payouts_count"`
	ApprovedPayoutsTotalMinor int64                            `json:"approved_payouts_total_minor"`
	LedgerReconciled          bool                             `json:"ledger_reconciled"`
}

// UpdateAdminUserRequest updates a user's role or status.
type UpdateAdminUserRequest struct {
	Role   *string `json:"role" binding:"omitempty,oneof=admin organizer attendee pos scanner"`
	Status *string `json:"status" binding:"omitempty,oneof=active suspended pending"`
}

// AdminUserResponse represents a user row in admin management.
type AdminUserResponse struct {
	ID          uuid.UUID         `json:"id"`
	Name        string            `json:"name"`
	Email       string            `json:"email"`
	Phone       *string           `json:"phone,omitempty"`
	Role        domain.Role       `json:"role"`
	Status      domain.UserStatus `json:"status"`
	OrganizerID *uuid.UUID        `json:"organizer_id,omitempty"`
	CreatedAt   time.Time         `json:"created_at"`
}

// AttendanceRecordResponse represents one check-in row.
type AttendanceRecordResponse struct {
	CheckInID     uuid.UUID            `json:"check_in_id"`
	TicketID      uuid.UUID            `json:"ticket_id"`
	TicketNumber  string               `json:"ticket_number"`
	EventID       uuid.UUID            `json:"event_id"`
	BookingRef    string               `json:"booking_ref"`
	CustomerName  *string              `json:"customer_name,omitempty"`
	CustomerPhone *string              `json:"customer_phone,omitempty"`
	ScannerID     uuid.UUID            `json:"scanner_id"`
	ScannerName   *string              `json:"scanner_name,omitempty"`
	ScannerEmail  *string              `json:"scanner_email,omitempty"`
	Method        domain.CheckInMethod `json:"method"`
	CheckedInAt   time.Time            `json:"checked_in_at"`
}

// RefundRequestResponse represents an attendee refund request.
type RefundRequestResponse struct {
	ID                    uuid.UUID           `json:"id"`
	BookingID             uuid.UUID           `json:"booking_id"`
	UserID                uuid.UUID           `json:"user_id"`
	OrganizerID           uuid.UUID           `json:"organizer_id"`
	AmountMinor           int64               `json:"amount_minor"`
	Currency              string              `json:"currency"`
	PlatformFeeKeptMinor  int64               `json:"platform_fee_kept_minor"`
	RefundToAttendeeMinor int64               `json:"refund_to_attendee_minor"`
	Status                domain.RefundStatus `json:"status"`
	AdminNotes            *string             `json:"admin_notes,omitempty"`
	RequestedAt           time.Time           `json:"requested_at"`
	ReviewedBy            *uuid.UUID          `json:"reviewed_by,omitempty"`
	ReviewedAt            *time.Time          `json:"reviewed_at,omitempty"`
	CreatedAt             time.Time           `json:"created_at"`
}

// RefundReviewRequest carries optional admin notes for approve/reject actions.
type RefundReviewRequest struct {
	AdminNotes *string `json:"admin_notes" binding:"omitempty,max=500"`
}

// --- Mappers ---

func ToPlatformSettingsResponse(s *domain.PlatformSettings) PlatformSettingsResponse {
	return PlatformSettingsResponse{
		DefaultCurrency:         s.DefaultCurrency,
		PlatformFeeBPS:          s.PlatformFeeBPS,
		PayoutFeeBPS:            s.PayoutFeeBPS,
		Timezone:                s.Timezone,
		SupportEmail:            s.SupportEmail,
		PayoutAccountSchema:     s.PayoutAccountSchema,
		RefundEnabledForOnline:  s.RefundEnabledForOnline,
		RefundEnabledForPOS:     s.RefundEnabledForPOS,
		RefundMinTakePercentBPS: s.RefundMinTakePercentBPS,
		POSCanScan:              s.POSCanScan,
		ExchangeRates:           s.ExchangeRates,
		UpdatedAt:               s.UpdatedAt,
	}
}

func ToPayoutAccountResponse(a *domain.PayoutAccount) PayoutAccountResponse {
	return PayoutAccountResponse{
		ID:                 a.ID,
		OrganizerID:        a.OrganizerID,
		AccountType:        a.AccountType,
		Label:              a.Label,
		AccountName:        a.AccountName,
		AccountNumberLast4: a.AccountNumberLast4,
		BankCode:           a.BankCode,
		BankName:           a.BankName,
		Details:            a.Details,
		IsDefault:          a.IsDefault,
		Status:             a.Status,
		CreatedAt:          a.CreatedAt,
	}
}

func ToPayoutRequestResponse(r *domain.PayoutRequest) PayoutRequestResponse {
	return PayoutRequestResponse{
		ID:              r.ID,
		OrganizerID:     r.OrganizerID,
		PayoutAccountID: r.PayoutAccountID,
		AmountMinor:     r.AmountMinor,
		Currency:        r.Currency,
		Status:          r.Status,
		AdminNotes:      r.AdminNotes,
		DisbursementRef: r.DisbursementRef,
		FailureReason:   r.FailureReason,
		RequestedAt:     r.RequestedAt,
		ReviewedBy:      r.ReviewedBy,
		ReviewedAt:      r.ReviewedAt,
		CreatedAt:       r.CreatedAt,
	}
}

func ToOrganizerBalanceResponse(b *domain.OrganizerBalance) OrganizerBalanceResponse {
	return OrganizerBalanceResponse{
		OrganizerID:          b.OrganizerID,
		Currency:             b.Currency,
		BalanceMinor:         b.BalanceMinor,
		ReservedMinor:        b.ReservedMinor,
		AvailableMinor:       b.Available(),
		LifetimeGrossMinor:   b.LifetimeGrossMinor,
		LifetimeFeesMinor:    b.LifetimeFeesMinor,
		LifetimePayoutsMinor: b.LifetimePayoutsMinor,
		UpdatedAt:            b.UpdatedAt,
	}
}

func ToLedgerEntryResponse(e *domain.LedgerEntryDetail) LedgerEntryResponse {
	return LedgerEntryResponse{
		ID:              e.ID,
		TransactionID:   e.TransactionID,
		TransactionKind: e.TransactionKind,
		SourceType:      e.SourceType,
		SourceID:        e.SourceID,
		Description:     e.Description,
		AccountType:     e.AccountType,
		OrganizerID:     e.OrganizerID,
		AmountMinor:     e.AmountMinor,
		Currency:        e.Currency,
		CreatedAt:       e.CreatedAt,
	}
}

func ToReconciliationResponse(r *domain.ReconciliationReport) ReconciliationResponse {
	return ReconciliationResponse{
		AllTransactionsBalanced:       r.AllTransactionsBalanced,
		ImbalancedTransactionCount:    r.ImbalancedTransactionCount,
		OrganizerLedgerPayableMinor:   r.OrganizerLedgerPayableMinor,
		OrganizerSnapshotBalanceMinor: r.OrganizerSnapshotBalanceMinor,
		TotalPlatformRevenueMinor:     r.TotalPlatformRevenueMinor,
		IsReconciled:                  r.IsReconciled,
	}
}

func ToOrganizerDashboardResponse(d *domain.OrganizerDashboard) OrganizerDashboardResponse {
	events := make([]EventSalesSummaryResponse, 0, len(d.Events))
	for _, ev := range d.Events {
		events = append(events, EventSalesSummaryResponse{
			EventID:          ev.EventID,
			Title:            ev.Title,
			Status:           ev.Status,
			StartAt:          ev.StartAt,
			TicketsTotal:     ev.TicketsTotal,
			TicketsSold:      ev.TicketsSold,
			TicketsCheckedIn: ev.TicketsCheckedIn,
			OnlineSalesCount: ev.OnlineSalesCount,
			POSSalesCount:    ev.POSSalesCount,
			GrossMinor:       ev.GrossMinor,
			FeesMinor:        ev.FeesMinor,
			NetMinor:         ev.NetMinor,
		})
	}
	curBalances := make([]CurrencyBalanceSummaryResponse, 0, len(d.CurrencyBalances))
	for _, cb := range d.CurrencyBalances {
		curBalances = append(curBalances, CurrencyBalanceSummaryResponse{
			Currency:             cb.Currency,
			BalanceMinor:         cb.BalanceMinor,
			ReservedMinor:        cb.ReservedMinor,
			AvailableMinor:       cb.AvailableMinor,
			LifetimeGrossMinor:   cb.LifetimeGrossMinor,
			LifetimeFeesMinor:    cb.LifetimeFeesMinor,
			LifetimePayoutsMinor: cb.LifetimePayoutsMinor,
		})
	}
	return OrganizerDashboardResponse{
		OrganizerID:          d.OrganizerID,
		Currency:             d.Currency,
		BalanceMinor:         d.BalanceMinor,
		ReservedMinor:        d.ReservedMinor,
		AvailableMinor:       d.AvailableMinor,
		LifetimeGrossMinor:   d.LifetimeGrossMinor,
		LifetimeFeesMinor:    d.LifetimeFeesMinor,
		NetPayableMinor:      d.NetPayableMinor,
		LifetimePayoutsMinor: d.LifetimePayoutsMinor,
		CurrencyBalances:     curBalances,
		EventsTotal:          d.EventsTotal,
		EventsPublished:      d.EventsPublished,
		TicketsSold:          d.TicketsSold,
		TicketsCheckedIn:     d.TicketsCheckedIn,
		OnlineBookingsCount:  d.OnlineBookingsCount,
		POSBookingsCount:     d.POSBookingsCount,
		PendingPayoutsCount:  d.PendingPayoutsCount,
		PendingPayoutsMinor:  d.PendingPayoutsMinor,
		ApprovedPayoutsCount: d.ApprovedPayoutsCount,
		ApprovedPayoutsMinor: d.ApprovedPayoutsMinor,
		Events:               events,
	}
}

func ToAdminDashboardResponse(d *domain.AdminDashboard) AdminDashboardResponse {
	curBalances := make([]CurrencyBalanceSummaryResponse, 0, len(d.CurrencyBalances))
	for _, cb := range d.CurrencyBalances {
		curBalances = append(curBalances, CurrencyBalanceSummaryResponse{
			Currency:             cb.Currency,
			BalanceMinor:         cb.BalanceMinor,
			ReservedMinor:        cb.ReservedMinor,
			AvailableMinor:       cb.AvailableMinor,
			LifetimeGrossMinor:   cb.LifetimeGrossMinor,
			LifetimeFeesMinor:    cb.LifetimeFeesMinor,
			LifetimePayoutsMinor: cb.LifetimePayoutsMinor,
		})
	}
	return AdminDashboardResponse{
		Currency:                  d.Currency,
		CurrencyBalances:          curBalances,
		TotalUsers:                d.TotalUsers,
		TotalOrganizers:           d.TotalOrganizers,
		PendingOrganizers:         d.PendingOrganizers,
		ApprovedOrganizers:        d.ApprovedOrganizers,
		TotalEvents:               d.TotalEvents,
		PublishedEvents:           d.PublishedEvents,
		TotalPaidBookings:         d.TotalPaidBookings,
		OnlineBookingsCount:       d.OnlineBookingsCount,
		POSBookingsCount:          d.POSBookingsCount,
		TicketsIssued:             d.TicketsIssued,
		TicketsSold:               d.TicketsSold,
		TicketsCheckedIn:          d.TicketsCheckedIn,
		GrossSalesMinor:           d.GrossSalesMinor,
		PlatformRevenueMinor:      d.PlatformRevenueMinor,
		OrganizerPayableMinor:     d.OrganizerPayableMinor,
		PendingPayoutsCount:       d.PendingPayoutsCount,
		PendingPayoutsMinor:       d.PendingPayoutsMinor,
		ApprovedPayoutsCount:      d.ApprovedPayoutsCount,
		RejectedPayoutsCount:      d.RejectedPayoutsCount,
		ApprovedPayoutsTotalMinor: d.ApprovedPayoutsTotalMinor,
		LedgerReconciled:          d.LedgerReconciled,
	}
}

func ToAdminUserResponse(u *domain.User) AdminUserResponse {
	return AdminUserResponse{
		ID:          u.ID,
		Name:        u.Name,
		Email:       u.Email,
		Phone:       u.Phone,
		Role:        u.Role,
		Status:      u.Status,
		OrganizerID: u.OrganizerID,
		CreatedAt:   u.CreatedAt,
	}
}

func ToAttendanceRecordResponse(a *domain.AttendanceRecord) AttendanceRecordResponse {
	return AttendanceRecordResponse{
		CheckInID:     a.CheckInID,
		TicketID:      a.TicketID,
		TicketNumber:  a.TicketNumber,
		EventID:       a.EventID,
		BookingRef:    a.BookingRef,
		CustomerName:  a.CustomerName,
		CustomerPhone: a.CustomerPhone,
		ScannerID:     a.ScannerID,
		ScannerName:   a.ScannerName,
		ScannerEmail:  a.ScannerEmail,
		Method:        a.Method,
		CheckedInAt:   a.CheckedInAt,
	}
}

// CheckInConflictResponse represents a duplicate or invalid gate check-in attempt.
type CheckInConflictResponse struct {
	ID                  uuid.UUID  `json:"id"`
	TicketID            uuid.UUID  `json:"ticket_id"`
	TicketNumber        string     `json:"ticket_number"`
	EventID             uuid.UUID  `json:"event_id"`
	ScannerID           uuid.UUID  `json:"scanner_id"`
	ScannerName         *string    `json:"scanner_name,omitempty"`
	ScannerEmail        *string    `json:"scanner_email,omitempty"`
	AttemptedAt         time.Time  `json:"attempted_at"`
	ExistingCheckedInAt *time.Time `json:"existing_checked_in_at,omitempty"`
	ExistingScannerID   *uuid.UUID `json:"existing_scanner_id,omitempty"`
	ExistingScannerName *string    `json:"existing_scanner_name,omitempty"`
	Reason              string     `json:"reason"`
	CreatedAt           time.Time  `json:"created_at"`
}

func ToCheckInConflictResponse(c *domain.CheckInConflictRecord) CheckInConflictResponse {
	return CheckInConflictResponse{
		ID:                  c.ID,
		TicketID:            c.TicketID,
		TicketNumber:        c.TicketNumber,
		EventID:             c.EventID,
		ScannerID:           c.ScannerID,
		ScannerName:         c.ScannerName,
		ScannerEmail:        c.ScannerEmail,
		AttemptedAt:         c.AttemptedAt,
		ExistingCheckedInAt: c.ExistingCheckedInAt,
		ExistingScannerID:   c.ExistingScannerID,
		ExistingScannerName: c.ExistingScannerName,
		Reason:              c.Reason,
		CreatedAt:           c.CreatedAt,
	}
}

func ToRefundRequestResponse(r *domain.RefundRequest) RefundRequestResponse {
	return RefundRequestResponse{
		ID:                    r.ID,
		BookingID:             r.BookingID,
		UserID:                r.UserID,
		OrganizerID:           r.OrganizerID,
		AmountMinor:           r.AmountMinor,
		Currency:              r.Currency,
		PlatformFeeKeptMinor:  r.PlatformFeeKeptMinor,
		RefundToAttendeeMinor: r.RefundToAttendeeMinor,
		Status:                r.Status,
		AdminNotes:            r.AdminNotes,
		RequestedAt:           r.RequestedAt,
		ReviewedBy:            r.ReviewedBy,
		ReviewedAt:            r.ReviewedAt,
		CreatedAt:             r.CreatedAt,
	}
}
