// Command admin creates and manages platform administrator accounts.
//
// Administrators are never created through public registration.
//
// Usage:
//
//	go run ./cmd/admin -email admin@example.com -password 'StrongPass123!' -name 'Platform Admin'
package main

import (
	"context"
	"flag"
	"fmt"
	"net/mail"
	"os"
	"strings"

	"github.com/google/uuid"
	"github.com/switch247/ticket-sales-and-event-booking-system/api/internal/domain"
	"github.com/switch247/ticket-sales-and-event-booking-system/api/internal/infrastructure/db"
	"github.com/switch247/ticket-sales-and-event-booking-system/api/internal/infrastructure/persistence/postgres"
	"github.com/switch247/ticket-sales-and-event-booking-system/api/migrations"
	"github.com/switch247/ticket-sales-and-event-booking-system/api/pkg/config"
	"github.com/switch247/ticket-sales-and-event-booking-system/api/pkg/crypto"
	"github.com/switch247/ticket-sales-and-event-booking-system/api/pkg/logger"
)

func main() {
	emailFlag := flag.String("email", "", "administrator email (defaults to ADMIN_EMAIL)")
	passwordFlag := flag.String("password", "", "administrator password (defaults to ADMIN_PASSWORD)")
	nameFlag := flag.String("name", "", "administrator display name (defaults to ADMIN_NAME)")
	phoneFlag := flag.String("phone", "", "optional phone number")
	flag.Parse()

	cfg, err := config.Load()
	if err != nil {
		fmt.Printf("Fatal: failed to load configuration: %v\n", err)
		os.Exit(1)
	}
	log := logger.Init("info", cfg.App.Env)

	email := strings.ToLower(strings.TrimSpace(firstNonEmpty(*emailFlag, os.Getenv("ADMIN_EMAIL"))))
	password := firstNonEmpty(*passwordFlag, os.Getenv("ADMIN_PASSWORD"))
	name := strings.TrimSpace(firstNonEmpty(*nameFlag, os.Getenv("ADMIN_NAME"), "Platform Administrator"))

	if _, err := mail.ParseAddress(email); err != nil {
		log.Fatal().Str("email", email).Msg("invalid administrator email")
	}
	if len(password) < 12 {
		log.Fatal().Msg("administrator password must be at least 12 characters")
	}
	if name == "" {
		log.Fatal().Msg("administrator name is required")
	}

	dbConn, err := db.ConnectPostgres(cfg.Database, cfg.App.Env)
	if err != nil {
		log.Fatal().Err(err).Msg("failed to connect to database")
	}
	defer func() { _ = dbConn.Close() }()

	if err := db.RunMigrationsWithFS(migrations.FS, cfg.Database.URL()); err != nil {
		log.Fatal().Err(err).Msg("failed to apply migrations")
	}

	ctx := context.Background()
	userRepo := postgres.NewUserRepository(dbConn.DB)

	existing, err := userRepo.FindByEmail(ctx, email)
	if err == nil && existing != nil {
		if existing.Role == domain.RoleAdmin {
			log.Info().Str("email", email).Msg("administrator already exists; no changes made")
			return
		}
		log.Fatal().Str("email", email).Str("existing_role", string(existing.Role)).Msg("email already belongs to a non-admin account")
	}

	hash, err := crypto.HashPassword(password)
	if err != nil {
		log.Fatal().Err(err).Msg("failed to hash password")
	}

	user := &domain.User{
		ID:                 uuid.New(),
		Name:               name,
		Email:              email,
		PasswordHash:       hash,
		Role:               domain.RoleAdmin,
		Status:             domain.UserStatusActive,
		MustChangePassword: false,
	}
	if strings.TrimSpace(*phoneFlag) != "" {
		phone := strings.TrimSpace(*phoneFlag)
		user.Phone = &phone
	}

	if err := userRepo.Create(ctx, user); err != nil {
		log.Fatal().Err(err).Msg("failed to create administrator")
	}

	log.Info().Str("id", user.ID.String()).Str("email", email).Msg("administrator created successfully")
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if trimmed := strings.TrimSpace(v); trimmed != "" {
			return trimmed
		}
	}
	return ""
}
