package ratelimit

import (
	"sync"
	"time"

	"golang.org/x/time/rate"
)

// Limiter defines an IP or client-keyed rate limit interface.
type Limiter interface {
	Allow(key string) bool
	Close()
}

type clientLimiter struct {
	limiter  *rate.Limiter
	lastSeen time.Time
}

type memoryLimiter struct {
	mu       sync.Mutex
	clients  map[string]*clientLimiter
	rate     rate.Limit
	burst    int
	stopChan chan struct{}
}

// NewMemoryLimiter creates an in-memory token-bucket rate limiter with stale-client eviction.
func NewMemoryLimiter(r rate.Limit, burst int) Limiter {
	l := &memoryLimiter{
		clients:  make(map[string]*clientLimiter),
		rate:     r,
		burst:    burst,
		stopChan: make(chan struct{}),
	}
	go l.cleanupLoop(5*time.Minute, 10*time.Minute)
	return l
}

func (l *memoryLimiter) Allow(key string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()

	client, exists := l.clients[key]
	if !exists {
		client = &clientLimiter{
			limiter:  rate.NewLimiter(l.rate, l.burst),
			lastSeen: time.Now(),
		}
		l.clients[key] = client
	} else {
		client.lastSeen = time.Now()
	}

	return client.limiter.Allow()
}

func (l *memoryLimiter) cleanupLoop(interval, idleTimeout time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			l.mu.Lock()
			cutoff := time.Now().Add(-idleTimeout)
			for key, client := range l.clients {
				if client.lastSeen.Before(cutoff) {
					delete(l.clients, key)
				}
			}
			l.mu.Unlock()
		case <-l.stopChan:
			return
		}
	}
}

func (l *memoryLimiter) Close() {
	close(l.stopChan)
}

// TieredLimiters bundles quotas across distinct functional endpoint categories.
type TieredLimiters struct {
	GlobalSignup  Limiter // 50 calls per 5 minutes globally
	Listing       Limiter // 100 calls per minute per IP address
	ContentCUD    Limiter // 10 calls per minute for organizer mutations
	SensitiveAuth Limiter // 10 calls per minute
}

// NewTieredLimiters initializes token-bucket limiters for the platform endpoints.
func NewTieredLimiters() *TieredLimiters {
	return &TieredLimiters{
		GlobalSignup:  NewMemoryLimiter(rate.Every(6*time.Second), 50),
		Listing:       NewMemoryLimiter(rate.Every(600*time.Millisecond), 100),
		ContentCUD:    NewMemoryLimiter(rate.Every(6*time.Second), 10),
		SensitiveAuth: NewMemoryLimiter(rate.Limit(10), 20),
	}
}

// Close gracefully closes all active ticker goroutines.
func (t *TieredLimiters) Close() {
	if t.GlobalSignup != nil {
		t.GlobalSignup.Close()
	}
	if t.Listing != nil {
		t.Listing.Close()
	}
	if t.ContentCUD != nil {
		t.ContentCUD.Close()
	}
	if t.SensitiveAuth != nil {
		t.SensitiveAuth.Close()
	}
}
