package response

import (
	"time"

	"github.com/google/uuid"

	"github.com/golang-devlab-boilerplate/internal/domain/entity"
)

// UserResponse represents a user in API responses
type UserResponse struct {
	// User ID
	ID uuid.UUID `json:"id" example:"550e8400-e29b-41d4-a716-446655440000"`
	// Username
	Username string `json:"username" example:"johndoe"`
	// Email address
	Email string `json:"email" example:"john.doe@example.com"`
	// First name
	FirstName string `json:"first_name" example:"John"`
	// Last name
	LastName string `json:"last_name" example:"Doe"`
	// Display name
	DisplayName string `json:"display_name,omitempty" example:"John Doe"`
	// Phone number
	Phone string `json:"phone,omitempty" example:"+1234567890"`
	// Bio description
	Bio string `json:"bio,omitempty" example:"Software developer with 5 years of experience"`
	// Avatar URL
	Avatar string `json:"avatar,omitempty" example:"https://example.com/avatar.jpg"`
	// Address
	Address string `json:"address,omitempty" example:"123 Main St, City, State 12345"`
	// Birth date
	BirthDate *time.Time `json:"birth_date,omitempty" example:"1990-01-01T00:00:00Z"`
	// Gender
	Gender string `json:"gender,omitempty" example:"male"`
	// Website URL
	Website string `json:"website,omitempty" example:"https://johndoe.com"`
	// User type
	Type entity.UserType `json:"type" example:"regular"`
	// User status
	Status entity.UserStatus `json:"status" example:"active"`
	// Email verification status
	EmailVerified bool `json:"email_verified" example:"true"`
	// Email verification date
	EmailVerifiedAt *time.Time `json:"email_verified_at,omitempty" example:"2024-01-01T12:00:00Z"`
	// Account locked status
	IsLocked bool `json:"is_locked" example:"false"`
	// Account locked until
	LockedUntil *time.Time `json:"locked_until,omitempty" example:"2024-01-01T12:00:00Z"`
	// Failed login attempts
	FailedLoginAttempts int `json:"failed_login_attempts" example:"0"`
	// Last login date
	LastLoginAt *time.Time `json:"last_login_at,omitempty" example:"2024-01-01T12:00:00Z"`
	// Last login IP
	LastLoginIP string `json:"last_login_ip,omitempty" example:"192.168.1.1"`
	// Password changed date
	PasswordChangedAt *time.Time `json:"password_changed_at,omitempty" example:"2024-01-01T12:00:00Z"`
	// Must change password
	MustChangePassword bool `json:"must_change_password" example:"false"`
	// Two-factor authentication enabled
	TwoFactorEnabled bool `json:"two_factor_enabled" example:"false"`
	// Two-factor authentication secret (never returned)
	TwoFactorSecret string `json:"-"`
	// Backup codes count
	BackupCodesCount int `json:"backup_codes_count" example:"0"`
	// Organization ID
	OrganizationID *uuid.UUID `json:"organization_id,omitempty" example:"550e8400-e29b-41d4-a716-446655440001"`
	// User preferences
	Preferences *UserPreferencesResponse `json:"preferences,omitempty"`
	// User roles (included if requested)
	Roles []RoleResponse `json:"roles,omitempty"`
	// User permissions (included if requested)
	Permissions []PermissionResponse `json:"permissions,omitempty"`
	// User statistics (included if requested)
	Stats *UserStatsResponse `json:"stats,omitempty"`
	// Creation timestamp
	CreatedAt time.Time `json:"created_at" example:"2024-01-01T12:00:00Z"`
	// Last update timestamp
	UpdatedAt time.Time `json:"updated_at" example:"2024-01-01T12:00:00Z"`
	// Deletion timestamp (for soft deletes)
	DeletedAt *time.Time `json:"deleted_at,omitempty" example:"2024-01-01T12:00:00Z"`
	// Created by user ID
	CreatedBy *uuid.UUID `json:"created_by,omitempty" example:"550e8400-e29b-41d4-a716-446655440002"`
	// Updated by user ID
	UpdatedBy *uuid.UUID `json:"updated_by,omitempty" example:"550e8400-e29b-41d4-a716-446655440003"`
	// Deleted by user ID
	DeletedBy *uuid.UUID `json:"deleted_by,omitempty" example:"550e8400-e29b-41d4-a716-446655440004"`
}

// UserPreferencesResponse represents user preferences in responses
type UserPreferencesResponse struct {
	// Language preference
	Language string `json:"language" example:"en"`
	// Timezone preference
	Timezone string `json:"timezone" example:"America/New_York"`
	// Theme preference
	Theme string `json:"theme" example:"light"`
	// Notification preferences
	Notifications map[string]bool `json:"notifications"`
	// Two-factor authentication enabled
	TwoFactorEnabled bool `json:"two_factor_enabled" example:"false"`
	// Custom metadata
	Metadata map[string]string `json:"metadata,omitempty" example:"{\"custom_field\": \"value\"}"`
	// Last updated
	UpdatedAt time.Time `json:"updated_at" example:"2024-01-01T12:00:00Z"`
}

// UserStatsResponse represents user statistics in responses
type UserStatsResponse struct {
	// Total login count
	TotalLogins int64 `json:"total_logins" example:"150"`
	// Total sessions created
	TotalSessions int64 `json:"total_sessions" example:"200"`
	// Active sessions count
	ActiveSessions int64 `json:"active_sessions" example:"3"`
	// Failed login attempts (last 30 days)
	RecentFailedLogins int64 `json:"recent_failed_logins" example:"2"`
	// Password changes count
	PasswordChanges int64 `json:"password_changes" example:"5"`
	// Account age in days
	AccountAgeDays int64 `json:"account_age_days" example:"365"`
	// Days since last login
	DaysSinceLastLogin *int64 `json:"days_since_last_login,omitempty" example:"7"`
	// Days since last password change
	DaysSincePasswordChange *int64 `json:"days_since_password_change,omitempty" example:"90"`
	// Security score (0-100)
	SecurityScore int `json:"security_score" example:"85"`
	// Profile completion percentage
	ProfileCompletion int `json:"profile_completion" example:"75"`
}

// RoleResponse represents a role in API responses
type RoleResponse struct {
	// Role ID
	ID uuid.UUID `json:"id" example:"550e8400-e29b-41d4-a716-446655440000"`
	// Role name
	Name string `json:"name" example:"admin"`
	// Role display name
	DisplayName string `json:"display_name" example:"Administrator"`
	// Role description
	Description string `json:"description,omitempty" example:"Full system access"`
	// Role type
	Type string `json:"type" example:"system"`
	// Role status
	Status string `json:"status" example:"active"`
	// Role permissions (included if requested)
	Permissions []PermissionResponse `json:"permissions,omitempty"`
	// Creation timestamp
	CreatedAt time.Time `json:"created_at" example:"2024-01-01T12:00:00Z"`
	// Last update timestamp
	UpdatedAt time.Time `json:"updated_at" example:"2024-01-01T12:00:00Z"`
}

// PermissionResponse represents a permission in API responses
type PermissionResponse struct {
	// Permission ID
	ID uuid.UUID `json:"id" example:"550e8400-e29b-41d4-a716-446655440000"`
	// Permission name
	Name string `json:"name" example:"users.create"`
	// Permission display name
	DisplayName string `json:"display_name" example:"Create Users"`
	// Permission description
	Description string `json:"description,omitempty" example:"Allows creating new users"`
	// Permission resource
	Resource string `json:"resource" example:"users"`
	// Permission action
	Action string `json:"action" example:"create"`
	// Permission scope
	Scope string `json:"scope,omitempty" example:"organization"`
	// Permission status
	Status string `json:"status" example:"active"`
	// Creation timestamp
	CreatedAt time.Time `json:"created_at" example:"2024-01-01T12:00:00Z"`
	// Last update timestamp
	UpdatedAt time.Time `json:"updated_at" example:"2024-01-01T12:00:00Z"`
}

// CreateUserResponse represents the response after creating a user
type CreateUserResponse struct {
	// Created user
	User UserResponse `json:"user"`
	// Success message
	Message string `json:"message" example:"User created successfully"`
	// Welcome email sent status
	WelcomeEmailSent bool `json:"welcome_email_sent" example:"true"`
	// Temporary password (only if generated)
	TemporaryPassword string `json:"temporary_password,omitempty" example:"TempPass123!"`
	// Password reset token (only if generated)
	PasswordResetToken string `json:"password_reset_token,omitempty" example:"eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."`
	// Email verification token (only if email not verified)
	EmailVerificationToken string `json:"email_verification_token,omitempty" example:"eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."`
}

// UpdateUserResponse represents the response after updating a user
type UpdateUserResponse struct {
	// Updated user
	User UserResponse `json:"user"`
	// Success message
	Message string `json:"message" example:"User updated successfully"`
	// Fields that were updated
	UpdatedFields []string `json:"updated_fields" example:"[\"first_name\", \"last_name\", \"email\"]"`
	// Email verification required (if email was changed)
	EmailVerificationRequired bool `json:"email_verification_required" example:"false"`
	// Email verification token (if email was changed)
	EmailVerificationToken string `json:"email_verification_token,omitempty" example:"eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."`
}

// DeleteUserResponse represents the response after deleting a user
type DeleteUserResponse struct {
	// Success message
	Message string `json:"message" example:"User deleted successfully"`
	// Deletion type (soft or hard)
	DeletionType string `json:"deletion_type" example:"soft"`
	// Data transfer status (if applicable)
	DataTransferred bool `json:"data_transferred" example:"false"`
	// Transfer target user ID (if applicable)
	TransferTargetUserID *uuid.UUID `json:"transfer_target_user_id,omitempty" example:"550e8400-e29b-41d4-a716-446655440001"`
	// Anonymization status
	Anonymized bool `json:"anonymized" example:"false"`
	// Notification sent status
	NotificationSent bool `json:"notification_sent" example:"true"`
	// Deleted at timestamp
	DeletedAt time.Time `json:"deleted_at" example:"2024-01-01T12:00:00Z"`
}

// GetUserResponse represents the response when getting a user
type GetUserResponse struct {
	// User data
	User UserResponse `json:"user"`
	// Success message
	Message string `json:"message" example:"User retrieved successfully"`
}

// PaginationResponse represents pagination information in responses
type PaginationResponse struct {
	// Current page number
	Page int `json:"page" example:"1"`
	// Page size
	PageSize int `json:"page_size" example:"20"`
	// Total number of items
	Total int64 `json:"total" example:"1500"`
	// Total number of pages
	TotalPages int `json:"total_pages" example:"75"`
	// Has next page
	HasNext bool `json:"has_next" example:"true"`
	// Has previous page
	HasPrevious bool `json:"has_previous" example:"false"`
	// Next page number (if available)
	NextPage *int `json:"next_page,omitempty" example:"2"`
	// Previous page number (if available)
	PreviousPage *int `json:"previous_page,omitempty" example:"0"`
}

// ListUsersResponse represents the response when listing users
type ListUsersResponse struct {
	// List of users
	Users []UserResponse `json:"users"`
	// Pagination information
	Pagination PaginationResponse `json:"pagination"`
	// Success message
	Message string `json:"message" example:"Users retrieved successfully"`
	// Total count (may differ from pagination total if filtered)
	TotalCount int64 `json:"total_count" example:"1500"`
	// Filtered count
	FilteredCount int64 `json:"filtered_count" example:"150"`
	// Applied filters
	AppliedFilters map[string]interface{} `json:"applied_filters,omitempty"`
}

// UserChangePasswordResponse represents the response after changing a user's password (admin version)
type UserChangePasswordResponse struct {
	// Success message
	Message string `json:"message" example:"Password changed successfully"`
	// Sessions invalidated count
	SessionsInvalidated int `json:"sessions_invalidated" example:"3"`
	// Notification sent status
	NotificationSent bool `json:"notification_sent" example:"true"`
	// Password strength score
	PasswordStrength int `json:"password_strength" example:"85"`
	// Next password change required date (if applicable)
	NextPasswordChangeRequired *time.Time `json:"next_password_change_required,omitempty" example:"2024-04-01T12:00:00Z"`
}

// AssignRolesResponse represents the response after assigning roles
type AssignRolesResponse struct {
	// Success message
	Message string `json:"message" example:"Roles assigned successfully"`
	// Assigned roles
	AssignedRoles []RoleResponse `json:"assigned_roles"`
	// Removed roles (if replace was true)
	RemovedRoles []RoleResponse `json:"removed_roles,omitempty"`
	// Total roles count
	TotalRoles int `json:"total_roles" example:"3"`
}

// AssignPermissionsResponse represents the response after assigning permissions
type AssignPermissionsResponse struct {
	// Success message
	Message string `json:"message" example:"Permissions assigned successfully"`
	// Assigned permissions
	AssignedPermissions []PermissionResponse `json:"assigned_permissions"`
	// Removed permissions (if replace was true)
	RemovedPermissions []PermissionResponse `json:"removed_permissions,omitempty"`
	// Total permissions count
	TotalPermissions int `json:"total_permissions" example:"15"`
}

// UserBulkOperationResponse represents the response for bulk operations
type UserBulkOperationResponse struct {
	// Success message
	Message string `json:"message" example:"Bulk operation completed"`
	// Operation type
	OperationType string `json:"operation_type" example:"bulk_update"`
	// Total processed count
	TotalProcessed int `json:"total_processed" example:"100"`
	// Success count
	SuccessCount int `json:"success_count" example:"95"`
	// Error count
	ErrorCount int `json:"error_count" example:"5"`
	// Processing errors
	Errors []BulkOperationError `json:"errors,omitempty"`
	// Processing duration
	ProcessingDuration string `json:"processing_duration" example:"2.5s"`
}

// BulkOperationError represents an error in bulk operations
type BulkOperationError struct {
	// User ID that failed
	UserID uuid.UUID `json:"user_id" example:"550e8400-e29b-41d4-a716-446655440000"`
	// Error message
	Error string `json:"error" example:"User not found"`
	// Error code
	ErrorCode string `json:"error_code" example:"USER_NOT_FOUND"`
	// Field that caused the error (if applicable)
	Field string `json:"field,omitempty" example:"email"`
}