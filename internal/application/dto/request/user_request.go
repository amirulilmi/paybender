package request

import (
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/golang-devlab-boilerplate/internal/domain/entity"
)

// CreateUserRequest represents a request to create a new user
type CreateUserRequest struct {
	// Username for the new user
	Username string `json:"username" validate:"required,min=3,max=50,alphanum" example:"johndoe"`
	// Email address for the new user
	Email string `json:"email" validate:"required,email,max=255" example:"john.doe@example.com"`
	// Password for the new user
	Password string `json:"password" validate:"required,min=8,max=128" example:"SecurePassword123!"`
	// PasswordConfirm must match password
	PasswordConfirm string `json:"password_confirm" validate:"required,eqfield=Password" example:"SecurePassword123!"`
	// FirstName of the user
	FirstName string `json:"first_name" validate:"required,min=1,max=50" example:"John"`
	// LastName of the user
	LastName string `json:"last_name" validate:"required,min=1,max=50" example:"Doe"`
	// DisplayName for the user (optional)
	DisplayName string `json:"display_name,omitempty" validate:"omitempty,max=200" example:"John Doe"`
	// Phone number (optional)
	Phone string `json:"phone,omitempty" validate:"omitempty,e164" example:"+1234567890"`
	// Bio description (optional)
	Bio string `json:"bio,omitempty" validate:"omitempty,max=1000" example:"Software developer with 5 years of experience"`
	// Avatar URL (optional)
	Avatar string `json:"avatar,omitempty" validate:"omitempty,url,max=500" example:"https://example.com/avatar.jpg"`
	// Address (optional)
	Address string `json:"address,omitempty" validate:"omitempty,max=500" example:"123 Main St, City, State 12345"`
	// Birth date (optional)
	BirthDate *time.Time `json:"birth_date,omitempty" example:"1990-01-01T00:00:00Z"`
	// Gender (optional)
	Gender string `json:"gender,omitempty" validate:"omitempty,oneof=male female other prefer_not_to_say" example:"male"`
	// Website URL (optional)
	Website string `json:"website,omitempty" validate:"omitempty,url,max=500" example:"https://johndoe.com"`
	// User type
	Type entity.UserType `json:"type" validate:"required,oneof=regular admin system guest" example:"regular"`
	// User status
	Status entity.UserStatus `json:"status" validate:"required,oneof=active inactive suspended pending deleted" example:"active"`
	// Email verification status
	EmailVerified bool `json:"email_verified" example:"false"`
	// Role IDs to assign to the user
	RoleIDs []uuid.UUID `json:"role_ids,omitempty" validate:"omitempty,dive,uuid4" example:"[\"550e8400-e29b-41d4-a716-446655440000\"]"`
	// Permission IDs to assign to the user
	PermissionIDs []uuid.UUID `json:"permission_ids,omitempty" validate:"omitempty,dive,uuid4" example:"[\"550e8400-e29b-41d4-a716-446655440001\"]"`
	// Organization ID (optional)
	OrganizationID *uuid.UUID `json:"organization_id,omitempty" validate:"omitempty,uuid4" example:"550e8400-e29b-41d4-a716-446655440002"`
	// User preferences
	Preferences *UserPreferencesRequest `json:"preferences,omitempty"`
	// Force password change on first login
	ForcePasswordChange bool `json:"force_password_change" example:"false"`
	// Send welcome email
	SendWelcomeEmail bool `json:"send_welcome_email" example:"true"`
	// Created by user ID (set by system)
	CreatedBy uuid.UUID `json:"-"`
}

// UpdateUserRequest represents a request to update an existing user
type UpdateUserRequest struct {
	// Username for the user (optional)
	Username *string `json:"username,omitempty" validate:"omitempty,min=3,max=50,alphanum" example:"johndoe"`
	// Email address for the user (optional)
	Email *string `json:"email,omitempty" validate:"omitempty,email,max=255" example:"john.doe@example.com"`
	// FirstName of the user (optional)
	FirstName *string `json:"first_name,omitempty" validate:"omitempty,min=1,max=50" example:"John"`
	// LastName of the user (optional)
	LastName *string `json:"last_name,omitempty" validate:"omitempty,min=1,max=50" example:"Doe"`
	// DisplayName for the user (optional)
	DisplayName *string `json:"display_name,omitempty" validate:"omitempty,max=200" example:"John Doe"`
	// Phone number (optional)
	Phone *string `json:"phone,omitempty" validate:"omitempty,e164" example:"+1234567890"`
	// Bio description (optional)
	Bio *string `json:"bio,omitempty" validate:"omitempty,max=1000" example:"Software developer with 5 years of experience"`
	// Avatar URL (optional)
	Avatar *string `json:"avatar,omitempty" validate:"omitempty,url,max=500" example:"https://example.com/avatar.jpg"`
	// Address (optional)
	Address *string `json:"address,omitempty" validate:"omitempty,max=500" example:"123 Main St, City, State 12345"`
	// Birth date (optional)
	BirthDate *time.Time `json:"birth_date,omitempty" example:"1990-01-01T00:00:00Z"`
	// Gender (optional)
	Gender *string `json:"gender,omitempty" validate:"omitempty,oneof=male female other prefer_not_to_say" example:"male"`
	// Website URL (optional)
	Website *string `json:"website,omitempty" validate:"omitempty,url,max=500" example:"https://johndoe.com"`
	// User type (optional)
	Type *entity.UserType `json:"type,omitempty" validate:"omitempty,oneof=regular admin system guest" example:"regular"`
	// User status (optional)
	Status *entity.UserStatus `json:"status,omitempty" validate:"omitempty,oneof=active inactive suspended pending deleted" example:"active"`
	// Email verification status (optional)
	EmailVerified *bool `json:"email_verified,omitempty" example:"true"`
	// User preferences (optional)
	Preferences *UserPreferencesRequest `json:"preferences,omitempty"`
	// Updated by user ID (set by system)
	UpdatedBy uuid.UUID `json:"-"`
}

// UserPreferencesRequest represents user preferences in requests
type UserPreferencesRequest struct {
	// Language preference
	Language *string `json:"language,omitempty" validate:"omitempty,locale" example:"en"`
	// Timezone preference
	Timezone *string `json:"timezone,omitempty" validate:"omitempty,timezone" example:"America/New_York"`
	// Theme preference
	Theme *string `json:"theme,omitempty" validate:"omitempty,oneof=light dark auto" example:"light"`
	// Notification preferences
	Notifications map[string]bool `json:"notifications,omitempty"`
	// Two-factor authentication enabled
	TwoFactorEnabled *bool `json:"two_factor_enabled,omitempty" example:"false"`
	// Custom metadata
	Metadata map[string]string `json:"metadata,omitempty" example:"{\"custom_field\": \"value\"}"`
}

// ListUsersRequest represents a request to list users with filtering and pagination
type ListUsersRequest struct {
	// Page number (1-based)
	Page int `json:"page" validate:"min=1" example:"1"`
	// Page size (number of items per page)
	PageSize int `json:"page_size" validate:"min=1,max=1000" example:"20"`
	// Search term for username, email, first name, or last name
	Search string `json:"search,omitempty" validate:"omitempty,max=255" example:"john"`
	// Filter by user status
	Status *entity.UserStatus `json:"status,omitempty" validate:"omitempty,oneof=active inactive suspended pending deleted" example:"active"`
	// Filter by user type
	Type *entity.UserType `json:"type,omitempty" validate:"omitempty,oneof=regular admin system guest" example:"regular"`
	// Filter by email verification status
	EmailVerified *bool `json:"email_verified,omitempty" example:"true"`
	// Filter by role names
	Roles []string `json:"roles,omitempty" validate:"omitempty,dive,min=1" example:"[\"admin\", \"user\"]"`
	// Filter by organization ID
	OrganizationID *uuid.UUID `json:"organization_id,omitempty" validate:"omitempty,uuid4" example:"550e8400-e29b-41d4-a716-446655440000"`
	// Filter by creation date range (from)
	CreatedAfter *time.Time `json:"created_after,omitempty" example:"2024-01-01T00:00:00Z"`
	// Filter by creation date range (to)
	CreatedBefore *time.Time `json:"created_before,omitempty" example:"2024-12-31T23:59:59Z"`
	// Filter by last login date range (from)
	LastLoginAfter *time.Time `json:"last_login_after,omitempty" example:"2024-01-01T00:00:00Z"`
	// Filter by last login date range (to)
	LastLoginBefore *time.Time `json:"last_login_before,omitempty" example:"2024-12-31T23:59:59Z"`
	// Filter by locked status
	IsLocked *bool `json:"is_locked,omitempty" example:"false"`
	// Sort field
	SortBy string `json:"sort_by,omitempty" validate:"omitempty,oneof=username email first_name last_name created_at updated_at last_login_at" example:"created_at"`
	// Sort direction
	SortDir string `json:"sort_dir,omitempty" validate:"omitempty,oneof=asc desc" example:"desc"`
	// Include user roles in response
	IncludeRoles bool `json:"include_roles" example:"false"`
	// Include user permissions in response
	IncludePermissions bool `json:"include_permissions" example:"false"`
	// Include user statistics
	IncludeStats bool `json:"include_stats" example:"false"`
}

// GetUserRequest represents a request to get a specific user
type GetUserRequest struct {
	// User ID
	UserID uuid.UUID `json:"user_id" validate:"required,uuid4" example:"550e8400-e29b-41d4-a716-446655440000"`
	// Include user roles in response
	IncludeRoles bool `json:"include_roles" example:"true"`
	// Include user permissions in response
	IncludePermissions bool `json:"include_permissions" example:"true"`
	// Include user audit log
	IncludeAuditLog bool `json:"include_audit_log" example:"false"`
	// Include user statistics
	IncludeStats bool `json:"include_stats" example:"false"`
}

// DeleteUserRequest represents a request to delete a user
type DeleteUserRequest struct {
	// User ID to delete
	UserID uuid.UUID `json:"user_id" validate:"required,uuid4" example:"550e8400-e29b-41d4-a716-446655440000"`
	// Soft delete (default) or hard delete
	HardDelete bool `json:"hard_delete" example:"false"`
	// Reason for deletion
	Reason string `json:"reason,omitempty" validate:"omitempty,max=500" example:"User requested account deletion"`
	// Transfer data to another user ID (optional)
	TransferToUserID *uuid.UUID `json:"transfer_to_user_id,omitempty" validate:"omitempty,uuid4" example:"550e8400-e29b-41d4-a716-446655440001"`
	// Anonymize user data instead of deletion
	Anonymize bool `json:"anonymize" example:"false"`
	// Send notification to user
	SendNotification bool `json:"send_notification" example:"true"`
	// Deleted by user ID (set by system)
	DeletedBy uuid.UUID `json:"-"`
}

// UserChangePasswordRequest represents a request to change user password (admin version)
type UserChangePasswordRequest struct {
	// User ID whose password to change
	UserID uuid.UUID `json:"user_id" validate:"required,uuid4" example:"550e8400-e29b-41d4-a716-446655440000"`
	// Current password (required for self-change)
	CurrentPassword string `json:"current_password,omitempty" validate:"omitempty,min=8,max=128" example:"CurrentPassword123!"`
	// New password
	NewPassword string `json:"new_password" validate:"required,min=8,max=128" example:"NewSecurePassword123!"`
	// New password confirmation
	NewPasswordConfirm string `json:"new_password_confirm" validate:"required,eqfield=NewPassword" example:"NewSecurePassword123!"`
	// Force password change on next login
	ForceChangeOnNextLogin bool `json:"force_change_on_next_login" example:"false"`
	// Invalidate all existing sessions
	InvalidateAllSessions bool `json:"invalidate_all_sessions" example:"true"`
	// Send notification to user
	SendNotification bool `json:"send_notification" example:"true"`
	// Admin override (skip current password validation)
	AdminOverride bool `json:"admin_override" example:"false"`
	// Changed by user ID (set by system)
	ChangedBy uuid.UUID `json:"-"`
}

// AssignRolesRequest represents a request to assign roles to a user
type AssignRolesRequest struct {
	// User ID to assign roles to
	UserID uuid.UUID `json:"user_id" validate:"required,uuid4" example:"550e8400-e29b-41d4-a716-446655440000"`
	// Role IDs to assign
	RoleIDs []uuid.UUID `json:"role_ids" validate:"required,min=1,dive,uuid4" example:"[\"550e8400-e29b-41d4-a716-446655440001\"]"`
	// Replace existing roles (true) or add to existing (false)
	Replace bool `json:"replace" example:"false"`
	// Assigned by user ID (set by system)
	AssignedBy uuid.UUID `json:"-"`
}

// AssignPermissionsRequest represents a request to assign permissions to a user
type AssignPermissionsRequest struct {
	// User ID to assign permissions to
	UserID uuid.UUID `json:"user_id" validate:"required,uuid4" example:"550e8400-e29b-41d4-a716-446655440000"`
	// Permission IDs to assign
	PermissionIDs []uuid.UUID `json:"permission_ids" validate:"required,min=1,dive,uuid4" example:"[\"550e8400-e29b-41d4-a716-446655440001\"]"`
	// Replace existing permissions (true) or add to existing (false)
	Replace bool `json:"replace" example:"false"`
	// Assigned by user ID (set by system)
	AssignedBy uuid.UUID `json:"-"`
}

// SuspendUserRequest represents a request to suspend a user
type SuspendUserRequest struct {
	// User ID to suspend
	UserID uuid.UUID `json:"user_id" validate:"required,uuid4" example:"550e8400-e29b-41d4-a716-446655440000"`
	// Reason for suspension
	Reason string `json:"reason" validate:"required,min=1,max=500" example:"Policy violation"`
	// Suspension duration (optional, if not provided, suspension is indefinite)
	Until *time.Time `json:"until,omitempty" example:"2024-12-31T23:59:59Z"`
	// Suspended by user ID (set by system)
	SuspendedBy uuid.UUID `json:"-"`
}

// RevokeRolesRequest represents a request to revoke roles from a user
type RevokeRolesRequest struct {
	// User ID to revoke roles from
	UserID uuid.UUID `json:"user_id" validate:"required,uuid4" example:"550e8400-e29b-41d4-a716-446655440000"`
	// Role IDs to revoke
	RoleIDs []uuid.UUID `json:"role_ids" validate:"required,min=1,dive,uuid4" example:"[\"550e8400-e29b-41d4-a716-446655440000\"]"`
	// Reason for revocation
	Reason string `json:"reason,omitempty" validate:"omitempty,max=500" example:"Role no longer needed"`
	// Revoked by user ID (set by system)
	RevokedBy uuid.UUID `json:"-"`
}

// BulkUserOperationRequest represents a request for bulk user operations
type BulkUserOperationRequest struct {
	// User IDs to operate on
	UserIDs []uuid.UUID `json:"user_ids" validate:"required,min=1,max=1000,dive,uuid4" example:"[\"550e8400-e29b-41d4-a716-446655440000\"]"`
	// Operation to perform
	Operation string `json:"operation" validate:"required,oneof=activate deactivate suspend delete export" example:"activate"`
	// Additional parameters for the operation
	Parameters map[string]interface{} `json:"parameters,omitempty" swaggerignore:"true"`
	// Reason for the operation
	Reason string `json:"reason,omitempty" validate:"omitempty,max=500" example:"Bulk operation for new employees"`
	// Performed by user ID (set by system)
	PerformedBy uuid.UUID `json:"-"`
}

// Validation methods

// Validate validates the CreateUserRequest
func (r *CreateUserRequest) Validate() error {
	if r.Password != r.PasswordConfirm {
		return fmt.Errorf("password and password confirmation do not match")
	}
	return nil
}

// Validate validates the UpdateUserRequest
func (r *UpdateUserRequest) Validate() error {
	// At least one field must be provided for update
	if r.Username == nil && r.Email == nil && r.FirstName == nil && r.LastName == nil &&
		r.DisplayName == nil && r.Phone == nil && r.Bio == nil && r.Avatar == nil &&
		r.Address == nil && r.BirthDate == nil && r.Gender == nil && r.Website == nil &&
		r.Type == nil && r.Status == nil && r.EmailVerified == nil && r.Preferences == nil {
		return fmt.Errorf("at least one field must be provided for update")
	}
	return nil
}

// Validate validates the UserChangePasswordRequest
func (r *UserChangePasswordRequest) Validate() error {
	if r.NewPassword != r.NewPasswordConfirm {
		return fmt.Errorf("new password and confirmation do not match")
	}
	if !r.AdminOverride && r.CurrentPassword == "" {
		return fmt.Errorf("current password is required unless admin override is enabled")
	}
	return nil
}

// Validate validates the ListUsersRequest
func (r *ListUsersRequest) Validate() error {
	if r.Page < 1 {
		r.Page = 1
	}
	if r.PageSize < 1 {
		r.PageSize = 20
	}
	if r.PageSize > 1000 {
		r.PageSize = 1000
	}
	if r.SortBy == "" {
		r.SortBy = "created_at"
	}
	if r.SortDir == "" {
		r.SortDir = "desc"
	}
	return nil
}

// Validate validates the SuspendUserRequest
func (r *SuspendUserRequest) Validate() error {
	if r.Reason == "" {
		return fmt.Errorf("reason is required")
	}
	if r.Until != nil && r.Until.Before(time.Now()) {
		return fmt.Errorf("suspension end date must be in the future")
	}
	return nil
}

// Validate validates the RevokeRolesRequest
func (r *RevokeRolesRequest) Validate() error {
	if len(r.RoleIDs) == 0 {
		return fmt.Errorf("at least one role ID is required")
	}
	return nil
}

// Validate validates the BulkUserOperationRequest
func (r *BulkUserOperationRequest) Validate() error {
	if len(r.UserIDs) == 0 {
		return fmt.Errorf("at least one user ID is required")
	}
	if len(r.UserIDs) > 1000 {
		return fmt.Errorf("maximum 1000 users allowed per bulk operation")
	}
	validOperations := []string{"activate", "deactivate", "suspend", "delete", "export"}
	for _, op := range validOperations {
		if r.Operation == op {
			return nil
		}
	}
	return fmt.Errorf("invalid operation: %s", r.Operation)
}
