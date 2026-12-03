package v1

import (
	"github.com/brothers-it/ticket-platform/api/internal/delivery/http/middleware"
	"github.com/brothers-it/ticket-platform/api/internal/delivery/http/v1/handler"
	"github.com/brothers-it/ticket-platform/api/internal/domain"
	"github.com/brothers-it/ticket-platform/api/internal/infrastructure/jwt"
	"github.com/brothers-it/ticket-platform/api/internal/infrastructure/ratelimit"
	"github.com/gin-gonic/gin"
)

// Handlers bundles all v1 HTTP controllers.
type Handlers struct {
	Auth      *handler.AuthHandler
	Upload    *handler.UploadHandler
	Organizer *handler.OrganizerHandler
}

// RegisterRoutes mounts all v1 REST API routes on the provided router group using a default limiter.
func RegisterRoutes(rg *gin.RouterGroup, handlers Handlers, jwtManager jwt.Manager, limiter ratelimit.Limiter) {
	RegisterRoutesTiered(rg, handlers, jwtManager, limiter, nil)
}

// RegisterRoutesTiered mounts all v1 REST API routes with support for fine-grained rate limiting.
func RegisterRoutesTiered(rg *gin.RouterGroup, handlers Handlers, jwtManager jwt.Manager, limiter ratelimit.Limiter, tiered *ratelimit.TieredLimiters) {
	authMW := middleware.RequireAuth(jwtManager)

	authGroup := rg.Group("/auth")
	if tiered != nil {
		authGroup.POST("/signup", middleware.RateLimitWithKey(tiered.GlobalSignup, middleware.GlobalKey("global:signup")), handlers.Auth.Signup)
		authGroup.POST("/login", middleware.RateLimit(tiered.SensitiveAuth), handlers.Auth.Login)
		authGroup.POST("/logout", handlers.Auth.Logout)
		authGroup.POST("/refresh", handlers.Auth.Refresh)
		authGroup.POST("/forgot-password", middleware.RateLimit(tiered.SensitiveAuth), handlers.Auth.ForgotPassword)
		authGroup.POST("/reset-password", middleware.RateLimit(tiered.SensitiveAuth), handlers.Auth.ResetPassword)
	} else {
		if limiter != nil {
			authGroup.Use(middleware.RateLimit(limiter))
		}
		authGroup.POST("/signup", handlers.Auth.Signup)
		authGroup.POST("/login", handlers.Auth.Login)
		authGroup.POST("/logout", handlers.Auth.Logout)
		authGroup.POST("/refresh", handlers.Auth.Refresh)
		authGroup.POST("/forgot-password", handlers.Auth.ForgotPassword)
		authGroup.POST("/reset-password", handlers.Auth.ResetPassword)
	}

	authGroup.GET("/me", authMW, handlers.Auth.Me)
	authGroup.PUT("/me", authMW, handlers.Auth.UpdateMe)
	authGroup.PUT("/password", authMW, handlers.Auth.ChangePassword)
	authGroup.DELETE("/me", authMW, handlers.Auth.DeleteAccount)

	if handlers.Upload != nil {
		uploadGroup := rg.Group("/uploads")
		if tiered != nil {
			uploadGroup.POST("", middleware.RateLimitWithKey(tiered.ContentCUD, middleware.UserOrIPKey), authMW, handlers.Upload.Upload)
		} else {
			if limiter != nil {
				uploadGroup.Use(middleware.RateLimit(limiter))
			}
			uploadGroup.POST("", authMW, handlers.Upload.Upload)
		}
	}

	if handlers.Organizer != nil {
		organizerGroup := rg.Group("/organizers")
		organizerGroup.GET("/me", authMW, middleware.RequireRole(domain.RoleOrganizer), handlers.Organizer.Me)

		adminGroup := rg.Group("/admin")
		adminGroup.Use(authMW, middleware.RequireRole(domain.RoleAdmin))
		adminGroup.GET("/organizers", handlers.Organizer.List)
		adminGroup.POST("/organizers/:id/approve", handlers.Organizer.Approve)
		adminGroup.POST("/organizers/:id/reject", handlers.Organizer.Reject)
	}
}
