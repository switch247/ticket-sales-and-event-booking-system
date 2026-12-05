package handler

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/switch247/ticket-sales-and-event-booking-system/api/internal/application"
	"github.com/switch247/ticket-sales-and-event-booking-system/api/internal/delivery/http/middleware"
	"github.com/switch247/ticket-sales-and-event-booking-system/api/internal/delivery/http/response"
	"github.com/switch247/ticket-sales-and-event-booking-system/api/internal/delivery/http/v1/dto"
	"github.com/switch247/ticket-sales-and-event-booking-system/api/internal/domain"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// EventHandler serves event CRUD, public catalog, and real-time availability operations.
type EventHandler struct {
	eventUC     application.EventUseCase
	ttRepo      domain.TicketTypeRepository
	organizerUC application.OrganizerUseCase
}

// NewEventHandler constructs an EventHandler.
func NewEventHandler(eventUC application.EventUseCase, ttRepo domain.TicketTypeRepository, organizerUC application.OrganizerUseCase) *EventHandler {
	return &EventHandler{eventUC: eventUC, ttRepo: ttRepo, organizerUC: organizerUC}
}

func (h *EventHandler) resolveOrganizer(c *gin.Context, userID uuid.UUID, requireApproved bool) (uuid.UUID, bool) {
	if h.organizerUC == nil {
		return userID, true
	}
	profile, err := h.organizerUC.FindOrganizerByUserID(c.Request.Context(), userID)
	if err != nil {
		response.HandleError(c, err)
		return uuid.Nil, false
	}
	if requireApproved && profile.ApprovalStatus != domain.OrganizerApproved {
		response.Forbidden(c, "organizer account must be approved before creating or publishing events")
		return uuid.Nil, false
	}
	return profile.ID, true
}

// Create creates a new event (organizer only).
func (h *EventHandler) Create(c *gin.Context) {
	claims, ok := middleware.UserFromCtx(c)
	if !ok {
		response.Unauthorized(c, "missing authorization token")
		return
	}
	if claims.Role != domain.RoleOrganizer {
		response.Forbidden(c, "only organizers can create events")
		return
	}

	var req dto.CreateEventRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "VALIDATION_FAILED", "invalid request payload", err.Error())
		return
	}

	startAt, err := time.Parse(time.RFC3339, req.StartAt)
	if err != nil {
		response.BadRequest(c, "VALIDATION_FAILED", "invalid start_at", "expected RFC3339 format")
		return
	}
	endAt, err := time.Parse(time.RFC3339, req.EndAt)
	if err != nil {
		response.BadRequest(c, "VALIDATION_FAILED", "invalid end_at", "expected RFC3339 format")
		return
	}

	organizerID, ok := h.resolveOrganizer(c, claims.UserID, true)
	if !ok {
		return
	}

	event, err := h.eventUC.Create(c.Request.Context(), organizerID, claims.UserID, application.CreateEventInput{
		Title:       req.Title,
		Slug:        req.Slug,
		Description: req.Description,
		Category:    domain.EventCategory(req.Category),
		Venue:       req.Venue,
		StartAt:     startAt,
		EndAt:       endAt,
		Timezone:    req.Timezone,
		Currency:    req.Currency,
		CoverImage:  req.CoverImage,
	})
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.Created(c, dto.ToEventResponse(event))
}

// Publish publishes a draft event (organizer only, must own the event).
func (h *EventHandler) Publish(c *gin.Context) {
	claims, ok := middleware.UserFromCtx(c)
	if !ok {
		response.Unauthorized(c, "missing authorization token")
		return
	}
	if claims.Role != domain.RoleOrganizer {
		response.Forbidden(c, "only organizers can publish events")
		return
	}

	eventID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.BadRequest(c, "VALIDATION_FAILED", "invalid event id", "id must be a UUID")
		return
	}

	organizerID, ok := h.resolveOrganizer(c, claims.UserID, true)
	if !ok {
		return
	}

	event, err := h.eventUC.Publish(c.Request.Context(), eventID, organizerID)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.OK(c, dto.ToEventResponse(event))
}

// Cancel cancels an event (organizer only, must own the event).
func (h *EventHandler) Cancel(c *gin.Context) {
	claims, ok := middleware.UserFromCtx(c)
	if !ok {
		response.Unauthorized(c, "missing authorization token")
		return
	}
	if claims.Role != domain.RoleOrganizer {
		response.Forbidden(c, "only organizers can cancel events")
		return
	}

	eventID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.BadRequest(c, "VALIDATION_FAILED", "invalid event id", "id must be a UUID")
		return
	}

	organizerID, ok := h.resolveOrganizer(c, claims.UserID, false)
	if !ok {
		return
	}

	event, err := h.eventUC.Cancel(c.Request.Context(), eventID, organizerID)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.OK(c, dto.ToEventResponse(event))
}

// AdminCancel cancels any event (administrator moderation).
func (h *EventHandler) AdminCancel(c *gin.Context) {
	eventID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.BadRequest(c, "VALIDATION_FAILED", "invalid event id", "id must be a UUID")
		return
	}

	event, err := h.eventUC.AdminCancel(c.Request.Context(), eventID)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.OK(c, dto.ToEventResponse(event))
}

// AdminSetFeatured sets or clears time-limited featured status on an event.
func (h *EventHandler) AdminSetFeatured(c *gin.Context) {
	eventID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.BadRequest(c, "VALIDATION_FAILED", "invalid event id", "id must be a UUID")
		return
	}
	var req dto.FeatureEventRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "VALIDATION_FAILED", "invalid request payload", err.Error())
		return
	}
	var featuredUntil *time.Time
	if req.IsFeatured {
		hours := req.DurationHours
		if hours <= 0 {
			hours = 168 // default 7 days
		}
		t := time.Now().UTC().Add(time.Duration(hours) * time.Hour)
		featuredUntil = &t
	}
	event, err := h.eventUC.AdminSetFeatured(c.Request.Context(), eventID, req.IsFeatured, featuredUntil)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.OK(c, dto.ToEventResponse(event))
}

// Get returns an event by ID (public).
func (h *EventHandler) Get(c *gin.Context) {
	eventID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.BadRequest(c, "VALIDATION_FAILED", "invalid event id", "id must be a UUID")
		return
	}

	event, err := h.eventUC.Get(c.Request.Context(), eventID)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.OK(c, dto.ToEventResponse(event))
}

// GetBySlug returns an event by slug (public).
func (h *EventHandler) GetBySlug(c *gin.Context) {
	event, err := h.eventUC.GetBySlug(c.Request.Context(), c.Param("slug"))
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.OK(c, dto.ToEventResponse(event))
}

// Update updates an event (organizer only, must own the event).
func (h *EventHandler) Update(c *gin.Context) {
	claims, ok := middleware.UserFromCtx(c)
	if !ok {
		response.Unauthorized(c, "missing authorization token")
		return
	}
	if claims.Role != domain.RoleOrganizer {
		response.Forbidden(c, "only organizers can update events")
		return
	}

	eventID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.BadRequest(c, "VALIDATION_FAILED", "invalid event id", "id must be a UUID")
		return
	}

	var req dto.UpdateEventRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "VALIDATION_FAILED", "invalid request payload", err.Error())
		return
	}

	input := application.UpdateEventInput{}
	if req.Title != nil {
		input.Title = req.Title
	}
	if req.Description != nil {
		input.Description = req.Description
	}
	if req.Category != nil {
		cat := domain.EventCategory(*req.Category)
		input.Category = &cat
	}
	if req.Venue != nil {
		input.Venue = req.Venue
	}
	if req.StartAt != nil {
		t, err := time.Parse(time.RFC3339, *req.StartAt)
		if err != nil {
			response.BadRequest(c, "VALIDATION_FAILED", "invalid start_at", "expected RFC3339 format")
			return
		}
		input.StartAt = &t
	}
	if req.EndAt != nil {
		t, err := time.Parse(time.RFC3339, *req.EndAt)
		if err != nil {
			response.BadRequest(c, "VALIDATION_FAILED", "invalid end_at", "expected RFC3339 format")
			return
		}
		input.EndAt = &t
	}
	if req.Timezone != nil {
		input.Timezone = req.Timezone
	}
	if req.Currency != nil {
		input.Currency = req.Currency
	}
	if req.CoverImage != nil {
		input.CoverImage = req.CoverImage
	}

	organizerID, ok := h.resolveOrganizer(c, claims.UserID, false)
	if !ok {
		return
	}

	event, err := h.eventUC.Update(c.Request.Context(), eventID, organizerID, input)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.OK(c, dto.ToEventResponse(event))
}

// Delete removes a draft event owned by the authenticated organizer.
func (h *EventHandler) Delete(c *gin.Context) {
	claims, ok := middleware.UserFromCtx(c)
	if !ok {
		response.Unauthorized(c, "missing authorization token")
		return
	}

	eventID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.BadRequest(c, "VALIDATION_FAILED", "invalid event id", "id must be a UUID")
		return
	}

	organizerID, ok := h.resolveOrganizer(c, claims.UserID, false)
	if !ok {
		return
	}

	if err := h.eventUC.Delete(c.Request.Context(), eventID, organizerID); err != nil {
		response.HandleError(c, err)
		return
	}
	response.OK(c, gin.H{"deleted": true})
}
func (h *EventHandler) ListPublished(c *gin.Context) {
	var req dto.EventFilterRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.BadRequest(c, "VALIDATION_FAILED", "invalid query parameters", err.Error())
		return
	}

	page := req.Page
	if page < 1 {
		page = 1
	}
	limit := req.Limit
	if limit < 1 || limit > 100 {
		limit = 20
	}

	var from, to *time.Time
	if req.From != "" {
		t, err := time.Parse(time.RFC3339, req.From)
		if err != nil {
			response.BadRequest(c, "VALIDATION_FAILED", "invalid from", "expected RFC3339 format")
			return
		}
		from = &t
	}
	if req.To != "" {
		t, err := time.Parse(time.RFC3339, req.To)
		if err != nil {
			response.BadRequest(c, "VALIDATION_FAILED", "invalid to", "expected RFC3339 format")
			return
		}
		to = &t
	}

	var category domain.EventCategory
	if req.Category != "" {
		category = domain.EventCategory(req.Category)
		if !category.IsValid() {
			response.BadRequest(c, "VALIDATION_FAILED", "invalid category", "must be concert, conference, workshop, sports, or other")
			return
		}
	}

	events, total, err := h.eventUC.ListPublished(c.Request.Context(), domain.EventFilter{
		Search:         strings.TrimSpace(req.Search),
		Category:       category,
		From:           from,
		To:             to,
		MinPriceMinor:  req.MinPrice,
		MaxPriceMinor:  req.MaxPrice,
		AgeLimit:       req.AgeLimit,
		Sort:           strings.TrimSpace(req.Sort),
		IncludeExpired: req.IncludeExpired,
		Page:           page,
		Limit:          limit,
	})
	if err != nil {
		response.HandleError(c, err)
		return
	}

	items := make([]dto.EventResponse, 0, len(events))
	for _, e := range events {
		items = append(items, dto.ToEventResponse(e))
	}
	response.OKWithMeta(c, dto.EventListResponse{
		Items: items,
		Total: total,
		Page:  page,
		Limit: limit,
	}, response.Meta{Total: total, Page: page, Limit: limit})
}

// AdminListByOrganizer returns all events owned by an organizer (administrators).
func (h *EventHandler) AdminListByOrganizer(c *gin.Context) {
	organizerID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.BadRequest(c, "VALIDATION_FAILED", "invalid organizer id", "must be a UUID")
		return
	}

	var req dto.EventFilterRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.BadRequest(c, "VALIDATION_FAILED", "invalid query parameters", err.Error())
		return
	}

	page := req.Page
	if page < 1 {
		page = 1
	}
	limit := req.Limit
	if limit < 1 || limit > 100 {
		limit = 20
	}

	var from, to *time.Time
	if req.From != "" {
		t, err := time.Parse(time.RFC3339, req.From)
		if err != nil {
			response.BadRequest(c, "VALIDATION_FAILED", "invalid from", "expected RFC3339 format")
			return
		}
		from = &t
	}
	if req.To != "" {
		t, err := time.Parse(time.RFC3339, req.To)
		if err != nil {
			response.BadRequest(c, "VALIDATION_FAILED", "invalid to", "expected RFC3339 format")
			return
		}
		to = &t
	}

	var category domain.EventCategory
	if req.Category != "" {
		category = domain.EventCategory(req.Category)
		if !category.IsValid() {
			response.BadRequest(c, "VALIDATION_FAILED", "invalid category", "must be concert, conference, workshop, sports, or other")
			return
		}
	}

	events, total, err := h.eventUC.ListByOrganizer(c.Request.Context(), organizerID, domain.EventFilter{
		Search:   strings.TrimSpace(req.Search),
		Category: category,
		From:     from,
		To:       to,
		Page:     page,
		Limit:    limit,
	})
	if err != nil {
		response.HandleError(c, err)
		return
	}

	items := make([]dto.EventResponse, 0, len(events))
	for _, e := range events {
		items = append(items, dto.ToEventResponse(e))
	}
	response.OKWithMeta(c, dto.EventListResponse{
		Items: items,
		Total: total,
		Page:  page,
		Limit: limit,
	}, response.Meta{Total: total, Page: page, Limit: limit})
}

// StreamAvailability pushes the current ticket-type availability for an event as
// Server-Sent Events so clients can reflect near real-time inventory changes.
func (h *EventHandler) StreamAvailability(c *gin.Context) {
	eventID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.BadRequest(c, "VALIDATION_FAILED", "invalid event id", "id must be a UUID")
		return
	}
	if _, err := h.eventUC.Get(c.Request.Context(), eventID); err != nil {
		response.HandleError(c, err)
		return
	}

	c.Header("Content-Type", "text/event-stream")
	c.Header("Cache-Control", "no-cache, no-transform")
	c.Header("Connection", "keep-alive")
	c.Header("X-Accel-Buffering", "no")

	send := func() bool {
		types, err := h.ttRepo.ListByEvent(c.Request.Context(), eventID)
		if err != nil {
			msg, _ := json.Marshal(gin.H{"error": err.Error()})
			fmt.Fprintf(c.Writer, "event: error\ndata: %s\n\n", msg)
			c.Writer.(http.Flusher).Flush()
			return true
		}
		out := make([]gin.H, 0, len(types))
		for _, t := range types {
			out = append(out, gin.H{
				"id":             t.ID,
				"name":           t.Name,
				"quantity_total": t.QuantityTotal,
				"quantity_sold":  t.QuantitySold,
				"remaining":      t.Remaining(),
			})
		}
		payload, _ := json.Marshal(out)
		fmt.Fprintf(c.Writer, "event: availability\ndata: %s\n\n", payload)
		c.Writer.(http.Flusher).Flush()
		return true
	}

	// Send an initial snapshot immediately.
	_ = send()
	// Keep the stream open and re-emit availability every 3 seconds until the
	// client disconnects, providing near real-time inventory updates without
	// requiring a page reload.
	for {
		select {
		case <-c.Request.Context().Done():
			return
		case <-time.After(3 * time.Second):
			if !send() {
				return
			}
		}
	}
}

// ListByOrganizer returns events owned by the authenticated organizer.
func (h *EventHandler) ListByOrganizer(c *gin.Context) {
	claims, ok := middleware.UserFromCtx(c)
	if !ok {
		response.Unauthorized(c, "missing authorization token")
		return
	}
	if claims.Role != domain.RoleOrganizer {
		response.Forbidden(c, "only organizers can list their own events")
		return
	}

	var req dto.EventFilterRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.BadRequest(c, "VALIDATION_FAILED", "invalid query parameters", err.Error())
		return
	}

	page := req.Page
	if page < 1 {
		page = 1
	}
	limit := req.Limit
	if limit < 1 || limit > 100 {
		limit = 20
	}

	var from, to *time.Time
	if req.From != "" {
		t, err := time.Parse(time.RFC3339, req.From)
		if err != nil {
			response.BadRequest(c, "VALIDATION_FAILED", "invalid from", "expected RFC3339 format")
			return
		}
		from = &t
	}
	if req.To != "" {
		t, err := time.Parse(time.RFC3339, req.To)
		if err != nil {
			response.BadRequest(c, "VALIDATION_FAILED", "invalid to", "expected RFC3339 format")
			return
		}
		to = &t
	}

	var category domain.EventCategory
	if req.Category != "" {
		category = domain.EventCategory(req.Category)
		if !category.IsValid() {
			response.BadRequest(c, "VALIDATION_FAILED", "invalid category", "must be concert, conference, workshop, sports, or other")
			return
		}
	}

	// Events are owned by the organizer PROFILE (not the user account), so
	// resolve the profile belonging to the authenticated organizer user.
	profile, err := h.organizerUC.FindOrganizerByUserID(c.Request.Context(), claims.UserID)
	if err != nil {
		response.HandleError(c, err)
		return
	}

	events, total, err := h.eventUC.ListByOrganizer(c.Request.Context(), profile.ID, domain.EventFilter{
		Search:   strings.TrimSpace(req.Search),
		Category: category,
		From:     from,
		To:       to,
		Page:     page,
		Limit:    limit,
	})
	if err != nil {
		response.HandleError(c, err)
		return
	}

	items := make([]dto.EventResponse, 0, len(events))
	for _, e := range events {
		items = append(items, dto.ToEventResponse(e))
	}
	response.OKWithMeta(c, dto.EventListResponse{
		Items: items,
		Total: total,
		Page:  page,
		Limit: limit,
	}, response.Meta{Total: total, Page: page, Limit: limit})
}

var _ = http.StatusOK
