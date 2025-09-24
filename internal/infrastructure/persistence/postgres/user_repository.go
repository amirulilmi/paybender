package postgres

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/golang-devlab-boilerplate/internal/domain/entity"
	"github.com/golang-devlab-boilerplate/internal/domain/repository"
	"github.com/golang-devlab-boilerplate/internal/domain/valueobject"
	"github.com/golang-devlab-boilerplate/internal/infrastructure/persistence/postgres/models"
	"github.com/golang-devlab-boilerplate/pkg/errors"
	"github.com/golang-devlab-boilerplate/pkg/logger"
)

// UserRepository implements the user repository interface
type UserRepository struct {
	db     *gorm.DB
	logger logger.Logger
}

// NewUserRepository creates a new user repository instance
func NewUserRepository(db *gorm.DB, logger logger.Logger) repository.UserRepository {
	return &UserRepository{
		db:     db,
		logger: logger,
	}
}

// Create creates a new user
func (r *UserRepository) Create(ctx context.Context, user *entity.User) error {
	if user == nil {
		return errors.NewValidationError("user cannot be nil")
	}

	// Convert domain entity to database model
	model := r.domainToModel(user)

	r.logger.Info("Creating user", logger.Fields{"email": user})

	// Create user with transaction
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		r.logger.Info("Creating user in transaction", logger.Fields{"email": user.Email})
		if err := tx.Create(model).Error; err != nil {
			if strings.Contains(err.Error(), "duplicate key") {
				if strings.Contains(err.Error(), "email") {
					return errors.NewConflictError("email already exists")
				}
				if strings.Contains(err.Error(), "username") {
					return errors.NewConflictError("username already exists")
				}
				return errors.NewConflictError("user already exists")
			}
			return errors.NewInternalError("failed to create user " + err.Error())
		}

		r.logger.Info("User created successfully in transaction", logger.Fields{"user_id": model.ID, "email": user.Email})

		// Update the domain entity with generated values
		user.BaseEntity.ID = model.ID
		user.BaseEntity.CreatedAt = model.CreatedAt
		user.BaseEntity.UpdatedAt = model.UpdatedAt
		user.AuditableEntity.Version = model.Version

		return nil
	})

	if err != nil {
		r.logger.Error("Failed to create user", logger.Fields{"error": err.Error(), "user_email": user.Email})
		return err
	}

	r.logger.Info("User created successfully", logger.Fields{"user_id": user.BaseEntity.ID, "email": user.Email})
	return nil
}

// GetByID retrieves a user by ID
func (r *UserRepository) GetByID(ctx context.Context, id uuid.UUID) (*entity.User, error) {
	var model models.User

	err := r.db.WithContext(ctx).
		Preload("Roles").
		Preload("Roles.Permissions").
		Preload("Sessions", "expires_at > ?", time.Now()).
		First(&model, "id = ?", id).Error

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			r.logger.Debug("User not found by ID", logger.Fields{"user_id": id.String()})
			return nil, errors.NewNotFoundError("user not found")
		}
		r.logger.Error("Failed to get user by ID", logger.Fields{"user_id": id.String(), "error": err.Error()})
		return nil, errors.NewInternalError("failed to get user")
	}

	r.logger.Debug("User found by ID", logger.Fields{"user_id": id.String()})

	return r.modelToDomain(&model), nil
}

// GetByEmail retrieves a user by email
func (r *UserRepository) GetByEmail(ctx context.Context, email string) (*entity.User, error) {
	var model models.User

	err := r.db.WithContext(ctx).
		Preload("Roles").
		Preload("Roles.Permissions").
		Preload("Sessions", "expires_at > ?", time.Now()).
		First(&model, "email = ?", strings.ToLower(email)).Error

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			r.logger.Debug("User not found by email", logger.Fields{"email": email})
			return nil, errors.NewNotFoundError("user not found")
		}
		r.logger.Error("Failed to get user by email", logger.Fields{"email": email, "error": err.Error()})
		return nil, errors.NewInternalError("failed to get user by email")
	}

	r.logger.Debug("User found by email", logger.Fields{"email": email, "user_id": model.ID.String()})

	return r.modelToDomain(&model), nil
}

// GetByUsername retrieves a user by username
func (r *UserRepository) GetByUsername(ctx context.Context, username string) (*entity.User, error) {
	var model models.User

	err := r.db.WithContext(ctx).
		Preload("Roles").
		Preload("Roles.Permissions").
		Preload("Sessions", "expires_at > ?", time.Now()).
		First(&model, "username = ?", strings.ToLower(username)).Error

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			r.logger.Debug("User not found by username", logger.Fields{"username": username})
			return nil, errors.NewNotFoundError("user not found")
		}
		r.logger.Error("Failed to get user by username", logger.Fields{"username": username, "error": err.Error()})
		return nil, errors.NewInternalError("failed to get user by username")
	}

	r.logger.Debug("User found by username", logger.Fields{"username": username, "user_id": model.ID.String()})

	return r.modelToDomain(&model), nil
}

// Update updates an existing user
func (r *UserRepository) Update(ctx context.Context, user *entity.User) error {
	if user == nil {
		return errors.NewValidationError("user cannot be nil")
	}

	model := r.domainToModel(user)

	// Update with optimistic locking
	result := r.db.WithContext(ctx).
		Model(&model).
		Where("id = ? AND version = ?", user.BaseEntity.ID, user.AuditableEntity.Version).
		Updates(map[string]interface{}{
			"email":                 model.Email,
			"username":              model.Username,
			"first_name":            model.FirstName,
			"last_name":             model.LastName,
			"display_name":          model.DisplayName,
			"phone_number":          model.PhoneNumber,
			"status":                model.Status,
			"user_type":             model.UserType,
			"timezone":              model.Timezone,
			"language":              model.Language,
			"theme":                 model.Theme,
			"notification_settings": model.NotificationSettings,
			"two_factor_enabled":    model.TwoFactorEnabled,
			"password_expires_at":   model.PasswordExpiresAt,
			"preferences":           model.Preferences,
			"updated_at":            time.Now().UTC(),
			"version":               gorm.Expr("version + 1"),
		})

	if result.Error != nil {
		if strings.Contains(result.Error.Error(), "duplicate key") {
			if strings.Contains(result.Error.Error(), "email") {
				return errors.NewConflictError("email already exists")
			}
			if strings.Contains(result.Error.Error(), "username") {
				return errors.NewConflictError("username already exists")
			}
		}
		return errors.NewInternalError("failed to update user")
	}

	if result.RowsAffected == 0 {
		return errors.NewConflictError("user was modified by another process")
	}

	// Increment version in domain entity
	user.AuditableEntity.Version++
	user.AuditableEntity.UpdatedAt = time.Now().UTC()

	r.logger.Info("User updated successfully", logger.Fields{"user_id": user.BaseEntity.ID, "email": user.Email})
	return nil
}

// Delete soft deletes a user
func (r *UserRepository) Delete(ctx context.Context, id uuid.UUID) error {
	result := r.db.WithContext(ctx).Delete(&models.User{}, "id = ?", id)

	if result.Error != nil {
		return errors.NewInternalError("failed to delete user")
	}

	if result.RowsAffected == 0 {
		return errors.NewNotFoundError("user not found")
	}

	r.logger.Info("User deleted successfully", logger.Fields{"user_id": id})
	return nil
}

// List retrieves all users with pagination
func (r *UserRepository) List(ctx context.Context, pagination *valueobject.Pagination) ([]*entity.User, error) {
	var userModel []models.User
	query := r.db.WithContext(ctx).Model(&models.User{})

	// Apply pagination
	if pagination != nil {
		if pagination.Limit > 0 {
			query = query.Limit(pagination.Limit)
		}
		if pagination.Offset > 0 {
			query = query.Offset(pagination.Offset)
		}
		if len(pagination.Sort) > 0 {
			orderBy := pagination.BuildSQLOrderBy()
			if orderBy != "" {
				// Remove "ORDER BY" prefix since GORM adds it automatically
				orderClause := strings.TrimPrefix(orderBy, "ORDER BY ")
				query = query.Order(orderClause)
			}
		}
	}

	if err := query.Find(&userModel).Error; err != nil {
		r.logger.Error("Failed to list users", logger.Fields{"error": err.Error()})
		return nil, errors.NewInternalError("failed to list users")
	}

	// Convert models to entities
	users := make([]*entity.User, len(userModel))
	for i, model := range userModel {
		users[i] = r.modelToDomain(&model)
	}

	return users, nil
}

// ExistsByEmail checks if a user exists by email
func (r *UserRepository) ExistsByEmail(ctx context.Context, email string) (bool, error) {
	var count int64
	err := r.db.WithContext(ctx).
		Model(&models.User{}).
		Where("email = ?", strings.ToLower(email)).
		Count(&count).Error

	if err != nil {
		return false, errors.NewInternalError("failed to check user existence by email")
	}

	return count > 0, nil
}

// ExistsByUsername checks if a user exists by username
func (r *UserRepository) ExistsByUsername(ctx context.Context, username string) (bool, error) {
	var count int64
	err := r.db.WithContext(ctx).
		Model(&models.User{}).
		Where("username = ?", strings.ToLower(username)).
		Count(&count).Error

	if err != nil {
		return false, errors.NewInternalError("failed to check user existence by username")
	}

	return count > 0, nil
}

// UpdatePassword updates user password
func (r *UserRepository) UpdatePassword(ctx context.Context, id uuid.UUID, passwordHash string) error {
	result := r.db.WithContext(ctx).
		Model(&models.User{}).
		Where("id = ?", id).
		Updates(map[string]interface{}{
			"password_hash":         passwordHash,
			"password_changed_at":   time.Now().UTC(),
			"failed_login_attempts": 0,
			"locked_until":          nil,
			"updated_at":            time.Now().UTC(),
			"version":               gorm.Expr("version + 1"),
		})

	if result.Error != nil {
		return errors.NewInternalError("failed to update password")
	}

	if result.RowsAffected == 0 {
		return errors.NewNotFoundError("user not found")
	}

	r.logger.Info("User password updated successfully", logger.Fields{"user_id": id})
	return nil
}

// UpdateLastLogin updates user's last login information
func (r *UserRepository) UpdateLastLogin(ctx context.Context, id uuid.UUID, loginTime time.Time, ipAddress string) error {
	result := r.db.WithContext(ctx).
		Model(&models.User{}).
		Where("id = ?", id).
		Updates(map[string]interface{}{
			"last_login_at": loginTime,
			"last_login_ip": ipAddress,
			"login_count":   gorm.Expr("login_count + 1"),
			"updated_at":    time.Now().UTC(),
		})

	if result.Error != nil {
		return errors.NewInternalError("failed to update last login")
	}

	if result.RowsAffected == 0 {
		return errors.NewNotFoundError("user not found")
	}

	return nil
}

// AssignRole assigns a role to a user
func (r *UserRepository) AssignRole(ctx context.Context, userID, roleID uuid.UUID) error {
	// Check if assignment already exists
	var count int64
	err := r.db.WithContext(ctx).
		Table("user_roles").
		Where("user_id = ? AND role_id = ? AND (expires_at IS NULL OR expires_at > ?) AND is_active = ?",
			userID, roleID, time.Now(), true).
		Count(&count).Error

	if err != nil {
		return errors.NewInternalError("failed to check role assignment")
	}

	if count > 0 {
		return errors.NewConflictError("role already assigned to user")
	}

	// Create role assignment
	assignment := models.RoleAssignment{
		UserID:     userID,
		RoleID:     roleID,
		AssignedAt: time.Now().UTC(),
		IsActive:   true,
		Source:     "manual",
	}

	if err := r.db.WithContext(ctx).Create(&assignment).Error; err != nil {
		return errors.NewInternalError("failed to assign role")
	}

	r.logger.Info("Role assigned to user successfully", logger.Fields{"user_id": userID, "role_id": roleID})
	return nil
}

// GetUserRoles retrieves all active roles for a user
func (r *UserRepository) GetUserRoles(ctx context.Context, userID uuid.UUID) ([]*entity.Role, error) {
	var roleModels []models.Role

	err := r.db.WithContext(ctx).
		Table("roles").
		Joins("JOIN user_roles ON roles.id = user_roles.role_id").
		Where("user_roles.user_id = ? AND user_roles.is_active = ? AND (user_roles.expires_at IS NULL OR user_roles.expires_at > ?)",
			userID, true, time.Now()).
		Preload("Permissions").
		Find(&roleModels).Error

	if err != nil {
		return nil, errors.NewInternalError("failed to get user roles")
	}

	// Convert to domain entities
	roles := make([]*entity.Role, len(roleModels))
	for i, model := range roleModels {
		roles[i] = r.roleModelToDomain(&model)
	}

	return roles, nil
}

// CreateSession creates a new user session
// TODO: Implement when UserSession entity is defined in domain layer
/*
func (r *UserRepository) CreateSession(ctx context.Context, session *entity.UserSession) error {
	if session == nil {
		return errors.NewValidationError("session cannot be nil")
	}

	model := &models.UserSession{
		UserID:    session.UserID,
		SessionToken: session.Token,
		ExpiresAt: session.ExpiresAt,
		IPAddress: session.IPAddress,
		UserAgent: session.UserAgent,
		IsActive:  session.IsActive,
		DeviceInfo: models.JSONMap(session.Metadata),
	}

	if err := r.db.WithContext(ctx).Create(model).Error; err != nil {
		return errors.NewInternalError("failed to create session")
	}

	session.ID = model.ID
	session.CreatedAt = model.CreatedAt

	return nil
}
*/

// InvalidateSession invalidates a user session
func (r *UserRepository) InvalidateSession(ctx context.Context, sessionID uuid.UUID) error {
	result := r.db.WithContext(ctx).
		Model(&models.UserSession{}).
		Where("id = ?", sessionID).
		Update("is_active", false)

	if result.Error != nil {
		return errors.NewInternalError("failed to invalidate session")
	}

	if result.RowsAffected == 0 {
		return errors.NewNotFoundError("session not found")
	}

	return nil
}

// InvalidateAllUserSessions invalidates all sessions for a user
func (r *UserRepository) InvalidateAllUserSessions(ctx context.Context, userID uuid.UUID) error {
	err := r.db.WithContext(ctx).
		Model(&models.UserSession{}).
		Where("user_id = ?", userID).
		Update("is_active", false).Error

	if err != nil {
		return errors.NewInternalError("failed to invalidate user sessions")
	}

	return nil
}

// GetActiveSessionsCount returns the count of active sessions for a user
func (r *UserRepository) GetActiveSessionsCount(ctx context.Context, userID uuid.UUID) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).
		Model(&models.UserSession{}).
		Where("user_id = ? AND is_active = ? AND expires_at > ?", userID, true, time.Now()).
		Count(&count).Error

	if err != nil {
		return 0, errors.NewInternalError("failed to count active sessions")
	}

	return count, nil
}

// Helper functions for type conversion
func convertStringMapToJSONMap(m map[string]string) models.JSONMap {
	if m == nil {
		return nil
	}
	result := make(models.JSONMap)
	for k, v := range m {
		result[k] = v
	}
	return result
}

func convertBoolMapToJSONMap(m map[string]bool) models.JSONMap {
	if m == nil {
		return nil
	}
	result := make(models.JSONMap)
	for k, v := range m {
		result[k] = v
	}
	return result
}

func convertJSONMapToStringMap(m models.JSONMap) map[string]string {
	if m == nil {
		return make(map[string]string)
	}
	result := make(map[string]string)
	for k, v := range m {
		if str, ok := v.(string); ok {
			result[k] = str
		}
	}
	return result
}

func convertJSONMapToBoolMap(m models.JSONMap) map[string]bool {
	if m == nil {
		return make(map[string]bool)
	}
	result := make(map[string]bool)
	for k, v := range m {
		if b, ok := v.(bool); ok {
			result[k] = b
		}
	}
	return result
}

func getStringValue(ptr *string) string {
	if ptr == nil {
		return ""
	}
	return *ptr
}

func getEmailVerifiedTime(verified bool) *time.Time {
	if verified {
		now := time.Now()
		return &now
	}
	return nil
}

// domainToModel converts domain entity to database model
func (r *UserRepository) domainToModel(user *entity.User) *models.User {
	model := &models.User{
		Email:             user.Email,
		Username:          user.Username,
		PasswordHash:      user.PasswordHash,
		Salt:              user.PasswordSalt,
		FirstName:         user.Profile.FirstName,
		LastName:          user.Profile.LastName,
		Status:            models.UserStatus(user.Status),
		UserType:          models.UserType(user.Type),
		TwoFactorEnabled:  user.Preferences.TwoFactorEnabled,
		LastLoginAt:       user.LastLoginAt,
		PasswordChangedAt: user.PasswordChangedAt,
		FailedLogins:      user.FailedLoginCount,
		LockedUntil:       user.LockedUntil,
		EmailVerifiedAt:   getEmailVerifiedTime(user.EmailVerified),
		IsVerified:        user.EmailVerified,
		IsActive:          user.Status == entity.UserStatusActive,
	}

	// Handle optional string fields
	if user.Profile.DisplayName != "" {
		model.DisplayName = &user.Profile.DisplayName
	}
	if user.Profile.Avatar != "" {
		model.Avatar = &user.Profile.Avatar
	}
	if user.Profile.Bio != "" {
		model.Bio = &user.Profile.Bio
	}
	if user.Profile.Phone != "" {
		model.PhoneNumber = &user.Profile.Phone
	}
	if user.Profile.Website != "" {
		model.Website = &user.Profile.Website
	}
	if user.Preferences.Timezone != "" {
		model.Timezone = &user.Preferences.Timezone
	}
	if user.Preferences.Language != "" {
		model.Language = &user.Preferences.Language
	}
	if user.Preferences.Theme != "" {
		model.Theme = &user.Preferences.Theme
	}
	if user.TwoFactorSecret != "" {
		model.TwoFactorSecret = &user.TwoFactorSecret
	}
	if user.EmailVerifyToken != "" {
		model.VerificationToken = &user.EmailVerifyToken
	}
	if user.RecoveryToken != "" {
		model.ResetToken = &user.RecoveryToken
	}

	// Handle optional time fields
	model.DateOfBirth = user.Profile.BirthDate
	model.VerificationExpiry = user.EmailVerifyExpiry
	model.ResetTokenExpiry = user.RecoveryExpiry

	// Handle JSON fields
	if user.Preferences.Metadata != nil {
		model.Preferences = convertStringMapToJSONMap(user.Preferences.Metadata)
	}
	if user.Preferences.Notifications != nil {
		model.NotificationSettings = convertBoolMapToJSONMap(user.Preferences.Notifications)
	}

	// Set base model fields
	model.ID = user.AuditableEntity.ID
	model.CreatedAt = user.AuditableEntity.CreatedAt
	model.UpdatedAt = user.AuditableEntity.UpdatedAt
	model.DeletedAt = user.AuditableEntity.DeletedAt
	model.Version = user.AuditableEntity.Version

	return model
}

// modelToDomain converts database model to domain entity
func (r *UserRepository) modelToDomain(model *models.User) *entity.User {
	user := &entity.User{
		AuditableEntity: &entity.AuditableEntity{
			BaseEntity: entity.BaseEntity{
				ID:        model.ID,
				CreatedAt: model.CreatedAt,
				UpdatedAt: model.UpdatedAt,
				DeletedAt: model.DeletedAt,
			},
			Version: model.Version,
		},
		Email:             model.Email,
		Username:          model.Username,
		PasswordHash:      model.PasswordHash,
		PasswordSalt:      model.Salt,
		TwoFactorSecret:   getStringValue(model.TwoFactorSecret),
		RecoveryToken:     getStringValue(model.ResetToken),
		RecoveryExpiry:    model.ResetTokenExpiry,
		EmailVerified:     model.IsVerified,
		EmailVerifyToken:  getStringValue(model.VerificationToken),
		EmailVerifyExpiry: model.VerificationExpiry,
		Status:            entity.UserStatus(model.Status),
		Type:              entity.UserType(model.UserType),
		LastLoginAt:       model.LastLoginAt,
		LastLoginIP:       "", // Need to get from last session or separate field
		FailedLoginCount:  model.FailedLogins,
		LastFailedLoginAt: nil, // Not available in current model
		LockedUntil:       model.LockedUntil,
		PasswordChangedAt: model.PasswordChangedAt,
	}

	// Set profile
	user.Profile = entity.UserProfile{
		FirstName:   model.FirstName,
		LastName:    model.LastName,
		DisplayName: getStringValue(model.DisplayName),
		Avatar:      getStringValue(model.Avatar),
		Bio:         getStringValue(model.Bio),
		Phone:       getStringValue(model.PhoneNumber),
		Address:     "", // Not in current model
		BirthDate:   model.DateOfBirth,
		Gender:      "", // Not in current model
		Website:     getStringValue(model.Website),
	}

	// Set preferences
	user.Preferences = entity.UserPreferences{
		Language:         getStringValue(model.Language),
		Timezone:         getStringValue(model.Timezone),
		Theme:            getStringValue(model.Theme),
		Notifications:    convertJSONMapToBoolMap(model.NotificationSettings),
		TwoFactorEnabled: model.TwoFactorEnabled,
		Metadata:         convertJSONMapToStringMap(model.Preferences),
	}

	return user
}

// roleModelToDomain converts role model to domain entity
func (r *UserRepository) roleModelToDomain(model *models.Role) *entity.Role {
	role := &entity.Role{
		AuditableEntity: &entity.AuditableEntity{
			BaseEntity: entity.BaseEntity{
				ID:        model.ID,
				CreatedAt: model.CreatedAt,
				UpdatedAt: model.UpdatedAt,
				DeletedAt: model.DeletedAt,
			},
			Version: model.Version,
		},
		Name:        model.Name,
		DisplayName: model.DisplayName,
		Description: getStringValue(model.Description),
		Type:        entity.RoleType(model.RoleType),
		Status:      entity.RoleStatus(model.Status),
		IsSystem:    model.IsSystem,
		IsDefault:   model.IsDefault,
	}

	// Convert permissions if loaded
	if len(model.Permissions) > 0 {
		role.Permissions = make([]entity.Permission, len(model.Permissions))
		for i, perm := range model.Permissions {
			role.Permissions[i] = *r.permissionModelToDomain(&perm)
		}
	}

	return role
}

// permissionModelToDomain converts permission model to domain entity
func (r *UserRepository) permissionModelToDomain(model *models.Permission) *entity.Permission {
	return &entity.Permission{
		AuditableEntity: &entity.AuditableEntity{
			BaseEntity: entity.BaseEntity{
				ID:        model.ID,
				CreatedAt: model.CreatedAt,
				UpdatedAt: model.UpdatedAt,
				DeletedAt: model.DeletedAt,
			},
			Version: model.Version,
		},
		Name:        model.Name,
		DisplayName: model.DisplayName,
		Description: getStringValue(model.Description),
		Type:        entity.PermissionType(model.PermissionType),
		Scope:       entity.PermissionScope(model.Scope),
		Status:      entity.PermissionStatus(model.Status),
		Action:      entity.PermissionAction(model.Action),
		Resource:    entity.PermissionResource(model.Resource),
		IsSystem:    model.IsSystem,
	}
}

// AnonymizeUser anonymizes user data for GDPR compliance
func (r *UserRepository) AnonymizeUser(ctx context.Context, userID uuid.UUID) error {
	now := time.Now().UTC()
	updates := map[string]interface{}{
		"username":     fmt.Sprintf("user_%s", userID.String()[:8]),
		"email":        fmt.Sprintf("anonymized_%s@deleted.local", userID.String()[:8]),
		"first_name":   "[ANONYMIZED]",
		"last_name":    "[ANONYMIZED]",
		"display_name": nil,
		"avatar_url":   nil,
		"phone":        nil,
		"preferences":  models.JSONMap{},
		"metadata":     models.JSONMap{},
		"updated_at":   now,
		"version":      gorm.Expr("version + 1"),
	}

	result := r.db.WithContext(ctx).Model(&models.User{}).Where("id = ?", userID).Updates(updates)
	if result.Error != nil {
		r.logger.Error("Failed to anonymize user", logger.Fields{"error": result.Error, "user_id": userID})
		return errors.NewInternalError("failed to anonymize user")
	}

	if result.RowsAffected == 0 {
		return errors.NewNotFoundError("user not found")
	}

	r.logger.Info("User anonymized successfully", logger.Fields{"user_id": userID})
	return nil
}

// ArchiveInactiveUsers archives users who have been inactive before the specified time
func (r *UserRepository) ArchiveInactiveUsers(ctx context.Context, cutoffTime time.Time) (int64, error) {
	result := r.db.WithContext(ctx).
		Model(&models.User{}).
		Where("last_login_at < ? OR (last_login_at IS NULL AND created_at < ?)", cutoffTime, cutoffTime).
		Where("status != ?", models.UserStatusInactive).
		Update("status", models.UserStatusInactive)

	if result.Error != nil {
		return 0, errors.NewInternalError("failed to archive inactive users")
	}

	return result.RowsAffected, nil
}

// Search searches for users based on criteria with pagination
func (r *UserRepository) Search(ctx context.Context, criteria repository.UserSearchCriteria, pagination *valueobject.Pagination) ([]*entity.User, error) {
	var userModel []models.User
	query := r.db.WithContext(ctx).Model(&models.User{})

	// Apply search criteria
	if criteria.Username != nil {
		query = query.Where("username ILIKE ?", "%"+*criteria.Username+"%")
	}

	if criteria.Email != nil {
		query = query.Where("email ILIKE ?", "%"+*criteria.Email+"%")
	}

	if criteria.Status != nil {
		query = query.Where("status = ?", *criteria.Status)
	}

	if len(criteria.IDs) > 0 {
		query = query.Where("id IN ?", criteria.IDs)
	}

	if criteria.SearchTerm != "" {
		searchTerm := "%" + strings.ToLower(criteria.SearchTerm) + "%"
		query = query.Where(
			"LOWER(username) LIKE ? OR LOWER(email) LIKE ? OR LOWER(first_name) LIKE ? OR LOWER(last_name) LIKE ?",
			searchTerm, searchTerm, searchTerm, searchTerm,
		)
	}

	// Apply pagination
	if pagination != nil {
		if pagination.Limit > 0 {
			query = query.Limit(pagination.Limit)
		}
		if pagination.Offset > 0 {
			query = query.Offset(pagination.Offset)
		}
		if len(pagination.Sort) > 0 {
			orderBy := pagination.BuildSQLOrderBy()
			if orderBy != "" {
				// Remove "ORDER BY" prefix since GORM adds it automatically
				orderClause := strings.TrimPrefix(orderBy, "ORDER BY ")
				query = query.Order(orderClause)
			}
		}
	}

	if err := query.Find(&userModel).Error; err != nil {
		r.logger.Error("Failed to search users", logger.Fields{"error": err.Error()})
		return nil, errors.NewInternalError("failed to search users")
	}

	// Convert models to entities
	users := make([]*entity.User, len(userModel))
	for i, model := range userModel {
		users[i] = r.modelToDomain(&model)
	}

	return users, nil
}

// CleanupExpiredTokens removes expired tokens and sessions
func (r *UserRepository) CleanupExpiredTokens(ctx context.Context) (int64, error) {
	now := time.Now().UTC()

	// Delete expired sessions
	sessionResult := r.db.WithContext(ctx).
		Where("expires_at < ?", now).
		Delete(&models.UserSession{})

	if sessionResult.Error != nil {
		r.logger.Error("Failed to cleanup expired sessions", logger.Fields{"error": sessionResult.Error.Error()})
		return 0, errors.NewInternalError("failed to cleanup expired sessions")
	}

	r.logger.Info("Expired sessions cleaned up", logger.Fields{
		"sessions": sessionResult.RowsAffected,
	})

	return sessionResult.RowsAffected, nil
}

// CleanupSoftDeletedUsers permanently deletes soft-deleted users older than the specified time
func (r *UserRepository) CleanupSoftDeletedUsers(ctx context.Context, olderThan time.Time) (int64, error) {
	result := r.db.WithContext(ctx).
		Unscoped().
		Where("deleted_at IS NOT NULL AND deleted_at < ?", olderThan).
		Delete(&models.User{})

	if result.Error != nil {
		r.logger.Error("Failed to cleanup soft-deleted users", logger.Fields{"error": result.Error.Error()})
		return 0, errors.NewInternalError("failed to cleanup soft-deleted users")
	}

	r.logger.Info("Soft-deleted users cleaned up", logger.Fields{
		"users_deleted": result.RowsAffected,
		"older_than":    olderThan,
	})

	return result.RowsAffected, nil
}

// ClearCache clears user-related cache entries
func (r *UserRepository) ClearCache(ctx context.Context) error {
	// TODO: Implement cache clearing logic when cache is added
	// For now, this is a no-op since there's no cache implementation
	r.logger.Info("User cache cleared")
	return nil
}

// Exists checks if a user exists by ID
func (r *UserRepository) Exists(ctx context.Context, id uuid.UUID) (bool, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&models.User{}).Where("id = ?", id).Count(&count).Error
	if err != nil {
		return false, errors.NewInternalError("failed to check user existence")
	}
	return count > 0, nil
}

// GetByIDs retrieves multiple users by their IDs
func (r *UserRepository) GetByIDs(ctx context.Context, ids []uuid.UUID) ([]*entity.User, error) {
	var models []models.User
	err := r.db.WithContext(ctx).Where("id IN ?", ids).Find(&models).Error
	if err != nil {
		return nil, errors.NewInternalError("failed to get users by IDs")
	}

	users := make([]*entity.User, len(models))
	for i, model := range models {
		users[i] = r.modelToDomain(&model)
	}
	return users, nil
}

// CreateBatch creates multiple users in a single transaction
func (r *UserRepository) CreateBatch(ctx context.Context, users []*entity.User) error {
	if len(users) == 0 {
		return nil
	}

	models := make([]*models.User, len(users))
	for i, user := range users {
		models[i] = r.domainToModel(user)
	}

	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		return tx.Create(&models).Error
	})

	if err != nil {
		r.logger.Error("Failed to create users batch", logger.Fields{"error": err, "count": len(users)})
		return errors.NewInternalError("failed to create users batch")
	}

	// Update domain entities with generated values
	for i, model := range models {
		users[i].BaseEntity.ID = model.ID
		users[i].BaseEntity.CreatedAt = model.CreatedAt
		users[i].BaseEntity.UpdatedAt = model.UpdatedAt
		users[i].AuditableEntity.Version = model.Version
	}

	return nil
}

// Count returns the total number of users
func (r *UserRepository) Count(ctx context.Context) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&models.User{}).Count(&count).Error
	if err != nil {
		return 0, errors.NewInternalError("failed to count users")
	}
	return count, nil
}

// CountByCriteria returns the number of users matching the criteria
func (r *UserRepository) CountByCriteria(ctx context.Context, criteria repository.UserSearchCriteria) (int64, error) {
	var count int64
	query := r.db.WithContext(ctx).Model(&models.User{})

	// Apply search criteria
	if criteria.Username != nil {
		query = query.Where("username ILIKE ?", "%"+*criteria.Username+"%")
	}
	if criteria.Email != nil {
		query = query.Where("email ILIKE ?", "%"+*criteria.Email+"%")
	}
	if criteria.Status != nil {
		query = query.Where("status = ?", *criteria.Status)
	}
	if len(criteria.IDs) > 0 {
		query = query.Where("id IN ?", criteria.IDs)
	}
	if criteria.SearchTerm != "" {
		searchTerm := "%" + strings.ToLower(criteria.SearchTerm) + "%"
		query = query.Where(
			"LOWER(username) LIKE ? OR LOWER(email) LIKE ? OR LOWER(first_name) LIKE ? OR LOWER(last_name) LIKE ?",
			searchTerm, searchTerm, searchTerm, searchTerm,
		)
	}

	err := query.Count(&count).Error
	if err != nil {
		return 0, errors.NewInternalError("failed to count users by criteria")
	}
	return count, nil
}

// FindActive retrieves active users
func (r *UserRepository) FindActive(ctx context.Context, pagination *valueobject.Pagination) ([]*entity.User, error) {
	var userModels []models.User
	query := r.db.WithContext(ctx).Where("status = ?", "active")

	// Apply pagination
	if pagination != nil {
		if pagination.Limit > 0 {
			query = query.Limit(pagination.Limit)
		}
		if pagination.Offset > 0 {
			query = query.Offset(pagination.Offset)
		}
		if len(pagination.Sort) > 0 {
			orderBy := pagination.BuildSQLOrderBy()
			if orderBy != "" {
				orderClause := strings.TrimPrefix(orderBy, "ORDER BY ")
				query = query.Order(orderClause)
			}
		}
	}

	err := query.Find(&userModels).Error
	if err != nil {
		return nil, errors.NewInternalError("failed to find active users")
	}

	users := make([]*entity.User, len(userModels))
	for i, model := range userModels {
		users[i] = r.modelToDomain(&model)
	}
	return users, nil
}

// GetByStatus retrieves users by status
func (r *UserRepository) GetByStatus(ctx context.Context, status entity.UserStatus, pagination *valueobject.Pagination) ([]*entity.User, error) {
	var userModels []models.User
	query := r.db.WithContext(ctx).Where("status = ?", status)

	// Apply pagination
	if pagination != nil {
		if pagination.Limit > 0 {
			query = query.Limit(pagination.Limit)
		}
		if pagination.Offset > 0 {
			query = query.Offset(pagination.Offset)
		}
		if len(pagination.Sort) > 0 {
			orderBy := pagination.BuildSQLOrderBy()
			if orderBy != "" {
				orderClause := strings.TrimPrefix(orderBy, "ORDER BY ")
				query = query.Order(orderClause)
			}
		}
	}

	err := query.Find(&userModels).Error
	if err != nil {
		return nil, errors.NewInternalError("failed to get users by status")
	}

	users := make([]*entity.User, len(userModels))
	for i, model := range userModels {
		users[i] = r.modelToDomain(&model)
	}
	return users, nil
}

// MarkEmailAsVerified marks user's email as verified
func (r *UserRepository) MarkEmailAsVerified(ctx context.Context, id uuid.UUID) error {
	result := r.db.WithContext(ctx).
		Model(&models.User{}).
		Where("id = ?", id).
		Updates(map[string]interface{}{
			"email_verified":    true,
			"email_verified_at": time.Now().UTC(),
			"updated_at":        time.Now().UTC(),
		})

	if result.Error != nil {
		return errors.NewInternalError("failed to mark email as verified")
	}
	if result.RowsAffected == 0 {
		return errors.NewNotFoundError("user not found")
	}
	return nil
}

// SetEmailVerificationToken sets email verification token
func (r *UserRepository) SetEmailVerificationToken(ctx context.Context, id uuid.UUID, token string, expiry time.Time) error {
	result := r.db.WithContext(ctx).
		Model(&models.User{}).
		Where("id = ?", id).
		Updates(map[string]interface{}{
			"email_verification_token":  token,
			"email_verification_expiry": expiry,
			"updated_at":                time.Now().UTC(),
		})

	if result.Error != nil {
		return errors.NewInternalError("failed to set email verification token")
	}
	if result.RowsAffected == 0 {
		return errors.NewNotFoundError("user not found")
	}
	return nil
}

// ClearEmailVerificationToken clears email verification token
func (r *UserRepository) ClearEmailVerificationToken(ctx context.Context, id uuid.UUID) error {
	result := r.db.WithContext(ctx).
		Model(&models.User{}).
		Where("id = ?", id).
		Updates(map[string]interface{}{
			"email_verification_token":  nil,
			"email_verification_expiry": nil,
			"updated_at":                time.Now().UTC(),
		})

	if result.Error != nil {
		return errors.NewInternalError("failed to clear email verification token")
	}
	if result.RowsAffected == 0 {
		return errors.NewNotFoundError("user not found")
	}
	return nil
}

// UnassignRole removes a role from a user
func (r *UserRepository) UnassignRole(ctx context.Context, userID, roleID uuid.UUID) error {
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// Check if user exists
		var userExists bool
		err := tx.Model(&models.User{}).Select("count(*) > 0").Where("id = ?", userID).Find(&userExists).Error
		if err != nil {
			return err
		}
		if !userExists {
			return errors.NewNotFoundError("user not found")
		}

		// Check if role exists
		var roleExists bool
		err = tx.Model(&models.Role{}).Select("count(*) > 0").Where("id = ?", roleID).Find(&roleExists).Error
		if err != nil {
			return err
		}
		if !roleExists {
			return errors.NewNotFoundError("role not found")
		}

		// Remove the role assignment
		result := tx.Exec("DELETE FROM user_roles WHERE user_id = ? AND role_id = ?", userID, roleID)
		if result.Error != nil {
			return result.Error
		}

		return nil
	})

	if err != nil {
		r.logger.Error("Failed to unassign role", logger.Fields{"error": err, "user_id": userID, "role_id": roleID})
		return errors.NewInternalError("failed to unassign role")
	}

	r.logger.Info("Role unassigned successfully", logger.Fields{"user_id": userID, "role_id": roleID})
	return nil
}

// HasRole checks if user has a specific role
func (r *UserRepository) HasRole(ctx context.Context, userID, roleID uuid.UUID) (bool, error) {
	var count int64
	err := r.db.WithContext(ctx).
		Table("user_roles").
		Where("user_id = ? AND role_id = ?", userID, roleID).
		Count(&count).Error

	if err != nil {
		return false, errors.NewInternalError("failed to check user role")
	}
	return count > 0, nil
}

// UpdateFields updates specific fields of a user
func (r *UserRepository) UpdateFields(ctx context.Context, id uuid.UUID, fields repository.UserUpdateFields) error {
	updates := make(map[string]interface{})

	if fields.Username != nil {
		updates["username"] = *fields.Username
	}
	if fields.Email != nil {
		updates["email"] = *fields.Email
	}
	if fields.Status != nil {
		updates["status"] = *fields.Status
	}
	if fields.PasswordHash != nil {
		updates["password_hash"] = *fields.PasswordHash
		updates["password_changed_at"] = time.Now().UTC()
	}
	if fields.EmailVerified != nil {
		updates["email_verified"] = *fields.EmailVerified
		if *fields.EmailVerified {
			updates["email_verified_at"] = time.Now().UTC()
		}
	}

	if len(updates) == 0 {
		return nil // No fields to update
	}

	updates["updated_at"] = time.Now().UTC()
	updates["version"] = gorm.Expr("version + 1")

	result := r.db.WithContext(ctx).
		Model(&models.User{}).
		Where("id = ?", id).
		Updates(updates)

	if result.Error != nil {
		return errors.NewInternalError("failed to update user fields")
	}
	if result.RowsAffected == 0 {
		return errors.NewNotFoundError("user not found")
	}
	return nil
}

// HealthCheck performs a health check on the user repository
func (r *UserRepository) HealthCheck(ctx context.Context) error {
	// Simple query to check database connectivity
	var count int64
	err := r.db.WithContext(ctx).Model(&models.User{}).Limit(1).Count(&count).Error
	if err != nil {
		return errors.NewInternalError("user repository health check failed")
	}
	return nil
}
