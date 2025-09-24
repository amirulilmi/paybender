package validator

import (
	"regexp"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"

	"github.com/golang-devlab-boilerplate/internal/domain/errors"
	"github.com/golang-devlab-boilerplate/pkg/logger"
)

// UserValidator provides user-specific validation functionality
type UserValidator struct {
	httpValidator *HTTPValidator
	logger        logger.Logger
}

// UserValidationConfig holds user validator configuration
type UserValidationConfig struct {
	UsernameMinLength        int      `json:"username_min_length"`
	UsernameMaxLength        int      `json:"username_max_length"`
	DisplayNameMinLength     int      `json:"display_name_min_length"`
	DisplayNameMaxLength     int      `json:"display_name_max_length"`
	BioMaxLength             int      `json:"bio_max_length"`
	AllowedImageFormats      []string `json:"allowed_image_formats"`
	MaxImageSizeMB           int      `json:"max_image_size_mb"`
	AllowedCountries         []string `json:"allowed_countries"`
	RequirePhoneVerification bool     `json:"require_phone_verification"`
	RequireEmailVerification bool     `json:"require_email_verification"`
	MinAge                   int      `json:"min_age"`
	MaxAge                   int      `json:"max_age"`
}

// UserCreateRequest represents user creation request validation
type UserCreateRequest struct {
	Email           string            `json:"email" validate:"required,email,max=255" binding:"required"`
	Username        string            `json:"username" validate:"required,username,min=3,max=50" binding:"required"`
	Password        string            `json:"password" validate:"required,password,min=8,max=128" binding:"required"`
	ConfirmPassword string            `json:"confirm_password" validate:"required,eqfield=Password" binding:"required"`
	FirstName       string            `json:"first_name" validate:"required,alpha,min=2,max=50" binding:"required"`
	LastName        string            `json:"last_name" validate:"required,alpha,min=2,max=50" binding:"required"`
	DisplayName     string            `json:"display_name" validate:"omitempty,min=2,max=100"`
	PhoneNumber     string            `json:"phone_number" validate:"omitempty,e164"`
	DateOfBirth     string            `json:"date_of_birth" validate:"omitempty,datetime=2006-01-02"`
	Gender          string            `json:"gender" validate:"omitempty,oneof=male female other prefer_not_to_say"`
	CountryCode     string            `json:"country_code" validate:"omitempty,countrycode"`
	LanguageCode    string            `json:"language_code" validate:"omitempty,langcode"`
	Timezone        string            `json:"timezone" validate:"omitempty,timezone"`
	Bio             string            `json:"bio" validate:"omitempty,max=500"`
	Website         string            `json:"website" validate:"omitempty,url"`
	SocialLinks     map[string]string `json:"social_links" validate:"omitempty,dive,keys,oneof=twitter facebook instagram linkedin github,endkeys,url"`
	Preferences     UserPreferences   `json:"preferences" validate:"omitempty"`
	Metadata        map[string]string `json:"metadata" validate:"omitempty,dive,keys,alphanum,endkeys,max=1000"`
	Roles           []string          `json:"roles" validate:"omitempty,dive,oneof=user admin moderator"`
	OrganizationID  string            `json:"organization_id" validate:"omitempty,uuid4"`
	IPAddress       string            `json:"ip_address" validate:"omitempty,ipaddr"`
	UserAgent       string            `json:"user_agent" validate:"omitempty,max=500"`
}

// UserUpdateRequest represents user update request validation
type UserUpdateRequest struct {
	FirstName    string            `json:"first_name" validate:"omitempty,alpha,min=2,max=50"`
	LastName     string            `json:"last_name" validate:"omitempty,alpha,min=2,max=50"`
	DisplayName  string            `json:"display_name" validate:"omitempty,min=2,max=100"`
	PhoneNumber  string            `json:"phone_number" validate:"omitempty,e164"`
	DateOfBirth  string            `json:"date_of_birth" validate:"omitempty,datetime=2006-01-02"`
	Gender       string            `json:"gender" validate:"omitempty,oneof=male female other prefer_not_to_say"`
	CountryCode  string            `json:"country_code" validate:"omitempty,countrycode"`
	LanguageCode string            `json:"language_code" validate:"omitempty,langcode"`
	Timezone     string            `json:"timezone" validate:"omitempty,timezone"`
	Bio          string            `json:"bio" validate:"omitempty,max=500"`
	Website      string            `json:"website" validate:"omitempty,url"`
	SocialLinks  map[string]string `json:"social_links" validate:"omitempty,dive,keys,oneof=twitter facebook instagram linkedin github,endkeys,url"`
	Preferences  UserPreferences   `json:"preferences" validate:"omitempty"`
	Metadata     map[string]string `json:"metadata" validate:"omitempty,dive,keys,alphanum,endkeys,max=1000"`
	IPAddress    string            `json:"ip_address" validate:"omitempty,ipaddr"`
	UserAgent    string            `json:"user_agent" validate:"omitempty,max=500"`
}

// UserPreferences represents user preferences validation
type UserPreferences struct {
	Theme               string `json:"theme" validate:"omitempty,oneof=light dark auto"`
	Language            string `json:"language" validate:"omitempty,langcode"`
	Timezone            string `json:"timezone" validate:"omitempty,timezone"`
	EmailNotifications  bool   `json:"email_notifications" validate:"omitempty"`
	PushNotifications   bool   `json:"push_notifications" validate:"omitempty"`
	SMSNotifications    bool   `json:"sms_notifications" validate:"omitempty"`
	MarketingEmails     bool   `json:"marketing_emails" validate:"omitempty"`
	TwoFactorEnabled    bool   `json:"two_factor_enabled" validate:"omitempty"`
	PrivacyLevel        string `json:"privacy_level" validate:"omitempty,oneof=public private friends"`
	ProfileVisibility   string `json:"profile_visibility" validate:"omitempty,oneof=public private friends"`
	SearchableByEmail   bool   `json:"searchable_by_email" validate:"omitempty"`
	SearchableByPhone   bool   `json:"searchable_by_phone" validate:"omitempty"`
	AllowFriendRequests bool   `json:"allow_friend_requests" validate:"omitempty"`
	ShowOnlineStatus    bool   `json:"show_online_status" validate:"omitempty"`
}

// UserListRequest represents user list request validation
type UserListRequest struct {
	Page          int      `json:"page" validate:"omitempty,min=1" form:"page"`
	PageSize      int      `json:"page_size" validate:"omitempty,min=1,max=100" form:"page_size"`
	Search        string   `json:"search" validate:"omitempty,max=100" form:"search"`
	Status        string   `json:"status" validate:"omitempty,oneof=active inactive suspended banned" form:"status"`
	Role          string   `json:"role" validate:"omitempty,oneof=user admin moderator" form:"role"`
	EmailVerified *bool    `json:"email_verified" validate:"omitempty" form:"email_verified"`
	PhoneVerified *bool    `json:"phone_verified" validate:"omitempty" form:"phone_verified"`
	CountryCode   string   `json:"country_code" validate:"omitempty,countrycode" form:"country_code"`
	CreatedAfter  string   `json:"created_after" validate:"omitempty,datetime=2006-01-02T15:04:05Z07:00" form:"created_after"`
	CreatedBefore string   `json:"created_before" validate:"omitempty,datetime=2006-01-02T15:04:05Z07:00" form:"created_before"`
	SortBy        string   `json:"sort_by" validate:"omitempty,oneof=created_at updated_at username email first_name last_name" form:"sort_by"`
	SortOrder     string   `json:"sort_order" validate:"omitempty,oneof=asc desc" form:"sort_order"`
	Fields        []string `json:"fields" validate:"omitempty,dive,oneof=id username email first_name last_name display_name phone_number status roles created_at updated_at" form:"fields"`
}

// UserSearchRequest represents user search request validation
type UserSearchRequest struct {
	Query        string            `json:"query" validate:"required,min=2,max=100" binding:"required"`
	SearchFields []string          `json:"search_fields" validate:"omitempty,dive,oneof=username email first_name last_name display_name"`
	Filters      UserSearchFilters `json:"filters" validate:"omitempty"`
	Page         int               `json:"page" validate:"omitempty,min=1"`
	PageSize     int               `json:"page_size" validate:"omitempty,min=1,max=50"`
	SortBy       string            `json:"sort_by" validate:"omitempty,oneof=relevance created_at updated_at username"`
	SortOrder    string            `json:"sort_order" validate:"omitempty,oneof=asc desc"`
}

// UserSearchFilters represents user search filters validation
type UserSearchFilters struct {
	Status        string   `json:"status" validate:"omitempty,oneof=active inactive suspended banned"`
	Role          string   `json:"role" validate:"omitempty,oneof=user admin moderator"`
	EmailVerified *bool    `json:"email_verified" validate:"omitempty"`
	PhoneVerified *bool    `json:"phone_verified" validate:"omitempty"`
	CountryCode   string   `json:"country_code" validate:"omitempty,countrycode"`
	AgeRange      AgeRange `json:"age_range" validate:"omitempty"`
	Gender        string   `json:"gender" validate:"omitempty,oneof=male female other prefer_not_to_say"`
}

// AgeRange represents age range validation
type AgeRange struct {
	Min int `json:"min" validate:"omitempty,min=13,max=120"`
	Max int `json:"max" validate:"omitempty,min=13,max=120,gtefield=Min"`
}

// UserStatusUpdateRequest represents user status update request validation
type UserStatusUpdateRequest struct {
	Status    string `json:"status" validate:"required,oneof=active inactive suspended banned" binding:"required"`
	Reason    string `json:"reason" validate:"omitempty,max=500"`
	ExpiresAt string `json:"expires_at" validate:"omitempty,datetime=2006-01-02T15:04:05Z07:00"`
	IPAddress string `json:"ip_address" validate:"omitempty,ipaddr"`
	UserAgent string `json:"user_agent" validate:"omitempty,max=500"`
}

// UserRoleUpdateRequest represents user role update request validation
type UserRoleUpdateRequest struct {
	Roles     []string `json:"roles" validate:"required,min=1,dive,oneof=user admin moderator" binding:"required"`
	Reason    string   `json:"reason" validate:"omitempty,max=500"`
	IPAddress string   `json:"ip_address" validate:"omitempty,ipaddr"`
	UserAgent string   `json:"user_agent" validate:"omitempty,max=500"`
}

// UserPasswordUpdateRequest represents user password update request validation
type UserPasswordUpdateRequest struct {
	CurrentPassword string `json:"current_password" validate:"required,min=8,max=128" binding:"required"`
	NewPassword     string `json:"new_password" validate:"required,password,min=8,max=128" binding:"required"`
	ConfirmPassword string `json:"confirm_password" validate:"required,eqfield=NewPassword" binding:"required"`
	IPAddress       string `json:"ip_address" validate:"omitempty,ipaddr"`
	UserAgent       string `json:"user_agent" validate:"omitempty,max=500"`
}

// UserEmailUpdateRequest represents user email update request validation
type UserEmailUpdateRequest struct {
	NewEmail         string `json:"new_email" validate:"required,email,max=255" binding:"required"`
	Password         string `json:"password" validate:"required,min=8,max=128" binding:"required"`
	VerificationCode string `json:"verification_code" validate:"omitempty,numeric,len=6"`
	IPAddress        string `json:"ip_address" validate:"omitempty,ipaddr"`
	UserAgent        string `json:"user_agent" validate:"omitempty,max=500"`
}

// UserPhoneUpdateRequest represents user phone update request validation
type UserPhoneUpdateRequest struct {
	NewPhoneNumber   string `json:"new_phone_number" validate:"required,e164" binding:"required"`
	Password         string `json:"password" validate:"required,min=8,max=128" binding:"required"`
	VerificationCode string `json:"verification_code" validate:"omitempty,numeric,len=6"`
	IPAddress        string `json:"ip_address" validate:"omitempty,ipaddr"`
	UserAgent        string `json:"user_agent" validate:"omitempty,max=500"`
}

// UserAvatarUploadRequest represents user avatar upload request validation
type UserAvatarUploadRequest struct {
	ImageData string   `json:"image_data" validate:"required,base64" binding:"required"`
	ImageType string   `json:"image_type" validate:"required,oneof=image/jpeg image/png image/webp" binding:"required"`
	CropData  CropData `json:"crop_data" validate:"omitempty"`
	IPAddress string   `json:"ip_address" validate:"omitempty,ipaddr"`
	UserAgent string   `json:"user_agent" validate:"omitempty,max=500"`
}

// CropData represents image crop data validation
type CropData struct {
	X      int `json:"x" validate:"omitempty,min=0"`
	Y      int `json:"y" validate:"omitempty,min=0"`
	Width  int `json:"width" validate:"omitempty,min=1"`
	Height int `json:"height" validate:"omitempty,min=1"`
}

// UserPreferencesUpdateRequest represents user preferences update request validation
type UserPreferencesUpdateRequest struct {
	Preferences UserPreferences `json:"preferences" validate:"required" binding:"required"`
	IPAddress   string          `json:"ip_address" validate:"omitempty,ipaddr"`
	UserAgent   string          `json:"user_agent" validate:"omitempty,max=500"`
}

// UserDeleteRequest represents user deletion request validation
type UserDeleteRequest struct {
	Password      string `json:"password" validate:"required,min=8,max=128" binding:"required"`
	ConfirmDelete bool   `json:"confirm_delete" validate:"required,eq=true" binding:"required"`
	DeleteReason  string `json:"delete_reason" validate:"omitempty,max=1000"`
	DataRetention string `json:"data_retention" validate:"omitempty,oneof=delete anonymize"`
	IPAddress     string `json:"ip_address" validate:"omitempty,ipaddr"`
	UserAgent     string `json:"user_agent" validate:"omitempty,max=500"`
}

// UserExportRequest represents user data export request validation
type UserExportRequest struct {
	Format       string    `json:"format" validate:"required,oneof=json csv xml" binding:"required"`
	DataTypes    []string  `json:"data_types" validate:"required,min=1,dive,oneof=profile posts comments likes follows messages" binding:"required"`
	DateRange    DateRange `json:"date_range" validate:"omitempty"`
	IncludeMedia bool      `json:"include_media" validate:"omitempty"`
	Password     string    `json:"password" validate:"required,min=8,max=128" binding:"required"`
	IPAddress    string    `json:"ip_address" validate:"omitempty,ipaddr"`
	UserAgent    string    `json:"user_agent" validate:"omitempty,max=500"`
}

// DateRange represents date range validation
type DateRange struct {
	StartDate string `json:"start_date" validate:"omitempty,datetime=2006-01-02"`
	EndDate   string `json:"end_date" validate:"omitempty,datetime=2006-01-02,gtefield=StartDate"`
}

// UserBulkActionRequest represents user bulk action request validation
type UserBulkActionRequest struct {
	UserIDs   []string `json:"user_ids" validate:"required,min=1,max=100,dive,uuid4" binding:"required"`
	Action    string   `json:"action" validate:"required,oneof=activate deactivate suspend ban delete export" binding:"required"`
	Reason    string   `json:"reason" validate:"omitempty,max=500"`
	ExpiresAt string   `json:"expires_at" validate:"omitempty,datetime=2006-01-02T15:04:05Z07:00"`
	IPAddress string   `json:"ip_address" validate:"omitempty,ipaddr"`
	UserAgent string   `json:"user_agent" validate:"omitempty,max=500"`
}

// NewUserValidator creates a new user validator instance
func NewUserValidator(httpValidator *HTTPValidator, config *UserValidationConfig, logger logger.Logger) *UserValidator {
	if config == nil {
		config = &UserValidationConfig{
			UsernameMinLength:        3,
			UsernameMaxLength:        50,
			DisplayNameMinLength:     2,
			DisplayNameMaxLength:     100,
			BioMaxLength:             500,
			AllowedImageFormats:      []string{"image/jpeg", "image/png", "image/webp"},
			MaxImageSizeMB:           5,
			AllowedCountries:         []string{}, // Empty means all countries allowed
			RequirePhoneVerification: false,
			RequireEmailVerification: true,
			MinAge:                   13,
			MaxAge:                   120,
		}
	}

	userValidator := &UserValidator{
		httpValidator: httpValidator,
		logger:        logger,
	}

	// Register user-specific validation rules
	userValidator.registerUserRules(config)

	return userValidator
}

// ValidateUserCreate validates user creation request
func (uv *UserValidator) ValidateUserCreate(c *gin.Context) (*UserCreateRequest, *ValidationResult) {
	req := &UserCreateRequest{}
	result := uv.httpValidator.ValidateJSON(c, req)

	if !result.Valid {
		return nil, result
	}

	// Additional user creation validations
	uv.validateUserCreateSecurity(req, result)

	return req, result
}

// ValidateUserUpdate validates user update request
func (uv *UserValidator) ValidateUserUpdate(c *gin.Context) (*UserUpdateRequest, *ValidationResult) {
	req := &UserUpdateRequest{}
	result := uv.httpValidator.ValidateJSON(c, req)

	if !result.Valid {
		return nil, result
	}

	// Additional user update validations
	uv.validateUserUpdateSecurity(req, result)

	return req, result
}

// ValidateUserList validates user list request
func (uv *UserValidator) ValidateUserList(c *gin.Context) (*UserListRequest, *ValidationResult) {
	req := &UserListRequest{}
	result := uv.httpValidator.ValidateQuery(c, req)

	if !result.Valid {
		return nil, result
	}

	// Set defaults
	if req.Page == 0 {
		req.Page = 1
	}
	if req.PageSize == 0 {
		req.PageSize = 20
	}
	if req.SortBy == "" {
		req.SortBy = "created_at"
	}
	if req.SortOrder == "" {
		req.SortOrder = "desc"
	}

	return req, result
}

// ValidateUserSearch validates user search request
func (uv *UserValidator) ValidateUserSearch(c *gin.Context) (*UserSearchRequest, *ValidationResult) {
	req := &UserSearchRequest{}
	result := uv.httpValidator.ValidateJSON(c, req)

	if !result.Valid {
		return nil, result
	}

	// Set defaults
	if req.Page == 0 {
		req.Page = 1
	}
	if req.PageSize == 0 {
		req.PageSize = 20
	}
	if req.SortBy == "" {
		req.SortBy = "relevance"
	}
	if req.SortOrder == "" {
		req.SortOrder = "desc"
	}
	if len(req.SearchFields) == 0 {
		req.SearchFields = []string{"username", "first_name", "last_name", "display_name"}
	}

	return req, result
}

// ValidateUserStatusUpdate validates user status update request
func (uv *UserValidator) ValidateUserStatusUpdate(c *gin.Context) (*UserStatusUpdateRequest, *ValidationResult) {
	req := &UserStatusUpdateRequest{}
	result := uv.httpValidator.ValidateJSON(c, req)

	if !result.Valid {
		return nil, result
	}

	// Additional status update validations
	uv.validateUserStatusUpdateSecurity(req, result)

	return req, result
}

// ValidateUserRoleUpdate validates user role update request
func (uv *UserValidator) ValidateUserRoleUpdate(c *gin.Context) (*UserRoleUpdateRequest, *ValidationResult) {
	req := &UserRoleUpdateRequest{}
	result := uv.httpValidator.ValidateJSON(c, req)

	if !result.Valid {
		return nil, result
	}

	// Additional role update validations
	uv.validateUserRoleUpdateSecurity(req, result)

	return req, result
}

// ValidateUserPasswordUpdate validates user password update request
func (uv *UserValidator) ValidateUserPasswordUpdate(c *gin.Context) (*UserPasswordUpdateRequest, *ValidationResult) {
	req := &UserPasswordUpdateRequest{}
	result := uv.httpValidator.ValidateJSON(c, req)

	if !result.Valid {
		return nil, result
	}

	// Additional password update validations
	uv.validateUserPasswordUpdateSecurity(req, result)

	return req, result
}

// ValidateUserEmailUpdate validates user email update request
func (uv *UserValidator) ValidateUserEmailUpdate(c *gin.Context) (*UserEmailUpdateRequest, *ValidationResult) {
	req := &UserEmailUpdateRequest{}
	result := uv.httpValidator.ValidateJSON(c, req)

	if !result.Valid {
		return nil, result
	}

	// Additional email update validations
	uv.validateUserEmailUpdateSecurity(req, result)

	return req, result
}

// ValidateUserPhoneUpdate validates user phone update request
func (uv *UserValidator) ValidateUserPhoneUpdate(c *gin.Context) (*UserPhoneUpdateRequest, *ValidationResult) {
	req := &UserPhoneUpdateRequest{}
	result := uv.httpValidator.ValidateJSON(c, req)

	if !result.Valid {
		return nil, result
	}

	// Additional phone update validations
	uv.validateUserPhoneUpdateSecurity(req, result)

	return req, result
}

// ValidateUserAvatarUpload validates user avatar upload request
func (uv *UserValidator) ValidateUserAvatarUpload(c *gin.Context) (*UserAvatarUploadRequest, *ValidationResult) {
	req := &UserAvatarUploadRequest{}
	result := uv.httpValidator.ValidateJSON(c, req)

	if !result.Valid {
		return nil, result
	}

	// Additional avatar upload validations
	uv.validateUserAvatarUploadSecurity(req, result)

	return req, result
}

// ValidateUserPreferencesUpdate validates user preferences update request
func (uv *UserValidator) ValidateUserPreferencesUpdate(c *gin.Context) (*UserPreferencesUpdateRequest, *ValidationResult) {
	req := &UserPreferencesUpdateRequest{}
	result := uv.httpValidator.ValidateJSON(c, req)

	if !result.Valid {
		return nil, result
	}

	// Additional preferences update validations
	uv.validateUserPreferencesUpdateSecurity(req, result)

	return req, result
}

// ValidateUserDelete validates user deletion request
func (uv *UserValidator) ValidateUserDelete(c *gin.Context) (*UserDeleteRequest, *ValidationResult) {
	req := &UserDeleteRequest{}
	result := uv.httpValidator.ValidateJSON(c, req)

	if !result.Valid {
		return nil, result
	}

	// Additional user deletion validations
	uv.validateUserDeleteSecurity(req, result)

	return req, result
}

// ValidateUserExport validates user data export request
func (uv *UserValidator) ValidateUserExport(c *gin.Context) (*UserExportRequest, *ValidationResult) {
	req := &UserExportRequest{}
	result := uv.httpValidator.ValidateJSON(c, req)

	if !result.Valid {
		return nil, result
	}

	// Additional user export validations
	uv.validateUserExportSecurity(req, result)

	return req, result
}

// ValidateUserBulkAction validates user bulk action request
func (uv *UserValidator) ValidateUserBulkAction(c *gin.Context) (*UserBulkActionRequest, *ValidationResult) {
	req := &UserBulkActionRequest{}
	result := uv.httpValidator.ValidateJSON(c, req)

	if !result.Valid {
		return nil, result
	}

	// Additional bulk action validations
	uv.validateUserBulkActionSecurity(req, result)

	return req, result
}

// registerUserRules registers user-specific validation rules
func (uv *UserValidator) registerUserRules(config *UserValidationConfig) {
	// Register display name validation
	uv.httpValidator.RegisterCustomRule(CustomValidationRule{
		Tag:         "display_name",
		Func:        uv.validateDisplayName,
		Message:     "Invalid display name format",
		Description: "Validates display name format and content",
	})

	// Register bio validation
	uv.httpValidator.RegisterCustomRule(CustomValidationRule{
		Tag:         "bio_content",
		Func:        uv.validateBioContent,
		Message:     "Bio contains inappropriate content",
		Description: "Validates bio content for inappropriate language",
	})

	// Register social link validation
	uv.httpValidator.RegisterCustomRule(CustomValidationRule{
		Tag:         "social_link",
		Func:        uv.validateSocialLink,
		Message:     "Invalid social media link",
		Description: "Validates social media link format",
	})

	// Register age validation
	uv.httpValidator.RegisterCustomRule(CustomValidationRule{
		Tag:         "valid_age",
		Func:        uv.validateAge(config.MinAge, config.MaxAge),
		Message:     "Age is not within allowed range",
		Description: "Validates user age is within allowed range",
	})

	// Register username uniqueness format
	uv.httpValidator.RegisterCustomRule(CustomValidationRule{
		Tag:         "username_format",
		Func:        uv.validateUsernameFormat,
		Message:     "Username format is invalid",
		Description: "Validates username format and characters",
	})
}

// Security validation methods

// validateUserCreateSecurity performs additional security validations for user creation
func (uv *UserValidator) validateUserCreateSecurity(req *UserCreateRequest, result *ValidationResult) {
	// Validate email format more strictly
	if !IsValidEmail(req.Email) {
		result.Errors = append(result.Errors, errors.ValidationFieldError{
			Field:   "email",
			Message: "Invalid email format",
			Constraints: []errors.ValidationConstraint{{
				Type:    errors.ValidationTypeFormat,
				Field:   "email",
				Message: "Invalid email format",
				Code:    "FIELD_INVALID_EMAIL",
			}},
		})
	}

	// Validate password confirmation
	if req.Password != req.ConfirmPassword {
		result.Errors = append(result.Errors, errors.ValidationFieldError{
			Field:   "confirm_password",
			Message: "Password confirmation does not match",
			Constraints: []errors.ValidationConstraint{{
				Type:    errors.ValidationTypePattern,
				Field:   "confirm_password",
				Message: "Password confirmation does not match",
				Code:    "FIELD_NOT_MATCHING",
			}},
		})
	}

	// Validate username format
	if !uv.isValidUsernameFormat(req.Username) {
		result.Errors = append(result.Errors, errors.ValidationFieldError{
			Field:   "username",
			Message: "Username contains invalid characters",
			Constraints: []errors.ValidationConstraint{{
				Type:    errors.ValidationTypePattern,
				Field:   "username",
				Message: "Username format is invalid",
				Code:    "FIELD_INVALID_USERNAME",
			}},
		})
	}

	// Validate age if date of birth is provided
	if req.DateOfBirth != "" {
		if !uv.isValidAge(req.DateOfBirth, 13, 120) {
			result.Errors = append(result.Errors, errors.ValidationFieldError{
				Field:   "date_of_birth",
				Message: "Age must be between 13 and 120 years",
				Constraints: []errors.ValidationConstraint{{
					Type:    errors.ValidationTypeRange,
					Field:   "date_of_birth",
					Message: "Age requirement not met",
					Code:    "FIELD_INVALID_AGE",
				}},
			})
		}
	}

	// Validate social links
	for platform, url := range req.SocialLinks {
		if !uv.isValidSocialLink(platform, url) {
			result.Errors = append(result.Errors, errors.ValidationFieldError{
				Field:   "social_links." + platform,
				Message: "Invalid social media link for " + platform,
				Constraints: []errors.ValidationConstraint{{
					Type:    errors.ValidationTypeFormat,
					Field:   "social_links." + platform,
					Message: "Invalid social link format",
					Code:    "FIELD_INVALID_SOCIAL_LINK",
				}},
			})
		}
	}

	// Update validation result
	result.Valid = len(result.Errors) == 0
	result.ErrorCount = len(result.Errors)
}

// validateUserUpdateSecurity performs additional security validations for user update
func (uv *UserValidator) validateUserUpdateSecurity(req *UserUpdateRequest, result *ValidationResult) {
	// Validate age if date of birth is provided
	if req.DateOfBirth != "" {
		if !uv.isValidAge(req.DateOfBirth, 13, 120) {
			result.Errors = append(result.Errors, errors.ValidationFieldError{
				Field:   "date_of_birth",
				Message: "Age must be between 13 and 120 years",
				Constraints: []errors.ValidationConstraint{{
					Type:    errors.ValidationTypeRange,
					Field:   "date_of_birth",
					Message: "Age requirement not met",
					Code:    "FIELD_INVALID_AGE",
				}},
			})
		}
	}

	// Validate social links
	for platform, url := range req.SocialLinks {
		if !uv.isValidSocialLink(platform, url) {
			result.Errors = append(result.Errors, errors.ValidationFieldError{
				Field:   "social_links." + platform,
				Message: "Invalid social media link for " + platform,
				Constraints: []errors.ValidationConstraint{{
					Type:    errors.ValidationTypeFormat,
					Field:   "social_links." + platform,
					Message: "Invalid social link format",
					Code:    "FIELD_INVALID_SOCIAL_LINK",
				}},
			})
		}
	}

	// Update validation result
	result.Valid = len(result.Errors) == 0
	result.ErrorCount = len(result.Errors)
}

// validateUserStatusUpdateSecurity performs additional security validations for status update
func (uv *UserValidator) validateUserStatusUpdateSecurity(req *UserStatusUpdateRequest, result *ValidationResult) {
	// Validate that suspended/banned status has a reason
	if (req.Status == "suspended" || req.Status == "banned") && strings.TrimSpace(req.Reason) == "" {
		result.Errors = append(result.Errors, errors.ValidationFieldError{
			Field:   "reason",
			Message: "Reason is required for suspended or banned status",
			Constraints: []errors.ValidationConstraint{{
				Type:    errors.ValidationTypeRequired,
				Field:   "reason",
				Message: "Reason is required",
				Code:    "FIELD_REQUIRED",
			}},
		})
	}

	// Update validation result
	result.Valid = len(result.Errors) == 0
	result.ErrorCount = len(result.Errors)
}

// validateUserRoleUpdateSecurity performs additional security validations for role update
func (uv *UserValidator) validateUserRoleUpdateSecurity(req *UserRoleUpdateRequest, result *ValidationResult) {
	// Validate that admin role assignment has a reason
	for _, role := range req.Roles {
		if role == "admin" && strings.TrimSpace(req.Reason) == "" {
			result.Errors = append(result.Errors, errors.ValidationFieldError{
				Field:   "reason",
				Message: "Reason is required for admin role assignment",
				Constraints: []errors.ValidationConstraint{{
					Type:    errors.ValidationTypeRequired,
					Field:   "reason",
					Message: "Reason is required",
					Code:    "FIELD_REQUIRED",
				}},
			})
			break
		}
	}

	// Update validation result
	result.Valid = len(result.Errors) == 0
	result.ErrorCount = len(result.Errors)
}

// validateUserPasswordUpdateSecurity performs additional security validations for password update
func (uv *UserValidator) validateUserPasswordUpdateSecurity(req *UserPasswordUpdateRequest, result *ValidationResult) {
	// Validate password confirmation
	if req.NewPassword != req.ConfirmPassword {
		result.Errors = append(result.Errors, errors.ValidationFieldError{
			Field:   "confirm_password",
			Message: "Password confirmation does not match",
			Constraints: []errors.ValidationConstraint{{
				Type:    errors.ValidationTypePattern,
				Field:   "confirm_password",
				Message: "Password confirmation does not match",
				Code:    "FIELD_NOT_MATCHING",
			}},
		})
	}

	// Validate that new password is different from current
	if req.CurrentPassword == req.NewPassword {
		result.Errors = append(result.Errors, errors.ValidationFieldError{
			Field:   "new_password",
			Message: "New password must be different from current password",
			Constraints: []errors.ValidationConstraint{{
				Type:    errors.ValidationTypePattern,
				Field:   "new_password",
				Message: "New password must be different",
				Code:    "FIELD_SAME_AS_CURRENT",
			}},
		})
	}

	// Update validation result
	result.Valid = len(result.Errors) == 0
	result.ErrorCount = len(result.Errors)
}

// validateUserEmailUpdateSecurity performs additional security validations for email update
func (uv *UserValidator) validateUserEmailUpdateSecurity(req *UserEmailUpdateRequest, result *ValidationResult) {
	// Validate email format more strictly
	if !IsValidEmail(req.NewEmail) {
		result.Errors = append(result.Errors, errors.ValidationFieldError{
			Field:   "new_email",
			Message: "Invalid email format",
			Constraints: []errors.ValidationConstraint{{
				Type:    errors.ValidationTypeFormat,
				Field:   "new_email",
				Message: "Invalid email format",
				Code:    "FIELD_INVALID_EMAIL",
			}},
		})
	}

	// Update validation result
	result.Valid = len(result.Errors) == 0
	result.ErrorCount = len(result.Errors)
}

// validateUserPhoneUpdateSecurity performs additional security validations for phone update
func (uv *UserValidator) validateUserPhoneUpdateSecurity(req *UserPhoneUpdateRequest, result *ValidationResult) {
	// Additional phone validation can be added here
	// Update validation result
	result.Valid = len(result.Errors) == 0
	result.ErrorCount = len(result.Errors)
}

// validateUserAvatarUploadSecurity performs additional security validations for avatar upload
func (uv *UserValidator) validateUserAvatarUploadSecurity(req *UserAvatarUploadRequest, result *ValidationResult) {
	// Validate image data size (basic check)
	if len(req.ImageData) > 10*1024*1024 { // 10MB limit
		result.Errors = append(result.Errors, errors.ValidationFieldError{
			Field:   "image_data",
			Message: "Image data is too large (max 10MB)",
			Constraints: []errors.ValidationConstraint{{
				Type:    errors.ValidationTypeLength,
				Field:   "image_data",
				Message: "Image data too large",
				Code:    "FIELD_TOO_LARGE",
			}},
		})
	}

	// Update validation result
	result.Valid = len(result.Errors) == 0
	result.ErrorCount = len(result.Errors)
}

// validateUserPreferencesUpdateSecurity performs additional security validations for preferences update
func (uv *UserValidator) validateUserPreferencesUpdateSecurity(req *UserPreferencesUpdateRequest, result *ValidationResult) {
	// Additional preferences validation can be added here
	// Update validation result
	result.Valid = len(result.Errors) == 0
	result.ErrorCount = len(result.Errors)
}

// validateUserDeleteSecurity performs additional security validations for user deletion
func (uv *UserValidator) validateUserDeleteSecurity(req *UserDeleteRequest, result *ValidationResult) {
	// Validate confirmation
	if !req.ConfirmDelete {
		result.Errors = append(result.Errors, errors.ValidationFieldError{
			Field:   "confirm_delete",
			Message: "User deletion must be confirmed",
			Constraints: []errors.ValidationConstraint{{
				Type:    errors.ValidationTypeRequired,
				Field:   "confirm_delete",
				Message: "Confirmation required",
				Code:    "FIELD_REQUIRED",
			}},
		})
	}

	// Update validation result
	result.Valid = len(result.Errors) == 0
	result.ErrorCount = len(result.Errors)
}

// validateUserExportSecurity performs additional security validations for user export
func (uv *UserValidator) validateUserExportSecurity(req *UserExportRequest, result *ValidationResult) {
	// Validate date range if provided
	if req.DateRange.StartDate != "" && req.DateRange.EndDate != "" {
		startDate, err1 := time.Parse("2006-01-02", req.DateRange.StartDate)
		endDate, err2 := time.Parse("2006-01-02", req.DateRange.EndDate)

		if err1 == nil && err2 == nil && endDate.Before(startDate) {
			result.Errors = append(result.Errors, errors.ValidationFieldError{
				Field:   "date_range.end_date",
				Message: "End date must be after start date",
				Constraints: []errors.ValidationConstraint{{
					Type:    errors.ValidationTypeRange,
					Field:   "date_range.end_date",
					Message: "Invalid date range",
					Code:    "FIELD_INVALID_RANGE",
				}},
			})
		}
	}

	// Update validation result
	result.Valid = len(result.Errors) == 0
	result.ErrorCount = len(result.Errors)
}

// validateUserBulkActionSecurity performs additional security validations for bulk action
func (uv *UserValidator) validateUserBulkActionSecurity(req *UserBulkActionRequest, result *ValidationResult) {
	// Validate that destructive actions have a reason
	if (req.Action == "suspend" || req.Action == "ban" || req.Action == "delete") && strings.TrimSpace(req.Reason) == "" {
		result.Errors = append(result.Errors, errors.ValidationFieldError{
			Field:   "reason",
			Message: "Reason is required for destructive actions",
			Constraints: []errors.ValidationConstraint{{
				Type:    errors.ValidationTypeRequired,
				Field:   "reason",
				Message: "Reason is required",
				Code:    "FIELD_REQUIRED",
			}},
		})
	}

	// Validate user ID limit
	if len(req.UserIDs) > 100 {
		result.Errors = append(result.Errors, errors.ValidationFieldError{
			Field:   "user_ids",
			Message: "Cannot perform bulk action on more than 100 users at once",
			Constraints: []errors.ValidationConstraint{{
				Type:    errors.ValidationTypeLength,
				Field:   "user_ids",
				Message: "Too many user IDs",
				Code:    "FIELD_TOO_MANY",
			}},
		})
	}

	// Update validation result
	result.Valid = len(result.Errors) == 0
	result.ErrorCount = len(result.Errors)
}

// Custom validation rule functions

// validateDisplayName validates display name format and content
func (uv *UserValidator) validateDisplayName(fl validator.FieldLevel) bool {
	displayName := fl.Field().String()
	if displayName == "" {
		return true // Optional field
	}

	// Display name should not contain only whitespace
	if strings.TrimSpace(displayName) == "" {
		return false
	}

	// Display name should not contain special characters except spaces, hyphens, and apostrophes
	regex := regexp.MustCompile(`^[a-zA-Z0-9\s\-']+$`)
	return regex.MatchString(displayName)
}

// validateBioContent validates bio content for inappropriate language
func (uv *UserValidator) validateBioContent(fl validator.FieldLevel) bool {
	bio := strings.ToLower(fl.Field().String())
	if bio == "" {
		return true // Optional field
	}

	// Basic inappropriate content filter (can be extended)
	inappropriateWords := []string{
		"spam", "scam", "fraud", "hack", "illegal",
	}

	for _, word := range inappropriateWords {
		if strings.Contains(bio, word) {
			return false
		}
	}

	return true
}

// validateSocialLink validates social media link format
func (uv *UserValidator) validateSocialLink(fl validator.FieldLevel) bool {
	url := fl.Field().String()
	if url == "" {
		return true // Optional field
	}

	// Get the tag parameter (platform)
	platform := fl.Param()

	return uv.isValidSocialLink(platform, url)
}

// validateAge creates a validator for age range
func (uv *UserValidator) validateAge(minAge, maxAge int) validator.Func {
	return func(fl validator.FieldLevel) bool {
		dateOfBirth := fl.Field().String()
		if dateOfBirth == "" {
			return true // Optional field
		}

		return uv.isValidAge(dateOfBirth, minAge, maxAge)
	}
}

// validateUsernameFormat validates username format and characters
func (uv *UserValidator) validateUsernameFormat(fl validator.FieldLevel) bool {
	username := fl.Field().String()
	return uv.isValidUsernameFormat(username)
}

// Helper methods

// isValidUsernameFormat validates username format
func (uv *UserValidator) isValidUsernameFormat(username string) bool {
	// Username should be 3-50 characters, alphanumeric with underscores and hyphens
	if len(username) < 3 || len(username) > 50 {
		return false
	}

	// Username should start with alphanumeric character
	if !regexp.MustCompile(`^[a-zA-Z0-9]`).MatchString(username) {
		return false
	}

	// Username should only contain alphanumeric, underscores, and hyphens
	regex := regexp.MustCompile(`^[a-zA-Z0-9_-]+$`)
	return regex.MatchString(username)
}

// isValidAge validates that user age is within allowed range
func (uv *UserValidator) isValidAge(dateOfBirth string, minAge, maxAge int) bool {
	dob, err := time.Parse("2006-01-02", dateOfBirth)
	if err != nil {
		return false
	}

	now := time.Now()
	age := now.Year() - dob.Year()

	// Adjust if birthday hasn't occurred this year
	if now.YearDay() < dob.YearDay() {
		age--
	}

	return age >= minAge && age <= maxAge
}

// isValidSocialLink validates social media link format
func (uv *UserValidator) isValidSocialLink(platform, url string) bool {
	if url == "" {
		return true // Optional
	}

	// Basic URL validation
	if !regexp.MustCompile(`^https?://`).MatchString(url) {
		return false
	}

	// Platform-specific validation
	switch platform {
	case "twitter":
		return regexp.MustCompile(`^https?://(www\.)?(twitter\.com|x\.com)/[a-zA-Z0-9_]+/?$`).MatchString(url)
	case "facebook":
		return regexp.MustCompile(`^https?://(www\.)?facebook\.com/[a-zA-Z0-9.]+/?$`).MatchString(url)
	case "instagram":
		return regexp.MustCompile(`^https?://(www\.)?instagram\.com/[a-zA-Z0-9_.]+/?$`).MatchString(url)
	case "linkedin":
		return regexp.MustCompile(`^https?://(www\.)?linkedin\.com/(in|company)/[a-zA-Z0-9-]+/?$`).MatchString(url)
	case "github":
		return regexp.MustCompile(`^https?://(www\.)?github\.com/[a-zA-Z0-9-]+/?$`).MatchString(url)
	default:
		// Generic URL validation for unknown platforms
		return regexp.MustCompile(`^https?://[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}(/.*)?$`).MatchString(url)
	}
}

// GetHTTPValidator returns the underlying HTTP validator
func (uv *UserValidator) GetHTTPValidator() *HTTPValidator {
	return uv.httpValidator
}

// GetValidationErrors converts ValidationResult to domain validation error
func (uv *UserValidator) GetValidationErrors(result *ValidationResult) *errors.ValidationError {
	return uv.httpValidator.GetValidationErrors(result)
}
