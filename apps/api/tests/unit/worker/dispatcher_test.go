package worker_test

import (
	"context"
	"sync/atomic"
	"testing"
	"time"

	"github.com/brothers-it/ticket-platform/api/internal/worker"
	"github.com/stretchr/testify/assert"
)

func TestNoopEmailDispatcher(t *testing.T) {
	d := worker.NewNoopEmailDispatcher()
	ctx := context.Background()

	assert.NoError(t, d.DispatchWelcomeEmail(ctx, "test@example.com", "Test User"))
	assert.NoError(t, d.DispatchPasswordResetEmail(ctx, "test@example.com", "token123"))
	d.Close()
}

func TestAsyncEmailDispatcher_Lifecycle(t *testing.T) {
	var processedCount int32
	ctx := context.Background()

	dispatcher := worker.NewAsyncEmailDispatcher(5, func(job worker.EmailJob) {
		atomic.AddInt32(&processedCount, 1)
	})

	assert.NoError(t, dispatcher.DispatchWelcomeEmail(ctx, "welcome@example.com", "Alice"))
	assert.NoError(t, dispatcher.DispatchPasswordResetEmail(ctx, "reset@example.com", "tok456"))

	// Allow worker goroutine to process items
	time.Sleep(50 * time.Millisecond)
	dispatcher.Close()

	assert.Equal(t, int32(2), atomic.LoadInt32(&processedCount))
}

func TestAsyncEmailDispatcher_BufferFullDrop(t *testing.T) {
	ctx := context.Background()
	// Zero buffer size defaults to 100
	dDefault := worker.NewAsyncEmailDispatcher(0, nil)
	assert.NoError(t, dDefault.DispatchWelcomeEmail(ctx, "a@b.com", "A"))
	assert.NoError(t, dDefault.DispatchPasswordResetEmail(ctx, "a@b.com", "token"))
	dDefault.Close()

	// Full channel overflow check
	dFull := worker.NewAsyncEmailDispatcher(1, func(job worker.EmailJob) {
		time.Sleep(100 * time.Millisecond)
	})

	// Dispatch multiple to trigger non-blocking drop
	for i := 0; i < 10; i++ {
		_ = dFull.DispatchWelcomeEmail(ctx, "overflow@test.local", "User")
		_ = dFull.DispatchPasswordResetEmail(ctx, "overflow@test.local", "token")
	}
	dFull.Close()
}
