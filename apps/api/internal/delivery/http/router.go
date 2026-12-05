package http

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/switch247/ticket-sales-and-event-booking-system/api/docs"
	"github.com/switch247/ticket-sales-and-event-booking-system/api/internal/delivery/http/middleware"
	v1 "github.com/switch247/ticket-sales-and-event-booking-system/api/internal/delivery/http/v1"
	"github.com/switch247/ticket-sales-and-event-booking-system/api/internal/infrastructure/db"
	"github.com/switch247/ticket-sales-and-event-booking-system/api/internal/infrastructure/jwt"
	"github.com/switch247/ticket-sales-and-event-booking-system/api/internal/infrastructure/ratelimit"
	"github.com/switch247/ticket-sales-and-event-booking-system/api/pkg/metrics"
)

// RouterConfig defines dependencies and environment settings for the HTTP router.
type RouterConfig struct {
	Env              string
	Database         *db.PostgresDB
	JWTManager       jwt.Manager
	RateLimiter      ratelimit.Limiter
	TieredLimiters   *ratelimit.TieredLimiters
	V1Handlers       v1.Handlers
	AllowedOrigins   []string
	SwaggerAvailable bool
}

// NewRouter constructs and configures the Gin engine with standard middleware and route groups.
func NewRouter(cfg RouterConfig) *gin.Engine {
	if cfg.Env == "production" {
		gin.SetMode(gin.ReleaseMode)
	} else {
		gin.SetMode(gin.DebugMode)
	}

	metrics.InitTracing()
	if cfg.Database != nil {
		if sqlDB, err := cfg.Database.DB.DB(); err == nil {
			metrics.RegisterDBStats(sqlDB)
		}
	}

	r := gin.New()
	r.Use(gin.Recovery())
	r.Use(middleware.Tracing())
	r.Use(middleware.Metrics())
	r.Use(middleware.RequestLogger())
	r.Use(middleware.CORS(cfg.AllowedOrigins))
	r.Use(middleware.SecurityHeaders())

	r.GET("/metrics", gin.WrapH(promhttp.Handler()))

	// Liveness: the process is up. Readiness: the process can serve traffic.
	r.GET("/healthz", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})
	r.GET("/readyz", func(c *gin.Context) {
		if cfg.Database == nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{"status": "not_ready", "database": "unconfigured"})
			return
		}
		ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
		defer cancel()
		if err := cfg.Database.Ping(ctx); err != nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{"status": "not_ready", "database": "unreachable"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"status": "ready", "database": "connected"})
	})

	// Backwards-compatible aggregate health endpoint retained from the starter.
	r.GET("/health", func(c *gin.Context) {
		status := gin.H{
			"status":    "available",
			"timestamp": time.Now().UTC().Format(time.RFC3339),
			"env":       cfg.Env,
		}
		if cfg.Database != nil {
			ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
			defer cancel()
			if err := cfg.Database.Ping(ctx); err != nil {
				status["database"] = "unreachable"
			} else {
				status["database"] = "connected"
			}
		} else {
			status["database"] = "disconnected"
		}
		c.JSON(http.StatusOK, status)
	})

	if cfg.SwaggerAvailable {
		r.GET("/docs/openapi.yaml", func(c *gin.Context) {
			c.Data(http.StatusOK, "application/yaml; charset=utf-8", docs.OpenAPISpec)
		})
		r.GET("/docs", func(c *gin.Context) {
			html := `<!doctype html>
<html lang="en">
<head>
  <meta charset="utf-8" />
  <meta name="viewport" content="width=device-width, initial-scale=1" />
  <title>TicketFlow API Documentation</title>
  <link rel="stylesheet" href="https://unpkg.com/swagger-ui-dist@5/swagger-ui.css" />
</head>
<body>
  <div id="swagger-ui"></div>
  <script src="https://unpkg.com/swagger-ui-dist@5/swagger-ui-bundle.js"></script>
  <script>
    window.onload = () => {
      window.ui = SwaggerUIBundle({ url: '/docs/openapi.yaml', dom_id: '#swagger-ui' });
    };
  </script>
</body>
</html>`
			c.Data(http.StatusOK, "text/html; charset=utf-8", []byte(html))
		})
	}

	apiV1Group := r.Group("/api/v1")
	v1.RegisterRoutesTiered(apiV1Group, cfg.V1Handlers, cfg.JWTManager, cfg.RateLimiter, cfg.TieredLimiters)

	return r
}
