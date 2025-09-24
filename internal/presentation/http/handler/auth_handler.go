package handler

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"

	"github.com/golang-devlab-boilerplate/internal/application/dto/request"
	"github.com/golang-devlab-boilerplate/internal/application/usecase/auth"
	"github.com/golang-devlab-boilerplate/internal/application/usecase/user"
	"github.com/golang-devlab-boilerplate/internal/domain/errors"
	pkgerrors "github.com/golang-devlab-boilerplate/pkg/errors"
	"github.com/golang-devlab-boilerplate/pkg/logger"
	"github.com/golang-devlab-boilerplate/pkg/metrics"
	"github.com/golang-devlab-boilerplate/pkg/utils"
)

// AuthHandler handles authentication-related HTTP requests
type AuthHandler struct {
	loginUseCase          *auth.LoginUseCase
	logoutUseCase         *auth.LogoutUseCase
	registerUseCase       *auth.RegisterUseCase
	refreshTokenUseCase   *auth.RefreshTokenUseCase
	verifyEmailUseCase    *auth.VerifyEmailUseCase
	forgotPasswordUseCase *auth.ForgotPasswordUseCase
	resetPasswordUseCase  *auth.ResetPasswordUseCase
	changePasswordUseCase *user.ChangePasswordUseCase
	validator             *validator.Validate
	logger                logger.Logger
	metrics               metrics.Metrics
	requestTimeout        time.Duration
	maxRequestSize        int64
}

// NewAuthHandler creates a new AuthHandler instance
func NewAuthHandler(
	loginUseCase *auth.LoginUseCase,
	logoutUseCase *auth.LogoutUseCase,
	registerUseCase *auth.RegisterUseCase,
	refreshTokenUseCase *auth.RefreshTokenUseCase,
	verifyEmailUseCase *auth.VerifyEmailUseCase,
	forgotPasswordUseCase *auth.ForgotPasswordUseCase,
	resetPasswordUseCase *auth.ResetPasswordUseCase,
	changePasswordUseCase *user.ChangePasswordUseCase,
	validator *validator.Validate,
	logger logger.Logger,
	metrics metrics.Metrics,
) *AuthHandler {
	return &AuthHandler{
		loginUseCase:          loginUseCase,
		logoutUseCase:         logoutUseCase,
		registerUseCase:       registerUseCase,
		refreshTokenUseCase:   refreshTokenUseCase,
		verifyEmailUseCase:    verifyEmailUseCase,
		forgotPasswordUseCase: forgotPasswordUseCase,
		resetPasswordUseCase:  resetPasswordUseCase,
		changePasswordUseCase: changePasswordUseCase,
		validator:             validator,
		logger:                logger,
		metrics:               metrics,
		requestTimeout:        30 * time.Second,
		maxRequestSize:        1024 * 1024, // 1MB
	}
}

// Login handles user login requests
// @Summary User login
// @Description Authenticate user with credentials and return JWT tokens
// @Tags Authentication
// @Accept json
// @Produce json
// @Param request body request.LoginRequest true "Login credentials"
// @Success 200 {object} utils.APIResponse "Successful login"
// @Failure 400 {object} utils.APIResponse "Invalid request"
// @Failure 401 {object} utils.APIResponse "Invalid credentials"
// @Failure 423 {object} utils.APIResponse "Account locked"
// @Failure 429 {object} utils.APIResponse "Too many requests"
// @Failure 500 {object} utils.APIResponse "Internal server error"
// @Router /api/v1/auth/login [post]
func (h *AuthHandler) Login(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), h.requestTimeout)
	defer cancel()

	// Start request timing
	start := time.Now()
	defer func() {
		h.metrics.RecordHTTPRequest(c.Request.Method, c.Request.URL.Path, "200", time.Since(start), 0, 0)
	}()

	// Extract request ID for tracing
	requestID := utils.GetRequestID(c)
	logFields := logger.Fields{
		"request_id": requestID,
		"endpoint":   "POST /auth/login",
		"ip_address": c.ClientIP(),
		"user_agent": c.GetHeader("User-Agent"),
	}

	h.logger.Info("Processing login request", logFields)

	// Parse and validate request
	var req request.LoginRequest
	if err := h.parseAndValidateRequest(c, &req); err != nil {
		h.logger.Error("Invalid login request", logger.Fields{
			"error":      err.Error(),
			"request_id": requestID,
		})
		h.respondWithError(c, http.StatusBadRequest, "INVALID_REQUEST", "Invalid request format", err)
		return
	}

	// Enrich request with metadata
	req.IPAddress = c.ClientIP()
	req.UserAgent = c.GetHeader("User-Agent")

	// Execute login use case
	response, err := h.loginUseCase.Execute(ctx, &req)
	if err != nil {
		h.handleAuthError(c, err, "login", logFields)
		return
	}

	// Log successful login
	h.logger.Info("Login successful", logger.Fields{
		"request_id": requestID,
		"user_id":    response.User.ID.String(),
		"username":   response.User.Username,
		"session_id": response.Session.ID.String(),
	})

	h.respondWithSuccess(c, http.StatusOK, response)
}

// Register handles user registration requests
// @Summary User registration
// @Description Register a new user account
// @Tags Authentication
// @Accept json
// @Produce json
// @Param request body request.RegisterRequest true "Registration data"
// @Success 201 {object} utils.APIResponse "Successful registration"
// @Failure 400 {object} utils.APIResponse "Invalid request"
// @Failure 409 {object} utils.APIResponse "User already exists"
// @Failure 429 {object} utils.APIResponse "Too many requests"
// @Failure 500 {object} utils.APIResponse "Internal server error"
// @Router /api/v1/auth/register [post]
func (h *AuthHandler) Register(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), h.requestTimeout)
	defer cancel()

	start := time.Now()
	defer func() {
		h.metrics.RecordHTTPRequest(c.Request.Method, c.Request.URL.Path, "201", time.Since(start), 0, 0)
	}()

	requestID := utils.GetRequestID(c)
	logFields := logger.Fields{
		"request_id": requestID,
		"endpoint":   "POST /auth/register",
		"ip_address": c.ClientIP(),
	}

	h.logger.Info("Processing registration request", logFields)

	// Parse and validate request
	var req request.RegisterRequest
	if err := h.parseAndValidateRequest(c, &req); err != nil {
		h.logger.Error("Invalid registration request", logger.Fields{
			"error":      err.Error(),
			"request_id": requestID,
		})

		h.respondWithError(c, http.StatusBadRequest, "INVALID_REQUEST", "Invalid request format", err)
		return
	}

	// Enrich request with metadata
	req.IPAddress = c.ClientIP()
	req.UserAgent = c.GetHeader("User-Agent")

	// Execute registration use case
	response, err := h.registerUseCase.Execute(ctx, &req)
	if err != nil {
		h.handleAuthError(c, err, "register", logFields)
		return
	}

	// Log successful registration
	h.logger.Info("Registration successful", logger.Fields{
		"request_id": requestID,
		"user_id":    response.User.ID.String(),
		"username":   response.User.Username,
		"email":      response.User.Email,
	})

	h.respondWithSuccess(c, http.StatusCreated, response)
}

// RefreshToken handles token refresh requests
// @Summary Refresh access token
// @Description Refresh access token using refresh token
// @Tags Authentication
// @Accept json
// @Produce json
// @Param request body request.RefreshTokenRequest true "Refresh token data"
// @Success 200 {object} utils.APIResponse "New access token"
// @Failure 400 {object} utils.APIResponse "Invalid request"
// @Failure 401 {object} utils.APIResponse "Invalid refresh token"
// @Failure 500 {object} utils.APIResponse "Internal server error"
// @Router /api/v1/auth/refresh [post]
func (h *AuthHandler) RefreshToken(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), h.requestTimeout)
	defer cancel()

	start := time.Now()
	defer func() {
		h.metrics.RecordHTTPRequest(c.Request.Method, c.Request.URL.Path, "200", time.Since(start), 0, 0)
	}()

	requestID := utils.GetRequestID(c)
	logFields := logger.Fields{
		"request_id": requestID,
		"endpoint":   "POST /auth/refresh",
		"ip_address": c.ClientIP(),
	}

	h.logger.Info("Processing token refresh request", logFields)

	// Parse and validate request
	var req request.RefreshTokenRequest
	if err := h.parseAndValidateRequest(c, &req); err != nil {
		h.logger.Error("Invalid refresh token request", logger.Fields{
			"error":      err.Error(),
			"request_id": requestID,
		})

		h.respondWithError(c, http.StatusBadRequest, "INVALID_REQUEST", "Invalid request format", err)
		return
	}

	// Enrich request with metadata
	req.IPAddress = c.ClientIP()
	req.UserAgent = c.GetHeader("User-Agent")

	// Execute refresh token use case
	response, err := h.refreshTokenUseCase.Execute(ctx, &req)
	if err != nil {
		h.handleAuthError(c, err, "refresh", logFields)
		return
	}

	// Log successful token refresh
	h.logger.Info("Token refresh successful", logger.Fields{
		"request_id": requestID,
		"user_id":    response.User.ID.String(),
	})

	h.respondWithSuccess(c, http.StatusOK, response)
}

// Logout handles user logout requests
// @Summary User logout
// @Description Logout user and invalidate tokens
// @Tags Authentication
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body request.LogoutRequest true "Logout data"
// @Success 204 {object} utils.APIResponse "Successful logout"
// @Failure 400 {object} utils.APIResponse "Invalid request"
// @Failure 401 {object} utils.APIResponse "Unauthorized"
// @Failure 500 {object} utils.APIResponse "Internal server error"
// @Router /api/v1/auth/logout [post]
func (h *AuthHandler) Logout(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), h.requestTimeout)
	defer cancel()

	start := time.Now()
	defer func() {
		h.metrics.RecordHTTPRequest(c.Request.Method, c.Request.URL.Path, "200", time.Since(start), 0, 0)
	}()

	requestID := utils.GetRequestID(c)
	userID := utils.GetUserID(c)
	logFields := logger.Fields{
		"request_id": requestID,
		"endpoint":   "POST /auth/logout",
		"user_id":    userID.String(),
		"ip_address": c.ClientIP(),
	}

	h.logger.Info("Processing logout request", logFields)

	// Parse and validate request
	var req request.LogoutRequest
	if err := h.parseAndValidateRequest(c, &req); err != nil {
		h.logger.Error("Invalid logout request", logger.Fields{
			"error":      err.Error(),
			"request_id": requestID,
			"user_id":    userID.String(),
		})
		h.respondWithError(c, http.StatusBadRequest, "INVALID_REQUEST", "Invalid request format", err)
		return
	}

	// Execute logout use case
	response, err := h.logoutUseCase.Execute(ctx, &req)
	if err != nil {
		h.handleAuthError(c, err, "logout", logFields)
		return
	}

	// Log successful logout
	h.logger.Info("Logout successful", logger.Fields{
		"request_id":         requestID,
		"user_id":            userID.String(),
		"logged_out_devices": response.LoggedOutDevices,
	})

	h.respondWithSuccess(c, http.StatusOK, response)
}

// VerifyEmail handles email verification requests
// @Summary Verify email address
// @Description Verify user email address using verification token
// @Tags Authentication
// @Accept json
// @Produce json
// @Param token query string true "Verification token"
// @Success 200 {object} utils.APIResponse "Email verified successfully"
// @Failure 400 {object} utils.APIResponse "Invalid request"
// @Failure 401 {object} utils.APIResponse "Invalid or expired token"
// @Failure 500 {object} utils.APIResponse "Internal server error"
// @Router /api/v1/auth/verify-email [get]
func (h *AuthHandler) VerifyEmail(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), h.requestTimeout)
	defer cancel()

	start := time.Now()
	defer func() {
		h.metrics.RecordHTTPRequest(c.Request.Method, c.Request.URL.Path, "200", time.Since(start), 0, 0)
	}()

	requestID := utils.GetRequestID(c)
	token := c.Query("token")
	logFields := logger.Fields{
		"request_id": requestID,
		"endpoint":   "GET /auth/verify-email",
		"ip_address": c.ClientIP(),
	}

	h.logger.Info("Processing email verification request", logFields)

	// Validate token parameter
	if token == "" {
		h.logger.Error("Missing verification token", logFields)
		h.respondWithError(c, http.StatusBadRequest, "MISSING_TOKEN", "Verification token is required", nil)
		return
	}

	// Create request object
	req := &request.VerifyEmailRequest{
		Token: token,
	}

	// Execute email verification use case
	response, err := h.verifyEmailUseCase.Execute(ctx, req)
	if err != nil {
		h.handleAuthError(c, err, "verify_email", logFields)
		return
	}

	// Log successful email verification
	h.logger.Info("Email verification successful", logger.Fields{
		"request_id": requestID,
		"user_id":    response.User.ID.String(),
		"email":      response.User.Email,
	})

	h.respondWithSuccess(c, http.StatusOK, response)
}

// ForgotPassword handles password reset requests
// @Summary Request password reset
// @Description Send password reset email to user
// @Tags Authentication
// @Accept json
// @Produce json
// @Param request body request.ForgotPasswordRequest true "Email for password reset"
// @Success 200 {object} utils.APIResponse "Password reset email sent"
// @Failure 400 {object} utils.APIResponse "Invalid request"
// @Failure 404 {object} utils.APIResponse "User not found"
// @Failure 429 {object} utils.APIResponse "Too many requests"
// @Failure 500 {object} utils.APIResponse "Internal server error"
// @Router /api/v1/auth/forgot-password [post]
func (h *AuthHandler) ForgotPassword(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), h.requestTimeout)
	defer cancel()

	start := time.Now()
	defer func() {
		h.metrics.RecordHTTPRequest(c.Request.Method, c.Request.URL.Path, "200", time.Since(start), 0, 0)
	}()

	requestID := utils.GetRequestID(c)
	logFields := logger.Fields{
		"request_id": requestID,
		"endpoint":   "POST /auth/forgot-password",
		"ip_address": c.ClientIP(),
	}

	h.logger.Info("Processing forgot password request", logFields)

	// Parse and validate request
	var req request.ForgotPasswordRequest
	if err := h.parseAndValidateRequest(c, &req); err != nil {
		h.logger.Error("Invalid forgot password request", logger.Fields{
			"error":      err.Error(),
			"request_id": requestID,
		})
		h.respondWithError(c, http.StatusBadRequest, "INVALID_REQUEST", "Invalid request format", err)
		return
	}

	// Enrich request with metadata
	req.IPAddress = c.ClientIP()
	req.UserAgent = c.GetHeader("User-Agent")

	// Execute forgot password use case
	response, err := h.forgotPasswordUseCase.Execute(ctx, &req)
	if err != nil {
		h.handleAuthError(c, err, "forgot_password", logFields)
		return
	}

	// Log successful password reset request
	h.logger.Info("Password reset request processed", logger.Fields{
		"request_id": requestID,
		"email":      req.Email,
	})

	h.respondWithSuccess(c, http.StatusOK, response)
}

// ResetPassword handles password reset completion
// @Summary Complete password reset
// @Description Reset password using reset token
// @Tags Authentication
// @Accept json
// @Produce json
// @Param request body request.ResetPasswordRequest true "Password reset data"
// @Success 200 {object} utils.APIResponse "Password reset successful"
// @Failure 400 {object} utils.APIResponse "Invalid request"
// @Failure 401 {object} utils.APIResponse "Invalid or expired token"
// @Failure 500 {object} utils.APIResponse "Internal server error"
// @Router /api/v1/auth/reset-password [post]
func (h *AuthHandler) ResetPassword(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), h.requestTimeout)
	defer cancel()

	start := time.Now()
	defer func() {
		h.metrics.RecordHTTPRequest(c.Request.Method, c.Request.URL.Path, "200", time.Since(start), 0, 0)
	}()

	requestID := utils.GetRequestID(c)
	logFields := logger.Fields{
		"request_id": requestID,
		"endpoint":   "POST /auth/reset-password",
		"ip_address": c.ClientIP(),
	}

	h.logger.Info("Processing password reset request", logFields)

	// Parse and validate request
	var req request.ResetPasswordRequest
	if err := h.parseAndValidateRequest(c, &req); err != nil {
		h.logger.Error("Invalid reset password request", logger.Fields{
			"error":      err.Error(),
			"request_id": requestID,
		})
		h.respondWithError(c, http.StatusBadRequest, "INVALID_REQUEST", "Invalid request format", err)
		return
	}

	// Enrich request with metadata
	req.IPAddress = c.ClientIP()
	req.UserAgent = c.GetHeader("User-Agent")

	// Execute reset password use case
	response, err := h.resetPasswordUseCase.Execute(ctx, &req)
	if err != nil {
		h.handleAuthError(c, err, "reset_password", logFields)
		return
	}

	// Log successful password reset
	h.logger.Info("Password reset successful", logger.Fields{
		"request_id": requestID,
		"user_id":    response.User.ID.String(),
	})

	h.respondWithSuccess(c, http.StatusOK, response)
}

// ChangePassword handles password change requests
// @Summary Change user password
// @Description Change user password with current password verification
// @Tags Authentication
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body request.ChangePasswordRequest true "Password change data"
// @Success 200 {object} utils.APIResponse "Password changed successfully"
// @Failure 400 {object} utils.APIResponse "Invalid request"
// @Failure 401 {object} utils.APIResponse "Unauthorized"
// @Failure 403 {object} utils.APIResponse "Current password incorrect"
// @Failure 500 {object} utils.APIResponse "Internal server error"
// @Router /api/v1/auth/change-password [post]
func (h *AuthHandler) ChangePassword(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), h.requestTimeout)
	defer cancel()

	start := time.Now()
	defer func() {
		h.metrics.RecordHTTPRequest(c.Request.Method, c.Request.URL.Path, "200", time.Since(start), 0, 0)
	}()

	requestID := utils.GetRequestID(c)
	userID := utils.GetUserID(c)
	logFields := logger.Fields{
		"request_id": requestID,
		"endpoint":   "POST /auth/change-password",
		"user_id":    userID.String(),
		"ip_address": c.ClientIP(),
	}

	h.logger.Info("Processing password change request", logFields)

	// Parse and validate request
	var req request.ChangePasswordRequest
	if err := h.parseAndValidateRequest(c, &req); err != nil {
		h.logger.Error("Invalid change password request", logger.Fields{
			"error":      err.Error(),
			"request_id": requestID,
			"user_id":    userID.String(),
		})
		h.respondWithError(c, http.StatusBadRequest, "INVALID_REQUEST", "Invalid request format", err)
		return
	}

	// Create user change password request
	userReq := &request.UserChangePasswordRequest{
		UserID:                 userID,
		CurrentPassword:        req.CurrentPassword,
		NewPassword:            req.NewPassword,
		NewPasswordConfirm:     req.NewPasswordConfirm,
		ForceChangeOnNextLogin: false,
		InvalidateAllSessions:  false,
		SendNotification:       true,
		AdminOverride:          false,
		ChangedBy:              userID,
	}

	// Execute change password use case
	response, err := h.changePasswordUseCase.ChangePassword(ctx, userReq)
	if err != nil {
		h.handleAuthError(c, err, "change_password", logFields)
		return
	}

	// Log successful password change
	h.logger.Info("Password change successful", logger.Fields{
		"request_id": requestID,
		"user_id":    userID.String(),
	})

	h.respondWithSuccess(c, http.StatusOK, response)
}

// parseAndValidateRequest parses JSON request and validates it
func (h *AuthHandler) parseAndValidateRequest(c *gin.Context, req interface{}) error {
	// Check content type
	contentType := c.GetHeader("Content-Type")
	if !strings.Contains(contentType, "application/json") {
		return errors.NewValidationError("INVALID_CONTENT_TYPE", fmt.Sprintf("invalid content type: %s", contentType))
	}

	// Check request size
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, h.maxRequestSize)

	// Parse JSON
	if err := c.ShouldBindJSON(req); err != nil {
		return errors.NewValidationError("INVALID_JSON", "failed to parse JSON").WithCause(err)
	}

	// Validate request
	if err := h.validator.Struct(req); err != nil {
		return errors.NewValidationError("VALIDATION_FAILED", "validation failed").WithCause(err)
	}

	return nil
}

// handleAuthError handles authentication-related errors
func (h *AuthHandler) handleAuthError(c *gin.Context, err error, operation string, logFields logger.Fields) {
	logFields["error"] = err.Error()
	logFields["operation"] = operation

	// Handle pkg/errors.Error first
	if pkgErr, ok := err.(*pkgerrors.Error); ok {
		h.handlePkgError(c, pkgErr, logFields)
		return
	}

	switch e := err.(type) {
	case *errors.DomainError:
		if e.Category == errors.CategoryValidation {
			h.logger.Warn("Validation error", logFields)
			h.respondWithError(c, http.StatusBadRequest, e.Code, 
				fmt.Sprintf("Validation failed: %s", e.Message), e)
		} else if e.Category == errors.CategorySecurity {
			h.logger.Warn("Security error", logFields)
			switch e.Code {
			case "INVALID_CREDENTIALS":
				h.respondWithError(c, http.StatusUnauthorized, e.Code, 
					"The email or password you entered is incorrect. Please check your credentials and try again.", e)
			case "ACCOUNT_LOCKED":
				h.respondWithError(c, http.StatusLocked, e.Code, 
					"Your account has been temporarily locked due to multiple failed login attempts. Please try again later or contact support.", e)
			case "ACCOUNT_SUSPENDED":
				h.respondWithError(c, http.StatusForbidden, e.Code, 
					"Your account has been suspended. Please contact support for assistance.", e)
			case "IP_BLOCKED":
				h.respondWithError(c, http.StatusTooManyRequests, e.Code, 
					"Too many requests from your IP address. Please wait before trying again.", e)
			default:
				h.respondWithError(c, http.StatusForbidden, e.Code, 
					fmt.Sprintf("Access denied: %s", e.Message), e)
			}
		} else if e.Category == errors.CategoryBusiness {
			h.logger.Warn("Business logic error", logFields)
			switch e.Code {
			case "USER_NOT_FOUND":
				h.respondWithError(c, http.StatusUnauthorized, "INVALID_CREDENTIALS", 
					"The email or password you entered is incorrect. Please check your credentials and try again.", e)
			case "EMAIL_NOT_VERIFIED":
				h.respondWithError(c, http.StatusForbidden, e.Code, 
					"Please verify your email address before logging in. Check your inbox for a verification link.", e)
			case "USER_ALREADY_EXISTS":
				h.respondWithError(c, http.StatusConflict, e.Code, 
					"An account with this email address already exists. Please use a different email or try logging in.", e)
			case "INVALID_TOKEN":
				h.respondWithError(c, http.StatusUnauthorized, e.Code, 
					"The provided token is invalid or has expired. Please request a new one.", e)
			case "TOKEN_EXPIRED":
				h.respondWithError(c, http.StatusUnauthorized, e.Code, 
					"Your session has expired. Please log in again.", e)
			default:
				h.respondWithError(c, http.StatusBadRequest, e.Code, 
					fmt.Sprintf("Request failed: %s", e.Message), e)
			}
		} else if e.Category == errors.CategoryInfrastructure {
			h.logger.Error("Infrastructure error", logFields)
			h.respondWithError(c, http.StatusInternalServerError, "INTERNAL_ERROR", 
				"We're experiencing technical difficulties. Please try again later.", e)
		} else {
			h.logger.Error("Unknown domain error", logFields)
			h.respondWithError(c, http.StatusInternalServerError, "INTERNAL_ERROR", 
				"An unexpected error occurred. Please try again later.", e)
		}
	default:
		// Handle validation errors from gin validator
		if validationErrs, ok := err.(validator.ValidationErrors); ok {
			h.logger.Warn("Request validation failed", logFields)
			validationDetails := make([]utils.ValidationError, 0, len(validationErrs))
			for _, fieldErr := range validationErrs {
				validationDetails = append(validationDetails, utils.ValidationError{
					Field:   fieldErr.Field(),
					Message: h.getValidationErrorMessage(fieldErr),
					Value:   fieldErr.Value(),
				})
			}
			requestID := utils.GetRequestID(c)
			rw := utils.NewResponseWriter(c.Writer, requestID, "v1")
			rw.ValidationErrors(validationDetails)
			return
		}
		
		// Handle JSON syntax errors
		if syntaxErr, ok := err.(*json.SyntaxError); ok {
			h.logger.Warn("JSON syntax error", logFields)
			h.respondWithError(c, http.StatusBadRequest, "INVALID_JSON", 
				fmt.Sprintf("Invalid JSON format at position %d. Please check your request body.", syntaxErr.Offset), err)
			return
		}
		
		h.logger.Error("Unknown error", logFields)
		h.respondWithError(c, http.StatusInternalServerError, "INTERNAL_ERROR", 
			"An unexpected error occurred. Please try again later.", err)
	}
}

// handlePkgError handles errors from pkg/errors package
func (h *AuthHandler) handlePkgError(c *gin.Context, err *pkgerrors.Error, logFields logger.Fields) {
	switch err.Type() {
	case pkgerrors.ErrorTypeSecurity:
		h.logger.Warn("Security error", logFields)
		switch err.Code() {
		case "INVALID_CREDENTIALS":
			h.respondWithError(c, http.StatusUnauthorized, err.Code(), 
				"The email or password you entered is incorrect. Please check your credentials and try again.", err)
		case "ACCOUNT_LOCKED":
			h.respondWithError(c, http.StatusLocked, err.Code(), 
				"Your account has been temporarily locked due to multiple failed login attempts. Please try again later or contact support.", err)
		case "ACCOUNT_SUSPENDED":
			h.respondWithError(c, http.StatusForbidden, err.Code(), 
				"Your account has been suspended. Please contact support for assistance.", err)
		default:
			h.respondWithError(c, http.StatusForbidden, err.Code(), 
				fmt.Sprintf("Access denied: %s", err.Message()), err)
		}
	case pkgerrors.ErrorTypeBusiness:
		h.logger.Warn("Business logic error", logFields)
		switch err.Code() {
		case "EMAIL_NOT_VERIFIED":
			h.respondWithError(c, http.StatusForbidden, err.Code(), 
				"Please verify your email address before logging in. Check your inbox for a verification link.", err)
		case "TWO_FACTOR_REQUIRED":
			h.respondWithError(c, http.StatusForbidden, err.Code(), 
				"Two-factor authentication is required. Please complete the 2FA process.", err)
		default:
			h.respondWithError(c, http.StatusBadRequest, err.Code(), 
				fmt.Sprintf("Request failed: %s", err.Message()), err)
		}
	case pkgerrors.ErrorTypeValidation:
		h.logger.Warn("Validation error", logFields)
		h.respondWithError(c, http.StatusBadRequest, err.Code(), 
			fmt.Sprintf("Validation failed: %s", err.Message()), err)
	case pkgerrors.ErrorTypeInternal:
		h.logger.Error("Internal error", logFields)
		h.respondWithError(c, http.StatusInternalServerError, "INTERNAL_ERROR", 
			"We're experiencing technical difficulties. Please try again later.", err)
	default:
		h.logger.Error("Unknown pkg error type", logFields)
		h.respondWithError(c, http.StatusInternalServerError, "INTERNAL_ERROR", 
			"An unexpected error occurred. Please try again later.", err)
	}
}

// respondWithSuccess sends a successful response
func (h *AuthHandler) respondWithSuccess(c *gin.Context, statusCode int, data interface{}) {
	requestID := utils.GetRequestID(c)
	rw := utils.NewResponseWriter(c.Writer, requestID, "v1")
	
	switch statusCode {
	case http.StatusCreated:
		rw.Created(data, "Resource created successfully")
	case http.StatusNoContent:
		rw.NoContent()
	default:
		rw.Success(data, "Operation completed successfully")
	}
}

// respondWithError sends an error response
func (h *AuthHandler) respondWithError(c *gin.Context, statusCode int, code, message string, err error) {
	requestID := utils.GetRequestID(c)
	rw := utils.NewResponseWriter(c.Writer, requestID, "v1")
	
	// Get detailed error information
	details := h.getErrorDetails(err)
	
	// Add additional context
	if details == nil {
		details = make(map[string]interface{})
	}
	details["path"] = c.Request.URL.Path
	details["method"] = c.Request.Method
	details["timestamp"] = time.Now().UTC().Format(time.RFC3339)
	
	// Use appropriate response method based on status code
	switch statusCode {
	case http.StatusBadRequest:
		rw.BadRequest(message, details)
	case http.StatusUnauthorized:
		rw.Unauthorized(message)
	case http.StatusForbidden:
		rw.Forbidden(message)
	case http.StatusNotFound:
		rw.NotFound("resource")
	case http.StatusConflict:
		rw.Conflict(message, details)
	case http.StatusUnprocessableEntity:
		rw.UnprocessableEntity(message, details)
	case http.StatusTooManyRequests:
		rw.TooManyRequests(message)
	case http.StatusLocked:
		rw.Error(statusCode, code, message, details)
	default:
		rw.InternalServerError("Internal server error occurred")
	}
}

// getErrorDetails extracts error details for debugging
func (h *AuthHandler) getErrorDetails(err error) map[string]interface{} {
	if err == nil {
		return nil
	}

	details := make(map[string]interface{})

	// Add validation errors if present
	if validationErr, ok := err.(validator.ValidationErrors); ok {
		validationDetails := make(map[string]string)
		for _, fieldErr := range validationErr {
			validationDetails[fieldErr.Field()] = h.getValidationErrorMessage(fieldErr)
		}
		details["validation_errors"] = validationDetails
	}

	// Add JSON syntax errors if present
	if syntaxErr, ok := err.(*json.SyntaxError); ok {
		details["syntax_error"] = fmt.Sprintf("Invalid JSON at position %d", syntaxErr.Offset)
	}

	return details
}

// getValidationErrorMessage returns a human-readable validation error message
func (h *AuthHandler) getValidationErrorMessage(fieldErr validator.FieldError) string {
	fieldName := strings.ToLower(fieldErr.Field())
	
	switch fieldErr.Tag() {
	case "required":
		return fmt.Sprintf("%s is required and cannot be empty", fieldName)
	case "email":
		return "Please provide a valid email address (e.g., user@example.com)"
	case "min":
		return fmt.Sprintf("%s must be at least %s characters long", fieldName, fieldErr.Param())
	case "max":
		return fmt.Sprintf("%s must not exceed %s characters", fieldName, fieldErr.Param())
	case "len":
		return fmt.Sprintf("%s must be exactly %s characters long", fieldName, fieldErr.Param())
	case "alphanum":
		return fmt.Sprintf("%s must contain only letters and numbers", fieldName)
	case "numeric":
		return fmt.Sprintf("%s must be a valid number", fieldName)
	case "oneof":
		return fmt.Sprintf("%s must be one of the following values: %s", fieldName, fieldErr.Param())
	case "uuid":
		return fmt.Sprintf("%s must be a valid UUID format", fieldName)
	case "uuid4":
		return fmt.Sprintf("%s must be a valid UUID format", fieldName)
	case "url":
		return fmt.Sprintf("%s must be a valid URL (e.g., https://example.com)", fieldName)
	case "gte":
		return fmt.Sprintf("%s must be greater than or equal to %s", fieldName, fieldErr.Param())
	case "lte":
		return fmt.Sprintf("%s must be less than or equal to %s", fieldName, fieldErr.Param())
	case "gt":
		return fmt.Sprintf("%s must be greater than %s", fieldName, fieldErr.Param())
	case "lt":
		return fmt.Sprintf("%s must be less than %s", fieldName, fieldErr.Param())
	case "eqfield":
		return fmt.Sprintf("%s must match %s", fieldName, fieldErr.Param())
	case "nefield":
		return fmt.Sprintf("%s must not be the same as %s", fieldName, fieldErr.Param())
	case "jwt":
		return fmt.Sprintf("%s must be a valid JWT token", fieldName)
	default:
		return fmt.Sprintf("%s has an invalid value. Please check the format and try again", fieldName)
	}
}

// AuthHandlerInterface defines the contract for auth handler
type AuthHandlerInterface interface {
	Login(c *gin.Context)
	Register(c *gin.Context)
	RefreshToken(c *gin.Context)
	Logout(c *gin.Context)
	VerifyEmail(c *gin.Context)
	ForgotPassword(c *gin.Context)
	ResetPassword(c *gin.Context)
	ChangePassword(c *gin.Context)
}

// Ensure AuthHandler implements the interface
var _ AuthHandlerInterface = (*AuthHandler)(nil)
