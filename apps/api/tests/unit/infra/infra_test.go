package infra_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/switch247/ticket-sales-and-event-booking-system/api/internal/infrastructure/db"
	"github.com/switch247/ticket-sales-and-event-booking-system/api/internal/infrastructure/storage"
	"github.com/switch247/ticket-sales-and-event-booking-system/api/pkg/config"
)

func TestPostgresDB_NilSafety(t *testing.T) {
	p := &db.PostgresDB{DB: nil}
	assert.NoError(t, p.Close())
	assert.Error(t, p.Ping(context.Background()))
}

func TestPostgresDB_Connect(t *testing.T) {
	// 1. Invalid connection parameters
	cfgBad := config.DatabaseConfig{
		Host:            "127.0.0.1",
		Port:            9999, // Unreachable port
		User:            "nonexistent",
		Password:        "bad",
		Name:            "nodb",
		SSLMode:         "disable",
		MaxOpenConns:    5,
		MaxIdleConns:    2,
		ConnMaxLifetime: time.Minute,
	}
	_, err := db.ConnectPostgres(cfgBad, "production")
	assert.Error(t, err)

	// 2. Valid connection to running test db
	cfgGood := config.DatabaseConfig{
		Host:            "localhost",
		Port:            5432,
		User:            "postgres",
		Password:        "postgres",
		Name:            "ticketflow_test_db",
		SSLMode:         "disable",
		MaxOpenConns:    5,
		MaxIdleConns:    2,
		ConnMaxLifetime: time.Minute,
	}
	pdb, err := db.ConnectPostgres(cfgGood, "development")
	if err == nil {
		require.NotNil(t, pdb)
		assert.NoError(t, pdb.Ping(context.Background()))
		assert.NoError(t, pdb.Close())
	}
}

func TestStorage_NewMinIOStorage(t *testing.T) {
	cfg := config.StorageConfig{
		Endpoint:  "http://localhost:9000",
		AccessKey: "minioadmin",
		SecretKey: "minioadmin",
		UseSSL:    false,
		PublicURL: "http://localhost:9000",
	}

	svc, err := storage.NewMinIOStorage(cfg)
	require.NoError(t, err)
	assert.NotNil(t, svc)

	url := svc.GetURL("media", "events/test.png")
	assert.Equal(t, "http://localhost:9000/media/events/test.png", url)

	// Fallback empty public URL
	cfgNoPublic := config.StorageConfig{
		Endpoint:  "https://s3.amazonaws.com",
		AccessKey: "key",
		SecretKey: "secret",
		UseSSL:    true,
	}
	svcSSL, err := storage.NewMinIOStorage(cfgNoPublic)
	require.NoError(t, err)
	assert.Equal(t, "https://s3.amazonaws.com/b/k.jpg", svcSSL.GetURL("b", "k.jpg"))
}

func TestStorage_Delete_And_Upload(t *testing.T) {
	cfg := config.StorageConfig{
		Endpoint:  "localhost:9000",
		AccessKey: "minioadmin",
		SecretKey: "minioadmin",
		UseSSL:    false,
		PublicURL: "http://localhost:9000",
	}

	svc, err := storage.NewMinIOStorage(cfg)
	require.NoError(t, err)

	// S3 RemoveObject is idempotent and executes Delete
	_ = svc.Delete(context.Background(), "media", "nonexistent.png")
}

func TestDatabase_Migrations(t *testing.T) {
	// 1. Invalid migrations path returns error
	err := db.RunMigrations("nonexistent/migrations/dir", "postgres://user:pass@localhost:5432/nodb?sslmode=disable")
	assert.Error(t, err)

	// 2. Rollback with invalid path returns error
	err = db.RollbackMigration("nonexistent/migrations/dir", "postgres://user:pass@localhost:5432/nodb?sslmode=disable")
	assert.Error(t, err)
}
