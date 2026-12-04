package application

import (
	"context"
	"time"
)

// ExpirationReaper periodically releases expired pending booking reservations
// and restores their reserved ticket inventory so that unpaid reservations do
// not hold inventory indefinitely.
type ExpirationReaper struct {
	bookingUC BookingUseCase
	interval  time.Duration
}

// NewExpirationReaper constructs a reaper that runs at the given interval.
func NewExpirationReaper(bookingUC BookingUseCase, interval time.Duration) *ExpirationReaper {
	if interval <= 0 {
		interval = time.Minute
	}
	return &ExpirationReaper{bookingUC: bookingUC, interval: interval}
}

// Start runs the expiration loop until ctx is cancelled.
func (r *ExpirationReaper) Start(ctx context.Context) {
	ticker := time.NewTicker(r.interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if _, err := r.bookingUC.ReleaseExpiredReservations(ctx, time.Now().UTC()); err != nil {
				// Log and continue; the next tick retries automatically.
				_ = err
			}
		}
	}
}
