package handler

import (
	"strconv"

	"github.com/switch247/ticket-sales-and-event-booking-system/api/internal/application"
	"github.com/switch247/ticket-sales-and-event-booking-system/api/internal/delivery/http/middleware"
	"github.com/switch247/ticket-sales-and-event-booking-system/api/internal/delivery/http/response"
	"github.com/switch247/ticket-sales-and-event-booking-system/api/internal/delivery/http/v1/dto"
	"github.com/switch247/ticket-sales-and-event-booking-system/api/internal/domain"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// OrganizerHandler serves organizer self-service and the admin approval queue.
type OrganizerHandler struct {
	organizerUC application.OrganizerUseCase
}

// NewOrganizerHandler constructs an OrganizerHandler.
func NewOrganizerHandler(organizerUC application.OrganizerUseCase) *OrganizerHandler {
	return &OrganizerHandler{organizerUC: organizerUC}
}

// Me returns the authenticated organizer's business profile.
func (h *OrganizerHandler) Me(c *gin.Context) {
	claims, ok := middleware.UserFromCtx(c)
	if !ok {
		response.Unauthorized(c, "missing authorization token")
		return
	}

	profile, err := h.organizerUC.Me(c.Request.Context(), claims.UserID)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.OK(c, dto.ToOrganizerProfileResponse(profile))
}

// UpdateMe updates the authenticated organizer's business profile without resetting approval status.
func (h *OrganizerHandler) UpdateMe(c *gin.Context) {
	claims, ok := middleware.UserFromCtx(c)
	if !ok {
		response.Unauthorized(c, "missing authorization token")
		return
	}
	var req dto.UpdateOrganizerProfileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "VALIDATION_FAILED", "invalid request payload", err.Error())
		return
	}

	profile, err := h.organizerUC.UpdateMe(c.Request.Context(), claims.UserID, application.UpdateOrganizerProfileInput{
		BusinessName:  req.BusinessName,
		BusinessPhone: req.BusinessPhone,
		TaxID:         req.TaxID,
		Description:   req.Description,
	})
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.OK(c, dto.ToOrganizerProfileResponse(profile))
}

// Get returns a single organizer profile (administrators).
func (h *OrganizerHandler) Get(c *gin.Context) {
	organizerID, ok := parseOrganizerID(c)
	if !ok {
		return
	}
	profile, err := h.organizerUC.FindOrganizer(c.Request.Context(), organizerID)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.OK(c, dto.ToOrganizerProfileResponse(profile))
}

// List returns the organizer approval queue for administrators.
func (h *OrganizerHandler) List(c *gin.Context) {
	status := domain.OrganizerApprovalStatus(c.DefaultQuery("status", string(domain.OrganizerPending)))
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))

	profiles, total, err := h.organizerUC.List(c.Request.Context(), status, page, limit)
	if err != nil {
		response.HandleError(c, err)
		return
	}

	items := make([]dto.OrganizerProfileResponse, 0, len(profiles))
	for _, profile := range profiles {
		items = append(items, dto.ToOrganizerProfileResponse(profile))
	}
	response.OKWithMeta(c, items, response.Meta{Total: total, Page: page, Limit: limit})
}

// Approve marks a pending organizer as approved.
func (h *OrganizerHandler) Approve(c *gin.Context) {
	organizerID, ok := parseOrganizerID(c)
	if !ok {
		return
	}
	claims, ok := middleware.UserFromCtx(c)
	if !ok {
		response.Unauthorized(c, "missing authorization token")
		return
	}

	profile, err := h.organizerUC.Approve(c.Request.Context(), organizerID, claims.UserID)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.OK(c, dto.ToOrganizerProfileResponse(profile))
}

// Reject marks a pending organizer as rejected with a reason.
func (h *OrganizerHandler) Reject(c *gin.Context) {
	organizerID, ok := parseOrganizerID(c)
	if !ok {
		return
	}
	claims, ok := middleware.UserFromCtx(c)
	if !ok {
		response.Unauthorized(c, "missing authorization token")
		return
	}

	var req dto.RejectOrganizerRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "VALIDATION_FAILED", "invalid request payload", err.Error())
		return
	}

	profile, err := h.organizerUC.Reject(c.Request.Context(), organizerID, claims.UserID, req.Reason)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.OK(c, dto.ToOrganizerProfileResponse(profile))
}

func parseOrganizerID(c *gin.Context) (uuid.UUID, bool) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.BadRequest(c, "VALIDATION_FAILED", "invalid organizer id", "id must be a UUID")
		return uuid.Nil, false
	}
	return id, true
}
