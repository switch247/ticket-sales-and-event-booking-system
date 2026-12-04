package postgres

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/brothers-it/ticket-platform/api/internal/domain"
	"github.com/brothers-it/ticket-platform/api/internal/infrastructure/persistence/postgres/model"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type eventRepo struct {
	db *gorm.DB
}

// NewEventRepository instantiates a PostgreSQL-backed EventRepository.
func NewEventRepository(db *gorm.DB) domain.EventRepository {
	return &eventRepo{db: db}
}

func (r *eventRepo) Create(ctx context.Context, e *domain.Event) error {
	m := model.FromDomainEvent(e)
	if err := r.db.WithContext(ctx).Create(m).Error; err != nil {
		return fmt.Errorf("failed to create event: %w", err)
	}
	*e = *m.ToDomain()
	return nil
}

func (r *eventRepo) FindByID(ctx context.Context, id uuid.UUID) (*domain.Event, error) {
	var m model.EventModel
	err := r.db.WithContext(ctx).Where("id = ?", id).First(&m).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, domain.NewNotFound("event", id)
		}
		return nil, fmt.Errorf("failed to find event by id: %w", err)
	}
	return m.ToDomain(), nil
}

func (r *eventRepo) FindBySlug(ctx context.Context, slug string) (*domain.Event, error) {
	var m model.EventModel
	err := r.db.WithContext(ctx).Where("slug = ?", slug).First(&m).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, domain.NewNotFound("event", slug)
		}
		return nil, fmt.Errorf("failed to find event by slug: %w", err)
	}
	return m.ToDomain(), nil
}

func (r *eventRepo) Update(ctx context.Context, e *domain.Event) error {
	m := model.FromDomainEvent(e)
	res := r.db.WithContext(ctx).
		Model(&model.EventModel{}).
		Where("id = ?", e.ID).
		Updates(map[string]any{
			"title":           m.Title,
			"slug":            m.Slug,
			"description":     m.Description,
			"category":        m.Category,
			"venue":           m.Venue,
			"start_at":        m.StartAt,
			"end_at":          m.EndAt,
			"timezone":        m.Timezone,
		"currency":        m.Currency,
			"cover_image_url": m.CoverImageURL,
			"status":          m.Status,
			"published_at":    m.PublishedAt,
			"cancelled_at":    m.CancelledAt,
			"updated_at":      m.UpdatedAt,
		})
	if res.Error != nil {
		return fmt.Errorf("failed to update event: %w", res.Error)
	}
	if res.RowsAffected == 0 {
		return domain.NewNotFound("event", e.ID)
	}
	return nil
}

func (r *eventRepo) ListPublished(ctx context.Context, filter domain.EventFilter) ([]*domain.Event, int64, error) {
	if filter.Page < 1 {
		filter.Page = 1
	}
	if filter.Limit < 1 || filter.Limit > 100 {
		filter.Limit = 20
	}

	query := r.db.WithContext(ctx).Model(&model.EventModel{}).Where("status = ?", string(domain.EventPublished))

	if strings.TrimSpace(filter.Search) != "" {
		query = query.Where("title ILIKE ?", "%"+filter.Search+"%")
	}
	if filter.Category != "" && filter.Category.IsValid() {
		query = query.Where("category = ?", string(filter.Category))
	}
	if filter.From != nil {
		query = query.Where("start_at >= ?", *filter.From)
	}
	if filter.To != nil {
		query = query.Where("start_at <= ?", *filter.To)
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to count events: %w", err)
	}

	order := "start_at ASC"
	var rows []model.EventModel
	if err := query.Order(order).
		Offset((filter.Page - 1) * filter.Limit).
		Limit(filter.Limit).
		Find(&rows).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to list events: %w", err)
	}

	events := make([]*domain.Event, 0, len(rows))
	for i := range rows {
		events = append(events, rows[i].ToDomain())
	}
	return events, total, nil
}

func (r *eventRepo) ListByOrganizer(ctx context.Context, organizerID uuid.UUID, filter domain.EventFilter) ([]*domain.Event, int64, error) {
	if filter.Page < 1 {
		filter.Page = 1
	}
	if filter.Limit < 1 || filter.Limit > 100 {
		filter.Limit = 20
	}

	query := r.db.WithContext(ctx).Model(&model.EventModel{}).Where("organizer_id = ?", organizerID)

	if strings.TrimSpace(filter.Search) != "" {
		query = query.Where("title ILIKE ?", "%"+filter.Search+"%")
	}
	if filter.Category != "" && filter.Category.IsValid() {
		query = query.Where("category = ?", string(filter.Category))
	}
	if filter.From != nil {
		query = query.Where("start_at >= ?", *filter.From)
	}
	if filter.To != nil {
		query = query.Where("start_at <= ?", *filter.To)
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to count organizer events: %w", err)
	}

	var rows []model.EventModel
	if err := query.Order("created_at DESC").
		Offset((filter.Page - 1) * filter.Limit).
		Limit(filter.Limit).
		Find(&rows).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to list organizer events: %w", err)
	}

	events := make([]*domain.Event, 0, len(rows))
	for i := range rows {
		events = append(events, rows[i].ToDomain())
	}
	return events, total, nil
}

// CanPublish checks whether the given organizer owns the event and it is in draft state.
func (r *eventRepo) CanPublish(ctx context.Context, eventID, organizerID uuid.UUID) (*domain.Event, error) {
	event, err := r.FindByID(ctx, eventID)
	if err != nil {
		return nil, err
	}
	if event.OrganizerID != organizerID {
		return nil, domain.NewForbidden("you do not own this event")
	}
	if event.Status != domain.EventDraft {
		return nil, domain.NewConflict("event", "only draft events can be published")
	}
	return event, nil
}

// CanCancel checks whether the given organizer owns the event and it can be cancelled.
func (r *eventRepo) CanCancel(ctx context.Context, eventID, organizerID uuid.UUID) (*domain.Event, error) {
	event, err := r.FindByID(ctx, eventID)
	if err != nil {
		return nil, err
	}
	if event.OrganizerID != organizerID {
		return nil, domain.NewForbidden("you do not own this event")
	}
	if event.Status == domain.EventCancelled {
		return nil, domain.NewConflict("event", "event is already cancelled")
	}
	if event.Status == domain.EventDraft {
		return nil, domain.NewConflict("event", "draft events cannot be cancelled")
	}
	return event, nil
}

// ExpirePastEvents marks published events whose end_at has passed. Called as a maintenance operation.
func (r *eventRepo) ExpirePastEvents(ctx context.Context, now time.Time) (int64, error) {
	res := r.db.WithContext(ctx).
		Model(&model.EventModel{}).
		Where("status = ? AND end_at < ?", string(domain.EventPublished), now).
		Updates(map[string]any{"status": string(domain.EventCancelled), "cancelled_at": &now})
	if res.Error != nil {
		return 0, fmt.Errorf("failed to expire past events: %w", res.Error)
	}
	return res.RowsAffected, nil
}
