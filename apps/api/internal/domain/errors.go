package domain

import (
	"errors"
	"fmt"
	"strings"
)

// Sentinel errors for standard domain failure conditions.
// These are intended for comparison using errors.Is().
var (
	ErrNotFound      = errors.New("resource not found")
	ErrForbidden     = errors.New("access forbidden")
	ErrUnauthorized  = errors.New("unauthorized access")
	ErrConflict      = errors.New("resource already exists")
	ErrValidation    = errors.New("validation failed")
	ErrRateLimited   = errors.New("rate limit exceeded")
	ErrExpired       = errors.New("token or resource has expired")
	ErrPaymentFailed = errors.New("payment failed")
	ErrInternal      = errors.New("internal system error")
)

// AppError represents a structured, domain-aware error carrying
// machine-readable codes, user-facing descriptions, and optional field-level details.
type AppError struct {
	Code    string            `json:"code"`
	Message string            `json:"message"`
	Details map[string]string `json:"details,omitempty"`
	Err     error             `json:"-"`
}

func (e *AppError) Error() string {
	if e.Err != nil && e.Message != "" {
		return fmt.Sprintf("%s: %v", e.Message, e.Err)
	}
	if e.Message != "" {
		return e.Message
	}
	if e.Err != nil {
		return e.Err.Error()
	}
	return e.Code
}

// Unwrap implements Go 1.13 error unwrapping for errors.Is and errors.As.
func (e *AppError) Unwrap() error {
	return e.Err
}

func NewNotFound(resource string, id any) *AppError {
	return &AppError{
		Code:    fmt.Sprintf("%s_NOT_FOUND", strings.ToUpper(resource)),
		Message: fmt.Sprintf("%s with id '%v' was not found", resource, id),
		Err:     ErrNotFound,
	}
}

func NewForbidden(reason string) *AppError {
	return &AppError{Code: "FORBIDDEN", Message: reason, Err: ErrForbidden}
}

func NewUnauthorized(reason string) *AppError {
	return &AppError{Code: "UNAUTHORIZED", Message: reason, Err: ErrUnauthorized}
}

func NewConflict(resource, reason string) *AppError {
	return &AppError{
		Code:    fmt.Sprintf("%s_CONFLICT", strings.ToUpper(resource)),
		Message: reason,
		Err:     ErrConflict,
	}
}

func NewValidation(details map[string]string) *AppError {
	return &AppError{
		Code:    "VALIDATION_FAILED",
		Message: "provided payload failed validation checks",
		Details: details,
		Err:     ErrValidation,
	}
}

func NewRateLimited(retryAfterSeconds int) *AppError {
	return &AppError{
		Code:    "TOO_MANY_REQUESTS",
		Message: fmt.Sprintf("rate limit exceeded, please retry after %d seconds", retryAfterSeconds),
		Err:     ErrRateLimited,
	}
}

func NewExpired(tokenType string) *AppError {
	return &AppError{
		Code:    fmt.Sprintf("%s_EXPIRED", strings.ToUpper(tokenType)),
		Message: fmt.Sprintf("the provided %s has expired", tokenType),
		Err:     ErrExpired,
	}
}

func NewBadRequest(reason string) *AppError {
	return &AppError{Code: "BAD_REQUEST", Message: reason, Err: ErrValidation}
}

func NewPaymentFailed(failureCode, reason string) *AppError {
	details := map[string]string{}
	if failureCode != "" {
		details["failure_code"] = failureCode
	}
	return &AppError{
		Code:    "PAYMENT_FAILED",
		Message: reason,
		Details: details,
		Err:     ErrPaymentFailed,
	}
}
