package user

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/golang-devlab-boilerplate/internal/application/dto/request"
	"github.com/golang-devlab-boilerplate/internal/application/dto/response"
	"github.com/golang-devlab-boilerplate/internal/domain/entity"
	"github.com/golang-devlab-boilerplate/internal/domain/repository"
	"github.com/golang-devlab-boilerplate/internal/domain/service"
	"github.com/golang-devlab-boilerplate/pkg/errors"
	"github.com/golang-devlab-boilerplate/pkg/logger"
)

// DeleteUserUseCase handles user deletion business logic
type DeleteUserUseCase struct {
	userRepo     repository.UserRepository
	userService  service.UserService
	cacheService service.CacheService
	logger       logger.Logger
}

// NewDeleteUserUseCase creates a new DeleteUserUseCase instance
func NewDeleteUserUseCase(
	userRepo repository.UserRepository,
	userService service.UserService,
	cacheService service.CacheService,
	logger logger.Logger,
) *DeleteUserUseCase {
	return &DeleteUserUseCase{
		userRepo:     userRepo,
		userService:  userService,
		cacheService: cacheService,
		logger:       logger,
	}
}

// DeleteUser performs a soft delete of a user
func (uc *DeleteUserUseCase) DeleteUser(ctx context.Context, req *request.DeleteUserRequest) (*response.DeleteUserResponse, error) {
	// Validate request
	if err := uc.validateDeleteRequest(req); err != nil {
		return nil, err
	}

	// Validate permissions
	if err := uc.validateDeletePermissions(ctx, req.UserID, req.DeletedBy); err != nil {
		return nil, err
	}

	// Get user to delete
	user, err := uc.userRepo.GetByID(ctx, req.UserID)
	if err != nil {
		return nil, errors.NewNotFoundError("user")
	}

	// Check if user is already deleted
	if user.DeletedAt.Valid {
		return nil, errors.NewHTTPError(409, "user is already deleted")
	}

	// Perform soft delete
	now := time.Now().UTC()
	user.UpdatedAt = now
	user.UpdatedBy = &req.DeletedBy
	user.Status = entity.UserStatusDeleted

	// Save updated user with soft delete
	if err := uc.userRepo.Delete(ctx, req.UserID); err != nil {
		return nil, errors.NewInternalError("failed to delete user: " + err.Error())
	}

	// Invalidate cache
	if err := uc.invalidateUserCache(ctx, req.UserID); err != nil {
		uc.logger.Warn("Failed to invalidate user cache", logger.Fields{
			"error":   err.Error(),
			"user_id": req.UserID.String(),
		})
	}

	// Emit deletion event
	if err := uc.emitUserDeletedEvent(ctx, user, req.DeletedBy); err != nil {
		uc.logger.Warn("Failed to emit user deleted event", logger.Fields{
			"error":   err.Error(),
			"user_id": req.UserID.String(),
		})
	}

	// Log successful deletion
	uc.logger.Info("User deleted successfully", logger.Fields{
		"user_id":    req.UserID.String(),
		"deleted_by": req.DeletedBy.String(),
		"reason":     req.Reason,
	})

	// Return response
	return &response.DeleteUserResponse{
		Message:      "User deleted successfully",
		DeletionType: "soft",
		DeletedAt:    now,
	}, nil
}

func (uc *DeleteUserUseCase) validateDeleteRequest(req *request.DeleteUserRequest) error {
	if req == nil {
		return errors.NewValidationError("request cannot be nil")
	}

	if req.UserID == uuid.Nil {
		return errors.NewValidationError("user_id is required")
	}

	if req.DeletedBy == uuid.Nil {
		return errors.NewValidationError("deleted_by is required")
	}

	return nil
}

func (uc *DeleteUserUseCase) validateDeletePermissions(ctx context.Context, userID, deletedBy uuid.UUID) error {
	// Get the user being deleted
	user, err := uc.userRepo.GetByID(ctx, userID)
	if err != nil {
		return errors.NewNotFoundError("user")
	}

	// Check if user can delete themselves
	if userID == deletedBy {
		return errors.NewHTTPError(403, "users cannot delete themselves")
	}

	// Check if deleting user can access user deletion resource
	canDelete, reasons, err := uc.userService.CanUserAccessResource(ctx, deletedBy, "user", "delete")
	if err != nil {
		return errors.NewInternalError("failed to check user permissions: " + err.Error())
	}
	if !canDelete {
		return errors.NewHTTPError(403, "insufficient privileges to delete user: "+strings.Join(reasons, ", "))
	}

	// Prevent deletion of system users
	if user.Type == entity.UserTypeSystem {
		return errors.NewHTTPError(403, "system users cannot be deleted")
	}

	return nil
}

func (uc *DeleteUserUseCase) invalidateUserCache(ctx context.Context, userID uuid.UUID) error {
	// Invalidate user cache entries
	cacheKeys := []string{
		fmt.Sprintf("user:%s", userID.String()),
		fmt.Sprintf("user:profile:%s", userID.String()),
		fmt.Sprintf("user:permissions:%s", userID.String()),
		fmt.Sprintf("user:roles:%s", userID.String()),
	}

	for _, key := range cacheKeys {
		if err := uc.cacheService.Delete(ctx, key); err != nil {
			uc.logger.Warn("Failed to invalidate cache key", logger.Fields{
				"error": err.Error(),
				"key":   key,
			})
		}
	}

	return nil
}

func (uc *DeleteUserUseCase) emitUserDeletedEvent(ctx context.Context, user *entity.User, deletedBy uuid.UUID) error {
	// Log the user deletion event
	uc.logger.Info("User deleted successfully", logger.Fields{
		"user_id":    user.ID.String(),
		"email":      user.Email,
		"username":   user.Username,
		"deleted_by": deletedBy.String(),
		"deleted_at": time.Now().UTC(),
		"user_type":  user.Type,
		"status":     user.Status,
	})

	// TODO: Implement event publishing when event service is available
	return nil
}
