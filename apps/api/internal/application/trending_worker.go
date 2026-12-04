package application

import (
	"context"
	"time"

	"gorm.io/gorm"
)

// TrendingWorker periodically recomputes event popularity scores and marks
// top-performing upcoming events as trending.
type TrendingWorker struct {
	db       *gorm.DB
	interval time.Duration
	topN     int
}

// NewTrendingWorker constructs a TrendingWorker with the given tick interval.
func NewTrendingWorker(db *gorm.DB, interval time.Duration) *TrendingWorker {
	if interval <= 0 {
		interval = 10 * time.Minute
	}
	return &TrendingWorker{
		db:       db,
		interval: interval,
		topN:     10,
	}
}

// Start runs an immediate pass and then recalculates popularity on every tick
// until ctx is cancelled.
func (w *TrendingWorker) Start(ctx context.Context) {
	_ = w.RunOnce(ctx)
	ticker := time.NewTicker(w.interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			_ = w.RunOnce(ctx)
		}
	}
}

// RunOnce recomputes popularity_score for all events using weighted ticket
// velocity (24h * 5 + 7d * 2 + all-time * 1) and flags the top N active
// upcoming events as is_trending = true.
func (w *TrendingWorker) RunOnce(ctx context.Context) error {
	if w.db == nil {
		return nil
	}
	return w.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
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
		`, w.topN).Error
	})
}
