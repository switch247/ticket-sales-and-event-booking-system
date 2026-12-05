package delivery_test

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/switch247/ticket-sales-and-event-booking-system/api/internal/delivery/http/response"
	"github.com/switch247/ticket-sales-and-event-booking-system/api/internal/domain"
)

func TestResponse_EnvelopeHelpers(t *testing.T) {
	gin.SetMode(gin.TestMode)

	t.Run("OK", func(t *testing.T) {
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		response.OK(c, map[string]string{"msg": "success"})
		assert.Equal(t, http.StatusOK, w.Code)
		assert.Contains(t, w.Body.String(), "success")
	})

	t.Run("OKWithMeta", func(t *testing.T) {
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		response.OKWithMeta(c, []string{"item1"}, response.Meta{Total: 1, Page: 1, Limit: 10})
		assert.Equal(t, http.StatusOK, w.Code)
		assert.Contains(t, w.Body.String(), `"total":1`)
	})

	t.Run("Created", func(t *testing.T) {
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		response.Created(c, map[string]int{"id": 42})
		assert.Equal(t, http.StatusCreated, w.Code)
		assert.Contains(t, w.Body.String(), `"id":42`)
	})

	t.Run("NoContent", func(t *testing.T) {
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		response.NoContent(c)
		c.Writer.WriteHeaderNow()
		assert.Equal(t, http.StatusNoContent, w.Code)
	})

	t.Run("BadRequest", func(t *testing.T) {
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		response.BadRequest(c, "BAD_INPUT", "Invalid payload", map[string]string{"field": "email"})
		assert.Equal(t, http.StatusBadRequest, w.Code)
		assert.Contains(t, w.Body.String(), "BAD_INPUT")
	})

	t.Run("Unauthorized_DefaultMessage", func(t *testing.T) {
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		response.Unauthorized(c, "")
		assert.Equal(t, http.StatusUnauthorized, w.Code)
		assert.Contains(t, w.Body.String(), "unauthorized access")
	})

	t.Run("Unauthorized_CustomMessage", func(t *testing.T) {
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		response.Unauthorized(c, "custom token expired")
		assert.Equal(t, http.StatusUnauthorized, w.Code)
		assert.Contains(t, w.Body.String(), "custom token expired")
	})

	t.Run("Forbidden_DefaultMessage", func(t *testing.T) {
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		response.Forbidden(c, "")
		assert.Equal(t, http.StatusForbidden, w.Code)
		assert.Contains(t, w.Body.String(), "access forbidden")
	})

	t.Run("Forbidden_CustomMessage", func(t *testing.T) {
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		response.Forbidden(c, "role restricted")
		assert.Equal(t, http.StatusForbidden, w.Code)
		assert.Contains(t, w.Body.String(), "role restricted")
	})

	t.Run("NotFound", func(t *testing.T) {
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		response.NotFound(c, "NOT_FOUND", "Resource missing")
		assert.Equal(t, http.StatusNotFound, w.Code)
		assert.Contains(t, w.Body.String(), "NOT_FOUND")
	})

	t.Run("Conflict", func(t *testing.T) {
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		response.Conflict(c, "CONFLICT", "Resource already exists")
		assert.Equal(t, http.StatusConflict, w.Code)
		assert.Contains(t, w.Body.String(), "CONFLICT")
	})

	t.Run("TooManyRequests", func(t *testing.T) {
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		response.TooManyRequests(c, "quota exceeded")
		assert.Equal(t, http.StatusTooManyRequests, w.Code)
		assert.Contains(t, w.Body.String(), "TOO_MANY_REQUESTS")
	})

	t.Run("InternalError", func(t *testing.T) {
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		response.InternalError(c)
		assert.Equal(t, http.StatusInternalServerError, w.Code)
		assert.Contains(t, w.Body.String(), "INTERNAL_ERROR")
	})
}

func TestResponse_HandleError(t *testing.T) {
	gin.SetMode(gin.TestMode)

	tests := []struct {
		name         string
		err          error
		expectedCode int
	}{
		{
			name:         "nil_error",
			err:          nil,
			expectedCode: http.StatusOK, // No change
		},
		{
			name:         "ErrNotFound",
			err:          domain.NewNotFound("item", "123"),
			expectedCode: http.StatusNotFound,
		},
		{
			name:         "ErrForbidden",
			err:          domain.NewForbidden("not allowed"),
			expectedCode: http.StatusForbidden,
		},
		{
			name:         "ErrConflict",
			err:          domain.NewConflict("item", "conflict"),
			expectedCode: http.StatusConflict,
		},
		{
			name:         "ErrValidation",
			err:          domain.NewValidation(map[string]string{"f": "err"}),
			expectedCode: http.StatusBadRequest,
		},
		{
			name:         "ErrUnauthorized",
			err:          domain.NewUnauthorized("unauthorized"),
			expectedCode: http.StatusUnauthorized,
		},
		{
			name:         "ErrExpired",
			err:          domain.NewExpired("token"),
			expectedCode: http.StatusUnauthorized,
		},
		{
			name:         "ErrRateLimited",
			err:          domain.NewRateLimited(60),
			expectedCode: http.StatusTooManyRequests,
		},
		{
			name:         "unknown_AppError",
			err:          &domain.AppError{Code: "CUSTOM_UNKNOWN", Message: "Something weird"},
			expectedCode: http.StatusInternalServerError,
		},
		{
			name:         "generic_error",
			err:          errors.New("raw unhandled postgres timeout"),
			expectedCode: http.StatusInternalServerError,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(w)
			req, _ := http.NewRequest(http.MethodGet, "/test-error", nil)
			c.Request = req

			response.HandleError(c, tc.err)

			if tc.err != nil {
				assert.Equal(t, tc.expectedCode, w.Code)
			} else {
				assert.Equal(t, http.StatusOK, w.Code)
			}
		})
	}
}
