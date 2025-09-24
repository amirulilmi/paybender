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

// CreateUserUseCase handles user creation business logic
type CreateUserUseCase struct {
	userRepo       repository.UserRepository
	roleRepo       repository.RoleRepository
	permissionRepo repository.PermissionRepository
	userService    service.UserService
	authService    service.AuthenticationService
	emailService   service.EmailService
	mapper         *mapper.UserMapper
	logger         logger.Logger
}

// NewCreateUserUseCase creates a new CreateUserUseCase instance
func NewCreateUserUseCase(
	userRepo repository.UserRepository,
	roleRepo repository.RoleRepository,
	permissionRepo repository.PermissionRepository,
	userService service.UserService,
	authService service.AuthenticationService,
	emailService service.EmailService,
	mapper *mapper.UserMapper,
	logger logger.Logger,
) *CreateUserUseCase {
	return &CreateUserUseCase{
		userRepo:       userRepo,
		roleRepo:       roleRepo,
		permissionRepo: permissionRepo,
		userService:    userService,
		authService:    authService,
		emailService:   emailService,
		mapper:         mapper,
		logger:         logger,
	}
}

// Execute creates a new user with the provided data
func (uc *CreateUserUseCase) Execute(ctx context.Context, req *request.CreateUserRequest) (*response.CreateUserResponse, error) {
	// Validate request
	if err := req.Validate(); err != nil {
		uc.logger.Error("Invalid create user request", logger.Fields{"error": err})
		return nil, errors.NewValidationError("Invalid request data")
	}

	// Check if user already exists
	existingUser, err := uc.userRepo.GetByEmail(ctx, req.Email)
	if err != nil && !errors.HasType(err, errors.ErrorTypeNotFound) {
		uc.logger.Error("Failed to check existing user by email", logger.Fields{"email": req.Email, "error": err})
		return nil, errors.NewInternalError("Failed to validate user uniqueness")
	}
	if existingUser != nil {
		return nil, errors.NewConflictError("User with this email already exists")
	}

	// Check if username is taken
	existingUserByUsername, err := uc.userRepo.GetByUsername(ctx, req.Username)
	if err != nil && !errors.HasType(err, errors.ErrorTypeNotFound) {
		uc.logger.Error("Failed to check existing user by username", logger.Fields{"username": req.Username, "error": err})
		return nil, errors.NewInternalError("Failed to validate username uniqueness")
	}
	if existingUserByUsername != nil {
		return nil, errors.NewConflictError("User with this username already exists")
	}

	// Hash password
	hashedPassword, err := uc.authService.HashPassword(ctx, req.Password)
	if err != nil {
		uc.logger.Error("Failed to hash password", logger.Fields{"error": err})
		return nil, errors.NewInternalError("Failed to process password")
	}

	// Create user entity
	userID := uuid.New()
	now := time.Now()

	user := &entity.User{
		AuditableEntity: &entity.AuditableEntity{
			BaseEntity: entity.BaseEntity{
				ID:        userID,
				CreatedAt: now,
				UpdatedAt: now,
			},
			CreatedBy: &req.CreatedBy,
		},
		Username:         req.Username,
		Email:            req.Email,
		PasswordHash:     hashedPassword,
		Type:             req.Type,
		Status:           req.Status,
		EmailVerified:    req.EmailVerified,
		FailedLoginCount: 0,
		Profile: entity.UserProfile{
			FirstName:   req.FirstName,
			LastName:    req.LastName,
			DisplayName: req.DisplayName,
			Phone:       req.Phone,
			Bio:         req.Bio,
			Avatar:      req.Avatar,
			Address:     req.Address,
			BirthDate:   req.BirthDate,
			Gender:      req.Gender,
			Website:     req.Website,
		},
	}

	// Set preferences if provided
	if req.Preferences != nil {
		user.Preferences = entity.UserPreferences{
			Language:         getStringValue(req.Preferences.Language, "en"),
			Timezone:         getStringValue(req.Preferences.Timezone, "UTC"),
			Theme:            getStringValue(req.Preferences.Theme, "light"),
			Notifications:    req.Preferences.Notifications,
			TwoFactorEnabled: getBoolValue(req.Preferences.TwoFactorEnabled, false),
			Metadata:         req.Preferences.Metadata,
		}
	} else {
		// Set default preferences
		user.Preferences = entity.UserPreferences{
			Language:         "en",
			Timezone:         "UTC",
			Theme:            "light",
			Notifications:    make(map[string]bool),
			TwoFactorEnabled: false,
			Metadata:         make(map[string]string),
		}
	}

	// Validate roles if provided
	if len(req.RoleIDs) > 0 {
		roles, err := uc.validateAndGetRoles(ctx, req.RoleIDs)
		if err != nil {
			return nil, err
		}
		user.Roles = roles
	}

	// Validate permissions if provided
	if len(req.PermissionIDs) > 0 {
		permissions, err := uc.validateAndGetPermissions(ctx, req.PermissionIDs)
		if err != nil {
			return nil, err
		}
		user.Permissions = permissions
	}

	// Create user in repository
	err = uc.userRepo.Create(ctx, user)
	if err != nil {
		uc.logger.Error("Failed to create user", logger.Fields{"userID": userID, "error": err})
		return nil, errors.NewInternalError("Failed to create user")
	}

	// Send welcome email if requested
	welcomeEmailSent := false
	if req.SendWelcomeEmail {
		if err := uc.sendWelcomeEmail(ctx, user); err != nil {
			uc.logger.Warn("Failed to send welcome email", logger.Fields{"userID": userID, "error": err})
			// Don't fail the entire operation for email issues
		} else {
			welcomeEmailSent = true
		}
	}

	uc.logger.Info("User created successfully", logger.Fields{"userID": userID, "username": req.Username, "email": req.Email})

	// Convert to response
	userResponse := uc.mapper.ToUserResponse(user)

	return &response.CreateUserResponse{
		User:               *userResponse,
		Message:            "User created successfully",
		WelcomeEmailSent:   welcomeEmailSent,
		TemporaryPassword:  "", // Don't expose password
		PasswordResetToken: "", // Generate separately if needed
		EmailVerificationToken: "", // Generate separately if needed
	}, nil
}

// validateAndGetRoles validates role IDs and returns the roles
func (uc *CreateUserUseCase) validateAndGetRoles(ctx context.Context, roleIDs []uuid.UUID) ([]entity.Role, error) {
	if len(roleIDs) == 0 {
		return nil, nil
	}

	roles := make([]entity.Role, 0, len(roleIDs))
	for _, roleID := range roleIDs {
		role, err := uc.roleRepo.GetByID(ctx, roleID)
		if err != nil {
			if errors.HasType(err, errors.ErrorTypeNotFound) {
				return nil, errors.NewValidationError(fmt.Sprintf("Role with ID %s not found", roleID))
			}
			uc.logger.Error("Failed to get role", logger.Fields{"roleID": roleID, "error": err})
			return nil, errors.NewInternalError("Failed to validate roles")
		}

		// Check if role is active
		if !role.IsActive() {
			return nil, errors.NewValidationError(fmt.Sprintf("Role %s is not active", role.Name))
		}

		roles = append(roles, *role)
	}

	return roles, nil
}

// validateAndGetPermissions validates permission IDs and returns the permissions
func (uc *CreateUserUseCase) validateAndGetPermissions(ctx context.Context, permissionIDs []uuid.UUID) ([]entity.Permission, error) {
	if len(permissionIDs) == 0 {
		return nil, nil
	}

	permissions := make([]entity.Permission, 0, len(permissionIDs))
	for _, permissionID := range permissionIDs {
		permission, err := uc.permissionRepo.GetByID(ctx, permissionID)
		if err != nil {
			if errors.HasType(err, errors.ErrorTypeNotFound) {
				return nil, errors.NewValidationError(fmt.Sprintf("Permission with ID %s not found", permissionID))
			}
			uc.logger.Error("Failed to get permission", logger.Fields{"permissionID": permissionID, "error": err})
			return nil, errors.NewInternalError("Failed to validate permissions")
		}

		// Check if permission is active
		if !permission.IsActive() {
			return nil, errors.NewValidationError(fmt.Sprintf("Permission %s is not active", permission.Name))
		}

		permissions = append(permissions, *permission)
	}

	return permissions, nil
}

// sendWelcomeEmail sends a welcome email to the newly created user
func (uc *CreateUserUseCase) sendWelcomeEmail(ctx context.Context, user *entity.User) error {
	// Create email value object
	userEmail, err := valueobject.NewEmail(user.Email)
	if err != nil {
		return errors.NewInternalError("Failed to create email value object")
	}

	emailReq := &service.EmailTemplateRequest{
		TemplateName: "welcome",
		To: []*valueobject.Email{userEmail},
		Variables: map[string]interface{}{
			"firstName": user.Profile.FirstName,
			"lastName":  user.Profile.LastName,
			"email":     user.Email,
		},
		Priority: service.EmailPriorityNormal,
	}

	_, err = uc.emailService.SendTemplateEmail(ctx, emailReq)
	return err
}

// Helper functions for handling pointer values
func getStringValue(ptr *string, defaultValue string) string {
	if ptr != nil {
		return *ptr
	}
	return defaultValue
}

func getBoolValue(ptr *bool, defaultValue bool) bool {
	if ptr != nil {
		return *ptr
	}
	return defaultValue
}