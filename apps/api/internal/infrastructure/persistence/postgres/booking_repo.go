package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/switch247/ticket-sales-and-event-booking-system/api/internal/domain"
	"github.com/switch247/ticket-sales-and-event-booking-system/api/internal/infrastructure/persistence/postgres/model"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type bookingRepo struct {
	db *gorm.DB
}

// NewBookingRepository instantiates a PostgreSQL-backed BookingRepository.
func NewBookingRepository(db *gorm.DB) domain.BookingRepository {
	return &bookingRepo{db: db}
}

func (r *bookingRepo) Create(ctx context.Context, booking *domain.Booking, items []*domain.BookingItem) error {
	m := model.BookingModel{
		ID:               booking.ID,
		Reference:        booking.Reference,
		UserID:           booking.UserID,
		EventID:          booking.EventID,
		Channel:          string(booking.Channel),
		Status:           string(booking.Status),
		SubtotalMinor:    booking.SubtotalMinor,
		PlatformFeeMinor: booking.PlatformFeeMinor,
		TotalMinor:       booking.TotalMinor,
		Currency:         booking.Currency,
		POSUserID:        booking.POSUserID,
		CustomerName:     booking.CustomerName,
		CustomerPhone:    booking.CustomerPhone,
		IdempotencyKey:   booking.IdempotencyKey,
		ExpiresAt:        booking.ExpiresAt,
		PaidAt:           booking.PaidAt,
		CancelledAt:      booking.CancelledAt,
		CreatedAt:        booking.CreatedAt,
		UpdatedAt:        booking.UpdatedAt,
	}
	if err := r.db.WithContext(ctx).Create(&m).Error; err != nil {
		return fmt.Errorf("failed to create booking: %w", err)
	}

	itemModels := make([]model.BookingItemModel, 0, len(items))
	for _, it := range items {
		itemModels = append(itemModels, model.BookingItemModel{
			ID:             it.ID,
			BookingID:      it.BookingID,
			TicketTypeID:   it.TicketTypeID,
			Quantity:       it.Quantity,
			UnitPriceMinor: it.UnitPriceMinor,
			LineTotalMinor: it.LineTotalMinor,
			CreatedAt:      it.CreatedAt,
		})
	}
	if len(itemModels) > 0 {
		if err := r.db.WithContext(ctx).Create(&itemModels).Error; err != nil {
			return fmt.Errorf("failed to create booking items: %w", err)
		}
	}

	*booking = *m.ToDomain()
	return nil
}

func (r *bookingRepo) FindByID(ctx context.Context, id uuid.UUID) (*domain.Booking, error) {
	var m model.BookingModel
	err := r.db.WithContext(ctx).Where("id = ?", id).First(&m).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, domain.NewNotFound("booking", id)
		}
		return nil, fmt.Errorf("failed to find booking by id: %w", err)
	}
	return m.ToDomain(), nil
}

func (r *bookingRepo) ListByUser(ctx context.Context, userID uuid.UUID, page, limit int) ([]*domain.Booking, int64, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 20
	}

	query := r.db.WithContext(ctx).Model(&model.BookingModel{}).Where("user_id = ?", userID)

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to count bookings: %w", err)
	}

	var rows []model.BookingModel
	if err := query.Order("created_at DESC").
		Offset((page - 1) * limit).
		Limit(limit).
		Find(&rows).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to list bookings: %w", err)
	}

	bookings := make([]*domain.Booking, 0, len(rows))
	for i := range rows {
		bookings = append(bookings, rows[i].ToDomain())
	}
	return bookings, total, nil
}

func (r *bookingRepo) ListByEvent(ctx context.Context, eventID uuid.UUID, page, limit int) ([]*domain.Booking, int64, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 20
	}

	query := r.db.WithContext(ctx).Model(&model.BookingModel{}).Where("event_id = ?", eventID)

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to count event bookings: %w", err)
	}

	var rows []model.BookingModel
	if err := query.Order("created_at DESC").
		Offset((page - 1) * limit).
		Limit(limit).
		Find(&rows).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to list event bookings: %w", err)
	}

	bookings := make([]*domain.Booking, 0, len(rows))
	for i := range rows {
		bookings = append(bookings, rows[i].ToDomain())
	}
	return bookings, total, nil
}

// ListExpired returns pending bookings whose reservation window has expired.
func (r *bookingRepo) ListExpired(ctx context.Context, now time.Time) ([]*domain.Booking, error) {
	var rows []model.BookingModel
	if err := r.db.WithContext(ctx).
		Where("status = ? AND expires_at IS NOT NULL AND expires_at < ?",
			string(domain.BookingPending), now).
		Order("expires_at ASC").
		Find(&rows).Error; err != nil {
		return nil, fmt.Errorf("failed to list expired bookings: %w", err)
	}
	bookings := make([]*domain.Booking, 0, len(rows))
	for i := range rows {
		bookings = append(bookings, rows[i].ToDomain())
	}
	return bookings, nil
}

// ListPaidOnlineByEvent returns all paid online bookings for an event.
func (r *bookingRepo) ListPaidOnlineByEvent(ctx context.Context, eventID uuid.UUID) ([]*domain.Booking, error) {
	var rows []model.BookingModel
	if err := r.db.WithContext(ctx).
		Where("event_id = ? AND channel = ? AND status = ?",
			eventID, string(domain.ChannelOnline), string(domain.BookingPaid)).
		Find(&rows).Error; err != nil {
		return nil, fmt.Errorf("failed to list paid online bookings: %w", err)
	}
	bookings := make([]*domain.Booking, 0, len(rows))
	for i := range rows {
		bookings = append(bookings, rows[i].ToDomain())
	}
	return bookings, nil
}

func (r *bookingRepo) ListItemsByBooking(ctx context.Context, bookingID uuid.UUID) ([]*domain.BookingItem, error) {
	var rows []model.BookingItemModel
	if err := r.db.WithContext(ctx).
		Where("booking_id = ?", bookingID).
		Order("created_at ASC").
		Find(&rows).Error; err != nil {
		return nil, fmt.Errorf("failed to list booking items: %w", err)
	}
	items := make([]*domain.BookingItem, 0, len(rows))
	for i := range rows {
		items = append(items, rows[i].ToDomain())
	}
	return items, nil
}

type ticketRepo struct {
	db *gorm.DB
}

// NewTicketRepository instantiates a PostgreSQL-backed TicketRepository.
func NewTicketRepository(db *gorm.DB) domain.TicketRepository {
	return &ticketRepo{db: db}
}

func (r *ticketRepo) CreateBatch(ctx context.Context, tickets []*domain.Ticket) error {
	models := make([]model.TicketModel, 0, len(tickets))
	for _, t := range tickets {
		models = append(models, model.TicketModel{
			ID:           t.ID,
			TicketNumber: t.TicketNumber,
			QRToken:      t.QRToken,
			BookingID:    t.BookingID,
			EventID:      t.EventID,
			TicketTypeID: t.TicketTypeID,
			Status:       string(t.Status),
			IssuedAt:     t.IssuedAt,
			UsedAt:       t.UsedAt,
			UsedBy:       t.UsedBy,
			CreatedAt:    t.CreatedAt,
			UpdatedAt:    t.UpdatedAt,
		})
	}
	if err := r.db.WithContext(ctx).Create(&models).Error; err != nil {
		return fmt.Errorf("failed to create tickets: %w", err)
	}
	return nil
}

func (r *ticketRepo) FindByQRToken(ctx context.Context, qrToken string) (*domain.Ticket, error) {
	var m model.TicketModel
	err := r.db.WithContext(ctx).Where("qr_token = ?", qrToken).First(&m).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, domain.NewNotFound("ticket", qrToken)
		}
		return nil, fmt.Errorf("failed to find ticket by qr token: %w", err)
	}
	return m.ToDomain(), nil
}

func (r *ticketRepo) ListByBooking(ctx context.Context, bookingID uuid.UUID) ([]*domain.Ticket, error) {
	var rows []model.TicketModel
	if err := r.db.WithContext(ctx).
		Where("booking_id = ?", bookingID).
		Order("created_at ASC").
		Find(&rows).Error; err != nil {
		return nil, fmt.Errorf("failed to list tickets by booking: %w", err)
	}
	tickets := make([]*domain.Ticket, 0, len(rows))
	for i := range rows {
		tickets = append(tickets, rows[i].ToDomain())
	}
	return tickets, nil
}

func (r *ticketRepo) ListByUser(ctx context.Context, userID uuid.UUID, page, limit int) ([]*domain.Ticket, int64, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 20
	}

	// Join tickets with bookings to filter by user
	query := r.db.WithContext(ctx).
		Model(&model.TicketModel{}).
		Joins("JOIN bookings ON bookings.id = tickets.booking_id").
		Where("bookings.user_id = ?", userID)

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to count user tickets: %w", err)
	}

	var rows []model.TicketModel
	if err := query.Order("tickets.created_at DESC").
		Offset((page - 1) * limit).
		Limit(limit).
		Find(&rows).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to list user tickets: %w", err)
	}

	tickets := make([]*domain.Ticket, 0, len(rows))
	for i := range rows {
		tickets = append(tickets, rows[i].ToDomain())
	}
	return tickets, total, nil
}

func (r *ticketRepo) MarkUsed(ctx context.Context, ticketID, usedBy uuid.UUID) error {
	now := time.Now().UTC()
	res := r.db.WithContext(ctx).
		Model(&model.TicketModel{}).
		Where("id = ? AND status = ?", ticketID, string(domain.TicketValid)).
		Updates(map[string]any{
			"status":     string(domain.TicketUsed),
			"used_at":    &now,
			"used_by":    &usedBy,
			"updated_at": now,
		})
	if res.Error != nil {
		return fmt.Errorf("failed to mark ticket as used: %w", res.Error)
	}
	if res.RowsAffected == 0 {
		return domain.NewConflict("ticket", "ticket could not be checked in (already used or not found)")
	}
	return nil
}
