package handler

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/switch247/ticket-sales-and-event-booking-system/api/internal/application"
	"github.com/switch247/ticket-sales-and-event-booking-system/api/internal/delivery/http/response"
	"github.com/switch247/ticket-sales-and-event-booking-system/api/internal/domain"
)

// WebhookHandler verifies HMAC-signed callbacks from external payment aggregators.
type WebhookHandler struct {
	bookingUC     application.BookingUseCase
	webhookSecret string
}

// NewWebhookHandler constructs a WebhookHandler.
func NewWebhookHandler(bookingUC application.BookingUseCase, webhookSecret string) *WebhookHandler {
	return &WebhookHandler{
		bookingUC:     bookingUC,
		webhookSecret: webhookSecret,
	}
}

type paymentWebhookPayload struct {
	BookingID         uuid.UUID            `json:"booking_id"`
	ProviderReference string               `json:"provider_reference"`
	Provider          string               `json:"provider"`
	Status            domain.PaymentStatus `json:"status"`
	FailureReason     string               `json:"failure_reason"`
	ProcessedAt       time.Time            `json:"processed_at"`
}

// HandlePaymentWebhook processes signed payment callbacks from the payment aggregator.
func (h *WebhookHandler) HandlePaymentWebhook(c *gin.Context) {
	rawBody, err := io.ReadAll(io.LimitReader(c.Request.Body, 1<<20))
	if err != nil {
		response.HandleError(c, domain.NewValidation(map[string]string{"body": "failed to read webhook payload"}))
		return
	}

	if h.webhookSecret != "" {
		sigHeader := strings.TrimSpace(c.GetHeader("X-TicketFlow-Signature"))
		if !verifyHMACSignature(h.webhookSecret, rawBody, sigHeader) {
			response.HandleError(c, domain.NewUnauthorized("invalid webhook signature"))
			return
		}
	}

	var payload paymentWebhookPayload
	if err := json.Unmarshal(rawBody, &payload); err != nil {
		response.HandleError(c, domain.NewValidation(map[string]string{"body": "invalid JSON payload"}))
		return
	}
	if payload.BookingID == uuid.Nil {
		response.HandleError(c, domain.NewValidation(map[string]string{"booking_id": "booking_id is required"}))
		return
	}

	if err := h.bookingUC.SettlePaymentWebhook(
		c.Request.Context(),
		payload.BookingID,
		payload.Provider,
		payload.ProviderReference,
		payload.Status,
		payload.FailureReason,
		payload.ProcessedAt,
	); err != nil {
		response.HandleError(c, err)
		return
	}

	response.OK(c, gin.H{"received": true})
}

func verifyHMACSignature(secret string, body []byte, header string) bool {
	const prefix = "sha256="
	if !strings.HasPrefix(header, prefix) {
		return false
	}
	providedHex := strings.TrimPrefix(header, prefix)
	providedMAC, err := hex.DecodeString(providedHex)
	if err != nil {
		return false
	}
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(body)
	expectedMAC := mac.Sum(nil)
	return hmac.Equal(providedMAC, expectedMAC)
}
