package entity

import (
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

// UserStatus represents the status of a user account
type UserStatus string

const (
	UserStatusActive    UserStatus = "active"
	UserStatusInactive  UserStatus = "inactive"
	UserStatusSuspended UserStatus = "suspended"
	UserStatusPending   UserStatus = "pending"
	UserStatusDeleted   UserStatus = "deleted"
)

// UserType represents the type of user account
type UserType string

const (
	UserTypeRegular UserType = "regular"
	UserTypeAdmin   UserType = "admin"
	UserTypeSystem  UserType = "system"
	UserTypeGuest   UserType = "guest"
)

// UserPreferences represents user preferences and settings
type UserPreferences struct {
	Language         string            `json:"language" gorm:"default:'en'"`
	Timezone         string            `json:"timezone" gorm:"default:'UTC'"`
	Theme            string            `json:"theme" gorm:"default:'light'"`
	Notifications    map[string]bool   `json:"notifications" gorm:"serializer:json"`
	TwoFactorEnabled bool              `json:"two_factor_enabled" gorm:"default:false"`
	Metadata         map[string]string `json:"metadata" gorm:"serializer:json"`
}

// UserProfile represents additional user profile information
type UserProfile struct {
	FirstName   string     `json:"first_name" gorm:"size:100"`
	LastName    string     `json:"last_name" gorm:"size:100"`
	DisplayName string     `json:"display_name" gorm:"size:200"`
	Avatar      string     `json:"avatar" gorm:"size:500"`
	Bio         string     `json:"bio" gorm:"type:text"`
	Phone       string     `json:"phone" gorm:"size:20"`
	Address     string     `json:"address" gorm:"type:text"`
	BirthDate   *time.Time `json:"birth_date"`
	Gender      string     `json:"gender" gorm:"size:20"`
	Website     string     `json:"website" gorm:"size:500"`
}

// User represents a user entity in the system
type User struct {
	*AuditableEntity

	// Core user fields
	Username string `json:"username" gorm:"uniqueIndex;size:50;not null" validate:"required,min=3,max=50,alphanum"`
	Email    string `json:"email" gorm:"uniqueIndex;size:255;not null" validate:"required,email,max=255"`

	// Authentication fields
	PasswordHash      string     `json:"-" gorm:"size:255;not null"`
	PasswordSalt      string     `json:"-" gorm:"size:255"`
	TwoFactorSecret   string     `json:"-" gorm:"size:255"`
	RecoveryToken     string     `json:"-" gorm:"size:255"`
	RecoveryExpiry    *time.Time `json:"-"`
	EmailVerified     bool       `json:"email_verified" gorm:"default:false"`
	EmailVerifyToken  string     `json:"-" gorm:"size:255"`
	EmailVerifyExpiry *time.Time `json:"-"`

	// User status and type
	Status UserStatus `json:"status" gorm:"size:20;default:'pending'" validate:"required,oneof=active inactive suspended pending deleted"`
	Type   UserType   `json:"type" gorm:"size:20;default:'regular'" validate:"required,oneof=regular admin system guest"`

	// Profile information
	Profile UserProfile `json:"profile" gorm:"embedded;embeddedPrefix:profile_"`

	// User preferences
	Preferences UserPreferences `json:"preferences" gorm:"embedded;embeddedPrefix:pref_"`

	// Security and tracking fields
	LastLoginAt       *time.Time `json:"last_login_at"`
	LastLoginIP       string     `json:"last_login_ip" gorm:"size:45"`
	FailedLoginCount  int        `json:"failed_login_count" gorm:"default:0"`
	LastFailedLoginAt *time.Time `json:"last_failed_login_at"`
	LockedUntil       *time.Time `json:"locked_until"`
	PasswordChangedAt *time.Time `json:"password_changed_at"`

	// Relationships
	Roles       []Role       `json:"roles" gorm:"many2many:user_roles;constraint:OnDelete:CASCADE"`
	Permissions []Permission `json:"permissions" gorm:"many2many:user_permissions;constraint:OnDelete:CASCADE"`
	AuditLogs   []AuditLog   `json:"-" gorm:"foreignKey:UserID;constraint:OnDelete:CASCADE"`

	// Soft delete support
	DeletedAt gorm.DeletedAt `json:"-" gorm:"index" swaggerignore:"true"`
}

// TableName returns the table name for the User entity
func (u *User) TableName() string {
	return "users"
}

// BeforeCreate is a GORM hook that runs before creating a user
func (u *User) BeforeCreate(tx *gorm.DB) error {
	if err := u.AuditableEntity.BeforeCreate(tx); err != nil {
		return err
	}

	// Set default values
	if u.Status == "" {
		u.Status = UserStatusPending
	}
	if u.Type == "" {
		u.Type = UserTypeRegular
	}

	// Normalize email
	u.Email = strings.ToLower(strings.TrimSpace(u.Email))

	// Set display name if not provided
	if u.Profile.DisplayName == "" {
		if u.Profile.FirstName != "" && u.Profile.LastName != "" {
			u.Profile.DisplayName = fmt.Sprintf("%s %s", u.Profile.FirstName, u.Profile.LastName)
		} else if u.Profile.FirstName != "" {
			u.Profile.DisplayName = u.Profile.FirstName
		} else {
			u.Profile.DisplayName = u.Username
		}
	}

	// Initialize preferences if not set
	if u.Preferences.Language == "" {
		u.Preferences.Language = "en"
	}
	if u.Preferences.Timezone == "" {
		u.Preferences.Timezone = "UTC"
	}
	if u.Preferences.Theme == "" {
		u.Preferences.Theme = "light"
	}
	if u.Preferences.Notifications == nil {
		u.Preferences.Notifications = map[string]bool{
			"email":     true,
			"push":      true,
			"sms":       false,
			"marketing": false,
		}
	}
	if u.Preferences.Metadata == nil {
		u.Preferences.Metadata = make(map[string]string)
	}

	return nil
}

// BeforeUpdate is a GORM hook that runs before updating a user
func (u *User) BeforeUpdate(tx *gorm.DB) error {
	if err := u.AuditableEntity.BeforeUpdate(tx); err != nil {
		return err
	}

	// Normalize email
	u.Email = strings.ToLower(strings.TrimSpace(u.Email))

	// Update display name if profile changed
	if u.Profile.DisplayName == "" || u.Profile.DisplayName == u.Username {
		if u.Profile.FirstName != "" && u.Profile.LastName != "" {
			u.Profile.DisplayName = fmt.Sprintf("%s %s", u.Profile.FirstName, u.Profile.LastName)
		} else if u.Profile.FirstName != "" {
			u.Profile.DisplayName = u.Profile.FirstName
		} else {
			u.Profile.DisplayName = u.Username
		}
	}

	return nil
}

// Authentication methods

// SetPassword hashes and sets the user's password
func (u *User) SetPassword(password string) error {
	if len(password) < 8 {
		return fmt.Errorf("password must be at least 8 characters long")
	}

	// Generate salt
	salt := uuid.New().String()
	u.PasswordSalt = salt

	// Hash password with salt
	saltedPassword := password + salt
	hash, err := bcrypt.GenerateFromPassword([]byte(saltedPassword), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("failed to hash password: %w", err)
	}

	u.PasswordHash = string(hash)
	u.PasswordChangedAt = &time.Time{}
	*u.PasswordChangedAt = time.Now()

	return nil
}

// CheckPassword verifies if the provided password matches the user's password
func (u *User) CheckPassword(password string) bool {
	if u.PasswordHash == "" || u.PasswordSalt == "" {
		return false
	}

	saltedPassword := password + u.PasswordSalt
	err := bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(saltedPassword))
	return err == nil
}

// IsPasswordExpired checks if the user's password has expired
func (u *User) IsPasswordExpired(maxAge time.Duration) bool {
	if u.PasswordChangedAt == nil {
		return true
	}
	return time.Since(*u.PasswordChangedAt) > maxAge
}

// Account status methods

// IsActive checks if the user account is active
func (u *User) IsActive() bool {
	return u.Status == UserStatusActive
}

// IsLocked checks if the user account is locked
func (u *User) IsLocked() bool {
	if u.LockedUntil == nil {
		return false
	}
	return time.Now().Before(*u.LockedUntil)
}

// IsEmailVerified checks if the user's email is verified
func (u *User) IsEmailVerified() bool {
	return u.EmailVerified
}

// CanLogin checks if the user can log in
func (u *User) CanLogin() bool {
	return u.IsActive() && !u.IsLocked() && u.IsEmailVerified()
}

// Activate activates the user account
func (u *User) Activate() {
	u.Status = UserStatusActive
	u.FailedLoginCount = 0
	u.LockedUntil = nil
}

// Deactivate deactivates the user account
func (u *User) Deactivate() {
	u.Status = UserStatusInactive
}

// Suspend suspends the user account
func (u *User) Suspend() {
	u.Status = UserStatusSuspended
}

// Lock locks the user account for a specified duration
func (u *User) Lock(duration time.Duration) {
	lockUntil := time.Now().Add(duration)
	u.LockedUntil = &lockUntil
}

// Unlock unlocks the user account
func (u *User) Unlock() {
	u.LockedUntil = nil
	u.FailedLoginCount = 0
}

// RecordFailedLogin records a failed login attempt
func (u *User) RecordFailedLogin() {
	u.FailedLoginCount++
	now := time.Now()
	u.LastFailedLoginAt = &now

	// Auto-lock after 5 failed attempts
	if u.FailedLoginCount >= 5 {
		u.Lock(30 * time.Minute)
	}
}

// RecordSuccessfulLogin records a successful login
func (u *User) RecordSuccessfulLogin(ipAddress string) {
	now := time.Now()
	u.LastLoginAt = &now
	u.LastLoginIP = ipAddress
	u.FailedLoginCount = 0
	u.LockedUntil = nil
}

// Email verification methods

// GenerateEmailVerificationToken generates a token for email verification
func (u *User) GenerateEmailVerificationToken() string {
	token := uuid.New().String()
	u.EmailVerifyToken = token
	expiry := time.Now().Add(24 * time.Hour)
	u.EmailVerifyExpiry = &expiry
	return token
}

// VerifyEmail verifies the user's email with the provided token
func (u *User) VerifyEmail(token string) bool {
	if u.EmailVerifyToken == "" || token == "" {
		return false
	}

	if u.EmailVerifyExpiry != nil && time.Now().After(*u.EmailVerifyExpiry) {
		return false
	}

	if u.EmailVerifyToken != token {
		return false
	}

	u.EmailVerified = true
	u.EmailVerifyToken = ""
	u.EmailVerifyExpiry = nil

	return true
}

// Password recovery methods

// GenerateRecoveryToken generates a token for password recovery
func (u *User) GenerateRecoveryToken() string {
	token := uuid.New().String()
	u.RecoveryToken = token
	expiry := time.Now().Add(1 * time.Hour)
	u.RecoveryExpiry = &expiry
	return token
}

// ValidateRecoveryToken validates the password recovery token
func (u *User) ValidateRecoveryToken(token string) bool {
	if u.RecoveryToken == "" || token == "" {
		return false
	}

	if u.RecoveryExpiry != nil && time.Now().After(*u.RecoveryExpiry) {
		return false
	}

	return u.RecoveryToken == token
}

// ResetPassword resets the user's password using a recovery token
func (u *User) ResetPassword(token, newPassword string) error {
	if !u.ValidateRecoveryToken(token) {
		return fmt.Errorf("invalid or expired recovery token")
	}

	if err := u.SetPassword(newPassword); err != nil {
		return err
	}

	u.RecoveryToken = ""
	u.RecoveryExpiry = nil

	return nil
}

// Role and permission methods

// HasRole checks if the user has a specific role
func (u *User) HasRole(roleName string) bool {
	for _, role := range u.Roles {
		if role.Name == roleName {
			return true
		}
	}
	return false
}

// HasPermission checks if the user has a specific permission
func (u *User) HasPermission(permissionName string) bool {
	// Check direct permissions
	for _, permission := range u.Permissions {
		if permission.Name == permissionName {
			return true
		}
	}

	// Check permissions through roles
	for _, role := range u.Roles {
		for _, permission := range role.Permissions {
			if permission.Name == permissionName {
				return true
			}
		}
	}

	return false
}

// HasAnyRole checks if the user has any of the specified roles
func (u *User) HasAnyRole(roleNames ...string) bool {
	for _, roleName := range roleNames {
		if u.HasRole(roleName) {
			return true
		}
	}
	return false
}

// HasAllRoles checks if the user has all of the specified roles
func (u *User) HasAllRoles(roleNames ...string) bool {
	for _, roleName := range roleNames {
		if !u.HasRole(roleName) {
			return false
		}
	}
	return true
}

// GetRoleNames returns a slice of role names
func (u *User) GetRoleNames() []string {
	roleNames := make([]string, len(u.Roles))
	for i, role := range u.Roles {
		roleNames[i] = role.Name
	}
	return roleNames
}

// GetPermissionNames returns a slice of permission names (direct + through roles)
func (u *User) GetPermissionNames() []string {
	permissionMap := make(map[string]bool)

	// Add direct permissions
	for _, permission := range u.Permissions {
		permissionMap[permission.Name] = true
	}

	// Add permissions through roles
	for _, role := range u.Roles {
		for _, permission := range role.Permissions {
			permissionMap[permission.Name] = true
		}
	}

	permissions := make([]string, 0, len(permissionMap))
	for permission := range permissionMap {
		permissions = append(permissions, permission)
	}

	return permissions
}

// Profile methods

// GetFullName returns the user's full name
func (u *User) GetFullName() string {
	if u.Profile.FirstName != "" && u.Profile.LastName != "" {
		return fmt.Sprintf("%s %s", u.Profile.FirstName, u.Profile.LastName)
	}
	if u.Profile.FirstName != "" {
		return u.Profile.FirstName
	}
	if u.Profile.LastName != "" {
		return u.Profile.LastName
	}
	return u.Username
}

// GetDisplayName returns the user's display name
func (u *User) GetDisplayName() string {
	if u.Profile.DisplayName != "" {
		return u.Profile.DisplayName
	}
	return u.GetFullName()
}

// UpdateProfile updates the user's profile information
func (u *User) UpdateProfile(profile UserProfile) {
	u.Profile = profile

	// Update display name if not explicitly set
	if profile.DisplayName == "" {
		if profile.FirstName != "" && profile.LastName != "" {
			u.Profile.DisplayName = fmt.Sprintf("%s %s", profile.FirstName, profile.LastName)
		} else if profile.FirstName != "" {
			u.Profile.DisplayName = profile.FirstName
		} else {
			u.Profile.DisplayName = u.Username
		}
	}
}

// UpdatePreferences updates the user's preferences
func (u *User) UpdatePreferences(preferences UserPreferences) {
	u.Preferences = preferences

	// Ensure required fields have defaults
	if u.Preferences.Language == "" {
		u.Preferences.Language = "en"
	}
	if u.Preferences.Timezone == "" {
		u.Preferences.Timezone = "UTC"
	}
	if u.Preferences.Theme == "" {
		u.Preferences.Theme = "light"
	}
	if u.Preferences.Notifications == nil {
		u.Preferences.Notifications = map[string]bool{
			"email":     true,
			"push":      true,
			"sms":       false,
			"marketing": false,
		}
	}
	if u.Preferences.Metadata == nil {
		u.Preferences.Metadata = make(map[string]string)
	}
}

// Two-factor authentication methods

// EnableTwoFactor enables two-factor authentication
func (u *User) EnableTwoFactor(secret string) {
	u.TwoFactorSecret = secret
	u.Preferences.TwoFactorEnabled = true
}

// DisableTwoFactor disables two-factor authentication
func (u *User) DisableTwoFactor() {
	u.TwoFactorSecret = ""
	u.Preferences.TwoFactorEnabled = false
}

// IsTwoFactorEnabled checks if two-factor authentication is enabled
func (u *User) IsTwoFactorEnabled() bool {
	return u.Preferences.TwoFactorEnabled && u.TwoFactorSecret != ""
}

// Utility methods

// IsAdmin checks if the user is an admin
func (u *User) IsAdmin() bool {
	return u.Type == UserTypeAdmin || u.HasRole("admin")
}

// IsSystem checks if the user is a system user
func (u *User) IsSystem() bool {
	return u.Type == UserTypeSystem
}

// IsGuest checks if the user is a guest
func (u *User) IsGuest() bool {
	return u.Type == UserTypeGuest
}

// ToMap converts the user to a map for JSON serialization (excluding sensitive data)
func (u *User) ToMap() map[string]interface{} {
	return map[string]interface{}{
		"id":             u.ID,
		"username":       u.Username,
		"email":          u.Email,
		"status":         u.Status,
		"type":           u.Type,
		"email_verified": u.EmailVerified,
		"profile":        u.Profile,
		"preferences":    u.Preferences,
		"last_login_at":  u.LastLoginAt,
		"created_at":     u.CreatedAt,
		"updated_at":     u.UpdatedAt,
		"roles":          u.GetRoleNames(),
		"permissions":    u.GetPermissionNames(),
	}
}

// ToPublicMap converts the user to a public map (minimal information)
func (u *User) ToPublicMap() map[string]interface{} {
	return map[string]interface{}{
		"id":           u.ID,
		"username":     u.Username,
		"display_name": u.GetDisplayName(),
		"avatar":       u.Profile.Avatar,
		"status":       u.Status,
		"created_at":   u.CreatedAt,
	}
}

// Validation methods

// Validate validates the user entity
func (u *User) Validate() error {
	if u.Username == "" {
		return fmt.Errorf("username is required")
	}
	if len(u.Username) < 3 || len(u.Username) > 50 {
		return fmt.Errorf("username must be between 3 and 50 characters")
	}
	if u.Email == "" {
		return fmt.Errorf("email is required")
	}
	if len(u.Email) > 255 {
		return fmt.Errorf("email must not exceed 255 characters")
	}
	if u.PasswordHash == "" {
		return fmt.Errorf("password is required")
	}

	return nil
}

// Interfaces for contract adherence

// UserInterface defines the contract for user entities
type UserInterface interface {
	// Authentication methods
	SetPassword(password string) error
	CheckPassword(password string) bool
	IsPasswordExpired(maxAge time.Duration) bool

	// Account status methods
	IsActive() bool
	IsLocked() bool
	IsEmailVerified() bool
	CanLogin() bool
	Activate()
	Deactivate()
	Suspend()
	Lock(duration time.Duration)
	Unlock()
	RecordFailedLogin()
	RecordSuccessfulLogin(ipAddress string)

	// Email verification methods
	GenerateEmailVerificationToken() string
	VerifyEmail(token string) bool

	// Password recovery methods
	GenerateRecoveryToken() string
	ValidateRecoveryToken(token string) bool
	ResetPassword(token, newPassword string) error

	// Role and permission methods
	HasRole(roleName string) bool
	HasPermission(permissionName string) bool
	HasAnyRole(roleNames ...string) bool
	HasAllRoles(roleNames ...string) bool
	GetRoleNames() []string
	GetPermissionNames() []string

	// Profile methods
	GetFullName() string
	GetDisplayName() string
	UpdateProfile(profile UserProfile)
	UpdatePreferences(preferences UserPreferences)

	// Two-factor authentication methods
	EnableTwoFactor(secret string)
	DisableTwoFactor()
	IsTwoFactorEnabled() bool

	// Utility methods
	IsAdmin() bool
	IsSystem() bool
	IsGuest() bool
	ToMap() map[string]interface{}
	ToPublicMap() map[string]interface{}
	Validate() error
}

// Ensure interface is implemented
var _ UserInterface = (*User)(nil)
