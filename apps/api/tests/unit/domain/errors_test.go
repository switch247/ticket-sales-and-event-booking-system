package domain_test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/switch247/ticket-sales-and-event-booking-system/api/internal/domain"
)

func TestAppError_UnwrapAndErrorsIs(t *testing.T) {
	notFoundErr := domain.NewNotFound("event", "123e4567-e89b-12d3-a456-426614174000")
	assert.True(t, errors.Is(notFoundErr, domain.ErrNotFound))
	assert.False(t, errors.Is(notFoundErr, domain.ErrForbidden))
	assert.Contains(t, notFoundErr.Error(), "event with id '123e4567-e89b-12d3-a456-426614174000' was not found")

	forbiddenErr := domain.NewForbidden("only the owner can modify this venue")
	assert.True(t, errors.Is(forbiddenErr, domain.ErrForbidden))
	assert.Equal(t, "FORBIDDEN", forbiddenErr.Code)

	conflictErr := domain.NewConflict("review", "already reviewed")
	assert.True(t, errors.Is(conflictErr, domain.ErrConflict))
	assert.Equal(t, "REVIEW_CONFLICT", conflictErr.Code)

	validationErr := domain.NewValidation(map[string]string{"rating": "must be between 1 and 5"})
	assert.True(t, errors.Is(validationErr, domain.ErrValidation))
	assert.Equal(t, "must be between 1 and 5", validationErr.Details["rating"])

	rateLimitErr := domain.NewRateLimited(60)
	assert.True(t, errors.Is(rateLimitErr, domain.ErrRateLimited))
	assert.Contains(t, rateLimitErr.Message, "60 seconds")

	unauthErr := domain.NewUnauthorized("invalid token")
	assert.True(t, errors.Is(unauthErr, domain.ErrUnauthorized))
	assert.Equal(t, "UNAUTHORIZED", unauthErr.Code)

	expiredErr := domain.NewExpired("session")
	assert.True(t, errors.Is(expiredErr, domain.ErrExpired))
	assert.Equal(t, "SESSION_EXPIRED", expiredErr.Code)

	badReqErr := domain.NewBadRequest("invalid payload")
	assert.True(t, errors.Is(badReqErr, domain.ErrValidation))
	assert.Equal(t, "BAD_REQUEST", badReqErr.Code)

	// AppError.Error() formatting branches
	errOnly := &domain.AppError{Err: errors.New("underlying cause")}
	assert.Equal(t, "underlying cause", errOnly.Error())

	codeOnly := &domain.AppError{Code: "CUSTOM_CODE"}
	assert.Equal(t, "CUSTOM_CODE", codeOnly.Error())
}

func TestAppError_ErrorsAs(t *testing.T) {
	var err error = domain.NewNotFound("user", "user-id-abc")

	var target *domain.AppError
	require.True(t, errors.As(err, &target))
	assert.Equal(t, "USER_NOT_FOUND", target.Code)
	assert.Equal(t, domain.ErrNotFound, target.Unwrap())
}
