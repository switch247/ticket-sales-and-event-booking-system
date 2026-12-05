package worker_test

import (
	"context"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/switch247/ticket-sales-and-event-booking-system/api/internal/worker"
)

func TestNoopEmailDispatcher(t *testing.T) {
	d := worker.NewNoopEmailDispatcher()
	ctx := context.Background()

	assert.NoError(t, d.DispatchWelcomeEmail(ctx, "test@example.com", "Test User"))
	assert.NoError(t, d.DispatchPasswordResetEmail(ctx, "test@example.com", "token123"))
	assert.NoError(t, d.DispatchTicketSaleEmail(ctx, "test@example.com", "Test User", "Test Event", "Venue", "2026-01-01", "TKT-123", "qr-token-123", "BK-123", "100.00"))
	d.Close()
}

func TestAsyncEmailDispatcher_Lifecycle(t *testing.T) {
	var processedCount int32
	ctx := context.Background()

	dispatcher := worker.NewInMemoryEmailDispatcher(5, func(job worker.EmailJob) error {
		atomic.AddInt32(&processedCount, 1)
		return nil
	})

	assert.NoError(t, dispatcher.DispatchWelcomeEmail(ctx, "welcome@example.com", "Alice"))
	assert.NoError(t, dispatcher.DispatchPasswordResetEmail(ctx, "reset@example.com", "tok456"))
	assert.NoError(t, dispatcher.DispatchTicketSaleEmail(ctx, "sale@example.com", "Bob", "Event", "Venue", "2026-01-01", "TKT-1", "qr-1", "BK-1", "100.00"))

	// Allow worker goroutine to process items
	time.Sleep(50 * time.Millisecond)
	dispatcher.Close()

	assert.Equal(t, int32(3), atomic.LoadInt32(&processedCount))
}

func TestAsyncEmailDispatcher_BufferFullDrop(t *testing.T) {
	ctx := context.Background()
	// Zero buffer size defaults to 100
	dDefault := worker.NewInMemoryEmailDispatcher(0, nil)
	assert.NoError(t, dDefault.DispatchWelcomeEmail(ctx, "a@b.com", "A"))
	assert.NoError(t, dDefault.DispatchPasswordResetEmail(ctx, "a@b.com", "token"))
	dDefault.Close()

	// Full channel overflow check
	dFull := worker.NewInMemoryEmailDispatcher(1, func(job worker.EmailJob) error {
		time.Sleep(100 * time.Millisecond)
		return nil
	})

	// Dispatch multiple to trigger non-blocking drop
	for i := 0; i < 10; i++ {
		_ = dFull.DispatchWelcomeEmail(ctx, "overflow@test.local", "User")
		_ = dFull.DispatchPasswordResetEmail(ctx, "overflow@test.local", "token")
	}
	dFull.Close()
}
