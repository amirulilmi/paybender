package service

import (
	"context"
	"fmt"
	"net"
	"regexp"
	"strings"
	"time"

	"github.com/golang-devlab-boilerplate/internal/domain/entity"
	"github.com/golang-devlab-boilerplate/internal/domain/repository"
	"github.com/golang-devlab-boilerplate/internal/domain/valueobject"
	"github.com/golang-devlab-boilerplate/pkg/errors"
	"github.com/golang-devlab-boilerplate/pkg/utils"
	"github.com/google/uuid"
)

// AuthenticationResult represents the result of an authentication attempt
type AuthenticationResult struct {
	// Success indicates if authentication was successful
	Success bool `json:"success"`
	// User is the authenticated user (only set if Success is true)
	User *entity.User `json:"user,omitempty"`
	// Token is the authentication token (only set if Success is true)
	Token string `json:"token,omitempty"`
	// RefreshToken is the refresh token (only set if Success is true)
	RefreshToken string `json:"refresh_token,omitempty"`
	// ExpiresAt is when the token expires
	ExpiresAt time.Time `json:"expires_at,omitempty"`
	// RefreshExpiresAt is when the refresh token expires
	RefreshExpiresAt time.Time `json:"refresh_expires_at,omitempty"`
	// FailureReason is the reason for authentication failure (only set if Success is false)
	FailureReason string `json:"failure_reason,omitempty"`
	// RequiresTwoFactor indicates if two-factor authentication is required
	RequiresTwoFactor bool `json:"requires_two_factor"`
	// TwoFactorToken is the temporary token for two-factor authentication
	TwoFactorToken string `json:"two_factor_token,omitempty"`
	// LoginAttemptID is the unique identifier for this login attempt
	LoginAttemptID uuid.UUID `json:"login_attempt_id"`
	// SessionID is the unique identifier for the session
	SessionID uuid.UUID `json:"session_id,omitempty"`
	// DeviceID is the unique identifier for the device
	DeviceID string `json:"device_id,omitempty"`
	// IPAddress is the IP address of the authentication attempt
	IPAddress string `json:"ip_address,omitempty"`
	// UserAgent is the user agent of the authentication attempt
	UserAgent string `json:"user_agent,omitempty"`
	// Location is the geographical location of the authentication attempt
	Location string `json:"location,omitempty"`
	// RiskScore is the calculated risk score for this authentication
	RiskScore float64 `json:"risk_score"`
	// RequiresVerification indicates if additional verification is required
	RequiresVerification bool `json:"requires_verification"`
	// VerificationMethods are the available verification methods
	VerificationMethods []string `json:"verification_methods,omitempty"`
	// Metadata contains additional authentication metadata
	Metadata map[string]interface{} `json:"metadata,omitempty"`
}

// LoginCredentials represents login credentials
type LoginCredentials struct {
	// Username or email for login
	Identifier string `json:"identifier" validate:"required"`
	// Password for login
	Password string `json:"password" validate:"required,min=8"`
	// RememberMe indicates if the session should be extended
	RememberMe bool `json:"remember_me"`
	// DeviceID is the unique identifier for the device
	DeviceID string `json:"device_id,omitempty"`
	// IPAddress is the IP address of the login attempt
	IPAddress string `json:"ip_address,omitempty"`
	// UserAgent is the user agent of the login attempt
	UserAgent string `json:"user_agent,omitempty"`
	// TwoFactorCode is the two-factor authentication code
	TwoFactorCode string `json:"two_factor_code,omitempty"`
	// TwoFactorToken is the temporary token for two-factor authentication
	TwoFactorToken string `json:"two_factor_token,omitempty"`
	// CaptchaToken is the captcha verification token
	CaptchaToken string `json:"captcha_token,omitempty"`
	// Metadata contains additional login metadata
	Metadata map[string]interface{} `json:"metadata,omitempty"`
}

// PasswordChangeRequest represents a password change request
type PasswordChangeRequest struct {
	// UserID is the ID of the user changing password
	UserID uuid.UUID `json:"user_id" validate:"required"`
	// CurrentPassword is the current password
	CurrentPassword string `json:"current_password" validate:"required"`
	// NewPassword is the new password
	NewPassword string `json:"new_password" validate:"required,min=8"`
	// ConfirmPassword is the confirmation of the new password
	ConfirmPassword string `json:"confirm_password" validate:"required,eqfield=NewPassword"`
	// InvalidateAllSessions indicates if all sessions should be invalidated
	InvalidateAllSessions bool `json:"invalidate_all_sessions"`
	// NotifyUser indicates if the user should be notified of the change
	NotifyUser bool `json:"notify_user"`
	// Reason is the reason for the password change
	Reason string `json:"reason,omitempty"`
	// IPAddress is the IP address of the password change request
	IPAddress string `json:"ip_address,omitempty"`
	// UserAgent is the user agent of the password change request
	UserAgent string `json:"user_agent,omitempty"`
}

// PasswordResetRequest represents a password reset request
type PasswordResetRequest struct {
	// Email is the email address for password reset
	Email string `json:"email" validate:"required,email"`
	// IPAddress is the IP address of the reset request
	IPAddress string `json:"ip_address,omitempty"`
	// UserAgent is the user agent of the reset request
	UserAgent string `json:"user_agent,omitempty"`
	// CaptchaToken is the captcha verification token
	CaptchaToken string `json:"captcha_token,omitempty"`
	// Metadata contains additional reset metadata
	Metadata map[string]interface{} `json:"metadata,omitempty"`
}

// PasswordResetConfirmation represents a password reset confirmation
type PasswordResetConfirmation struct {
	// Token is the password reset token
	Token string `json:"token" validate:"required"`
	// NewPassword is the new password
	NewPassword string `json:"new_password" validate:"required,min=8"`
	// ConfirmPassword is the confirmation of the new password
	ConfirmPassword string `json:"confirm_password" validate:"required,eqfield=NewPassword"`
	// IPAddress is the IP address of the confirmation request
	IPAddress string `json:"ip_address,omitempty"`
	// UserAgent is the user agent of the confirmation request
	UserAgent string `json:"user_agent,omitempty"`
}

// TwoFactorSetupRequest represents a two-factor authentication setup request
type TwoFactorSetupRequest struct {
	// UserID is the ID of the user setting up 2FA
	UserID uuid.UUID `json:"user_id" validate:"required"`
	// Method is the 2FA method (totp, sms, email)
	Method string `json:"method" validate:"required,oneof=totp sms email"`
	// PhoneNumber is required for SMS 2FA
	PhoneNumber string `json:"phone_number,omitempty"`
	// BackupCodes indicates if backup codes should be generated
	BackupCodes bool `json:"backup_codes"`
}

// TwoFactorVerificationRequest represents a two-factor authentication verification request
type TwoFactorVerificationRequest struct {
	// UserID is the ID of the user
	UserID uuid.UUID `json:"user_id" validate:"required"`
	// Code is the 2FA code
	Code string `json:"code" validate:"required"`
	// Method is the 2FA method used
	Method string `json:"method" validate:"required"`
	// Token is the temporary 2FA token
	Token string `json:"token,omitempty"`
	// IsBackupCode indicates if this is a backup code
	IsBackupCode bool `json:"is_backup_code"`
}

// SecurityEvent represents a security-related event
type SecurityEvent struct {
	// ID is the unique identifier for the event
	ID uuid.UUID `json:"id"`
	// Type is the type of security event
	Type string `json:"type"`
	// Severity is the severity level of the event
	Severity string `json:"severity"`
	// UserID is the ID of the affected user
	UserID *uuid.UUID `json:"user_id,omitempty"`
	// Description is a description of the event
	Description string `json:"description"`
	// IPAddress is the IP address associated with the event
	IPAddress string `json:"ip_address,omitempty"`
	// UserAgent is the user agent associated with the event
	UserAgent string `json:"user_agent,omitempty"`
	// Location is the geographical location of the event
	Location string `json:"location,omitempty"`
	// RiskScore is the calculated risk score for the event
	RiskScore float64 `json:"risk_score"`
	// Timestamp is when the event occurred
	Timestamp time.Time `json:"timestamp"`
	// Metadata contains additional event metadata
	Metadata map[string]interface{} `json:"metadata,omitempty"`
}

// AuthenticationService defines the interface for authentication domain service
type AuthenticationService interface {
	// Core Authentication Operations
	Authenticate(ctx context.Context, credentials *LoginCredentials) (*AuthenticationResult, error)
	RefreshToken(ctx context.Context, refreshToken string) (*AuthenticationResult, error)
	Logout(ctx context.Context, userID uuid.UUID, sessionID uuid.UUID) error

	// Password Management
	ChangePassword(ctx context.Context, request *PasswordChangeRequest) error
	ValidatePassword(ctx context.Context, password string, userID *uuid.UUID) error
	HashPassword(ctx context.Context, password string) (string, error)
	VerifyPasswordHash(ctx context.Context, password, hash string) (bool, error)

	// Session Management
	CreateSession(ctx context.Context, userID uuid.UUID, deviceID string, metadata map[string]interface{}) (*valueobject.SessionInfo, error)
	ValidateSession(ctx context.Context, sessionID uuid.UUID) (*valueobject.SessionInfo, error)
	InvalidateSession(ctx context.Context, sessionID uuid.UUID) error

	// Basic Security
	DetectSuspiciousActivity(ctx context.Context, userID uuid.UUID, activity map[string]interface{}) (bool, []string, error)
	IsAccountLocked(ctx context.Context, userID uuid.UUID) (bool, string, time.Time, error)
	IncrementFailedAttempts(ctx context.Context, identifier string) (int, error)
	ResetFailedAttempts(ctx context.Context, identifier string) error

	// Validation and Utilities
	ValidateCredentials(ctx context.Context, credentials *LoginCredentials) error
	GenerateSecureToken(ctx context.Context, length int) (string, error)
}

// authenticationService implements AuthenticationService
type authenticationService struct {
	userRepo      repository.UserRepository
	auditRepo     repository.AuditRepository
	tokenService  TokenService
	emailService  EmailService
	cacheService  CacheService
	passwordRegex *regexp.Regexp
	emailRegex    *regexp.Regexp
	config        *AuthConfig
}

// AuthConfig represents authentication configuration
type AuthConfig struct {
	// Password requirements
	MinPasswordLength    int  `json:"min_password_length"`
	MaxPasswordLength    int  `json:"max_password_length"`
	RequireUppercase     bool `json:"require_uppercase"`
	RequireLowercase     bool `json:"require_lowercase"`
	RequireNumbers       bool `json:"require_numbers"`
	RequireSpecialChars  bool `json:"require_special_chars"`
	PasswordHistoryCount int  `json:"password_history_count"`
	PasswordExpiryDays   int  `json:"password_expiry_days"`

	// Session configuration
	SessionDuration      time.Duration `json:"session_duration"`
	RememberMeDuration   time.Duration `json:"remember_me_duration"`
	RefreshTokenDuration time.Duration `json:"refresh_token_duration"`
	MaxActiveSessions    int           `json:"max_active_sessions"`

	// Security configuration
	MaxFailedAttempts        int           `json:"max_failed_attempts"`
	LockoutDuration          time.Duration `json:"lockout_duration"`
	RiskThreshold            float64       `json:"risk_threshold"`
	Require2FA               bool          `json:"require_2fa"`
	RequireEmailVerification bool          `json:"require_email_verification"`

	// Rate limiting
	LoginRateLimit             int `json:"login_rate_limit"`
	PasswordResetRateLimit     int `json:"password_reset_rate_limit"`
	EmailVerificationRateLimit int `json:"email_verification_rate_limit"`

	// Token configuration
	JWTSecret   string `json:"jwt_secret"`
	JWTIssuer   string `json:"jwt_issuer"`
	JWTAudience string `json:"jwt_audience"`

	// External services
	CaptchaEnabled           bool   `json:"captcha_enabled"`
	CaptchaSecret            string `json:"captcha_secret"`
	GeoLocationEnabled       bool   `json:"geo_location_enabled"`
	DeviceFingerprintEnabled bool   `json:"device_fingerprint_enabled"`
}

// DefaultAuthConfig returns default authentication configuration
func DefaultAuthConfig() *AuthConfig {
	return &AuthConfig{
		MinPasswordLength:          8,
		MaxPasswordLength:          128,
		RequireUppercase:           true,
		RequireLowercase:           true,
		RequireNumbers:             true,
		RequireSpecialChars:        true,
		PasswordHistoryCount:       5,
		PasswordExpiryDays:         90,
		SessionDuration:            24 * time.Hour,
		RememberMeDuration:         30 * 24 * time.Hour,
		RefreshTokenDuration:       7 * 24 * time.Hour,
		MaxActiveSessions:          5,
		MaxFailedAttempts:          5,
		LockoutDuration:            15 * time.Minute,
		RiskThreshold:              0.7,
		Require2FA:                 false,
		RequireEmailVerification:   true,
		LoginRateLimit:             10,
		PasswordResetRateLimit:     3,
		EmailVerificationRateLimit: 5,
		JWTIssuer:                  "golang-devlab-boilerplate",
		JWTAudience:                "api",
		CaptchaEnabled:             true,
		GeoLocationEnabled:         true,
		DeviceFingerprintEnabled:   true,
	}
}

// NewAuthenticationService creates a new authentication service
func NewAuthenticationService(
	userRepo repository.UserRepository,
	auditRepo repository.AuditRepository,
	tokenService TokenService,
	emailService EmailService,
	cacheService CacheService,
	config *AuthConfig,
) AuthenticationService {
	if config == nil {
		config = DefaultAuthConfig()
	}

	return &authenticationService{
		userRepo:      userRepo,
		auditRepo:     auditRepo,
		tokenService:  tokenService,
		emailService:  emailService,
		cacheService:  cacheService,
		passwordRegex: regexp.MustCompile(`^[a-zA-Z0-9!@#$%^&*()_+\-=\[\]{};':"\\|,.<>\/?]+$`),
		emailRegex:    regexp.MustCompile(`^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`),
		config:        config,
	}
}

// Authenticate authenticates a user with credentials
func (s *authenticationService) Authenticate(ctx context.Context, credentials *LoginCredentials) (*AuthenticationResult, error) {
	if err := s.ValidateCredentials(ctx, credentials); err != nil {
		return &AuthenticationResult{
			Success:        false,
			FailureReason:  "Invalid credentials format",
			LoginAttemptID: uuid.New(),
			IPAddress:      credentials.IPAddress,
			UserAgent:      credentials.UserAgent,
		}, err
	}

	// Find user by identifier (username or email)
	var user *entity.User
	var err error

	if s.emailRegex.MatchString(credentials.Identifier) {
		user, err = s.userRepo.GetByEmail(ctx, credentials.Identifier)
	} else {
		user, err = s.userRepo.GetByUsername(ctx, credentials.Identifier)
	}

	if err != nil {
		// Record failed attempt
		s.IncrementFailedAttempts(ctx, credentials.Identifier)

		return &AuthenticationResult{
			Success:        false,
			FailureReason:  "Invalid credentials",
			LoginAttemptID: uuid.New(),
			IPAddress:      credentials.IPAddress,
			UserAgent:      credentials.UserAgent,
		}, errors.NewAuthenticationError("INVALID_CREDENTIALS")
	}

	// Check if account is locked
	if locked, reason, unlockTime, err := s.IsAccountLocked(ctx, user.ID); err != nil {
		return nil, errors.NewErrorBuilder().
			Message("Failed to check account lock status").
			Code("AUTH_ACCOUNT_LOCK_CHECK_FAILED").
			Type(errors.ErrorTypeInternal).
			Cause(err).
			Build()
	} else if locked {
		return &AuthenticationResult{
			Success:        false,
			FailureReason:  fmt.Sprintf("Account locked: %s (unlocks at %s)", reason, unlockTime.Format(time.RFC3339)),
			LoginAttemptID: uuid.New(),
			User:           user,
			IPAddress:      credentials.IPAddress,
			UserAgent:      credentials.UserAgent,
		}, errors.NewAuthenticationError("ACCOUNT_LOCKED")
	}

	// Verify password
	if valid, err := s.VerifyPasswordHash(ctx, credentials.Password, user.PasswordHash); err != nil {
		return nil, errors.NewErrorBuilder().
			Message("Failed to verify password").
			Code("AUTH_PASSWORD_VERIFICATION_FAILED").
			Type(errors.ErrorTypeInternal).
			Cause(err).
			Build()
	} else if !valid {
		// Record failed attempt
		s.IncrementFailedAttempts(ctx, credentials.Identifier)

		return &AuthenticationResult{
			Success:        false,
			FailureReason:  "Invalid credentials",
			LoginAttemptID: uuid.New(),
			User:           user,
			IPAddress:      credentials.IPAddress,
			UserAgent:      credentials.UserAgent,
		}, errors.NewAuthenticationError("INVALID_CREDENTIALS")
	}

	// Reset failed attempts
	s.ResetFailedAttempts(ctx, credentials.Identifier)

	// Create session ID from device ID
	sessionID := uuid.New()
	if credentials.DeviceID != "" {
		// Try to parse device ID as UUID, otherwise generate new one
		if parsedID, err := uuid.Parse(credentials.DeviceID); err == nil {
			sessionID = parsedID
		}
	}

	// Generate tokens
	token, err := s.tokenService.GenerateAccessToken(ctx, user.ID, sessionID, []string{})
	if err != nil {
		return nil, errors.NewErrorBuilder().
			Message("Failed to generate access token").
			Code("AUTH_ACCESS_TOKEN_GENERATION_FAILED").
			Type(errors.ErrorTypeInternal).
			Cause(err).
			Build()
	}

	refreshToken, err := s.tokenService.GenerateRefreshToken(ctx, user.ID, sessionID)
	if err != nil {
		return nil, errors.NewErrorBuilder().
			Message("Failed to generate refresh token").
			Code("AUTH_REFRESH_TOKEN_GENERATION_FAILED").
			Type(errors.ErrorTypeInternal).
			Cause(err).
			Build()
	}

	// Create session
	sessionDuration := s.config.SessionDuration
	if credentials.RememberMe {
		sessionDuration = s.config.RememberMeDuration
	}

	sessionMetadata := map[string]interface{}{
		"ip_address":   credentials.IPAddress,
		"user_agent":   credentials.UserAgent,
		"login_method": "password",
	}
	if credentials.Metadata != nil {
		for k, v := range credentials.Metadata {
			sessionMetadata[k] = v
		}
	}

	sessionInfo, err := s.CreateSession(ctx, user.ID, credentials.DeviceID, sessionMetadata)
	if err != nil {
		return nil, errors.NewErrorBuilder().
			Message("Failed to create session").
			Code("AUTH_SESSION_CREATION_FAILED").
			Type(errors.ErrorTypeInternal).
			Cause(err).
			Build()
	}

	// Update user login tracking
	user.RecordSuccessfulLogin(credentials.IPAddress)
	if err := s.userRepo.Update(ctx, user); err != nil {
		return nil, errors.NewErrorBuilder().
			Message("Failed to update user login tracking").
			Code("AUTH_USER_UPDATE_FAILED").
			Type(errors.ErrorTypeInternal).
			Cause(err).
			Build()
	}

	return &AuthenticationResult{
		Success:          true,
		User:             user,
		Token:            token.TokenString,
		RefreshToken:     refreshToken.TokenString,
		ExpiresAt:        time.Now().Add(sessionDuration),
		RefreshExpiresAt: time.Now().Add(s.config.RefreshTokenDuration),
		LoginAttemptID:   uuid.New(),
		SessionID:        sessionInfo.SessionID,
		DeviceID:         credentials.DeviceID,
		IPAddress:        credentials.IPAddress,
		UserAgent:        credentials.UserAgent,
	}, nil
}

// ValidateCredentials validates login credentials
func (s *authenticationService) ValidateCredentials(ctx context.Context, credentials *LoginCredentials) error {
	if credentials == nil {
		return errors.NewValidationError("credentials are required")
	}

	if strings.TrimSpace(credentials.Identifier) == "" {
		return errors.NewValidationError("identifier is required")
	}

	if strings.TrimSpace(credentials.Password) == "" {
		return errors.NewValidationError("password is required")
	}

	if len(credentials.Password) < s.config.MinPasswordLength {
		return errors.NewValidationError(fmt.Sprintf("password must be at least %d characters", s.config.MinPasswordLength))
	}

	if len(credentials.Password) > s.config.MaxPasswordLength {
		return errors.NewValidationError(fmt.Sprintf("password must be at most %d characters", s.config.MaxPasswordLength))
	}

	if credentials.IPAddress != "" {
		if err := s.ValidateIPAddress(ctx, credentials.IPAddress); err != nil {
			return errors.NewErrorBuilder().
				Message("Invalid IP address").
				Code("AUTH_INVALID_IP_ADDRESS").
				Type(errors.ErrorTypeValidation).
				Cause(err).
				Build()
		}
	}

	if credentials.UserAgent != "" {
		if err := s.ValidateUserAgent(ctx, credentials.UserAgent); err != nil {
			return errors.NewErrorBuilder().
				Message("Invalid user agent").
				Code("AUTH_INVALID_USER_AGENT").
				Type(errors.ErrorTypeValidation).
				Cause(err).
				Build()
		}
	}

	return nil
}

// ValidateIPAddress validates an IP address
func (s *authenticationService) ValidateIPAddress(ctx context.Context, ipAddress string) error {
	if ipAddress == "" {
		return errors.NewValidationError("IP address is required")
	}

	ip := net.ParseIP(ipAddress)
	if ip == nil {
		return errors.NewValidationError("invalid IP address format")
	}

	return nil
}

// ValidateUserAgent validates a user agent string
func (s *authenticationService) ValidateUserAgent(ctx context.Context, userAgent string) error {
	if userAgent == "" {
		return errors.NewValidationError("user agent is required")
	}

	if len(userAgent) > 1000 {
		return errors.NewValidationError("user agent is too long")
	}

	return nil
}

// RefreshToken validates refresh token and generates new access token
func (s *authenticationService) RefreshToken(ctx context.Context, refreshToken string) (*AuthenticationResult, error) {
	if refreshToken == "" {
		return nil, errors.NewValidationError("Refresh token is required")
	}

	// Validate refresh token using token service
	validationResult, err := s.tokenService.ValidateRefreshToken(ctx, refreshToken)
	if err != nil {
		return nil, errors.NewValidationError("Invalid refresh token")
	}

	if !validationResult.Valid {
		return nil, errors.NewValidationError("Refresh token has expired")
	}

	// Get user from token claims
	userID := validationResult.Claims.GetUserID()
	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return nil, errors.NewValidationError("User not found")
	}

	// Check if user is still active
	if !user.IsActive() {
		return nil, errors.NewValidationError("Account is disabled")
	}

	// Generate new access token
	accessToken, err := s.tokenService.GenerateAccessToken(ctx, userID, validationResult.Claims.GetSessionID(), []string{})
	if err != nil {
		return nil, errors.NewErrorBuilder().
			Message("Failed to generate access token").
			Code("AUTH_ACCESS_TOKEN_GENERATION_FAILED").
			Type(errors.ErrorTypeInternal).
			Cause(err).
			Build()
	}

	// Generate new refresh token
	newRefreshToken, err := s.tokenService.GenerateRefreshToken(ctx, userID, validationResult.Claims.GetSessionID())
	if err != nil {
		return nil, errors.NewErrorBuilder().
			Message("Failed to generate refresh token").
			Code("AUTH_REFRESH_TOKEN_GENERATION_FAILED").
			Type(errors.ErrorTypeInternal).
			Cause(err).
			Build()
	}

	return &AuthenticationResult{
		Success:          true,
		User:             user,
		Token:            accessToken.TokenString,
		RefreshToken:     newRefreshToken.TokenString,
		ExpiresAt:        accessToken.ExpiresAt,
		RefreshExpiresAt: newRefreshToken.ExpiresAt,
		SessionID:        validationResult.Claims.GetSessionID(),
	}, nil
}

// Logout invalidates session and tokens
func (s *authenticationService) Logout(ctx context.Context, userID uuid.UUID, sessionID uuid.UUID) error {
	// Invalidate session
	if err := s.InvalidateSession(ctx, sessionID); err != nil {
		return errors.NewErrorBuilder().
			Message("Failed to invalidate session").
			Code("AUTH_SESSION_INVALIDATION_FAILED").
			Type(errors.ErrorTypeInternal).
			Cause(err).
			Build()
	}

	// Invalidate all tokens for this session
	if err := s.tokenService.RevokeTokensBySession(ctx, sessionID, "logout"); err != nil {
		return errors.NewErrorBuilder().
			Message("Failed to invalidate tokens").
			Code("AUTH_TOKEN_INVALIDATION_FAILED").
			Type(errors.ErrorTypeInternal).
			Cause(err).
			Build()
	}

	// Record logout event
	auditLog := entity.NewAuditLog(entity.AuditActionLogout, entity.AuditResultSuccess, utils.UUIDPtr(userID), "User logged out")
	auditLog.ResourceType = "session"
	auditLog.Context = entity.AuditContext{}
	auditLog.Metadata = map[string]interface{}{
		"session_id": sessionID.String(),
	}

	if err := s.auditRepo.Create(ctx, auditLog); err != nil {
		// Log error but don't fail logout
		fmt.Printf("Failed to record logout audit event: %v", err)
	}

	return nil
}

// ChangePassword validates current password and updates to new password
func (s *authenticationService) ChangePassword(ctx context.Context, request *PasswordChangeRequest) error {
	if request == nil {
		return errors.NewValidationError("Password change request is required")
	}

	// Validate new password
	if err := s.ValidatePassword(ctx, request.NewPassword, &request.UserID); err != nil {
		return errors.NewErrorBuilder().Message("invalid new password").Code("INVALID_NEW_PASSWORD").Type(errors.ErrorTypeValidation).Cause(err).Build()
	}

	// Get user
	user, err := s.userRepo.GetByID(ctx, request.UserID)
	if err != nil {
		return errors.NewErrorBuilder().Message("failed to get user").Code("USER_FETCH_FAILED").Type(errors.ErrorTypeInternal).Cause(err).Build()
	}

	// Verify current password
	if valid, err := s.VerifyPasswordHash(ctx, request.CurrentPassword, user.PasswordHash); err != nil {
		return errors.NewErrorBuilder().Message("failed to verify current password").Code("PASSWORD_VERIFICATION_FAILED").Type(errors.ErrorTypeInternal).Cause(err).Build()
	} else if !valid {
		return errors.NewErrorBuilder().Message("current password is incorrect").Code("INVALID_CURRENT_PASSWORD").Type(errors.ErrorTypeAuthentication).Build()
	}

	// Hash new password
	newPasswordHash, err := s.HashPassword(ctx, request.NewPassword)
	if err != nil {
		return errors.NewErrorBuilder().Message("failed to hash new password").Code("PASSWORD_HASH_FAILED").Type(errors.ErrorTypeInternal).Cause(err).Build()
	}

	// Update user password
	user.PasswordHash = newPasswordHash
	user.UpdatedAt = time.Now()
	user.PasswordChangedAt = utils.TimePtr(time.Now())

	if err := s.userRepo.Update(ctx, user); err != nil {
		return errors.NewErrorBuilder().Message("failed to update user password").Code("USER_UPDATE_FAILED").Type(errors.ErrorTypeInternal).Cause(err).Build()
	}

	// Invalidate all sessions if requested
	if request.InvalidateAllSessions {
		// This would require a method to get all user sessions and invalidate them
		// For now, we'll skip this implementation
	}

	// Record password change event
	auditLog := entity.NewAuditLog(entity.AuditActionPasswordChange, entity.AuditResultSuccess, utils.UUIDPtr(request.UserID), "Password changed")
	auditLog.ResourceType = "user"
	auditLog.Context = entity.AuditContext{
		IPAddress: request.IPAddress,
		UserAgent: request.UserAgent,
	}
	auditLog.Metadata = map[string]interface{}{
		"ip_address": request.IPAddress,
		"user_agent": request.UserAgent,
		"reason":     request.Reason,
	}

	if err := s.auditRepo.Create(ctx, auditLog); err != nil {
		// Log error but don't fail password change
		fmt.Printf("Failed to record password change audit event: %v", err)
	}

	return nil
}

// ValidatePassword validates password against policy and history
func (s *authenticationService) ValidatePassword(ctx context.Context, password string, userID *uuid.UUID) error {
	if password == "" {
		return errors.NewValidationError("Password is required")
	}

	// Check length requirements
	if len(password) < s.config.MinPasswordLength {
		return errors.NewValidationError(fmt.Sprintf("Password must be at least %d characters", s.config.MinPasswordLength))
	}

	if len(password) > s.config.MaxPasswordLength {
		return errors.NewValidationError(fmt.Sprintf("Password must be at most %d characters", s.config.MaxPasswordLength))
	}

	// Check character requirements
	if s.config.RequireUppercase {
		if !regexp.MustCompile(`[A-Z]`).MatchString(password) {
			return errors.NewValidationError("Password must contain at least one uppercase letter")
		}
	}

	if s.config.RequireLowercase {
		if !regexp.MustCompile(`[a-z]`).MatchString(password) {
			return errors.NewValidationError("Password must contain at least one lowercase letter")
		}
	}

	if s.config.RequireNumbers {
		if !regexp.MustCompile(`[0-9]`).MatchString(password) {
			return errors.NewValidationError("Password must contain at least one number")
		}
	}

	if s.config.RequireSpecialChars {
		if !regexp.MustCompile(`[!@#$%^&*()_+\-=\[\]{};':"\\|,.<>\/?]`).MatchString(password) {
			return errors.NewValidationError("Password must contain at least one special character")
		}
	}

	// Check against common passwords (simplified check)
	commonPasswords := []string{"password", "123456", "password123", "admin", "qwerty"}
	for _, common := range commonPasswords {
		if strings.ToLower(password) == common {
			return errors.NewValidationError("Password is too common")
		}
	}

	// TODO: Check password history if userID is provided
	// This would require a password history repository

	return nil
}

// CreateSession creates new session
func (s *authenticationService) CreateSession(ctx context.Context, userID uuid.UUID, deviceID string, metadata map[string]interface{}) (*valueobject.SessionInfo, error) {
	sessionID := uuid.New()
	now := time.Now()
	expiresAt := now.Add(s.config.SessionDuration)

	// Extract IP address and user agent from metadata
	ipAddress := "unknown"
	userAgent := "unknown"
	deviceType := "unknown"
	location := "unknown"

	if metadata != nil {
		if ip, ok := metadata["ip_address"].(string); ok && ip != "" {
			ipAddress = ip
		}
		if ua, ok := metadata["user_agent"].(string); ok && ua != "" {
			userAgent = ua
		}
		if dt, ok := metadata["device_type"].(string); ok && dt != "" {
			deviceType = dt
		}
		if loc, ok := metadata["location"].(string); ok && loc != "" {
			location = loc
		}
	}

	sessionInfo := &valueobject.SessionInfo{
		SessionID:    sessionID,
		DeviceID:     deviceID,
		DeviceType:   deviceType,
		UserAgent:    userAgent,
		IPAddress:    ipAddress,
		Location:     location,
		LastActivity: now,
		CreatedAt:    now,
	}

	// Store session in cache
	cacheKey := fmt.Sprintf("session:%s", sessionID.String())
	sessionTTL := time.Duration(s.config.SessionDuration) * time.Second
	cacheOptions := &CacheOptions{TTL: &sessionTTL}
	if err := s.cacheService.Set(ctx, cacheKey, sessionInfo, cacheOptions); err != nil {
		return nil, errors.NewErrorBuilder().
			Message("Failed to store session").
			Code("AUTH_SESSION_STORAGE_FAILED").
			Type(errors.ErrorTypeInternal).
			Cause(err).
			Build()
	}

	// Record session creation event
	auditLog := entity.NewAuditLog(entity.AuditActionLogin, entity.AuditResultSuccess, utils.UUIDPtr(userID), "Session created")
	auditLog.ResourceType = "session"
	auditLog.Timestamp = now
	auditLog.Context = entity.AuditContext{
		IPAddress: sessionInfo.IPAddress,
		UserAgent: sessionInfo.UserAgent,
	}
	auditLog.Metadata = map[string]interface{}{
		"session_id": sessionID.String(),
		"device_id":  deviceID,
		"expires_at": expiresAt,
	}

	if err := s.auditRepo.Create(ctx, auditLog); err != nil {
		// Log error but don't fail session creation
		fmt.Printf("Failed to record session creation audit event: %v", err)
	}

	return sessionInfo, nil
}

// ValidateSession validates session
func (s *authenticationService) ValidateSession(ctx context.Context, sessionID uuid.UUID) (*valueobject.SessionInfo, error) {
	cacheKey := fmt.Sprintf("session:%s", sessionID.String())

	data, err := s.cacheService.Get(ctx, cacheKey)
	if err != nil {
		return nil, errors.NewAuthenticationError("SESSION_NOT_FOUND")
	}

	sessionInfo, ok := data.(*valueobject.SessionInfo)
	if !ok || sessionInfo == nil {
		return nil, errors.NewAuthenticationError("SESSION_NOT_FOUND")
	}

	return sessionInfo, nil
}

// InvalidateSession invalidates session
func (s *authenticationService) InvalidateSession(ctx context.Context, sessionID uuid.UUID) error {
	cacheKey := fmt.Sprintf("session:%s", sessionID.String())

	// Get session info first for audit logging
	data, _ := s.cacheService.Get(ctx, cacheKey)
	sessionInfo, _ := data.(*valueobject.SessionInfo)

	// Remove session from cache
	if err := s.cacheService.Delete(ctx, cacheKey); err != nil {
		return errors.NewErrorBuilder().
			Message("Failed to delete session from cache").
			Code("AUTH_SESSION_DELETION_FAILED").
			Type(errors.ErrorTypeInternal).
			Cause(err).
			Build()
	}

	// Record session invalidation event
	if sessionInfo != nil {
		auditLog := entity.NewAuditLog(
			entity.AuditActionLogout,
			entity.AuditResultSuccess,
			nil,
			"Session invalidated",
		)
		auditLog.ResourceType = "session"
		auditLog.Timestamp = time.Now()
		auditLog.Metadata = map[string]interface{}{
			"session_id": sessionID.String(),
			"device_id":  sessionInfo.DeviceID,
		}

		if err := s.auditRepo.Create(ctx, auditLog); err != nil {
			// Log error but don't fail invalidation
			fmt.Printf("Failed to record session invalidation audit event: %v", err)
		}
	}

	return nil
}

// DetectSuspiciousActivity detects suspicious activity patterns
func (s *authenticationService) DetectSuspiciousActivity(ctx context.Context, userID uuid.UUID, activity map[string]interface{}) (bool, []string, error) {
	var suspiciousReasons []string
	isSuspicious := false

	// Check for unusual IP address
	if ipAddress, ok := activity["ip_address"].(string); ok && ipAddress != "" {
		// Get user's recent login history
		user, err := s.userRepo.GetByID(ctx, userID)
		if err == nil && user.LastLoginIP != "" && user.LastLoginIP != ipAddress {
			// Simple check: if IP is different from last login, it's suspicious
			suspiciousReasons = append(suspiciousReasons, "Login from new IP address")
			isSuspicious = true
		}
	}

	// Check for unusual user agent
	if userAgent, ok := activity["user_agent"].(string); ok && userAgent != "" {
		// Simple check: if user agent contains suspicious patterns
		suspiciousPatterns := []string{"bot", "crawler", "spider", "scraper"}
		for _, pattern := range suspiciousPatterns {
			if strings.Contains(strings.ToLower(userAgent), pattern) {
				suspiciousReasons = append(suspiciousReasons, "Suspicious user agent detected")
				isSuspicious = true
				break
			}
		}
	}

	// Check for rapid login attempts
	if loginTime, ok := activity["login_time"].(time.Time); ok {
		// Check cache for recent login attempts
		cacheKey := fmt.Sprintf("login_attempts:%s", userID.String())
		var recentAttempts []time.Time
		if data, err := s.cacheService.Get(ctx, cacheKey); err == nil {
			if attempts, ok := data.([]time.Time); ok {
				recentAttempts = attempts
			}
		}

		// Count attempts in last 5 minutes
		fiveMinutesAgo := loginTime.Add(-5 * time.Minute)
		recentCount := 0
		for _, attemptTime := range recentAttempts {
			if attemptTime.After(fiveMinutesAgo) {
				recentCount++
			}
		}

		if recentCount > 5 {
			suspiciousReasons = append(suspiciousReasons, "Too many login attempts in short time")
			isSuspicious = true
		}

		// Update recent attempts
		recentAttempts = append(recentAttempts, loginTime)
		ttl := 10 * time.Minute
		cacheOptions := &CacheOptions{TTL: &ttl}
		s.cacheService.Set(ctx, cacheKey, recentAttempts, cacheOptions)
	}

	return isSuspicious, suspiciousReasons, nil
}

// IsAccountLocked checks if account is locked
func (s *authenticationService) IsAccountLocked(ctx context.Context, userID uuid.UUID) (bool, string, time.Time, error) {
	cacheKey := fmt.Sprintf("account_lock:%s", userID.String())

	var lockInfo struct {
		Locked   bool      `json:"locked"`
		Reason   string    `json:"reason"`
		UnlockAt time.Time `json:"unlock_at"`
		LockedAt time.Time `json:"locked_at"`
	}

	data, err := s.cacheService.Get(ctx, cacheKey)
	if err != nil {
		// No lock info found, account is not locked
		return false, "", time.Time{}, nil
	}

	if lockData, ok := data.(map[string]interface{}); ok {
		if locked, exists := lockData["locked"].(bool); exists {
			lockInfo.Locked = locked
		}
		if reason, exists := lockData["reason"].(string); exists {
			lockInfo.Reason = reason
		}
		if unlockAt, exists := lockData["unlock_at"].(time.Time); exists {
			lockInfo.UnlockAt = unlockAt
		}
	}

	if !lockInfo.Locked {
		return false, "", time.Time{}, nil
	}

	// Check if lock has expired
	if time.Now().After(lockInfo.UnlockAt) {
		// Lock has expired, remove from cache
		s.cacheService.Delete(ctx, cacheKey)
		return false, "", time.Time{}, nil
	}

	return true, lockInfo.Reason, lockInfo.UnlockAt, nil
}

// IncrementFailedAttempts increments failed login attempts
func (s *authenticationService) IncrementFailedAttempts(ctx context.Context, identifier string) (int, error) {
	cacheKey := fmt.Sprintf("failed_attempts:%s", identifier)

	var attempts int
	if data, err := s.cacheService.Get(ctx, cacheKey); err == nil {
		if count, ok := data.(int); ok {
			attempts = count
		}
	}

	attempts++

	// Store updated attempts count with expiration
	lockoutTTL := time.Duration(s.config.LockoutDuration) * time.Second
	cacheOptions := &CacheOptions{TTL: &lockoutTTL}
	if err := s.cacheService.Set(ctx, cacheKey, attempts, cacheOptions); err != nil {
		return attempts, errors.NewErrorBuilder().
			Message("Failed to store failed attempts count").
			Code("AUTH_FAILED_ATTEMPTS_STORAGE_FAILED").
			Type(errors.ErrorTypeInternal).
			Cause(err).
			Build()
	}

	// Check if account should be locked
	if attempts >= s.config.MaxFailedAttempts {
		// Find user to get userID for locking
		var user *entity.User
		var err error

		if s.emailRegex.MatchString(identifier) {
			user, err = s.userRepo.GetByEmail(ctx, identifier)
		} else {
			user, err = s.userRepo.GetByUsername(ctx, identifier)
		}

		if err == nil {
			// Lock the account
			lockKey := fmt.Sprintf("account_lock:%s", user.ID.String())
			lockInfo := struct {
				Locked   bool      `json:"locked"`
				Reason   string    `json:"reason"`
				UnlockAt time.Time `json:"unlock_at"`
				LockedAt time.Time `json:"locked_at"`
			}{
				Locked:   true,
				Reason:   "Too many failed login attempts",
				UnlockAt: time.Now().Add(s.config.LockoutDuration),
				LockedAt: time.Now(),
			}

			lockoutTTL := time.Duration(s.config.LockoutDuration) * time.Second
			cacheOptions := &CacheOptions{TTL: &lockoutTTL}
			s.cacheService.Set(ctx, lockKey, lockInfo, cacheOptions)
		}
	}

	return attempts, nil
}

// ResetFailedAttempts resets failed login attempts
func (s *authenticationService) ResetFailedAttempts(ctx context.Context, identifier string) error {
	cacheKey := fmt.Sprintf("failed_attempts:%s", identifier)

	if err := s.cacheService.Delete(ctx, cacheKey); err != nil {
		return errors.NewErrorBuilder().
			Message("Failed to reset failed attempts").
			Code("AUTH_FAILED_ATTEMPTS_RESET_FAILED").
			Type(errors.ErrorTypeInternal).
			Cause(err).
			Build()
	}

	return nil
}

// GenerateSecureToken generates cryptographically secure token
func (s *authenticationService) GenerateSecureToken(ctx context.Context, length int) (string, error) {
	if length <= 0 {
		return "", errors.NewValidationError("Token length must be positive")
	}

	// Use utils to generate secure token
	return utils.GenerateSessionToken(length)
}

// HashPassword hashes password using bcrypt or similar
func (s *authenticationService) HashPassword(ctx context.Context, password string) (string, error) {
	if password == "" {
		return "", errors.NewValidationError("Password is required")
	}

	// TODO: Implement password hashing using bcrypt
	return "", errors.NewErrorBuilder().Message("password hashing not implemented").Code("NOT_IMPLEMENTED").Type(errors.ErrorTypeInternal).Build()
}

// VerifyPasswordHash verifies password against hash
func (s *authenticationService) VerifyPasswordHash(ctx context.Context, password, hash string) (bool, error) {
	if password == "" {
		return false, errors.NewValidationError("Password is required")
	}

	if hash == "" {
		return false, errors.NewValidationError("Hash is required")
	}

	// TODO: Implement password verification using bcrypt
	return false, errors.NewErrorBuilder().Message("password verification not implemented").Code("NOT_IMPLEMENTED").Type(errors.ErrorTypeInternal).Build()
}

// AuthenticationServiceInterface ensures interface compliance
type AuthenticationServiceInterface interface {
	AuthenticationService
}

// Ensure interface compliance
var _ AuthenticationServiceInterface = (*authenticationService)(nil)
