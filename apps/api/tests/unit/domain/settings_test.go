package domain_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/switch247/ticket-sales-and-event-booking-system/api/internal/domain"
)

func TestConvertMinor(t *testing.T) {
	rates := domain.DefaultExchangeRates()

	assert.Equal(t, int64(16800), domain.ConvertMinor(100, "USD", "ETB", rates))
	assert.Equal(t, int64(100), domain.ConvertMinor(16800, "ETB", "USD", rates))
	assert.Equal(t, int64(5000), domain.ConvertMinor(5000, "ETB", "ETB", rates))
	assert.Equal(t, int64(19000), domain.ConvertMinor(100, "EUR", "ETB", rates))
	assert.Equal(t, int64(21500), domain.ConvertMinor(100, "GBP", "ETB", rates))
}
