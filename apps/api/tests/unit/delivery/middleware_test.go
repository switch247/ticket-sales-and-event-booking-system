package delivery_test

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/switch247/ticket-sales-and-event-booking-system/api/internal/delivery/http/middleware"
	"github.com/switch247/ticket-sales-and-event-booking-system/api/internal/domain"
	"github.com/switch247/ticket-sales-and-event-booking-system/api/internal/infrastructure/jwt"
)

func init() {
	gin.SetMode(gin.TestMode)
}

func setupTestJWT() jwt.Manager {
	mgr, _ := jwt.NewManager("super-secret-key-that-is-at-least-32-chars-long", "test")
	return mgr
}

func TestRequireAuth_Middleware(t *testing.T) {
	jwtMgr := setupTestJWT()

	r := gin.New()
	r.GET("/protected", middleware.RequireAuth(jwtMgr), func(c *gin.Context) {
		claims, ok := middleware.UserFromCtx(c)
		if !ok {
			c.Status(http.StatusInternalServerError)
			return
		}
		c.JSON(http.StatusOK, gin.H{"user_id": claims.UserID.String()})
	})

	t.Run("missing_auth_header", func(t *testing.T) {
		w := httptest.NewRecorder()
		req, _ := http.NewRequest(http.MethodGet, "/protected", nil)
		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusUnauthorized, w.Code)
		assert.Contains(t, w.Body.String(), "UNAUTHORIZED")
	})

	t.Run("invalid_token", func(t *testing.T) {
		w := httptest.NewRecorder()
		req, _ := http.NewRequest(http.MethodGet, "/protected", nil)
		req.Header.Set("Authorization", "Bearer invalid-token-string")
		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusUnauthorized, w.Code)
	})

	t.Run("valid_token", func(t *testing.T) {
		userID := uuid.New()
		tokenStr, _, err := jwtMgr.Generate(userID, "test@example.com", domain.RoleAttendee, 15*time.Minute)
		require.NoError(t, err)

		w := httptest.NewRecorder()
		req, _ := http.NewRequest(http.MethodGet, "/protected", nil)
		req.Header.Set("Authorization", "Bearer "+tokenStr)
		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		assert.Contains(t, w.Body.String(), userID.String())
	})
}

func TestRequireRole_Middleware(t *testing.T) {
	jwtMgr := setupTestJWT()

	r := gin.New()
	ownerGroup := r.Group("/owner", middleware.RequireAuth(jwtMgr), middleware.RequireRole(domain.RoleOrganizer))
	ownerGroup.GET("/dashboard", func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	t.Run("attendee_access_forbidden", func(t *testing.T) {
		tokenStr, _, _ := jwtMgr.Generate(uuid.New(), "rev@test.com", domain.RoleAttendee, 15*time.Minute)

		w := httptest.NewRecorder()
		req, _ := http.NewRequest(http.MethodGet, "/owner/dashboard", nil)
		req.Header.Set("Authorization", "Bearer "+tokenStr)
		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusForbidden, w.Code)
		assert.Contains(t, w.Body.String(), "FORBIDDEN")
	})

	t.Run("owner_access_allowed", func(t *testing.T) {
		tokenStr, _, _ := jwtMgr.Generate(uuid.New(), "owner@test.com", domain.RoleOrganizer, 15*time.Minute)

		w := httptest.NewRecorder()
		req, _ := http.NewRequest(http.MethodGet, "/owner/dashboard", nil)
		req.Header.Set("Authorization", "Bearer "+tokenStr)
		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
	})
}

func TestCORS_And_SecurityHeaders(t *testing.T) {
	r := gin.New()
	r.Use(middleware.CORS(nil))
	r.Use(middleware.SecurityHeaders())
	r.GET("/ping", func(c *gin.Context) {
		c.String(http.StatusOK, "pong")
	})

	t.Run("preflight_options", func(t *testing.T) {
		w := httptest.NewRecorder()
		req, _ := http.NewRequest(http.MethodOptions, "/ping", nil)
		req.Header.Set("Origin", "http://localhost:3000")
		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusNoContent, w.Code)
		assert.Equal(t, "http://localhost:3000", w.Header().Get("Access-Control-Allow-Origin"))
		assert.Equal(t, "true", w.Header().Get("Access-Control-Allow-Credentials"))
	})

	t.Run("security_headers_present", func(t *testing.T) {
		w := httptest.NewRecorder()
		req, _ := http.NewRequest(http.MethodGet, "/ping", nil)
		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		assert.Equal(t, "nosniff", w.Header().Get("X-Content-Type-Options"))
		assert.Equal(t, "DENY", w.Header().Get("X-Frame-Options"))
		assert.Equal(t, "1; mode=block", w.Header().Get("X-XSS-Protection"))
		assert.NotEmpty(t, w.Header().Get("Content-Security-Policy"))
	})
}

func TestRequestLogger_Middleware(t *testing.T) {
	r := gin.New()
	r.Use(middleware.RequestLogger())
	r.GET("/ok", func(c *gin.Context) { c.String(http.StatusOK, "ok") })
	r.GET("/warn", func(c *gin.Context) { c.String(http.StatusBadRequest, "bad") })
	r.GET("/err", func(c *gin.Context) { c.String(http.StatusInternalServerError, "err") })

	for _, path := range []string{"/ok?q=1", "/warn", "/err"} {
		w := httptest.NewRecorder()
		req, _ := http.NewRequest(http.MethodGet, path, nil)
		r.ServeHTTP(w, req)
		assert.NotZero(t, w.Code)
	}
}

func TestOptionalAuth_Middleware(t *testing.T) {
	jwtMgr := setupTestJWT()
	r := gin.New()
	r.Use(middleware.OptionalAuth(jwtMgr))
	r.GET("/optional", func(c *gin.Context) {
		claims, ok := middleware.UserFromCtx(c)
		if ok {
			c.JSON(http.StatusOK, gin.H{"user_id": claims.UserID.String()})
		} else {
			c.JSON(http.StatusOK, gin.H{"guest": true})
		}
	})

	t.Run("without_token_continues_as_guest", func(t *testing.T) {
		w := httptest.NewRecorder()
		req, _ := http.NewRequest(http.MethodGet, "/optional", nil)
		r.ServeHTTP(w, req)
		assert.Equal(t, http.StatusOK, w.Code)
		assert.Contains(t, w.Body.String(), `"guest":true`)
	})

	t.Run("with_valid_token_sets_user", func(t *testing.T) {
		uid := uuid.New()
		token, _, _ := jwtMgr.Generate(uid, "user@test.local", domain.RoleAttendee, 10*time.Minute)

		w := httptest.NewRecorder()
		req, _ := http.NewRequest(http.MethodGet, "/optional", nil)
		req.Header.Set("Authorization", "Bearer "+token)
		r.ServeHTTP(w, req)
		assert.Equal(t, http.StatusOK, w.Code)
		assert.Contains(t, w.Body.String(), uid.String())
	})

	t.Run("with_invalid_token_continues_without_failing", func(t *testing.T) {
		w := httptest.NewRecorder()
		req, _ := http.NewRequest(http.MethodGet, "/optional", nil)
		req.Header.Set("Authorization", "Bearer invalid-garbage")
		r.ServeHTTP(w, req)
		assert.Equal(t, http.StatusOK, w.Code)
		assert.Contains(t, w.Body.String(), `"guest":true`)
	})
}

func TestRequireRole_UnauthenticatedContext(t *testing.T) {
	r := gin.New()
	r.GET("/protected-role", middleware.RequireRole(domain.RoleOrganizer), func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodGet, "/protected-role", nil)
	r.ServeHTTP(w, req)
	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

func TestRateLimit_Middlewares(t *testing.T) {
	t.Run("RateLimit_NilLimiter", func(t *testing.T) {
		r := gin.New()
		r.Use(middleware.RateLimit(nil))
		r.GET("/test", func(c *gin.Context) { c.Status(http.StatusOK) })

		w := httptest.NewRecorder()
		req, _ := http.NewRequest(http.MethodGet, "/test", nil)
		r.ServeHTTP(w, req)
		assert.Equal(t, http.StatusOK, w.Code)
	})

	t.Run("RateLimit_KeyExtractors", func(t *testing.T) {
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request, _ = http.NewRequest(http.MethodGet, "/test", nil)
		c.Request.RemoteAddr = "192.168.1.1:12345"

		// IPKey
		assert.NotEmpty(t, middleware.IPKey(c))

		// GlobalKey
		keyFn := middleware.GlobalKey("my-global")
		assert.Equal(t, "my-global", keyFn(c))

		// UserOrIPKey without user
		assert.NotEmpty(t, middleware.UserOrIPKey(c))

		// UserOrIPKey with user
		userID := uuid.New()
		c.Set(middleware.UserContextKey, &jwt.Claims{UserID: userID})
		assert.Equal(t, userID.String(), middleware.UserOrIPKey(c))
	})
}

func TestExtractBearerToken_EdgeCases(t *testing.T) {
	jwtMgr := setupTestJWT()
	r := gin.New()
	r.Use(middleware.RequireAuth(jwtMgr))
	r.GET("/protected", func(c *gin.Context) { c.Status(http.StatusOK) })

	t.Run("non_bearer_prefix", func(t *testing.T) {
		w := httptest.NewRecorder()
		req, _ := http.NewRequest(http.MethodGet, "/protected", nil)
		req.Header.Set("Authorization", "Basic dXNlcjpwYXNz")
		r.ServeHTTP(w, req)
		assert.Equal(t, http.StatusUnauthorized, w.Code)
	})

	t.Run("bearer_without_space", func(t *testing.T) {
		w := httptest.NewRecorder()
		req, _ := http.NewRequest(http.MethodGet, "/protected", nil)
		req.Header.Set("Authorization", "BearerTokenWithoutSpace")
		r.ServeHTTP(w, req)
		assert.Equal(t, http.StatusUnauthorized, w.Code)
	})
}
