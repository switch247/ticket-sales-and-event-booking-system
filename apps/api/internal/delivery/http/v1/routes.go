package v1

import (
	"github.com/gin-gonic/gin"
	"github.com/switch247/ticket-sales-and-event-booking-system/api/internal/delivery/http/middleware"
	"github.com/switch247/ticket-sales-and-event-booking-system/api/internal/delivery/http/v1/handler"
	"github.com/switch247/ticket-sales-and-event-booking-system/api/internal/domain"
	"github.com/switch247/ticket-sales-and-event-booking-system/api/internal/infrastructure/jwt"
	"github.com/switch247/ticket-sales-and-event-booking-system/api/internal/infrastructure/ratelimit"
)

// Handlers bundles all v1 HTTP controllers.
type Handlers struct {
	Auth       *handler.AuthHandler
	Upload     *handler.UploadHandler
	Organizer  *handler.OrganizerHandler
	Event      *handler.EventHandler
	TicketType *handler.TicketTypeHandler
	Staff      *handler.StaffHandler
	Booking    *handler.BookingHandler
	Ticket     *handler.TicketHandler
	Finance    *handler.FinanceHandler
	Webhook    *handler.WebhookHandler
}

// RegisterRoutes mounts all v1 REST API routes on the provided router group using a default limiter.
func RegisterRoutes(rg *gin.RouterGroup, handlers Handlers, jwtManager jwt.Manager, limiter ratelimit.Limiter) {
	RegisterRoutesTiered(rg, handlers, jwtManager, limiter, nil)
}

// RegisterRoutesTiered mounts all v1 REST API routes with support for fine-grained rate limiting.
func RegisterRoutesTiered(rg *gin.RouterGroup, handlers Handlers, jwtManager jwt.Manager, limiter ratelimit.Limiter, tiered *ratelimit.TieredLimiters) {
	authMW := middleware.RequireAuth(jwtManager)

	publicGroup := rg.Group("/public")
	if handlers.Finance != nil {
		publicGroup.GET("/settings", handlers.Finance.GetPublicSettings)
	}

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
		organizerGroup.PUT("/me", authMW, middleware.RequireRole(domain.RoleOrganizer), handlers.Organizer.UpdateMe)

		adminGroup := rg.Group("/admin")
		adminGroup.Use(authMW, middleware.RequireRole(domain.RoleAdmin))
		adminGroup.GET("/organizers", handlers.Organizer.List)
		adminGroup.GET("/organizers/:id", handlers.Organizer.Get)
		adminGroup.GET("/organizers/:id/events", handlers.Event.AdminListByOrganizer)
		adminGroup.POST("/organizers/:id/approve", handlers.Organizer.Approve)
		adminGroup.POST("/organizers/:id/reject", handlers.Organizer.Reject)
		if handlers.Event != nil {
			adminGroup.POST("/events/:id/cancel", handlers.Event.AdminCancel)
			adminGroup.POST("/events/:id/feature", handlers.Event.AdminSetFeatured)
		}
	}

	if handlers.Event != nil {
		eventGroup := rg.Group("/events")
		// Public catalog
		eventGroup.GET("", handlers.Event.ListPublished)
		eventGroup.GET("/:id", handlers.Event.Get)
		eventGroup.GET("/slug/:slug", handlers.Event.GetBySlug)
		// Real-time ticket availability updates (Server-Sent Events).
		eventGroup.GET("/:id/availability/stream", handlers.Event.StreamAvailability)

		// Organizer-owned event management
		organizerEventGroup := eventGroup.Group("", authMW, middleware.RequireRole(domain.RoleOrganizer))
		organizerEventGroup.POST("", handlers.Event.Create)
		organizerEventGroup.GET("/my", handlers.Event.ListByOrganizer)
		organizerEventGroup.PUT("/:id", handlers.Event.Update)
		organizerEventGroup.DELETE("/:id", handlers.Event.Delete)
		organizerEventGroup.POST("/:id/publish", handlers.Event.Publish)
		organizerEventGroup.POST("/:id/cancel", handlers.Event.Cancel)
	}

	if handlers.TicketType != nil {
		ticketTypeGroup := rg.Group("/events/:id/ticket-types")
		// Public listing of ticket types for an event
		ticketTypeGroup.GET("", handlers.TicketType.ListByEvent)

		// Organizer-only ticket type management
		organizerTicketGroup := ticketTypeGroup.Group("", authMW, middleware.RequireRole(domain.RoleOrganizer))
		organizerTicketGroup.POST("", handlers.TicketType.Create)

		ttGroup := rg.Group("/ticket-types")
		organizerTTGroup := ttGroup.Group("", authMW, middleware.RequireRole(domain.RoleOrganizer))
		organizerTTGroup.GET("/:id", handlers.TicketType.Get)
		organizerTTGroup.PUT("/:id", handlers.TicketType.Update)
	}

	if handlers.Staff != nil {
		staffGroup := rg.Group("/staff")
		staffGroup.POST("", authMW, middleware.RequireRole(domain.RoleAdmin, domain.RoleOrganizer), handlers.Staff.CreateStaffAccount)
		staffGroup.GET("", authMW, middleware.RequireRole(domain.RoleAdmin, domain.RoleOrganizer), handlers.Staff.ListStaff)
		staffGroup.PUT("/:userId", authMW, middleware.RequireRole(domain.RoleAdmin, domain.RoleOrganizer), handlers.Staff.UpdateStaffAccount)
		staffGroup.GET("/me/events", authMW, handlers.Staff.ListMyStaffEvents)
		staffGroup.GET("/me/events/details", authMW, handlers.Staff.ListMyStaffEventDetails)
		staffGroup.GET("/:userId/events", authMW, handlers.Staff.ListStaffEvents)

		eventStaffGroup := rg.Group("/events/:id/staff")
		eventStaffGroup.GET("", authMW, handlers.Staff.ListEventStaff)
		eventStaffGroup.POST("", authMW, middleware.RequireRole(domain.RoleAdmin, domain.RoleOrganizer), handlers.Staff.AssignStaffToEvent)
		eventStaffGroup.DELETE("/:staffUserId", authMW, middleware.RequireRole(domain.RoleAdmin, domain.RoleOrganizer), handlers.Staff.UnassignStaffFromEvent)
	}

	if handlers.Booking != nil {
		bookingGroup := rg.Group("/bookings", authMW)
		// Attendee bookings
		bookingGroup.POST("", handlers.Booking.CreateBooking)
		bookingGroup.GET("", handlers.Booking.ListBookings)
		bookingGroup.GET("/:id", handlers.Booking.GetBooking)

		// Payment on a booking (attendee owns it; staff/admin can also pay)
		bookingGroup.POST("/:id/pay", handlers.Booking.PayBooking)

		// Refund a paid booking (organizer for their own events, or admin)
		bookingGroup.POST("/:id/refund", handlers.Booking.RefundBooking)

		// Request a refund for a paid booking (attendee only)
		bookingGroup.POST("/:id/refund-request", handlers.Booking.RequestRefund)

		// POS cash sale (staff only)
		bookingGroup.POST("/pos", handlers.Booking.CreatePOSSale)

		// My tickets
		bookingGroup.GET("/tickets", handlers.Booking.ListTickets)
	}

	if handlers.Ticket != nil {
		ticketGroup := rg.Group("/tickets", authMW)
		// Scanner validation (scanner role enforced inside handler)
		ticketGroup.GET("/:qrToken/validate", handlers.Ticket.ValidateTicket)
		ticketGroup.POST("/:qrToken/checkin", handlers.Ticket.CheckInTicket)
	}

	if handlers.Finance != nil {
		// Safe public settings (currency, fee, pos_can_scan)
		rg.GET("/settings/public", handlers.Finance.GetPublicSettings)

		// Config-driven payout account schema (authenticated organizers/admins)
		rg.GET("/payout-schema", authMW, handlers.Finance.GetPayoutSchema)

		// POS sales history
		rg.GET("/bookings/pos", authMW, middleware.RequireRole(domain.RoleAdmin, domain.RoleOrganizer, domain.RolePOS), handlers.Finance.ListPOSSales)

		// Event attendance list & duplicate-scan conflicts (scanners/POS assigned, event organizer, or admin)
		rg.GET("/events/:id/attendance", authMW, middleware.RequireRole(domain.RoleAdmin, domain.RoleOrganizer, domain.RoleScanner, domain.RolePOS), handlers.Finance.ListEventAttendance)
		rg.GET("/events/:id/attendance/conflicts", authMW, middleware.RequireRole(domain.RoleAdmin, domain.RoleOrganizer, domain.RoleScanner, domain.RolePOS), handlers.Finance.ListEventCheckInConflicts)

		// Organizer finance, payouts, ledger & dashboard
		orgFinance := rg.Group("/organizer", authMW, middleware.RequireRole(domain.RoleOrganizer))
		orgFinance.GET("/dashboard", handlers.Finance.GetOrganizerDashboard)
		orgFinance.GET("/sales", handlers.Finance.ListOrganizerSales)
		orgFinance.GET("/events/:id/sales", handlers.Finance.ListOrganizerEventSales)
		orgFinance.GET("/balance", handlers.Finance.GetOrganizerBalance)
		orgFinance.GET("/balances", handlers.Finance.ListOrganizerBalances)
		orgFinance.GET("/ledger", handlers.Finance.ListOrganizerLedger)
		orgFinance.POST("/payout-accounts", handlers.Finance.CreatePayoutAccount)
		orgFinance.GET("/payout-accounts", handlers.Finance.ListPayoutAccounts)
		orgFinance.DELETE("/payout-accounts/:id", handlers.Finance.DeactivatePayoutAccount)
		orgFinance.POST("/payouts", handlers.Finance.CreatePayoutRequest)
		orgFinance.GET("/payouts", handlers.Finance.ListOrganizerPayoutRequests)
		orgFinance.POST("/payouts/:id/cancel", handlers.Finance.CancelPayoutRequest)

		// Refund requests (organizer reviews refund requests for their events)
		orgFinance.GET("/refund-requests", handlers.Finance.ListOrganizerRefundRequests)
		orgFinance.POST("/refund-requests/:id/approve", handlers.Finance.ApproveRefundRequest)
		orgFinance.POST("/refund-requests/:id/reject", handlers.Finance.RejectRefundRequest)

		// Admin finance, payouts, settings, ledger, dashboards & management
		adminFinance := rg.Group("/admin", authMW, middleware.RequireRole(domain.RoleAdmin))
		adminFinance.GET("/dashboard", handlers.Finance.GetAdminDashboard)
		adminFinance.GET("/organizers/:id/dashboard", handlers.Finance.AdminGetOrganizerDashboard)
		adminFinance.GET("/organizers/:id/payouts", handlers.Finance.AdminListOrganizerPayouts)
		adminFinance.GET("/settings", handlers.Finance.GetSettings)
		adminFinance.PUT("/settings", handlers.Finance.UpdateSettings)
		adminFinance.GET("/payouts", handlers.Finance.ListAllPayoutRequests)
		adminFinance.POST("/payouts/:id/approve", handlers.Finance.ApprovePayoutRequest)
		adminFinance.POST("/payouts/:id/reject", handlers.Finance.RejectPayoutRequest)
		adminFinance.GET("/ledger", handlers.Finance.ListAllLedger)
		adminFinance.GET("/ledger/reconcile", handlers.Finance.ReconcilePlatform)
		adminFinance.GET("/sales", handlers.Finance.ListAdminSales)
		adminFinance.GET("/reports/sales.csv", handlers.Finance.ExportSalesCSV)
		adminFinance.GET("/events", handlers.Finance.ListAdminEvents)
		adminFinance.GET("/users", handlers.Finance.ListAdminUsers)
		adminFinance.PUT("/users/:id", handlers.Finance.UpdateAdminUser)
	}

	if handlers.Webhook != nil {
		webhookGroup := rg.Group("/webhooks")
		webhookGroup.POST("/payments", handlers.Webhook.HandlePaymentWebhook)
	}
}
