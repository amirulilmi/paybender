package user

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/golang-devlab-boilerplate/internal/application/mapper"
	"github.com/golang-devlab-boilerplate/internal/application/dto/request"
	"github.com/golang-devlab-boilerplate/internal/application/dto/response"
	"github.com/golang-devlab-boilerplate/internal/domain/entity"
	"github.com/golang-devlab-boilerplate/internal/domain/repository"
	"github.com/golang-devlab-boilerplate/internal/domain/service"
	"github.com/golang-devlab-boilerplate/pkg/errors"
	"github.com/golang-devlab-boilerplate/pkg/logger"
)

// GetUserUseCase handles user retrieval operations
type GetUserUseCase struct {
	userRepo     repository.UserRepository
	userService  service.UserService
	cacheService service.CacheService
	logger       logger.Logger
	mapper       mapper.UserMapper
}

// NewGetUserUseCase creates a new GetUserUseCase instance
func NewGetUserUseCase(
	userRepo repository.UserRepository,
	userService service.UserService,
	cacheService service.CacheService,
	logger logger.Logger,
	mapper mapper.UserMapper,
) *GetUserUseCase {
	return &GetUserUseCase{
		userRepo:     userRepo,
		userService:  userService,
		cacheService: cacheService,
		logger:       logger,
		mapper:       mapper,
	}
}

// GetUser retrieves a user by ID with roles and permissions
func (uc *GetUserUseCase) GetUser(ctx context.Context, req *request.GetUserRequest) (*response.GetUserResponse, error) {
	// Validate request
	if err := uc.validateGetRequest(req); err != nil {
		return nil, err
	}

	// Check cache first
	cacheKey := fmt.Sprintf("user:%s", req.UserID.String())
	if cachedUser, err := uc.getCachedUser(ctx, cacheKey); err == nil && cachedUser != nil {
		uc.logger.Debug("User retrieved from cache", logger.Fields{
			"user_id": req.UserID.String(),
		})
		return cachedUser, nil
	}

	// Get user from repository
	user, err := uc.userRepo.GetByID(ctx, req.UserID)
	if err != nil {
		return nil, errors.NewNotFoundError("user")
	}

	// Check if user is deleted (soft delete)
	if user.DeletedAt.Valid {
		return nil, errors.NewNotFoundError("user")
	}

	// Get user roles if requested
	var roles []*entity.Role
	if req.IncludeRoles {
		roles, err = uc.userService.GetUserRoles(ctx, req.UserID)
		if err != nil {
			uc.logger.Warn("Failed to get user roles", logger.Fields{
				"error":   err.Error(),
				"user_id": req.UserID.String(),
			})
			// Continue without roles if this fails
			roles = []*entity.Role{}
		}
	}

	// Get user permissions if requested
	var permissions []*entity.Permission
	if req.IncludePermissions {
		permissions, err = uc.userService.GetUserPermissions(ctx, req.UserID)
		if err != nil {
			uc.logger.Warn("Failed to get user permissions", logger.Fields{
				"error":   err.Error(),
				"user_id": req.UserID.String(),
			})
			// Continue without permissions if this fails
			permissions = []*entity.Permission{}
		}
	}

	// Use mapper to convert to response
	userResponse := uc.mapper.ToUserResponse(user)

	// Add roles and permissions if requested
	if req.IncludeRoles && len(roles) > 0 {
		// Convert roles to response format
		roleResponses := make([]response.RoleResponse, len(roles))
		for i, role := range roles {
			roleResponses[i] = response.RoleResponse{
				ID:          role.ID,
				Name:        role.Name,
				Description: role.Description,
				CreatedAt:   role.CreatedAt,
				UpdatedAt:   role.UpdatedAt,
			}
		}
		userResponse.Roles = roleResponses
	}
	if req.IncludePermissions && len(permissions) > 0 {
		// Convert permissions to response format
		permissionResponses := make([]response.PermissionResponse, len(permissions))
		for i, permission := range permissions {
			permissionResponses[i] = response.PermissionResponse{
				ID:          permission.ID,
				Name:        permission.Name,
				Description: permission.Description,
				Resource:    string(permission.Resource),
				Action:      string(permission.Action),
				CreatedAt:   permission.CreatedAt,
				UpdatedAt:   permission.UpdatedAt,
			}
		}
		userResponse.Permissions = permissionResponses
	}

	// Create final response
	response := &response.GetUserResponse{
		User:    *userResponse,
		Message: "User retrieved successfully",
	}

	// Cache the response
	if err := uc.cacheUser(ctx, cacheKey, response); err != nil {
		uc.logger.Warn("Failed to cache user", logger.Fields{
			"error":   err.Error(),
			"user_id": req.UserID.String(),
		})
	}

	// Log successful retrieval
	uc.logger.Info("User retrieved successfully", logger.Fields{
		"user_id":     req.UserID.String(),
		"roles_count": len(roles),
		"perms_count": len(permissions),
	})

	return response, nil
}

// GetUserByEmail retrieves a user by email
func (uc *GetUserUseCase) GetUserByEmail(ctx context.Context, email string, includeRoles, includePermissions bool) (*response.GetUserResponse, error) {
	// Validate request
	if email == "" {
		return nil, errors.NewValidationError("email is required")
	}

	// Get user from repository
	user, err := uc.userRepo.GetByEmail(ctx, email)
	if err != nil {
		return nil, errors.NewNotFoundError("user")
	}

	// Check if user is deleted (soft delete)
	if user.DeletedAt.Valid {
		return nil, errors.NewNotFoundError("user")
	}

	// Create GetUserRequest and delegate to GetUser
	getUserReq := &request.GetUserRequest{
		UserID:            user.ID,
		IncludeRoles:      includeRoles,
		IncludePermissions: includePermissions,
	}

	return uc.GetUser(ctx, getUserReq)
}

// GetUserByUsername retrieves a user by username
func (uc *GetUserUseCase) GetUserByUsername(ctx context.Context, username string, includeRoles, includePermissions bool) (*response.GetUserResponse, error) {
	// Validate request
	if username == "" {
		return nil, errors.NewValidationError("username is required")
	}

	// Get user from repository
	user, err := uc.userRepo.GetByUsername(ctx, username)
	if err != nil {
		return nil, errors.NewNotFoundError("user")
	}

	// Check if user is deleted (soft delete)
	if user.DeletedAt.Valid {
		return nil, errors.NewNotFoundError("user")
	}

	// Create GetUserRequest and delegate to GetUser
	getUserReq := &request.GetUserRequest{
		UserID:            user.ID,
		IncludeRoles:      includeRoles,
		IncludePermissions: includePermissions,
	}

	return uc.GetUser(ctx, getUserReq)
}

// validateGetRequest validates the get user request
func (uc *GetUserUseCase) validateGetRequest(req *request.GetUserRequest) error {
	if req == nil {
		return errors.NewValidationError("request cannot be nil")
	}

	if req.UserID == uuid.Nil {
		return errors.NewValidationError("user_id is required")
	}

	return nil
}





// getCachedUser retrieves user from cache
func (uc *GetUserUseCase) getCachedUser(ctx context.Context, cacheKey string) (*response.GetUserResponse, error) {
	data, err := uc.cacheService.Get(ctx, cacheKey)
	if err != nil {
		return nil, err
	}
	
	// Type assert to GetUserResponse
	if cachedUser, ok := data.(*response.GetUserResponse); ok {
		return cachedUser, nil
	}
	
	return nil, errors.NewInternalError("invalid cached data type")
}

// cacheUser stores user in cache
func (uc *GetUserUseCase) cacheUser(ctx context.Context, cacheKey string, user *response.GetUserResponse) error {
	// Cache for 15 minutes
	cacheTTL := 15 * time.Minute
	return uc.cacheService.Set(ctx, cacheKey, user, &service.CacheOptions{
		TTL: &cacheTTL,
	})
}