package response

import (
	"errors"
	"net/http"

	"github.com/switch247/ticket-sales-and-event-booking-system/api/internal/domain"
	"github.com/switch247/ticket-sales-and-event-booking-system/api/pkg/logger"
	"github.com/gin-gonic/gin"
)

// HandleError translates domain errors and AppError structs into standardized HTTP response envelopes.
func HandleError(c *gin.Context, err error) {
	if err == nil {
		return
	}

	var appErr *domain.AppError
	if errors.As(err, &appErr) {
		status := http.StatusInternalServerError

		switch {
		case errors.Is(appErr, domain.ErrNotFound):
			status = http.StatusNotFound
		case errors.Is(appErr, domain.ErrForbidden):
			status = http.StatusForbidden
		case errors.Is(appErr, domain.ErrConflict):
			status = http.StatusConflict
		case errors.Is(appErr, domain.ErrValidation):
			status = http.StatusBadRequest
		case errors.Is(appErr, domain.ErrUnauthorized):
			status = http.StatusUnauthorized
		case errors.Is(appErr, domain.ErrExpired):
			status = http.StatusUnauthorized
		case errors.Is(appErr, domain.ErrRateLimited):
			status = http.StatusTooManyRequests
		case errors.Is(appErr, domain.ErrPaymentFailed):
			status = http.StatusPaymentRequired
		default:
			logger.Error().Err(err).Str("path", c.Request.URL.Path).Msg("unhandled app error mapped to 500")
			InternalError(c)
			return
		}

		c.JSON(status, Envelope{
			Error: &ErrorPayload{
				Code:    appErr.Code,
				Message: appErr.Message,
				Details: appErr.Details,
			},
		})
		return
	}

	// Unknown or generic error — log full detail securely, return sanitized 500
	logger.Error().Err(err).Str("path", c.Request.URL.Path).Msg("unhandled server error")
	InternalError(c)
}
