package testutil

import (
	"context"
	"fmt"
	"net"
	"os"
	"strconv"
	"testing"
	"time"

	"github.com/switch247/ticket-sales-and-event-booking-system/api/internal/infrastructure/db"
	"github.com/switch247/ticket-sales-and-event-booking-system/api/migrations"
	"github.com/switch247/ticket-sales-and-event-booking-system/api/pkg/config"
	"gorm.io/gorm"
)

// SetupTestDB initializes the test database connection and runs pending migrations.
func SetupTestDB(t *testing.T) *gorm.DB {
	t.Helper()

	dbHost := getEnv("DB_TEST_HOST", getEnv("DB_HOST", "localhost"))
	dbPort := resolveTestDBPort(dbHost)
	dbUser := getEnv("DB_TEST_USER", getEnv("DB_USER", "postgres"))
	dbPassword := getEnv("DB_TEST_PASSWORD", getEnv("DB_PASSWORD", "postgres"))
	dbName := getEnv("DB_TEST_NAME", "ticketflow_test_db")
	sslMode := getEnv("DB_SSL_MODE", "disable")

	dbCfg := config.DatabaseConfig{
		Host:            dbHost,
		Port:            dbPort,
		User:            dbUser,
		Password:        dbPassword,
		Name:            dbName,
		SSLMode:         sslMode,
		MaxOpenConns:    5,
		MaxIdleConns:    5,
		ConnMaxLifetime: 5 * time.Minute,
	}

	pgDB, err := db.ConnectPostgres(dbCfg, "test")
	if err != nil {
		t.Fatalf("failed to connect to test database: %v", err)
	}

	dbURL := fmt.Sprintf("postgres://%s:%s@%s:%d/%s?sslmode=%s", dbUser, dbPassword, dbHost, dbPort, dbName, sslMode)
	if err := db.RunMigrationsWithFS(migrations.FS, dbURL); err != nil {
		t.Fatalf("failed to run migrations on test db: %v", err)
	}

	t.Cleanup(func() {
		_ = pgDB.Close()
	})

	return pgDB.DB
}

// CleanTables truncates tables between tests to guarantee isolated test execution.
func CleanTables(t *testing.T, db *gorm.DB) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Single multi-table truncate avoids sequential lock round-trips.
	if err := db.WithContext(ctx).Exec(`
		TRUNCATE TABLE
			check_ins, ledger_entries, ledger_transactions, organizer_balances,
			payout_requests, payout_accounts, tickets, payments, booking_items,
			bookings, event_assignments, ticket_types, events,
			organizer_profiles, password_reset_tokens, sessions, users
		RESTART IDENTITY CASCADE
	`).Error; err != nil {
		t.Fatalf("failed to truncate test tables: %v", err)
	}
	_ = db.WithContext(ctx).Exec(`
		INSERT INTO platform_settings (id, default_currency, platform_fee_bps, payout_fee_bps, timezone)
		VALUES (1, 'ETB', 500, 0, 'Africa/Addis_Ababa')
		ON CONFLICT (id) DO UPDATE SET
			default_currency = 'ETB',
			platform_fee_bps = 500,
			payout_fee_bps = 0,
			timezone = 'Africa/Addis_Ababa'
	`).Error
}

func getEnv(key, fallback string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return fallback
}

func resolveTestDBPort(host string) int {
	if val := os.Getenv("DB_TEST_PORT"); val != "" {
		if n, err := strconv.Atoi(val); err == nil {
			return n
		}
	}
	if val := os.Getenv("DB_PORT"); val != "" {
		if n, err := strconv.Atoi(val); err == nil {
			return n
		}
	}
	for _, candidate := range []int{5432, 55432} {
		conn, err := net.DialTimeout("tcp", net.JoinHostPort(host, strconv.Itoa(candidate)), 300*time.Millisecond)
		if err == nil {
			_ = conn.Close()
			return candidate
		}
	}
	return 5432
}

func getEnvAsInt(key string, fallback int) int {
	if val := os.Getenv(key); val != "" {
		if n, err := strconv.Atoi(val); err == nil {
			return n
		}
	}
	return fallback
}
