package delivery_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/switch247/ticket-sales-and-event-booking-system/api/internal/application"
	"github.com/switch247/ticket-sales-and-event-booking-system/api/internal/delivery/http/middleware"
	"github.com/switch247/ticket-sales-and-event-booking-system/api/internal/delivery/http/v1/dto"
	"github.com/switch247/ticket-sales-and-event-booking-system/api/internal/delivery/http/v1/handler"
	"github.com/switch247/ticket-sales-and-event-booking-system/api/internal/domain"
	"github.com/switch247/ticket-sales-and-event-booking-system/api/internal/infrastructure/jwt"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func setupAuthHandlerTest() (*handler.AuthHandler, *MockAuthUseCase, *gin.Engine) {
	mockUC := new(MockAuthUseCase)
	h := handler.NewAuthHandler(mockUC, "localhost", false)

	r := gin.New()
	r.POST("/signup", h.Signup)
	r.POST("/login", h.Login)
	r.POST("/logout", h.Logout)
	r.POST("/refresh", h.Refresh)
	r.POST("/forgot-password", h.ForgotPassword)
	r.POST("/reset-password", h.ResetPassword)

	// Mock auth context for /me routes
	authGroup := r.Group("", func(c *gin.Context) {
		c.Set(middleware.UserContextKey, &jwt.Claims{
			UserID: uuid.MustParse("00000000-0000-0000-0000-000000000001"),
			Email:  "test@example.com",
			Role:   domain.RoleAttendee,
		})
		c.Next()
	})
	authGroup.GET("/me", h.Me)
	authGroup.PUT("/me", h.UpdateMe)
	authGroup.PUT("/password", h.ChangePassword)
	authGroup.DELETE("/me", h.DeleteAccount)

	return h, mockUC, r
}

func TestAuthHandler_Signup(t *testing.T) {
	_, mockUC, r := setupAuthHandlerTest()

	t.Run("valid_signup_returns_201_and_cookie", func(t *testing.T) {
		reqBody := dto.SignupRequest{
			Name:     "Test User",
			Email:    "test@example.com",
			Password: "securepassword123",
			Role:     "attendee",
		}
		jsonBytes, _ := json.Marshal(reqBody)

		mockUser := &domain.User{
			ID:    uuid.New(),
			Name:  "Test User",
			Email: "test@example.com",
			Role:  domain.RoleAttendee,
		}

		mockUC.On("Signup", mock.Anything, mock.MatchedBy(func(in application.SignupInput) bool {
			return in.Email == "test@example.com"
		})).Return(&application.AuthResult{
			User:            mockUser,
			AccessToken:     "sample_access_token",
			AccessExpiresIn: 900,
			RefreshToken:    "sample_refresh_token",
		}, nil)

		w := httptest.NewRecorder()
		req, _ := http.NewRequest(http.MethodPost, "/signup", bytes.NewBuffer(jsonBytes))
		req.Header.Set("Content-Type", "application/json")
		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusCreated, w.Code)
		assert.Contains(t, w.Body.String(), "sample_access_token")
		assert.Contains(t, w.Header().Get("Set-Cookie"), "refresh_token=sample_refresh_token")
	})

	t.Run("validation_failure_short_password", func(t *testing.T) {
		reqBody := dto.SignupRequest{
			Name:     "Short",
			Email:    "test@example.com",
			Password: "short", // min length 8
		}
		jsonBytes, _ := json.Marshal(reqBody)

		w := httptest.NewRecorder()
		req, _ := http.NewRequest(http.MethodPost, "/signup", bytes.NewBuffer(jsonBytes))
		req.Header.Set("Content-Type", "application/json")
		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusBadRequest, w.Code)
		assert.Contains(t, w.Body.String(), "VALIDATION_FAILED")
	})
}

func TestAuthHandler_Login(t *testing.T) {
	_, mockUC, r := setupAuthHandlerTest()

	t.Run("valid_login_returns_200", func(t *testing.T) {
		reqBody := dto.LoginRequest{
			Email:    "valid@example.com",
			Password: "password123",
		}
		jsonBytes, _ := json.Marshal(reqBody)

		mockUser := &domain.User{
			ID:    uuid.New(),
			Name:  "Valid User",
			Email: "valid@example.com",
		}

		mockUC.On("Login", mock.Anything, mock.Anything).Return(&application.AuthResult{
			User:            mockUser,
			AccessToken:     "access_123",
			AccessExpiresIn: 900,
			RefreshToken:    "refresh_123",
		}, nil)

		w := httptest.NewRecorder()
		req, _ := http.NewRequest(http.MethodPost, "/login", bytes.NewBuffer(jsonBytes))
		req.Header.Set("Content-Type", "application/json")
		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		assert.Contains(t, w.Body.String(), "access_123")
	})
}

func TestAuthHandler_Logout(t *testing.T) {
	_, _, r := setupAuthHandlerTest()

	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodPost, "/logout", nil)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	// Refresh cookie must be expired/cleared
	assert.Contains(t, w.Header().Get("Set-Cookie"), "Max-Age=0")
}

func TestAuthHandler_Refresh(t *testing.T) {
	_, mockUC, r := setupAuthHandlerTest()

	t.Run("success_with_cookie", func(t *testing.T) {
		mockUC.On("Refresh", mock.Anything, "valid_refresh_token", mock.Anything, mock.Anything).Return(&application.AuthResult{
			User:            &domain.User{ID: uuid.New(), Name: "Refreshed User"},
			AccessToken:     "new_access_token",
			AccessExpiresIn: 900,
			RefreshToken:    "new_refresh_token",
		}, nil)

		w := httptest.NewRecorder()
		req, _ := http.NewRequest(http.MethodPost, "/refresh", nil)
		req.AddCookie(&http.Cookie{Name: "refresh_token", Value: "valid_refresh_token"})
		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		assert.Contains(t, w.Body.String(), "new_access_token")
	})

	t.Run("missing_cookie_returns_401", func(t *testing.T) {
		w := httptest.NewRecorder()
		req, _ := http.NewRequest(http.MethodPost, "/refresh", nil)
		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusUnauthorized, w.Code)
	})
}

func TestAuthHandler_ForgotPassword_And_Reset(t *testing.T) {
	_, mockUC, r := setupAuthHandlerTest()

	t.Run("forgot_password_success", func(t *testing.T) {
		mockUC.On("ForgotPassword", mock.Anything, "user@test.local").Return(nil)

		body, _ := json.Marshal(dto.ForgotPasswordRequest{Email: "user@test.local"})
		w := httptest.NewRecorder()
		req, _ := http.NewRequest(http.MethodPost, "/forgot-password", bytes.NewBuffer(body))
		req.Header.Set("Content-Type", "application/json")
		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
	})

	t.Run("reset_password_success", func(t *testing.T) {
		mockUC.On("ResetPassword", mock.Anything, mock.MatchedBy(func(in application.ResetPasswordInput) bool {
			return in.Token == "valid_token" && in.NewPassword == "securepassword123"
		})).Return(nil)

		body, _ := json.Marshal(dto.ResetPasswordRequest{Token: "valid_token", NewPassword: "securepassword123"})
		w := httptest.NewRecorder()
		req, _ := http.NewRequest(http.MethodPost, "/reset-password", bytes.NewBuffer(body))
		req.Header.Set("Content-Type", "application/json")
		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
	})
}

func TestAuthHandler_ProfileOperations(t *testing.T) {
	_, mockUC, r := setupAuthHandlerTest()
	targetID := uuid.MustParse("00000000-0000-0000-0000-000000000001")

	t.Run("get_me_success", func(t *testing.T) {
		mockUC.On("Me", mock.Anything, targetID).Return(&domain.User{
			ID:    targetID,
			Name:  "Profile User",
			Email: "test@example.com",
			Role:  domain.RoleAttendee,
		}, nil)

		w := httptest.NewRecorder()
		req, _ := http.NewRequest(http.MethodGet, "/me", nil)
		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		assert.Contains(t, w.Body.String(), "Profile User")
	})

	t.Run("update_me_success", func(t *testing.T) {
		newName := "Updated Name"
		mockUC.On("UpdateMe", mock.Anything, targetID, mock.Anything).Return(&domain.User{
			ID:    targetID,
			Name:  newName,
			Email: "test@example.com",
			Role:  domain.RoleAttendee,
		}, nil)

		body, _ := json.Marshal(dto.UpdateProfileRequest{Name: newName})
		w := httptest.NewRecorder()
		req, _ := http.NewRequest(http.MethodPut, "/me", bytes.NewBuffer(body))
		req.Header.Set("Content-Type", "application/json")
		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		assert.Contains(t, w.Body.String(), "Updated Name")
	})

	t.Run("change_password_success", func(t *testing.T) {
		mockUC.On("ChangePassword", mock.Anything, mock.MatchedBy(func(in application.ChangePasswordInput) bool {
			return in.UserID == targetID && in.CurrentPassword == "OldPassword123" && in.NewPassword == "NewSecurePassword123"
		})).Return(nil)

		body, _ := json.Marshal(dto.ChangePasswordRequest{
			CurrentPassword: "OldPassword123",
			NewPassword:     "NewSecurePassword123",
		})
		w := httptest.NewRecorder()
		req, _ := http.NewRequest(http.MethodPut, "/password", bytes.NewBuffer(body))
		req.Header.Set("Content-Type", "application/json")
		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
	})

	t.Run("delete_account_success", func(t *testing.T) {
		mockUC.On("DeleteAccount", mock.Anything, targetID).Return(nil)

		w := httptest.NewRecorder()
		req, _ := http.NewRequest(http.MethodDelete, "/me", nil)
		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusNoContent, w.Code)
	})
}

func TestAuthHandler_ErrorPaths(t *testing.T) {
	_, mockUC, r := setupAuthHandlerTest()

	t.Run("signup_usecase_error", func(t *testing.T) {
		mockUC.On("Signup", mock.Anything, mock.Anything).Return(nil, domain.NewConflict("user", "email already in use")).Once()
		reqBody := dto.SignupRequest{
			Name:     "Existing User",
			Email:    "exists@example.com",
			Password: "securepassword123",
			Role:     "attendee",
		}
		jsonBytes, _ := json.Marshal(reqBody)
		w := httptest.NewRecorder()
		req, _ := http.NewRequest(http.MethodPost, "/signup", bytes.NewBuffer(jsonBytes))
		req.Header.Set("Content-Type", "application/json")
		r.ServeHTTP(w, req)
		assert.Equal(t, http.StatusConflict, w.Code)
	})

	t.Run("login_invalid_json", func(t *testing.T) {
		w := httptest.NewRecorder()
		req, _ := http.NewRequest(http.MethodPost, "/login", bytes.NewBufferString("{bad-json"))
		r.ServeHTTP(w, req)
		assert.Equal(t, http.StatusBadRequest, w.Code)
	})

	t.Run("login_usecase_error", func(t *testing.T) {
		mockUC.On("Login", mock.Anything, mock.Anything).Return(nil, domain.NewUnauthorized("invalid email or password")).Once()
		reqBody := dto.LoginRequest{Email: "bob@test.local", Password: "wrongpassword"}
		jsonBytes, _ := json.Marshal(reqBody)
		w := httptest.NewRecorder()
		req, _ := http.NewRequest(http.MethodPost, "/login", bytes.NewBuffer(jsonBytes))
		req.Header.Set("Content-Type", "application/json")
		r.ServeHTTP(w, req)
		assert.Equal(t, http.StatusUnauthorized, w.Code)
	})

	t.Run("refresh_usecase_error", func(t *testing.T) {
		mockUC.On("Refresh", mock.Anything, "revoked-token", mock.Anything, mock.Anything).Return(nil, domain.NewUnauthorized("token revoked")).Once()
		w := httptest.NewRecorder()
		req, _ := http.NewRequest(http.MethodPost, "/refresh", nil)
		req.AddCookie(&http.Cookie{Name: "refresh_token", Value: "revoked-token"})
		r.ServeHTTP(w, req)
		assert.Equal(t, http.StatusUnauthorized, w.Code)
	})

	t.Run("forgot_password_invalid_json", func(t *testing.T) {
		w := httptest.NewRecorder()
		req, _ := http.NewRequest(http.MethodPost, "/forgot-password", bytes.NewBufferString("{bad"))
		r.ServeHTTP(w, req)
		assert.Equal(t, http.StatusBadRequest, w.Code)
	})

	t.Run("forgot_password_usecase_error", func(t *testing.T) {
		mockUC.On("ForgotPassword", mock.Anything, "err@test.local").Return(domain.ErrInternal).Once()
		body, _ := json.Marshal(dto.ForgotPasswordRequest{Email: "err@test.local"})
		w := httptest.NewRecorder()
		req, _ := http.NewRequest(http.MethodPost, "/forgot-password", bytes.NewBuffer(body))
		r.ServeHTTP(w, req)
		assert.Equal(t, http.StatusOK, w.Code)
	})

	t.Run("reset_password_invalid_json", func(t *testing.T) {
		w := httptest.NewRecorder()
		req, _ := http.NewRequest(http.MethodPost, "/reset-password", bytes.NewBufferString("{bad"))
		r.ServeHTTP(w, req)
		assert.Equal(t, http.StatusBadRequest, w.Code)
	})

	t.Run("reset_password_usecase_error", func(t *testing.T) {
		mockUC.On("ResetPassword", mock.Anything, mock.Anything).Return(domain.NewBadRequest("invalid token")).Once()
		body, _ := json.Marshal(dto.ResetPasswordRequest{Token: "bad-token", NewPassword: "newsecurepassword123"})
		w := httptest.NewRecorder()
		req, _ := http.NewRequest(http.MethodPost, "/reset-password", bytes.NewBuffer(body))
		r.ServeHTTP(w, req)
		assert.Equal(t, http.StatusBadRequest, w.Code)
	})

	t.Run("unauthenticated_profile_endpoints", func(t *testing.T) {
		h := handler.NewAuthHandler(mockUC, "localhost", false)
		rUnauth := gin.New()
		rUnauth.GET("/me", h.Me)
		rUnauth.PUT("/me", h.UpdateMe)
		rUnauth.PUT("/password", h.ChangePassword)
		rUnauth.DELETE("/me", h.DeleteAccount)

		for _, methodPath := range []struct {
			m string
			p string
		}{
			{http.MethodGet, "/me"},
			{http.MethodPut, "/me"},
			{http.MethodPut, "/password"},
			{http.MethodDelete, "/me"},
		} {
			w := httptest.NewRecorder()
			req, _ := http.NewRequest(methodPath.m, methodPath.p, bytes.NewBufferString("{}"))
			rUnauth.ServeHTTP(w, req)
			assert.Equal(t, http.StatusUnauthorized, w.Code, "Expected 401 for %s %s", methodPath.m, methodPath.p)
		}
	})

	t.Run("profile_endpoints_invalid_json_and_errors", func(t *testing.T) {
		targetID := uuid.MustParse("00000000-0000-0000-0000-000000000001")

		// Me usecase error
		mockUC.On("Me", mock.Anything, targetID).Return(nil, domain.NewNotFound("user", targetID)).Once()
		wMeErr := httptest.NewRecorder()
		reqMeErr, _ := http.NewRequest(http.MethodGet, "/me", nil)
		r.ServeHTTP(wMeErr, reqMeErr)
		assert.Equal(t, http.StatusNotFound, wMeErr.Code)

		// UpdateMe invalid json
		wUpdateBad := httptest.NewRecorder()
		reqUpdateBad, _ := http.NewRequest(http.MethodPut, "/me", bytes.NewBufferString("{bad"))
		r.ServeHTTP(wUpdateBad, reqUpdateBad)
		assert.Equal(t, http.StatusBadRequest, wUpdateBad.Code)

		// UpdateMe usecase error
		mockUC.On("UpdateMe", mock.Anything, targetID, mock.Anything).Return(nil, domain.ErrInternal).Once()
		bodyUpd, _ := json.Marshal(dto.UpdateProfileRequest{Name: "New Name"})
		wUpdErr := httptest.NewRecorder()
		reqUpdErr, _ := http.NewRequest(http.MethodPut, "/me", bytes.NewBuffer(bodyUpd))
		r.ServeHTTP(wUpdErr, reqUpdErr)
		assert.Equal(t, http.StatusInternalServerError, wUpdErr.Code)

		// ChangePassword invalid json
		wPassBad := httptest.NewRecorder()
		reqPassBad, _ := http.NewRequest(http.MethodPut, "/password", bytes.NewBufferString("{bad"))
		r.ServeHTTP(wPassBad, reqPassBad)
		assert.Equal(t, http.StatusBadRequest, wPassBad.Code)

		// ChangePassword usecase error
		mockUC.On("ChangePassword", mock.Anything, mock.Anything).Return(domain.NewUnauthorized("incorrect current password")).Once()
		bodyPass, _ := json.Marshal(dto.ChangePasswordRequest{CurrentPassword: "Wrong", NewPassword: "NewSecurePassword123"})
		wPassErr := httptest.NewRecorder()
		reqPassErr, _ := http.NewRequest(http.MethodPut, "/password", bytes.NewBuffer(bodyPass))
		r.ServeHTTP(wPassErr, reqPassErr)
		assert.Equal(t, http.StatusUnauthorized, wPassErr.Code)

		// DeleteAccount usecase error
		mockUC.On("DeleteAccount", mock.Anything, targetID).Return(domain.ErrInternal).Once()
		wDelErr := httptest.NewRecorder()
		reqDelErr, _ := http.NewRequest(http.MethodDelete, "/me", nil)
		r.ServeHTTP(wDelErr, reqDelErr)
		assert.Equal(t, http.StatusInternalServerError, wDelErr.Code)
	})
}
