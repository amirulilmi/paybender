package service

import (
	"context"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/golang-devlab-boilerplate/internal/domain/entity"
	"github.com/golang-devlab-boilerplate/internal/domain/errors"
	"github.com/golang-devlab-boilerplate/internal/domain/repository"
	"github.com/golang-devlab-boilerplate/internal/domain/valueobject"
	pkgerrors "github.com/golang-devlab-boilerplate/pkg/errors"
)

// UserValidationRequest represents user validation request
type UserValidationRequest struct {
	Username string `json:"username" validate:"required,min=3,max=50,alphanum"`
	Email    string `json:"email" validate:"required,email,max=255"`
	Password string `json:"password,omitempty" validate:"omitempty,min=8,max=128"`
}

// UserCreationRequest represents user creation request
type UserCreationRequest struct {
	Username    string                  `json:"username" validate:"required,min=3,max=50,alphanum"`
	Email       string                  `json:"email" validate:"required,email,max=255"`
	Password    string                  `json:"password" validate:"required,min=8,max=128"`
	Type        entity.UserType         `json:"type" validate:"required,oneof=regular admin system guest"`
	Profile     *entity.UserProfile     `json:"profile,omitempty"`
	Preferences *entity.UserPreferences `json:"preferences,omitempty"`
	CreatedBy   *uuid.UUID              `json:"created_by,omitempty"`
}

// UserUpdateRequest represents user update request
type UserUpdateRequest struct {
	Username      *string                 `json:"username,omitempty" validate:"omitempty,min=3,max=50,alphanum"`
	Email         *string                 `json:"email,omitempty" validate:"omitempty,email,max=255"`
	Status        *entity.UserStatus      `json:"status,omitempty" validate:"omitempty,oneof=active inactive suspended pending deleted"`
	Type          *entity.UserType        `json:"type,omitempty" validate:"omitempty,oneof=regular admin system guest"`
	Profile       *entity.UserProfile     `json:"profile,omitempty"`
	Preferences   *entity.UserPreferences `json:"preferences,omitempty"`
	EmailVerified *bool                   `json:"email_verified,omitempty"`
	UpdatedBy     *uuid.UUID              `json:"updated_by,omitempty"`
}

// UserPasswordChangeRequest represents password change request
type UserPasswordChangeRequest struct {
	UserID          uuid.UUID `json:"user_id" validate:"required"`
	CurrentPassword string    `json:"current_password" validate:"required"`
	NewPassword     string    `json:"new_password" validate:"required,min=8,max=128"`
	ChangedBy       uuid.UUID `json:"changed_by" validate:"required"`
}

// UserPasswordResetRequest represents password reset request
type UserPasswordResetRequest struct {
	Email    string     `json:"email" validate:"required,email"`
	Token    string     `json:"token,omitempty"`
	Password string     `json:"password,omitempty" validate:"omitempty,min=8,max=128"`
	ResetBy  *uuid.UUID `json:"reset_by,omitempty"`
}

// UserActivationRequest represents user activation request
type UserActivationRequest struct {
	UserID      uuid.UUID `json:"user_id" validate:"required"`
	ActivatedBy uuid.UUID `json:"activated_by" validate:"required"`
	Reason      string    `json:"reason,omitempty" validate:"max=500"`
}

// UserDeactivationRequest represents user deactivation request
type UserDeactivationRequest struct {
	UserID        uuid.UUID `json:"user_id" validate:"required"`
	DeactivatedBy uuid.UUID `json:"deactivated_by" validate:"required"`
	Reason        string    `json:"reason" validate:"required,max=500"`
}

// UserSuspensionRequest represents user suspension request
type UserSuspensionRequest struct {
	UserID      uuid.UUID  `json:"user_id" validate:"required"`
	SuspendedBy uuid.UUID  `json:"suspended_by" validate:"required"`
	Reason      string     `json:"reason" validate:"required,max=500"`
	Until       *time.Time `json:"until,omitempty"`
}

// UserLockRequest represents user lock request
type UserLockRequest struct {
	UserID   uuid.UUID     `json:"user_id" validate:"required"`
	LockedBy uuid.UUID     `json:"locked_by" validate:"required"`
	Reason   string        `json:"reason" validate:"required,max=500"`
	Duration time.Duration `json:"duration" validate:"required"`
}

// UserRoleAssignmentRequest represents role assignment request
type UserRoleAssignmentRequest struct {
	UserID     uuid.UUID   `json:"user_id" validate:"required"`
	RoleIDs    []uuid.UUID `json:"role_ids" validate:"required,min=1"`
	AssignedBy uuid.UUID   `json:"assigned_by" validate:"required"`
	Reason     string      `json:"reason,omitempty" validate:"max=500"`
}

// UserBulkOperationRequest represents bulk operation request
type UserBulkOperationRequest struct {
	UserIDs    []uuid.UUID            `json:"user_ids" validate:"required,min=1,max=1000"`
	Operation  string                 `json:"operation" validate:"required,oneof=activate deactivate suspend delete export"`
	Parameters map[string]interface{} `json:"parameters,omitempty"`
	ExecutedBy uuid.UUID              `json:"executed_by" validate:"required"`
	Reason     string                 `json:"reason,omitempty" validate:"max=500"`
}

// UserValidationResult represents validation result
type UserValidationResult struct {
	IsValid     bool                   `json:"is_valid"`
	Errors      []string               `json:"errors,omitempty"`
	Warnings    []string               `json:"warnings,omitempty"`
	Suggestions []string               `json:"suggestions,omitempty"`
	ValidatedAt time.Time              `json:"validated_at"`
	Context     map[string]interface{} `json:"context,omitempty"`
}

// UserOperationResult represents operation result
type UserOperationResult struct {
	Success    bool                   `json:"success"`
	UserID     uuid.UUID              `json:"user_id"`
	Operation  string                 `json:"operation"`
	Message    string                 `json:"message,omitempty"`
	Errors     []string               `json:"errors,omitempty"`
	Warnings   []string               `json:"warnings,omitempty"`
	ExecutedAt time.Time              `json:"executed_at"`
	ExecutedBy uuid.UUID              `json:"executed_by"`
	Context    map[string]interface{} `json:"context,omitempty"`
}

// UserBulkOperationResult represents bulk operation result
type UserBulkOperationResult struct {
	TotalCount   int                    `json:"total_count"`
	SuccessCount int                    `json:"success_count"`
	FailureCount int                    `json:"failure_count"`
	Results      []*UserOperationResult `json:"results"`
	Operation    string                 `json:"operation"`
	ExecutedAt   time.Time              `json:"executed_at"`
	ExecutedBy   uuid.UUID              `json:"executed_by"`
	Duration     time.Duration          `json:"duration"`
	Context      map[string]interface{} `json:"context,omitempty"`
}

// UserStatistics represents user statistics
type UserStatistics struct {
	TotalUsers     int64                  `json:"total_users"`
	ActiveUsers    int64                  `json:"active_users"`
	InactiveUsers  int64                  `json:"inactive_users"`
	SuspendedUsers int64                  `json:"suspended_users"`
	PendingUsers   int64                  `json:"pending_users"`
	DeletedUsers   int64                  `json:"deleted_users"`
	UsersByType    map[string]int64       `json:"users_by_type"`
	UsersByStatus  map[string]int64       `json:"users_by_status"`
	RecentActivity map[string]int64       `json:"recent_activity"`
	GrowthMetrics  map[string]interface{} `json:"growth_metrics"`
	GeneratedAt    time.Time              `json:"generated_at"`
}

// UserService defines the contract for user domain service
type UserService interface {
	// User Creation and Management
	CreateUser(ctx context.Context, request *UserCreationRequest) (*entity.User, error)
	UpdateUser(ctx context.Context, userID uuid.UUID, request *UserUpdateRequest) (*entity.User, error)
	DeleteUser(ctx context.Context, userID uuid.UUID, deletedBy uuid.UUID, reason string) error
	RestoreUser(ctx context.Context, userID uuid.UUID, restoredBy uuid.UUID, reason string) error

	// User Validation
	ValidateUser(ctx context.Context, user *entity.User) (*UserValidationResult, error)
	ValidateUserCreation(ctx context.Context, request *UserCreationRequest) (*UserValidationResult, error)
	ValidateUserUpdate(ctx context.Context, userID uuid.UUID, request *UserUpdateRequest) (*UserValidationResult, error)
	ValidateUsername(ctx context.Context, username string, excludeUserID *uuid.UUID) (*UserValidationResult, error)
	ValidateEmail(ctx context.Context, email string, excludeUserID *uuid.UUID) (*UserValidationResult, error)
	ValidatePassword(ctx context.Context, password string) (*UserValidationResult, error)

	// User Status Management
	ActivateUser(ctx context.Context, request *UserActivationRequest) (*UserOperationResult, error)
	DeactivateUser(ctx context.Context, request *UserDeactivationRequest) (*UserOperationResult, error)
	SuspendUser(ctx context.Context, request *UserSuspensionRequest) (*UserOperationResult, error)
	UnsuspendUser(ctx context.Context, userID uuid.UUID, unsuspendedBy uuid.UUID, reason string) (*UserOperationResult, error)
	LockUser(ctx context.Context, request *UserLockRequest) (*UserOperationResult, error)
	UnlockUser(ctx context.Context, userID uuid.UUID, unlockedBy uuid.UUID, reason string) (*UserOperationResult, error)

	// Password Management
	ChangePassword(ctx context.Context, request *UserPasswordChangeRequest) (*UserOperationResult, error)
	ResetPassword(ctx context.Context, request *UserPasswordResetRequest) (*UserOperationResult, error)
	GeneratePasswordResetToken(ctx context.Context, email string) (string, error)
	ValidatePasswordResetToken(ctx context.Context, token string) (*entity.User, error)
	ExpirePasswordResetToken(ctx context.Context, userID uuid.UUID) error

	// Email Verification
	SendEmailVerification(ctx context.Context, userID uuid.UUID) error
	VerifyEmail(ctx context.Context, userID uuid.UUID, token string) (*UserOperationResult, error)
	ResendEmailVerification(ctx context.Context, userID uuid.UUID) error

	// Role Management
	AssignRoles(ctx context.Context, request *UserRoleAssignmentRequest) (*UserOperationResult, error)
	RevokeRoles(ctx context.Context, userID uuid.UUID, roleIDs []uuid.UUID, revokedBy uuid.UUID, reason string) (*UserOperationResult, error)
	SyncRoles(ctx context.Context, userID uuid.UUID, roleIDs []uuid.UUID, syncedBy uuid.UUID, reason string) (*UserOperationResult, error)
	GetUserRoles(ctx context.Context, userID uuid.UUID) ([]*entity.Role, error)
	GetUserPermissions(ctx context.Context, userID uuid.UUID) ([]*entity.Permission, error)

	// Profile Management
	UpdateProfile(ctx context.Context, userID uuid.UUID, profile *entity.UserProfile, updatedBy uuid.UUID) (*UserOperationResult, error)
	UpdatePreferences(ctx context.Context, userID uuid.UUID, preferences *entity.UserPreferences, updatedBy uuid.UUID) (*UserOperationResult, error)
	UploadAvatar(ctx context.Context, userID uuid.UUID, avatarData []byte, contentType string) (*UserOperationResult, error)
	RemoveAvatar(ctx context.Context, userID uuid.UUID, removedBy uuid.UUID) (*UserOperationResult, error)

	// User Search and Query
	SearchUsers(ctx context.Context, criteria repository.UserSearchCriteria, pagination *valueobject.Pagination) ([]*entity.User, error)
	GetUsersByRole(ctx context.Context, roleID uuid.UUID, pagination *valueobject.Pagination) ([]*entity.User, error)
	GetUsersByPermission(ctx context.Context, permissionID uuid.UUID, pagination *valueobject.Pagination) ([]*entity.User, error)
	GetUsersByStatus(ctx context.Context, status entity.UserStatus, pagination *valueobject.Pagination) ([]*entity.User, error)
	GetUsersByType(ctx context.Context, userType entity.UserType, pagination *valueobject.Pagination) ([]*entity.User, error)

	// Bulk Operations
	BulkActivateUsers(ctx context.Context, request *UserBulkOperationRequest) (*UserBulkOperationResult, error)
	BulkDeactivateUsers(ctx context.Context, request *UserBulkOperationRequest) (*UserBulkOperationResult, error)
	BulkSuspendUsers(ctx context.Context, request *UserBulkOperationRequest) (*UserBulkOperationResult, error)
	BulkDeleteUsers(ctx context.Context, request *UserBulkOperationRequest) (*UserBulkOperationResult, error)
	BulkUpdateUsers(ctx context.Context, userIDs []uuid.UUID, updates repository.UserUpdateFields, updatedBy uuid.UUID) (*UserBulkOperationResult, error)
	BulkAssignRoles(ctx context.Context, userIDs []uuid.UUID, roleIDs []uuid.UUID, assignedBy uuid.UUID, reason string) (*UserBulkOperationResult, error)

	// Business Rules Validation
	CanUserBeDeleted(ctx context.Context, userID uuid.UUID) (bool, []string, error)
	CanUserBeActivated(ctx context.Context, userID uuid.UUID) (bool, []string, error)
	CanUserBeDeactivated(ctx context.Context, userID uuid.UUID) (bool, []string, error)
	CanUserBeSuspended(ctx context.Context, userID uuid.UUID) (bool, []string, error)
	CanUserRoleBeAssigned(ctx context.Context, userID uuid.UUID, roleID uuid.UUID) (bool, []string, error)
	CanUserRoleBeRevoked(ctx context.Context, userID uuid.UUID, roleID uuid.UUID) (bool, []string, error)
	CanUserAccessResource(ctx context.Context, userID uuid.UUID, resource string, action string) (bool, []string, error)

	// User Activity and Analytics
	GetUserActivity(ctx context.Context, userID uuid.UUID, from, to time.Time, pagination *valueobject.Pagination) ([]*entity.AuditLog, error)
	GetUserLoginHistory(ctx context.Context, userID uuid.UUID, pagination *valueobject.Pagination) ([]*entity.AuditLog, error)
	GetUserStatistics(ctx context.Context, from, to time.Time) (*UserStatistics, error)
	GetUserGrowthMetrics(ctx context.Context, period string) (map[string]interface{}, error)
	GetUserEngagementMetrics(ctx context.Context, userID uuid.UUID, period string) (map[string]interface{}, error)

	// Data Export and Import
	ExportUserData(ctx context.Context, userID uuid.UUID, format string, options map[string]interface{}) ([]byte, error)
	ExportUsersData(ctx context.Context, userIDs []uuid.UUID, format string, options map[string]interface{}) ([]byte, error)
	ImportUsers(ctx context.Context, data []byte, format string, options map[string]interface{}, importedBy uuid.UUID) (*UserBulkOperationResult, error)

	// Compliance and Privacy
	AnonymizeUser(ctx context.Context, userID uuid.UUID, anonymizedBy uuid.UUID, reason string) (*UserOperationResult, error)
	GetDataRetentionCandidates(ctx context.Context, retentionPeriod time.Duration) ([]*entity.User, error)
	ProcessDataRetention(ctx context.Context, retentionPeriod time.Duration, processedBy uuid.UUID) (*UserBulkOperationResult, error)
	GetComplianceReport(ctx context.Context, from, to time.Time) (map[string]interface{}, error)

	// Audit and Logging
	LogUserAction(ctx context.Context, userID uuid.UUID, action string, details map[string]interface{}, performedBy uuid.UUID) error
	GetUserAuditLog(ctx context.Context, userID uuid.UUID, pagination *valueobject.Pagination) ([]*entity.AuditLog, error)

	// Health and Monitoring
	HealthCheck(ctx context.Context) error
	GetServiceMetrics(ctx context.Context) (map[string]interface{}, error)
}

// userService implements UserService interface
type userService struct {
	userRepo       repository.UserRepository
	roleRepo       repository.RoleRepository
	permissionRepo repository.PermissionRepository
	auditRepo      repository.AuditRepository
	emailService   EmailService
	cacheService   CacheService
}

// NewUserService creates a new user service instance
func NewUserService(
	userRepo repository.UserRepository,
	roleRepo repository.RoleRepository,
	permissionRepo repository.PermissionRepository,
	auditRepo repository.AuditRepository,
	emailService EmailService,
	cacheService CacheService,
) UserService {
	return &userService{
		userRepo:       userRepo,
		roleRepo:       roleRepo,
		permissionRepo: permissionRepo,
		auditRepo:      auditRepo,
		emailService:   emailService,
		cacheService:   cacheService,
	}
}

// CreateUser creates a new user with validation
func (s *userService) CreateUser(ctx context.Context, request *UserCreationRequest) (*entity.User, error) {
	// Validate request
	validationResult, err := s.ValidateUserCreation(ctx, request)
	if err != nil {
		return nil, pkgerrors.NewErrorBuilder().
			Message("Failed to validate user creation").
			Code("USER_CREATION_VALIDATION_FAILED").
			Type(pkgerrors.ErrorTypeValidation).
			Cause(err).
			Build()
	}

	if !validationResult.IsValid {
		return nil, errors.NewValidationError("USER_CREATION_VALIDATION_FAILED", "user creation validation failed")
	}

	// Check for existing username
	exists, err := s.userRepo.ExistsByUsername(ctx, request.Username)
	if err != nil {
		return nil, pkgerrors.NewErrorBuilder().
			Message("Failed to check username existence").
			Code("USER_USERNAME_CHECK_FAILED").
			Type(pkgerrors.ErrorTypeDatabase).
			Cause(err).
			Build()
	}
	if exists {
		return nil, errors.NewBusinessError("USERNAME_ALREADY_EXISTS", "username already exists")
	}

	// Check for existing email
	exists, err = s.userRepo.ExistsByEmail(ctx, request.Email)
	if err != nil {
		return nil, pkgerrors.NewErrorBuilder().
			Message("Failed to check email existence").
			Code("USER_EMAIL_CHECK_FAILED").
			Type(pkgerrors.ErrorTypeDatabase).
			Cause(err).
			Build()
	}
	if exists {
		return nil, errors.NewBusinessError("EMAIL_ALREADY_EXISTS", "email already exists")
	}

	// Create user entity
	user := &entity.User{
		AuditableEntity: &entity.AuditableEntity{
			BaseEntity: entity.BaseEntity{
				ID:        uuid.New(),
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			},
			CreatedBy: request.CreatedBy,
			Version:   1,
		},
		Username:      request.Username,
		Email:         request.Email,
		Status:        entity.UserStatusActive,
		Type:          request.Type,
		EmailVerified: true,
	}

	// Set password hash
	if err := user.SetPassword(request.Password); err != nil {
		return nil, pkgerrors.NewErrorBuilder().
			Message("Failed to set password").
			Code("USER_PASSWORD_SET_FAILED").
			Type(pkgerrors.ErrorTypeValidation).
			Cause(err).
			Build()
	}

	// Set profile if provided
	if request.Profile != nil {
		user.Profile = *request.Profile
	}

	// Set preferences if provided
	if request.Preferences != nil {
		user.Preferences = *request.Preferences
	} else {
		// Set default preferences
		user.Preferences = entity.UserPreferences{
			Language: "en",
			Timezone: "UTC",
			Theme:    "light",
			Notifications: map[string]bool{
				"email": true,
				"push":  true,
				"sms":   false,
			},
		}
	}

	// Generate email verification token
	user.GenerateEmailVerificationToken()

	// Save user to repository
	if err := s.userRepo.Create(ctx, user); err != nil {
		return nil, pkgerrors.NewErrorBuilder().
			Message("Failed to create user").
			Code("USER_CREATION_FAILED").
			Type(pkgerrors.ErrorTypeDatabase).
			Cause(err).
			Build()
	}

	// Send email verification
	if err := s.SendEmailVerification(ctx, user.ID); err != nil {
		// Log error but don't fail user creation
		_ = s.LogUserAction(ctx, user.ID, "email_verification_send_failed", map[string]interface{}{
			"error": err.Error(),
		}, user.ID)
	}

	// Log user creation
	var performedBy uuid.UUID
	if request.CreatedBy != nil {
		performedBy = *request.CreatedBy
	} else {
		performedBy = user.ID // Self-registration
	}
	_ = s.LogUserAction(ctx, user.ID, "user_created", map[string]interface{}{
		"username": user.Username,
		"email":    user.Email,
		"type":     user.Type,
	}, performedBy)

	// Clear cache
	if s.cacheService != nil {
		_ = s.cacheService.Clear(ctx)
	}

	return user, nil
}

// ValidateUserCreation validates user creation request
func (s *userService) ValidateUserCreation(ctx context.Context, request *UserCreationRequest) (*UserValidationResult, error) {
	result := &UserValidationResult{
		IsValid:     true,
		Errors:      []string{},
		Warnings:    []string{},
		Suggestions: []string{},
		ValidatedAt: time.Now(),
		Context:     make(map[string]interface{}),
	}

	// Validate username
	if len(strings.TrimSpace(request.Username)) < 3 {
		result.IsValid = false
		result.Errors = append(result.Errors, "username must be at least 3 characters long")
	}

	if len(request.Username) > 50 {
		result.IsValid = false
		result.Errors = append(result.Errors, "username must not exceed 50 characters")
	}

	if !isAlphanumeric(request.Username) {
		result.IsValid = false
		result.Errors = append(result.Errors, "username must contain only alphanumeric characters")
	}

	// Validate email
	if !isValidEmail(request.Email) {
		result.IsValid = false
		result.Errors = append(result.Errors, "invalid email format")
	}

	if len(request.Email) > 255 {
		result.IsValid = false
		result.Errors = append(result.Errors, "email must not exceed 255 characters")
	}

	// Validate password
	passwordValidation, err := s.ValidatePassword(ctx, request.Password)
	if err != nil {
		return nil, pkgerrors.NewErrorBuilder().
			Message("Failed to validate password").
			Code("USER_PASSWORD_VALIDATION_FAILED").
			Type(pkgerrors.ErrorTypeValidation).
			Cause(err).
			Build()
	}

	if !passwordValidation.IsValid {
		result.IsValid = false
		result.Errors = append(result.Errors, passwordValidation.Errors...)
	}

	// Validate user type
	validTypes := []entity.UserType{entity.UserTypeRegular, entity.UserTypeAdmin, entity.UserTypeSystem, entity.UserTypeGuest}
	validType := false
	for _, validT := range validTypes {
		if request.Type == validT {
			validType = true
			break
		}
	}

	if !validType {
		result.IsValid = false
		result.Errors = append(result.Errors, "invalid user type")
	}

	// Add context information
	result.Context["username_length"] = len(request.Username)
	result.Context["email_length"] = len(request.Email)
	result.Context["user_type"] = request.Type

	return result, nil
}

// ValidatePassword validates password strength
func (s *userService) ValidatePassword(ctx context.Context, password string) (*UserValidationResult, error) {
	result := &UserValidationResult{
		IsValid:     true,
		Errors:      []string{},
		Warnings:    []string{},
		Suggestions: []string{},
		ValidatedAt: time.Now(),
		Context:     make(map[string]interface{}),
	}

	// Check minimum length
	if len(password) < 8 {
		result.IsValid = false
		result.Errors = append(result.Errors, "password must be at least 8 characters long")
	}

	// Check maximum length
	if len(password) > 128 {
		result.IsValid = false
		result.Errors = append(result.Errors, "password must not exceed 128 characters")
	}

	// Check for uppercase letter
	hasUpper := false
	for _, char := range password {
		if char >= 'A' && char <= 'Z' {
			hasUpper = true
			break
		}
	}
	if !hasUpper {
		result.Warnings = append(result.Warnings, "password should contain at least one uppercase letter")
		result.Suggestions = append(result.Suggestions, "add an uppercase letter to strengthen your password")
	}

	// Check for lowercase letter
	hasLower := false
	for _, char := range password {
		if char >= 'a' && char <= 'z' {
			hasLower = true
			break
		}
	}
	if !hasLower {
		result.Warnings = append(result.Warnings, "password should contain at least one lowercase letter")
		result.Suggestions = append(result.Suggestions, "add a lowercase letter to strengthen your password")
	}

	// Check for digit
	hasDigit := false
	for _, char := range password {
		if char >= '0' && char <= '9' {
			hasDigit = true
			break
		}
	}
	if !hasDigit {
		result.Warnings = append(result.Warnings, "password should contain at least one digit")
		result.Suggestions = append(result.Suggestions, "add a number to strengthen your password")
	}

	// Check for special character
	hasSpecial := false
	specialChars := "!@#$%^&*()_+-=[]{}|;:,.<>?"
	for _, char := range password {
		for _, special := range specialChars {
			if char == special {
				hasSpecial = true
				break
			}
		}
		if hasSpecial {
			break
		}
	}
	if !hasSpecial {
		result.Warnings = append(result.Warnings, "password should contain at least one special character")
		result.Suggestions = append(result.Suggestions, "add a special character (!@#$%^&*) to strengthen your password")
	}

	// Calculate strength score
	strengthScore := 0
	if len(password) >= 8 {
		strengthScore += 25
	}
	if hasUpper {
		strengthScore += 25
	}
	if hasLower {
		strengthScore += 25
	}
	if hasDigit {
		strengthScore += 15
	}
	if hasSpecial {
		strengthScore += 10
	}

	result.Context["strength_score"] = strengthScore
	result.Context["password_length"] = len(password)
	result.Context["has_uppercase"] = hasUpper
	result.Context["has_lowercase"] = hasLower
	result.Context["has_digit"] = hasDigit
	result.Context["has_special"] = hasSpecial

	return result, nil
}

// Helper functions
func isAlphanumeric(s string) bool {
	for _, char := range s {
		if !((char >= 'a' && char <= 'z') || (char >= 'A' && char <= 'Z') || (char >= '0' && char <= '9')) {
			return false
		}
	}
	return true
}

func isValidEmail(email string) bool {
	// Basic email validation
	if len(email) == 0 {
		return false
	}

	atIndex := strings.Index(email, "@")
	if atIndex == -1 || atIndex == 0 || atIndex == len(email)-1 {
		return false
	}

	dotIndex := strings.LastIndex(email, ".")
	if dotIndex == -1 || dotIndex <= atIndex+1 || dotIndex == len(email)-1 {
		return false
	}

	return true
}

// Placeholder implementations for remaining methods
// These would be fully implemented in a production system

func (s *userService) UpdateUser(ctx context.Context, userID uuid.UUID, request *UserUpdateRequest) (*entity.User, error) {
	return nil, errors.NewInfrastructureError("USER_SERVICE_NOT_IMPLEMENTED", "UpdateUser not implemented")
}

func (s *userService) DeleteUser(ctx context.Context, userID uuid.UUID, deletedBy uuid.UUID, reason string) error {
	return errors.NewInfrastructureError("USER_SERVICE_NOT_IMPLEMENTED", "DeleteUser not implemented")
}

func (s *userService) RestoreUser(ctx context.Context, userID uuid.UUID, restoredBy uuid.UUID, reason string) error {
	return errors.NewInfrastructureError("USER_SERVICE_NOT_IMPLEMENTED", "RestoreUser not implemented")
}

func (s *userService) ValidateUser(ctx context.Context, user *entity.User) (*UserValidationResult, error) {
	return nil, errors.NewInfrastructureError("USER_SERVICE_NOT_IMPLEMENTED", "ValidateUser not implemented")
}

func (s *userService) ValidateUserUpdate(ctx context.Context, userID uuid.UUID, request *UserUpdateRequest) (*UserValidationResult, error) {
	return nil, errors.NewInfrastructureError("USER_SERVICE_NOT_IMPLEMENTED", "ValidateUserUpdate not implemented")
}

func (s *userService) ValidateUsername(ctx context.Context, username string, excludeUserID *uuid.UUID) (*UserValidationResult, error) {
	return nil, errors.NewInfrastructureError("USER_SERVICE_NOT_IMPLEMENTED", "ValidateUsername not implemented")
}

func (s *userService) ValidateEmail(ctx context.Context, email string, excludeUserID *uuid.UUID) (*UserValidationResult, error) {
	return nil, errors.NewInfrastructureError("USER_SERVICE_NOT_IMPLEMENTED", "ValidateEmail not implemented")
}

func (s *userService) ActivateUser(ctx context.Context, request *UserActivationRequest) (*UserOperationResult, error) {
	return nil, errors.NewInfrastructureError("USER_SERVICE_NOT_IMPLEMENTED", "ActivateUser not implemented")
}

func (s *userService) DeactivateUser(ctx context.Context, request *UserDeactivationRequest) (*UserOperationResult, error) {
	return nil, errors.NewInfrastructureError("USER_SERVICE_NOT_IMPLEMENTED", "DeactivateUser not implemented")
}

func (s *userService) SuspendUser(ctx context.Context, request *UserSuspensionRequest) (*UserOperationResult, error) {
	return nil, errors.NewInfrastructureError("USER_SERVICE_NOT_IMPLEMENTED", "SuspendUser not implemented")
}

func (s *userService) UnsuspendUser(ctx context.Context, userID uuid.UUID, unsuspendedBy uuid.UUID, reason string) (*UserOperationResult, error) {
	return nil, errors.NewInfrastructureError("USER_SERVICE_NOT_IMPLEMENTED", "UnsuspendUser not implemented")
}

func (s *userService) LockUser(ctx context.Context, request *UserLockRequest) (*UserOperationResult, error) {
	return nil, errors.NewInfrastructureError("USER_SERVICE_NOT_IMPLEMENTED", "LockUser not implemented")
}

func (s *userService) UnlockUser(ctx context.Context, userID uuid.UUID, unlockedBy uuid.UUID, reason string) (*UserOperationResult, error) {
	return nil, errors.NewInfrastructureError("USER_SERVICE_NOT_IMPLEMENTED", "UnlockUser not implemented")
}

func (s *userService) ChangePassword(ctx context.Context, request *UserPasswordChangeRequest) (*UserOperationResult, error) {
	return nil, errors.NewInfrastructureError("USER_SERVICE_NOT_IMPLEMENTED", "ChangePassword not implemented")
}

func (s *userService) ResetPassword(ctx context.Context, request *UserPasswordResetRequest) (*UserOperationResult, error) {
	return nil, errors.NewInfrastructureError("USER_SERVICE_NOT_IMPLEMENTED", "ResetPassword not implemented")
}

func (s *userService) GeneratePasswordResetToken(ctx context.Context, email string) (string, error) {
	return "", errors.NewInfrastructureError("USER_SERVICE_NOT_IMPLEMENTED", "GeneratePasswordResetToken not implemented")
}

func (s *userService) ValidatePasswordResetToken(ctx context.Context, token string) (*entity.User, error) {
	return nil, errors.NewInfrastructureError("USER_SERVICE_NOT_IMPLEMENTED", "ValidatePasswordResetToken not implemented")
}

func (s *userService) ExpirePasswordResetToken(ctx context.Context, userID uuid.UUID) error {
	return errors.NewInfrastructureError("USER_SERVICE_NOT_IMPLEMENTED", "ExpirePasswordResetToken not implemented")
}

func (s *userService) SendEmailVerification(ctx context.Context, userID uuid.UUID) error {
	return errors.NewInfrastructureError("USER_SERVICE_NOT_IMPLEMENTED", "SendEmailVerification not implemented")
}

func (s *userService) VerifyEmail(ctx context.Context, userID uuid.UUID, token string) (*UserOperationResult, error) {
	return nil, errors.NewInfrastructureError("USER_SERVICE_NOT_IMPLEMENTED", "VerifyEmail not implemented")
}

func (s *userService) ResendEmailVerification(ctx context.Context, userID uuid.UUID) error {
	return errors.NewInfrastructureError("USER_SERVICE_NOT_IMPLEMENTED", "ResendEmailVerification not implemented")
}

func (s *userService) AssignRoles(ctx context.Context, request *UserRoleAssignmentRequest) (*UserOperationResult, error) {
	return nil, errors.NewInfrastructureError("USER_SERVICE_NOT_IMPLEMENTED", "AssignRoles not implemented")
}

func (s *userService) RevokeRoles(ctx context.Context, userID uuid.UUID, roleIDs []uuid.UUID, revokedBy uuid.UUID, reason string) (*UserOperationResult, error) {
	return nil, errors.NewInfrastructureError("USER_SERVICE_NOT_IMPLEMENTED", "RevokeRoles not implemented")
}

func (s *userService) SyncRoles(ctx context.Context, userID uuid.UUID, roleIDs []uuid.UUID, syncedBy uuid.UUID, reason string) (*UserOperationResult, error) {
	return nil, errors.NewInfrastructureError("USER_SERVICE_NOT_IMPLEMENTED", "SyncRoles not implemented")
}

func (s *userService) GetUserRoles(ctx context.Context, userID uuid.UUID) ([]*entity.Role, error) {
	return nil, errors.NewInfrastructureError("USER_SERVICE_NOT_IMPLEMENTED", "GetUserRoles not implemented")
}

func (s *userService) GetUserPermissions(ctx context.Context, userID uuid.UUID) ([]*entity.Permission, error) {
	return nil, errors.NewInfrastructureError("USER_SERVICE_NOT_IMPLEMENTED", "GetUserPermissions not implemented")
}

func (s *userService) UpdateProfile(ctx context.Context, userID uuid.UUID, profile *entity.UserProfile, updatedBy uuid.UUID) (*UserOperationResult, error) {
	return nil, errors.NewInfrastructureError("USER_SERVICE_NOT_IMPLEMENTED", "UpdateProfile not implemented")
}

func (s *userService) UpdatePreferences(ctx context.Context, userID uuid.UUID, preferences *entity.UserPreferences, updatedBy uuid.UUID) (*UserOperationResult, error) {
	return nil, errors.NewInfrastructureError("USER_SERVICE_NOT_IMPLEMENTED", "UpdatePreferences not implemented")
}

func (s *userService) UploadAvatar(ctx context.Context, userID uuid.UUID, avatarData []byte, contentType string) (*UserOperationResult, error) {
	return nil, errors.NewInfrastructureError("USER_SERVICE_NOT_IMPLEMENTED", "UploadAvatar not implemented")
}

func (s *userService) RemoveAvatar(ctx context.Context, userID uuid.UUID, removedBy uuid.UUID) (*UserOperationResult, error) {
	return nil, errors.NewInfrastructureError("USER_SERVICE_NOT_IMPLEMENTED", "RemoveAvatar not implemented")
}

func (s *userService) SearchUsers(ctx context.Context, criteria repository.UserSearchCriteria, pagination *valueobject.Pagination) ([]*entity.User, error) {
	return nil, errors.NewInfrastructureError("USER_SERVICE_NOT_IMPLEMENTED", "SearchUsers not implemented")
}

func (s *userService) GetUsersByRole(ctx context.Context, roleID uuid.UUID, pagination *valueobject.Pagination) ([]*entity.User, error) {
	return nil, errors.NewInfrastructureError("USER_SERVICE_NOT_IMPLEMENTED", "GetUsersByRole not implemented")
}

func (s *userService) GetUsersByPermission(ctx context.Context, permissionID uuid.UUID, pagination *valueobject.Pagination) ([]*entity.User, error) {
	return nil, errors.NewInfrastructureError("USER_SERVICE_NOT_IMPLEMENTED", "GetUsersByPermission not implemented")
}

func (s *userService) GetUsersByStatus(ctx context.Context, status entity.UserStatus, pagination *valueobject.Pagination) ([]*entity.User, error) {
	return nil, errors.NewInfrastructureError("USER_SERVICE_NOT_IMPLEMENTED", "GetUsersByStatus not implemented")
}

func (s *userService) GetUsersByType(ctx context.Context, userType entity.UserType, pagination *valueobject.Pagination) ([]*entity.User, error) {
	return nil, errors.NewInfrastructureError("USER_SERVICE_NOT_IMPLEMENTED", "GetUsersByType not implemented")
}

func (s *userService) BulkActivateUsers(ctx context.Context, request *UserBulkOperationRequest) (*UserBulkOperationResult, error) {
	return nil, errors.NewInfrastructureError("USER_SERVICE_NOT_IMPLEMENTED", "BulkActivateUsers not implemented")
}

func (s *userService) BulkDeactivateUsers(ctx context.Context, request *UserBulkOperationRequest) (*UserBulkOperationResult, error) {
	return nil, errors.NewInfrastructureError("USER_SERVICE_NOT_IMPLEMENTED", "BulkDeactivateUsers not implemented")
}

func (s *userService) BulkSuspendUsers(ctx context.Context, request *UserBulkOperationRequest) (*UserBulkOperationResult, error) {
	return nil, errors.NewInfrastructureError("USER_SERVICE_NOT_IMPLEMENTED", "BulkSuspendUsers not implemented")
}

func (s *userService) BulkDeleteUsers(ctx context.Context, request *UserBulkOperationRequest) (*UserBulkOperationResult, error) {
	return nil, errors.NewInfrastructureError("USER_SERVICE_NOT_IMPLEMENTED", "BulkDeleteUsers not implemented")
}

func (s *userService) BulkUpdateUsers(ctx context.Context, userIDs []uuid.UUID, updates repository.UserUpdateFields, updatedBy uuid.UUID) (*UserBulkOperationResult, error) {
	return nil, errors.NewInfrastructureError("USER_SERVICE_NOT_IMPLEMENTED", "BulkUpdateUsers not implemented")
}

func (s *userService) BulkAssignRoles(ctx context.Context, userIDs []uuid.UUID, roleIDs []uuid.UUID, assignedBy uuid.UUID, reason string) (*UserBulkOperationResult, error) {
	return nil, errors.NewInfrastructureError("USER_SERVICE_NOT_IMPLEMENTED", "BulkAssignRoles not implemented")
}

func (s *userService) CanUserBeDeleted(ctx context.Context, userID uuid.UUID) (bool, []string, error) {
	return false, nil, errors.NewInfrastructureError("USER_SERVICE_NOT_IMPLEMENTED", "CanUserBeDeleted not implemented")
}

func (s *userService) CanUserBeActivated(ctx context.Context, userID uuid.UUID) (bool, []string, error) {
	return false, nil, errors.NewInfrastructureError("USER_SERVICE_NOT_IMPLEMENTED", "CanUserBeActivated not implemented")
}

func (s *userService) CanUserBeDeactivated(ctx context.Context, userID uuid.UUID) (bool, []string, error) {
	return false, nil, errors.NewInfrastructureError("USER_SERVICE_NOT_IMPLEMENTED", "CanUserBeDeactivated not implemented")
}

func (s *userService) CanUserBeSuspended(ctx context.Context, userID uuid.UUID) (bool, []string, error) {
	return false, nil, errors.NewInfrastructureError("USER_SERVICE_NOT_IMPLEMENTED", "CanUserBeSuspended not implemented")
}

func (s *userService) CanUserRoleBeAssigned(ctx context.Context, userID uuid.UUID, roleID uuid.UUID) (bool, []string, error) {
	return false, nil, errors.NewInfrastructureError("USER_SERVICE_NOT_IMPLEMENTED", "CanUserRoleBeAssigned not implemented")
}

func (s *userService) CanUserRoleBeRevoked(ctx context.Context, userID uuid.UUID, roleID uuid.UUID) (bool, []string, error) {
	return false, nil, errors.NewInfrastructureError("USER_SERVICE_NOT_IMPLEMENTED", "CanUserRoleBeRevoked not implemented")
}

func (s *userService) CanUserAccessResource(ctx context.Context, userID uuid.UUID, resource string, action string) (bool, []string, error) {
	return false, nil, errors.NewInfrastructureError("USER_SERVICE_NOT_IMPLEMENTED", "CanUserAccessResource not implemented")
}

func (s *userService) GetUserActivity(ctx context.Context, userID uuid.UUID, from, to time.Time, pagination *valueobject.Pagination) ([]*entity.AuditLog, error) {
	return nil, errors.NewInfrastructureError("USER_SERVICE_NOT_IMPLEMENTED", "GetUserActivity not implemented")
}

func (s *userService) GetUserLoginHistory(ctx context.Context, userID uuid.UUID, pagination *valueobject.Pagination) ([]*entity.AuditLog, error) {
	return nil, errors.NewInfrastructureError("USER_SERVICE_NOT_IMPLEMENTED", "GetUserLoginHistory not implemented")
}

func (s *userService) GetUserStatistics(ctx context.Context, from, to time.Time) (*UserStatistics, error) {
	return nil, errors.NewInfrastructureError("USER_SERVICE_NOT_IMPLEMENTED", "GetUserStatistics not implemented")
}

func (s *userService) GetUserGrowthMetrics(ctx context.Context, period string) (map[string]interface{}, error) {
	return nil, errors.NewInfrastructureError("USER_SERVICE_NOT_IMPLEMENTED", "GetUserGrowthMetrics not implemented")
}

func (s *userService) GetUserEngagementMetrics(ctx context.Context, userID uuid.UUID, period string) (map[string]interface{}, error) {
	return nil, errors.NewInfrastructureError("USER_SERVICE_NOT_IMPLEMENTED", "GetUserEngagementMetrics not implemented")
}

func (s *userService) ExportUserData(ctx context.Context, userID uuid.UUID, format string, options map[string]interface{}) ([]byte, error) {
	return nil, errors.NewInfrastructureError("USER_SERVICE_NOT_IMPLEMENTED", "ExportUserData not implemented")
}

func (s *userService) ExportUsersData(ctx context.Context, userIDs []uuid.UUID, format string, options map[string]interface{}) ([]byte, error) {
	return nil, errors.NewInfrastructureError("USER_SERVICE_NOT_IMPLEMENTED", "ExportUsersData not implemented")
}

func (s *userService) ImportUsers(ctx context.Context, data []byte, format string, options map[string]interface{}, importedBy uuid.UUID) (*UserBulkOperationResult, error) {
	return nil, errors.NewInfrastructureError("USER_SERVICE_NOT_IMPLEMENTED", "ImportUsers not implemented")
}

func (s *userService) AnonymizeUser(ctx context.Context, userID uuid.UUID, anonymizedBy uuid.UUID, reason string) (*UserOperationResult, error) {
	return nil, errors.NewInfrastructureError("USER_SERVICE_NOT_IMPLEMENTED", "AnonymizeUser not implemented")
}

func (s *userService) GetDataRetentionCandidates(ctx context.Context, retentionPeriod time.Duration) ([]*entity.User, error) {
	return nil, errors.NewInfrastructureError("USER_SERVICE_NOT_IMPLEMENTED", "GetDataRetentionCandidates not implemented")
}

func (s *userService) ProcessDataRetention(ctx context.Context, retentionPeriod time.Duration, processedBy uuid.UUID) (*UserBulkOperationResult, error) {
	return nil, errors.NewInfrastructureError("USER_SERVICE_NOT_IMPLEMENTED", "ProcessDataRetention not implemented")
}

func (s *userService) GetComplianceReport(ctx context.Context, from, to time.Time) (map[string]interface{}, error) {
	return nil, errors.NewInfrastructureError("USER_SERVICE_NOT_IMPLEMENTED", "GetComplianceReport not implemented")
}

func (s *userService) LogUserAction(ctx context.Context, userID uuid.UUID, action string, details map[string]interface{}, performedBy uuid.UUID) error {
	return errors.NewInfrastructureError("USER_SERVICE_NOT_IMPLEMENTED", "LogUserAction not implemented")
}

func (s *userService) GetUserAuditLog(ctx context.Context, userID uuid.UUID, pagination *valueobject.Pagination) ([]*entity.AuditLog, error) {
	return nil, errors.NewInfrastructureError("USER_SERVICE_NOT_IMPLEMENTED", "GetUserAuditLog not implemented")
}

func (s *userService) HealthCheck(ctx context.Context) error {
	return errors.NewInfrastructureError("USER_SERVICE_NOT_IMPLEMENTED", "HealthCheck not implemented")
}

func (s *userService) GetServiceMetrics(ctx context.Context) (map[string]interface{}, error) {
	return nil, errors.NewInfrastructureError("USER_SERVICE_NOT_IMPLEMENTED", "GetServiceMetrics not implemented")
}

// Ensure interface compliance
var _ UserService = (*userService)(nil)
