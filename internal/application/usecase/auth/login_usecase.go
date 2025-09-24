package auth

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/golang-devlab-boilerplate/internal/application/dto/request"
	"github.com/golang-devlab-boilerplate/internal/application/dto/response"
	"github.com/golang-devlab-boilerplate/internal/application/mapper"
	"github.com/golang-devlab-boilerplate/internal/domain/entity"
	"github.com/golang-devlab-boilerplate/internal/domain/repository"
	"github.com/golang-devlab-boilerplate/internal/domain/service"
	"github.com/golang-devlab-boilerplate/internal/domain/valueobject"
	"github.com/golang-devlab-boilerplate/internal/infrastructure/security"
	"github.com/golang-devlab-boilerplate/pkg/errors"
	"github.com/golang-devlab-boilerplate/pkg/logger"
	"github.com/golang-devlab-boilerplate/pkg/metrics"
)

// LoginUseCase handles user login operations
type LoginUseCase struct {
	userRepo       repository.UserRepository
	authService    service.AuthenticationService
	jwtService     security.JWTServiceInterface
	userService    service.UserService
	mapper         *mapper.AuthMapper
	logger         logger.Logger
	metrics        metrics.Metrics
	transactionMgr repository.TransactionManager
}

// NewLoginUseCase creates a new LoginUseCase instance
func NewLoginUseCase(
	userRepo repository.UserRepository,
	authService service.AuthenticationService,
	jwtService security.JWTServiceInterface,
	userService service.UserService,
	mapper *mapper.AuthMapper,
	logger logger.Logger,
	metrics metrics.Metrics,
	transactionMgr repository.TransactionManager,
) *LoginUseCase {
	return &LoginUseCase{
		userRepo:       userRepo,
		authService:    authService,
		jwtService:     jwtService,
		userService:    userService,
		mapper:         mapper,
		logger:         logger,
		metrics:        metrics,
		transactionMgr: transactionMgr,
	}
}

// Execute performs user login with comprehensive security checks
func (uc *LoginUseCase) Execute(ctx context.Context, req *request.LoginRequest) (*response.LoginResponse, error) {
	// Start timing for metrics
	start := time.Now()
	defer func() {
		uc.metrics.RecordAuthenticationDuration(time.Since(start))
	}()

	// Validate request
	if err := req.Validate(); err != nil {
		uc.logger.Error("Login request validation failed", logger.Fields{"error": err.Error()})
		uc.metrics.IncrementAuthenticationFailures("validation_error")
		return nil, errors.NewErrorBuilder().Message("invalid login request").Code("VALIDATION_FAILED").Type(errors.ErrorTypeValidation).Cause(err).Build()
	}

	// Convert request to domain objects
	credentials, deviceInfo, err := uc.mapper.FromLoginRequest(req)
	if err != nil {
		uc.logger.Error("Failed to map login request", logger.Fields{"error": err.Error()})
		uc.metrics.IncrementAuthenticationFailures("mapping_error")
		return nil, errors.NewErrorBuilder().Message("failed to process login request").Code("MAPPING_FAILED").Type(errors.ErrorTypeInternal).Cause(err).Build()
	}

	// Find user by email or username
	var user *entity.User
	uc.logger.Info("Login attempt", logger.Fields{"identifier": credentials.Email, "iden": credentials.Username})
	if credentials.Email != nil {
		user, err = uc.userRepo.GetByEmail(ctx, credentials.Email.String())
	} else {
		user, err = uc.userRepo.GetByUsername(ctx, credentials.Username)
	}

	if err != nil {
		uc.logger.Warn("User not found during login", logger.Fields{"identifier": req.Identifier})
		uc.metrics.IncrementAuthenticationFailures("user_not_found")
		return nil, errors.NewErrorBuilder().Message("invalid credentials").Code("INVALID_CREDENTIALS").Type(errors.ErrorTypeSecurity).Build()
	}

	// Check if user can login (active, not locked, etc.)
	if !user.CanLogin() {
		uc.logger.Warn("User cannot login", logger.Fields{"user_id": user.ID.String(), "status": string(user.Status)})
		uc.metrics.IncrementAuthenticationFailures("account_disabled")
		return nil, errors.NewErrorBuilder().Message("account is not available for login").Code("ACCOUNT_SUSPENDED").Type(errors.ErrorTypeSecurity).Build()
	}

	// Check if account is locked
	if user.IsLocked() {
		lockedUntilStr := ""
		if user.LockedUntil != nil {
			lockedUntilStr = user.LockedUntil.String()
		}
		uc.logger.Warn("Account is locked", logger.Fields{"user_id": user.ID.String(), "locked_until": lockedUntilStr})
		uc.metrics.IncrementAuthenticationFailures("account_locked")
		return nil, errors.NewErrorBuilder().Message("account is temporarily locked").Code("ACCOUNT_LOCKED").Type(errors.ErrorTypeSecurity).Build()
	}

	// Verify password
	if !user.CheckPassword(credentials.Password) {
		// Record failed login attempt
		user.RecordFailedLogin()

		// Update user in database
		if updateErr := uc.userRepo.Update(ctx, user); updateErr != nil {
			uc.logger.Error("Failed to update user after failed login", logger.Fields{"error": updateErr.Error(), "user_id": user.ID.String()})
		}

		uc.logger.Warn("Invalid password during login", logger.Fields{"user_id": user.ID.String()})
		uc.metrics.IncrementAuthenticationFailures("invalid_password")
		return nil, errors.NewErrorBuilder().Message("invalid credentials").Code("INVALID_CREDENTIALS").Type(errors.ErrorTypeSecurity).Build()
	}

	// Check if email verification is required
	if !user.IsEmailVerified() {
		uc.logger.Info("Login attempt with unverified email", logger.Fields{"user_id": user.ID.String()})
		uc.metrics.IncrementAuthenticationFailures("email_not_verified")
		return nil, errors.NewErrorBuilder().Message("email verification required").Code("EMAIL_NOT_VERIFIED").Type(errors.ErrorTypeBusiness).Build()
	}

	// Check if two-factor authentication is required
	requires2FA := user.IsTwoFactorEnabled()
	if requires2FA {
		uc.logger.Info("Two-factor authentication required", logger.Fields{"user_id": user.ID.String()})
		uc.metrics.IncrementAuthenticationFailures("2fa_required")
		return nil, errors.NewErrorBuilder().Message("two-factor authentication required").Code("TWO_FACTOR_REQUIRED").Type(errors.ErrorTypeBusiness).Build()
	}

	// Generate session ID
	sessionID := uuid.New()

	// Create JWT claims
	accessTokenClaims := valueobject.NewJWTClaims(valueobject.JWTClaimsTypeAccess, user.ID, sessionID)
	accessTokenClaims.User = valueobject.UserInfo{
		ID:       user.ID,
		Username: user.Username,
		Email:    user.Email,
	}
	accessTokenClaims.Session = valueobject.SessionInfo{
		SessionID:    sessionID,
		DeviceID:     deviceInfo.DeviceID,
		IPAddress:    deviceInfo.IPAddress,
		UserAgent:    deviceInfo.UserAgent,
		Location:     deviceInfo.Location,
		CreatedAt:    time.Now(),
		LastActivity: time.Now(),
	}
	accessTokenClaims.Roles = user.GetRoleNames()
	accessTokenClaims.Permissions = user.GetPermissionNames()

	refreshTokenClaims := valueobject.NewJWTClaims(valueobject.JWTClaimsTypeRefresh, user.ID, sessionID)
	refreshTokenClaims.User = valueobject.UserInfo{
		ID:       user.ID,
		Username: user.Username,
		Email:    user.Email,
	}
	refreshTokenClaims.Roles = user.GetRoleNames()
	refreshTokenClaims.Permissions = user.GetPermissionNames()

	// Generate tokens
	accessToken, err := uc.jwtService.GenerateAccessToken(ctx, accessTokenClaims)
	if err != nil {
		uc.logger.Error("Failed to generate access token", logger.Fields{"error": err.Error(), "user_id": user.ID.String()})
		uc.metrics.IncrementAuthenticationFailures("token_generation_error")
		return nil, errors.NewErrorBuilder().Message("failed to generate access token").Code("TOKEN_GENERATION_FAILED").Type(errors.ErrorTypeInternal).Cause(err).Build()
	}

	refreshToken, err := uc.jwtService.GenerateRefreshToken(ctx, refreshTokenClaims)
	if err != nil {
		uc.logger.Error("Failed to generate refresh token", logger.Fields{"error": err.Error(), "user_id": user.ID.String()})
		uc.metrics.IncrementAuthenticationFailures("token_generation_error")
		return nil, errors.NewErrorBuilder().Message("failed to generate refresh token").Code("TOKEN_GENERATION_FAILED").Type(errors.ErrorTypeInternal).Cause(err).Build()
	}

	// Execute in transaction
	err = uc.transactionMgr.ExecuteInTransaction(ctx, nil, func(ctx context.Context, tx repository.Transaction) error {
		// Record successful login
		user.RecordSuccessfulLogin(deviceInfo.IPAddress)

		// Update user in database
		if err := uc.userRepo.Update(ctx, user); err != nil {
			return errors.NewErrorBuilder().Message("failed to update user after successful login").Code("DATABASE_UPDATE_FAILED").Type(errors.ErrorTypeInternal).Cause(err).Build()
		}

		// Create session metadata
		sessionMetadata := map[string]interface{}{
			"ip_address": deviceInfo.IPAddress,
			"user_agent": deviceInfo.UserAgent,
			"location":   deviceInfo.Location,
		}

		// Store session information
		_, err := uc.authService.CreateSession(ctx, user.ID, deviceInfo.DeviceID, sessionMetadata)
		if err != nil {
			return errors.NewErrorBuilder().Message("failed to create session").Code("SESSION_CREATION_FAILED").Type(errors.ErrorTypeInternal).Cause(err).Build()
		}

		return nil
	})

	if err != nil {
		uc.logger.Error("Failed to complete login transaction", logger.Fields{"error": err.Error(), "user_id": user.ID.String()})
		uc.metrics.IncrementAuthenticationFailures("transaction_error")
		return nil, errors.NewErrorBuilder().Message("failed to complete login").Code("LOGIN_TRANSACTION_FAILED").Type(errors.ErrorTypeInternal).Cause(err).Build()
	}

	// Get user permissions and roles
	permissions := user.GetPermissionNames()
	roles := user.GetRoleNames()

	// Determine available two-factor methods
	twoFactorMethods := []string{}
	if user.IsTwoFactorEnabled() {
		twoFactorMethods = append(twoFactorMethods, "totp")
	}

	// Get token TTL values
	accessTTL := time.Hour * 1       // Default 1 hour
	refreshTTL := time.Hour * 24 * 7 // Default 7 days

	// Create response
	response := uc.mapper.ToLoginResponse(
		accessToken,
		refreshToken,
		accessTTL,
		refreshTTL,
		user,
		sessionID,
		deviceInfo,
		requires2FA,
		twoFactorMethods,
		permissions,
		roles,
	)

	// Log successful login
	uc.logger.Info("User logged in successfully", logger.Fields{
		"user_id":    user.ID.String(),
		"username":   user.Username,
		"session_id": sessionID.String(),
		"device_id":  deviceInfo.DeviceID,
		"ip_address": deviceInfo.IPAddress,
	})

	// Record metrics
	uc.metrics.IncrementAuthenticationSuccesses()
	uc.metrics.RecordActiveSession(user.ID, sessionID)

	return response, nil
}

// LoginUseCaseInterface defines the contract for login use case
type LoginUseCaseInterface interface {
	Execute(ctx context.Context, req *request.LoginRequest) (*response.LoginResponse, error)
}

// Ensure LoginUseCase implements the interface
var _ LoginUseCaseInterface = (*LoginUseCase)(nil)
