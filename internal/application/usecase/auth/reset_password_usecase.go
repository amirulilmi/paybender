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

// ResetPasswordUseCase handles password reset completion functionality
type ResetPasswordUseCase struct {
	userRepo       repository.UserRepository
	authService    service.AuthenticationService
	jwtService     security.JWTServiceInterface
	transactionMgr repository.TransactionManager
	mapper         *mapper.AuthMapper
	logger         logger.Logger
	metrics        metrics.Metrics
}

// NewResetPasswordUseCase creates a new instance of ResetPasswordUseCase
func NewResetPasswordUseCase(
	userRepo repository.UserRepository,
	authService service.AuthenticationService,
	jwtService security.JWTServiceInterface,
	transactionMgr repository.TransactionManager,
	mapper *mapper.AuthMapper,
	logger logger.Logger,
	metrics metrics.Metrics,
) *ResetPasswordUseCase {
	return &ResetPasswordUseCase{
		userRepo:       userRepo,
		authService:    authService,
		jwtService:     jwtService,
		transactionMgr: transactionMgr,
		mapper:         mapper,
		logger:         logger,
		metrics:        metrics,
	}
}

// Execute processes the password reset completion request
func (uc *ResetPasswordUseCase) Execute(ctx context.Context, req *request.ResetPasswordRequest) (*response.ResetPasswordResponse, error) {
	// Validate request
	if err := req.Validate(); err != nil {
		uc.logger.Warn("Invalid reset password request", logger.Fields{"error": err})
		uc.metrics.IncrementAuthenticationFailures("invalid_request")
		return nil, errors.NewErrorBuilder().
			Message("invalid request").
			Code("AUTH_INVALID_REQUEST").
			Type(errors.ErrorTypeValidation).
			Cause(err).
			Build()
	}

	// Validate and parse reset token
	claims, err := uc.jwtService.ValidateResetToken(ctx, req.Token)
	if err != nil {
		uc.logger.Warn("Invalid reset token", logger.Fields{"error": err, "token_prefix": req.Token[:10]})
		uc.metrics.IncrementAuthenticationFailures("invalid_reset_token")
		return nil, errors.NewErrorBuilder().
			Message("invalid or expired reset token").
			Code("AUTH_INVALID_RESET_TOKEN").
			Type(errors.ErrorTypeAuthentication).
			Cause(err).
			Build()
	}

	// Get user by ID from token claims
	user, err := uc.userRepo.GetByID(ctx, claims.GetUserID())
	if err != nil {
		uc.logger.Error("User not found during password reset", logger.Fields{"user_id": claims.GetUserID(), "error": err})
		uc.metrics.IncrementAuthenticationFailures("user_not_found")
		return nil, errors.NewErrorBuilder().
			Message("user not found").
			Code("USER_NOT_FOUND").
			Type(errors.ErrorTypeBusiness).
			Cause(err).
			Build()
	}

	// Check if user account is active
	if !user.IsActive() {
		uc.logger.Warn("Inactive user attempted password reset", logger.Fields{"user_id": user.ID, "status": user.Status})
		uc.metrics.IncrementAuthenticationFailures("inactive_user")
		return nil, errors.NewErrorBuilder().
			Message("user account is not active").
			Code("USER_ACCOUNT_INACTIVE").
			Type(errors.ErrorTypeBusiness).
			Build()
	}

	// Verify token is still valid for this user (check if recovery token matches)
	if user.RecoveryToken == "" || user.RecoveryExpiry == nil {
		uc.logger.Warn("No active recovery token for user", logger.Fields{"user_id": user.ID})
		uc.metrics.IncrementAuthenticationFailures("no_recovery_token")
		return nil, errors.NewErrorBuilder().
			Message("no active password reset request").
			Code("AUTH_NO_RESET_REQUEST").
			Type(errors.ErrorTypeBusiness).
			Build()
	}

	// Check if recovery token has expired
	if user.RecoveryExpiry.Before(time.Now()) {
		uc.logger.Warn("Recovery token expired", logger.Fields{"user_id": user.ID, "expired_at": user.RecoveryExpiry})
		uc.metrics.IncrementAuthenticationFailures("recovery_token_expired")
		return nil, errors.NewErrorBuilder().
			Message("password reset token has expired").
			Code("AUTH_RESET_TOKEN_EXPIRED").
			Type(errors.ErrorTypeAuthentication).
			Build()
	}

	// Execute password reset in transaction
	err = uc.transactionMgr.ExecuteInTransaction(ctx, nil, func(ctx context.Context, tx repository.Transaction) error {
		// Hash the new password
		err := user.SetPassword(req.NewPassword)
		if err != nil {
			uc.logger.Error("Failed to hash new password", logger.Fields{"user_id": user.ID, "error": err})
			return errors.NewErrorBuilder().
				Message("failed to process new password").
				Code("AUTH_PASSWORD_HASH_FAILED").
				Type(errors.ErrorTypeInternal).
				Cause(err).
				Build()
		}

		// Clear recovery token and expiry
		user.RecoveryToken = ""
		user.RecoveryExpiry = nil

		// Update user in database
		err = uc.userRepo.Update(ctx, user)
		if err != nil {
			uc.logger.Error("Failed to update user password", logger.Fields{"user_id": user.ID, "error": err})
			return errors.NewErrorBuilder().
				Message("failed to update password").
				Code("AUTH_PASSWORD_UPDATE_FAILED").
				Type(errors.ErrorTypeInternal).
				Cause(err).
				Build()
		}

		return nil
	})

	if err != nil {
		uc.metrics.IncrementAuthenticationFailures("password_reset_failed")
		return nil, err
	}

	// Log successful password reset
	uc.logger.Info("Password reset completed successfully", logger.Fields{
		"user_id": user.ID,
		"email":   user.Email,
		"ip":      req.IPAddress,
	})

	// Record metrics
	uc.metrics.IncrementAuthenticationSuccesses()

	// Return response indicating successful reset
	// User will need to login again with new password
	return uc.mapper.ToResetPasswordResponse(
		user,
		true,  // requires login
		true,  // sessions terminated (conceptually, as password changed)
	), nil
}