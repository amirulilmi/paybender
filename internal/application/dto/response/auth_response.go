package response

import (
	"time"

	"github.com/google/uuid"
)

// LoginResponse represents a successful login response
type LoginResponse struct {
	// AccessToken for API authentication
	AccessToken string `json:"access_token" example:"eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."`
	// RefreshToken for token renewal
	RefreshToken string `json:"refresh_token" example:"eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."`
	// TokenType is always "Bearer"
	TokenType string `json:"token_type" example:"Bearer"`
	// ExpiresIn seconds until access token expires
	ExpiresIn int64 `json:"expires_in" example:"3600"`
	// RefreshExpiresIn seconds until refresh token expires
	RefreshExpiresIn int64 `json:"refresh_expires_in" example:"604800"`
	// User information
	User *UserInfo `json:"user"`
	// Session information
	Session *SessionInfo `json:"session"`
	// RequiresTwoFactor indicates if 2FA is required
	RequiresTwoFactor bool `json:"requires_two_factor" example:"false"`
	// TwoFactorMethods available 2FA methods
	TwoFactorMethods []string `json:"two_factor_methods,omitempty" example:"[\"totp\", \"sms\"]"`
	// IsFirstLogin indicates if this is the user's first login
	IsFirstLogin bool `json:"is_first_login" example:"false"`
	// MustChangePassword indicates if password change is required
	MustChangePassword bool `json:"must_change_password" example:"false"`
	// Permissions user permissions
	Permissions []string `json:"permissions,omitempty"`
	// Roles user roles
	Roles []string `json:"roles,omitempty"`
}

// RegisterResponse represents a successful registration response
type RegisterResponse struct {
	// Message confirmation message
	Message string `json:"message" example:"Registration successful. Please check your email for verification."`
	// User information
	User *UserInfo `json:"user"`
	// RequiresEmailVerification indicates if email verification is needed
	RequiresEmailVerification bool `json:"requires_email_verification" example:"true"`
	// RequiresAdminApproval indicates if admin approval is needed
	RequiresAdminApproval bool `json:"requires_admin_approval" example:"false"`
	// VerificationEmailSent indicates if verification email was sent
	VerificationEmailSent bool `json:"verification_email_sent" example:"true"`
	// NextSteps instructions for the user
	NextSteps []string `json:"next_steps,omitempty"`
}

// RefreshTokenResponse represents a successful token refresh response
type RefreshTokenResponse struct {
	// AccessToken new access token
	AccessToken string `json:"access_token" example:"eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."`
	// RefreshToken new refresh token (optional)
	RefreshToken string `json:"refresh_token,omitempty" example:"eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."`
	// TokenType is always "Bearer"
	TokenType string `json:"token_type" example:"Bearer"`
	// ExpiresIn seconds until access token expires
	ExpiresIn int64 `json:"expires_in" example:"3600"`
	// RefreshExpiresIn seconds until refresh token expires (if new refresh token provided)
	RefreshExpiresIn int64 `json:"refresh_expires_in,omitempty" example:"604800"`
	// User information (updated)
	User *UserInfo `json:"user,omitempty"`
	// Session information (updated)
	Session *SessionInfo `json:"session,omitempty"`
}

// LogoutResponse represents a successful logout response
type LogoutResponse struct {
	// Message confirmation message
	Message string `json:"message" example:"Successfully logged out"`
	// LoggedOutDevices number of devices logged out
	LoggedOutDevices int `json:"logged_out_devices" example:"1"`
	// LoggedOutSessions number of sessions terminated
	LoggedOutSessions int `json:"logged_out_sessions" example:"1"`
}

// VerifyEmailResponse represents a successful email verification response
type VerifyEmailResponse struct {
	// Message confirmation message
	Message string `json:"message" example:"Email successfully verified"`
	// User information (updated)
	User *UserInfo `json:"user"`
	// IsAccountActivated indicates if account is now activated
	IsAccountActivated bool `json:"is_account_activated" example:"true"`
	// NextSteps instructions for the user
	NextSteps []string `json:"next_steps,omitempty"`
}

// ResendVerificationResponse represents a successful resend verification response
type ResendVerificationResponse struct {
	// Message confirmation message
	Message string `json:"message" example:"Verification email sent successfully"`
	// EmailSent indicates if email was sent
	EmailSent bool `json:"email_sent" example:"true"`
	// ExpiresAt when the verification token expires
	ExpiresAt time.Time `json:"expires_at" example:"2024-01-01T12:00:00Z"`
	// RateLimitInfo rate limiting information
	RateLimitInfo *RateLimitInfo `json:"rate_limit_info,omitempty"`
}

// ForgotPasswordResponse represents a successful forgot password response
type ForgotPasswordResponse struct {
	// Message confirmation message
	Message string `json:"message" example:"Password reset email sent successfully"`
	// EmailSent indicates if email was sent
	EmailSent bool `json:"email_sent" example:"true"`
	// ExpiresAt when the reset token expires
	ExpiresAt time.Time `json:"expires_at" example:"2024-01-01T12:00:00Z"`
	// RateLimitInfo rate limiting information
	RateLimitInfo *RateLimitInfo `json:"rate_limit_info,omitempty"`
}

// ResetPasswordResponse represents a successful password reset response
type ResetPasswordResponse struct {
	// Message confirmation message
	Message string `json:"message" example:"Password reset successfully"`
	// User information (updated)
	User *UserInfo `json:"user"`
	// RequiresLogin indicates if user needs to login again
	RequiresLogin bool `json:"requires_login" example:"true"`
	// SessionsTerminated indicates if all sessions were terminated
	SessionsTerminated bool `json:"sessions_terminated" example:"true"`
}

// ChangePasswordResponse represents a successful password change response
type ChangePasswordResponse struct {
	// Message confirmation message
	Message string `json:"message" example:"Password changed successfully"`
	// RequiresReauth indicates if re-authentication is required
	RequiresReauth bool `json:"requires_reauth" example:"false"`
	// SessionsTerminated indicates if other sessions were terminated
	SessionsTerminated bool `json:"sessions_terminated" example:"true"`
}

// TwoFactorSetupResponse represents a successful 2FA setup response
type TwoFactorSetupResponse struct {
	// Message confirmation message
	Message string `json:"message" example:"Two-factor authentication setup initiated"`
	// Method the 2FA method being set up
	Method string `json:"method" example:"totp"`
	// Secret the TOTP secret (for TOTP method)
	Secret string `json:"secret,omitempty" example:"JBSWY3DPEHPK3PXP"`
	// QRCode the QR code URL (for TOTP method)
	QRCode string `json:"qr_code,omitempty" example:"data:image/png;base64,iVBORw0KGgoAAAANSUhEUgAA..."`
	// BackupCodes backup codes for recovery
	BackupCodes []string `json:"backup_codes,omitempty"`
	// RequiresVerification indicates if verification is needed to complete setup
	RequiresVerification bool `json:"requires_verification" example:"true"`
}

// TwoFactorVerifyResponse represents a successful 2FA verification response
type TwoFactorVerifyResponse struct {
	// Message confirmation message
	Message string `json:"message" example:"Two-factor authentication verified successfully"`
	// AccessToken for API authentication (if completing login)
	AccessToken string `json:"access_token,omitempty" example:"eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."`
	// RefreshToken for token renewal (if completing login)
	RefreshToken string `json:"refresh_token,omitempty" example:"eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."`
	// TokenType is always "Bearer" (if completing login)
	TokenType string `json:"token_type,omitempty" example:"Bearer"`
	// ExpiresIn seconds until access token expires (if completing login)
	ExpiresIn int64 `json:"expires_in,omitempty" example:"3600"`
	// User information
	User *UserInfo `json:"user,omitempty"`
	// Session information
	Session *SessionInfo `json:"session,omitempty"`
	// DeviceRemembered indicates if device was marked as trusted
	DeviceRemembered bool `json:"device_remembered" example:"false"`
	// SetupCompleted indicates if 2FA setup was completed
	SetupCompleted bool `json:"setup_completed" example:"false"`
}

// TwoFactorDisableResponse represents a successful 2FA disable response
type TwoFactorDisableResponse struct {
	// Message confirmation message
	Message string `json:"message" example:"Two-factor authentication disabled successfully"`
	// BackupCodesInvalidated indicates if backup codes were invalidated
	BackupCodesInvalidated bool `json:"backup_codes_invalidated" example:"true"`
	// TrustedDevicesCleared indicates if trusted devices were cleared
	TrustedDevicesCleared bool `json:"trusted_devices_cleared" example:"true"`
}

// UserInfo represents user information in responses
type UserInfo struct {
	// ID user unique identifier
	ID uuid.UUID `json:"id" example:"550e8400-e29b-41d4-a716-446655440000"`
	// Email user email address
	Email string `json:"email" example:"user@example.com"`
	// Username user username
	Username string `json:"username" example:"johndoe"`
	// FirstName user first name
	FirstName string `json:"first_name" example:"John"`
	// LastName user last name
	LastName string `json:"last_name" example:"Doe"`
	// FullName user full name
	FullName string `json:"full_name" example:"John Doe"`
	// Avatar user avatar URL
	Avatar string `json:"avatar,omitempty" example:"https://example.com/avatars/user.jpg"`
	// IsEmailVerified indicates if email is verified
	IsEmailVerified bool `json:"is_email_verified" example:"true"`
	// IsPhoneVerified indicates if phone is verified
	IsPhoneVerified bool `json:"is_phone_verified" example:"false"`
	// IsTwoFactorEnabled indicates if 2FA is enabled
	IsTwoFactorEnabled bool `json:"is_two_factor_enabled" example:"false"`
	// IsActive indicates if account is active
	IsActive bool `json:"is_active" example:"true"`
	// AccountType user account type
	AccountType string `json:"account_type" example:"individual"`
	// Timezone user timezone
	Timezone string `json:"timezone,omitempty" example:"America/New_York"`
	// Locale user locale
	Locale string `json:"locale,omitempty" example:"en-US"`
	// CreatedAt account creation time
	CreatedAt time.Time `json:"created_at" example:"2024-01-01T00:00:00Z"`
	// UpdatedAt last update time
	UpdatedAt time.Time `json:"updated_at" example:"2024-01-01T12:00:00Z"`
	// LastLoginAt last login time
	LastLoginAt *time.Time `json:"last_login_at,omitempty" example:"2024-01-01T11:00:00Z"`
	// OrganizationID user's organization (if applicable)
	OrganizationID *uuid.UUID `json:"organization_id,omitempty" example:"550e8400-e29b-41d4-a716-446655440001"`
}

// SessionInfo represents session information in responses
type SessionInfo struct {
	// ID session unique identifier
	ID uuid.UUID `json:"id" example:"550e8400-e29b-41d4-a716-446655440002"`
	// DeviceID device identifier
	DeviceID string `json:"device_id" example:"550e8400-e29b-41d4-a716-446655440003"`
	// DeviceType device type
	DeviceType string `json:"device_type" example:"web"`
	// DeviceName device name
	DeviceName string `json:"device_name" example:"Chrome on MacBook Pro"`
	// IPAddress session IP address
	IPAddress string `json:"ip_address" example:"192.168.1.100"`
	// Location session location
	Location string `json:"location,omitempty" example:"New York, NY, US"`
	// UserAgent session user agent
	UserAgent string `json:"user_agent" example:"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7)..."`
	// CreatedAt session creation time
	CreatedAt time.Time `json:"created_at" example:"2024-01-01T12:00:00Z"`
	// ExpiresAt session expiration time
	ExpiresAt time.Time `json:"expires_at" example:"2024-01-01T20:00:00Z"`
	// LastActivityAt last activity time
	LastActivityAt time.Time `json:"last_activity_at" example:"2024-01-01T12:30:00Z"`
	// IsRemembered indicates if session is remembered
	IsRemembered bool `json:"is_remembered" example:"false"`
	// IsTrustedDevice indicates if device is trusted
	IsTrustedDevice bool `json:"is_trusted_device" example:"false"`
}

// RateLimitInfo represents rate limiting information
type RateLimitInfo struct {
	// Limit maximum number of requests
	Limit int `json:"limit" example:"5"`
	// Remaining remaining requests
	Remaining int `json:"remaining" example:"3"`
	// ResetAt when the rate limit resets
	ResetAt time.Time `json:"reset_at" example:"2024-01-01T13:00:00Z"`
	// RetryAfter seconds to wait before retrying
	RetryAfter int `json:"retry_after,omitempty" example:"300"`
}

// TokenInfo represents token information
type TokenInfo struct {
	// JTI token unique identifier
	JTI string `json:"jti" example:"550e8400-e29b-41d4-a716-446655440004"`
	// Type token type
	Type string `json:"type" example:"access"`
	// IssuedAt token issue time
	IssuedAt time.Time `json:"issued_at" example:"2024-01-01T12:00:00Z"`
	// ExpiresAt token expiration time
	ExpiresAt time.Time `json:"expires_at" example:"2024-01-01T13:00:00Z"`
	// Scope token scope
	Scope []string `json:"scope,omitempty"`
	// Audience token audience
	Audience []string `json:"audience,omitempty"`
}