package auth

import (
	"context"
	"fmt"
	"time"

	"github.com/golang-devlab-boilerplate/internal/application/dto/request"
	"github.com/golang-devlab-boilerplate/internal/application/dto/response"
	"github.com/golang-devlab-boilerplate/internal/application/mapper"
	"github.com/golang-devlab-boilerplate/internal/domain/errors"
	"github.com/golang-devlab-boilerplate/internal/domain/repository"
	"github.com/golang-devlab-boilerplate/internal/domain/service"
	"github.com/golang-devlab-boilerplate/internal/domain/valueobject"
	"github.com/golang-devlab-boilerplate/pkg/logger"
)

// ForgotPasswordUseCase handles password reset request functionality
type ForgotPasswordUseCase struct {
	userRepo       repository.UserRepository
	emailService   service.EmailService
	transactionMgr repository.TransactionManager
	mapper         *mapper.AuthMapper
	logger         logger.Logger
}

// NewForgotPasswordUseCase creates a new instance of ForgotPasswordUseCase
func NewForgotPasswordUseCase(
	userRepo repository.UserRepository,
	emailService service.EmailService,
	transactionMgr repository.TransactionManager,
	mapper *mapper.AuthMapper,
	logger logger.Logger,
) *ForgotPasswordUseCase {
	return &ForgotPasswordUseCase{
		userRepo:       userRepo,
		emailService:   emailService,
		transactionMgr: transactionMgr,
		mapper:         mapper,
		logger:         logger,
	}
}

// Execute processes the forgot password request
func (uc *ForgotPasswordUseCase) Execute(ctx context.Context, request *request.ForgotPasswordRequest) (*response.ForgotPasswordResponse, error) {
	// Validate request - basic validation since ForgotPasswordRequest doesn't have Validate method
	if request.Email == "" {
		uc.logger.Error("Empty email in forgot password request", logger.Fields{})
		return nil, errors.NewValidationError("EMPTY_EMAIL", "Email is required")
	}

	// Create email value object
	email, err := valueobject.NewEmail(request.Email)
	if err != nil {
		uc.logger.Error("Invalid email format", logger.Fields{"email": request.Email, "error": err.Error()})
		return nil, errors.NewValidationError("INVALID_EMAIL", "Invalid email format")
	}

	// Find user by email
	user, err := uc.userRepo.GetByEmail(ctx, email.String())
	if err != nil {
		// For security reasons, don't reveal if email exists or not
		uc.logger.Info("Password reset requested for non-existent email", logger.Fields{"email": email.String()})
		// Still return success response to prevent email enumeration
		return uc.mapper.ToForgotPasswordResponse(true, time.Now().Add(24*time.Hour), nil), nil
	}

	// Check if user account is active
	if !user.IsActive() {
		uc.logger.Warn("Password reset requested for inactive account", logger.Fields{"user_id": user.ID.String()})
		// Return success response for security
		return uc.mapper.ToForgotPasswordResponse(true, time.Now().Add(24*time.Hour), nil), nil
	}

	// Execute password reset token generation in transaction
	err = uc.transactionMgr.ExecuteInTransaction(ctx, nil, func(ctx context.Context, tx repository.Transaction) error {
		// Generate secure token using entity method
		user.GenerateRecoveryToken()

		// Save user with reset token
		if err := uc.userRepo.Update(ctx, user); err != nil {
			uc.logger.Error("Failed to update user with reset token", logger.Fields{"user_id": user.ID.String(), "error": err.Error()})
			return errors.NewInfrastructureError("UPDATE_FAILED", "Failed to generate password reset token")
		}

		return nil
	})

	if err != nil {
		uc.logger.Error("Transaction failed during password reset", logger.Fields{"error": err.Error()})
		return nil, err
	}

	// Send password reset email
	go func() {
		ctx := context.Background()
		
		// Create email value object for sending
		toEmail, _ := valueobject.NewEmail(user.Email)
		
		emailRequest := &service.EmailTemplateRequest{
			To:           []*valueobject.Email{toEmail},
			TemplateName: "password_reset",
			Variables: map[string]interface{}{
				"Name":      user.Profile.FirstName,
				"ResetLink": fmt.Sprintf("https://yourapp.com/reset-password?token=%s", user.RecoveryToken),
				"ExpiresAt": user.RecoveryExpiry.Format("2006-01-02 15:04:05"),
			},
			Priority:     service.EmailPriorityNormal,
		}

		_, err := uc.emailService.SendTemplateEmail(ctx, emailRequest)
		if err != nil {
			uc.logger.Error("Failed to send password reset email", logger.Fields{
				"user_id": user.ID.String(),
				"email":   user.Email,
				"error":   err.Error(),
			})
		}
	}()

	uc.logger.Info("Password reset email sent", logger.Fields{"user_id": user.ID.String()})

	// Return success response
	return uc.mapper.ToForgotPasswordResponse(true, *user.RecoveryExpiry, nil), nil
}