package handler

import (
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/switch247/ticket-sales-and-event-booking-system/api/internal/application"
	"github.com/switch247/ticket-sales-and-event-booking-system/api/internal/delivery/http/middleware"
	"github.com/switch247/ticket-sales-and-event-booking-system/api/internal/delivery/http/response"
	"github.com/switch247/ticket-sales-and-event-booking-system/api/internal/delivery/http/v1/dto"
	"github.com/switch247/ticket-sales-and-event-booking-system/api/internal/domain"
)

// TicketTypeHandler serves ticket type CRUD operations.
type TicketTypeHandler struct {
	ticketTypeUC application.TicketTypeUseCase
	organizerUC  application.OrganizerUseCase
}

// NewTicketTypeHandler constructs a TicketTypeHandler.
func NewTicketTypeHandler(ticketTypeUC application.TicketTypeUseCase, organizerUC application.OrganizerUseCase) *TicketTypeHandler {
	return &TicketTypeHandler{ticketTypeUC: ticketTypeUC, organizerUC: organizerUC}
}

func (h *TicketTypeHandler) resolveOrganizerID(c *gin.Context, userID uuid.UUID) (uuid.UUID, bool) {
	if h.organizerUC == nil {
		return userID, true
	}
	profile, err := h.organizerUC.FindOrganizerByUserID(c.Request.Context(), userID)
	if err != nil {
		response.HandleError(c, err)
		return uuid.Nil, false
	}
	return profile.ID, true
}

// Create creates a new ticket type for an event (organizer only, must own the event).
func (h *TicketTypeHandler) Create(c *gin.Context) {
	claims, ok := middleware.UserFromCtx(c)
	if !ok {
		response.Unauthorized(c, "missing authorization token")
		return
	}
	if claims.Role != domain.RoleOrganizer {
		response.Forbidden(c, "only organizers can create ticket types")
		return
	}

	eventID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.BadRequest(c, "VALIDATION_FAILED", "invalid event id", "id must be a UUID")
		return
	}

	var req dto.CreateTicketTypeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "VALIDATION_FAILED", "invalid request payload", err.Error())
		return
	}

	saleStart, err := time.Parse(time.RFC3339, req.SaleStart)
	if err != nil {
		response.BadRequest(c, "VALIDATION_FAILED", "invalid sale_start", "expected RFC3339 format")
		return
	}
	saleEnd, err := time.Parse(time.RFC3339, req.SaleEnd)
	if err != nil {
		response.BadRequest(c, "VALIDATION_FAILED", "invalid sale_end", "expected RFC3339 format")
		return
	}

	organizerID, ok := h.resolveOrganizerID(c, claims.UserID)
	if !ok {
		return
	}

	ticketType, err := h.ticketTypeUC.Create(c.Request.Context(), eventID, organizerID, application.CreateTicketTypeInput{
		Name:          req.Name,
		Description:   req.Description,
		PriceMinor:    req.PriceMinor,
		Currency:      req.Currency,
		QuantityTotal: req.QuantityTotal,
		SaleStart:     saleStart,
		SaleEnd:       saleEnd,
		MaxPerOrder:   req.MaxPerOrder,
		SortOrder:     req.SortOrder,
	})
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.Created(c, dto.ToTicketTypeResponse(ticketType))
}

// Update updates a ticket type (organizer only, must own the event).
func (h *TicketTypeHandler) Update(c *gin.Context) {
	claims, ok := middleware.UserFromCtx(c)
	if !ok {
		response.Unauthorized(c, "missing authorization token")
		return
	}
	if claims.Role != domain.RoleOrganizer {
		response.Forbidden(c, "only organizers can update ticket types")
		return
	}

	ticketTypeID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.BadRequest(c, "VALIDATION_FAILED", "invalid ticket type id", "id must be a UUID")
		return
	}

	var req dto.UpdateTicketTypeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "VALIDATION_FAILED", "invalid request payload", err.Error())
		return
	}

	input := application.UpdateTicketTypeInput{}
	if req.Name != nil {
		input.Name = req.Name
	}
	if req.Description != nil {
		input.Description = req.Description
	}
	if req.PriceMinor != nil {
		input.PriceMinor = req.PriceMinor
	}
	if req.Currency != nil {
		input.Currency = req.Currency
	}
	if req.QuantityTotal != nil {
		input.QuantityTotal = req.QuantityTotal
	}
	if req.SaleStart != nil {
		t, err := time.Parse(time.RFC3339, *req.SaleStart)
		if err != nil {
			response.BadRequest(c, "VALIDATION_FAILED", "invalid sale_start", "expected RFC3339 format")
			return
		}
		input.SaleStart = &t
	}
	if req.SaleEnd != nil {
		t, err := time.Parse(time.RFC3339, *req.SaleEnd)
		if err != nil {
			response.BadRequest(c, "VALIDATION_FAILED", "invalid sale_end", "expected RFC3339 format")
			return
		}
		input.SaleEnd = &t
	}
	if req.MaxPerOrder != nil {
		input.MaxPerOrder = req.MaxPerOrder
	}
	if req.Status != nil {
		status := domain.TicketTypeStatus(*req.Status)
		input.Status = &status
	}
	if req.SortOrder != nil {
		input.SortOrder = req.SortOrder
	}

	organizerID, ok := h.resolveOrganizerID(c, claims.UserID)
	if !ok {
		return
	}

	ticketType, err := h.ticketTypeUC.Update(c.Request.Context(), ticketTypeID, organizerID, input)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.OK(c, dto.ToTicketTypeResponse(ticketType))
}

// ListByEvent returns ticket types for an event (public).
func (h *TicketTypeHandler) ListByEvent(c *gin.Context) {
	eventID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.BadRequest(c, "VALIDATION_FAILED", "invalid event id", "id must be a UUID")
		return
	}

	ticketTypes, err := h.ticketTypeUC.ListByEvent(c.Request.Context(), eventID)
	if err != nil {
		response.HandleError(c, err)
		return
	}

	items := make([]dto.TicketTypeResponse, 0, len(ticketTypes))
	for _, t := range ticketTypes {
		items = append(items, dto.ToTicketTypeResponse(t))
	}
	response.OK(c, dto.TicketTypeListResponse{Items: items, Total: len(items)})
}

// Get returns a ticket type by ID (public).
func (h *TicketTypeHandler) Get(c *gin.Context) {
	ticketTypeID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.BadRequest(c, "VALIDATION_FAILED", "invalid ticket type id", "id must be a UUID")
		return
	}

	ticketType, err := h.ticketTypeUC.Get(c.Request.Context(), ticketTypeID)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.OK(c, dto.ToTicketTypeResponse(ticketType))
}

var _ = http.StatusOK
var _ = strings.TrimSpace
