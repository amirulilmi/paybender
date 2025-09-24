package auth

import (
	"context"
	"time"

	"github.com/golang-devlab-boilerplate/internal/application/dto/request"
	"github.com/golang-devlab-boilerplate/internal/application/dto/response"
	"github.com/golang-devlab-boilerplate/internal/application/mapper"
	"github.com/golang-devlab-boilerplate/internal/domain/repository"
	"github.com/golang-devlab-boilerplate/internal/domain/service"
	"github.com/golang-devlab-boilerplate/internal/infrastructure/security"
	"github.com/golang-devlab-boilerplate/pkg/errors"
	"github.com/golang-devlab-boilerplate/pkg/logger"
	"github.com/golang-devlab-boilerplate/pkg/metrics"
)

// RefreshTokenUseCase handles JWT token refresh operations
type RefreshTokenUseCase struct {
	userRepo       repository.UserRepository
	authService    service.AuthenticationService
	jwtService     security.JWTServiceInterface
	mapper         *mapper.AuthMapper
	logger         logger.Logger
	metrics        metrics.Metrics
	transactionMgr repository.TransactionManager
}

// NewRefreshTokenUseCase creates a new RefreshTokenUseCase instance
func NewRefreshTokenUseCase(
	userRepo repository.UserRepository,
	authService service.AuthenticationService,
	jwtService security.JWTServiceInterface,
	mapper *mapper.AuthMapper,
	logger logger.Logger,
	metrics metrics.Metrics,
	transactionMgr repository.TransactionManager,
) *RefreshTokenUseCase {
	return &RefreshTokenUseCase{
		userRepo:       userRepo,
		authService:    authService,
		jwtService:     jwtService,
		mapper:         mapper,
		logger:         logger,
		metrics:        metrics,
		transactionMgr: transactionMgr,
	}
}

// Execute performs JWT token refresh with validation and new token generation
func (uc *RefreshTokenUseCase) Execute(ctx context.Context, req *request.RefreshTokenRequest) (*response.RefreshTokenResponse, error) {
	// Start timing for metrics
	start := time.Now()
	defer func() {
		uc.metrics.RecordAuthenticationDuration(time.Since(start))
	}()

	// Validate refresh token
	if req.RefreshToken == "" {
		uc.logger.Warn("Empty refresh token provided", logger.Fields{})
		uc.metrics.IncrementAuthenticationFailures("empty_refresh_token")
		return nil, errors.NewErrorBuilder().
			Message("refresh token is required").
			Code("AUTH_REFRESH_TOKEN_REQUIRED").
			Type(errors.ErrorTypeValidation).
			Build()
	}

	// Parse token to get JTI for blacklist check
	tokenClaims, err := uc.jwtService.ParseTokenWithoutValidation(ctx, req.RefreshToken)
	if err != nil {
		uc.logger.Warn("Failed to parse refresh token", logger.Fields{"error": err})
		uc.metrics.IncrementAuthenticationFailures("invalid_token_format")
		return nil, errors.NewErrorBuilder().
			Message("invalid refresh token format").
			Code("AUTH_INVALID_TOKEN_FORMAT").
			Type(errors.ErrorTypeValidation).
			Cause(err).
			Build()
	}

	// Check if refresh token is blacklisted
	if tokenClaims.ID != "" {
		blacklisted, err := uc.jwtService.IsTokenBlacklisted(ctx, tokenClaims.ID)
		if err != nil {
			uc.logger.Warn("Failed to check token blacklist", logger.Fields{"error": err})
		}
		if blacklisted {
			uc.logger.Warn("Blacklisted refresh token used", logger.Fields{"jti": tokenClaims.ID})
			uc.metrics.IncrementAuthenticationFailures("blacklisted_token")
			return nil, errors.NewErrorBuilder().
				Message("refresh token is invalid").
				Code("AUTH_TOKEN_BLACKLISTED").
				Type(errors.ErrorTypeAuthentication).
				Build()
		}
	}

	// Validate and parse the refresh token
	claims, err := uc.jwtService.ValidateToken(ctx, req.RefreshToken)
	if err != nil {
		uc.logger.Warn("Invalid refresh token", logger.Fields{"error": err, "token_prefix": req.RefreshToken[:10]})
		uc.metrics.IncrementAuthenticationFailures("invalid_refresh_token")
		return nil, errors.NewErrorBuilder().
			Message("invalid refresh token").
			Code("AUTH_INVALID_REFRESH_TOKEN").
			Type(errors.ErrorTypeAuthentication).
			Cause(err).
			Build()
	}

	// Get user to verify existence and status
	user, err := uc.userRepo.GetByID(ctx, claims.GetUserID())
	if err != nil {
		uc.logger.Warn("User not found during token refresh", logger.Fields{"user_id": claims.GetUserID(), "error": err})
		uc.metrics.IncrementAuthenticationFailures("user_not_found")
		return nil, errors.NewErrorBuilder().
			Message("user not found").
			Code("USER_NOT_FOUND").
			Type(errors.ErrorTypeBusiness).
			Cause(err).
			Build()
	}

	// Check if user can login (active, not locked, etc.)
	if !user.CanLogin() {
		uc.logger.Warn("User cannot login during token refresh", logger.Fields{
			"user_id": user.ID,
			"status":  user.Status,
			"locked":  user.IsLocked(),
		})
		uc.metrics.IncrementAuthenticationFailures("user_cannot_login")
		return nil, errors.NewErrorBuilder().
			Message("user account is not active").
			Code("USER_ACCOUNT_INACTIVE").
			Type(errors.ErrorTypeBusiness).
			Build()
	}

	// Use JWT service to refresh the tokens
	newAccessToken, newRefreshToken, err := uc.jwtService.RefreshAccessToken(ctx, req.RefreshToken)
	if err != nil {
		uc.logger.Error("Token refresh failed", logger.Fields{"error": err, "user_id": user.ID})
		uc.metrics.IncrementAuthenticationFailures("refresh_failed")
		return nil, errors.NewErrorBuilder().
			Message("failed to refresh token").
			Code("AUTH_TOKEN_REFRESH_FAILED").
			Type(errors.ErrorTypeInternal).
			Cause(err).
			Build()
	}

	// Calculate token TTLs (using standard durations)
	accessTTL := 15 * time.Minute  // Standard access token TTL
	refreshTTL := 7 * 24 * time.Hour // Standard refresh token TTL

	// Create device info from request
	deviceInfo := &mapper.DeviceInfo{
		DeviceID:  req.DeviceID,
		IPAddress: req.IPAddress,
		UserAgent: req.UserAgent,
	}

	// Create response using mapper
	response := uc.mapper.ToRefreshTokenResponse(
		newAccessToken,
		newRefreshToken,
		accessTTL,
		refreshTTL,
		user,
		claims.GetSessionID(),
		deviceInfo,
	)

	// Log successful token refresh
	uc.logger.Info("Token refreshed successfully", logger.Fields{
		"user_id":    user.ID,
		"username":   user.Username,
		"session_id": claims.GetSessionID(),
		"device_id":  req.DeviceID,
		"ip_address": req.IPAddress,
	})

	// Record metrics
	uc.metrics.IncrementAuthenticationSuccesses()
	uc.metrics.RecordActiveSession(user.ID, claims.GetSessionID())

	return response, nil
}

// RefreshTokenUseCaseInterface defines the contract for refresh token use case
type RefreshTokenUseCaseInterface interface {
	Execute(ctx context.Context, req *request.RefreshTokenRequest) (*response.RefreshTokenResponse, error)
}

// Ensure RefreshTokenUseCase implements the interface
var _ RefreshTokenUseCaseInterface = (*RefreshTokenUseCase)(nil)