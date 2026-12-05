package integration_test

import (
	"fmt"
	"net"
	"os"
	"strconv"
	"testing"
	"time"

	"github.com/switch247/ticket-sales-and-event-booking-system/api/internal/infrastructure/db"
	"github.com/switch247/ticket-sales-and-event-booking-system/api/migrations"
	"github.com/switch247/ticket-sales-and-event-booking-system/api/pkg/config"
)

// TestMain performs suite-level setup (PostgreSQL connection & migrations once)
// and teardown before and after all integration tests in this package.
func TestMain(m *testing.M) {
	host := envOr("DB_TEST_HOST", envOr("DB_HOST", "localhost"))
	port := resolveSuitePort(host)
	user := envOr("DB_TEST_USER", envOr("DB_USER", "postgres"))
	pass := envOr("DB_TEST_PASSWORD", envOr("DB_PASSWORD", "postgres"))
	name := envOr("DB_TEST_NAME", "ticketflow_test_db")
	ssl := envOr("DB_SSL_MODE", "disable")

	pgDB, err := db.ConnectPostgres(config.DatabaseConfig{
		Host:            host,
		Port:            port,
		User:            user,
		Password:        pass,
		Name:            name,
		SSLMode:         ssl,
		MaxOpenConns:    5,
		MaxIdleConns:    2,
		ConnMaxLifetime: 5 * time.Minute,
	}, "test")
	if err != nil {
		fmt.Fprintf(os.Stderr, "integration TestMain: failed to connect to %s:%d/%s: %v\n", host, port, name, err)
		os.Exit(1)
	}

	dbURL := fmt.Sprintf("postgres://%s:%s@%s:%d/%s?sslmode=%s", user, pass, host, port, name, ssl)
	if err := db.RunMigrationsWithFS(migrations.FS, dbURL); err != nil {
		_ = pgDB.Close()
		fmt.Fprintf(os.Stderr, "integration TestMain: failed to run migrations: %v\n", err)
		os.Exit(1)
	}

	code := m.Run()
	_ = pgDB.Close()
	os.Exit(code)
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func resolveSuitePort(host string) int {
	for _, key := range []string{"DB_TEST_PORT", "DB_PORT"} {
		if v := os.Getenv(key); v != "" {
			if n, err := strconv.Atoi(v); err == nil {
				return n
			}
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
