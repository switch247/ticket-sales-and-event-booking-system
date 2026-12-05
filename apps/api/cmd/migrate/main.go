// Command migrate applies or rolls back database migrations explicitly.
//
// Usage:
//
//	go run ./cmd/migrate -direction up
//	go run ./cmd/migrate -direction down -steps 1
package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/switch247/ticket-sales-and-event-booking-system/api/internal/infrastructure/db"
	"github.com/switch247/ticket-sales-and-event-booking-system/api/migrations"
	"github.com/switch247/ticket-sales-and-event-booking-system/api/pkg/config"
	"github.com/switch247/ticket-sales-and-event-booking-system/api/pkg/logger"
)

func main() {
	direction := flag.String("direction", "up", "migration direction: up or down")
	steps := flag.Int("steps", 1, "number of migrations to roll back when direction=down")
	flag.Parse()

	cfg, err := config.Load()
	if err != nil {
		fmt.Printf("Fatal: failed to load configuration: %v\n", err)
		os.Exit(1)
	}

	log := logger.Init("info", cfg.App.Env)

	switch *direction {
	case "up":
		if err := db.RunMigrationsWithFS(migrations.FS, cfg.Database.URL()); err != nil {
			log.Fatal().Err(err).Msg("database migration failed")
		}
		log.Info().Msg("database migrations applied")
	case "down":
		if err := db.RollbackMigrationsWithFS(migrations.FS, cfg.Database.URL(), *steps); err != nil {
			log.Fatal().Err(err).Msg("database rollback failed")
		}
		log.Info().Int("steps", *steps).Msg("database migrations rolled back")
	default:
		fmt.Fprintf(os.Stderr, "invalid -direction %q: expected up or down\n", *direction)
		os.Exit(2)
	}
}
