package domain

import (
	"context"
	"time"
)

// RateLimiter specifies the contract for rate limiting adapters.
// Both in-memory (token bucket) and Redis (sliding window) adapters implement this interface.
type RateLimiter interface {
	// Allow checks whether an operation identified by key is permitted within the limit and window.
	// Returns allowed boolean, remaining retry-after duration (if denied), and any storage error.
	Allow(ctx context.Context, key string, limit int, window time.Duration) (bool, time.Duration, error)
}
