package auth

import (
	"context"
	"time"

	"github.com/golang-devlab-boilerplate/internal/application/dto/request"
	"github.com/golang-devlab-boilerplate/internal/application/dto/response"
	"github.com/golang-devlab-boilerplate/internal/application/mapper"
	"github.com/golang-devlab-boilerplate/internal/domain/entity"
	"github.com/golang-devlab-boilerplate/internal/domain/errors"
	"github.com/golang-devlab-boilerplate/internal/domain/repository"
	"github.com/golang-devlab-boilerplate/pkg/logger"
)

// VerifyEmailUseCase handles email verification logic
type VerifyEmailUseCase struct {
	userRepo       repository.UserRepository
	transactionMgr repository.TransactionManager
	mapper         *mapper.AuthMapper
	logger         logger.Logger
}

// NewVerifyEmailUseCase creates a new verify email use case
func NewVerifyEmailUseCase(
	userRepo repository.UserRepository,
	transactionMgr repository.TransactionManager,
	mapper *mapper.AuthMapper,
	logger logger.Logger,
) *VerifyEmailUseCase {
	return &VerifyEmailUseCase{
		userRepo:       userRepo,
		transactionMgr: transactionMgr,
		mapper:         mapper,
		logger:         logger,
	}
}

// Execute processes email verification
func (uc *VerifyEmailUseCase) Execute(ctx context.Context, request *request.VerifyEmailRequest) (*response.VerifyEmailResponse, error) {
	// Basic token validation (non-empty)
	if request.Token == "" {
		uc.logger.Error("Empty verification token provided", logger.Fields{})
		return nil, errors.NewValidationError("EMPTY_TOKEN", "Verification token is required")
	}

	// Find user by email if provided, otherwise we'll need to search by token
	var user *entity.User
	var err error
	if request.Email != "" {
		user, err = uc.userRepo.GetByEmail(ctx, request.Email)
		if err != nil {
			uc.logger.Error("User not found with email", logger.Fields{"error": err.Error()})
			return nil, errors.NewBusinessError("USER_NOT_FOUND", "User not found")
		}

		// Verify the token matches
		if user.EmailVerifyToken != request.Token {
			uc.logger.Error("Token mismatch", logger.Fields{"user_id": user.ID.String()})
			return nil, errors.NewValidationError("INVALID_TOKEN", "Invalid verification token")
		}
	} else {
		// If no email provided, we need to find user by token (this would require a custom query)
		// For now, return an error asking for email
		return nil, errors.NewValidationError("EMAIL_REQUIRED", "Email is required for verification")
	}

	// Check if email is already verified
	if user.EmailVerified {
		uc.logger.Info("Email already verified", logger.Fields{"user_id": user.ID.String()})
		isAccountActivated := user.Status == entity.UserStatusActive
		nextSteps := []string{"Your email is already verified"}
		if isAccountActivated {
			nextSteps = append(nextSteps, "You can log in to your account")
		}
		return uc.mapper.ToVerifyEmailResponse(user, isAccountActivated, nextSteps), nil
	}

	// Check if token has expired
	if user.EmailVerifyExpiry != nil && time.Now().After(*user.EmailVerifyExpiry) {
		uc.logger.Error("Verification token expired", logger.Fields{"user_id": user.ID.String()})
		return nil, errors.NewValidationError("TOKEN_EXPIRED", "Verification token has expired")
	}

	// Execute the verification in a transaction
	err = uc.transactionMgr.ExecuteInTransaction(ctx, nil, func(ctx context.Context, tx repository.Transaction) error {
		// Mark email as verified
		user.EmailVerified = true
		user.EmailVerifyToken = ""
		user.EmailVerifyExpiry = nil
		user.Status = entity.UserStatusActive
		user.UpdatedAt = time.Now()

		// Update user in repository
		if err := uc.userRepo.Update(ctx, user); err != nil {
			uc.logger.Error("Failed to update user", logger.Fields{"user_id": user.ID.String(), "error": err.Error()})
			return errors.NewInfrastructureError("UPDATE_FAILED", "Failed to verify email")
		}

		return nil
	})

	if err != nil {
		uc.logger.Error("Transaction failed", logger.Fields{"error": err.Error()})
		return nil, err
	}

	// Log successful verification
	uc.logger.Info("Email verified successfully", logger.Fields{
		"user_id": user.ID.String(),
		"email":   user.Email,
	})

	// Create response using mapper
	isAccountActivated := user.EmailVerified && user.Status == entity.UserStatusActive
	nextSteps := []string{}
	if isAccountActivated {
		nextSteps = append(nextSteps, "You can now log in to your account")
	} else {
		nextSteps = append(nextSteps, "Your account is pending admin approval")
	}

	return uc.mapper.ToVerifyEmailResponse(user, isAccountActivated, nextSteps), nil
}
