package mapper

import (
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/golang-devlab-boilerplate/internal/application/dto/request"
	"github.com/golang-devlab-boilerplate/internal/application/dto/response"
	"github.com/golang-devlab-boilerplate/internal/domain/entity"
	"github.com/golang-devlab-boilerplate/internal/domain/valueobject"
)

// AuthMapper handles mapping between domain entities and DTOs for authentication
type AuthMapper struct{}

// NewAuthMapper creates a new AuthMapper instance
func NewAuthMapper() *AuthMapper {
	return &AuthMapper{}
}

// ToLoginResponse converts domain entities to login response DTO
func (m *AuthMapper) ToLoginResponse(
	accessToken, refreshToken string,
	accessTTL, refreshTTL time.Duration,
	user *entity.User,
	sessionID uuid.UUID,
	deviceInfo *DeviceInfo,
	requires2FA bool,
	twoFactorMethods []string,
	permissions, roles []string,
) *response.LoginResponse {
	return &response.LoginResponse{
		AccessToken:        accessToken,
		RefreshToken:       refreshToken,
		TokenType:          "Bearer",
		ExpiresIn:          int64(accessTTL.Seconds()),
		RefreshExpiresIn:   int64(refreshTTL.Seconds()),
		User:               m.ToUserInfo(user),
		Session:            m.ToSessionInfo(sessionID, deviceInfo, time.Now(), time.Now().Add(accessTTL)),
		RequiresTwoFactor:  requires2FA,
		TwoFactorMethods:   twoFactorMethods,
		IsFirstLogin:       user.LastLoginAt == nil,
		MustChangePassword: user.IsPasswordExpired(90 * 24 * time.Hour), // 90 days
		Permissions:        permissions,
		Roles:              roles,
	}
}

// ToRegisterResponse converts domain entities to register response DTO
func (m *AuthMapper) ToRegisterResponse(
	user *entity.User,
	requiresEmailVerification bool,
	requiresAdminApproval bool,
	verificationEmailSent bool,
	nextSteps []string,
) *response.RegisterResponse {
	message := "Registration successful."
	if requiresEmailVerification {
		message += " Please check your email for verification."
	}
	if requiresAdminApproval {
		message += " Your account is pending admin approval."
	}

	return &response.RegisterResponse{
		Message:                   message,
		User:                      m.ToUserInfo(user),
		RequiresEmailVerification: requiresEmailVerification,
		RequiresAdminApproval:     requiresAdminApproval,
		VerificationEmailSent:     verificationEmailSent,
		NextSteps:                 nextSteps,
	}
}

// ToRefreshTokenResponse converts domain entities to refresh token response DTO
func (m *AuthMapper) ToRefreshTokenResponse(
	accessToken, refreshToken string,
	accessTTL, refreshTTL time.Duration,
	user *entity.User,
	sessionID uuid.UUID,
	deviceInfo *DeviceInfo,
) *response.RefreshTokenResponse {
	response := &response.RefreshTokenResponse{
		AccessToken: accessToken,
		TokenType:   "Bearer",
		ExpiresIn:   int64(accessTTL.Seconds()),
	}

	if refreshToken != "" {
		response.RefreshToken = refreshToken
		response.RefreshExpiresIn = int64(refreshTTL.Seconds())
	}

	if user != nil {
		response.User = m.ToUserInfo(user)
	}

	if deviceInfo != nil {
		response.Session = m.ToSessionInfo(sessionID, deviceInfo, time.Now(), time.Now().Add(accessTTL))
	}

	return response
}

// ToLogoutResponse converts logout result to response DTO
func (m *AuthMapper) ToLogoutResponse(loggedOutDevices, loggedOutSessions int) *response.LogoutResponse {
	return &response.LogoutResponse{
		Message:           "Successfully logged out",
		LoggedOutDevices:  loggedOutDevices,
		LoggedOutSessions: loggedOutSessions,
	}
}

// ToVerifyEmailResponse converts domain entities to verify email response DTO
func (m *AuthMapper) ToVerifyEmailResponse(
	user *entity.User,
	isAccountActivated bool,
	nextSteps []string,
) *response.VerifyEmailResponse {
	return &response.VerifyEmailResponse{
		Message:            "Email successfully verified",
		User:               m.ToUserInfo(user),
		IsAccountActivated: isAccountActivated,
		NextSteps:          nextSteps,
	}
}

// ToResendVerificationResponse converts result to resend verification response DTO
func (m *AuthMapper) ToResendVerificationResponse(
	emailSent bool,
	expiresAt time.Time,
	rateLimitInfo *RateLimitInfo,
) *response.ResendVerificationResponse {
	return &response.ResendVerificationResponse{
		Message:       "Verification email sent successfully",
		EmailSent:     emailSent,
		ExpiresAt:     expiresAt,
		RateLimitInfo: m.ToRateLimitInfo(rateLimitInfo),
	}
}

// ToForgotPasswordResponse converts result to forgot password response DTO
func (m *AuthMapper) ToForgotPasswordResponse(
	emailSent bool,
	expiresAt time.Time,
	rateLimitInfo *RateLimitInfo,
) *response.ForgotPasswordResponse {
	return &response.ForgotPasswordResponse{
		Message:       "Password reset email sent successfully",
		EmailSent:     emailSent,
		ExpiresAt:     expiresAt,
		RateLimitInfo: m.ToRateLimitInfo(rateLimitInfo),
	}
}

// ToResetPasswordResponse converts domain entities to reset password response DTO
func (m *AuthMapper) ToResetPasswordResponse(
	user *entity.User,
	requiresLogin bool,
	sessionsTerminated bool,
) *response.ResetPasswordResponse {
	return &response.ResetPasswordResponse{
		Message:            "Password reset successfully",
		User:               m.ToUserInfo(user),
		RequiresLogin:      requiresLogin,
		SessionsTerminated: sessionsTerminated,
	}
}

// ToChangePasswordResponse converts result to change password response DTO
func (m *AuthMapper) ToChangePasswordResponse(
	requiresReauth bool,
	sessionsTerminated bool,
) *response.ChangePasswordResponse {
	return &response.ChangePasswordResponse{
		Message:            "Password changed successfully",
		RequiresReauth:     requiresReauth,
		SessionsTerminated: sessionsTerminated,
	}
}

// ToUserInfo converts domain user entity to user info DTO
func (m *AuthMapper) ToUserInfo(user *entity.User) *response.UserInfo {
	if user == nil {
		return nil
	}

	return &response.UserInfo{
		ID:                 user.ID,
		Email:              user.Email,
		Username:           user.Username,
		FirstName:          user.Profile.FirstName,
		LastName:           user.Profile.LastName,
		FullName:           user.GetFullName(),
		Avatar:             user.Profile.Avatar,
		IsEmailVerified:    user.IsEmailVerified(),
		IsPhoneVerified:    user.Profile.Phone != "",
		IsTwoFactorEnabled: user.IsTwoFactorEnabled(),
		IsActive:           user.IsActive(),
		AccountType:        string(user.Type),
		Timezone:           user.Preferences.Timezone,
		Locale:             user.Preferences.Language,
		CreatedAt:          user.CreatedAt,
		UpdatedAt:          user.UpdatedAt,
		LastLoginAt:        user.LastLoginAt,
		OrganizationID:     nil, // Not available in current User entity
	}
}

// ToSessionInfo converts session data to session info DTO
func (m *AuthMapper) ToSessionInfo(
	sessionID uuid.UUID,
	deviceInfo *DeviceInfo,
	createdAt, expiresAt time.Time,
) *response.SessionInfo {
	if deviceInfo == nil {
		return &response.SessionInfo{
			ID:        sessionID,
			CreatedAt: createdAt,
			ExpiresAt: expiresAt,
		}
	}

	return &response.SessionInfo{
		ID:              sessionID,
		DeviceID:        deviceInfo.DeviceID,
		DeviceType:      deviceInfo.DeviceType,
		DeviceName:      deviceInfo.DeviceName,
		IPAddress:       deviceInfo.IPAddress,
		Location:        deviceInfo.Location,
		UserAgent:       deviceInfo.UserAgent,
		CreatedAt:       createdAt,
		ExpiresAt:       expiresAt,
		LastActivityAt:  createdAt,
		IsRemembered:    deviceInfo.IsRemembered,
		IsTrustedDevice: deviceInfo.IsTrustedDevice,
	}
}

// ToRateLimitInfo converts rate limit data to rate limit info DTO
func (m *AuthMapper) ToRateLimitInfo(rateLimitInfo *RateLimitInfo) *response.RateLimitInfo {
	if rateLimitInfo == nil {
		return nil
	}

	return &response.RateLimitInfo{
		Limit:      rateLimitInfo.Limit,
		Remaining:  rateLimitInfo.Remaining,
		ResetAt:    rateLimitInfo.ResetAt,
		RetryAfter: rateLimitInfo.RetryAfter,
	}
}

// FromLoginRequest converts login request DTO to domain value objects
func (m *AuthMapper) FromLoginRequest(req *request.LoginRequest) (*LoginCredentials, *DeviceInfo, error) {
	if req == nil {
		return nil, nil, fmt.Errorf("login request cannot be nil")
	}

	// Parse email if identifier looks like an email
	var email *valueobject.Email
	var username string

	if emailVO, err := valueobject.NewEmail(req.Identifier); err == nil {
		email = emailVO
	} else {
		username = req.Identifier
	}

	credentials := &LoginCredentials{
		Email:      email,
		Username:   username,
		Password:   req.Password,
		RememberMe: req.RememberMe,
	}

	deviceInfo := &DeviceInfo{
		DeviceID:        req.DeviceID,
		DeviceType:      req.DeviceType,
		DeviceName:      req.DeviceName,
		IPAddress:       req.IPAddress,
		UserAgent:       req.UserAgent,
		Location:        req.Location,
		IsRemembered:    req.RememberMe,
		IsTrustedDevice: false, // Will be determined by the service
	}

	return credentials, deviceInfo, nil
}

// FromRegisterRequest converts register request DTO to domain value objects
func (m *AuthMapper) FromRegisterRequest(req *request.RegisterRequest) (*RegistrationData, error) {
	if req == nil {
		return nil, fmt.Errorf("register request cannot be nil")
	}

	email, err := valueobject.NewEmail(req.Email)
	if err != nil {
		return nil, fmt.Errorf("invalid email: %w", err)
	}

	registrationData := &RegistrationData{
		Email:            email,
		Username:         req.Username,
		Password:         req.Password,
		FirstName:        req.FirstName,
		LastName:         req.LastName,
		DateOfBirth:      req.DateOfBirth,
		PhoneNumber:      req.PhoneNumber,
		Timezone:         req.Timezone,
		Locale:           req.Locale,
		AcceptTerms:      req.AcceptTerms,
		AcceptPrivacy:    req.AcceptPrivacy,
		MarketingConsent: req.MarketingConsent,
		InviteToken:      req.InviteToken,
		OrganizationID:   req.OrganizationID,
		IPAddress:        req.IPAddress,
		UserAgent:        req.UserAgent,
	}

	return registrationData, nil
}

// FromRefreshTokenRequest converts refresh token request DTO to domain value objects
func (m *AuthMapper) FromRefreshTokenRequest(req *request.RefreshTokenRequest) (*RefreshTokenData, error) {
	if req == nil {
		return nil, fmt.Errorf("refresh token request cannot be nil")
	}

	return &RefreshTokenData{
		RefreshToken: req.RefreshToken,
		DeviceID:     req.DeviceID,
		IPAddress:    req.IPAddress,
		UserAgent:    req.UserAgent,
	}, nil
}

// FromLogoutRequest converts logout request DTO to domain value objects
func (m *AuthMapper) FromLogoutRequest(req *request.LogoutRequest) *LogoutData {
	if req == nil {
		return &LogoutData{}
	}

	return &LogoutData{
		RefreshToken: req.RefreshToken,
		LogoutAll:    req.LogoutAll,
		DeviceID:     req.DeviceID,
	}
}

// FromVerifyEmailRequest converts verify email request DTO to domain value objects
func (m *AuthMapper) FromVerifyEmailRequest(req *request.VerifyEmailRequest) (*EmailVerificationData, error) {
	if req == nil {
		return nil, fmt.Errorf("verify email request cannot be nil")
	}

	var email *valueobject.Email
	if req.Email != "" {
		var err error
		email, err = valueobject.NewEmail(req.Email)
		if err != nil {
			return nil, fmt.Errorf("invalid email: %w", err)
		}
	}

	return &EmailVerificationData{
		Token: req.Token,
		Email: email,
	}, nil
}

// FromForgotPasswordRequest converts forgot password request DTO to domain value objects
func (m *AuthMapper) FromForgotPasswordRequest(req *request.ForgotPasswordRequest) (*PasswordResetRequestData, error) {
	if req == nil {
		return nil, fmt.Errorf("forgot password request cannot be nil")
	}

	email, err := valueobject.NewEmail(req.Email)
	if err != nil {
		return nil, fmt.Errorf("invalid email: %w", err)
	}

	return &PasswordResetRequestData{
		Email:     email,
		IPAddress: req.IPAddress,
		UserAgent: req.UserAgent,
	}, nil
}

// FromResetPasswordRequest converts reset password request DTO to domain value objects
func (m *AuthMapper) FromResetPasswordRequest(req *request.ResetPasswordRequest) (*PasswordResetData, error) {
	if req == nil {
		return nil, fmt.Errorf("reset password request cannot be nil")
	}

	return &PasswordResetData{
		Token:       req.Token,
		NewPassword: req.NewPassword,
		IPAddress:   req.IPAddress,
		UserAgent:   req.UserAgent,
	}, nil
}

// Domain value objects for mapping

// LoginCredentials represents login credentials
type LoginCredentials struct {
	Email      *valueobject.Email
	Username   string
	Password   string
	RememberMe bool
}

// RegistrationData represents registration data
type RegistrationData struct {
	Email            *valueobject.Email
	Username         string
	Password         string
	FirstName        string
	LastName         string
	DateOfBirth      *time.Time
	PhoneNumber      string
	Timezone         string
	Locale           string
	AcceptTerms      bool
	AcceptPrivacy    bool
	MarketingConsent bool
	InviteToken      string
	OrganizationID   *uuid.UUID
	IPAddress        string
	UserAgent        string
}

// RefreshTokenData represents refresh token data
type RefreshTokenData struct {
	RefreshToken string
	DeviceID     string
	IPAddress    string
	UserAgent    string
}

// LogoutData represents logout data
type LogoutData struct {
	RefreshToken string
	LogoutAll    bool
	DeviceID     string
}

// EmailVerificationData represents email verification data
type EmailVerificationData struct {
	Token string
	Email *valueobject.Email
}

// PasswordResetRequestData represents password reset request data
type PasswordResetRequestData struct {
	Email     *valueobject.Email
	IPAddress string
	UserAgent string
}

// PasswordResetData represents password reset data
type PasswordResetData struct {
	Token       string
	NewPassword string
	IPAddress   string
	UserAgent   string
}

// DeviceInfo represents device information
type DeviceInfo struct {
	DeviceID        string
	DeviceType      string
	DeviceName      string
	IPAddress       string
	UserAgent       string
	Location        string
	IsRemembered    bool
	IsTrustedDevice bool
}

// RateLimitInfo represents rate limiting information
type RateLimitInfo struct {
	Limit      int
	Remaining  int
	ResetAt    time.Time
	RetryAfter int
}
