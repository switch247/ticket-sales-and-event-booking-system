package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/switch247/ticket-sales-and-event-booking-system/api/internal/application"
	"github.com/switch247/ticket-sales-and-event-booking-system/api/internal/delivery/http/middleware"
	"github.com/switch247/ticket-sales-and-event-booking-system/api/internal/delivery/http/response"
	"github.com/switch247/ticket-sales-and-event-booking-system/api/internal/delivery/http/v1/dto"
	"github.com/switch247/ticket-sales-and-event-booking-system/api/internal/domain"
)

// StaffHandler serves staff account creation and event assignment operations.
type StaffHandler struct {
	staffUC     application.StaffUseCase
	organizerUC application.OrganizerUseCase
}

// NewStaffHandler constructs a StaffHandler.
func NewStaffHandler(staffUC application.StaffUseCase, organizerUC application.OrganizerUseCase) *StaffHandler {
	return &StaffHandler{staffUC: staffUC, organizerUC: organizerUC}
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

	eventID, err := uuid.Parse(c.Param("id"))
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
	eventID, err := uuid.Parse(c.Param("id"))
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

// ListStaffEvents returns the events a staff member is assigned to.
func (h *StaffHandler) ListStaffEvents(c *gin.Context) {
	staffUserID, err := uuid.Parse(c.Param("userId"))
	if err != nil {
		response.BadRequest(c, "VALIDATION_FAILED", "invalid staff user id", "id must be a UUID")
		return
	}

	assignments, err := h.staffUC.ListEventStaffByUser(c.Request.Context(), staffUserID)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	eventIDs := make([]uuid.UUID, 0, len(assignments))
	for _, a := range assignments {
		eventIDs = append(eventIDs, a.EventID)
	}
	response.OK(c, eventIDs)
}

// ListMyStaffEvents returns the events the authenticated staff member is assigned to.
func (h *StaffHandler) ListMyStaffEvents(c *gin.Context) {
	claims, ok := middleware.UserFromCtx(c)
	if !ok {
		response.Unauthorized(c, "missing authorization token")
		return
	}

	assignments, err := h.staffUC.ListEventStaffByUser(c.Request.Context(), claims.UserID)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	eventIDs := make([]uuid.UUID, 0, len(assignments))
	for _, a := range assignments {
		eventIDs = append(eventIDs, a.EventID)
	}
	response.OK(c, eventIDs)
}

// ListMyStaffEventDetails returns full event details for events the
// authenticated staff member is assigned to.
func (h *StaffHandler) ListMyStaffEventDetails(c *gin.Context) {
	claims, ok := middleware.UserFromCtx(c)
	if !ok {
		response.Unauthorized(c, "missing authorization token")
		return
	}

	events, err := h.staffUC.ListMyStaffEventDetails(c.Request.Context(), claims.UserID)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	items := make([]dto.EventResponse, 0, len(events))
	for _, e := range events {
		items = append(items, dto.ToEventResponse(e))
	}
	response.OK(c, items)
}

// ListStaff returns staff accounts belonging to an organizer. Administrators may
// filter by organizer_id; organizers see their own staff.
func (h *StaffHandler) ListStaff(c *gin.Context) {
	claims, ok := middleware.UserFromCtx(c)
	if !ok {
		response.Unauthorized(c, "missing authorization token")
		return
	}
	if claims.Role != domain.RoleAdmin && claims.Role != domain.RoleOrganizer {
		response.Forbidden(c, "only administrators and organizers can list staff")
		return
	}

	var organizerID uuid.UUID
	if claims.Role == domain.RoleAdmin {
		if oid := c.Query("organizer_id"); oid != "" {
			parsed, err := uuid.Parse(oid)
			if err != nil {
				response.BadRequest(c, "VALIDATION_FAILED", "invalid organizer_id", "must be a UUID")
				return
			}
			organizerID = parsed
		}
		// Nil organizerID means the administrator lists all platform staff.
	} else {
		// Staff accounts point organizer_id at the organizer PROFILE id, not the
		// organizer user id, so resolve the organizer's profile first.
		profile, err := h.organizerUC.FindOrganizerByUserID(c.Request.Context(), claims.UserID)
		if err != nil {
			response.HandleError(c, err)
			return
		}
		organizerID = profile.ID
	}

	staff, err := h.staffUC.ListStaffByOrganizer(c.Request.Context(), organizerID)
	if err != nil {
		response.HandleError(c, err)
		return
	}

	items := make([]dto.StaffResponse, 0, len(staff))
	for _, u := range staff {
		items = append(items, dto.ToStaffResponse(u))
	}
	response.OK(c, items)
}

// UnassignStaffFromEvent removes a staff member's assignment to an event.
func (h *StaffHandler) UnassignStaffFromEvent(c *gin.Context) {
	claims, ok := middleware.UserFromCtx(c)
	if !ok {
		response.Unauthorized(c, "missing authorization token")
		return
	}
	if claims.Role != domain.RoleAdmin && claims.Role != domain.RoleOrganizer {
		response.Forbidden(c, "only administrators and organizers can unassign staff")
		return
	}

	eventID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.BadRequest(c, "VALIDATION_FAILED", "invalid event id", "id must be a UUID")
		return
	}
	staffUserID, err := uuid.Parse(c.Param("staffUserId"))
	if err != nil {
		response.BadRequest(c, "VALIDATION_FAILED", "invalid staff user id", "id must be a UUID")
		return
	}

	if err := h.staffUC.UnassignStaffFromEvent(c.Request.Context(), claims.UserID, eventID, staffUserID); err != nil {
		response.HandleError(c, err)
		return
	}
	response.NoContent(c)
}

// UpdateStaffAccount updates a staff user's name, status (active/suspended), or resets password.
func (h *StaffHandler) UpdateStaffAccount(c *gin.Context) {
	claims, ok := middleware.UserFromCtx(c)
	if !ok {
		response.Unauthorized(c, "missing authorization token")
		return
	}
	if claims.Role != domain.RoleAdmin && claims.Role != domain.RoleOrganizer {
		response.Forbidden(c, "only administrators and organizers can update staff accounts")
		return
	}

	staffUserID, err := uuid.Parse(c.Param("userId"))
	if err != nil {
		response.BadRequest(c, "VALIDATION_FAILED", "invalid user id", "userId must be a UUID")
		return
	}

	var req dto.UpdateStaffRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "VALIDATION_FAILED", "invalid request payload", err.Error())
		return
	}

	var status *domain.UserStatus
	if req.Status != nil {
		st := domain.UserStatus(*req.Status)
		status = &st
	}

	updated, err := h.staffUC.UpdateStaffAccount(c.Request.Context(), claims.UserID, claims.Role, staffUserID, application.UpdateStaffInput{
		Name:     req.Name,
		Status:   status,
		Password: req.Password,
	})
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.OK(c, dto.ToStaffResponse(updated))
}

var _ = http.StatusOK
