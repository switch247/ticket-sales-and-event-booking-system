package payment

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/switch247/ticket-sales-and-event-booking-system/api/internal/domain"
	"github.com/switch247/ticket-sales-and-event-booking-system/api/pkg/config"
)

var allowedOnlineProviders = map[string]string{
	"":          "simulated",
	"simulated": "simulated",
	"telebirr":  "telebirr",
	"cbebirr":   "cbebirr",
	"chapa":     "chapa",
	"amole":     "amole",
	"mpesa":     "mpesa",
	"card":      "card",
}

// SimulatedGateway is a realistic, deterministic in-process payment gateway simulator.
// It supports Ethiopian mobile wallets (Telebirr, CBE Birr, Chapa, Amole, M-Pesa),
// card, and cash providers, plus explicit outcome simulation and sandbox phone triggers.
type SimulatedGateway struct {
	latency time.Duration
}

// NewSimulatedGateway constructs an in-process payment simulator.
func NewSimulatedGateway(latency time.Duration) *SimulatedGateway {
	if latency < 0 {
		latency = 0
	}
	return &SimulatedGateway{latency: latency}
}

// Charge executes a simulated authorization and capture.
func (g *SimulatedGateway) Charge(ctx context.Context, req domain.ChargeRequest) (*domain.ChargeResult, error) {
	if req.AmountMinor < 0 {
		return nil, domain.NewBadRequest("payment amount cannot be negative")
	}

	provider, err := normalizeProvider(req.Method, req.Provider)
	if err != nil {
		return nil, err
	}

	if g.latency > 0 {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(g.latency):
		}
	}

	now := time.Now().UTC()
	ref := generateProviderRef(provider)

	// Cash at POS is settled immediately on handoff unless explicitly simulated to fail.
	outcome := req.SimulateOutcome
	if outcome == "" && req.Method == domain.PaymentOnline {
		outcome = inferOutcomeFromPhone(req.PayerPhone)
	}

	switch outcome {
	case "", domain.OutcomeSucceed:
		return &domain.ChargeResult{
			Status:            domain.PaymentSucceeded,
			Provider:          provider,
			ProviderReference: ref,
			ProcessedAt:       now,
		}, nil
	case domain.OutcomeDeclined:
		return &domain.ChargeResult{
			Status:            domain.PaymentFailed,
			Provider:          provider,
			ProviderReference: ref,
			FailureCode:       "PAYMENT_DECLINED",
			FailureReason:     fmt.Sprintf("%s declined the payment authorization", strings.ToUpper(provider)),
			ProcessedAt:       now,
		}, nil
	case domain.OutcomeInsufficientFunds:
		return &domain.ChargeResult{
			Status:            domain.PaymentFailed,
			Provider:          provider,
			ProviderReference: ref,
			FailureCode:       "INSUFFICIENT_FUNDS",
			FailureReason:     fmt.Sprintf("Insufficient balance in %s account", strings.ToUpper(provider)),
			ProcessedAt:       now,
		}, nil
	case domain.OutcomeTimeout:
		return &domain.ChargeResult{
			Status:            domain.PaymentFailed,
			Provider:          provider,
			ProviderReference: ref,
			FailureCode:       "GATEWAY_TIMEOUT",
			FailureReason:     fmt.Sprintf("%s timed out waiting for confirmation", strings.ToUpper(provider)),
			ProcessedAt:       now,
		}, nil
	case domain.OutcomeNetworkError:
		return &domain.ChargeResult{
			Status:            domain.PaymentFailed,
			Provider:          provider,
			ProviderReference: ref,
			FailureCode:       "PROVIDER_UNAVAILABLE",
			FailureReason:     fmt.Sprintf("%s gateway is temporarily unavailable", strings.ToUpper(provider)),
			ProcessedAt:       now,
		}, nil
	default:
		return nil, domain.NewValidation(map[string]string{
			"simulate_outcome": "must be one of succeed, declined, insufficient_funds, timeout, network_error",
		})
	}
}

// Disburse executes a simulated outbound bank/wallet payout transfer.
func (g *SimulatedGateway) Disburse(ctx context.Context, req domain.DisburseRequest) (*domain.DisburseResult, error) {
	if g.latency > 0 {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(g.latency):
		}
	}
	now := time.Now().UTC()
	ref := generateProviderRef("payout")
	switch strings.ToLower(strings.TrimSpace(req.SimulateOutcome)) {
	case "", "succeed":
		return &domain.DisburseResult{
			Succeeded:         true,
			ProviderReference: ref,
			ProcessedAt:       now,
		}, nil
	case "bank_timeout":
		return &domain.DisburseResult{
			Succeeded:         false,
			ProviderReference: ref,
			FailureReason:     "Simulated bank/wallet transfer timed out",
			ProcessedAt:       now,
		}, nil
	case "account_mismatch":
		return &domain.DisburseResult{
			Succeeded:         false,
			ProviderReference: ref,
			FailureReason:     "Destination account name mismatch reported by bank",
			ProcessedAt:       now,
		}, nil
	default:
		return nil, domain.NewValidation(map[string]string{
			"simulate_outcome": "must be one of succeed, bank_timeout, account_mismatch",
		})
	}
}

// HTTPGateway delegates payment execution to an external payment microservice over HTTP+JSON.
// Activate via PAYMENT_PROVIDER_MODE=http and PAYMENT_GATEWAY_URL without altering business logic.
type HTTPGateway struct {
	baseURL string
	apiKey  string
	client  *http.Client
}

// NewHTTPGateway constructs an HTTP payment gateway client.
func NewHTTPGateway(baseURL, apiKey string, timeout time.Duration) *HTTPGateway {
	if timeout <= 0 {
		timeout = 15 * time.Second
	}
	return &HTTPGateway{
		baseURL: strings.TrimRight(baseURL, "/"),
		apiKey:  apiKey,
		client:  &http.Client{Timeout: timeout},
	}
}

// Charge posts a ChargeRequest to POST <baseURL>/v1/charges and decodes ChargeResult.
func (g *HTTPGateway) Charge(ctx context.Context, req domain.ChargeRequest) (*domain.ChargeResult, error) {
	provider, err := normalizeProvider(req.Method, req.Provider)
	if err != nil {
		return nil, err
	}
	req.Provider = provider

	body, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("marshal charge request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, g.baseURL+"/v1/charges", bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("create payment http request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")
	if req.IdempotencyKey != "" {
		httpReq.Header.Set("Idempotency-Key", req.IdempotencyKey)
	}
	if g.apiKey != "" {
		httpReq.Header.Set("Authorization", "Bearer "+g.apiKey)
	}

	resp, err := g.client.Do(httpReq)
	if err != nil {
		return &domain.ChargeResult{
			Status:        domain.PaymentFailed,
			Provider:      provider,
			FailureCode:   "PROVIDER_UNAVAILABLE",
			FailureReason: "external payment service could not be reached",
			ProcessedAt:   time.Now().UTC(),
		}, nil
	}
	defer func() { _ = resp.Body.Close() }()

	var result domain.ChargeResult
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("decode payment gateway response (status %d): %w", resp.StatusCode, err)
	}
	if result.Provider == "" {
		result.Provider = provider
	}
	if result.ProcessedAt.IsZero() {
		result.ProcessedAt = time.Now().UTC()
	}
	if resp.StatusCode >= 400 && result.Status == "" {
		result.Status = domain.PaymentFailed
		if result.FailureReason == "" {
			result.FailureReason = fmt.Sprintf("payment service returned HTTP %d", resp.StatusCode)
		}
	}
	return &result, nil
}

// Disburse forwards an outbound payout request to the external HTTP payment service.
func (g *HTTPGateway) Disburse(ctx context.Context, req domain.DisburseRequest) (*domain.DisburseResult, error) {
	payload, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("marshal disburse request: %w", err)
	}
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, g.baseURL+"/v1/disbursements", bytes.NewReader(payload))
	if err != nil {
		return nil, fmt.Errorf("build disburse http request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")
	if g.apiKey != "" {
		httpReq.Header.Set("Authorization", "Bearer "+g.apiKey)
	}
	resp, err := g.client.Do(httpReq)
	if err != nil {
		return &domain.DisburseResult{
			Succeeded:     false,
			FailureReason: fmt.Sprintf("payment service unreachable: %v", err),
			ProcessedAt:   time.Now().UTC(),
		}, nil
	}
	defer func() { _ = resp.Body.Close() }()
	var res domain.DisburseResult
	if err := json.NewDecoder(resp.Body).Decode(&res); err != nil {
		return nil, fmt.Errorf("decode disburse response: %w", err)
	}
	if res.ProcessedAt.IsZero() {
		res.ProcessedAt = time.Now().UTC()
	}
	return &res, nil
}

// NewGateway constructs the configured PaymentGateway (default: in-process simulator).
func NewGateway(cfg config.PaymentConfig) domain.PaymentGateway {
	if strings.EqualFold(strings.TrimSpace(cfg.Mode), "http") && strings.TrimSpace(cfg.GatewayURL) != "" {
		return NewHTTPGateway(cfg.GatewayURL, cfg.APIKey, cfg.Timeout)
	}
	return NewSimulatedGateway(time.Duration(cfg.SimLatencyMS) * time.Millisecond)
}

func normalizeProvider(method domain.PaymentMethod, raw string) (string, error) {
	cleaned := strings.ToLower(strings.TrimSpace(raw))
	if method == domain.PaymentCash {
		if cleaned == "" || cleaned == "cash" || cleaned == "pos_cash" {
			return "cash", nil
		}
		return "", domain.NewValidation(map[string]string{
			"provider": "cash payments must use provider 'cash'",
		})
	}
	if p, ok := allowedOnlineProviders[cleaned]; ok {
		return p, nil
	}
	return "", domain.NewValidation(map[string]string{
		"provider": "unsupported online payment provider (supported: simulated, telebirr, cbebirr, chapa, amole, mpesa, card)",
	})
}

func inferOutcomeFromPhone(phone string) domain.SimulatedPaymentOutcome {
	digits := strings.TrimSpace(phone)
	switch {
	case strings.HasSuffix(digits, "0000"):
		return domain.OutcomeInsufficientFunds
	case strings.HasSuffix(digits, "9999"):
		return domain.OutcomeDeclined
	case strings.HasSuffix(digits, "8888"):
		return domain.OutcomeTimeout
	default:
		return domain.OutcomeSucceed
	}
}

func generateProviderRef(provider string) string {
	b := make([]byte, 6)
	_, _ = rand.Read(b)
	return fmt.Sprintf("SIM-%s-%s", strings.ToUpper(provider), strings.ToUpper(hex.EncodeToString(b)))
}
