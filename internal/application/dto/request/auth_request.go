package request

import (
	"fmt"
	"time"

	"github.com/google/uuid"
)

// LoginRequest represents a user login request
type LoginRequest struct {
	// Identifier can be email or username
	Identifier string `json:"identifier" validate:"required,min=3,max=255" example:"user@example.com"`
	// Password for authentication
	Password string `json:"password" validate:"required,min=8,max=128" example:"SecurePassword123!"`
	// RememberMe extends session duration
	RememberMe bool `json:"remember_me" example:"false"`
	// DeviceID for device tracking
	DeviceID string `json:"device_id,omitempty" validate:"omitempty,uuid4" example:"550e8400-e29b-41d4-a716-446655440000"`
	// DeviceType for device categorization
	DeviceType string `json:"device_type,omitempty" validate:"omitempty,oneof=web mobile desktop tablet" example:"web"`
	// DeviceName for user-friendly device identification
	DeviceName string `json:"device_name,omitempty" validate:"omitempty,max=100" example:"Chrome on MacBook Pro"`
	// CaptchaToken for bot protection
	CaptchaToken string `json:"captcha_token,omitempty" validate:"omitempty,min=10" example:"captcha_token_here"`
	// IPAddress for security tracking (usually set by middleware)
	IPAddress string `json:"-"`
	// UserAgent for security tracking (usually set by middleware)
	UserAgent string `json:"-"`
	// Location for security tracking (usually set by middleware)
	Location string `json:"-"`
}

// RegisterRequest represents a user registration request
type RegisterRequest struct {
	// Email address for the new account
	Email string `json:"email" validate:"required,email,max=255" example:"newuser@example.com"`
	// Username for the new account
	Username string `json:"username" validate:"required,min=3,max=50,alphanum" example:"newuser123"`
	// Password for the new account
	Password string `json:"password" validate:"required,min=8,max=128" example:"SecurePassword123!"`
	// PasswordConfirm must match password
	PasswordConfirm string `json:"password_confirm" validate:"required,eqfield=Password" example:"SecurePassword123!"`
	// FirstName of the user
	FirstName string `json:"first_name" validate:"required,min=1,max=50" example:"John"`
	// LastName of the user
	LastName string `json:"last_name" validate:"required,min=1,max=50" example:"Doe"`
	// DateOfBirth for age verification
	DateOfBirth *time.Time `json:"date_of_birth,omitempty" example:"1990-01-01T00:00:00Z"`
	// PhoneNumber for contact and 2FA
	PhoneNumber string `json:"phone_number,omitempty" validate:"omitempty,e164" example:"+1234567890"`
	// Timezone preference
	Timezone string `json:"timezone,omitempty" validate:"omitempty,timezone" example:"America/New_York"`
	// Locale preference
	Locale string `json:"locale,omitempty" validate:"omitempty,locale" example:"en-US"`
	// AcceptTerms indicates acceptance of terms of service
	AcceptTerms bool `json:"accept_terms" validate:"required,eq=true" example:"true"`
	// AcceptPrivacy indicates acceptance of privacy policy
	AcceptPrivacy bool `json:"accept_privacy" validate:"required,eq=true" example:"true"`
	// MarketingConsent for marketing communications
	MarketingConsent bool `json:"marketing_consent" example:"false"`
	// CaptchaToken for bot protection
	CaptchaToken string `json:"captcha_token,omitempty" validate:"omitempty,min=10" example:"captcha_token_here"`
	// InviteToken for invitation-based registration
	InviteToken string `json:"invite_token,omitempty" validate:"omitempty,jwt" example:"eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."`
	// OrganizationID for organization-based registration
	OrganizationID *uuid.UUID `json:"organization_id,omitempty" validate:"omitempty,uuid4" example:"550e8400-e29b-41d4-a716-446655440000"`
	// IPAddress for security tracking (usually set by middleware)
	IPAddress string `json:"-"`
	// UserAgent for security tracking (usually set by middleware)
	UserAgent string `json:"-"`
}

// RefreshTokenRequest represents a token refresh request
type RefreshTokenRequest struct {
	// RefreshToken to exchange for new access token
	RefreshToken string `json:"refresh_token" validate:"required,jwt" example:"eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."`
	// DeviceID for device validation
	DeviceID string `json:"device_id,omitempty" validate:"omitempty,uuid4" example:"550e8400-e29b-41d4-a716-446655440000"`
	// IPAddress for security tracking (usually set by middleware)
	IPAddress string `json:"-"`
	// UserAgent for security tracking (usually set by middleware)
	UserAgent string `json:"-"`
}

// LogoutRequest represents a logout request
type LogoutRequest struct {
	// RefreshToken to invalidate (optional)
	RefreshToken string `json:"refresh_token,omitempty" validate:"omitempty,jwt" example:"eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."`
	// LogoutAll indicates whether to logout from all devices
	LogoutAll bool `json:"logout_all" example:"false"`
	// DeviceID for device-specific logout
	DeviceID string `json:"device_id,omitempty" validate:"omitempty,uuid4" example:"550e8400-e29b-41d4-a716-446655440000"`
}

// VerifyEmailRequest represents an email verification request
type VerifyEmailRequest struct {
	// Token for email verification
	Token string `json:"token" validate:"required,jwt" example:"eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."`
	// Email to verify (optional, can be extracted from token)
	Email string `json:"email,omitempty" validate:"omitempty,email" example:"user@example.com"`
}

// ResendVerificationRequest represents a request to resend verification email
type ResendVerificationRequest struct {
	// Email to resend verification to
	Email string `json:"email" validate:"required,email,max=255" example:"user@example.com"`
	// CaptchaToken for bot protection
	CaptchaToken string `json:"captcha_token,omitempty" validate:"omitempty,min=10" example:"captcha_token_here"`
}

// ForgotPasswordRequest represents a password reset request
type ForgotPasswordRequest struct {
	// Email to send reset link to
	Email string `json:"email" validate:"required,email,max=255" example:"user@example.com"`
	// CaptchaToken for bot protection
	CaptchaToken string `json:"captcha_token,omitempty" validate:"omitempty,min=10" example:"captcha_token_here"`
	// IPAddress for security tracking (usually set by middleware)
	IPAddress string `json:"-"`
	// UserAgent for security tracking (usually set by middleware)
	UserAgent string `json:"-"`
}

// ResetPasswordRequest represents a password reset completion request
type ResetPasswordRequest struct {
	// Token for password reset
	Token string `json:"token" validate:"required,jwt" example:"eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."`
	// NewPassword for the account
	NewPassword string `json:"new_password" validate:"required,min=8,max=128" example:"NewSecurePassword123!"`
	// NewPasswordConfirm must match new password
	NewPasswordConfirm string `json:"new_password_confirm" validate:"required,eqfield=NewPassword" example:"NewSecurePassword123!"`
	// IPAddress for security tracking (usually set by middleware)
	IPAddress string `json:"-"`
	// UserAgent for security tracking (usually set by middleware)
	UserAgent string `json:"-"`
}

// ChangePasswordRequest represents a password change request
type ChangePasswordRequest struct {
	// CurrentPassword for verification
	CurrentPassword string `json:"current_password" validate:"required,min=8,max=128" example:"CurrentPassword123!"`
	// NewPassword for the account
	NewPassword string `json:"new_password" validate:"required,min=8,max=128" example:"NewSecurePassword123!"`
	// NewPasswordConfirm must match new password
	NewPasswordConfirm string `json:"new_password_confirm" validate:"required,eqfield=NewPassword" example:"NewSecurePassword123!"`
}

// TwoFactorSetupRequest represents a 2FA setup request
type TwoFactorSetupRequest struct {
	// Method for 2FA (totp, sms, email)
	Method string `json:"method" validate:"required,oneof=totp sms email" example:"totp"`
	// PhoneNumber for SMS 2FA
	PhoneNumber string `json:"phone_number,omitempty" validate:"omitempty,e164" example:"+1234567890"`
	// Password for verification
	Password string `json:"password" validate:"required,min=8,max=128" example:"CurrentPassword123!"`
}

// TwoFactorVerifyRequest represents a 2FA verification request
type TwoFactorVerifyRequest struct {
	// Code for 2FA verification
	Code string `json:"code" validate:"required,len=6,numeric" example:"123456"`
	// Method used for 2FA
	Method string `json:"method" validate:"required,oneof=totp sms email backup" example:"totp"`
	// RememberDevice for trusted device registration
	RememberDevice bool `json:"remember_device" example:"false"`
}

// TwoFactorDisableRequest represents a 2FA disable request
type TwoFactorDisableRequest struct {
	// Password for verification
	Password string `json:"password" validate:"required,min=8,max=128" example:"CurrentPassword123!"`
	// Code for 2FA verification
	Code string `json:"code" validate:"required,len=6,numeric" example:"123456"`
}

// ValidateRequest validates the request struct
func (r *LoginRequest) Validate() error {
	// Additional custom validation logic can be added here
	return nil
}

// ValidateRequest validates the request struct
func (r *RegisterRequest) Validate() error {
	// Additional custom validation logic can be added here
	if r.Password != r.PasswordConfirm {
		return fmt.Errorf("password confirmation does not match")
	}
	return nil
}

// ValidateRequest validates the request struct
func (r *ResetPasswordRequest) Validate() error {
	// Additional custom validation logic can be added here
	if r.NewPassword != r.NewPasswordConfirm {
		return fmt.Errorf("password confirmation does not match")
	}
	return nil
}

// ValidateRequest validates the request struct
func (r *ChangePasswordRequest) Validate() error {
	// Additional custom validation logic can be added here
	if r.NewPassword != r.NewPasswordConfirm {
		return fmt.Errorf("password confirmation does not match")
	}
	if r.CurrentPassword == r.NewPassword {
		return fmt.Errorf("new password must be different from current password")
	}
	return nil
}
