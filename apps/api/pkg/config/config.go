package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

// Config represents all application runtime settings.
type Config struct {
	App       AppConfig
	Database  DatabaseConfig
	Redis     RedisConfig
	JWT       JWTConfig
	RateLimit RateLimitConfig
	Platform  PlatformConfig
	Payment   PaymentConfig
	Security  SecurityConfig
	SMTP      SMTPConfig
	Storage   StorageConfig
}

// AppConfig holds process-level settings.
type AppConfig struct {
	Name           string
	Env            string
	Port           int
	Timezone       string
	AllowedOrigins []string
}

// DatabaseConfig holds PostgreSQL connection settings.
type DatabaseConfig struct {
	Host            string
	Port            int
	User            string
	Password        string
	Name            string
	SSLMode         string
	MaxOpenConns    int
	MaxIdleConns    int
	ConnMaxLifetime time.Duration
}

func (d DatabaseConfig) DSN() string {
	return fmt.Sprintf(
		"host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
		d.Host, d.Port, d.User, d.Password, d.Name, d.SSLMode,
	)
}

func (d DatabaseConfig) URL() string {
	return fmt.Sprintf(
		"postgres://%s:%s@%s:%d/%s?sslmode=%s",
		d.User, d.Password, d.Host, d.Port, d.Name, d.SSLMode,
	)
}

// RedisConfig is reserved for optional caching and distributed rate limiting.
type RedisConfig struct {
	Host     string
	Port     int
	Password string
	DB       int
}

func (r RedisConfig) Addr() string {
	return fmt.Sprintf("%s:%d", r.Host, r.Port)
}

const (
	// RefreshTokenCookieName is the standard HTTP-only cookie name used for refresh tokens.
	RefreshTokenCookieName = "refresh_token"
)

// JWTConfig holds token and cookie settings.
type JWTConfig struct {
	Secret        string
	AccessExpiry  time.Duration
	RefreshExpiry time.Duration
	CookieDomain  string
	CookieSecure  bool
}

// RateLimitConfig selects the rate limiter backend.
type RateLimitConfig struct {
	Backend string // "memory" or "redis"
}

// PlatformConfig holds defaults that administrators can later change through the UI.
type PlatformConfig struct {
	FeeBPS   int
	Currency string
}

// PaymentConfig selects and tunes the payment gateway adapter.
type PaymentConfig struct {
	Mode         string // "simulator" (default) or "http"
	GatewayURL   string
	APIKey       string
	SimLatencyMS int
	Timeout      time.Duration
}

// SecurityConfig holds data-at-rest encryption settings (e.g. payout account numbers).
type SecurityConfig struct {
	EncryptionKey string
}

// SMTPConfig holds mailer settings.
type SMTPConfig struct {
	Host      string
	Port      int
	User      string
	Password  string
	FromEmail string
	FromName  string
}

// StorageConfig holds S3/MinIO settings.
type StorageConfig struct {
	Endpoint     string
	AccessKey    string
	SecretKey    string
	Bucket       string
	BackupBucket string
	UseSSL       bool
	PublicURL    string
}

// Load reads configuration from environment variables, optionally loading a .env file.
func Load() (*Config, error) {
	_ = godotenv.Load()

	cfg := &Config{
		App: AppConfig{
			Name:           getEnv("APP_NAME", "ticketflow-api"),
			Env:            getEnv("APP_ENV", "development"),
			Port:           getEnvAsInt("APP_PORT", 8080),
			Timezone:       getEnv("APP_TIMEZONE", "Africa/Addis_Ababa"),
			AllowedOrigins: getEnvAsCSV("CORS_ALLOWED_ORIGINS", []string{"http://localhost:3000", "http://localhost:5173"}),
		},
		Database: DatabaseConfig{
			Host:            getEnv("DB_HOST", "localhost"),
			Port:            getEnvAsInt("DB_PORT", 5432),
			User:            getEnv("DB_USER", "postgres"),
			Password:        getEnv("DB_PASSWORD", "postgres"),
			Name:            getEnv("DB_NAME", "ticketflow"),
			SSLMode:         getEnv("DB_SSL_MODE", "disable"),
			MaxOpenConns:    getEnvAsInt("DB_MAX_OPEN_CONNS", 25),
			MaxIdleConns:    getEnvAsInt("DB_MAX_IDLE_CONNS", 10),
			ConnMaxLifetime: getEnvAsDuration("DB_CONN_MAX_LIFETIME", 15*time.Minute),
		},
		Redis: RedisConfig{
			Host:     getEnv("REDIS_HOST", "localhost"),
			Port:     getEnvAsInt("REDIS_PORT", 6379),
			Password: getEnv("REDIS_PASSWORD", ""),
			DB:       getEnvAsInt("REDIS_DB", 0),
		},
		JWT: JWTConfig{
			Secret:        getEnv("JWT_SECRET", "local-development-secret-change-me-at-least-32-chars"),
			AccessExpiry:  getEnvAsDuration("JWT_ACCESS_EXPIRY", 15*time.Minute),
			RefreshExpiry: getEnvAsDuration("JWT_REFRESH_EXPIRY", 7*24*time.Hour),
			CookieDomain:  getEnv("COOKIE_DOMAIN", "localhost"),
			CookieSecure:  getEnvAsBool("COOKIE_SECURE", false),
		},
		RateLimit: RateLimitConfig{
			Backend: getEnv("RATE_LIMIT_BACKEND", "memory"),
		},
		Platform: PlatformConfig{
			FeeBPS:   getEnvAsInt("PLATFORM_FEE_BPS", 500),
			Currency: getEnv("PLATFORM_CURRENCY", "ETB"),
		},
		Payment: PaymentConfig{
			Mode:         getEnv("PAYMENT_PROVIDER_MODE", "simulator"),
			GatewayURL:   getEnv("PAYMENT_GATEWAY_URL", ""),
			APIKey:       getEnv("PAYMENT_GATEWAY_API_KEY", ""),
			SimLatencyMS: getEnvAsInt("PAYMENT_SIM_LATENCY_MS", 0),
			Timeout:      getEnvAsDuration("PAYMENT_GATEWAY_TIMEOUT", 15*time.Second),
		},
		Security: SecurityConfig{
			EncryptionKey: getEnv("ENCRYPTION_KEY", ""),
		},
		SMTP: SMTPConfig{
			Host:      getEnv("SMTP_HOST", "localhost"),
			Port:      getEnvAsInt("SMTP_PORT", 1025),
			User:      getEnv("SMTP_USER", ""),
			Password:  getEnv("SMTP_PASSWORD", ""),
			FromEmail: getEnv("SMTP_FROM_EMAIL", "no-reply@ticketflow.local"),
			FromName:  getEnv("SMTP_FROM_NAME", "TicketFlow"),
		},
		Storage: StorageConfig{
			Endpoint:     getEnv("MINIO_ENDPOINT", "localhost:9000"),
			AccessKey:    getEnv("MINIO_ACCESS_KEY", "minioadmin"),
			SecretKey:    getEnv("MINIO_SECRET_KEY", "minioadmin"),
			Bucket:       getEnv("MINIO_BUCKET", "ticketflow-images"),
			BackupBucket: getEnv("MINIO_BACKUP_BUCKET", "ticketflow-backups"),
			UseSSL:       getEnvAsBool("MINIO_USE_SSL", false),
			PublicURL:    getEnv("MINIO_PUBLIC_URL", "http://localhost:9000"),
		},
	}

	if cfg.Platform.FeeBPS < 0 || cfg.Platform.FeeBPS > 10000 {
		return nil, fmt.Errorf("PLATFORM_FEE_BPS must be between 0 and 10000")
	}
	if cfg.App.Env == "production" {
		if len(cfg.JWT.Secret) < 32 {
			return nil, fmt.Errorf("JWT_SECRET must be at least 32 characters in production")
		}
		if cfg.Database.Password == "postgres" || cfg.Database.Password == "" {
			return nil, fmt.Errorf("a non-default DB_PASSWORD is required in production")
		}
	}

	return cfg, nil
}

func getEnv(key, defaultVal string) string {
	if val, ok := os.LookupEnv(key); ok {
		return val
	}
	return defaultVal
}

func getEnvAsInt(key string, defaultVal int) int {
	if valStr, ok := os.LookupEnv(key); ok {
		if val, err := strconv.Atoi(valStr); err == nil {
			return val
		}
	}
	return defaultVal
}

func getEnvAsBool(key string, defaultVal bool) bool {
	if valStr, ok := os.LookupEnv(key); ok {
		if val, err := strconv.ParseBool(valStr); err == nil {
			return val
		}
	}
	return defaultVal
}

func getEnvAsDuration(key string, defaultVal time.Duration) time.Duration {
	if valStr, ok := os.LookupEnv(key); ok {
		if val, err := time.ParseDuration(valStr); err == nil {
			return val
		}
	}
	return defaultVal
}

func getEnvAsCSV(key string, defaultVal []string) []string {
	raw, ok := os.LookupEnv(key)
	if !ok || strings.TrimSpace(raw) == "" {
		return defaultVal
	}
	parts := strings.Split(raw, ",")
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		if trimmed := strings.TrimSpace(part); trimmed != "" {
			out = append(out, trimmed)
		}
	}
	if len(out) == 0 {
		return defaultVal
	}
	return out
}
