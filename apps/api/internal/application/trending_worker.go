package application

import (
	"context"
	"time"

	"github.com/switch247/ticket-sales-and-event-booking-system/api/internal/domain"
)

// TrendingWorker periodically recomputes event popularity scores and marks
// top-performing upcoming events as trending.
type TrendingWorker struct {
	eventRepo domain.EventRepository
	interval  time.Duration
	topN      int
}

// NewTrendingWorker constructs a TrendingWorker with the given tick interval.
func NewTrendingWorker(eventRepo domain.EventRepository, interval time.Duration) *TrendingWorker {
	if interval <= 0 {
		interval = 10 * time.Minute
	}
	return &TrendingWorker{
		eventRepo: eventRepo,
		interval:  interval,
		topN:      10,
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

// RunOnce recomputes popularity_score for all events and flags the top N active
// upcoming events as is_trending = true via the event repository.
func (w *TrendingWorker) RunOnce(ctx context.Context) error {
	if w.eventRepo == nil {
		return nil
	}
	return w.eventRepo.RefreshTrendingScores(ctx, w.topN)
}
