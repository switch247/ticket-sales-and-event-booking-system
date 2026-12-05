package middleware

import (
	"context"
	"strings"

	"github.com/switch247/ticket-sales-and-event-booking-system/api/internal/delivery/http/response"
	"github.com/switch247/ticket-sales-and-event-booking-system/api/internal/domain"
	"github.com/switch247/ticket-sales-and-event-booking-system/api/internal/infrastructure/jwt"
	"github.com/gin-gonic/gin"
)

const (
	// UserContextKey stores the parsed JWT claims in the Gin context.
	UserContextKey = "auth_user_claims"
)

type claimsContextKey struct{}

var claimsKey = claimsContextKey{}

// RequireAuth validates the Bearer access token and attaches caller claims to the request context.
func RequireAuth(jwtManager jwt.Manager) gin.HandlerFunc {
	return func(c *gin.Context) {
		tokenString := extractBearerToken(c)
		if tokenString == "" {
			response.Unauthorized(c, "missing authorization token")
			c.Abort()
			return
		}

		claims, err := jwtManager.Verify(tokenString)
		if err != nil {
			response.Unauthorized(c, "invalid or expired access token")
			c.Abort()
			return
		}

		c.Set(UserContextKey, claims)
		c.Request = c.Request.WithContext(context.WithValue(c.Request.Context(), claimsKey, claims))
		c.Next()
	}
}

// RequireRole enforces role-based access control (RBAC).
func RequireRole(roles ...domain.Role) gin.HandlerFunc {
	allowedMap := make(map[domain.Role]struct{}, len(roles))
	for _, r := range roles {
		allowedMap[r] = struct{}{}
	}

	return func(c *gin.Context) {
		claims, ok := UserFromCtx(c)
		if !ok {
			response.Unauthorized(c, "unauthorized access")
			c.Abort()
			return
		}

		if _, allowed := allowedMap[claims.Role]; !allowed {
			response.Forbidden(c, "insufficient role permissions for this endpoint")
			c.Abort()
			return
		}

		c.Next()
	}
}

// OptionalAuth parses the Bearer token if present without rejecting unauthenticated requests.
func OptionalAuth(jwtManager jwt.Manager) gin.HandlerFunc {
	return func(c *gin.Context) {
		tokenString := extractBearerToken(c)
		if tokenString != "" {
			if claims, err := jwtManager.Verify(tokenString); err == nil {
				c.Set(UserContextKey, claims)
				c.Request = c.Request.WithContext(context.WithValue(c.Request.Context(), claimsKey, claims))
			}
		}
		c.Next()
	}
}

// UserFromCtx extracts the verified JWT claims from the Gin context.
func UserFromCtx(c *gin.Context) (*jwt.Claims, bool) {
	val, exists := c.Get(UserContextKey)
	if !exists {
		return nil, false
	}
	claims, ok := val.(*jwt.Claims)
	return claims, ok
}

// UserFromContext extracts the verified JWT claims from a standard context.Context.
func UserFromContext(ctx context.Context) (*jwt.Claims, bool) {
	if ctx == nil {
		return nil, false
	}
	if val := ctx.Value(claimsKey); val != nil {
		if claims, ok := val.(*jwt.Claims); ok {
			return claims, true
		}
	}
	if val := ctx.Value(UserContextKey); val != nil {
		if claims, ok := val.(*jwt.Claims); ok {
			return claims, true
		}
	}
	return nil, false
}

func extractBearerToken(c *gin.Context) string {
	authHeader := c.GetHeader("Authorization")
	if authHeader == "" {
		return ""
	}
	parts := strings.SplitN(authHeader, " ", 2)
	if len(parts) == 2 && strings.EqualFold(parts[0], "Bearer") {
		return strings.TrimSpace(parts[1])
	}
	return ""
}
