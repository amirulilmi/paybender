package validator

import (
	"reflect"
	"regexp"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"

	"github.com/golang-devlab-boilerplate/internal/domain/errors"
	"github.com/golang-devlab-boilerplate/pkg/logger"
)

// AuthValidator provides authentication-specific validation functionality
type AuthValidator struct {
	httpValidator *HTTPValidator
	logger        logger.Logger
}

// AuthValidationConfig holds authentication validator configuration
type AuthValidationConfig struct {
	PasswordMinLength     int      `json:"password_min_length"`
	PasswordMaxLength     int      `json:"password_max_length"`
	UsernameMinLength     int      `json:"username_min_length"`
	UsernameMaxLength     int      `json:"username_max_length"`
	AllowedEmailDomains   []string `json:"allowed_email_domains"`
	BlockedEmailDomains   []string `json:"blocked_email_domains"`
	RequireStrongPassword bool     `json:"require_strong_password"`
	AllowSocialLogin      bool     `json:"allow_social_login"`
	MaxLoginAttempts      int      `json:"max_login_attempts"`
	TokenExpiryMinutes    int      `json:"token_expiry_minutes"`
}

// LoginRequest represents login request validation
type LoginRequest struct {
	Email      string `json:"email" validate:"required,email,max=255" binding:"required"`
	Password   string `json:"password" validate:"required,min=8,max=128" binding:"required"`
	RememberMe bool   `json:"remember_me" validate:"omitempty"`
	DeviceID   string `json:"device_id" validate:"omitempty,uuid4"`
	IPAddress  string `json:"ip_address" validate:"omitempty,ipaddr"`
	UserAgent  string `json:"user_agent" validate:"omitempty,max=500"`
}

// RegisterRequest represents registration request validation
type RegisterRequest struct {
	Email           string `json:"email" validate:"required,email,max=255" binding:"required"`
	Password        string `json:"password" validate:"required,password,min=8,max=128" binding:"required"`
	ConfirmPassword string `json:"confirm_password" validate:"required,eqfield=Password" binding:"required"`
	Username        string `json:"username" validate:"required,username,min=3,max=50" binding:"required"`
	FirstName       string `json:"first_name" validate:"required,alpha,min=2,max=50" binding:"required"`
	LastName        string `json:"last_name" validate:"required,alpha,min=2,max=50" binding:"required"`
	PhoneNumber     string `json:"phone_number" validate:"omitempty,e164"`
	DateOfBirth     string `json:"date_of_birth" validate:"omitempty,datetime=2006-01-02"`
	CountryCode     string `json:"country_code" validate:"omitempty,countrycode"`
	LanguageCode    string `json:"language_code" validate:"omitempty,langcode"`
	Timezone        string `json:"timezone" validate:"omitempty,timezone"`
	AcceptTerms     bool   `json:"accept_terms" validate:"required,eq=true" binding:"required"`
	AcceptPrivacy   bool   `json:"accept_privacy" validate:"required,eq=true" binding:"required"`
	MarketingEmails bool   `json:"marketing_emails" validate:"omitempty"`
	ReferralCode    string `json:"referral_code" validate:"omitempty,alphanum,len=8"`
	DeviceID        string `json:"device_id" validate:"omitempty,uuid4"`
	IPAddress       string `json:"ip_address" validate:"omitempty,ipaddr"`
	UserAgent       string `json:"user_agent" validate:"omitempty,max=500"`
}

// ForgotPasswordRequest represents forgot password request validation
type ForgotPasswordRequest struct {
	Email     string `json:"email" validate:"required,email,max=255" binding:"required"`
	IPAddress string `json:"ip_address" validate:"omitempty,ipaddr"`
	UserAgent string `json:"user_agent" validate:"omitempty,max=500"`
}

// ResetPasswordRequest represents reset password request validation
type ResetPasswordRequest struct {
	Token           string `json:"token" validate:"required,jwt" binding:"required"`
	Password        string `json:"password" validate:"required,password,min=8,max=128" binding:"required"`
	ConfirmPassword string `json:"confirm_password" validate:"required,eqfield=Password" binding:"required"`
	IPAddress       string `json:"ip_address" validate:"omitempty,ipaddr"`
	UserAgent       string `json:"user_agent" validate:"omitempty,max=500"`
}

// ChangePasswordRequest represents change password request validation
type ChangePasswordRequest struct {
	CurrentPassword string `json:"current_password" validate:"required,min=8,max=128" binding:"required"`
	NewPassword     string `json:"new_password" validate:"required,password,min=8,max=128" binding:"required"`
	ConfirmPassword string `json:"confirm_password" validate:"required,eqfield=NewPassword" binding:"required"`
	IPAddress       string `json:"ip_address" validate:"omitempty,ipaddr"`
	UserAgent       string `json:"user_agent" validate:"omitempty,max=500"`
}

// VerifyEmailRequest represents email verification request validation
type VerifyEmailRequest struct {
	Token     string `json:"token" validate:"required,jwt" binding:"required"`
	Code      string `json:"code" validate:"required,numeric,len=6" binding:"required"`
	IPAddress string `json:"ip_address" validate:"omitempty,ipaddr"`
	UserAgent string `json:"user_agent" validate:"omitempty,max=500"`
}

// ResendVerificationRequest represents resend verification request validation
type ResendVerificationRequest struct {
	Email     string `json:"email" validate:"required,email,max=255" binding:"required"`
	IPAddress string `json:"ip_address" validate:"omitempty,ipaddr"`
	UserAgent string `json:"user_agent" validate:"omitempty,max=500"`
}

// RefreshTokenRequest represents refresh token request validation
type RefreshTokenRequest struct {
	RefreshToken string `json:"refresh_token" validate:"required,jwt" binding:"required"`
	DeviceID     string `json:"device_id" validate:"omitempty,uuid4"`
	IPAddress    string `json:"ip_address" validate:"omitempty,ipaddr"`
	UserAgent    string `json:"user_agent" validate:"omitempty,max=500"`
}

// LogoutRequest represents logout request validation
type LogoutRequest struct {
	RefreshToken string `json:"refresh_token" validate:"omitempty,jwt"`
	DeviceID     string `json:"device_id" validate:"omitempty,uuid4"`
	LogoutAll    bool   `json:"logout_all" validate:"omitempty"`
	IPAddress    string `json:"ip_address" validate:"omitempty,ipaddr"`
	UserAgent    string `json:"user_agent" validate:"omitempty,max=500"`
}

// TwoFactorSetupRequest represents 2FA setup request validation
type TwoFactorSetupRequest struct {
	Method    string `json:"method" validate:"required,oneof=totp sms email" binding:"required"`
	Password  string `json:"password" validate:"required,min=8,max=128" binding:"required"`
	IPAddress string `json:"ip_address" validate:"omitempty,ipaddr"`
	UserAgent string `json:"user_agent" validate:"omitempty,max=500"`
}

// TwoFactorVerifyRequest represents 2FA verification request validation
type TwoFactorVerifyRequest struct {
	Code      string `json:"code" validate:"required,numeric,len=6" binding:"required"`
	Method    string `json:"method" validate:"required,oneof=totp sms email backup" binding:"required"`
	IPAddress string `json:"ip_address" validate:"omitempty,ipaddr"`
	UserAgent string `json:"user_agent" validate:"omitempty,max=500"`
}

// TwoFactorDisableRequest represents 2FA disable request validation
type TwoFactorDisableRequest struct {
	Password  string `json:"password" validate:"required,min=8,max=128" binding:"required"`
	Code      string `json:"code" validate:"required,numeric,len=6" binding:"required"`
	IPAddress string `json:"ip_address" validate:"omitempty,ipaddr"`
	UserAgent string `json:"user_agent" validate:"omitempty,max=500"`
}

// SocialLoginRequest represents social login request validation
type SocialLoginRequest struct {
	Provider    string `json:"provider" validate:"required,oneof=google facebook github apple twitter linkedin" binding:"required"`
	AccessToken string `json:"access_token" validate:"required,min=10" binding:"required"`
	IDToken     string `json:"id_token" validate:"omitempty,jwt"`
	State       string `json:"state" validate:"omitempty,alphanum,max=64"`
	RedirectURI string `json:"redirect_uri" validate:"omitempty,url"`
	DeviceID    string `json:"device_id" validate:"omitempty,uuid4"`
	IPAddress   string `json:"ip_address" validate:"omitempty,ipaddr"`
	UserAgent   string `json:"user_agent" validate:"omitempty,max=500"`
}

// APIKeyCreateRequest represents API key creation request validation
type APIKeyCreateRequest struct {
	Name        string    `json:"name" validate:"required,min=3,max=100" binding:"required"`
	Description string    `json:"description" validate:"omitempty,max=500"`
	Scopes      []string  `json:"scopes" validate:"required,min=1,dive,oneof=read write admin" binding:"required"`
	ExpiresAt   time.Time `json:"expires_at" validate:"omitempty,gtfield=CreatedAt"`
	IPWhitelist []string  `json:"ip_whitelist" validate:"omitempty,dive,ipaddr"`
	Password    string    `json:"password" validate:"required,min=8,max=128" binding:"required"`
	IPAddress   string    `json:"ip_address" validate:"omitempty,ipaddr"`
	UserAgent   string    `json:"user_agent" validate:"omitempty,max=500"`
}

// APIKeyRevokeRequest represents API key revocation request validation
type APIKeyRevokeRequest struct {
	KeyID     string `json:"key_id" validate:"required,uuid4" binding:"required"`
	Password  string `json:"password" validate:"required,min=8,max=128" binding:"required"`
	IPAddress string `json:"ip_address" validate:"omitempty,ipaddr"`
	UserAgent string `json:"user_agent" validate:"omitempty,max=500"`
}

// SessionListRequest represents session list request validation
type SessionListRequest struct {
	Page      int    `json:"page" validate:"omitempty,min=1" form:"page"`
	PageSize  int    `json:"page_size" validate:"omitempty,min=1,max=100" form:"page_size"`
	Active    *bool  `json:"active" validate:"omitempty" form:"active"`
	DeviceID  string `json:"device_id" validate:"omitempty,uuid4" form:"device_id"`
	IPAddress string `json:"ip_address" validate:"omitempty,ipaddr" form:"ip_address"`
}

// SessionRevokeRequest represents session revocation request validation
type SessionRevokeRequest struct {
	SessionID string `json:"session_id" validate:"required,uuid4" binding:"required"`
	Password  string `json:"password" validate:"required,min=8,max=128" binding:"required"`
	IPAddress string `json:"ip_address" validate:"omitempty,ipaddr"`
	UserAgent string `json:"user_agent" validate:"omitempty,max=500"`
}

// NewAuthValidator creates a new authentication validator instance
func NewAuthValidator(httpValidator *HTTPValidator, config *AuthValidationConfig, logger logger.Logger) *AuthValidator {
	if config == nil {
		config = &AuthValidationConfig{
			PasswordMinLength:     8,
			PasswordMaxLength:     128,
			UsernameMinLength:     3,
			UsernameMaxLength:     50,
			AllowedEmailDomains:   []string{},
			BlockedEmailDomains:   []string{"tempmail.org", "10minutemail.com", "guerrillamail.com"},
			RequireStrongPassword: true,
			AllowSocialLogin:      true,
			MaxLoginAttempts:      5,
			TokenExpiryMinutes:    60,
		}
	}

	authValidator := &AuthValidator{
		httpValidator: httpValidator,
		logger:        logger,
	}

	// Register authentication-specific validation rules
	authValidator.registerAuthRules(config)

	return authValidator
}

// ValidateLogin validates login request
func (av *AuthValidator) ValidateLogin(c *gin.Context) (*LoginRequest, *ValidationResult) {
	req := &LoginRequest{}
	result := av.httpValidator.ValidateJSON(c, req)

	if !result.Valid {
		return nil, result
	}

	// Additional authentication-specific validations
	av.validateLoginSecurity(req, result)

	return req, result
}

// ValidateRegister validates registration request
func (av *AuthValidator) ValidateRegister(c *gin.Context) (*RegisterRequest, *ValidationResult) {
	req := &RegisterRequest{}
	result := av.httpValidator.ValidateJSON(c, req)

	if !result.Valid {
		return nil, result
	}

	// Additional registration-specific validations
	av.validateRegistrationSecurity(req, result)

	return req, result
}

// ValidateForgotPassword validates forgot password request
func (av *AuthValidator) ValidateForgotPassword(c *gin.Context) (*ForgotPasswordRequest, *ValidationResult) {
	req := &ForgotPasswordRequest{}
	result := av.httpValidator.ValidateJSON(c, req)

	if !result.Valid {
		return nil, result
	}

	// Additional forgot password validations
	av.validateForgotPasswordSecurity(req, result)

	return req, result
}

// ValidateResetPassword validates reset password request
func (av *AuthValidator) ValidateResetPassword(c *gin.Context) (*ResetPasswordRequest, *ValidationResult) {
	req := &ResetPasswordRequest{}
	result := av.httpValidator.ValidateJSON(c, req)

	if !result.Valid {
		return nil, result
	}

	// Additional reset password validations
	av.validateResetPasswordSecurity(req, result)

	return req, result
}

// ValidateChangePassword validates change password request
func (av *AuthValidator) ValidateChangePassword(c *gin.Context) (*ChangePasswordRequest, *ValidationResult) {
	req := &ChangePasswordRequest{}
	result := av.httpValidator.ValidateJSON(c, req)

	if !result.Valid {
		return nil, result
	}

	// Additional change password validations
	av.validateChangePasswordSecurity(req, result)

	return req, result
}

// ValidateVerifyEmail validates email verification request
func (av *AuthValidator) ValidateVerifyEmail(c *gin.Context) (*VerifyEmailRequest, *ValidationResult) {
	req := &VerifyEmailRequest{}
	result := av.httpValidator.ValidateJSON(c, req)

	if !result.Valid {
		return nil, result
	}

	// Additional email verification validations
	av.validateVerifyEmailSecurity(req, result)

	return req, result
}

// ValidateResendVerification validates resend verification request
func (av *AuthValidator) ValidateResendVerification(c *gin.Context) (*ResendVerificationRequest, *ValidationResult) {
	req := &ResendVerificationRequest{}
	result := av.httpValidator.ValidateJSON(c, req)

	if !result.Valid {
		return nil, result
	}

	// Additional resend verification validations
	av.validateResendVerificationSecurity(req, result)

	return req, result
}

// ValidateRefreshToken validates refresh token request
func (av *AuthValidator) ValidateRefreshToken(c *gin.Context) (*RefreshTokenRequest, *ValidationResult) {
	req := &RefreshTokenRequest{}
	result := av.httpValidator.ValidateJSON(c, req)

	if !result.Valid {
		return nil, result
	}

	// Additional refresh token validations
	av.validateRefreshTokenSecurity(req, result)

	return req, result
}

// ValidateLogout validates logout request
func (av *AuthValidator) ValidateLogout(c *gin.Context) (*LogoutRequest, *ValidationResult) {
	req := &LogoutRequest{}
	result := av.httpValidator.ValidateJSON(c, req)

	if !result.Valid {
		return nil, result
	}

	// Additional logout validations
	av.validateLogoutSecurity(req, result)

	return req, result
}

// ValidateTwoFactorSetup validates 2FA setup request
func (av *AuthValidator) ValidateTwoFactorSetup(c *gin.Context) (*TwoFactorSetupRequest, *ValidationResult) {
	req := &TwoFactorSetupRequest{}
	result := av.httpValidator.ValidateJSON(c, req)

	if !result.Valid {
		return nil, result
	}

	// Additional 2FA setup validations
	av.validateTwoFactorSetupSecurity(req, result)

	return req, result
}

// ValidateTwoFactorVerify validates 2FA verification request
func (av *AuthValidator) ValidateTwoFactorVerify(c *gin.Context) (*TwoFactorVerifyRequest, *ValidationResult) {
	req := &TwoFactorVerifyRequest{}
	result := av.httpValidator.ValidateJSON(c, req)

	if !result.Valid {
		return nil, result
	}

	// Additional 2FA verification validations
	av.validateTwoFactorVerifySecurity(req, result)

	return req, result
}

// ValidateTwoFactorDisable validates 2FA disable request
func (av *AuthValidator) ValidateTwoFactorDisable(c *gin.Context) (*TwoFactorDisableRequest, *ValidationResult) {
	req := &TwoFactorDisableRequest{}
	result := av.httpValidator.ValidateJSON(c, req)

	if !result.Valid {
		return nil, result
	}

	// Additional 2FA disable validations
	av.validateTwoFactorDisableSecurity(req, result)

	return req, result
}

// ValidateSocialLogin validates social login request
func (av *AuthValidator) ValidateSocialLogin(c *gin.Context) (*SocialLoginRequest, *ValidationResult) {
	req := &SocialLoginRequest{}
	result := av.httpValidator.ValidateJSON(c, req)

	if !result.Valid {
		return nil, result
	}

	// Additional social login validations
	av.validateSocialLoginSecurity(req, result)

	return req, result
}

// ValidateAPIKeyCreate validates API key creation request
func (av *AuthValidator) ValidateAPIKeyCreate(c *gin.Context) (*APIKeyCreateRequest, *ValidationResult) {
	req := &APIKeyCreateRequest{}
	result := av.httpValidator.ValidateJSON(c, req)

	if !result.Valid {
		return nil, result
	}

	// Additional API key creation validations
	av.validateAPIKeyCreateSecurity(req, result)

	return req, result
}

// ValidateAPIKeyRevoke validates API key revocation request
func (av *AuthValidator) ValidateAPIKeyRevoke(c *gin.Context) (*APIKeyRevokeRequest, *ValidationResult) {
	req := &APIKeyRevokeRequest{}
	result := av.httpValidator.ValidateJSON(c, req)

	if !result.Valid {
		return nil, result
	}

	// Additional API key revocation validations
	av.validateAPIKeyRevokeSecurity(req, result)

	return req, result
}

// ValidateSessionList validates session list request
func (av *AuthValidator) ValidateSessionList(c *gin.Context) (*SessionListRequest, *ValidationResult) {
	req := &SessionListRequest{}
	result := av.httpValidator.ValidateQuery(c, req)

	if !result.Valid {
		return nil, result
	}

	// Set defaults
	if req.Page == 0 {
		req.Page = 1
	}
	if req.PageSize == 0 {
		req.PageSize = 20
	}

	return req, result
}

// ValidateSessionRevoke validates session revocation request
func (av *AuthValidator) ValidateSessionRevoke(c *gin.Context) (*SessionRevokeRequest, *ValidationResult) {
	req := &SessionRevokeRequest{}
	result := av.httpValidator.ValidateJSON(c, req)

	if !result.Valid {
		return nil, result
	}

	// Additional session revocation validations
	av.validateSessionRevokeSecurity(req, result)

	return req, result
}

// registerAuthRules registers authentication-specific validation rules
func (av *AuthValidator) registerAuthRules(config *AuthValidationConfig) {
	// Register email domain validation
	av.httpValidator.RegisterCustomRule(CustomValidationRule{
		Tag:         "allowed_email_domain",
		Func:        av.validateAllowedEmailDomain(config.AllowedEmailDomains),
		Message:     "Email domain is not allowed",
		Description: "Validates that email domain is in allowed list",
	})

	// Register blocked email domain validation
	av.httpValidator.RegisterCustomRule(CustomValidationRule{
		Tag:         "blocked_email_domain",
		Func:        av.validateBlockedEmailDomain(config.BlockedEmailDomains),
		Message:     "Email domain is blocked",
		Description: "Validates that email domain is not in blocked list",
	})

	// Register password similarity validation
	av.httpValidator.RegisterCustomRule(CustomValidationRule{
		Tag:         "password_not_similar",
		Func:        av.validatePasswordNotSimilar,
		Message:     "Password is too similar to other fields",
		Description: "Validates that password is not similar to username or email",
	})

	// Register common password validation
	av.httpValidator.RegisterCustomRule(CustomValidationRule{
		Tag:         "password_not_common",
		Func:        av.validatePasswordNotCommon,
		Message:     "Password is too common",
		Description: "Validates that password is not in common passwords list",
	})

	// Register referral code validation
	av.httpValidator.RegisterCustomRule(CustomValidationRule{
		Tag:         "referral_code",
		Func:        av.validateReferralCode,
		Message:     "Invalid referral code format",
		Description: "Validates referral code format",
	})
}

// Security validation methods

// validateLoginSecurity performs additional security validations for login
func (av *AuthValidator) validateLoginSecurity(req *LoginRequest, result *ValidationResult) {
	// Validate email format more strictly
	if !IsValidEmail(req.Email) {
		result.Errors = append(result.Errors, errors.ValidationFieldError{
			Field:   "email",
			Message: "Invalid email format",
			Constraints: []errors.ValidationConstraint{{
				Type:    errors.ValidationTypeFormat,
				Field:   "email",
				Message: "Invalid email format",
				Code:    "FIELD_INVALID_EMAIL",
			}},
		})
	}

	// Validate password length
	if len(req.Password) < 8 || len(req.Password) > 128 {
		result.Errors = append(result.Errors, errors.ValidationFieldError{
			Field:   "password",
			Message: "Password must be between 8 and 128 characters",
			Constraints: []errors.ValidationConstraint{{
				Type:     errors.ValidationTypeLength,
				Field:    "password",
				Message:  "Password length is invalid",
				Code:     "FIELD_INVALID_LENGTH",
				Expected: "8-128 characters",
			}},
		})
	}

	// Update validation result
	result.Valid = len(result.Errors) == 0
	result.ErrorCount = len(result.Errors)
}

// validateRegistrationSecurity performs additional security validations for registration
func (av *AuthValidator) validateRegistrationSecurity(req *RegisterRequest, result *ValidationResult) {
	// Validate email format more strictly
	if !IsValidEmail(req.Email) {
		result.Errors = append(result.Errors, errors.ValidationFieldError{
			Field:   "email",
			Message: "Invalid email format",
			Constraints: []errors.ValidationConstraint{{
				Type:    errors.ValidationTypeFormat,
				Field:   "email",
				Message: "Invalid email format",
				Code:    "FIELD_INVALID_EMAIL",
			}},
		})
	}

	// Validate password confirmation
	if req.Password != req.ConfirmPassword {
		result.Errors = append(result.Errors, errors.ValidationFieldError{
			Field:   "confirm_password",
			Message: "Password confirmation does not match",
			Constraints: []errors.ValidationConstraint{{
				Type:    errors.ValidationTypePattern,
				Field:   "confirm_password",
				Message: "Password confirmation does not match",
				Code:    "FIELD_NOT_MATCHING",
			}},
		})
	}

	// Validate username uniqueness format
	if !av.isValidUsernameFormat(req.Username) {
		result.Errors = append(result.Errors, errors.ValidationFieldError{
			Field:   "username",
			Message: "Username contains invalid characters",
			Constraints: []errors.ValidationConstraint{{
				Type:    errors.ValidationTypePattern,
				Field:   "username",
				Message: "Username format is invalid",
				Code:    "FIELD_INVALID_USERNAME",
			}},
		})
	}

	// Validate age if date of birth is provided
	if req.DateOfBirth != "" {
		if !av.isValidAge(req.DateOfBirth) {
			result.Errors = append(result.Errors, errors.ValidationFieldError{
				Field:   "date_of_birth",
				Message: "Must be at least 13 years old",
				Constraints: []errors.ValidationConstraint{{
					Type:    errors.ValidationTypeRange,
					Field:   "date_of_birth",
					Message: "Age requirement not met",
					Code:    "FIELD_INVALID_AGE",
				}},
			})
		}
	}

	// Update validation result
	result.Valid = len(result.Errors) == 0
	result.ErrorCount = len(result.Errors)
}

// validateForgotPasswordSecurity performs additional security validations for forgot password
func (av *AuthValidator) validateForgotPasswordSecurity(req *ForgotPasswordRequest, result *ValidationResult) {
	// Validate email format more strictly
	if !IsValidEmail(req.Email) {
		result.Errors = append(result.Errors, errors.ValidationFieldError{
			Field:   "email",
			Message: "Invalid email format",
			Constraints: []errors.ValidationConstraint{{
				Type:    errors.ValidationTypeFormat,
				Field:   "email",
				Message: "Invalid email format",
				Code:    "FIELD_INVALID_EMAIL",
			}},
		})
	}

	// Update validation result
	result.Valid = len(result.Errors) == 0
	result.ErrorCount = len(result.Errors)
}

// validateResetPasswordSecurity performs additional security validations for reset password
func (av *AuthValidator) validateResetPasswordSecurity(req *ResetPasswordRequest, result *ValidationResult) {
	// Validate password confirmation
	if req.Password != req.ConfirmPassword {
		result.Errors = append(result.Errors, errors.ValidationFieldError{
			Field:   "confirm_password",
			Message: "Password confirmation does not match",
			Constraints: []errors.ValidationConstraint{{
				Type:    errors.ValidationTypePattern,
				Field:   "confirm_password",
				Message: "Password confirmation does not match",
				Code:    "FIELD_NOT_MATCHING",
			}},
		})
	}

	// Update validation result
	result.Valid = len(result.Errors) == 0
	result.ErrorCount = len(result.Errors)
}

// validateChangePasswordSecurity performs additional security validations for change password
func (av *AuthValidator) validateChangePasswordSecurity(req *ChangePasswordRequest, result *ValidationResult) {
	// Validate password confirmation
	if req.NewPassword != req.ConfirmPassword {
		result.Errors = append(result.Errors, errors.ValidationFieldError{
			Field:   "confirm_password",
			Message: "Password confirmation does not match",
			Constraints: []errors.ValidationConstraint{{
				Type:    errors.ValidationTypePattern,
				Field:   "confirm_password",
				Message: "Password confirmation does not match",
				Code:    "FIELD_NOT_MATCHING",
			}},
		})
	}

	// Validate that new password is different from current
	if req.CurrentPassword == req.NewPassword {
		result.Errors = append(result.Errors, errors.ValidationFieldError{
			Field:   "new_password",
			Message: "New password must be different from current password",
			Constraints: []errors.ValidationConstraint{{
				Type:    errors.ValidationTypePattern,
				Field:   "new_password",
				Message: "New password must be different",
				Code:    "FIELD_SAME_AS_CURRENT",
			}},
		})
	}

	// Update validation result
	result.Valid = len(result.Errors) == 0
	result.ErrorCount = len(result.Errors)
}

// validateVerifyEmailSecurity performs additional security validations for email verification
func (av *AuthValidator) validateVerifyEmailSecurity(req *VerifyEmailRequest, result *ValidationResult) {
	// Validate verification code format
	if !av.isValidVerificationCode(req.Code) {
		result.Errors = append(result.Errors, errors.ValidationFieldError{
			Field:   "code",
			Message: "Invalid verification code format",
			Constraints: []errors.ValidationConstraint{{
				Type:    errors.ValidationTypeFormat,
				Field:   "code",
				Message: "Invalid verification code",
				Code:    "FIELD_INVALID_CODE",
			}},
		})
	}

	// Update validation result
	result.Valid = len(result.Errors) == 0
	result.ErrorCount = len(result.Errors)
}

// validateResendVerificationSecurity performs additional security validations for resend verification
func (av *AuthValidator) validateResendVerificationSecurity(req *ResendVerificationRequest, result *ValidationResult) {
	// Validate email format more strictly
	if !IsValidEmail(req.Email) {
		result.Errors = append(result.Errors, errors.ValidationFieldError{
			Field:   "email",
			Message: "Invalid email format",
			Constraints: []errors.ValidationConstraint{{
				Type:    errors.ValidationTypeFormat,
				Field:   "email",
				Message: "Invalid email format",
				Code:    "FIELD_INVALID_EMAIL",
			}},
		})
	}

	// Update validation result
	result.Valid = len(result.Errors) == 0
	result.ErrorCount = len(result.Errors)
}

// validateRefreshTokenSecurity performs additional security validations for refresh token
func (av *AuthValidator) validateRefreshTokenSecurity(req *RefreshTokenRequest, result *ValidationResult) {
	// Additional token format validation can be added here
	// Update validation result
	result.Valid = len(result.Errors) == 0
	result.ErrorCount = len(result.Errors)
}

// validateLogoutSecurity performs additional security validations for logout
func (av *AuthValidator) validateLogoutSecurity(req *LogoutRequest, result *ValidationResult) {
	// Additional logout validation can be added here
	// Update validation result
	result.Valid = len(result.Errors) == 0
	result.ErrorCount = len(result.Errors)
}

// validateTwoFactorSetupSecurity performs additional security validations for 2FA setup
func (av *AuthValidator) validateTwoFactorSetupSecurity(req *TwoFactorSetupRequest, result *ValidationResult) {
	// Additional 2FA setup validation can be added here
	// Update validation result
	result.Valid = len(result.Errors) == 0
	result.ErrorCount = len(result.Errors)
}

// validateTwoFactorVerifySecurity performs additional security validations for 2FA verification
func (av *AuthValidator) validateTwoFactorVerifySecurity(req *TwoFactorVerifyRequest, result *ValidationResult) {
	// Validate 2FA code format
	if !av.isValidTwoFactorCode(req.Code) {
		result.Errors = append(result.Errors, errors.ValidationFieldError{
			Field:   "code",
			Message: "Invalid 2FA code format",
			Constraints: []errors.ValidationConstraint{{
				Type:    errors.ValidationTypeFormat,
				Field:   "code",
				Message: "Invalid 2FA code",
				Code:    "FIELD_INVALID_2FA_CODE",
			}},
		})
	}

	// Update validation result
	result.Valid = len(result.Errors) == 0
	result.ErrorCount = len(result.Errors)
}

// validateTwoFactorDisableSecurity performs additional security validations for 2FA disable
func (av *AuthValidator) validateTwoFactorDisableSecurity(req *TwoFactorDisableRequest, result *ValidationResult) {
	// Validate 2FA code format
	if !av.isValidTwoFactorCode(req.Code) {
		result.Errors = append(result.Errors, errors.ValidationFieldError{
			Field:   "code",
			Message: "Invalid 2FA code format",
			Constraints: []errors.ValidationConstraint{{
				Type:    errors.ValidationTypeFormat,
				Field:   "code",
				Message: "Invalid 2FA code",
				Code:    "FIELD_INVALID_2FA_CODE",
			}},
		})
	}

	// Update validation result
	result.Valid = len(result.Errors) == 0
	result.ErrorCount = len(result.Errors)
}

// validateSocialLoginSecurity performs additional security validations for social login
func (av *AuthValidator) validateSocialLoginSecurity(req *SocialLoginRequest, result *ValidationResult) {
	// Validate access token format
	if len(req.AccessToken) < 10 {
		result.Errors = append(result.Errors, errors.ValidationFieldError{
			Field:   "access_token",
			Message: "Access token is too short",
			Constraints: []errors.ValidationConstraint{{
				Type:    errors.ValidationTypeLength,
				Field:   "access_token",
				Message: "Access token length is invalid",
				Code:    "FIELD_TOO_SHORT",
			}},
		})
	}

	// Update validation result
	result.Valid = len(result.Errors) == 0
	result.ErrorCount = len(result.Errors)
}

// validateAPIKeyCreateSecurity performs additional security validations for API key creation
func (av *AuthValidator) validateAPIKeyCreateSecurity(req *APIKeyCreateRequest, result *ValidationResult) {
	// Validate scopes
	if len(req.Scopes) == 0 {
		result.Errors = append(result.Errors, errors.ValidationFieldError{
			Field:   "scopes",
			Message: "At least one scope is required",
			Constraints: []errors.ValidationConstraint{{
				Type:    errors.ValidationTypeRequired,
				Field:   "scopes",
				Message: "Scopes are required",
				Code:    "FIELD_REQUIRED",
			}},
		})
	}

	// Update validation result
	result.Valid = len(result.Errors) == 0
	result.ErrorCount = len(result.Errors)
}

// validateAPIKeyRevokeSecurity performs additional security validations for API key revocation
func (av *AuthValidator) validateAPIKeyRevokeSecurity(req *APIKeyRevokeRequest, result *ValidationResult) {
	// Additional API key revocation validation can be added here
	// Update validation result
	result.Valid = len(result.Errors) == 0
	result.ErrorCount = len(result.Errors)
}

// validateSessionRevokeSecurity performs additional security validations for session revocation
func (av *AuthValidator) validateSessionRevokeSecurity(req *SessionRevokeRequest, result *ValidationResult) {
	// Additional session revocation validation can be added here
	// Update validation result
	result.Valid = len(result.Errors) == 0
	result.ErrorCount = len(result.Errors)
}

// Custom validation rule functions

// validateAllowedEmailDomain creates a validator for allowed email domains
func (av *AuthValidator) validateAllowedEmailDomain(allowedDomains []string) validator.Func {
	return func(fl validator.FieldLevel) bool {
		if len(allowedDomains) == 0 {
			return true // No restrictions
		}

		email := fl.Field().String()
		parts := strings.Split(email, "@")
		if len(parts) != 2 {
			return false
		}

		domain := strings.ToLower(parts[1])
		for _, allowedDomain := range allowedDomains {
			if domain == strings.ToLower(allowedDomain) {
				return true
			}
		}

		return false
	}
}

// validateBlockedEmailDomain creates a validator for blocked email domains
func (av *AuthValidator) validateBlockedEmailDomain(blockedDomains []string) validator.Func {
	return func(fl validator.FieldLevel) bool {
		email := fl.Field().String()
		parts := strings.Split(email, "@")
		if len(parts) != 2 {
			return false
		}

		domain := strings.ToLower(parts[1])
		for _, blockedDomain := range blockedDomains {
			if domain == strings.ToLower(blockedDomain) {
				return false // Domain is blocked
			}
		}

		return true // Domain is not blocked
	}
}

// validatePasswordNotSimilar validates that password is not similar to other fields
func (av *AuthValidator) validatePasswordNotSimilar(fl validator.FieldLevel) bool {
	password := strings.ToLower(fl.Field().String())

	// Get the parent struct
	parent := fl.Parent()
	if !parent.IsValid() {
		return true
	}

	// Check against email field
	if emailField := parent.FieldByName("Email"); emailField.IsValid() && emailField.Kind() == reflect.String {
		email := strings.ToLower(emailField.String())
		emailParts := strings.Split(email, "@")
		if len(emailParts) > 0 && av.isSimilar(password, emailParts[0]) {
			return false
		}
	}

	// Check against username field
	if usernameField := parent.FieldByName("Username"); usernameField.IsValid() && usernameField.Kind() == reflect.String {
		username := strings.ToLower(usernameField.String())
		if av.isSimilar(password, username) {
			return false
		}
	}

	return true
}

// validatePasswordNotCommon validates that password is not in common passwords list
func (av *AuthValidator) validatePasswordNotCommon(fl validator.FieldLevel) bool {
	password := strings.ToLower(fl.Field().String())

	// Common passwords list (subset for brevity)
	commonPasswords := map[string]bool{
		"password":   true,
		"123456":     true,
		"123456789":  true,
		"qwerty":     true,
		"abc123":     true,
		"password1":  true,
		"admin":      true,
		"letmein":    true,
		"welcome":    true,
		"monkey":     true,
		"dragon":     true,
		"master":     true,
		"shadow":     true,
		"superman":   true,
		"michael":    true,
		"football":   true,
		"baseball":   true,
		"basketball": true,
		"soccer":     true,
		"princess":   true,
		"sunshine":   true,
		"iloveyou":   true,
		"trustno1":   true,
		"starwars":   true,
	}

	return !commonPasswords[password]
}

// validateReferralCode validates referral code format
func (av *AuthValidator) validateReferralCode(fl validator.FieldLevel) bool {
	code := fl.Field().String()
	if code == "" {
		return true // Optional field
	}

	// Referral code should be 8 alphanumeric characters
	regex := regexp.MustCompile(`^[A-Z0-9]{8}$`)
	return regex.MatchString(strings.ToUpper(code))
}

// Helper methods

// isValidUsernameFormat validates username format
func (av *AuthValidator) isValidUsernameFormat(username string) bool {
	// Username should be 3-50 characters, alphanumeric with underscores and hyphens
	if len(username) < 3 || len(username) > 50 {
		return false
	}

	regex := regexp.MustCompile(`^[a-zA-Z0-9_-]+$`)
	return regex.MatchString(username)
}

// isValidAge validates that user is at least 13 years old
func (av *AuthValidator) isValidAge(dateOfBirth string) bool {
	dob, err := time.Parse("2006-01-02", dateOfBirth)
	if err != nil {
		return false
	}

	now := time.Now()
	age := now.Year() - dob.Year()

	// Adjust if birthday hasn't occurred this year
	if now.YearDay() < dob.YearDay() {
		age--
	}

	return age >= 13
}

// isValidVerificationCode validates verification code format
func (av *AuthValidator) isValidVerificationCode(code string) bool {
	// Verification code should be 6 digits
	regex := regexp.MustCompile(`^[0-9]{6}$`)
	return regex.MatchString(code)
}

// isValidTwoFactorCode validates 2FA code format
func (av *AuthValidator) isValidTwoFactorCode(code string) bool {
	// 2FA code should be 6 digits
	regex := regexp.MustCompile(`^[0-9]{6}$`)
	return regex.MatchString(code)
}

// isSimilar checks if two strings are similar (basic implementation)
func (av *AuthValidator) isSimilar(str1, str2 string) bool {
	if len(str1) == 0 || len(str2) == 0 {
		return false
	}

	// Simple similarity check: if one string contains the other
	return strings.Contains(str1, str2) || strings.Contains(str2, str1)
}

// GetHTTPValidator returns the underlying HTTP validator
func (av *AuthValidator) GetHTTPValidator() *HTTPValidator {
	return av.httpValidator
}

// GetValidationErrors converts ValidationResult to domain validation error
func (av *AuthValidator) GetValidationErrors(result *ValidationResult) *errors.ValidationError {
	return av.httpValidator.GetValidationErrors(result)
}
