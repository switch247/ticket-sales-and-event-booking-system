package dto

import (
	"time"

	"github.com/google/uuid"
	"github.com/switch247/ticket-sales-and-event-booking-system/api/internal/domain"
)

// CreateBookingRequest is the payload for creating a booking (atomic inventory reservation).
type CreateBookingRequest struct {
	EventID        string  `json:"event_id" binding:"required,uuid"`
	TicketTypeID   string  `json:"ticket_type_id" binding:"required,uuid"`
	Quantity       int     `json:"quantity" binding:"required,gt=0"`
	IdempotencyKey *string `json:"idempotency_key" binding:"omitempty,max=120"`
	CustomerName   *string `json:"customer_name" binding:"omitempty,min=2,max=150"`
	CustomerPhone  *string `json:"customer_phone" binding:"omitempty,max=30"`
}

// PayBookingRequest is the payload for recording a payment on a booking.
type PayBookingRequest struct {
	Method          string  `json:"method" binding:"required,oneof=online cash"`
	IdempotencyKey  *string `json:"idempotency_key" binding:"omitempty,max=120"`
	Provider        *string `json:"provider" binding:"omitempty,max=40"`
	PayerPhone      *string `json:"payer_phone" binding:"omitempty,max=30"`
	SimulateOutcome *string `json:"simulate_outcome" binding:"omitempty,oneof=succeed declined insufficient_funds timeout network_error"`
}

// PaymentResponse represents a recorded payment attempt.
type PaymentResponse struct {
	ID            uuid.UUID            `json:"id"`
	Method        domain.PaymentMethod `json:"method"`
	Status        domain.PaymentStatus `json:"status"`
	AmountMinor   int64                `json:"amount_minor"`
	Currency      string               `json:"currency"`
	Provider      string               `json:"provider"`
	FailureReason *string              `json:"failure_reason,omitempty"`
	PaidAt        *time.Time           `json:"paid_at,omitempty"`
	CreatedAt     time.Time            `json:"created_at"`
}

// BookingItemResponse represents a priced ticket-type line on a booking.
type BookingItemResponse struct {
	TicketTypeID   uuid.UUID `json:"ticket_type_id"`
	Quantity       int       `json:"quantity"`
	UnitPriceMinor int64     `json:"unit_price_minor"`
	LineTotalMinor int64     `json:"line_total_minor"`
}

// BookingResponse represents a booking returned by the API.
type BookingResponse struct {
	ID               uuid.UUID             `json:"id"`
	Reference        string                `json:"reference"`
	EventID          uuid.UUID             `json:"event_id"`
	Channel          domain.SalesChannel   `json:"channel"`
	Status           domain.BookingStatus  `json:"status"`
	SubtotalMinor    int64                 `json:"subtotal_minor"`
	PlatformFeeMinor int64                 `json:"platform_fee_minor"`
	TotalMinor       int64                 `json:"total_minor"`
	Currency         string                `json:"currency"`
	CustomerName     *string               `json:"customer_name,omitempty"`
	CustomerPhone    *string               `json:"customer_phone,omitempty"`
	ExpiresAt        *time.Time            `json:"expires_at,omitempty"`
	PaidAt           *time.Time            `json:"paid_at,omitempty"`
	CreatedAt        time.Time             `json:"created_at"`
	Items            []BookingItemResponse `json:"items"`
	Tickets          []TicketResponse      `json:"tickets,omitempty"`
	Payments         []PaymentResponse     `json:"payments,omitempty"`
	TicketsTotal     int64                 `json:"tickets_total"`
	TicketsCheckedIn int64                 `json:"tickets_checked_in"`
	CheckoutURL      *string               `json:"checkout_url,omitempty"`
}

// TicketResponse represents an electronic ticket with its QR token.
type TicketResponse struct {
	ID           uuid.UUID           `json:"id"`
	TicketNumber string              `json:"ticket_number"`
	QRToken      string              `json:"qr_token"`
	Status       domain.TicketStatus `json:"status"`
	IssuedAt     time.Time           `json:"issued_at"`
	UsedAt       *time.Time          `json:"used_at,omitempty"`
}

// BookingListResponse wraps paginated booking results.
type BookingListResponse struct {
	Items []BookingResponse `json:"items"`
	Total int64             `json:"total"`
	Page  int               `json:"page"`
	Limit int               `json:"limit"`
}

// ValidateTicketRequest is the payload for scanner ticket validation.
type ValidateTicketRequest struct {
	QRToken string `json:"qr_token" binding:"required"`
}

// ValidateTicketResponse is the result of ticket validation.
type ValidateTicketResponse struct {
	Ticket       TicketResponse  `json:"ticket"`
	Booking      BookingResponse `json:"booking"`
	EventTitle   string          `json:"event_title"`
	EventStartAt time.Time       `json:"event_start_at"`
	Valid        bool            `json:"valid"`
	Reason       string          `json:"reason,omitempty"`
}

// CheckInRequest is the payload for checking in a ticket.
type CheckInRequest struct {
	QRToken string `json:"qr_token" binding:"required"`
}

// CheckInResponse is the result of checking in a ticket.
type CheckInResponse struct {
	Ticket      TicketResponse `json:"ticket"`
	CheckedInAt time.Time      `json:"checked_in_at"`
}

// CreatePOSSaleRequest is the payload for a POS cash sale.
type CreatePOSSaleRequest struct {
	EventID        string  `json:"event_id" binding:"required,uuid"`
	TicketTypeID   string  `json:"ticket_type_id" binding:"required,uuid"`
	Quantity       int     `json:"quantity" binding:"required,gt=0"`
	IdempotencyKey *string `json:"idempotency_key" binding:"omitempty,max=120"`
	CustomerName   *string `json:"customer_name" binding:"omitempty,min=2,max=150"`
	CustomerPhone  *string `json:"customer_phone" binding:"omitempty,max=30"`
}

// ToBookingResponse maps a domain booking and its items/tickets to the API response.
func ToBookingResponse(b *domain.Booking, items []*domain.BookingItem, tickets []*domain.Ticket) BookingResponse {
	resp := BookingResponse{
		ID:               b.ID,
		Reference:        b.Reference,
		EventID:          b.EventID,
		Channel:          b.Channel,
		Status:           b.Status,
		SubtotalMinor:    b.SubtotalMinor,
		PlatformFeeMinor: b.PlatformFeeMinor,
		TotalMinor:       b.TotalMinor,
		Currency:         b.Currency,
		CustomerName:     b.CustomerName,
		CustomerPhone:    b.CustomerPhone,
		ExpiresAt:        b.ExpiresAt,
		PaidAt:           b.PaidAt,
		CreatedAt:        b.CreatedAt,
		TicketsTotal:     b.TicketsTotal,
		TicketsCheckedIn: b.TicketsCheckedIn,
		CheckoutURL:      b.CheckoutURL,
	}

	if items != nil {
		resp.Items = make([]BookingItemResponse, 0, len(items))
		for _, it := range items {
			resp.Items = append(resp.Items, BookingItemResponse{
				TicketTypeID:   it.TicketTypeID,
				Quantity:       it.Quantity,
				UnitPriceMinor: it.UnitPriceMinor,
				LineTotalMinor: it.LineTotalMinor,
			})
		}
	}

	if tickets != nil {
		resp.Tickets = make([]TicketResponse, 0, len(tickets))
		for _, t := range tickets {
			resp.Tickets = append(resp.Tickets, ToTicketResponse(t))
		}
	}

	return resp
}

// ToTicketResponse maps a domain ticket to its API representation.
func ToTicketResponse(t *domain.Ticket) TicketResponse {
	if t == nil {
		return TicketResponse{}
	}
	return TicketResponse{
		ID:           t.ID,
		TicketNumber: t.TicketNumber,
		QRToken:      t.QRToken,
		Status:       t.Status,
		IssuedAt:     t.IssuedAt,
		UsedAt:       t.UsedAt,
	}
}

// ToPaymentResponses maps domain payments to API payment attempts.
func ToPaymentResponses(payments []*domain.Payment) []PaymentResponse {
	if len(payments) == 0 {
		return nil
	}
	out := make([]PaymentResponse, 0, len(payments))
	for _, p := range payments {
		out = append(out, PaymentResponse{
			ID:            p.ID,
			Method:        p.Method,
			Status:        p.Status,
			AmountMinor:   p.AmountMinor,
			Currency:      p.Currency,
			Provider:      p.Provider,
			FailureReason: p.FailureReason,
			PaidAt:        p.PaidAt,
			CreatedAt:     p.CreatedAt,
		})
	}
	return out
}
