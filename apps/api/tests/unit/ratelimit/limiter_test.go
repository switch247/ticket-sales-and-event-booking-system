package ratelimit_test

import (
	"testing"
	"time"

	"github.com/switch247/ticket-sales-and-event-booking-system/api/internal/infrastructure/ratelimit"
	"github.com/stretchr/testify/assert"
	"golang.org/x/time/rate"
)

func TestMemoryLimiter_BurstAndThrottle(t *testing.T) {
	// 2 tokens per second with burst of 2
	limiter := ratelimit.NewMemoryLimiter(rate.Limit(2), 2)
	defer limiter.Close()

	ip := "192.168.1.100"

	// Initial burst: 2 allowed
	assert.True(t, limiter.Allow(ip))
	assert.True(t, limiter.Allow(ip))

	// Third request immediately exceeds burst capacity
	assert.False(t, limiter.Allow(ip))

	// Wait 600ms (more than 1 token replenish rate at 2/sec)
	time.Sleep(600 * time.Millisecond)
	assert.True(t, limiter.Allow(ip))
}

func TestMemoryLimiter_ClientIsolation(t *testing.T) {
	limiter := ratelimit.NewMemoryLimiter(rate.Limit(1), 1)
	defer limiter.Close()

	ipA := "10.0.0.1"
	ipB := "10.0.0.2"

	// Exhaust client A's quota
	assert.True(t, limiter.Allow(ipA))
	assert.False(t, limiter.Allow(ipA))

	// Client B is unaffected
	assert.True(t, limiter.Allow(ipB))
	assert.False(t, limiter.Allow(ipB))
}

func TestTieredLimiters_Quotas(t *testing.T) {
	tiered := ratelimit.NewTieredLimiters()
	defer tiered.Close()

	// 1. Content CUD has burst of 10 (10 calls per minute)
	cudUser := "user-organizer-123"
	for i := 0; i < 10; i++ {
		assert.True(t, tiered.ContentCUD.Allow(cudUser), "CUD call %d should be allowed", i+1)
	}
	assert.False(t, tiered.ContentCUD.Allow(cudUser), "11th CUD call must be throttled")

	// 2. Global Signup has capacity of 50
	for i := 0; i < 50; i++ {
		assert.True(t, tiered.GlobalSignup.Allow("global:signup"), "Signup %d should be allowed", i+1)
	}
	assert.False(t, tiered.GlobalSignup.Allow("global:signup"), "51st signup call must be throttled")

	// 3. Listing has capacity of 100
	listIP := "192.168.1.50"
	for i := 0; i < 100; i++ {
		assert.True(t, tiered.Listing.Allow(listIP), "Listing call %d should be allowed", i+1)
	}
	assert.False(t, tiered.Listing.Allow(listIP), "101st listing call must be throttled")
}

func TestTieredLimiters_NilSafeClose(t *testing.T) {
	tiered := &ratelimit.TieredLimiters{}
	assert.NotPanics(t, func() {
		tiered.Close()
	})
}
