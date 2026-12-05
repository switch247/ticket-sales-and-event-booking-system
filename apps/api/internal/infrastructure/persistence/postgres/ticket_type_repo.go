package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/switch247/ticket-sales-and-event-booking-system/api/internal/domain"
	"github.com/switch247/ticket-sales-and-event-booking-system/api/internal/infrastructure/persistence/postgres/model"
	"gorm.io/gorm"
)

type ticketTypeRepo struct {
	db *gorm.DB
}

// NewTicketTypeRepository instantiates a PostgreSQL-backed TicketTypeRepository.
func NewTicketTypeRepository(db *gorm.DB) domain.TicketTypeRepository {
	return &ticketTypeRepo{db: db}
}

func (r *ticketTypeRepo) Create(ctx context.Context, t *domain.TicketType) error {
	m := model.FromDomainTicketType(t)
	if err := r.db.WithContext(ctx).Create(m).Error; err != nil {
		return fmt.Errorf("failed to create ticket type: %w", err)
	}
	*t = *m.ToDomain()
	return nil
}

func (r *ticketTypeRepo) FindByID(ctx context.Context, id uuid.UUID) (*domain.TicketType, error) {
	var m model.TicketTypeModel
	err := r.db.WithContext(ctx).Where("id = ?", id).First(&m).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, domain.NewNotFound("ticket_type", id)
		}
		return nil, fmt.Errorf("failed to find ticket type by id: %w", err)
	}
	return m.ToDomain(), nil
}

func (r *ticketTypeRepo) ListByEvent(ctx context.Context, eventID uuid.UUID) ([]*domain.TicketType, error) {
	var rows []model.TicketTypeModel
	if err := r.db.WithContext(ctx).
		Where("event_id = ?", eventID).
		Order("sort_order ASC, created_at ASC").
		Find(&rows).Error; err != nil {
		return nil, fmt.Errorf("failed to list ticket types by event: %w", err)
	}
	types := make([]*domain.TicketType, 0, len(rows))
	for i := range rows {
		types = append(types, rows[i].ToDomain())
	}
	return types, nil
}

func (r *ticketTypeRepo) Update(ctx context.Context, t *domain.TicketType) error {
	m := model.FromDomainTicketType(t)
	res := r.db.WithContext(ctx).
		Model(&model.TicketTypeModel{}).
		Where("id = ?", t.ID).
		Updates(map[string]any{
			"name":           m.Name,
			"description":    m.Description,
			"price_minor":    m.PriceMinor,
			"currency":       m.Currency,
			"quantity_total": m.QuantityTotal,
			"quantity_sold":  m.QuantitySold,
			"sale_start":     m.SaleStart,
			"sale_end":       m.SaleEnd,
			"max_per_order":  m.MaxPerOrder,
			"status":         m.Status,
			"sort_order":     m.SortOrder,
			"updated_at":     m.UpdatedAt,
		})
	if res.Error != nil {
		return fmt.Errorf("failed to update ticket type: %w", res.Error)
	}
	if res.RowsAffected == 0 {
		return domain.NewNotFound("ticket_type", t.ID)
	}
	return nil
}

func (r *ticketTypeRepo) IncrementSold(ctx context.Context, ticketTypeID uuid.UUID, quantity int) error {
	res := r.db.WithContext(ctx).
		Model(&model.TicketTypeModel{}).
		Where("id = ? AND quantity_sold + ? <= quantity_total", ticketTypeID, quantity).
		UpdateColumn("quantity_sold", gorm.Expr("quantity_sold + ?", quantity))
	if res.Error != nil {
		return fmt.Errorf("failed to increment sold count: %w", res.Error)
	}
	if res.RowsAffected == 0 {
		return domain.NewConflict("ticket_type", "not enough tickets remaining")
	}
	return nil
}
