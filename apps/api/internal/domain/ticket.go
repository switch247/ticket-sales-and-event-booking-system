package domain

import (
	"context"
	"time"

	"github.com/google/uuid"
)

// TicketStatus tracks whether an electronic ticket is valid for entry.
type TicketStatus string

const (
	TicketValid     TicketStatus = "valid"
	TicketUsed      TicketStatus = "used"
	TicketCancelled TicketStatus = "cancelled"
	TicketRefunded  TicketStatus = "refunded"
)

// Ticket is an individual electronic ticket with a unique QR token.
type Ticket struct {
	ID           uuid.UUID
	TicketNumber string
	QRToken      string
	BookingID    uuid.UUID
	EventID      uuid.UUID
	TicketTypeID uuid.UUID
	Status       TicketStatus
	IssuedAt     time.Time
	UsedAt       *time.Time
	UsedBy       *uuid.UUID
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

// TicketRepository is the persistence contract for electronic tickets.
type TicketRepository interface {
	CreateBatch(ctx context.Context, tickets []*Ticket) error
	FindByQRToken(ctx context.Context, qrToken string) (*Ticket, error)
	ListByBooking(ctx context.Context, bookingID uuid.UUID) ([]*Ticket, error)
	ListByUser(ctx context.Context, userID uuid.UUID, page, limit int) ([]*Ticket, int64, error)
	MarkUsed(ctx context.Context, ticketID, usedBy uuid.UUID) error
}

// EventAssignmentRepository is the persistence contract for event staff assignments.
type EventAssignmentRepository interface {
	Create(ctx context.Context, assignment *EventAssignment) error
	ListByEvent(ctx context.Context, eventID uuid.UUID) ([]*EventAssignment, error)
	ListByUser(ctx context.Context, userID uuid.UUID) ([]*EventAssignment, error)
	Delete(ctx context.Context, id uuid.UUID) error
	// DeleteByEventAndUser removes a staff member's assignment to an event.
	DeleteByEventAndUser(ctx context.Context, eventID, userID uuid.UUID) error
	Exists(ctx context.Context, eventID, userID uuid.UUID, role Role) (bool, error)
	IsStaff(ctx context.Context, eventID, userID uuid.UUID) (bool, error)
}

// CheckInMethod records how a ticket was presented at the gate.
type CheckInMethod string

const (
	CheckInQR     CheckInMethod = "qr"
	CheckInManual CheckInMethod = "manual"
)

// CheckIn is the immutable attendance record for a ticket.
type CheckIn struct {
	ID          uuid.UUID
	TicketID    uuid.UUID
	EventID     uuid.UUID
	ScannerID   uuid.UUID
	Method      CheckInMethod
	CheckedInAt time.Time
	CreatedAt   time.Time
}

// EventAssignment assigns a POS or scanner staff account to an event.
type EventAssignment struct {
	ID             uuid.UUID
	EventID        uuid.UUID
	UserID         uuid.UUID
	AssignmentRole Role // pos or scanner
	AssignedBy     uuid.UUID
	CreatedAt      time.Time
}
