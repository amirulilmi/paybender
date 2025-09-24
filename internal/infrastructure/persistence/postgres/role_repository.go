package postgres

import (
	"context"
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

// RoleRepository implements the role repository interface
type RoleRepository struct {
	db     *gorm.DB
	logger logger.Logger
}

// NewRoleRepository creates a new role repository instance
func NewRoleRepository(db *gorm.DB, logger logger.Logger) repository.RoleRepository {
	return &RoleRepository{
		db:     db,
		logger: logger,
	}
}

// Create creates a new role
func (r *RoleRepository) Create(ctx context.Context, role *entity.Role) error {
	if role == nil {
		return errors.NewValidationError("role cannot be nil")
	}

	// Convert domain entity to database model
	model := r.domainToModel(role)

	// Create role with transaction
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(model).Error; err != nil {
			if strings.Contains(err.Error(), "duplicate key") {
				if strings.Contains(err.Error(), "name") {
					return errors.NewConflictError("role name already exists")
				}
				if strings.Contains(err.Error(), "code") {
					return errors.NewConflictError("role code already exists")
				}
				return errors.NewConflictError("role already exists")
			}
			return errors.NewInternalError("failed to create role")
		}

		// Update the domain entity with generated values
		role.ID = model.ID
		role.CreatedAt = model.CreatedAt
		role.UpdatedAt = model.UpdatedAt
		role.Version = model.Version

		return nil
	})

	if err != nil {
		r.logger.Error("Failed to create role", logger.Fields{"error": err, "role_name": role.Name})
		return err
	}

	r.logger.Info("Role created successfully", logger.Fields{"role_id": role.ID, "name": role.Name})
	return nil
}

// GetByID retrieves a role by ID
func (r *RoleRepository) GetByID(ctx context.Context, id uuid.UUID) (*entity.Role, error) {
	var model models.Role

	err := r.db.WithContext(ctx).
		Preload("Permissions").
		Preload("Users").
		Preload("Parent").
		Preload("Children").
		First(&model, "id = ?", id).Error

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.NewNotFoundError("role not found")
		}
		return nil, errors.NewInternalError("failed to get role")
	}

	return r.modelToDomain(&model), nil
}

// GetByName retrieves a role by name
func (r *RoleRepository) GetByName(ctx context.Context, name string) (*entity.Role, error) {
	var model models.Role

	err := r.db.WithContext(ctx).
		First(&model, "name = ?", name).Error

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.NewNotFoundError("role not found")
		}
		return nil, errors.NewInternalError("failed to get role by name")
	}

	return r.modelToDomain(&model), nil
}

// Update updates an existing role
func (r *RoleRepository) Update(ctx context.Context, role *entity.Role) error {
	if role == nil {
		return errors.NewValidationError("role cannot be nil")
	}

	model := r.domainToModel(role)

	// Update with optimistic locking
	result := r.db.WithContext(ctx).
		Model(&model).
		Where("id = ? AND version = ?", role.ID, role.Version).
		Updates(map[string]interface{}{
			"name":         model.Name,
			"display_name": model.DisplayName,
			"description":  model.Description,
			"code":         model.Code,
			"role_type":    model.RoleType,
			"status":       model.Status,
			"is_default":   model.IsDefault,
			"priority":     model.Priority,
			"level":        model.Level,
			"parent_id":    model.ParentID,
			"path":         model.Path,
			"expires_at":   model.ExpiresAt,
			"metadata":     model.Metadata,
			"updated_at":   time.Now().UTC(),
			"version":      gorm.Expr("version + 1"),
		})

	if result.Error != nil {
		if strings.Contains(result.Error.Error(), "duplicate key") {
			if strings.Contains(result.Error.Error(), "name") {
				return errors.NewConflictError("role name already exists")
			}
			if strings.Contains(result.Error.Error(), "code") {
				return errors.NewConflictError("role code already exists")
			}
		}
		return errors.NewInternalError("failed to update role")
	}

	if result.RowsAffected == 0 {
		return errors.NewConflictError("role was modified by another process")
	}

	// Increment version in domain entity
	role.Version++
	role.UpdatedAt = time.Now().UTC()

	r.logger.Info("Role updated successfully", logger.Fields{"role_id": role.ID, "name": role.Name})
	return nil
}

// Delete soft deletes a role
func (r *RoleRepository) Delete(ctx context.Context, id uuid.UUID) error {
	// Check if role has active assignments
	var assignmentCount int64
	err := r.db.WithContext(ctx).
		Table("user_roles").
		Where("role_id = ? AND is_active = ? AND (expires_at IS NULL OR expires_at > ?)", id, true, time.Now()).
		Count(&assignmentCount).Error

	if err != nil {
		return errors.NewInternalError("failed to check role assignments")
	}

	if assignmentCount > 0 {
		return errors.NewConflictError("cannot delete role with active assignments")
	}

	// Check if role has children
	var childCount int64
	err = r.db.WithContext(ctx).
		Model(&models.Role{}).
		Where("parent_id = ?", id).
		Count(&childCount).Error

	if err != nil {
		return errors.NewInternalError("failed to check role children")
	}

	if childCount > 0 {
		return errors.NewConflictError("cannot delete role with child roles")
	}

	result := r.db.WithContext(ctx).Delete(&models.Role{}, "id = ?", id)

	if result.Error != nil {
		return errors.NewInternalError("failed to delete role")
	}

	if result.RowsAffected == 0 {
		return errors.NewNotFoundError("role not found")
	}

	r.logger.Info("Role deleted successfully", logger.Fields{"role_id": id})
	return nil
}

// List retrieves roles with pagination
func (r *RoleRepository) List(ctx context.Context, pagination *valueobject.Pagination) ([]*entity.Role, error) {
	query := r.db.WithContext(ctx).Model(&models.Role{})

	// Apply pagination
	if pagination != nil {
		if pagination.Limit > 0 {
			query = query.Limit(pagination.Limit)
		}
		if pagination.Offset > 0 {
			query = query.Offset(pagination.Offset)
		}
	}

	// Default ordering
	query = query.Order("created_at DESC")

	// Fetch records with preloading
	var models []models.Role
	err := query.
		Preload("Permissions").
		Preload("Parent").
		Preload("Children").
		Find(&models).Error

	if err != nil {
		return nil, errors.NewInternalError("failed to list roles")
	}

	// Convert to domain entities
	roles := make([]*entity.Role, len(models))
	for i, model := range models {
		roles[i] = r.modelToDomain(&model)
	}

	return roles, nil
}

// ExistsByName checks if a role exists by name
func (r *RoleRepository) ExistsByName(ctx context.Context, name string) (bool, error) {
	var count int64
	err := r.db.WithContext(ctx).
		Model(&models.Role{}).
		Where("name = ?", name).
		Count(&count).Error

	if err != nil {
		return false, errors.NewInternalError("failed to check role existence by name")
	}

	return count > 0, nil
}

// ExistsByCode checks if a role exists by code
func (r *RoleRepository) ExistsByCode(ctx context.Context, code string) (bool, error) {
	var count int64
	err := r.db.WithContext(ctx).
		Model(&models.Role{}).
		Where("code = ?", code).
		Count(&count).Error

	if err != nil {
		return false, errors.NewInternalError("failed to check role existence by code")
	}

	return count > 0, nil
}

// AssignPermission assigns a permission to a role
func (r *RoleRepository) AssignPermission(ctx context.Context, roleID, permissionID uuid.UUID) error {
	// Check if assignment already exists
	var count int64
	err := r.db.WithContext(ctx).
		Table("role_permissions").
		Where("role_id = ? AND permission_id = ? AND (expires_at IS NULL OR expires_at > ?) AND is_active = ?",
			roleID, permissionID, time.Now(), true).
		Count(&count).Error

	if err != nil {
		return errors.NewInternalError("failed to check permission assignment")
	}

	if count > 0 {
		return errors.NewConflictError("permission already assigned to role")
	}

	// Create permission assignment
	assignment := map[string]interface{}{
		"role_id":       roleID,
		"permission_id": permissionID,
		"assigned_at":   time.Now().UTC(),
		"is_active":     true,
		"source":        "manual",
		"created_at":    time.Now().UTC(),
		"updated_at":    time.Now().UTC(),
	}

	if err := r.db.WithContext(ctx).Table("role_permissions").Create(assignment).Error; err != nil {
		return errors.NewInternalError("failed to assign permission")
	}

	r.logger.Info("Permission assigned to role successfully", logger.Fields{"role_id": roleID, "permission_id": permissionID})
	return nil
}

// AssignPermissions assigns multiple permissions to a role
func (r *RoleRepository) AssignPermissions(ctx context.Context, roleID uuid.UUID, permissionIDs []uuid.UUID) error {
	if len(permissionIDs) == 0 {
		return nil
	}

	// Begin transaction
	tx := r.db.WithContext(ctx).Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// Assign each permission
	for _, permissionID := range permissionIDs {
		// Check if assignment already exists
		var count int64
		err := tx.Table("role_permissions").
			Where("role_id = ? AND permission_id = ? AND is_active = ?", roleID, permissionID, true).
			Count(&count).Error

		if err != nil {
			tx.Rollback()
			return errors.NewInternalError("failed to check permission assignment")
		}

		if count == 0 {
			// Create permission assignment
			assignment := map[string]interface{}{
				"role_id":       roleID,
				"permission_id": permissionID,
				"assigned_at":   time.Now().UTC(),
				"is_active":     true,
				"source":        "bulk",
				"created_at":    time.Now().UTC(),
				"updated_at":    time.Now().UTC(),
			}

			if err := tx.Table("role_permissions").Create(assignment).Error; err != nil {
				tx.Rollback()
				r.logger.Error("Failed to assign permission to role", logger.Fields{
					"error":         err,
					"role_id":       roleID,
					"permission_id": permissionID,
				})
				return errors.NewInternalError("failed to assign permission to role")
			}
		}
	}

	if err := tx.Commit().Error; err != nil {
		return errors.NewInternalError("failed to commit permission assignments")
	}

	r.logger.Info("Permissions assigned to role successfully", logger.Fields{
		"role_id":        roleID,
		"permission_ids": permissionIDs,
	})
	return nil
}

// RevokePermission revokes a permission from a role
func (r *RoleRepository) RevokePermission(ctx context.Context, roleID, permissionID uuid.UUID, revokedBy uuid.UUID, reason string) error {
	result := r.db.WithContext(ctx).
		Table("role_permissions").
		Where("role_id = ? AND permission_id = ? AND is_active = ?", roleID, permissionID, true).
		Updates(map[string]interface{}{
			"is_active":         false,
			"revoked_at":        time.Now().UTC(),
			"revoked_by":        revokedBy,
			"revocation_reason": reason,
			"updated_at":        time.Now().UTC(),
		})

	if result.Error != nil {
		return errors.NewInternalError("failed to revoke permission")
	}

	if result.RowsAffected == 0 {
		return errors.NewNotFoundError("permission assignment not found")
	}

	r.logger.Info("Permission revoked from role successfully", logger.Fields{"role_id": roleID, "permission_id": permissionID, "reason": reason})
	return nil
}

// GetRolePermissions retrieves all active permissions for a role
func (r *RoleRepository) GetRolePermissions(ctx context.Context, roleID uuid.UUID) ([]*entity.Permission, error) {
	var permissionModels []models.Permission

	// Get direct permissions only
	err := r.db.WithContext(ctx).
		Table("permissions").
		Joins("JOIN role_permissions ON permissions.id = role_permissions.permission_id").
		Where("role_permissions.role_id = ? AND role_permissions.is_active = ? AND (role_permissions.expires_at IS NULL OR role_permissions.expires_at > ?)",
			roleID, true, time.Now()).
		Where("permissions.status = ? AND permissions.is_grantable = ?", models.PermissionStatusActive, true).
		Find(&permissionModels).Error

	if err != nil {
		return nil, errors.NewInternalError("failed to get direct role permissions")
	}

	// Convert to domain entities
	permissions := make([]*entity.Permission, len(permissionModels))
	for i, model := range permissionModels {
		permissions[i] = r.permissionModelToDomain(&model)
	}

	return permissions, nil
}

// GetRoleUsers retrieves all users assigned to a role
func (r *RoleRepository) GetRoleUsers(ctx context.Context, roleID uuid.UUID, activeOnly bool) ([]*entity.User, error) {
	var userModels []models.User

	query := r.db.WithContext(ctx).
		Table("users").
		Joins("JOIN user_roles ON users.id = user_roles.user_id").
		Where("user_roles.role_id = ?", roleID)

	if activeOnly {
		query = query.Where("user_roles.is_active = ? AND (user_roles.expires_at IS NULL OR user_roles.expires_at > ?)", true, time.Now())
	}

	err := query.
		Preload("Roles").
		Preload("Profile").
		Find(&userModels).Error

	if err != nil {
		return nil, errors.NewInternalError("failed to get role users")
	}

	// Convert to domain entities
	users := make([]*entity.User, len(userModels))
	for i, model := range userModels {
		users[i] = r.userModelToDomain(&model)
	}

	return users, nil
}

// domainToModel converts domain entity to database model
func (r *RoleRepository) domainToModel(role *entity.Role) *models.Role {
	model := &models.Role{
		Name:        role.Name,
		DisplayName: role.DisplayName,
		RoleType:    models.RoleType(role.Type),
		Status:      models.RoleStatus(role.Status),
		IsSystem:    role.IsSystem,
		IsDefault:   role.IsDefault,
		Priority:    role.Metadata.Priority,
		Weight:      role.Metadata.Weight,
	}

	// Handle description
	if role.Description != "" {
		model.Description = &role.Description
	}

	// Set base model fields
	model.ID = role.ID
	model.CreatedAt = role.CreatedAt
	model.UpdatedAt = role.UpdatedAt
	model.Version = role.Version

	// Set parent ID if parent exists
	if role.Parent != nil {
		model.ParentID = &role.Parent.ID
	}

	// Convert metadata
	if role.Metadata.Attributes != nil {
		attrs := make(models.JSONMap)
		for k, v := range role.Metadata.Attributes {
			attrs[k] = v
		}
		model.Attributes = attrs
	}
	if role.Metadata.Tags != nil {
		jsonTags := make(models.JSONArray, len(role.Metadata.Tags))
		for i, tag := range role.Metadata.Tags {
			jsonTags[i] = tag
		}
		model.Tags = jsonTags
	}

	// Set validity period
	model.ExpiresAt = role.ValidUntil

	return model
}

// modelToDomain converts database model to domain entity
func (r *RoleRepository) modelToDomain(model *models.Role) *entity.Role {
	role := &entity.Role{
		AuditableEntity: &entity.AuditableEntity{
			BaseEntity: entity.BaseEntity{
				ID:        model.ID,
				CreatedAt: model.CreatedAt,
				UpdatedAt: model.UpdatedAt,
				DeletedAt: model.DeletedAt,
			},
			CreatedBy: &model.CreatedBy,
			UpdatedBy: model.UpdatedBy,
			DeletedBy: model.DeletedBy,
			Version:   model.Version,
		},
		Name:        model.Name,
		DisplayName: model.DisplayName,
		Type:        entity.RoleType(model.RoleType),
		Status:      entity.RoleStatus(model.Status),
		Scope:       entity.RoleScopeGlobal, // Default scope
		IsDefault:   model.IsDefault,
		IsSystem:    model.IsSystem,
		IsImmutable: model.IsSystem, // System roles are immutable
		IsTemplate:  false,          // Default to false
		UsageCount:  0,              // Will be calculated separately
		ValidUntil:  model.ExpiresAt,
		ParentID:    model.ParentID,
	}

	// Handle description
	if model.Description != nil {
		role.Description = *model.Description
	}

	// Convert metadata
	role.Metadata = entity.RoleMetadata{
		Priority:    model.Priority,
		Weight:      model.Weight,
		Attributes:  make(map[string]string),
		Tags:        make([]string, 0),
		Constraints: make(map[string]string),
	}

	// Convert attributes
	if model.Attributes != nil {
		for k, v := range model.Attributes {
			if str, ok := v.(string); ok {
				role.Metadata.Attributes[k] = str
			}
		}
	}

	// Convert tags
	if model.Tags != nil {
		for _, tag := range model.Tags {
			if str, ok := tag.(string); ok {
				role.Metadata.Tags = append(role.Metadata.Tags, str)
			}
		}
	}

	// Convert parent if loaded
	if model.Parent != nil {
		role.Parent = r.modelToDomain(model.Parent)
	}

	// Convert children if loaded
	if len(model.Children) > 0 {
		role.Children = make([]entity.Role, len(model.Children))
		for i, child := range model.Children {
			role.Children[i] = *r.modelToDomain(&child)
		}
	}

	// Convert permissions if loaded
	if len(model.Permissions) > 0 {
		role.Permissions = make([]entity.Permission, len(model.Permissions))
		for i, perm := range model.Permissions {
			role.Permissions[i] = *r.permissionModelToDomain(&perm)
		}
	}

	// Convert users if loaded
	if len(model.Users) > 0 {
		role.Users = make([]entity.User, len(model.Users))
		for i, user := range model.Users {
			role.Users[i] = *r.userModelToDomain(&user)
		}
	}

	return role
}

// permissionModelToDomain converts permission model to domain entity
func (r *RoleRepository) permissionModelToDomain(model *models.Permission) *entity.Permission {
	permission := &entity.Permission{
		AuditableEntity: &entity.AuditableEntity{
			BaseEntity: entity.BaseEntity{
				ID:        model.ID,
				CreatedAt: model.CreatedAt,
				UpdatedAt: model.UpdatedAt,
				DeletedAt: model.DeletedAt,
			},
			CreatedBy: &model.CreatedBy,
			UpdatedBy: model.UpdatedBy,
			DeletedBy: model.DeletedBy,
			Version:   model.Version,
		},
		Name:        model.Name,
		DisplayName: model.DisplayName,
		Type:        entity.PermissionType(model.PermissionType),
		Status:      entity.PermissionStatus(model.Status),
		Scope:       entity.PermissionScope(model.Scope),
		Action:      entity.PermissionAction(model.Action),
		Resource:    entity.PermissionResource(model.Resource),
		IsSystem:    model.IsSystem,
		IsImmutable: model.IsSystem, // System permissions are immutable
		UsageCount:  0,              // Will be calculated separately
		ParentID:    model.ParentID,
		ValidFrom:   model.ValidFrom,
		ValidUntil:  model.ValidTo,
	}

	// Handle description
	if model.Description != nil {
		permission.Description = *model.Description
	}

	// Convert metadata
	permission.Metadata = entity.PermissionMetadata{
		Priority:     model.Priority,
		Weight:       model.Weight,
		RiskLevel:    model.RiskLevel,
		Attributes:   make(map[string]string),
		Tags:         make([]string, 0),
		Dependencies: make([]string, 0),
		Conflicts:    make([]string, 0),
		Constraints:  make([]entity.PermissionConstraint, 0),
	}

	// Convert attributes
	if model.Attributes != nil {
		for k, v := range model.Attributes {
			if str, ok := v.(string); ok {
				permission.Metadata.Attributes[k] = str
			}
		}
	}

	// Convert tags
	if model.Tags != nil {
		for _, tag := range model.Tags {
			if str, ok := tag.(string); ok {
				permission.Metadata.Tags = append(permission.Metadata.Tags, str)
			}
		}
	}

	return permission
}

// userModelToDomain converts user model to domain entity
func (r *RoleRepository) userModelToDomain(model *models.User) *entity.User {
	user := &entity.User{
		AuditableEntity: &entity.AuditableEntity{
			BaseEntity: entity.BaseEntity{
				ID:        model.ID,
				CreatedAt: model.CreatedAt,
				UpdatedAt: model.UpdatedAt,
				DeletedAt: model.DeletedAt,
			},
			CreatedBy: &model.CreatedBy,
			UpdatedBy: model.UpdatedBy,
			DeletedBy: model.DeletedBy,
			Version:   model.Version,
		},
		Username:     model.Username,
		Email:        model.Email,
		PasswordHash: model.PasswordHash,
		Status:       entity.UserStatus(model.Status),
		Type:         entity.UserTypeRegular, // Default to regular
		LastLoginAt:  model.LastLoginAt,
	}

	// Set email verified status
	user.EmailVerified = model.EmailVerifiedAt != nil

	// Set profile information
	user.Profile = entity.UserProfile{
		FirstName: model.FirstName,
		LastName:  model.LastName,
	}

	// Set display name if available
	if model.DisplayName != nil {
		user.Profile.DisplayName = *model.DisplayName
	} else {
		user.Profile.DisplayName = model.FirstName + " " + model.LastName
	}

	// Set preferences
	user.Preferences = entity.UserPreferences{
		Language:         "en",    // Default language
		Timezone:         "UTC",   // Default timezone
		Theme:            "light", // Default theme
		TwoFactorEnabled: model.TwoFactorEnabled,
		Notifications:    make(map[string]bool),
		Metadata:         make(map[string]string),
	}

	// Override with model preferences if available
	if model.Language != nil {
		user.Preferences.Language = *model.Language
	}
	if model.Timezone != nil {
		user.Preferences.Timezone = *model.Timezone
	}
	if model.Theme != nil {
		user.Preferences.Theme = *model.Theme
	}

	return user
}

// Activate activates a role by setting its status to active
func (r *RoleRepository) Activate(ctx context.Context, roleID uuid.UUID) error {
	err := r.db.WithContext(ctx).
		Model(&models.Role{}).
		Where("id = ?", roleID).
		Update("status", "active").Error

	if err != nil {
		r.logger.Error("Failed to activate role", logger.Fields{"error": err, "role_id": roleID.String()})
		return errors.NewInternalError("failed to activate role")
	}

	return nil
}

// Deactivate deactivates a role by setting its status to inactive
func (r *RoleRepository) Deactivate(ctx context.Context, roleID uuid.UUID) error {
	err := r.db.WithContext(ctx).
		Model(&models.Role{}).
		Where("id = ?", roleID).
		Update("status", "inactive").Error

	if err != nil {
		r.logger.Error("Failed to deactivate role", logger.Fields{"error": err, "role_id": roleID.String()})
		return errors.NewInternalError("failed to deactivate role")
	}

	return nil
}

// AddInheritance adds inheritance relationship between roles
func (r *RoleRepository) AddInheritance(ctx context.Context, roleID, inheritsFromID uuid.UUID) error {
	// This would typically use a role_inheritance join table
	// For now, implementing basic logic using role_id and inherits_from_id
	err := r.db.WithContext(ctx).Exec(`
		INSERT INTO role_inheritance (role_id, inherits_from_id, created_at, updated_at)
		VALUES (?, ?, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
		ON CONFLICT (role_id, inherits_from_id) DO NOTHING
	`, roleID, inheritsFromID).Error

	if err != nil {
		r.logger.Error("Failed to add role inheritance", logger.Fields{
			"error":            err,
			"role_id":          roleID.String(),
			"inherits_from_id": inheritsFromID.String(),
		})
		return errors.NewInternalError("failed to add role inheritance")
	}

	return nil
}

// AddTag adds a tag to a role
func (r *RoleRepository) AddTag(ctx context.Context, roleID uuid.UUID, tag string) error {
	// Load the role
	var role models.Role
	err := r.db.WithContext(ctx).First(&role, "id = ?", roleID).Error
	if err != nil {
		return errors.NewNotFoundError("role not found")
	}

	// Add tag to existing tags
	if role.Tags == nil {
		role.Tags = make(models.JSONArray, 0)
	}

	// Check if tag already exists
	for _, existingTag := range role.Tags {
		if str, ok := existingTag.(string); ok && str == tag {
			return nil // Tag already exists
		}
	}

	// Add the new tag
	role.Tags = append(role.Tags, tag)

	// Update the role
	err = r.db.WithContext(ctx).Model(&role).Update("tags", role.Tags).Error
	if err != nil {
		r.logger.Error("Failed to add tag to role", logger.Fields{
			"error":   err,
			"role_id": roleID.String(),
			"tag":     tag,
		})
		return errors.NewInternalError("failed to add tag to role")
	}

	return nil
}

// RemoveTag removes a tag from a role
func (r *RoleRepository) RemoveTag(ctx context.Context, roleID uuid.UUID, tag string) error {
	// Load the role
	var role models.Role
	err := r.db.WithContext(ctx).First(&role, "id = ?", roleID).Error
	if err != nil {
		return errors.NewNotFoundError("role not found")
	}

	// Remove tag from existing tags
	if role.Tags == nil {
		return nil // No tags to remove
	}

	// Find and remove the tag
	var newTags models.JSONArray
	for _, existingTag := range role.Tags {
		if str, ok := existingTag.(string); ok && str != tag {
			newTags = append(newTags, existingTag)
		}
	}

	role.Tags = newTags

	// Update the role
	err = r.db.WithContext(ctx).Model(&role).Update("tags", role.Tags).Error
	if err != nil {
		r.logger.Error("Failed to remove tag from role", logger.Fields{
			"error":   err,
			"role_id": roleID.String(),
			"tag":     tag,
		})
		return errors.NewInternalError("failed to remove tag from role")
	}

	return nil
}

// Archive archives a role by setting its status to archived
func (r *RoleRepository) Archive(ctx context.Context, roleID uuid.UUID) error {
	err := r.db.WithContext(ctx).
		Model(&models.Role{}).
		Where("id = ?", roleID).
		Update("status", "archived").Error

	if err != nil {
		r.logger.Error("Failed to archive role", logger.Fields{"error": err, "role_id": roleID.String()})
		return errors.NewInternalError("failed to archive role")
	}

	return nil
}

// Unarchive unarchives a role by setting its status to active
func (r *RoleRepository) Unarchive(ctx context.Context, roleID uuid.UUID) error {
	err := r.db.WithContext(ctx).
		Model(&models.Role{}).
		Where("id = ?", roleID).
		Update("status", "active").Error

	if err != nil {
		r.logger.Error("Failed to unarchive role", logger.Fields{"error": err, "role_id": roleID.String()})
		return errors.NewInternalError("failed to unarchive role")
	}

	return nil
}

// AssignToUser assigns a role to a user
func (r *RoleRepository) AssignToUser(ctx context.Context, roleID, userID uuid.UUID) error {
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
		return errors.NewInternalError("failed to assign role to user")
	}

	r.logger.Info("Role assigned to user successfully", logger.Fields{"role_id": roleID, "user_id": userID})
	return nil
}

// UnassignFromUser removes a role from a user
func (r *RoleRepository) UnassignFromUser(ctx context.Context, roleID, userID uuid.UUID) error {
	result := r.db.WithContext(ctx).
		Table("user_roles").
		Where("user_id = ? AND role_id = ? AND is_active = ?", userID, roleID, true).
		Updates(map[string]interface{}{
			"is_active":  false,
			"revoked_at": time.Now().UTC(),
			"updated_at": time.Now().UTC(),
		})

	if result.Error != nil {
		return errors.NewInternalError("failed to unassign role from user")
	}

	if result.RowsAffected == 0 {
		return errors.NewNotFoundError("role assignment not found")
	}

	r.logger.Info("Role unassigned from user successfully", logger.Fields{"role_id": roleID, "user_id": userID})
	return nil
}

// UnassignPermission removes a permission from a role
func (r *RoleRepository) UnassignPermission(ctx context.Context, roleID, permissionID uuid.UUID) error {
	result := r.db.WithContext(ctx).
		Table("role_permissions").
		Where("role_id = ? AND permission_id = ? AND is_active = ?", roleID, permissionID, true).
		Updates(map[string]interface{}{
			"is_active":  false,
			"revoked_at": time.Now().UTC(),
			"updated_at": time.Now().UTC(),
		})

	if result.Error != nil {
		return errors.NewInternalError("failed to unassign permission from role")
	}

	if result.RowsAffected == 0 {
		return errors.NewNotFoundError("permission assignment not found")
	}

	r.logger.Info("Permission unassigned from role successfully", logger.Fields{"role_id": roleID, "permission_id": permissionID})
	return nil
}

// GetUserRoles retrieves all roles assigned to a user
func (r *RoleRepository) GetUserRoles(ctx context.Context, userID uuid.UUID) ([]*entity.Role, error) {
	var models []models.Role

	err := r.db.WithContext(ctx).
		Table("roles").
		Joins("JOIN user_roles ON roles.id = user_roles.role_id").
		Where("user_roles.user_id = ? AND user_roles.is_active = ? AND (user_roles.expires_at IS NULL OR user_roles.expires_at > ?)",
			userID, true, time.Now()).
		Preload("Permissions").
		Find(&models).Error

	if err != nil {
		return nil, errors.NewInternalError("failed to get user roles")
	}

	// Convert to domain entities
	roles := make([]*entity.Role, len(models))
	for i, model := range models {
		roles[i] = r.modelToDomain(&model)
	}

	return roles, nil
}

// SetStatus sets the status of a role
func (r *RoleRepository) SetStatus(ctx context.Context, roleID uuid.UUID, status entity.RoleStatus) error {
	result := r.db.WithContext(ctx).
		Model(&models.Role{}).
		Where("id = ?", roleID).
		Update("status", status)

	if result.Error != nil {
		return errors.NewInternalError("failed to set role status")
	}

	if result.RowsAffected == 0 {
		return errors.NewNotFoundError("role not found")
	}

	r.logger.Info("Role status updated successfully", logger.Fields{"role_id": roleID, "status": status})
	return nil
}

// HealthCheck performs a health check on the role repository
func (r *RoleRepository) HealthCheck(ctx context.Context) error {
	var count int64
	err := r.db.WithContext(ctx).Model(&models.Role{}).Count(&count).Error
	if err != nil {
		return errors.NewInternalError("role repository health check failed")
	}
	return nil
}

// UpdateFields updates specific fields of a role
func (r *RoleRepository) UpdateFields(ctx context.Context, id uuid.UUID, fields repository.RoleUpdateFields) error {
	updates := make(map[string]interface{})

	if fields.Name != nil {
		updates["name"] = *fields.Name
	}
	if fields.DisplayName != nil {
		updates["display_name"] = *fields.DisplayName
	}
	if fields.Description != nil {
		updates["description"] = *fields.Description
	}
	if fields.Status != nil {
		updates["status"] = *fields.Status
	}
	if fields.UpdatedBy != nil {
		updates["updated_by"] = *fields.UpdatedBy
	}

	if len(updates) == 0 {
		return errors.NewValidationError("no fields to update")
	}

	updates["updated_at"] = time.Now().UTC()

	result := r.db.WithContext(ctx).
		Model(&models.Role{}).
		Where("id = ?", id).
		Updates(updates)

	if result.Error != nil {
		return errors.NewInternalError("failed to update role fields")
	}

	if result.RowsAffected == 0 {
		return errors.NewNotFoundError("role not found")
	}

	r.logger.Info("Role fields updated successfully", logger.Fields{"role_id": id})
	return nil
}

// Exists checks if a role exists by ID
func (r *RoleRepository) Exists(ctx context.Context, id uuid.UUID) (bool, error) {
	var count int64
	err := r.db.WithContext(ctx).
		Model(&models.Role{}).
		Where("id = ?", id).
		Count(&count).Error

	if err != nil {
		return false, errors.NewInternalError("failed to check role existence")
	}

	return count > 0, nil
}

// GetByIDs retrieves multiple roles by their IDs
func (r *RoleRepository) GetByIDs(ctx context.Context, ids []uuid.UUID) ([]*entity.Role, error) {
	if len(ids) == 0 {
		return []*entity.Role{}, nil
	}

	var models []models.Role
	err := r.db.WithContext(ctx).
		Preload("Permissions").
		Where("id IN ?", ids).
		Find(&models).Error

	if err != nil {
		return nil, errors.NewInternalError("failed to get roles by IDs")
	}

	// Convert to domain entities
	roles := make([]*entity.Role, len(models))
	for i, model := range models {
		roles[i] = r.modelToDomain(&model)
	}

	return roles, nil
}

// CreateBatch creates multiple roles in a single transaction
func (r *RoleRepository) CreateBatch(ctx context.Context, roles []*entity.Role) (*repository.RoleBulkOperation, error) {
	if len(roles) == 0 {
		return &repository.RoleBulkOperation{}, nil
	}

	result := &repository.RoleBulkOperation{
		ProcessedIDs: make([]uuid.UUID, 0, len(roles)),
		Errors:       make([]repository.BulkError, 0),
	}

	tx := r.db.WithContext(ctx).Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	for _, role := range roles {
		model := r.domainToModel(role)
		if err := tx.Create(model).Error; err != nil {
			result.FailureCount++
			result.Errors = append(result.Errors, repository.BulkError{
				ID:    role.ID,
				Error: err.Error(),
			})
		} else {
			result.SuccessCount++
			result.ProcessedIDs = append(result.ProcessedIDs, model.ID)
			// Update domain entity with generated values
			role.ID = model.ID
			role.CreatedAt = model.CreatedAt
			role.UpdatedAt = model.UpdatedAt
		}
	}

	if err := tx.Commit().Error; err != nil {
		return nil, errors.NewInternalError("failed to commit batch role creation")
	}

	r.logger.Info("Batch role creation completed", logger.Fields{
		"success_count": result.SuccessCount,
		"failure_count": result.FailureCount,
	})

	return result, nil
}

// Search searches for roles based on criteria
func (r *RoleRepository) Search(ctx context.Context, criteria repository.RoleSearchCriteria, pagination *valueobject.Pagination) ([]*entity.Role, error) {
	query := r.db.WithContext(ctx).Model(&models.Role{})

	// Apply search criteria
	if criteria.Name != nil {
		query = query.Where("name = ?", *criteria.Name)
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
			"LOWER(name) LIKE ? OR LOWER(display_name) LIKE ? OR LOWER(description) LIKE ?",
			searchTerm, searchTerm, searchTerm,
		)
	}

	// Apply pagination
	if pagination != nil {
		offset := (pagination.Page - 1) * pagination.Limit
		query = query.Offset(offset).Limit(pagination.Limit)
	}

	var models []models.Role
	err := query.Preload("Permissions").Find(&models).Error
	if err != nil {
		return nil, errors.NewInternalError("failed to search roles")
	}

	// Convert to domain entities
	roles := make([]*entity.Role, len(models))
	for i, model := range models {
		roles[i] = r.modelToDomain(&model)
	}

	return roles, nil
}

// Count returns the total number of roles
func (r *RoleRepository) Count(ctx context.Context) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&models.Role{}).Count(&count).Error
	if err != nil {
		return 0, errors.NewInternalError("failed to count roles")
	}
	return count, nil
}

// CountByCriteria returns the count of roles matching the criteria
func (r *RoleRepository) CountByCriteria(ctx context.Context, criteria repository.RoleSearchCriteria) (int64, error) {
	query := r.db.WithContext(ctx).Model(&models.Role{})

	// Apply search criteria
	if criteria.Name != nil {
		query = query.Where("name = ?", *criteria.Name)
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
			"LOWER(name) LIKE ? OR LOWER(display_name) LIKE ? OR LOWER(description) LIKE ?",
			searchTerm, searchTerm, searchTerm,
		)
	}

	var count int64
	err := query.Count(&count).Error
	if err != nil {
		return 0, errors.NewInternalError("failed to count roles by criteria")
	}

	return count, nil
}

// FindActive retrieves all active roles
func (r *RoleRepository) FindActive(ctx context.Context, pagination *valueobject.Pagination) ([]*entity.Role, error) {
	query := r.db.WithContext(ctx).
		Model(&models.Role{}).
		Where("status = ?", entity.RoleStatusActive)

	// Apply pagination
	if pagination != nil {
		offset := (pagination.Page - 1) * pagination.Limit
		query = query.Offset(offset).Limit(pagination.Limit)
	}

	var models []models.Role
	err := query.Preload("Permissions").Find(&models).Error
	if err != nil {
		return nil, errors.NewInternalError("failed to find active roles")
	}

	// Convert to domain entities
	roles := make([]*entity.Role, len(models))
	for i, model := range models {
		roles[i] = r.modelToDomain(&model)
	}

	return roles, nil
}

// GetByStatus retrieves roles by status
func (r *RoleRepository) GetByStatus(ctx context.Context, status entity.RoleStatus, pagination *valueobject.Pagination) ([]*entity.Role, error) {
	query := r.db.WithContext(ctx).
		Model(&models.Role{}).
		Where("status = ?", status)

	// Apply pagination
	if pagination != nil {
		offset := (pagination.Page - 1) * pagination.Limit
		query = query.Offset(offset).Limit(pagination.Limit)
	}

	var models []models.Role
	err := query.Preload("Permissions").Find(&models).Error
	if err != nil {
		return nil, errors.NewInternalError("failed to get roles by status")
	}

	// Convert to domain entities
	roles := make([]*entity.Role, len(models))
	for i, model := range models {
		roles[i] = r.modelToDomain(&model)
	}

	return roles, nil
}
