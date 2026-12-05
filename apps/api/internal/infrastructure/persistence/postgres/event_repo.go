package postgres

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/switch247/ticket-sales-and-event-booking-system/api/internal/domain"
	"github.com/switch247/ticket-sales-and-event-booking-system/api/internal/infrastructure/persistence/postgres/model"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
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

func (r *eventRepo) Delete(ctx context.Context, id uuid.UUID) error {
	res := r.db.WithContext(ctx).Where("id = ?", id).Delete(&model.EventModel{})
	if res.Error != nil {
		return fmt.Errorf("failed to delete event: %w", res.Error)
	}
	if res.RowsAffected == 0 {
		return domain.NewNotFound("event", id)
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
	if !filter.IncludeExpired {
		query = query.Where("end_at > NOW()")
	}

	query = applyEventSearch(query, filter.Search)
	if filter.Category != "" && filter.Category.IsValid() {
		query = query.Where("category = ?", string(filter.Category))
	}
	if filter.From != nil {
		query = query.Where("start_at >= ?", *filter.From)
	}
	if filter.To != nil {
		query = query.Where("start_at <= ?", *filter.To)
	}
	if filter.MinPriceMinor != nil && filter.MaxPriceMinor != nil {
		query = query.Where(`EXISTS (SELECT 1 FROM ticket_types tt WHERE tt.event_id = events.id AND tt.status = 'active' AND tt.price_minor >= ? AND tt.price_minor <= ?)`, *filter.MinPriceMinor, *filter.MaxPriceMinor)
	} else if filter.MinPriceMinor != nil {
		query = query.Where(`EXISTS (SELECT 1 FROM ticket_types tt WHERE tt.event_id = events.id AND tt.status = 'active' AND tt.price_minor >= ?)`, *filter.MinPriceMinor)
	} else if filter.MaxPriceMinor != nil {
		query = query.Where(`EXISTS (SELECT 1 FROM ticket_types tt WHERE tt.event_id = events.id AND tt.status = 'active' AND tt.price_minor <= ?)`, *filter.MaxPriceMinor)
	}
	if filter.AgeLimit != nil {
		if *filter.AgeLimit == 0 {
			query = query.Where("min_age = 0")
		} else {
			query = query.Where("min_age >= ?", *filter.AgeLimit)
		}
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to count events: %w", err)
	}

	order := "CASE WHEN end_at > NOW() THEN 0 ELSE 1 END ASC, CASE WHEN end_at > NOW() THEN start_at END ASC, start_at DESC"
	switch strings.ToLower(strings.TrimSpace(filter.Sort)) {
	case "newest":
		order = "COALESCE(published_at, created_at) DESC, created_at DESC"
	case "featured":
		order = "CASE WHEN end_at > NOW() THEN 0 ELSE 1 END ASC, CASE WHEN is_featured = true AND (featured_until IS NULL OR featured_until > NOW()) THEN 0 ELSE 1 END ASC, CASE WHEN end_at > NOW() THEN start_at END ASC, start_at DESC"
	case "trending", "popular":
		order = "CASE WHEN end_at > NOW() THEN 0 ELSE 1 END ASC, popularity_score DESC, CASE WHEN end_at > NOW() THEN start_at END ASC, start_at DESC"
	case "availability":
		order = "CASE WHEN end_at > NOW() THEN 0 ELSE 1 END ASC, COALESCE((SELECT SUM(tt.quantity_total - tt.quantity_sold) FROM ticket_types tt WHERE tt.event_id = events.id AND tt.status = 'active'), 0) DESC, start_at ASC"
	case "price_asc":
		order = "CASE WHEN end_at > NOW() THEN 0 ELSE 1 END ASC, COALESCE((SELECT MIN(tt.price_minor) FROM ticket_types tt WHERE tt.event_id = events.id AND tt.status = 'active'), 0) ASC, start_at ASC"
	case "price_desc":
		order = "CASE WHEN end_at > NOW() THEN 0 ELSE 1 END ASC, COALESCE((SELECT MAX(tt.price_minor) FROM ticket_types tt WHERE tt.event_id = events.id AND tt.status = 'active'), 0) DESC, start_at ASC"
	}

	var rows []model.EventModel
	orderedQuery := query
	if term := strings.TrimSpace(filter.Search); term != "" && (strings.TrimSpace(filter.Sort) == "" || strings.EqualFold(strings.TrimSpace(filter.Sort), "date")) {
		orderedQuery = orderedQuery.Order(clause.Expr{
			SQL:  "CASE WHEN end_at > NOW() THEN 0 ELSE 1 END ASC, GREATEST(word_similarity(?, title), word_similarity(?, venue)) DESC, start_at ASC",
			Vars: []interface{}{term, term},
		})
	} else {
		orderedQuery = orderedQuery.Order(order)
	}
	if err := orderedQuery.
		Offset((filter.Page - 1) * filter.Limit).
		Limit(filter.Limit).
		Find(&rows).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to list events: %w", err)
	}

	events := make([]*domain.Event, 0, len(rows))
	eventIDs := make([]uuid.UUID, 0, len(rows))
	for i := range rows {
		ev := rows[i].ToDomain()
		events = append(events, ev)
		eventIDs = append(eventIDs, ev.ID)
	}

	if len(eventIDs) > 0 {
		type trendRow struct {
			EventID string `gorm:"column:event_id"`
			Qty     int64  `gorm:"column:qty"`
		}
		var trends []trendRow
		if err := r.db.WithContext(ctx).Raw(`
			SELECT bi.event_id::text AS event_id, COALESCE(SUM(bi.quantity), 0) AS qty
			FROM booking_items bi
			JOIN bookings b ON b.id = bi.booking_id
			WHERE bi.event_id IN ? AND b.status = 'paid' AND b.created_at >= NOW() - INTERVAL '7 days'
			GROUP BY bi.event_id
		`, eventIDs).Scan(&trends).Error; err == nil {
			trendMap := make(map[string]int64, len(trends))
			for _, tr := range trends {
				trendMap[tr.EventID] = tr.Qty
			}
			for _, ev := range events {
				if trendMap[ev.ID.String()] >= 3 {
					ev.IsTrending = true
				}
			}
		}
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

	query = applyEventSearch(query, filter.Search)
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
	if err := query.Order("start_at DESC, created_at DESC").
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

func applyEventSearch(query *gorm.DB, search string) *gorm.DB {
	term := strings.TrimSpace(search)
	if term == "" {
		return query
	}
	like := "%" + term + "%"
	return query.Where(
		`(title ILIKE ? OR venue ILIKE ? OR COALESCE(city, '') ILIKE ? OR description ILIKE ? OR COALESCE(tags::text, '') ILIKE ? OR word_similarity(?, title) > 0.3 OR word_similarity(?, venue) > 0.35)`,
		like, like, like, like, like, term, term,
	)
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
	if !event.EndAt.After(time.Now().UTC()) {
		return nil, domain.NewConflict("event", "cannot cancel an event after its end date has passed")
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

// RefreshTrendingScores recomputes popularity_score across all events and marks the top N upcoming published events as trending.
func (r *eventRepo) RefreshTrendingScores(ctx context.Context, topN int) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Exec(`
			UPDATE events e
			SET popularity_score = COALESCE(stats.score, 0),
			    is_trending = FALSE
			FROM (
				SELECT ev.id,
				       COALESCE(SUM(
				         CASE WHEN b.status = 'paid' THEN
				           (CASE WHEN b.created_at >= NOW() - INTERVAL '24 hours' THEN bi.quantity * 5 ELSE 0 END) +
				           (CASE WHEN b.created_at >= NOW() - INTERVAL '7 days' THEN bi.quantity * 2 ELSE 0 END) +
				           bi.quantity
				         ELSE 0 END
				       ), 0) AS score
				FROM events ev
				LEFT JOIN bookings b ON b.event_id = ev.id AND b.status = 'paid'
				LEFT JOIN booking_items bi ON bi.booking_id = b.id
				GROUP BY ev.id
			) stats
			WHERE e.id = stats.id
		`).Error; err != nil {
			return err
		}

		return tx.Exec(`
			UPDATE events
			SET is_trending = TRUE
			WHERE id IN (
				SELECT id
				FROM events
				WHERE status = 'published'
				  AND end_at > NOW()
				  AND popularity_score > 0
				ORDER BY popularity_score DESC, start_at ASC
				LIMIT ?
			)
		`, topN).Error
	})
}
