package user

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/golang-devlab-boilerplate/internal/application/dto/request"
	"github.com/golang-devlab-boilerplate/internal/application/dto/response"
	"github.com/golang-devlab-boilerplate/internal/application/mapper"
	"github.com/golang-devlab-boilerplate/internal/domain/entity"
	"github.com/golang-devlab-boilerplate/internal/domain/repository"
	"github.com/golang-devlab-boilerplate/internal/domain/service"
	"github.com/golang-devlab-boilerplate/internal/domain/valueobject"
	"github.com/golang-devlab-boilerplate/pkg/errors"
	"github.com/golang-devlab-boilerplate/pkg/logger"
)

// ChangePasswordUseCase handles user password change operations
type ChangePasswordUseCase struct {
	userRepo     repository.UserRepository
	userService  service.UserService
	authService  service.AuthenticationService
	emailService service.EmailService
	mapper       *mapper.UserMapper
	logger       logger.Logger
}

// NewChangePasswordUseCase creates a new ChangePasswordUseCase instance
func NewChangePasswordUseCase(
	userRepo repository.UserRepository,
	userService service.UserService,
	authService service.AuthenticationService,
	emailService service.EmailService,
	mapper *mapper.UserMapper,
	logger logger.Logger,
) *ChangePasswordUseCase {
	return &ChangePasswordUseCase{
		userRepo:     userRepo,
		userService:  userService,
		authService:  authService,
		emailService: emailService,
		mapper:       mapper,
		logger:       logger,
	}
}

// ChangePassword changes a user's password with proper validation and security measures
func (uc *ChangePasswordUseCase) ChangePassword(ctx context.Context, req *request.UserChangePasswordRequest) (*response.UserChangePasswordResponse, error) {
	// Validate request
	if err := req.Validate(); err != nil {
		uc.logger.Error("Invalid change password request", logger.Fields{"error": err})
		return nil, errors.NewValidationError("Invalid request data")
	}

	// Get user by ID
	user, err := uc.userRepo.GetByID(ctx, req.UserID)
	if err != nil {
		uc.logger.Error("Failed to get user", logger.Fields{"user_id": req.UserID, "error": err})
		return nil, errors.NewInternalError("Failed to get user")
	}

	if user == nil {
		uc.logger.Warn("User not found", logger.Fields{"user_id": req.UserID})
		return nil, errors.NewNotFoundError("User not found")
	}

	// Check if user is active
	if !user.IsActive() {
		uc.logger.Warn("Attempt to change password for inactive user", logger.Fields{"user_id": req.UserID})
		return nil, errors.NewValidationError("User account is not active")
	}

	// Verify current password if not admin override
	if !req.AdminOverride && req.CurrentPassword != "" {
		if !user.CheckPassword(req.CurrentPassword) {
			uc.logger.Warn("Invalid current password provided", logger.Fields{"user_id": req.UserID})
			return nil, errors.NewValidationError("Current password is incorrect")
		}
	}

	// Ensure new password is different from current
	if user.CheckPassword(req.NewPassword) {
		uc.logger.Warn("New password same as current password", logger.Fields{"user_id": req.UserID})
		return nil, errors.NewValidationError("New password must be different from current password")
	}

	// Set new password using entity method
	if err := user.SetPassword(req.NewPassword); err != nil {
		uc.logger.Error("Failed to set new password", logger.Fields{"error": err})
		return nil, errors.NewInternalError("Failed to set password")
	}

	// Update password change timestamp
	now := time.Now()
	user.PasswordChangedAt = &now
	user.UpdatedAt = now

	// Save updated user
	if err := uc.userRepo.Update(ctx, user); err != nil {
		uc.logger.Error("Failed to update user password", logger.Fields{"user_id": req.UserID, "error": err})
		return nil, errors.NewInternalError("Failed to update password")
	}

	// Send notification if requested
	var notificationSent bool
	if req.SendNotification {
		if err := uc.sendPasswordChangeNotification(ctx, user, req.ChangedBy); err != nil {
			uc.logger.Error("Failed to send password change notification", logger.Fields{"user_id": req.UserID, "error": err})
			// Don't fail the entire operation for notification failure
		} else {
			notificationSent = true
		}
	}

	// Log password change
	uc.logger.Info("Password changed successfully", logger.Fields{
		"user_id": req.UserID,
		"changed_by": req.ChangedBy,
		"admin_override": req.AdminOverride,
		"notification_sent": notificationSent,
	})

	// Determine next password change requirement
	var nextChangeRequired *time.Time
	if req.ForceChangeOnNextLogin {
		next := time.Now().Add(24 * time.Hour) // Force change within 24 hours
		nextChangeRequired = &next
	}

	// Create response
	return uc.mapper.ToUserChangePasswordResponse(
		"Password changed successfully",
		0, // sessions invalidated - simplified for now
		notificationSent,
		0, // password strength - simplified for now
		nextChangeRequired,
	), nil
}

// sendPasswordChangeNotification sends a notification about password change
func (uc *ChangePasswordUseCase) sendPasswordChangeNotification(ctx context.Context, user *entity.User, changedBy uuid.UUID) error {
	// Determine if this was a self-change or admin change
	var subject, message string

	if user.ID == changedBy {
		subject = "Password Changed Successfully"
		message = fmt.Sprintf("Hello %s, your password has been changed successfully at %s.", 
			user.GetFullName(), time.Now().Format("2006-01-02 15:04:05 MST"))
	} else {
		subject = "Password Changed by Administrator"
		message = fmt.Sprintf("Hello %s, your password has been changed by an administrator at %s.", 
			user.GetFullName(), time.Now().Format("2006-01-02 15:04:05 MST"))
	}

	// Create email value object
	userEmail, err := valueobject.NewEmail(user.Email)
	if err != nil {
		return errors.NewInternalError("Failed to create email value object")
	}

	// Create email message
	emailMsg := &service.EmailMessage{
		To:       []*valueobject.Email{userEmail},
		Subject:  subject,
		BodyText: message,
		Priority: service.EmailPriorityNormal,
	}

	// Send email notification using the email service
	_, err = uc.emailService.SendEmail(ctx, emailMsg)
	return err
}