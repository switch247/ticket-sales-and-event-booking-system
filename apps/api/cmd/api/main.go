// Package main is the entrypoint for the TicketFlow REST API.
//
//	@title            TicketFlow API
//	@version          1.0
//	@description      Ticket sales and event booking platform API.
//	@termsOfService   http://swagger.io/terms/
//	@contact.name     TicketFlow PLC
//	@contact.email    engineering@ticketflow.local
//	@license.name     MIT
//	@license.url      https://opensource.org/licenses/MIT
//	@host             localhost:8080
//	@BasePath         /api/v1
//	@schemes          http https
//	@securityDefinitions.apikey BearerAuth
//	@in               header
//	@name             Authorization
//	@description      Type "Bearer" followed by a space and your JWT access token.
package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/switch247/ticket-sales-and-event-booking-system/api/internal/application"
	httpDelivery "github.com/switch247/ticket-sales-and-event-booking-system/api/internal/delivery/http"
	v1 "github.com/switch247/ticket-sales-and-event-booking-system/api/internal/delivery/http/v1"
	"github.com/switch247/ticket-sales-and-event-booking-system/api/internal/delivery/http/v1/handler"
	"github.com/switch247/ticket-sales-and-event-booking-system/api/internal/infrastructure/db"
	"github.com/switch247/ticket-sales-and-event-booking-system/api/internal/infrastructure/jwt"
	"github.com/switch247/ticket-sales-and-event-booking-system/api/internal/infrastructure/payment"
	"github.com/switch247/ticket-sales-and-event-booking-system/api/internal/infrastructure/persistence/postgres"
	"github.com/switch247/ticket-sales-and-event-booking-system/api/internal/infrastructure/ratelimit"
	"github.com/switch247/ticket-sales-and-event-booking-system/api/internal/infrastructure/storage"
	"github.com/switch247/ticket-sales-and-event-booking-system/api/internal/worker"
	"github.com/switch247/ticket-sales-and-event-booking-system/api/migrations"
	"github.com/switch247/ticket-sales-and-event-booking-system/api/pkg/config"
	"github.com/switch247/ticket-sales-and-event-booking-system/api/pkg/logger"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		fmt.Printf("Fatal: failed to load configuration: %v\n", err)
		os.Exit(1)
	}

	log := logger.Init(getLogLevel(cfg.App.Env), cfg.App.Env)
	log.Info().
		Str("app", cfg.App.Name).
		Str("env", cfg.App.Env).
		Int("port", cfg.App.Port).
		Msg("starting TicketFlow API")

	dbConn, err := db.ConnectPostgres(cfg.Database, cfg.App.Env)
	if err != nil {
		log.Fatal().Err(err).Msg("failed to establish database connection")
	}
	defer func() {
		if err := dbConn.Close(); err != nil {
			log.Error().Err(err).Msg("error closing database pool")
		}
	}()
	log.Info().Msg("connected to PostgreSQL successfully")

	if err := db.RunMigrationsWithFS(migrations.FS, cfg.Database.URL()); err != nil {
		log.Fatal().Err(err).Msg("failed to apply database migrations")
	}
	log.Info().Msg("database migrations applied successfully")

	jwtManager, err := jwt.NewManager(cfg.JWT.Secret, cfg.App.Name)
	if err != nil {
		log.Fatal().Err(err).Msg("failed to initialize jwt manager")
	}

	smtpDispatcher := worker.NewSmtpDispatcher(worker.SMTPConfig{
		Host:      cfg.SMTP.Host,
		Port:      cfg.SMTP.Port,
		User:      cfg.SMTP.User,
		Password:  cfg.SMTP.Password,
		FromEmail: cfg.SMTP.FromEmail,
		FromName:  cfg.SMTP.FromName,
	})
	var emailDispatcher worker.EmailDispatcher = smtpDispatcher
	if cfg.Redis.Host != "" && cfg.Redis.Port > 0 {
		redisURL := fmt.Sprintf("redis://:%s@%s/%d", cfg.Redis.Password, cfg.Redis.Addr(), cfg.Redis.DB)
		opts, err := redis.ParseURL(redisURL)
		if err != nil {
			log.Warn().Err(err).Msg("invalid redis URL; using SMTP directly without queue")
		} else {
			opts.DialTimeout = 2 * time.Second
			opts.ReadTimeout = 2 * time.Second
			opts.WriteTimeout = 2 * time.Second
			rdb := redis.NewClient(opts)
			if err := rdb.Ping(context.Background()).Err(); err != nil {
				log.Warn().Err(err).Msg("redis unavailable; using SMTP directly without queue")
			} else {
				redisDispatcher, err := worker.NewRedisEmailDispatcher(redisURL, "ticketflow:email_queue", smtpDispatcher)
				if err != nil {
					log.Warn().Err(err).Msg("redis dispatcher unavailable; using SMTP directly without queue")
				} else {
					emailDispatcher = redisDispatcher
				}
			}
			rdb.Close()
		}
	}
	defer emailDispatcher.Close()

	userRepo := postgres.NewUserRepository(dbConn.DB)
	organizerRepo := postgres.NewOrganizerRepository(dbConn.DB)
	sessionRepo := postgres.NewSessionRepository(dbConn.DB)
	prtRepo := postgres.NewPasswordResetTokenRepository(dbConn.DB)
	eventRepo := postgres.NewEventRepository(dbConn.DB)
	ticketTypeRepo := postgres.NewTicketTypeRepository(dbConn.DB)
	eventAssignmentRepo := postgres.NewEventAssignmentRepository(dbConn.DB)

	bookingRepo := postgres.NewBookingRepository(dbConn.DB)
	ticketRepo := postgres.NewTicketRepository(dbConn.DB)
	settingsRepo := postgres.NewPlatformSettingsRepository(dbConn.DB)
	payoutRepo := postgres.NewPayoutRepository(dbConn.DB)
	ledgerRepo := postgres.NewLedgerRepository(dbConn.DB)

	paymentGW := payment.NewGateway(cfg.Payment)

	encSecret := cfg.Security.EncryptionKey
	if encSecret == "" {
		encSecret = cfg.JWT.Secret
	}

	bookingUC := application.NewBookingUseCase(
		bookingRepo,
		ticketRepo,
		eventRepo,
		ticketTypeRepo,
		eventAssignmentRepo,
		postgres.NewRefundRequestRepository(dbConn.DB),
		emailDispatcher,
		postgres.NewBookingTxRepository(dbConn.DB),
		application.WithPaymentGateway(paymentGW),
		application.WithPlatformSettingsRepo(settingsRepo),
	)
	financeUC := application.NewFinanceUseCase(
		settingsRepo,
		payoutRepo,
		ledgerRepo,
		organizerRepo,
		userRepo,
		eventRepo,
		eventAssignmentRepo,
		bookingRepo,
		ticketRepo,
		postgres.NewRefundRequestRepository(dbConn.DB),
		emailDispatcher,
		postgres.NewFinanceTxRepository(dbConn.DB, bookingRepo, eventRepo, settingsRepo),
		encSecret,
		application.WithPayoutGateway(paymentGW),
	)

	authUC := application.NewAuthUseCase(
		userRepo,
		organizerRepo,
		sessionRepo,
		prtRepo,
		jwtManager,
		emailDispatcher,
		cfg.JWT.AccessExpiry,
		cfg.JWT.RefreshExpiry,
	)
	organizerUC := application.NewOrganizerUseCase(organizerRepo)
	eventUC := application.NewEventUseCase(eventRepo, application.WithEventCancellationDeps(bookingRepo, bookingUC, userRepo, emailDispatcher))
	ticketTypeUC := application.NewTicketTypeUseCase(ticketTypeRepo, eventRepo)
	staffUC := application.NewStaffUseCase(userRepo, organizerRepo, eventRepo, eventAssignmentRepo, application.WithStaffSessionRepo(sessionRepo))

	// Background worker: releases expired pending booking reservations and restores inventory.
	expirationReaper := application.NewExpirationReaper(bookingUC, time.Minute)
	reaperCtx, reaperCancel := context.WithCancel(context.Background())
	defer reaperCancel()
	go expirationReaper.Start(reaperCtx)

	// Background worker: computes popularity scores and marks top upcoming events as trending.
	trendingWorker := application.NewTrendingWorker(eventRepo, 10*time.Minute)
	go trendingWorker.Start(reaperCtx)

	var uploadHandler *handler.UploadHandler
	storageService, storageErr := storage.NewMinIOStorage(cfg.Storage)
	if storageErr != nil {
		log.Warn().Err(storageErr).Msg("object storage unavailable; event image URLs can still be used")
	} else {
		uploadUC := application.NewUploadUseCase(storageService, cfg.Storage)
		uploadHandler = handler.NewUploadHandler(uploadUC)
	}

	webhookSecret := os.Getenv("PAYMENT_WEBHOOK_SECRET")
	if webhookSecret == "" && cfg.App.Env != "production" {
		webhookSecret = "dev-webhook-secret-change-me"
	}

	v1Handlers := v1.Handlers{
		Auth:       handler.NewAuthHandler(authUC, cfg.JWT.CookieDomain, cfg.JWT.CookieSecure, cfg.JWT.RefreshExpiry),
		Upload:     uploadHandler,
		Organizer:  handler.NewOrganizerHandler(organizerUC),
		Event:      handler.NewEventHandler(eventUC, ticketTypeRepo, organizerUC),
		TicketType: handler.NewTicketTypeHandler(ticketTypeUC, organizerUC),
		Staff:      handler.NewStaffHandler(staffUC, organizerUC),
		Booking:    handler.NewBookingHandler(bookingUC),
		Ticket:     handler.NewTicketHandler(bookingUC),
		Finance:    handler.NewFinanceHandler(financeUC),
		Webhook:    handler.NewWebhookHandler(bookingUC, webhookSecret),
	}

	tieredLimiters := ratelimit.NewTieredLimiters()
	defer tieredLimiters.Close()

	router := httpDelivery.NewRouter(httpDelivery.RouterConfig{
		Env:              cfg.App.Env,
		Database:         dbConn,
		JWTManager:       jwtManager,
		TieredLimiters:   tieredLimiters,
		V1Handlers:       v1Handlers,
		AllowedOrigins:   cfg.App.AllowedOrigins,
		SwaggerAvailable: cfg.App.Env != "production" || os.Getenv("SWAGGER_ENABLED") == "true",
	})

	srv := &http.Server{
		Addr:              fmt.Sprintf(":%d", cfg.App.Port),
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	go func() {
		log.Info().Str("addr", srv.Addr).Msg("listening for incoming connections")
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatal().Err(err).Msg("http server error")
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Info().Msg("shutting down server...")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Error().Err(err).Msg("server forced to shutdown")
	}
	log.Info().Msg("server exited cleanly")
}

func getLogLevel(env string) string {
	if env == "development" {
		return "debug"
	}
	return "info"
}
