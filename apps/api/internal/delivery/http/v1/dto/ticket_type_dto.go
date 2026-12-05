package dto

import (
	"time"

	"github.com/google/uuid"
	"github.com/switch247/ticket-sales-and-event-booking-system/api/internal/domain"
)

// TicketTypeResponse represents a ticket type returned by the API.
type TicketTypeResponse struct {
	ID            uuid.UUID               `json:"id"`
	EventID       uuid.UUID               `json:"event_id"`
	Name          string                  `json:"name"`
	Description   *string                 `json:"description,omitempty"`
	PriceMinor    int64                   `json:"price_minor"`
	Currency      string                  `json:"currency"`
	QuantityTotal int                     `json:"quantity_total"`
	QuantitySold  int                     `json:"quantity_sold"`
	Remaining     int                     `json:"remaining"`
	SaleStart     time.Time               `json:"sale_start"`
	SaleEnd       time.Time               `json:"sale_end"`
	MaxPerOrder   int                     `json:"max_per_order"`
	Status        domain.TicketTypeStatus `json:"status"`
	SortOrder     int                     `json:"sort_order"`
	CreatedAt     time.Time               `json:"created_at"`
	UpdatedAt     time.Time               `json:"updated_at"`
}

// ToTicketTypeResponse maps a domain ticket type to its API representation.
func ToTicketTypeResponse(t *domain.TicketType) TicketTypeResponse {
	if t == nil {
		return TicketTypeResponse{}
	}
	return TicketTypeResponse{
		ID:            t.ID,
		EventID:       t.EventID,
		Name:          t.Name,
		Description:   t.Description,
		PriceMinor:    t.PriceMinor,
		Currency:      t.Currency,
		QuantityTotal: t.QuantityTotal,
		QuantitySold:  t.QuantitySold,
		Remaining:     t.Remaining(),
		SaleStart:     t.SaleStart,
		SaleEnd:       t.SaleEnd,
		MaxPerOrder:   t.MaxPerOrder,
		Status:        t.Status,
		SortOrder:     t.SortOrder,
		CreatedAt:     t.CreatedAt,
		UpdatedAt:     t.UpdatedAt,
	}
}

// CreateTicketTypeRequest is the payload for creating a ticket type.
type CreateTicketTypeRequest struct {
	Name          string  `json:"name" binding:"required,min=2,max=120"`
	Description   *string `json:"description" binding:"omitempty"`
	PriceMinor    int64   `json:"price_minor" binding:"required,min=0"`
	Currency      string  `json:"currency" binding:"omitempty,len=3"`
	QuantityTotal int     `json:"quantity_total" binding:"required,gt=0"`
	SaleStart     string  `json:"sale_start" binding:"required"`
	SaleEnd       string  `json:"sale_end" binding:"required"`
	MaxPerOrder   int     `json:"max_per_order" binding:"omitempty,gt=0"`
	SortOrder     int     `json:"sort_order" binding:"omitempty,gte=0"`
}

// UpdateTicketTypeRequest is the payload for updating a ticket type.
type UpdateTicketTypeRequest struct {
	Name          *string `json:"name" binding:"omitempty,min=2,max=120"`
	Description   *string `json:"description" binding:"omitempty"`
	PriceMinor    *int64  `json:"price_minor" binding:"omitempty,min=0"`
	Currency      *string `json:"currency" binding:"omitempty,len=3"`
	QuantityTotal *int    `json:"quantity_total" binding:"omitempty,gt=0"`
	SaleStart     *string `json:"sale_start" binding:"omitempty"`
	SaleEnd       *string `json:"sale_end" binding:"omitempty"`
	MaxPerOrder   *int    `json:"max_per_order" binding:"omitempty,gt=0"`
	Status        *string `json:"status" binding:"omitempty,oneof=active inactive"`
	SortOrder     *int    `json:"sort_order" binding:"omitempty,gte=0"`
}

// TicketTypeListResponse wraps ticket types for an event.
type TicketTypeListResponse struct {
	Items []TicketTypeResponse `json:"items"`
	Total int                  `json:"total"`
}

// StaffResponse represents a staff user returned by the API.
type StaffResponse struct {
	ID                 uuid.UUID   `json:"id"`
	Name               string      `json:"name"`
	Email              string      `json:"email"`
	Role               domain.Role `json:"role"`
	Status             string      `json:"status"`
	OrganizerID        *uuid.UUID  `json:"organizer_id,omitempty"`
	MustChangePassword bool        `json:"must_change_password"`
	CreatedAt          time.Time   `json:"created_at"`
}

// ToStaffResponse maps a domain user to a staff API representation.
func ToStaffResponse(u *domain.User) StaffResponse {
	if u == nil {
		return StaffResponse{}
	}
	return StaffResponse{
		ID:                 u.ID,
		Name:               u.Name,
		Email:              u.Email,
		Role:               u.Role,
		Status:             string(u.Status),
		OrganizerID:        u.OrganizerID,
		MustChangePassword: u.MustChangePassword,
		CreatedAt:          u.CreatedAt,
	}
}

// CreateStaffRequest is the payload for creating a staff account.
type CreateStaffRequest struct {
	Name        string  `json:"name" binding:"required,min=2,max=150"`
	Email       string  `json:"email" binding:"required,email,max=255"`
	Password    string  `json:"password" binding:"required,min=8,max=128"`
	Role        string  `json:"role" binding:"required,oneof=pos scanner"`
	OrganizerID *string `json:"organizer_id" binding:"omitempty,uuid"`
}

// AssignStaffRequest is the payload for assigning staff to an event.
type AssignStaffRequest struct {
	StaffUserID string `json:"staff_user_id" binding:"required,uuid"`
}

// UpdateStaffRequest updates mutable staff properties (name, status, or password reset).
type UpdateStaffRequest struct {
	Name     *string `json:"name" binding:"omitempty,min=2,max=150"`
	Status   *string `json:"status" binding:"omitempty,oneof=active suspended"`
	Password *string `json:"password" binding:"omitempty,min=8,max=128"`
}

// EventAssignmentResponse represents a staff assignment returned by the API.
type EventAssignmentResponse struct {
	ID             uuid.UUID   `json:"id"`
	EventID        uuid.UUID   `json:"event_id"`
	UserID         uuid.UUID   `json:"user_id"`
	AssignmentRole domain.Role `json:"assignment_role"`
	AssignedBy     uuid.UUID   `json:"assigned_by"`
	CreatedAt      time.Time   `json:"created_at"`
}

// ToEventAssignmentResponse maps a domain assignment to its API representation.
func ToEventAssignmentResponse(a *domain.EventAssignment) EventAssignmentResponse {
	if a == nil {
		return EventAssignmentResponse{}
	}
	return EventAssignmentResponse{
		ID:             a.ID,
		EventID:        a.EventID,
		UserID:         a.UserID,
		AssignmentRole: a.AssignmentRole,
		AssignedBy:     a.AssignedBy,
		CreatedAt:      a.CreatedAt,
	}
}
