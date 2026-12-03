package response

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// ErrorPayload defines the standardized API error structure.
type ErrorPayload struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Details any    `json:"details,omitempty"`
}

// Envelope represents the unified API response format.
type Envelope struct {
	Data  any           `json:"data,omitempty"`
	Meta  any           `json:"meta,omitempty"`
	Error *ErrorPayload `json:"error,omitempty"`
}

// Meta holds pagination metadata.
type Meta struct {
	Total int64 `json:"total"`
	Page  int   `json:"page,omitempty"`
	Limit int   `json:"limit,omitempty"`
}

// OK writes a 200 OK response with data.
func OK(c *gin.Context, data any) {
	c.JSON(http.StatusOK, Envelope{Data: data})
}

// OKWithMeta writes a 200 OK response with data and pagination metadata.
func OKWithMeta(c *gin.Context, data any, meta Meta) {
	c.JSON(http.StatusOK, Envelope{
		Data: data,
		Meta: meta,
	})
}

// Created writes a 201 Created response.
func Created(c *gin.Context, data any) {
	c.JSON(http.StatusCreated, Envelope{Data: data})
}

// NoContent writes a 204 No Content response.
func NoContent(c *gin.Context) {
	c.Status(http.StatusNoContent)
}

// BadRequest writes a 400 Bad Request error.
func BadRequest(c *gin.Context, code, message string, details any) {
	c.JSON(http.StatusBadRequest, Envelope{
		Error: &ErrorPayload{
			Code:    code,
			Message: message,
			Details: details,
		},
	})
}

// Unauthorized writes a 401 Unauthorized error.
func Unauthorized(c *gin.Context, message string) {
	if message == "" {
		message = "unauthorized access"
	}
	c.JSON(http.StatusUnauthorized, Envelope{
		Error: &ErrorPayload{
			Code:    "UNAUTHORIZED",
			Message: message,
		},
	})
}

// Forbidden writes a 403 Forbidden error.
func Forbidden(c *gin.Context, message string) {
	if message == "" {
		message = "access forbidden"
	}
	c.JSON(http.StatusForbidden, Envelope{
		Error: &ErrorPayload{
			Code:    "FORBIDDEN",
			Message: message,
		},
	})
}

// NotFound writes a 404 Not Found error.
func NotFound(c *gin.Context, code, message string) {
	c.JSON(http.StatusNotFound, Envelope{
		Error: &ErrorPayload{
			Code:    code,
			Message: message,
		},
	})
}

// Conflict writes a 409 Conflict error.
func Conflict(c *gin.Context, code, message string) {
	c.JSON(http.StatusConflict, Envelope{
		Error: &ErrorPayload{
			Code:    code,
			Message: message,
		},
	})
}

// TooManyRequests writes a 429 Too Many Requests error.
func TooManyRequests(c *gin.Context, message string) {
	c.JSON(http.StatusTooManyRequests, Envelope{
		Error: &ErrorPayload{
			Code:    "TOO_MANY_REQUESTS",
			Message: message,
		},
	})
}

// InternalError writes a generic 500 Internal Server Error without leaking internal system details.
func InternalError(c *gin.Context) {
	c.JSON(http.StatusInternalServerError, Envelope{
		Error: &ErrorPayload{
			Code:    "INTERNAL_ERROR",
			Message: "an internal server error occurred",
		},
	})
}
