package infra_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/switch247/ticket-sales-and-event-booking-system/api/internal/domain"
	"github.com/switch247/ticket-sales-and-event-booking-system/api/internal/infrastructure/payment"
	"github.com/switch247/ticket-sales-and-event-booking-system/api/pkg/crypto"
)

func TestSimulatedGateway_ProvidersAndOutcomes(t *testing.T) {
	gw := payment.NewSimulatedGateway(0)
	ctx := context.Background()

	t.Run("supported Ethiopian providers succeed", func(t *testing.T) {
		for _, prov := range []string{"", "simulated", "telebirr", "cbebirr", "chapa", "amole", "mpesa", "card"} {
			res, err := gw.Charge(ctx, domain.ChargeRequest{
				BookingID:        uuid.New(),
				BookingReference: "TF001",
				AmountMinor:      75000,
				Currency:         "ETB",
				Method:           domain.PaymentOnline,
				Provider:         prov,
			})
			require.NoError(t, err, "provider=%s", prov)
			assert.Equal(t, domain.PaymentSucceeded, res.Status)
			assert.NotEmpty(t, res.ProviderReference)
		}
	})

	t.Run("explicit simulated failures", func(t *testing.T) {
		cases := []struct {
			outcome domain.SimulatedPaymentOutcome
			code    string
		}{
			{domain.OutcomeDeclined, "PAYMENT_DECLINED"},
			{domain.OutcomeInsufficientFunds, "INSUFFICIENT_FUNDS"},
			{domain.OutcomeTimeout, "GATEWAY_TIMEOUT"},
			{domain.OutcomeNetworkError, "PROVIDER_UNAVAILABLE"},
		}
		for _, tc := range cases {
			res, err := gw.Charge(ctx, domain.ChargeRequest{
				BookingID:       uuid.New(),
				AmountMinor:     50000,
				Currency:        "ETB",
				Method:          domain.PaymentOnline,
				Provider:        "telebirr",
				SimulateOutcome: tc.outcome,
			})
			require.NoError(t, err)
			assert.Equal(t, domain.PaymentFailed, res.Status)
			assert.Equal(t, tc.code, res.FailureCode)
			assert.NotEmpty(t, res.FailureReason)
		}
	})

	t.Run("sandbox phone triggers deterministic failure", func(t *testing.T) {
		res, err := gw.Charge(ctx, domain.ChargeRequest{
			BookingID:   uuid.New(),
			AmountMinor: 50000,
			Currency:    "ETB",
			Method:      domain.PaymentOnline,
			Provider:    "telebirr",
			PayerPhone:  "+251911000000",
		})
		require.NoError(t, err)
		assert.Equal(t, domain.PaymentFailed, res.Status)
		assert.Equal(t, "INSUFFICIENT_FUNDS", res.FailureCode)
	})

	t.Run("unsupported provider rejected", func(t *testing.T) {
		_, err := gw.Charge(ctx, domain.ChargeRequest{
			BookingID:   uuid.New(),
			AmountMinor: 50000,
			Currency:    "ETB",
			Method:      domain.PaymentOnline,
			Provider:    "unknown_pay",
		})
		assert.ErrorIs(t, err, domain.ErrValidation)
	})

	t.Run("cash payment enforces cash provider", func(t *testing.T) {
		res, err := gw.Charge(ctx, domain.ChargeRequest{
			BookingID:   uuid.New(),
			AmountMinor: 50000,
			Currency:    "ETB",
			Method:      domain.PaymentCash,
			Provider:    "cash",
		})
		require.NoError(t, err)
		assert.Equal(t, domain.PaymentSucceeded, res.Status)
		assert.Equal(t, "cash", res.Provider)
	})
}

func TestHTTPGateway_ExternalServiceAdapter(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/v1/charges", r.URL.Path)
		assert.Equal(t, "Bearer test-api-key", r.Header.Get("Authorization"))
		assert.Equal(t, "idem-123", r.Header.Get("Idempotency-Key"))

		var req domain.ChargeRequest
		require.NoError(t, json.NewDecoder(r.Body).Decode(&req))
		assert.Equal(t, "chapa", req.Provider)

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(domain.ChargeResult{
			Status:            domain.PaymentSucceeded,
			Provider:          "chapa",
			ProviderReference: "EXT-CHAPA-999",
			ProcessedAt:       time.Now().UTC(),
		})
	}))
	defer srv.Close()

	gw := payment.NewHTTPGateway(srv.URL, "test-api-key", 5*time.Second)
	res, err := gw.Charge(context.Background(), domain.ChargeRequest{
		BookingID:      uuid.New(),
		AmountMinor:    100000,
		Currency:       "ETB",
		Method:         domain.PaymentOnline,
		Provider:       "chapa",
		IdempotencyKey: "idem-123",
	})
	require.NoError(t, err)
	assert.Equal(t, domain.PaymentSucceeded, res.Status)
	assert.Equal(t, "EXT-CHAPA-999", res.ProviderReference)
}

func TestCipher_AES256GCMRoundtrip(t *testing.T) {
	key := crypto.DeriveAES256Key("super-secret-dev-key")
	plain := "1000234567891"

	enc, err := crypto.EncryptString(plain, key)
	require.NoError(t, err)
	assert.NotEqual(t, plain, enc)

	dec, err := crypto.DecryptString(enc, key)
	require.NoError(t, err)
	assert.Equal(t, plain, dec)

	assert.Equal(t, "7891", crypto.Last4(plain))
	assert.Equal(t, "0042", crypto.Last4("42"))
}
