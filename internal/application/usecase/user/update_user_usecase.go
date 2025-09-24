package user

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
	"github.com/golang-devlab-boilerplate/pkg/errors"
	"github.com/golang-devlab-boilerplate/pkg/logger"
)

// UpdateUserUseCase handles user update operations
type UpdateUserUseCase struct {
	userRepo     repository.UserRepository
	cacheService service.CacheService
	userMapper   *mapper.UserMapper
	logger       logger.Logger
}

// NewUpdateUserUseCase creates a new UpdateUserUseCase instance
func NewUpdateUserUseCase(
	userRepo repository.UserRepository,
	cacheService service.CacheService,
	logger logger.Logger,
) *UpdateUserUseCase {
	return &UpdateUserUseCase{
		userRepo:     userRepo,
		cacheService: cacheService,
		userMapper:   mapper.NewUserMapper(),
		logger:       logger,
	}
}

// UpdateUser updates user information
func (uc *UpdateUserUseCase) UpdateUser(ctx context.Context, userID uuid.UUID, req *request.UpdateUserRequest) (*response.UserResponse, error) {
	// Validate request
	if err := uc.validateUpdateRequest(req); err != nil {
		return nil, err
	}

	// Get existing user
	user, err := uc.userRepo.GetByID(ctx, userID)
	if err != nil {
		return nil, errors.NewNotFoundError("User not found")
	}

	// Check email uniqueness if email is being updated
	if req.Email != nil && *req.Email != user.Email {
		if err := uc.checkEmailUniqueness(ctx, *req.Email, userID); err != nil {
			return nil, err
		}
	}

	// Check username uniqueness if username is being updated
	if req.Username != nil && *req.Username != user.Username {
		if err := uc.checkUsernameUniqueness(ctx, *req.Username, userID); err != nil {
			return nil, err
		}
	}

	// Apply updates
	updatedUser := uc.applyUpdates(user, req)

	// Update user in repository
	if err := uc.userRepo.Update(ctx, updatedUser); err != nil {
		return nil, errors.NewInternalError("Failed to update user")
	}

	// Invalidate cache
	uc.invalidateUserCache(ctx, userID)

	// Log the update
	uc.logger.Info("User updated successfully", logger.Fields{
		"user_id":    userID.String(),
		"updated_by": req.UpdatedBy.String(),
	})

	// Convert to response DTO
	return uc.userMapper.ToUserResponse(updatedUser), nil
}

// validateUpdateRequest validates the update user request
func (uc *UpdateUserUseCase) validateUpdateRequest(req *request.UpdateUserRequest) error {
	if req == nil {
		return errors.NewValidationError("Update request cannot be nil")
	}

	// Validate email format if provided
	if req.Email != nil && *req.Email != "" {
		// Add email validation logic here
	}

	// Validate username if provided
	if req.Username != nil && *req.Username != "" {
		if len(*req.Username) < 3 || len(*req.Username) > 50 {
			return errors.NewValidationError("Username must be between 3 and 50 characters")
		}
	}

	// Validate names if provided
	if req.FirstName != nil && len(*req.FirstName) == 0 {
		return errors.NewValidationError("First name cannot be empty")
	}
	if req.LastName != nil && len(*req.LastName) == 0 {
		return errors.NewValidationError("Last name cannot be empty")
	}

	// Validate phone number if provided
	if req.Phone != nil && len(*req.Phone) > 0 {
		// Add phone number validation logic here
	}

	// Validate birth date if provided
	if req.BirthDate != nil {
		now := time.Now()
		if req.BirthDate.After(now) {
			return errors.NewValidationError("Birth date cannot be in the future")
		}
	}

	// Validate preferences if provided
	if req.Preferences != nil {
		if req.Preferences.Language != nil && len(*req.Preferences.Language) == 0 {
			return errors.NewValidationError("Language cannot be empty")
		}
		if req.Preferences.Timezone != nil && len(*req.Preferences.Timezone) == 0 {
			return errors.NewValidationError("Timezone cannot be empty")
		}
		if req.Preferences.Theme != nil && len(*req.Preferences.Theme) == 0 {
			return errors.NewValidationError("Theme cannot be empty")
		}
	}

	return nil
}

// checkEmailUniqueness checks if email is already taken by another user
func (uc *UpdateUserUseCase) checkEmailUniqueness(ctx context.Context, email string, userID uuid.UUID) error {
	existingUser, err := uc.userRepo.GetByEmail(ctx, email)
	if err != nil {
		// If user not found, email is available
		return nil
	}
	if existingUser.ID != userID {
		return errors.NewConflictError("Email is already taken")
	}
	return nil
}

// checkUsernameUniqueness checks if username is already taken by another user
func (uc *UpdateUserUseCase) checkUsernameUniqueness(ctx context.Context, username string, userID uuid.UUID) error {
	existingUser, err := uc.userRepo.GetByUsername(ctx, username)
	if err != nil {
		// If user not found, username is available
		return nil
	}
	if existingUser.ID != userID {
		return errors.NewConflictError("Username is already taken")
	}
	return nil
}

// applyUpdates applies the updates to the user entity
func (uc *UpdateUserUseCase) applyUpdates(user *entity.User, req *request.UpdateUserRequest) *entity.User {
	now := time.Now()

	// Update basic fields
	if req.Username != nil {
		user.Username = *req.Username
	}
	if req.Email != nil {
		user.Email = *req.Email
	}
	if req.FirstName != nil {
		user.Profile.FirstName = *req.FirstName
	}
	if req.LastName != nil {
		user.Profile.LastName = *req.LastName
	}
	if req.Type != nil {
		user.Type = *req.Type
	}
	if req.Status != nil {
		user.Status = *req.Status
	}
	if req.EmailVerified != nil {
		user.EmailVerified = *req.EmailVerified
	}

	// Update profile fields
	if req.DisplayName != nil {
		user.Profile.DisplayName = *req.DisplayName
	}
	if req.Phone != nil {
		user.Profile.Phone = *req.Phone
	}
	if req.Bio != nil {
		user.Profile.Bio = *req.Bio
	}
	if req.Avatar != nil {
		user.Profile.Avatar = *req.Avatar
	}
	if req.Address != nil {
		user.Profile.Address = *req.Address
	}
	if req.BirthDate != nil {
		user.Profile.BirthDate = req.BirthDate
	}
	if req.Gender != nil {
		user.Profile.Gender = *req.Gender
	}
	if req.Website != nil {
		user.Profile.Website = *req.Website
	}

	// Update preferences
	if req.Preferences != nil {
		if req.Preferences.Language != nil {
			user.Preferences.Language = *req.Preferences.Language
		}
		if req.Preferences.Timezone != nil {
			user.Preferences.Timezone = *req.Preferences.Timezone
		}
		if req.Preferences.Theme != nil {
			user.Preferences.Theme = *req.Preferences.Theme
		}
		if req.Preferences.Notifications != nil {
			user.Preferences.Notifications = req.Preferences.Notifications
		}
		if req.Preferences.TwoFactorEnabled != nil {
			user.Preferences.TwoFactorEnabled = *req.Preferences.TwoFactorEnabled
		}
		if req.Preferences.Metadata != nil {
			user.Preferences.Metadata = req.Preferences.Metadata
		}
	}

	// Update audit fields
	user.UpdatedAt = now
	user.UpdatedBy = &req.UpdatedBy

	return user
}

// invalidateUserCache invalidates user-related cache entries
func (uc *UpdateUserUseCase) invalidateUserCache(ctx context.Context, userID uuid.UUID) {
	cacheKeys := []string{
		"user:" + userID.String(),
		"user_profile:" + userID.String(),
		"user_preferences:" + userID.String(),
	}

	for _, key := range cacheKeys {
		if err := uc.cacheService.Delete(ctx, key); err != nil {
			uc.logger.Warn("Failed to invalidate cache", logger.Fields{
				"key":   key,
				"error": err.Error(),
			})
		}
	}
}