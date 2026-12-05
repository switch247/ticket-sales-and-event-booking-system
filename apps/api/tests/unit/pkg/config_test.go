package pkg_test

import (
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/switch247/ticket-sales-and-event-booking-system/api/pkg/config"
)

func TestConfig_Defaults(t *testing.T) {
	os.Unsetenv("APP_PORT")
	os.Unsetenv("APP_ENV")
	os.Unsetenv("JWT_SECRET")

	cfg, err := config.Load()
	require.NoError(t, err)
	assert.Equal(t, 8080, cfg.App.Port)
	assert.Equal(t, "development", cfg.App.Env)
	assert.Equal(t, "postgres", cfg.Database.User)
	assert.Equal(t, "memory", cfg.RateLimit.Backend)

	assert.Contains(t, cfg.Database.DSN(), "host=localhost")
	assert.Contains(t, cfg.Database.URL(), "postgres://postgres:")
	assert.Equal(t, "localhost:6379", cfg.Redis.Addr())
}

func TestConfig_CustomEnv(t *testing.T) {
	t.Setenv("APP_PORT", "9090")
	t.Setenv("APP_ENV", "staging")
	t.Setenv("APP_SHUTDOWN_TIMEOUT", "10s")
	t.Setenv("DB_HOST", "db.internal")
	t.Setenv("DB_PORT", "5433")
	t.Setenv("DB_USER", "myuser")
	t.Setenv("DB_PASSWORD", "mypass")
	t.Setenv("DB_NAME", "mydb")
	t.Setenv("DB_SSLMODE", "require")
	t.Setenv("DB_MAX_OPEN_CONNS", "50")
	t.Setenv("DB_MAX_IDLE_CONNS", "25")
	t.Setenv("DB_CONN_MAX_LIFETIME", "15m")
	t.Setenv("REDIS_HOST", "redis.internal")
	t.Setenv("REDIS_PORT", "6380")
	t.Setenv("REDIS_PASSWORD", "rpass")
	t.Setenv("REDIS_DB", "2")
	t.Setenv("JWT_SECRET", "super-secret-jwt-key-for-testing-at-least-32-chars")
	t.Setenv("JWT_ACCESS_EXPIRY", "30m")
	t.Setenv("JWT_REFRESH_EXPIRY", "168h")
	t.Setenv("COOKIE_DOMAIN", ".example.com")
	t.Setenv("COOKIE_SECURE", "true")
	t.Setenv("RATE_LIMIT_BACKEND", "redis")
	t.Setenv("RATE_LIMIT_REQUESTS_PER_MIN", "120")
	t.Setenv("RATE_LIMIT_BURST", "20")
	t.Setenv("SMTP_HOST", "smtp.internal")
	t.Setenv("SMTP_PORT", "587")
	t.Setenv("SMTP_USER", "smtpuser")
	t.Setenv("SMTP_PASS", "smtppass")
	t.Setenv("SMTP_FROM", "no-reply@example.com")
	t.Setenv("MINIO_ENDPOINT", "minio.internal:9000")
	t.Setenv("MINIO_ACCESS_KEY", "accessKey123")
	t.Setenv("MINIO_SECRET_KEY", "secretKey123")
	t.Setenv("MINIO_USE_SSL", "true")
	t.Setenv("MINIO_BUCKET_NAME", "my-bucket")
	t.Setenv("MINIO_PUBLIC_URL", "https://cdn.example.com")

	cfg, err := config.Load()
	require.NoError(t, err)
	assert.Equal(t, 9090, cfg.App.Port)
	assert.Equal(t, "staging", cfg.App.Env)
	assert.Equal(t, "db.internal", cfg.Database.Host)
	assert.Equal(t, 5433, cfg.Database.Port)
	assert.Equal(t, 50, cfg.Database.MaxOpenConns)
	assert.Equal(t, 25, cfg.Database.MaxIdleConns)
	assert.Equal(t, 15*time.Minute, cfg.Database.ConnMaxLifetime)
	assert.Equal(t, "redis.internal:6380", cfg.Redis.Addr())
	assert.Equal(t, 2, cfg.Redis.DB)
	assert.True(t, cfg.JWT.CookieSecure)
	assert.True(t, cfg.Storage.UseSSL)
	assert.Equal(t, "https://cdn.example.com", cfg.Storage.PublicURL)
}

func TestConfig_ProductionSecretValidation(t *testing.T) {
	t.Setenv("APP_ENV", "production")
	t.Setenv("JWT_SECRET", "short")

	_, err := config.Load()
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "JWT_SECRET must be at least 32 characters")

	t.Setenv("JWT_SECRET", "this-is-a-valid-production-jwt-secret-with-over-32-chars")
	t.Setenv("DB_PASSWORD", "a-real-production-db-password")
	cfg, err := config.Load()
	require.NoError(t, err)
	assert.Equal(t, "production", cfg.App.Env)
}

func TestConfig_InvalidEnvFallback(t *testing.T) {
	t.Setenv("APP_PORT", "not-a-number")
	t.Setenv("COOKIE_SECURE", "not-a-bool")

	cfg, err := config.Load()
	require.NoError(t, err)
	assert.Equal(t, 8080, cfg.App.Port)
	assert.False(t, cfg.JWT.CookieSecure)
}
