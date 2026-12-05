package middleware

import (
	"github.com/switch247/ticket-sales-and-event-booking-system/api/internal/delivery/http/response"
	"github.com/switch247/ticket-sales-and-event-booking-system/api/internal/infrastructure/ratelimit"
	"github.com/gin-gonic/gin"
)

// KeyFunc extracts a partition key from the request context.
type KeyFunc func(c *gin.Context) string

// IPKey extracts the client IP address.
func IPKey(c *gin.Context) string {
	return c.ClientIP()
}

// GlobalKey returns a constant partition key for global rate limiting.
func GlobalKey(key string) KeyFunc {
	return func(c *gin.Context) string {
		return key
	}
}

// UserOrIPKey returns the authenticated user ID if present, otherwise the remote IP.
func UserOrIPKey(c *gin.Context) string {
	if claims, ok := UserFromCtx(c); ok {
		return claims.UserID.String()
	}
	return c.ClientIP()
}

// RateLimit enforces request quotas keyed by the client IP address.
func RateLimit(limiter ratelimit.Limiter) gin.HandlerFunc {
	return RateLimitWithKey(limiter, IPKey)
}

// RateLimitWithKey enforces request quotas using a custom key extractor.
func RateLimitWithKey(limiter ratelimit.Limiter, keyFn KeyFunc) gin.HandlerFunc {
	return func(c *gin.Context) {
		if limiter == nil {
			c.Next()
			return
		}

		key := keyFn(c)
		if !limiter.Allow(key) {
			response.TooManyRequests(c, "too many requests, please try again later")
			c.Abort()
			return
		}

		c.Next()
	}
}
