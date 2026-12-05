package handler

import (
	"net/http"
	"strconv"
	"time"

	"github.com/switch247/ticket-sales-and-event-booking-system/api/internal/application"
	"github.com/switch247/ticket-sales-and-event-booking-system/api/internal/delivery/http/middleware"
	"github.com/switch247/ticket-sales-and-event-booking-system/api/internal/delivery/http/response"
	"github.com/switch247/ticket-sales-and-event-booking-system/api/internal/delivery/http/v1/dto"
	"github.com/switch247/ticket-sales-and-event-booking-system/api/internal/domain"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// BookingHandler serves booking, payment, ticket, and POS operations.
type BookingHandler struct {
	bookingUC application.BookingUseCase
}

// NewBookingHandler constructs a BookingHandler.
func NewBookingHandler(bookingUC application.BookingUseCase) *BookingHandler {
	return &BookingHandler{bookingUC: bookingUC}
}

// CreateBooking creates a booking with atomic inventory reservation (online channel).
func (h *BookingHandler) CreateBooking(c *gin.Context) {
	claims, ok := middleware.UserFromCtx(c)
	if !ok {
		response.Unauthorized(c, "missing authorization token")
		return
	}
	if claims.Role != domain.RoleAttendee {
		response.Forbidden(c, "only attendees can create online bookings")
		return
	}

	var req dto.CreateBookingRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "VALIDATION_FAILED", "invalid request payload", err.Error())
		return
	}

	eventID, err := uuid.Parse(req.EventID)
	if err != nil {
		response.BadRequest(c, "VALIDATION_FAILED", "invalid event_id", "must be a UUID")
		return
	}
	ticketTypeID, err := uuid.Parse(req.TicketTypeID)
	if err != nil {
		response.BadRequest(c, "VALIDATION_FAILED", "invalid ticket_type_id", "must be a UUID")
		return
	}

	booking, err := h.bookingUC.CreateBooking(c.Request.Context(), &claims.UserID, application.CreateBookingInput{
		EventID:        eventID,
		TicketTypeID:   ticketTypeID,
		Quantity:       req.Quantity,
		IdempotencyKey: req.IdempotencyKey,
		CustomerName:   req.CustomerName,
		CustomerPhone:  req.CustomerPhone,
	})
	if err != nil {
		response.HandleError(c, err)
		return
	}

	// Load items and tickets for the response
	items, err := h.bookingUC.ListBookingItems(c.Request.Context(), booking.ID)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	tickets, err := h.bookingUC.ListTicketsByBooking(c.Request.Context(), booking.ID)
	if err != nil {
		response.HandleError(c, err)
		return
	}

	response.Created(c, dto.ToBookingResponse(booking, items, tickets))
}

// PayBooking records a payment on a pending booking and issues tickets.
func (h *BookingHandler) PayBooking(c *gin.Context) {
	claims, ok := middleware.UserFromCtx(c)
	if !ok {
		response.Unauthorized(c, "missing authorization token")
		return
	}
	if claims.Role != domain.RoleAttendee {
		response.Forbidden(c, "only attendees can pay for online bookings")
		return
	}

	bookingID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.BadRequest(c, "VALIDATION_FAILED", "invalid booking id", "must be a UUID")
		return
	}

	var req dto.PayBookingRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "VALIDATION_FAILED", "invalid request payload", err.Error())
		return
	}

	booking, err := h.bookingUC.PayBooking(c.Request.Context(), bookingID, claims.UserID, claims.Role, application.PayBookingInput{
		Method:          domain.PaymentMethod(req.Method),
		IdempotencyKey:  req.IdempotencyKey,
		Provider:        pointerOrEmpty(req.Provider),
		PayerPhone:      pointerOrEmpty(req.PayerPhone),
		SimulateOutcome: domain.SimulatedPaymentOutcome(pointerOrEmpty(req.SimulateOutcome)),
	})
	if err != nil {
		response.HandleError(c, err)
		return
	}

	items, err := h.bookingUC.ListBookingItems(c.Request.Context(), booking.ID)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	tickets, err := h.bookingUC.ListTicketsByBooking(c.Request.Context(), booking.ID)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	payments, _ := h.bookingUC.ListPaymentsByBooking(c.Request.Context(), booking.ID)

	resp := dto.ToBookingResponse(booking, items, tickets)
	resp.Payments = dto.ToPaymentResponses(payments)
	response.OK(c, resp)
}

// GetBooking returns a booking by ID (owner only).
func (h *BookingHandler) GetBooking(c *gin.Context) {
	claims, ok := middleware.UserFromCtx(c)
	if !ok {
		response.Unauthorized(c, "missing authorization token")
		return
	}

	bookingID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.BadRequest(c, "VALIDATION_FAILED", "invalid booking id", "must be a UUID")
		return
	}

	booking, err := h.bookingUC.GetBooking(c.Request.Context(), bookingID, claims.UserID)
	if err != nil {
		response.HandleError(c, err)
		return
	}

	items, err := h.bookingUC.ListBookingItems(c.Request.Context(), booking.ID)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	tickets, err := h.bookingUC.ListTicketsByBooking(c.Request.Context(), booking.ID)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	payments, _ := h.bookingUC.ListPaymentsByBooking(c.Request.Context(), booking.ID)

	resp := dto.ToBookingResponse(booking, items, tickets)
	resp.Payments = dto.ToPaymentResponses(payments)
	response.OK(c, resp)
}

// ListBookings returns the authenticated user's bookings.
func (h *BookingHandler) ListBookings(c *gin.Context) {
	claims, ok := middleware.UserFromCtx(c)
	if !ok {
		response.Unauthorized(c, "missing authorization token")
		return
	}
	if claims.Role != domain.RoleAttendee {
		response.Forbidden(c, "only attendees can list online bookings")
		return
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))

	bookings, total, err := h.bookingUC.ListBookings(c.Request.Context(), claims.UserID, page, limit)
	if err != nil {
		response.HandleError(c, err)
		return
	}

	items := make([]dto.BookingResponse, 0, len(bookings))
	for _, b := range bookings {
		items = append(items, dto.ToBookingResponse(b, nil, nil))
	}
	response.OKWithMeta(c, dto.BookingListResponse{
		Items: items,
		Total: total,
		Page:  page,
		Limit: limit,
	}, response.Meta{Total: total, Page: page, Limit: limit})
}

// ListTickets returns the authenticated user's tickets.
func (h *BookingHandler) ListTickets(c *gin.Context) {
	claims, ok := middleware.UserFromCtx(c)
	if !ok {
		response.Unauthorized(c, "missing authorization token")
		return
	}
	if claims.Role != domain.RoleAttendee {
		response.Forbidden(c, "only attendees can list personal tickets")
		return
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))

	tickets, total, err := h.bookingUC.ListTickets(c.Request.Context(), claims.UserID, page, limit)
	if err != nil {
		response.HandleError(c, err)
		return
	}

	resp := make([]dto.TicketResponse, 0, len(tickets))
	for _, t := range tickets {
		resp = append(resp, dto.ToTicketResponse(t))
	}
	response.OKWithMeta(c, resp, response.Meta{Total: total, Page: page, Limit: limit})
}

// CreatePOSSale creates a POS cash sale with immediate ticket issuance (staff only).
func (h *BookingHandler) CreatePOSSale(c *gin.Context) {
	claims, ok := middleware.UserFromCtx(c)
	if !ok {
		response.Unauthorized(c, "missing authorization token")
		return
	}
	if !claims.Role.IsStaff() && claims.Role != domain.RoleAdmin && claims.Role != domain.RoleOrganizer {
		response.Forbidden(c, "only staff accounts can create POS sales")
		return
	}

	var req dto.CreatePOSSaleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "VALIDATION_FAILED", "invalid request payload", err.Error())
		return
	}

	eventID, err := uuid.Parse(req.EventID)
	if err != nil {
		response.BadRequest(c, "VALIDATION_FAILED", "invalid event_id", "must be a UUID")
		return
	}
	ticketTypeID, err := uuid.Parse(req.TicketTypeID)
	if err != nil {
		response.BadRequest(c, "VALIDATION_FAILED", "invalid ticket_type_id", "must be a UUID")
		return
	}

	booking, err := h.bookingUC.CreatePOSSale(c.Request.Context(), claims.UserID, claims.Role, application.CreatePOSSaleInput{
		EventID:        eventID,
		TicketTypeID:   ticketTypeID,
		Quantity:       req.Quantity,
		IdempotencyKey: req.IdempotencyKey,
		CustomerName:   req.CustomerName,
		CustomerPhone:  req.CustomerPhone,
	})
	if err != nil {
		response.HandleError(c, err)
		return
	}

	items, err := h.bookingUC.ListBookingItems(c.Request.Context(), booking.ID)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	tickets, err := h.bookingUC.ListTicketsByBooking(c.Request.Context(), booking.ID)
	if err != nil {
		response.HandleError(c, err)
		return
	}

	response.Created(c, dto.ToBookingResponse(booking, items, tickets))
}

// RefundBooking reverses a paid booking (organizer for their own events, or admin).
func (h *BookingHandler) RefundBooking(c *gin.Context) {
	claims, ok := middleware.UserFromCtx(c)
	if !ok {
		response.Unauthorized(c, "missing authorization token")
		return
	}
	if claims.Role != domain.RoleAdmin && claims.Role != domain.RoleOrganizer {
		response.Forbidden(c, "only administrators and organizers can refund bookings")
		return
	}

	bookingID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.BadRequest(c, "VALIDATION_FAILED", "invalid booking id", "id must be a UUID")
		return
	}

	booking, err := h.bookingUC.RefundBooking(c.Request.Context(), bookingID, claims.UserID, claims.Role)
	if err != nil {
		response.HandleError(c, err)
		return
	}

	items, err := h.bookingUC.ListBookingItems(c.Request.Context(), booking.ID)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	tickets, err := h.bookingUC.ListTicketsByBooking(c.Request.Context(), booking.ID)
	if err != nil {
		response.HandleError(c, err)
		return
	}

	response.OK(c, dto.ToBookingResponse(booking, items, tickets))
}

// RequestRefund submits a refund request (attendee only).
func (h *BookingHandler) RequestRefund(c *gin.Context) {
	claims, ok := middleware.UserFromCtx(c)
	if !ok {
		response.Unauthorized(c, "missing authorization token")
		return
	}
	if claims.Role != domain.RoleAttendee {
		response.Forbidden(c, "only attendees can request refunds")
		return
	}

	bookingID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.BadRequest(c, "VALIDATION_FAILED", "invalid booking id", "id must be a UUID")
		return
	}

	refundReq, err := h.bookingUC.RequestRefund(c.Request.Context(), claims.UserID, bookingID)
	if err != nil {
		response.HandleError(c, err)
		return
	}

	response.Created(c, dto.ToRefundRequestResponse(refundReq))
}

func pointerOrEmpty(s *string) string {
	if s != nil {
		return *s
	}
	return ""
}

// TicketHandler serves ticket validation and check-in operations.
type TicketHandler struct {
	bookingUC application.BookingUseCase
}

// NewTicketHandler constructs a TicketHandler.
func NewTicketHandler(bookingUC application.BookingUseCase) *TicketHandler {
	return &TicketHandler{bookingUC: bookingUC}
}

// ValidateTicket validates a ticket QR token (scanner, enabled POS, event organizer, or admin).
func (h *TicketHandler) ValidateTicket(c *gin.Context) {
	claims, ok := middleware.UserFromCtx(c)
	if !ok {
		response.Unauthorized(c, "missing authorization token")
		return
	}
	qrToken := c.Param("qrToken")

	ticket, booking, err := h.bookingUC.ValidateTicketWithRole(c.Request.Context(), qrToken, claims.UserID, claims.Role)
	if err != nil {
		response.HandleError(c, err)
		return
	}

	event, err := h.bookingUC.GetEvent(c.Request.Context(), booking.EventID)
	if err != nil {
		response.HandleError(c, err)
		return
	}

	response.OK(c, dto.ValidateTicketResponse{
		Ticket:       dto.ToTicketResponse(ticket),
		Booking:      dto.ToBookingResponse(booking, nil, nil),
		EventTitle:   event.Title,
		EventStartAt: event.StartAt,
		Valid:        ticket.Status == domain.TicketValid,
	})
}

// CheckInTicket checks in a ticket (scanner, or POS when enabled by administrator).
func (h *TicketHandler) CheckInTicket(c *gin.Context) {
	claims, ok := middleware.UserFromCtx(c)
	if !ok {
		response.Unauthorized(c, "missing authorization token")
		return
	}
	if claims.Role != domain.RoleScanner && claims.Role != domain.RolePOS {
		response.Forbidden(c, "only scanners can check in tickets")
		return
	}

	qrToken := c.Param("qrToken")

	ticket, err := h.bookingUC.CheckInTicketWithRole(c.Request.Context(), qrToken, claims.UserID, claims.Role)
	if err != nil {
		response.HandleError(c, err)
		return
	}

	response.OK(c, dto.CheckInResponse{
		Ticket:      dto.ToTicketResponse(ticket),
		CheckedInAt: time.Now().UTC(),
	})
}

var _ = http.StatusOK
