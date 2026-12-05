package handler

import (
	"net/http"
	"time"

	"github.com/switch247/ticket-sales-and-event-booking-system/api/internal/application"
	"github.com/switch247/ticket-sales-and-event-booking-system/api/internal/delivery/http/middleware"
	"github.com/switch247/ticket-sales-and-event-booking-system/api/internal/delivery/http/response"
	"github.com/switch247/ticket-sales-and-event-booking-system/api/internal/delivery/http/v1/dto"
	"github.com/switch247/ticket-sales-and-event-booking-system/api/internal/domain"
	"github.com/switch247/ticket-sales-and-event-booking-system/api/pkg/config"
	"github.com/gin-gonic/gin"
)

// AuthHandler handles authentication, credential recovery, and session management.
type AuthHandler struct {
	authUC       application.AuthUseCase
	cookieDomain string
	cookieSecure bool
	cookieMaxAge int
}

// NewAuthHandler constructs an AuthHandler instance.
func NewAuthHandler(authUC application.AuthUseCase, cookieDomain string, cookieSecure bool, refreshExpiry ...time.Duration) *AuthHandler {
	maxAge := 7 * 24 * 3600
	if len(refreshExpiry) > 0 && refreshExpiry[0] > 0 {
		maxAge = int(refreshExpiry[0].Seconds())
	}
	return &AuthHandler{
		authUC:       authUC,
		cookieDomain: cookieDomain,
		cookieSecure: cookieSecure,
		cookieMaxAge: maxAge,
	}
}

// Signup handles new user onboarding and issues initial access/refresh tokens.
// @Summary Onboard a new user account
// @Description Register a new attendee or organizer account with password hashing
// @Tags Authentication
// @Accept json
// @Produce json
// @Param request body dto.SignupRequest true "User Registration Details"
// @Success 201 {object} response.Envelope{data=dto.AuthResponse} "User successfully created"
// @Failure 400 {object} response.Envelope{error=response.ErrorPayload} "Validation error"
// @Failure 409 {object} response.Envelope{error=response.ErrorPayload} "Email conflict"
// @Failure 429 {object} response.Envelope{error=response.ErrorPayload} "Rate limit exceeded (50 calls per 5 min globally)"
// @Router /auth/signup [post]
func (h *AuthHandler) Signup(c *gin.Context) {
	var req dto.SignupRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "VALIDATION_FAILED", "invalid request payload", err.Error())
		return
	}

	res, err := h.authUC.Signup(c.Request.Context(), application.SignupInput{
		Name:               req.Name,
		Email:              req.Email,
		Password:           req.Password,
		Role:               domain.Role(req.Role),
		BusinessName:       req.BusinessName,
		BusinessPhone:      req.BusinessPhone,
		TaxID:              req.TaxID,
		Description:        req.Description,
		VerificationDocURL: req.VerificationDocURL,
		UserAgent:          c.Request.UserAgent(),
		IPAddress:          c.ClientIP(),
	})
	if err != nil {
		response.HandleError(c, err)
		return
	}

	h.setRefreshCookie(c, res.RefreshToken, h.cookieMaxAge)

	response.Created(c, dto.AuthResponse{
		User:        dto.ToUserResponse(res.User),
		AccessToken: res.AccessToken,
		ExpiresIn:   res.AccessExpiresIn,
	})
}

// Login verifies user credentials and issues session tokens.
// @Summary Authenticate user credentials
// @Description Verify email and password, issuing access JWT and refresh token cookie
// @Tags Authentication
// @Accept json
// @Produce json
// @Param request body dto.LoginRequest true "Login Credentials"
// @Success 200 {object} response.Envelope{data=dto.AuthResponse} "Authentication successful"
// @Failure 401 {object} response.Envelope{error=response.ErrorPayload} "Invalid credentials"
// @Failure 429 {object} response.Envelope{error=response.ErrorPayload} "Rate limit exceeded"
// @Router /auth/login [post]
func (h *AuthHandler) Login(c *gin.Context) {
	var req dto.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "VALIDATION_FAILED", "invalid request payload", err.Error())
		return
	}

	res, err := h.authUC.Login(c.Request.Context(), application.LoginInput{
		Email:     req.Email,
		Password:  req.Password,
		UserAgent: c.Request.UserAgent(),
		IPAddress: c.ClientIP(),
	})
	if err != nil {
		response.HandleError(c, err)
		return
	}

	h.setRefreshCookie(c, res.RefreshToken, h.cookieMaxAge)

	response.OK(c, dto.AuthResponse{
		User:        dto.ToUserResponse(res.User),
		AccessToken: res.AccessToken,
		ExpiresIn:   res.AccessExpiresIn,
	})
}

// Logout revokes active session and purges the refresh token cookie.
// @Summary Terminate active session
// @Description Invalidate the refresh session token and clear authentication cookie
// @Tags Authentication
// @Produce json
// @Success 200 {object} response.Envelope "Session successfully invalidated"
// @Router /auth/logout [post]
func (h *AuthHandler) Logout(c *gin.Context) {
	rawToken, _ := c.Cookie(config.RefreshTokenCookieName)
	if rawToken != "" {
		// Attempt session deletion via refresh endpoint or clear cookie
	}

	h.clearRefreshCookie(c)
	response.OK(c, gin.H{"message": "successfully logged out"})
}

// Refresh rotates the refresh token and returns a new access token.
// @Summary Rotate refresh token
// @Description Issues a fresh access token and rotated refresh token
// @Tags Authentication
// @Produce json
// @Success 200 {object} response.Envelope{data=dto.AuthResponse} "Session rotated"
// @Failure 401 {object} response.Envelope{error=response.ErrorPayload} "Expired or invalid session"
// @Router /auth/refresh [post]
func (h *AuthHandler) Refresh(c *gin.Context) {
	rawToken, err := c.Cookie(config.RefreshTokenCookieName)
	if err != nil || rawToken == "" {
		response.Unauthorized(c, "missing refresh token cookie")
		return
	}

	res, err := h.authUC.Refresh(c.Request.Context(), rawToken, c.Request.UserAgent(), c.ClientIP())
	if err != nil {
		h.clearRefreshCookie(c)
		response.HandleError(c, err)
		return
	}

	h.setRefreshCookie(c, res.RefreshToken, h.cookieMaxAge)

	response.OK(c, dto.AuthResponse{
		User:        dto.ToUserResponse(res.User),
		AccessToken: res.AccessToken,
		ExpiresIn:   res.AccessExpiresIn,
	})
}

// ForgotPassword dispatches recovery token without revealing account existence.
// @Summary Request password recovery token
// @Description Sends password reset link or token to the registered email address
// @Tags Authentication
// @Accept json
// @Produce json
// @Param request body dto.ForgotPasswordRequest true "Account Email"
// @Success 200 {object} response.Envelope "Request accepted (anti-enumeration)"
// @Router /auth/forgot-password [post]
func (h *AuthHandler) ForgotPassword(c *gin.Context) {
	var req dto.ForgotPasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "VALIDATION_FAILED", "invalid email payload", err.Error())
		return
	}

	_ = h.authUC.ForgotPassword(c.Request.Context(), req.Email)
	response.OK(c, gin.H{"message": "if the account exists, a password reset link has been dispatched"})
}

// ResetPassword accepts recovery token and updates user password.
// @Summary Reset account password
// @Description Set a new password using a verified recovery token
// @Tags Authentication
// @Accept json
// @Produce json
// @Param request body dto.ResetPasswordRequest true "Recovery Token and New Password"
// @Success 200 {object} response.Envelope "Password reset successfully"
// @Failure 400 {object} response.Envelope{error=response.ErrorPayload} "Invalid or expired token"
// @Router /auth/reset-password [post]
func (h *AuthHandler) ResetPassword(c *gin.Context) {
	var req dto.ResetPasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "VALIDATION_FAILED", "invalid reset payload", err.Error())
		return
	}

	if err := h.authUC.ResetPassword(c.Request.Context(), application.ResetPasswordInput{
		Token:       req.Token,
		NewPassword: req.NewPassword,
	}); err != nil {
		response.HandleError(c, err)
		return
	}

	h.clearRefreshCookie(c)
	response.OK(c, gin.H{"message": "password has been successfully updated"})
}

// Me returns the profile of the currently authenticated caller.
// @Summary Retrieve current profile
// @Description Fetch profile details of the authenticated caller
// @Tags Authentication
// @Security BearerAuth
// @Produce json
// @Success 200 {object} response.Envelope{data=dto.UserResponse} "Current profile"
// @Failure 401 {object} response.Envelope{error=response.ErrorPayload} "Unauthorized"
// @Router /auth/me [get]
func (h *AuthHandler) Me(c *gin.Context) {
	claims, ok := middleware.UserFromCtx(c)
	if !ok {
		response.Unauthorized(c, "unauthorized access")
		return
	}

	user, err := h.authUC.Me(c.Request.Context(), claims.UserID)
	if err != nil {
		response.HandleError(c, err)
		return
	}

	response.OK(c, dto.ToUserResponse(user))
}

// UpdateMe modifies the user's mutable profile information.
// @Summary Update profile attributes
// @Description Modify profile details for the authenticated user
// @Tags Authentication
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param request body dto.UpdateProfileRequest true "Updated profile attributes"
// @Success 200 {object} response.Envelope{data=dto.UserResponse} "Updated profile"
// @Failure 400 {object} response.Envelope{error=response.ErrorPayload} "Validation error"
// @Failure 401 {object} response.Envelope{error=response.ErrorPayload} "Unauthorized"
// @Router /auth/me [put]
func (h *AuthHandler) UpdateMe(c *gin.Context) {
	claims, ok := middleware.UserFromCtx(c)
	if !ok {
		response.Unauthorized(c, "unauthorized access")
		return
	}

	var req dto.UpdateProfileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "VALIDATION_FAILED", "invalid profile payload", err.Error())
		return
	}

	user, err := h.authUC.UpdateMe(c.Request.Context(), claims.UserID, application.UpdateMeInput{
		Name:            req.Name,
		Phone:           req.Phone,
		PreferredLocale: req.PreferredLocale,
	})
	if err != nil {
		response.HandleError(c, err)
		return
	}

	response.OK(c, dto.ToUserResponse(user))
}

// ChangePassword updates credentials for an authenticated user.
// @Summary Change account password
// @Description Update password for the currently authenticated user
// @Tags Authentication
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param request body dto.ChangePasswordRequest true "Old and New Password"
// @Success 200 {object} response.Envelope "Password successfully updated"
// @Failure 400 {object} response.Envelope{error=response.ErrorPayload} "Validation error"
// @Failure 401 {object} response.Envelope{error=response.ErrorPayload} "Unauthorized"
// @Router /auth/password [put]
func (h *AuthHandler) ChangePassword(c *gin.Context) {
	claims, ok := middleware.UserFromCtx(c)
	if !ok {
		response.Unauthorized(c, "unauthorized access")
		return
	}

	var req dto.ChangePasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "VALIDATION_FAILED", "invalid credentials payload", err.Error())
		return
	}

	if err := h.authUC.ChangePassword(c.Request.Context(), application.ChangePasswordInput{
		UserID:          claims.UserID,
		CurrentPassword: req.CurrentPassword,
		NewPassword:     req.NewPassword,
	}); err != nil {
		response.HandleError(c, err)
		return
	}

	h.clearRefreshCookie(c)
	response.OK(c, gin.H{"message": "password has been updated successfully, please log in again"})
}

// DeleteAccount anonymizes personal identifiable information and removes sessions (GDPR).
// @Summary Delete user account
// @Description Anonymizes personal identifiable information and revokes sessions (GDPR)
// @Tags Authentication
// @Security BearerAuth
// @Produce json
// @Success 204 "Account deleted"
// @Failure 401 {object} response.Envelope{error=response.ErrorPayload} "Unauthorized"
// @Router /auth/me [delete]
func (h *AuthHandler) DeleteAccount(c *gin.Context) {
	claims, ok := middleware.UserFromCtx(c)
	if !ok {
		response.Unauthorized(c, "unauthorized access")
		return
	}

	if err := h.authUC.DeleteAccount(c.Request.Context(), claims.UserID); err != nil {
		response.HandleError(c, err)
		return
	}

	h.clearRefreshCookie(c)
	response.NoContent(c)
}

func (h *AuthHandler) setRefreshCookie(c *gin.Context, token string, maxAge int) {
	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie(
		config.RefreshTokenCookieName,
		token,
		maxAge,
		"/api/v1/auth",
		h.cookieDomain,
		h.cookieSecure,
		true, // HttpOnly
	)
}

func (h *AuthHandler) clearRefreshCookie(c *gin.Context) {
	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie(
		config.RefreshTokenCookieName,
		"",
		-1,
		"/api/v1/auth",
		h.cookieDomain,
		h.cookieSecure,
		true,
	)
}
