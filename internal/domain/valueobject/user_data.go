package valueobject

import (
	"fmt"
	"time"
)

// UserType represents the type of user account
type UserType string

const (
	UserTypeRegular UserType = "regular"
	UserTypeAdmin   UserType = "admin"
	UserTypeSystem  UserType = "system"
	UserTypeGuest   UserType = "guest"
)

// UserProfile represents user profile information for value objects
type UserProfile struct {
	PhoneNumber *string    `json:"phone_number,omitempty"`
	DateOfBirth *time.Time `json:"date_of_birth,omitempty"`
	Gender      *string    `json:"gender,omitempty"`
	Address     *string    `json:"address,omitempty"`
	City        *string    `json:"city,omitempty"`
	Country     *string    `json:"country,omitempty"`
	PostalCode  *string    `json:"postal_code,omitempty"`
	Timezone    *string    `json:"timezone,omitempty"`
	Locale      *string    `json:"locale,omitempty"`
	AvatarURL   *string    `json:"avatar_url,omitempty"`
	Bio         *string    `json:"bio,omitempty"`
	Website     *string    `json:"website,omitempty"`
}

// UserPreferences represents user preferences for value objects
type UserPreferences struct {
	Language             *string `json:"language,omitempty"`
	Theme                *string `json:"theme,omitempty"`
	NotificationsEnabled *bool   `json:"notifications_enabled,omitempty"`
	EmailNotifications   *bool   `json:"email_notifications,omitempty"`
	SMSNotifications     *bool   `json:"sms_notifications,omitempty"`
	PushNotifications    *bool   `json:"push_notifications,omitempty"`
	MarketingEmails      *bool   `json:"marketing_emails,omitempty"`
	TwoFactorEnabled     *bool   `json:"two_factor_enabled,omitempty"`
	SessionTimeout       *int    `json:"session_timeout,omitempty"`
	AutoLogout           *bool   `json:"auto_logout,omitempty"`
	DataRetentionDays    *int    `json:"data_retention_days,omitempty"`
	PrivacyLevel         *string `json:"privacy_level,omitempty"`
}

// CreateUserData represents the data needed to create a new user
type CreateUserData struct {
	Username    string            `json:"username" validate:"required,min=3,max=50,alphanum"`
	Email       string            `json:"email" validate:"required,email"`
	Password    string            `json:"password" validate:"required,min=8"`
	FirstName   *string           `json:"first_name,omitempty"`
	LastName    *string           `json:"last_name,omitempty"`
	UserType    UserType          `json:"user_type" validate:"required,oneof=regular admin system guest"`
	Profile     *UserProfile      `json:"profile,omitempty"`
	Preferences *UserPreferences  `json:"preferences,omitempty"`
	RoleIDs     []string          `json:"role_ids,omitempty"`
	Metadata    map[string]string `json:"metadata,omitempty"`
}

// UpdateUserData represents the data needed to update a user
type UpdateUserData struct {
	UserID      string            `json:"user_id" validate:"required,uuid"`
	FirstName   *string           `json:"first_name,omitempty"`
	LastName    *string           `json:"last_name,omitempty"`
	Email       *string           `json:"email,omitempty" validate:"omitempty,email"`
	Profile     *UserProfile      `json:"profile,omitempty"`
	Preferences *UserPreferences  `json:"preferences,omitempty"`
	Metadata    map[string]string `json:"metadata,omitempty"`
}

// ChangePasswordData represents the data needed to change a user's password
type ChangePasswordData struct {
	UserID      string `json:"user_id" validate:"required,uuid"`
	OldPassword string `json:"old_password" validate:"required"`
	NewPassword string `json:"new_password" validate:"required,min=8"`
}

// ListUsersQuery represents the query parameters for listing users
type ListUsersQuery struct {
	Search          *string                `json:"search,omitempty"`
	Status          *string                `json:"status,omitempty"`
	UserType        *string                `json:"user_type,omitempty"`
	RoleID          *string                `json:"role_id,omitempty"`
	CreatedAfter    *time.Time             `json:"created_after,omitempty"`
	CreatedBefore   *time.Time             `json:"created_before,omitempty"`
	LastLoginAfter  *time.Time             `json:"last_login_after,omitempty"`
	LastLoginBefore *time.Time             `json:"last_login_before,omitempty"`
	Pagination      *Pagination            `json:"pagination,omitempty"`
	Filters         map[string]interface{} `json:"filters,omitempty"`
}

// AssignRolesData represents the data needed to assign roles to a user
type AssignRolesData struct {
	UserID  string   `json:"user_id" validate:"required,uuid"`
	RoleIDs []string `json:"role_ids" validate:"required,min=1"`
}

// AssignPermissionsData represents the data needed to assign permissions to a user
type AssignPermissionsData struct {
	UserID        string   `json:"user_id" validate:"required,uuid"`
	PermissionIDs []string `json:"permission_ids" validate:"required,min=1"`
}

// DeleteUserData represents the data needed to delete a user
type DeleteUserData struct {
	UserID     string `json:"user_id" validate:"required,uuid"`
	SoftDelete bool   `json:"soft_delete"`
	Reason     string `json:"reason,omitempty"`
}

// GetUserQuery represents the query parameters for getting a single user
type GetUserQuery struct {
	UserID             string `json:"user_id" validate:"required,uuid"`
	IncludeRoles       bool   `json:"include_roles"`
	IncludePermissions bool   `json:"include_permissions"`
	IncludeProfile     bool   `json:"include_profile"`
	IncludePreferences bool   `json:"include_preferences"`
}

// Validation methods

// Validate validates the CreateUserData
func (d *CreateUserData) Validate() error {
	if d.Username == "" {
		return fmt.Errorf("username is required")
	}
	if d.Email == "" {
		return fmt.Errorf("email is required")
	}
	if d.Password == "" {
		return fmt.Errorf("password is required")
	}
	if d.UserType == "" {
		d.UserType = UserTypeRegular
	}
	return nil
}

// Validate validates the UpdateUserData
func (d *UpdateUserData) Validate() error {
	if d.UserID == "" {
		return fmt.Errorf("user_id is required")
	}
	return nil
}

// Validate validates the ChangePasswordData
func (d *ChangePasswordData) Validate() error {
	if d.UserID == "" {
		return fmt.Errorf("user_id is required")
	}
	if d.OldPassword == "" {
		return fmt.Errorf("old_password is required")
	}
	if d.NewPassword == "" {
		return fmt.Errorf("new_password is required")
	}
	if d.OldPassword == d.NewPassword {
		return fmt.Errorf("new password must be different from old password")
	}
	return nil
}

// Validate validates the AssignRolesData
func (d *AssignRolesData) Validate() error {
	if d.UserID == "" {
		return fmt.Errorf("user_id is required")
	}
	if len(d.RoleIDs) == 0 {
		return fmt.Errorf("at least one role_id is required")
	}
	return nil
}

// Validate validates the AssignPermissionsData
func (d *AssignPermissionsData) Validate() error {
	if d.UserID == "" {
		return fmt.Errorf("user_id is required")
	}
	if len(d.PermissionIDs) == 0 {
		return fmt.Errorf("at least one permission_id is required")
	}
	return nil
}

// Validate validates the DeleteUserData
func (d *DeleteUserData) Validate() error {
	if d.UserID == "" {
		return fmt.Errorf("user_id is required")
	}
	return nil
}

// Validate validates the GetUserQuery
func (q *GetUserQuery) Validate() error {
	if q.UserID == "" {
		return fmt.Errorf("user_id is required")
	}
	return nil
}
