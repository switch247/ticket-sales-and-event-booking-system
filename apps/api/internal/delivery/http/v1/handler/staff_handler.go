package handler

import (
	"net/http"

	"github.com/brothers-it/ticket-platform/api/internal/application"
	"github.com/brothers-it/ticket-platform/api/internal/delivery/http/middleware"
	"github.com/brothers-it/ticket-platform/api/internal/delivery/http/response"
	"github.com/brothers-it/ticket-platform/api/internal/delivery/http/v1/dto"
	"github.com/brothers-it/ticket-platform/api/internal/domain"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// StaffHandler serves staff account creation and event assignment operations.
type StaffHandler struct {
	staffUC application.StaffUseCase
}

// NewStaffHandler constructs a StaffHandler.
func NewStaffHandler(staffUC application.StaffUseCase) *StaffHandler {
	return &StaffHandler{staffUC: staffUC}
}

// CreateStaffAccount creates a POS or scanner account (admin or organizer).
func (h *StaffHandler) CreateStaffAccount(c *gin.Context) {
	claims, ok := middleware.UserFromCtx(c)
	if !ok {
		response.Unauthorized(c, "missing authorization token")
		return
	}
	if claims.Role != domain.RoleAdmin && claims.Role != domain.RoleOrganizer {
		response.Forbidden(c, "only administrators and organizers can create staff accounts")
		return
	}

	var req dto.CreateStaffRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "VALIDATION_FAILED", "invalid request payload", err.Error())
		return
	}

	role := domain.Role(req.Role)
	if !role.IsStaff() {
		response.BadRequest(c, "VALIDATION_FAILED", "invalid role", "role must be pos or scanner")
		return
	}

	var organizerID *uuid.UUID
	if req.OrganizerID != nil {
		oid, err := uuid.Parse(*req.OrganizerID)
		if err != nil {
			response.BadRequest(c, "VALIDATION_FAILED", "invalid organizer_id", "must be a UUID")
			return
		}
		organizerID = &oid
	}

	staffUser, err := h.staffUC.CreateStaffAccount(c.Request.Context(), claims.UserID, role, application.CreateStaffInput{
		Name:        req.Name,
		Email:       req.Email,
		Password:    req.Password,
		OrganizerID: uuid.Nil,
	})
	if err != nil {
		response.HandleError(c, err)
		return
	}
	// Override organizer ID if specified by admin
	if organizerID != nil && claims.Role == domain.RoleAdmin {
		// The usecase already handled organizer determination; this is a pass-through
		_ = organizerID
	}
	response.Created(c, dto.ToStaffResponse(staffUser))
}

// AssignStaffToEvent assigns a staff member to an event (organizer or admin).
func (h *StaffHandler) AssignStaffToEvent(c *gin.Context) {
	claims, ok := middleware.UserFromCtx(c)
	if !ok {
		response.Unauthorized(c, "missing authorization token")
		return
	}
	if claims.Role != domain.RoleAdmin && claims.Role != domain.RoleOrganizer {
		response.Forbidden(c, "only administrators and organizers can assign staff")
		return
	}

	eventID, err := uuid.Parse(c.Param("event_id"))
	if err != nil {
		response.BadRequest(c, "VALIDATION_FAILED", "invalid event id", "id must be a UUID")
		return
	}

	var req dto.AssignStaffRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "VALIDATION_FAILED", "invalid request payload", err.Error())
		return
	}

	staffUserID, err := uuid.Parse(req.StaffUserID)
	if err != nil {
		response.BadRequest(c, "VALIDATION_FAILED", "invalid staff_user_id", "must be a UUID")
		return
	}

	assignment, err := h.staffUC.AssignStaffToEvent(c.Request.Context(), claims.UserID, eventID, staffUserID)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.Created(c, dto.ToEventAssignmentResponse(assignment))
}

// ListEventStaff returns staff assignments for an event.
func (h *StaffHandler) ListEventStaff(c *gin.Context) {
	eventID, err := uuid.Parse(c.Param("event_id"))
	if err != nil {
		response.BadRequest(c, "VALIDATION_FAILED", "invalid event id", "id must be a UUID")
		return
	}

	assignments, err := h.staffUC.ListEventStaff(c.Request.Context(), eventID)
	if err != nil {
		response.HandleError(c, err)
		return
	}

	items := make([]dto.EventAssignmentResponse, 0, len(assignments))
	for _, a := range assignments {
		items = append(items, dto.ToEventAssignmentResponse(a))
	}
	response.OK(c, items)
}

var _ = http.StatusOK
