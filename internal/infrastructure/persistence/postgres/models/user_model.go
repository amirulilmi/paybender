package models

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"regexp"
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
	UserStatusBlocked   UserStatus = "blocked"
)

// UserType represents the type of user account
type UserType string

const (
	UserTypeRegular UserType = "regular"
	UserTypeAdmin   UserType = "admin"
	UserTypeSystem  UserType = "system"
	UserTypeGuest   UserType = "guest"
)

// User represents a user in the system
type User struct {
	AuditableModel

	// Basic Information
	Username    string     `gorm:"uniqueIndex;not null;size:50" json:"username" validate:"required,min=3,max=50,alphanum"`
	Email       string     `gorm:"uniqueIndex;not null;size:255" json:"email" validate:"required,email,max=255"`
	PhoneNumber *string    `gorm:"uniqueIndex;size:20" json:"phone_number,omitempty" validate:"omitempty,e164"`
	FirstName   string     `gorm:"not null;size:100" json:"first_name" validate:"required,min=1,max=100"`
	LastName    string     `gorm:"not null;size:100" json:"last_name" validate:"required,min=1,max=100"`
	MiddleName  *string    `gorm:"size:100" json:"middle_name,omitempty" validate:"omitempty,max=100"`
	DisplayName *string    `gorm:"size:150" json:"display_name,omitempty" validate:"omitempty,max=150"`
	DateOfBirth *time.Time `gorm:"type:date" json:"date_of_birth,omitempty"`

	// Authentication
	PasswordHash string     `gorm:"not null;size:255" json:"-"`
	Salt         string     `gorm:"not null;size:32" json:"-"`
	LastLoginAt  *time.Time `gorm:"index" json:"last_login_at,omitempty"`
	LoginCount   int64      `gorm:"default:0" json:"login_count"`
	FailedLogins int        `gorm:"default:0" json:"-"`
	LockedUntil  *time.Time `json:"-"`

	// Account Status
	Status      UserStatus `gorm:"not null;default:'pending';index" json:"status"`
	UserType    UserType   `gorm:"not null;default:'regular';index" json:"user_type"`
	IsVerified  bool       `gorm:"default:false;index" json:"is_verified"`
	IsActive    bool       `gorm:"default:true;index" json:"is_active"`
	IsSuperuser bool       `gorm:"default:false;index" json:"is_superuser"`

	// Profile Information
	Avatar   *string `gorm:"size:500" json:"avatar,omitempty"`
	Bio      *string `gorm:"type:text" json:"bio,omitempty"`
	Website  *string `gorm:"size:255" json:"website,omitempty" validate:"omitempty,url"`
	Location *string `gorm:"size:255" json:"location,omitempty"`
	Timezone *string `gorm:"size:50;default:'UTC'" json:"timezone,omitempty"`
	Language *string `gorm:"size:10;default:'en'" json:"language,omitempty"`
	Theme    *string `gorm:"size:20;default:'light'" json:"theme,omitempty"`

	// Security
	TwoFactorEnabled   bool       `gorm:"default:false" json:"two_factor_enabled"`
	TwoFactorSecret    *string    `gorm:"size:32" json:"-"`
	BackupCodes        JSONArray  `gorm:"type:jsonb" json:"-"`
	SecurityQuestions  JSONMap    `gorm:"type:jsonb" json:"-"`
	PasswordChangedAt  *time.Time `json:"password_changed_at,omitempty"`
	MustChangePassword bool       `gorm:"default:false" json:"-"`
	PasswordExpiresAt  *time.Time `json:"-"`

	// Preferences
	Preferences          JSONMap `gorm:"type:jsonb" json:"preferences,omitempty"`
	NotificationSettings JSONMap `gorm:"type:jsonb" json:"notification_settings,omitempty"`
	PrivacySettings      JSONMap `gorm:"type:jsonb" json:"privacy_settings,omitempty"`

	// Verification
	EmailVerifiedAt    *time.Time `json:"email_verified_at,omitempty"`
	PhoneVerifiedAt    *time.Time `json:"phone_verified_at,omitempty"`
	VerificationToken  *string    `gorm:"size:255;index" json:"-"`
	VerificationExpiry *time.Time `json:"-"`

	// Reset Password
	ResetToken       *string    `gorm:"size:255;index" json:"-"`
	ResetTokenExpiry *time.Time `json:"-"`
	ResetAttempts    int        `gorm:"default:0" json:"-"`

	// Relationships
	Roles       []Role        `gorm:"many2many:user_roles;constraint:OnUpdate:CASCADE,OnDelete:CASCADE" json:"roles,omitempty"`
	Permissions []Permission  `gorm:"many2many:user_permissions;constraint:OnUpdate:CASCADE,OnDelete:CASCADE" json:"permissions,omitempty"`
	Sessions    []UserSession `gorm:"foreignKey:UserID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE" json:"-"`
	AuditLogs   []AuditLog    `gorm:"foreignKey:UserID;constraint:OnUpdate:CASCADE,OnDelete:SET NULL" json:"-"`

	// Metadata
	Metadata JSONMap `gorm:"type:jsonb" json:"metadata,omitempty"`
}

// UserSession represents a user session
type UserSession struct {
	BaseModel
	UserID       uuid.UUID `gorm:"type:uuid;not null;index" json:"user_id"`
	SessionToken string    `gorm:"uniqueIndex;not null;size:255" json:"-"`
	RefreshToken *string   `gorm:"uniqueIndex;size:255" json:"-"`
	IPAddress    string    `gorm:"size:45" json:"ip_address"`
	UserAgent    string    `gorm:"size:500" json:"user_agent"`
	ExpiresAt    time.Time `gorm:"not null;index" json:"expires_at"`
	LastUsedAt   time.Time `gorm:"not null" json:"last_used_at"`
	IsActive     bool      `gorm:"default:true;index" json:"is_active"`
	DeviceInfo   JSONMap   `gorm:"type:jsonb" json:"device_info,omitempty"`

	// Relationships
	User User `gorm:"foreignKey:UserID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE" json:"-"`
}

// UserProfile represents extended user profile information
type UserProfile struct {
	BaseModel
	UserID uuid.UUID `gorm:"type:uuid;uniqueIndex;not null" json:"user_id"`

	// Extended Profile
	Title      *string `gorm:"size:100" json:"title,omitempty"`
	Company    *string `gorm:"size:255" json:"company,omitempty"`
	Department *string `gorm:"size:255" json:"department,omitempty"`
	JobTitle   *string `gorm:"size:255" json:"job_title,omitempty"`
	Manager    *string `gorm:"size:255" json:"manager,omitempty"`

	// Contact Information
	WorkPhone   *string `gorm:"size:20" json:"work_phone,omitempty"`
	HomePhone   *string `gorm:"size:20" json:"home_phone,omitempty"`
	WorkEmail   *string `gorm:"size:255" json:"work_email,omitempty"`
	SkypeID     *string `gorm:"size:100" json:"skype_id,omitempty"`
	LinkedInURL *string `gorm:"size:255" json:"linkedin_url,omitempty"`
	TwitterURL  *string `gorm:"size:255" json:"twitter_url,omitempty"`
	GitHubURL   *string `gorm:"size:255" json:"github_url,omitempty"`

	// Address Information
	Address          JSONMap `gorm:"type:jsonb" json:"address,omitempty"`
	EmergencyContact JSONMap `gorm:"type:jsonb" json:"emergency_contact,omitempty"`

	// Professional Information
	Skills         JSONArray `gorm:"type:jsonb" json:"skills,omitempty"`
	Certifications JSONArray `gorm:"type:jsonb" json:"certifications,omitempty"`
	Education      JSONArray `gorm:"type:jsonb" json:"education,omitempty"`
	Experience     JSONArray `gorm:"type:jsonb" json:"experience,omitempty"`

	// Additional Information
	Notes        *string `gorm:"type:text" json:"notes,omitempty"`
	CustomFields JSONMap `gorm:"type:jsonb" json:"custom_fields,omitempty"`

	// Relationships
	User User `gorm:"foreignKey:UserID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE" json:"-"`
}

// TableName returns the table name for User model
func (User) TableName() string {
	return "users"
}

// TableName returns the table name for UserSession model
func (UserSession) TableName() string {
	return "sessions"
}

// TableName returns the table name for UserProfile model
func (UserProfile) TableName() string {
	return "user_profiles"
}

// BeforeCreate hook for User model
func (u *User) BeforeCreate(tx *gorm.DB) error {
	if err := u.AuditableModel.BeforeCreate(tx); err != nil {
		return err
	}

	// Generate salt if not provided
	if u.Salt == "" {
		if err := u.generateSalt(); err != nil {
			return fmt.Errorf("failed to generate salt: %w", err)
		}
	}

	// Normalize email and username
	u.Email = strings.ToLower(strings.TrimSpace(u.Email))
	u.Username = strings.ToLower(strings.TrimSpace(u.Username))

	// Set default values
	if u.Status == "" {
		u.Status = UserStatusPending
	}
	if u.UserType == "" {
		u.UserType = UserTypeRegular
	}
	if u.Timezone == nil {
		timezone := "UTC"
		u.Timezone = &timezone
	}
	if u.Language == nil {
		language := "en"
		u.Language = &language
	}
	if u.Theme == nil {
		theme := "light"
		u.Theme = &theme
	}

	// Initialize preferences if nil
	if u.Preferences == nil {
		u.Preferences = make(JSONMap)
	}
	if u.NotificationSettings == nil {
		u.NotificationSettings = make(JSONMap)
	}
	if u.PrivacySettings == nil {
		u.PrivacySettings = make(JSONMap)
	}

	return nil
}

// BeforeUpdate hook for User model
func (u *User) BeforeUpdate(tx *gorm.DB) error {
	if err := u.AuditableModel.BeforeUpdate(tx); err != nil {
		return err
	}

	// Normalize email and username
	u.Email = strings.ToLower(strings.TrimSpace(u.Email))
	u.Username = strings.ToLower(strings.TrimSpace(u.Username))

	return nil
}

// Validate validates the User model
func (u *User) Validate() error {
	var errors ValidationErrors

	// Username validation
	if u.Username == "" {
		errors.Add("username", "username is required", u.Username)
	} else if len(u.Username) < 3 || len(u.Username) > 50 {
		errors.Add("username", "username must be between 3 and 50 characters", u.Username)
	} else if !isValidUsername(u.Username) {
		errors.Add("username", "username can only contain letters, numbers, and underscores", u.Username)
	}

	// Email validation
	if u.Email == "" {
		errors.Add("email", "email is required", u.Email)
	} else if !isValidEmail(u.Email) {
		errors.Add("email", "invalid email format", u.Email)
	}

	// Name validation
	if u.FirstName == "" {
		errors.Add("first_name", "first name is required", u.FirstName)
	}
	if u.LastName == "" {
		errors.Add("last_name", "last name is required", u.LastName)
	}

	// Phone number validation
	if u.PhoneNumber != nil && *u.PhoneNumber != "" {
		if !isValidPhoneNumber(*u.PhoneNumber) {
			errors.Add("phone_number", "invalid phone number format", *u.PhoneNumber)
		}
	}

	// Website validation
	if u.Website != nil && *u.Website != "" {
		if !isValidURL(*u.Website) {
			errors.Add("website", "invalid website URL", *u.Website)
		}
	}

	if errors.HasErrors() {
		return errors
	}

	return nil
}

// SetPassword sets the user's password with proper hashing
func (u *User) SetPassword(password string) error {
	if len(password) < 8 {
		return fmt.Errorf("password must be at least 8 characters long")
	}

	// Generate salt if not exists
	if u.Salt == "" {
		if err := u.generateSalt(); err != nil {
			return fmt.Errorf("failed to generate salt: %w", err)
		}
	}

	// Hash password with salt
	saltedPassword := password + u.Salt
	hash, err := bcrypt.GenerateFromPassword([]byte(saltedPassword), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("failed to hash password: %w", err)
	}

	u.PasswordHash = string(hash)
	now := time.Now().UTC()
	u.PasswordChangedAt = &now

	return nil
}

// CheckPassword verifies the provided password against the stored hash
func (u *User) CheckPassword(password string) bool {
	if u.PasswordHash == "" || u.Salt == "" {
		return false
	}

	saltedPassword := password + u.Salt
	err := bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(saltedPassword))
	return err == nil
}

// generateSalt generates a random salt for password hashing
func (u *User) generateSalt() error {
	bytes := make([]byte, 16)
	if _, err := rand.Read(bytes); err != nil {
		return err
	}
	u.Salt = hex.EncodeToString(bytes)
	return nil
}

// IsLocked checks if the user account is locked
func (u *User) IsLocked() bool {
	return u.LockedUntil != nil && u.LockedUntil.After(time.Now())
}

// Lock locks the user account for the specified duration
func (u *User) Lock(duration time.Duration) {
	lockUntil := time.Now().Add(duration)
	u.LockedUntil = &lockUntil
}

// Unlock unlocks the user account
func (u *User) Unlock() {
	u.LockedUntil = nil
	u.FailedLogins = 0
}

// IncrementFailedLogins increments the failed login counter
func (u *User) IncrementFailedLogins() {
	u.FailedLogins++
	// Lock account after 5 failed attempts for 30 minutes
	if u.FailedLogins >= 5 {
		u.Lock(30 * time.Minute)
	}
}

// ResetFailedLogins resets the failed login counter
func (u *User) ResetFailedLogins() {
	u.FailedLogins = 0
}

// UpdateLastLogin updates the last login timestamp and increments login count
func (u *User) UpdateLastLogin() {
	now := time.Now().UTC()
	u.LastLoginAt = &now
	u.LoginCount++
	u.ResetFailedLogins()
}

// GetFullName returns the user's full name
func (u *User) GetFullName() string {
	if u.MiddleName != nil && *u.MiddleName != "" {
		return fmt.Sprintf("%s %s %s", u.FirstName, *u.MiddleName, u.LastName)
	}
	return fmt.Sprintf("%s %s", u.FirstName, u.LastName)
}

// GetDisplayName returns the display name or full name
func (u *User) GetDisplayName() string {
	if u.DisplayName != nil && *u.DisplayName != "" {
		return *u.DisplayName
	}
	return u.GetFullName()
}

// IsPasswordExpired checks if the password has expired
func (u *User) IsPasswordExpired() bool {
	return u.PasswordExpiresAt != nil && u.PasswordExpiresAt.Before(time.Now())
}

// GenerateVerificationToken generates a verification token
func (u *User) GenerateVerificationToken() error {
	bytes := make([]byte, 32)
	if _, err := rand.Read(bytes); err != nil {
		return err
	}
	token := hex.EncodeToString(bytes)
	u.VerificationToken = &token
	expiry := time.Now().Add(24 * time.Hour) // Token expires in 24 hours
	u.VerificationExpiry = &expiry
	return nil
}

// GenerateResetToken generates a password reset token
func (u *User) GenerateResetToken() error {
	bytes := make([]byte, 32)
	if _, err := rand.Read(bytes); err != nil {
		return err
	}
	token := hex.EncodeToString(bytes)
	u.ResetToken = &token
	expiry := time.Now().Add(1 * time.Hour) // Token expires in 1 hour
	u.ResetTokenExpiry = &expiry
	u.ResetAttempts = 0
	return nil
}

// IsVerificationTokenValid checks if the verification token is valid
func (u *User) IsVerificationTokenValid(token string) bool {
	return u.VerificationToken != nil &&
		*u.VerificationToken == token &&
		u.VerificationExpiry != nil &&
		u.VerificationExpiry.After(time.Now())
}

// IsResetTokenValid checks if the reset token is valid
func (u *User) IsResetTokenValid(token string) bool {
	return u.ResetToken != nil &&
		*u.ResetToken == token &&
		u.ResetTokenExpiry != nil &&
		u.ResetTokenExpiry.After(time.Now()) &&
		u.ResetAttempts < 3
}

// ClearVerificationToken clears the verification token
func (u *User) ClearVerificationToken() {
	u.VerificationToken = nil
	u.VerificationExpiry = nil
}

// ClearResetToken clears the reset token
func (u *User) ClearResetToken() {
	u.ResetToken = nil
	u.ResetTokenExpiry = nil
	u.ResetAttempts = 0
}

// MarkEmailVerified marks the email as verified
func (u *User) MarkEmailVerified() {
	now := time.Now().UTC()
	u.EmailVerifiedAt = &now
	u.IsVerified = true
	u.ClearVerificationToken()
}

// MarkPhoneVerified marks the phone as verified
func (u *User) MarkPhoneVerified() {
	now := time.Now().UTC()
	u.PhoneVerifiedAt = &now
}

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

// GetAllPermissions returns all permissions (direct + through roles)
func (u *User) GetAllPermissions() []string {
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

	// Convert to slice
	permissions := make([]string, 0, len(permissionMap))
	for permission := range permissionMap {
		permissions = append(permissions, permission)
	}

	return permissions
}

// BeforeCreate hook for UserSession model
func (us *UserSession) BeforeCreate(tx *gorm.DB) error {
	if err := us.BaseModel.BeforeCreate(tx); err != nil {
		return err
	}

	// Generate session token if not provided
	if us.SessionToken == "" {
		if err := us.generateSessionToken(); err != nil {
			return fmt.Errorf("failed to generate session token: %w", err)
		}
	}

	// Set default expiry if not provided
	if us.ExpiresAt.IsZero() {
		us.ExpiresAt = time.Now().Add(24 * time.Hour) // Default 24 hours
	}

	// Set last used time
	us.LastUsedAt = time.Now().UTC()

	return nil
}

// generateSessionToken generates a random session token
func (us *UserSession) generateSessionToken() error {
	bytes := make([]byte, 32)
	if _, err := rand.Read(bytes); err != nil {
		return err
	}
	us.SessionToken = hex.EncodeToString(bytes)
	return nil
}

// IsExpired checks if the session is expired
func (us *UserSession) IsExpired() bool {
	return time.Now().After(us.ExpiresAt)
}

// Extend extends the session expiry
func (us *UserSession) Extend(duration time.Duration) {
	us.ExpiresAt = time.Now().Add(duration)
	us.LastUsedAt = time.Now().UTC()
}

// Deactivate deactivates the session
func (us *UserSession) Deactivate() {
	us.IsActive = false
}

// Validation helper functions
func isValidUsername(username string) bool {
	matched, _ := regexp.MatchString(`^[a-zA-Z0-9_]+$`, username)
	return matched
}

func isValidEmail(email string) bool {
	matched, _ := regexp.MatchString(`^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`, email)
	return matched
}

func isValidPhoneNumber(phone string) bool {
	// Basic E.164 format validation
	matched, _ := regexp.MatchString(`^\+[1-9]\d{1,14}$`, phone)
	return matched
}

func isValidURL(url string) bool {
	matched, _ := regexp.MatchString(`^https?://[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}(/.*)?$`, url)
	return matched
}
