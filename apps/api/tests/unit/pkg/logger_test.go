package pkg_test

import (
	"testing"

	"github.com/switch247/ticket-sales-and-event-booking-system/api/pkg/logger"
	"github.com/rs/zerolog"
	"github.com/stretchr/testify/assert"
)

func TestLogger_InitAndLevels(t *testing.T) {
	levels := []struct {
		input    string
		expected zerolog.Level
	}{
		{"debug", zerolog.DebugLevel},
		{"info", zerolog.InfoLevel},
		{"warn", zerolog.WarnLevel},
		{"warning", zerolog.WarnLevel},
		{"error", zerolog.ErrorLevel},
		{"fatal", zerolog.FatalLevel},
		{"unknown", zerolog.InfoLevel},
	}

	for _, tc := range levels {
		t.Run(tc.input, func(t *testing.T) {
			l := logger.Init(tc.input, "production")
			assert.Equal(t, tc.expected, l.GetLevel())
		})
	}

	// Test development environment writer initialization
	devLogger := logger.Init("debug", "development")
	assert.Equal(t, zerolog.DebugLevel, devLogger.GetLevel())
}

func TestLogger_EventWrappers(t *testing.T) {
	logger.Init("debug", "production")

	assert.NotNil(t, logger.Info())
	assert.NotNil(t, logger.Warn())
	assert.NotNil(t, logger.Error())
	assert.NotNil(t, logger.Debug())
	assert.NotNil(t, logger.Fatal())
}
