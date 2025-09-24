package postgres

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/lib/pq"
	"gorm.io/gorm"

	"github.com/golang-devlab-boilerplate/internal/domain/entity"
	"github.com/golang-devlab-boilerplate/internal/domain/repository"
	"github.com/golang-devlab-boilerplate/internal/domain/valueobject"
	"github.com/golang-devlab-boilerplate/internal/infrastructure/persistence/postgres/models"
	"github.com/golang-devlab-boilerplate/pkg/errors"
	"github.com/golang-devlab-boilerplate/pkg/logger"
)

// PermissionRepository implements the permission repository interface
type PermissionRepository struct {
	db     *gorm.DB
	logger logger.Logger
}

// NewPermissionRepository creates a new permission repository instance
func NewPermissionRepository(db *gorm.DB, logger logger.Logger) repository.PermissionRepository {
	return &PermissionRepository{
		db:     db,
		logger: logger,
	}
}

// Create creates a new permission
func (r *PermissionRepository) Create(ctx context.Context, permission *entity.Permission) error {
	if permission == nil {
		return errors.NewValidationError("permission cannot be nil")
	}

	// Convert domain entity to database model
	model := r.domainToModel(permission)

	// Create permission with transaction
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(model).Error; err != nil {
			if strings.Contains(err.Error(), "duplicate key") {
				if strings.Contains(err.Error(), "name") {
					return errors.NewConflictError("permission name already exists")
				}
				if strings.Contains(err.Error(), "code") {
					return errors.NewConflictError("permission code already exists")
				}
				return errors.NewConflictError("permission already exists")
			}
			return errors.NewInternalError("failed to create permission")
		}

		// Update the domain entity with generated values
		permission.ID = model.ID
		permission.CreatedAt = model.CreatedAt
		permission.UpdatedAt = model.UpdatedAt
		permission.Version = model.Version

		return nil
	})

	if err != nil {
		r.logger.Error("Failed to create permission", logger.Fields{"error": err, "permission_name": permission.Name})
		return err
	}

	r.logger.Info("Permission created successfully", logger.Fields{"permission_id": permission.ID, "name": permission.Name})
	return nil
}

// GetByID retrieves a permission by ID
func (r *PermissionRepository) GetByID(ctx context.Context, id uuid.UUID) (*entity.Permission, error) {
	var model models.Permission

	err := r.db.WithContext(ctx).
		Preload("Roles").
		Preload("Parent").
		Preload("Children").
		Preload("Dependencies").
		First(&model, "id = ?", id).Error

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.NewNotFoundError("permission not found")
		}
		return nil, errors.NewInternalError("failed to get permission")
	}

	return r.modelToDomain(&model), nil
}

// GetByName retrieves a permission by name
func (r *PermissionRepository) GetByName(ctx context.Context, name string) (*entity.Permission, error) {
	var model models.Permission

	err := r.db.WithContext(ctx).
		Preload("Roles").
		Preload("Parent").
		Preload("Children").
		Preload("Dependencies").
		First(&model, "name = ?", name).Error

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.NewNotFoundError("permission not found")
		}
		return nil, errors.NewInternalError("failed to get permission by name")
	}

	return r.modelToDomain(&model), nil
}

// GetByCode retrieves a permission by code
func (r *PermissionRepository) GetByCode(ctx context.Context, code string) (*entity.Permission, error) {
	var model models.Permission

	err := r.db.WithContext(ctx).
		Preload("Roles").
		Preload("Parent").
		Preload("Children").
		Preload("Dependencies").
		First(&model, "code = ?", code).Error

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.NewNotFoundError("permission not found")
		}
		return nil, errors.NewInternalError("failed to get permission by code")
	}

	return r.modelToDomain(&model), nil
}

// GetByIDs retrieves permissions by multiple IDs
func (r *PermissionRepository) GetByIDs(ctx context.Context, ids []uuid.UUID) ([]*entity.Permission, error) {
	if len(ids) == 0 {
		return []*entity.Permission{}, nil
	}

	var models []models.Permission
	err := r.db.WithContext(ctx).
		Preload("Roles").
		Preload("Parent").
		Preload("Children").
		Preload("Dependencies").
		Where("id IN ?", ids).
		Order("name ASC").
		Find(&models).Error

	if err != nil {
		return nil, errors.NewInternalError("failed to get permissions by IDs")
	}

	// Convert to domain entity
	permissions := make([]*entity.Permission, len(models))
	for i, model := range models {
		permissions[i] = r.modelToDomain(&model)
	}

	return permissions, nil
}

// CreateBatch creates multiple permissions in a single transaction
func (r *PermissionRepository) CreateBatch(ctx context.Context, permissions []*entity.Permission) (*repository.PermissionBulkOperation, error) {
	if len(permissions) == 0 {
		return &repository.PermissionBulkOperation{}, nil
	}

	result := &repository.PermissionBulkOperation{
		ProcessedIDs: make([]uuid.UUID, 0, len(permissions)),
		Errors:       make([]repository.BulkError, 0),
	}

	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		for _, permission := range permissions {
			if permission == nil {
				result.FailureCount++
				result.Errors = append(result.Errors, repository.BulkError{
					ID:    uuid.Nil,
					Error: "permission cannot be nil",
				})
				continue
			}

			model := r.domainToModel(permission)
			if err := tx.Create(model).Error; err != nil {
				result.FailureCount++
				message := "failed to create permission"
				if strings.Contains(err.Error(), "duplicate key") {
					message = "permission already exists"
				}
				result.Errors = append(result.Errors, repository.BulkError{
					ID:    permission.ID,
					Error: message,
				})
				continue
			}

			// Update domain entity with generated values
			permission.ID = model.ID
			permission.CreatedAt = model.CreatedAt
			permission.UpdatedAt = model.UpdatedAt
			permission.Version = model.Version

			result.SuccessCount++
			result.ProcessedIDs = append(result.ProcessedIDs, permission.ID)
		}
		return nil
	})

	if err != nil {
		return nil, errors.NewInternalError("failed to create permissions batch")
	}

	return result, nil
}

// Search searches permissions based on criteria
func (r *PermissionRepository) Search(ctx context.Context, criteria repository.PermissionSearchCriteria, pagination *valueobject.Pagination) ([]*entity.Permission, error) {
	query := r.db.WithContext(ctx).
		Preload("Roles").
		Preload("Parent").
		Preload("Children").
		Preload("Dependencies")

	// Apply search criteria filters
	if criteria.Name != nil {
		query = query.Where("name ILIKE ?", "%"+*criteria.Name+"%")
	}

	if criteria.Status != nil {
		query = query.Where("status = ?", string(*criteria.Status))
	}

	if len(criteria.IDs) > 0 {
		query = query.Where("id IN ?", criteria.IDs)
	}

	// Handle general search term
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

	var models []models.Permission
	err := query.Order("name ASC").Find(&models).Error

	if err != nil {
		return nil, errors.NewInternalError("failed to search permissions")
	}

	// Convert to domain entity
	permissions := make([]*entity.Permission, len(models))
	for i, model := range models {
		permissions[i] = r.modelToDomain(&model)
	}

	return permissions, nil
}

// Exists checks if a permission exists by ID
func (r *PermissionRepository) Exists(ctx context.Context, id uuid.UUID) (bool, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&models.Permission{}).Where("id = ?", id).Count(&count).Error
	if err != nil {
		return false, errors.NewInternalError("failed to check permission existence")
	}
	return count > 0, nil
}

// UpdateFields updates specific fields of a permission
func (r *PermissionRepository) UpdateFields(ctx context.Context, id uuid.UUID, fields repository.PermissionUpdateFields) error {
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
		updates["status"] = string(*fields.Status)
	}
	if fields.UpdatedBy != nil {
		updates["updated_by"] = *fields.UpdatedBy
	}

	if len(updates) == 0 {
		return nil // No fields to update
	}

	updates["updated_at"] = time.Now()

	err := r.db.WithContext(ctx).Model(&models.Permission{}).Where("id = ?", id).Updates(updates).Error
	if err != nil {
		return errors.NewInternalError("failed to update permission fields")
	}

	return nil
}

// FindActive retrieves active permissions
func (r *PermissionRepository) FindActive(ctx context.Context, pagination *valueobject.Pagination) ([]*entity.Permission, error) {
	query := r.db.WithContext(ctx).
		Preload("Roles").
		Preload("Parent").
		Preload("Children").
		Preload("Dependencies").
		Where("status = ?", string(entity.PermissionStatusActive))

	// Apply pagination
	if pagination != nil {
		offset := (pagination.Page - 1) * pagination.Limit
		query = query.Offset(offset).Limit(pagination.Limit)
	}

	var models []models.Permission
	err := query.Order("name ASC").Find(&models).Error

	if err != nil {
		return nil, errors.NewInternalError("failed to find active permissions")
	}

	// Convert to domain entity
	permissions := make([]*entity.Permission, len(models))
	for i, model := range models {
		permissions[i] = r.modelToDomain(&model)
	}

	return permissions, nil
}

// GetByType retrieves permissions by type
func (r *PermissionRepository) GetByType(ctx context.Context, permissionType entity.PermissionType, pagination *valueobject.Pagination) ([]*entity.Permission, error) {
	query := r.db.WithContext(ctx).
		Preload("Roles").
		Preload("Parent").
		Preload("Children").
		Preload("Dependencies").
		Where("permission_type = ?", string(permissionType))

	// Apply pagination
	if pagination != nil {
		offset := (pagination.Page - 1) * pagination.Limit
		query = query.Offset(offset).Limit(pagination.Limit)
	}

	var models []models.Permission
	err := query.Order("priority ASC, name ASC").Find(&models).Error

	if err != nil {
		return nil, errors.NewInternalError("failed to get permissions by type")
	}

	// Convert to domain entity
	permissions := make([]*entity.Permission, len(models))
	for i, model := range models {
		permissions[i] = r.modelToDomain(&model)
	}

	return permissions, nil
}

// GetByStatus retrieves permissions by status
func (r *PermissionRepository) GetByStatus(ctx context.Context, status entity.PermissionStatus, pagination *valueobject.Pagination) ([]*entity.Permission, error) {
	query := r.db.WithContext(ctx).
		Preload("Roles").
		Preload("Parent").
		Preload("Children").
		Preload("Dependencies").
		Where("status = ?", string(status))

	// Apply pagination
	if pagination != nil {
		offset := (pagination.Page - 1) * pagination.Limit
		query = query.Offset(offset).Limit(pagination.Limit)
	}

	var models []models.Permission
	err := query.Order("name ASC").Find(&models).Error

	if err != nil {
		return nil, errors.NewInternalError("failed to get permissions by status")
	}

	// Convert to domain entity
	permissions := make([]*entity.Permission, len(models))
	for i, model := range models {
		permissions[i] = r.modelToDomain(&model)
	}

	return permissions, nil
}

// GetByAction retrieves permissions by action
func (r *PermissionRepository) GetByAction(ctx context.Context, action entity.PermissionAction, pagination *valueobject.Pagination) ([]*entity.Permission, error) {
	query := r.db.WithContext(ctx).
		Preload("Roles").
		Preload("Parent").
		Preload("Children").
		Preload("Dependencies").
		Where("action = ?", string(action))

	// Apply pagination
	if pagination != nil {
		offset := (pagination.Page - 1) * pagination.Limit
		query = query.Offset(offset).Limit(pagination.Limit)
	}

	var models []models.Permission
	err := query.Order("priority ASC, name ASC").Find(&models).Error

	if err != nil {
		return nil, errors.NewInternalError("failed to get permissions by action")
	}

	// Convert to domain entity
	permissions := make([]*entity.Permission, len(models))
	for i, model := range models {
		permissions[i] = r.modelToDomain(&model)
	}

	return permissions, nil
}

// GetByActionAndResource retrieves permissions by action and resource
func (r *PermissionRepository) GetByActionAndResource(ctx context.Context, action entity.PermissionAction, resource entity.PermissionResource, pagination *valueobject.Pagination) ([]*entity.Permission, error) {
	query := r.db.WithContext(ctx).
		Preload("Roles").
		Preload("Parent").
		Preload("Children").
		Preload("Dependencies").
		Where("action = ? AND resource = ?", string(action), string(resource))

	// Apply pagination
	if pagination != nil {
		offset := (pagination.Page - 1) * pagination.Limit
		query = query.Offset(offset).Limit(pagination.Limit)
	}

	var models []models.Permission
	err := query.Order("priority ASC, name ASC").Find(&models).Error

	if err != nil {
		return nil, errors.NewInternalError("failed to get permissions by action and resource")
	}

	// Convert to domain entity
	permissions := make([]*entity.Permission, len(models))
	for i, model := range models {
		permissions[i] = r.modelToDomain(&model)
	}

	return permissions, nil
}

// GetRolePermissions retrieves permissions for a role
func (r *PermissionRepository) GetRolePermissions(ctx context.Context, roleID uuid.UUID) ([]*entity.Permission, error) {
	var models []models.Permission

	err := r.db.WithContext(ctx).
		Table("permissions").
		Joins("JOIN role_permissions ON permissions.id = role_permissions.permission_id").
		Where("role_permissions.role_id = ? AND role_permissions.is_active = ?", roleID, true).
		Where("permissions.status = ?", string(entity.PermissionStatusActive)).
		Preload("Roles").
		Preload("Parent").
		Preload("Children").
		Order("permissions.priority ASC, permissions.name ASC").
		Find(&models).Error

	if err != nil {
		return nil, errors.NewInternalError("failed to get role permissions")
	}

	// Convert to domain entity
	permissions := make([]*entity.Permission, len(models))
	for i, model := range models {
		permissions[i] = r.modelToDomain(&model)
	}

	return permissions, nil
}

// GetUserEffectivePermissions retrieves effective permissions for a user
func (r *PermissionRepository) GetUserEffectivePermissions(ctx context.Context, userID uuid.UUID) ([]*entity.Permission, error) {
	var permissionModels []models.Permission

	// Get permissions from roles
	err := r.db.WithContext(ctx).
		Table("permissions").
		Joins("JOIN role_permissions ON permissions.id = role_permissions.permission_id").
		Joins("JOIN user_roles ON role_permissions.role_id = user_roles.role_id").
		Where("user_roles.user_id = ? AND user_roles.is_active = ? AND (user_roles.expires_at IS NULL OR user_roles.expires_at > ?)",
			userID, true, time.Now()).
		Where("permissions.status = ?", string(entity.PermissionStatusActive)).
		Group("permissions.id").
		Find(&permissionModels).Error

	if err != nil {
		return nil, errors.NewInternalError("failed to get user permissions from roles")
	}

	// Get direct permissions
	var directPermissions []models.Permission
	err = r.db.WithContext(ctx).
		Table("permissions").
		Joins("JOIN permission_grants ON permissions.id = permission_grants.permission_id").
		Where("permission_grants.user_id = ? AND permission_grants.is_active = ? AND (permission_grants.expires_at IS NULL OR permission_grants.expires_at > ?)",
			userID, true, time.Now()).
		Where("permissions.status = ?", string(entity.PermissionStatusActive)).
		Find(&directPermissions).Error

	if err != nil {
		return nil, errors.NewInternalError("failed to get direct user permissions")
	}

	// Combine and deduplicate permissions
	permissionMap := make(map[uuid.UUID]*models.Permission)
	for _, perm := range permissionModels {
		permissionMap[perm.ID] = &perm
	}
	for _, perm := range directPermissions {
		permissionMap[perm.ID] = &perm
	}

	// Convert to domain entities
	permissions := make([]*entity.Permission, 0, len(permissionMap))
	for _, model := range permissionMap {
		permissions = append(permissions, r.modelToDomain(model))
	}

	return permissions, nil
}

// Deactivate deactivates a permission
func (r *PermissionRepository) Deactivate(ctx context.Context, permissionID uuid.UUID) error {
	return r.SetStatus(ctx, permissionID, entity.PermissionStatusInactive)
}

// SetStatus sets the status of a permission
func (r *PermissionRepository) SetStatus(ctx context.Context, permissionID uuid.UUID, status entity.PermissionStatus) error {
	err := r.db.WithContext(ctx).
		Model(&models.Permission{}).
		Where("id = ?", permissionID).
		Update("status", string(status)).Error

	if err != nil {
		return errors.NewInternalError("failed to set permission status")
	}

	return nil
}

// HealthCheck performs a health check on the repository
func (r *PermissionRepository) HealthCheck(ctx context.Context) error {
	var count int64
	err := r.db.WithContext(ctx).Model(&models.Permission{}).Count(&count).Error
	if err != nil {
		return errors.NewInternalError("permission repository health check failed")
	}
	return nil
}

// GetByResource retrieves permissions by resource
func (r *PermissionRepository) GetByResource(ctx context.Context, resource entity.PermissionResource, pagination *valueobject.Pagination) ([]*entity.Permission, error) {
	query := r.db.WithContext(ctx).
		Preload("Roles").
		Preload("Parent").
		Preload("Children").
		Preload("Dependencies").
		Where("resource = ?", string(resource))

	// Apply pagination
	if pagination != nil {
		offset := (pagination.Page - 1) * pagination.Limit
		query = query.Offset(offset).Limit(pagination.Limit)
	}

	var models []models.Permission
	err := query.Order("priority ASC, name ASC").Find(&models).Error

	if err != nil {
		return nil, errors.NewInternalError("failed to get permissions by resource")
	}

	// Convert to domain entity
	permissions := make([]*entity.Permission, len(models))
	for i, model := range models {
		permissions[i] = r.modelToDomain(&model)
	}

	return permissions, nil
}

// GetByResourceAndAction retrieves a permission by resource and action
func (r *PermissionRepository) GetByResourceAndAction(ctx context.Context, resource, action string) (*entity.Permission, error) {
	var model models.Permission

	err := r.db.WithContext(ctx).
		Preload("Roles").
		Preload("Parent").
		Preload("Children").
		Preload("Dependencies").
		First(&model, "resource = ? AND action = ?", resource, action).Error

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.NewNotFoundError("permission not found")
		}
		return nil, errors.NewInternalError("failed to get permission by resource and action")
	}

	return r.modelToDomain(&model), nil
}

// Update updates an existing permission
func (r *PermissionRepository) Update(ctx context.Context, permission *entity.Permission) error {
	if permission == nil {
		return errors.NewValidationError("permission cannot be nil")
	}

	model := r.domainToModel(permission)

	// Update with optimistic locking
	result := r.db.WithContext(ctx).
		Model(&model).
		Where("id = ? AND version = ?", permission.ID, permission.Version).
		Updates(map[string]interface{}{
			"name":            model.Name,
			"display_name":    model.DisplayName,
			"description":     model.Description,
			"code":            model.Code,
			"permission_type": model.PermissionType,
			"scope":           model.Scope,
			"status":          model.Status,
			"is_grantable":    model.IsGrantable,
			"resource":        model.Resource,
			"action":          model.Action,
			"effect":          model.Effect,
			"level":           model.Level,
			"parent_id":       model.ParentID,
			"path":            model.Path,
			"priority":        model.Priority,
			"weight":          model.Weight,
			"risk_level":      model.RiskLevel,
			"is_privileged":   model.IsPrivileged,
			"is_dangerous":    model.IsDangerous,
			"requires_mfa":    model.RequiresMFA,
			"can_delegate":    model.CanDelegate,
			"can_inherit":     model.CanInherit,
			"valid_from":      model.ValidFrom,
			"valid_to":        model.ValidTo,
			"expires_at":      model.ExpiresAt,
			"metadata":        model.Metadata,
			"updated_at":      time.Now().UTC(),
			"version":         gorm.Expr("version + 1"),
		})

	if result.Error != nil {
		if strings.Contains(result.Error.Error(), "duplicate key") {
			if strings.Contains(result.Error.Error(), "name") {
				return errors.NewConflictError("permission name already exists")
			}
			if strings.Contains(result.Error.Error(), "code") {
				return errors.NewConflictError("permission code already exists")
			}
		}
		return errors.NewInternalError("failed to update permission")
	}

	if result.RowsAffected == 0 {
		return errors.NewConflictError("permission was modified by another process")
	}

	// Increment version in domain entity
	permission.Version++
	permission.UpdatedAt = time.Now().UTC()

	r.logger.Info("Permission updated successfully", logger.Fields{"permission_id": permission.ID, "name": permission.Name})
	return nil
}

// Delete soft deletes a permission
func (r *PermissionRepository) Delete(ctx context.Context, id uuid.UUID) error {
	// Check if permission has active grants
	var grantCount int64
	err := r.db.WithContext(ctx).
		Table("role_permissions").
		Where("permission_id = ? AND is_active = ? AND (expires_at IS NULL OR expires_at > ?)", id, true, time.Now()).
		Count(&grantCount).Error

	if err != nil {
		return errors.NewInternalError("failed to check permission grants")
	}

	if grantCount > 0 {
		return errors.NewConflictError("cannot delete permission with active grants")
	}

	// Check if permission has dependencies
	var depCount int64
	err = r.db.WithContext(ctx).
		Table("permission_dependencies").
		Where("permission_id = ? OR depends_on_id = ?", id, id).
		Count(&depCount).Error

	if err != nil {
		return errors.NewInternalError("failed to check permission dependencies")
	}

	if depCount > 0 {
		return errors.NewConflictError("cannot delete permission with dependencies")
	}

	// Check if permission has children
	var childCount int64
	err = r.db.WithContext(ctx).
		Model(&models.Permission{}).
		Where("parent_id = ?", id).
		Count(&childCount).Error

	if err != nil {
		return errors.NewInternalError("failed to check permission children")
	}

	if childCount > 0 {
		return errors.NewConflictError("cannot delete permission with child permissions")
	}

	result := r.db.WithContext(ctx).Delete(&models.Permission{}, "id = ?", id)

	if result.Error != nil {
		return errors.NewInternalError("failed to delete permission")
	}

	if result.RowsAffected == 0 {
		return errors.NewNotFoundError("permission not found")
	}

	r.logger.Info("Permission deleted successfully", logger.Fields{"permission_id": id})
	return nil
}

// List retrieves permissions with pagination and filtering
func (r *PermissionRepository) List(ctx context.Context, pagination *valueobject.Pagination) ([]*entity.Permission, error) {
	query := r.db.WithContext(ctx).Model(&models.Permission{})

	// Apply search filter
	if pagination.Search != "" {
		searchTerm := "%" + strings.ToLower(pagination.Search) + "%"
		query = query.Where(
			"LOWER(name) LIKE ? OR LOWER(display_name) LIKE ? OR LOWER(description) LIKE ? OR LOWER(resource) LIKE ? OR LOWER(action) LIKE ?",
			searchTerm, searchTerm, searchTerm, searchTerm, searchTerm,
		)
	}

	// Apply sorting
	if len(pagination.Sort) > 0 {
		for _, sort := range pagination.Sort {
			if sort.Field != "" {
				direction := "ASC"
				if sort.Direction == "desc" {
					direction = "DESC"
				}
				query = query.Order(sort.Field + " " + direction)
			}
		}
	} else {
		query = query.Order("created_at DESC")
	}

	// Apply pagination
	if pagination.Limit > 0 {
		query = query.Limit(pagination.Limit)
	}
	if pagination.Offset > 0 {
		query = query.Offset(pagination.Offset)
	}
	// Fetch records with preloading
	var models []models.Permission
	err := query.
		Preload("Roles").
		Preload("Parent").
		Preload("Children").
		Find(&models).Error

	if err != nil {
		return nil, errors.NewInternalError("failed to list permissions")
	}

	// Convert to domain entity
	permissions := make([]*entity.Permission, len(models))
	for i, model := range models {
		permissions[i] = r.modelToDomain(&model)
	}

	return permissions, nil
}

// ExistsByName checks if a permission exists by name
func (r *PermissionRepository) ExistsByName(ctx context.Context, name string) (bool, error) {
	var count int64
	err := r.db.WithContext(ctx).
		Model(&models.Permission{}).
		Where("name = ?", name).
		Count(&count).Error

	if err != nil {
		return false, errors.NewInternalError("failed to check permission existence by name")
	}

	return count > 0, nil
}

// ExistsByCode checks if a permission exists by code
func (r *PermissionRepository) ExistsByCode(ctx context.Context, code string) (bool, error) {
	var count int64
	err := r.db.WithContext(ctx).
		Model(&models.Permission{}).
		Where("code = ?", code).
		Count(&count).Error

	if err != nil {
		return false, errors.NewInternalError("failed to check permission existence by code")
	}

	return count > 0, nil
}

// ExistsByResourceAndAction checks if a permission exists by resource and action
func (r *PermissionRepository) ExistsByResourceAndAction(ctx context.Context, resource, action string) (bool, error) {
	var count int64
	err := r.db.WithContext(ctx).
		Model(&models.Permission{}).
		Where("resource = ? AND action = ?", resource, action).
		Count(&count).Error

	if err != nil {
		return false, errors.NewInternalError("failed to check permission existence by resource and action")
	}

	return count > 0, nil
}

// GetHierarchy retrieves the complete permission hierarchy
func (r *PermissionRepository) GetHierarchy(ctx context.Context) ([]*entity.Permission, error) {
	var models []models.Permission

	err := r.db.WithContext(ctx).
		Preload("Roles").
		Preload("Parent").
		Preload("Children").
		Preload("Dependencies").
		Order("level ASC, priority ASC, name ASC").
		Find(&models).Error

	if err != nil {
		return nil, errors.NewInternalError("failed to get permission hierarchy")
	}

	// Convert to domain entity
	permissions := make([]*entity.Permission, len(models))
	for i, model := range models {
		permissions[i] = r.modelToDomain(&model)
	}

	return permissions, nil
}

// GetChildren retrieves all child permissions of a parent permission
func (r *PermissionRepository) GetChildren(ctx context.Context, parentID uuid.UUID, recursive bool) ([]*entity.Permission, error) {
	var permissionModels []models.Permission
	var err error

	if recursive {
		// Get all descendants using path-based query
		var parentPath string
		err = r.db.WithContext(ctx).
			Model(&models.Permission{}).
			Select("path").
			Where("id = ?", parentID).
			Scan(&parentPath).Error

		if err != nil {
			return nil, errors.NewInternalError("failed to get parent permission path")
		}

		err = r.db.WithContext(ctx).
			Preload("Roles").
			Preload("Parent").
			Preload("Children").
			Preload("Dependencies").
			Where("path LIKE ? AND id != ?", parentPath+"%", parentID).
			Order("level ASC, priority ASC, name ASC").
			Find(&permissionModels).Error
	} else {
		// Get direct children only
		err = r.db.WithContext(ctx).
			Preload("Roles").
			Preload("Parent").
			Preload("Children").
			Preload("Dependencies").
			Where("parent_id = ?", parentID).
			Order("priority ASC, name ASC").
			Find(&permissionModels).Error
	}

	if err != nil {
		return nil, errors.NewInternalError("failed to get child permissions")
	}

	// Convert to domain entity
	permissions := make([]*entity.Permission, len(permissionModels))
	for i, model := range permissionModels {
		permissions[i] = r.modelToDomain(&model)
	}

	return permissions, nil
}

// GetAncestors retrieves all ancestor permissions of a child permission
func (r *PermissionRepository) GetAncestors(ctx context.Context, childID uuid.UUID) ([]*entity.Permission, error) {
	var childPath string
	err := r.db.WithContext(ctx).
		Model(&models.Permission{}).
		Select("path").
		Where("id = ?", childID).
		Scan(&childPath).Error

	if err != nil {
		return nil, errors.NewInternalError("failed to get child permission path")
	}

	// Parse path to get ancestor IDs
	pathParts := strings.Split(strings.Trim(childPath, "/"), "/")
	if len(pathParts) <= 1 {
		return []*entity.Permission{}, nil // No ancestors
	}

	// Remove the child ID from path parts
	ancestorParts := pathParts[:len(pathParts)-1]
	ancestorIDs := make([]uuid.UUID, 0, len(ancestorParts))

	for _, part := range ancestorParts {
		if id, err := uuid.Parse(part); err == nil {
			ancestorIDs = append(ancestorIDs, id)
		}
	}

	if len(ancestorIDs) == 0 {
		return []*entity.Permission{}, nil
	}

	var models []models.Permission
	err = r.db.WithContext(ctx).
		Preload("Roles").
		Preload("Parent").
		Preload("Children").
		Preload("Dependencies").
		Where("id IN ?", ancestorIDs).
		Order("level ASC, priority ASC, name ASC").
		Find(&models).Error

	if err != nil {
		return nil, errors.NewInternalError("failed to get ancestor permissions")
	}

	// Convert to domain entity
	permissions := make([]*entity.Permission, len(models))
	for i, model := range models {
		permissions[i] = r.modelToDomain(&model)
	}

	return permissions, nil
}

// AddDependency adds a dependency between permissions
func (r *PermissionRepository) AddDependency(ctx context.Context, permissionID, dependsOnID uuid.UUID) error {
	// Check if dependency already exists
	var count int64
	err := r.db.WithContext(ctx).
		Table("permission_dependencies").
		Where("permission_id = ? AND depends_on_id = ?", permissionID, dependsOnID).
		Count(&count).Error

	if err != nil {
		return errors.NewInternalError("failed to check permission dependency")
	}

	if count > 0 {
		return errors.NewConflictError("permission dependency already exists")
	}

	// Check for circular dependencies
	if permissionID == dependsOnID {
		return errors.NewValidationError("permission cannot depend on itself")
	}

	// Create dependency with default type
	dependency := map[string]interface{}{
		"permission_id":   permissionID,
		"depends_on_id":   dependsOnID,
		"dependency_type": "requires",
		"is_active":       true,
		"created_at":      time.Now().UTC(),
		"updated_at":      time.Now().UTC(),
	}

	if err := r.db.WithContext(ctx).Table("permission_dependencies").Create(dependency).Error; err != nil {
		return errors.NewInternalError("failed to add permission dependency")
	}

	r.logger.Info("Permission dependency added successfully", logger.Fields{"permission_id": permissionID, "depends_on_id": dependsOnID})
	return nil
}

// RemoveDependency removes a dependency between permissions
func (r *PermissionRepository) RemoveDependency(ctx context.Context, permissionID, dependsOnID uuid.UUID) error {
	result := r.db.WithContext(ctx).
		Table("permission_dependencies").
		Where("permission_id = ? AND depends_on_id = ?", permissionID, dependsOnID).
		Updates(map[string]interface{}{
			"is_active":  false,
			"updated_at": time.Now().UTC(),
		})

	if result.Error != nil {
		return errors.NewInternalError("failed to remove permission dependency")
	}

	if result.RowsAffected == 0 {
		return errors.NewNotFoundError("permission dependency not found")
	}

	r.logger.Info("Permission dependency removed successfully", logger.Fields{"permission_id": permissionID, "depends_on_id": dependsOnID})
	return nil
}

// GetDependencies retrieves all dependencies for a permission
func (r *PermissionRepository) GetDependencies(ctx context.Context, permissionID uuid.UUID) ([]*entity.Permission, error) {
	var models []models.Permission

	err := r.db.WithContext(ctx).
		Table("permissions").
		Joins("JOIN permission_dependencies ON permissions.id = permission_dependencies.depends_on_id").
		Where("permission_dependencies.permission_id = ? AND permission_dependencies.is_active = ?", permissionID, true).
		Preload("Roles").
		Preload("Parent").
		Preload("Children").
		Order("permissions.priority ASC, permissions.name ASC").
		Find(&models).Error

	if err != nil {
		return nil, errors.NewInternalError("failed to get permission dependencies")
	}

	// Convert to domain entity
	permissions := make([]*entity.Permission, len(models))
	for i, model := range models {
		permissions[i] = r.modelToDomain(&model)
	}

	return permissions, nil
}

// GetDependents retrieves all permissions that depend on a given permission
func (r *PermissionRepository) GetDependents(ctx context.Context, permissionID uuid.UUID) ([]*entity.Permission, error) {
	var models []models.Permission

	err := r.db.WithContext(ctx).
		Table("permissions").
		Joins("JOIN permission_dependencies ON permissions.id = permission_dependencies.permission_id").
		Where("permission_dependencies.depends_on_id = ? AND permission_dependencies.is_active = ?", permissionID, true).
		Preload("Roles").
		Preload("Parent").
		Preload("Children").
		Order("permissions.priority ASC, permissions.name ASC").
		Find(&models).Error

	if err != nil {
		return nil, errors.NewInternalError("failed to get permission dependents")
	}

	// Convert to domain entity
	permissions := make([]*entity.Permission, len(models))
	for i, model := range models {
		permissions[i] = r.modelToDomain(&model)
	}

	return permissions, nil
}

// GetPermissionRoles retrieves all roles that have a permission
func (r *PermissionRepository) GetPermissionRoles(ctx context.Context, permissionID uuid.UUID, activeOnly bool) ([]*entity.Role, error) {
	var roleModels []models.Role

	query := r.db.WithContext(ctx).
		Table("roles").
		Joins("JOIN role_permissions ON roles.id = role_permissions.role_id").
		Where("role_permissions.permission_id = ?", permissionID)

	if activeOnly {
		query = query.Where("role_permissions.is_active = ? AND (role_permissions.expires_at IS NULL OR role_permissions.expires_at > ?)", true, time.Now())
	}

	err := query.
		Preload("Permissions").
		Preload("Users").
		Preload("Parent").
		Preload("Children").
		Find(&roleModels).Error

	if err != nil {
		return nil, errors.NewInternalError("failed to get permission roles")
	}

	// Convert to domain entity
	roles := make([]*entity.Role, len(roleModels))
	for i, model := range roleModels {
		roles[i] = r.roleModelToDomain(&model)
	}

	return roles, nil
}

// GetSystemPermissions retrieves all system permissions
func (r *PermissionRepository) GetSystemPermissions(ctx context.Context) ([]*entity.Permission, error) {
	var models []models.Permission

	err := r.db.WithContext(ctx).
		Preload("Roles").
		Preload("Parent").
		Preload("Children").
		Preload("Dependencies").
		Where("is_system = ?", true).
		Order("priority ASC, name ASC").
		Find(&models).Error

	if err != nil {
		return nil, errors.NewInternalError("failed to get system permissions")
	}

	// Convert to domain entity
	permissions := make([]*entity.Permission, len(models))
	for i, model := range models {
		permissions[i] = r.modelToDomain(&model)
	}

	return permissions, nil
}

// GetGrantablePermissions retrieves all grantable permissions
func (r *PermissionRepository) GetGrantablePermissions(ctx context.Context) ([]*entity.Permission, error) {
	var permissionModel []models.Permission

	err := r.db.WithContext(ctx).
		Preload("Roles").
		Preload("Parent").
		Preload("Children").
		Preload("Dependencies").
		Where("is_grantable = ? AND status = ?", true, string(models.PermissionStatusActive)).
		Order("priority ASC, name ASC").
		Find(&permissionModel).Error

	if err != nil {
		return nil, errors.NewInternalError("failed to get grantable permissions")
	}

	// Convert to domain entity
	permissions := make([]*entity.Permission, len(permissionModel))
	for i, model := range permissionModel {
		permissions[i] = r.modelToDomain(&model)
	}

	return permissions, nil
}

// GetPrivilegedPermissions retrieves all privileged permissions
func (r *PermissionRepository) GetPrivilegedPermissions(ctx context.Context) ([]*entity.Permission, error) {
	var models []models.Permission

	err := r.db.WithContext(ctx).
		Preload("Roles").
		Preload("Parent").
		Preload("Children").
		Preload("Dependencies").
		Where("is_privileged = ?", true).
		Order("priority ASC, name ASC").
		Find(&models).Error

	if err != nil {
		return nil, errors.NewInternalError("failed to get privileged permissions")
	}

	// Convert to domain entity
	permissions := make([]*entity.Permission, len(models))
	for i, model := range models {
		permissions[i] = r.modelToDomain(&model)
	}

	return permissions, nil
}

// GetDangerousPermissions retrieves all dangerous permissions
func (r *PermissionRepository) GetDangerousPermissions(ctx context.Context) ([]*entity.Permission, error) {
	var models []models.Permission

	err := r.db.WithContext(ctx).
		Preload("Roles").
		Preload("Parent").
		Preload("Children").
		Preload("Dependencies").
		Where("is_dangerous = ?", true).
		Order("priority ASC, name ASC").
		Find(&models).Error

	if err != nil {
		return nil, errors.NewInternalError("failed to get dangerous permissions")
	}

	// Convert to domain entity
	permissions := make([]*entity.Permission, len(models))
	for i, model := range models {
		permissions[i] = r.modelToDomain(&model)
	}

	return permissions, nil
}

// domainToModel converts domain entity to database model
func (r *PermissionRepository) domainToModel(permission *entity.Permission) *models.Permission {
	// Convert metadata attributes to JSONMap
	metadata := make(models.JSONMap)
	for k, v := range permission.Metadata.Attributes {
		metadata[k] = v
	}

	model := &models.Permission{
		Name:           permission.Name,
		DisplayName:    permission.DisplayName,
		Description:    &permission.Description,
		PermissionType: models.PermissionType(permission.Type),
		Scope:          models.PermissionScope(permission.Scope),
		Status:         models.PermissionStatus(permission.Status),
		IsSystem:       permission.IsSystem,
		Resource:       string(permission.Resource),
		Action:         string(permission.Action),
		ValidFrom:      permission.ValidFrom,
		ValidTo:        permission.ValidUntil,
		Metadata:       metadata,
	}

	// Set base model fields
	model.ID = permission.ID
	model.CreatedAt = permission.CreatedAt
	model.UpdatedAt = permission.UpdatedAt
	model.DeletedAt = permission.DeletedAt
	model.Version = permission.Version

	// Set audit fields
	if permission.CreatedBy != nil {
		model.CreatedBy = *permission.CreatedBy
	}
	if permission.UpdatedBy != nil {
		model.UpdatedBy = permission.UpdatedBy
	}
	if permission.DeletedBy != nil {
		model.DeletedBy = permission.DeletedBy
	}

	// Set parent ID if parent exists
	if permission.Parent != nil {
		model.ParentID = &permission.Parent.ID
	}

	return model
}

// modelToDomain converts database model to domain entity
func (r *PermissionRepository) modelToDomain(model *models.Permission) *entity.Permission {
	description := ""
	if model.Description != nil {
		description = *model.Description
	}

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
		Description: description,
		Type:        entity.PermissionType(model.PermissionType),
		Scope:       entity.PermissionScope(model.Scope),
		Status:      entity.PermissionStatus(model.Status),
		Action:      entity.PermissionAction(model.Action),
		Resource:    entity.PermissionResource(model.Resource),
		IsSystem:    model.IsSystem,
		ValidFrom:   model.ValidFrom,
		ValidUntil:  model.ValidTo,
		Metadata: entity.PermissionMetadata{
			Attributes: make(map[string]string),
		},
	}

	// Convert metadata attributes if present
	if model.Metadata != nil {
		attributes := make(map[string]string)
		for k, v := range model.Metadata {
			if str, ok := v.(string); ok {
				attributes[k] = str
			}
		}
		permission.Metadata.Attributes = attributes
	}

	// Convert parent if loaded
	if model.Parent != nil {
		permission.Parent = r.modelToDomain(model.Parent)
	}

	// Convert children if loaded
	if len(model.Children) > 0 {
		permission.Children = make([]entity.Permission, len(model.Children))
		for i, child := range model.Children {
			childPermission := r.modelToDomain(&child)
			permission.Children[i] = *childPermission
		}
	}

	// Convert roles if loaded
	if len(model.Roles) > 0 {
		permission.Roles = make([]entity.Role, len(model.Roles))
		for i, role := range model.Roles {
			roleEntity := r.roleModelToDomain(&role)
			permission.Roles[i] = *roleEntity
		}
	}

	return permission
}

// Activate activates a permission by ID
func (r *PermissionRepository) Activate(ctx context.Context, id uuid.UUID) error {
	return r.UpdateStatus(ctx, id, entity.PermissionStatusActive)
}

// UpdateStatus updates the status of a permission
func (r *PermissionRepository) UpdateStatus(ctx context.Context, id uuid.UUID, status entity.PermissionStatus) error {
	result := r.db.WithContext(ctx).
		Model(&models.Permission{}).
		Where("id = ?", id).
		Updates(map[string]interface{}{
			"status":     models.PermissionStatus(status),
			"updated_at": time.Now().UTC(),
			"version":    gorm.Expr("version + 1"),
		})

	if result.Error != nil {
		return errors.NewInternalError("failed to update permission status")
	}

	if result.RowsAffected == 0 {
		return errors.NewNotFoundError("permission not found")
	}

	r.logger.Info("Permission status updated successfully", logger.Fields{"permission_id": id, "status": status})
	return nil
}

// BulkStatusUpdate updates the status of multiple permissions
func (r *PermissionRepository) BulkStatusUpdate(ctx context.Context, permissionIDs []uuid.UUID, status entity.PermissionStatus) (*repository.PermissionBulkOperation, error) {
	if len(permissionIDs) == 0 {
		return &repository.PermissionBulkOperation{
			SuccessCount: 0,
			FailureCount: 0,
			ProcessedIDs: []uuid.UUID{},
		}, nil
	}

	var errors []repository.BulkError
	var processedIDs []uuid.UUID
	successCount := 0
	failureCount := 0

	for _, id := range permissionIDs {
		err := r.UpdateStatus(ctx, id, status)
		if err != nil {
			failureCount++
			errors = append(errors, repository.BulkError{
				ID:    id,
				Error: err.Error(),
			})
		} else {
			successCount++
			processedIDs = append(processedIDs, id)
		}
	}

	r.logger.Info("Bulk permission status update completed", logger.Fields{
		"total_count":   len(permissionIDs),
		"success_count": successCount,
		"failure_count": failureCount,
		"status":        status,
	})

	return &repository.PermissionBulkOperation{
		SuccessCount: successCount,
		FailureCount: failureCount,
		Errors:       errors,
		ProcessedIDs: processedIDs,
	}, nil
}

// AddConflict adds a conflict relationship between two permissions
func (r *PermissionRepository) AddConflict(ctx context.Context, permissionID, conflictID uuid.UUID) error {
	// This is a placeholder implementation - you may need to create a conflicts table
	// For now, we'll return nil to satisfy the interface
	return nil
}

// RemoveConflict removes a conflict relationship between two permissions
func (r *PermissionRepository) RemoveConflict(ctx context.Context, permissionID, conflictID uuid.UUID) error {
	// This is a placeholder implementation - you may need to create a conflicts table
	// For now, we'll return nil to satisfy the interface
	return nil
}

// CheckConflict checks if two permissions conflict with each other
func (r *PermissionRepository) CheckConflict(ctx context.Context, permissionID, otherID uuid.UUID) (bool, error) {
	// This is a placeholder implementation - you may need to create a conflicts table
	// For now, we'll return false to satisfy the interface
	return false, nil
}

// CheckImplication checks if one permission implies another
func (r *PermissionRepository) CheckImplication(ctx context.Context, permissionID, otherID uuid.UUID) (bool, error) {
	// Get both permissions
	permission, err := r.GetByID(ctx, permissionID)
	if err != nil {
		return false, fmt.Errorf("failed to get permission: %w", err)
	}

	otherPermission, err := r.GetByID(ctx, otherID)
	if err != nil {
		return false, fmt.Errorf("failed to get other permission: %w", err)
	}

	// Use domain logic to check implication
	return permission.Implies(otherPermission), nil
}

// AddTag adds a tag to a permission
func (r *PermissionRepository) AddTag(ctx context.Context, permissionID uuid.UUID, tag string) error {
	// Get the permission first
	var model models.Permission
	err := r.db.WithContext(ctx).First(&model, "id = ?", permissionID).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.NewNotFoundError("permission not found")
		}
		return errors.NewInternalError("failed to get permission")
	}

	// Convert to domain entity to use AddTag method
	permission := r.modelToDomain(&model)
	permission.AddTag(tag)

	// Convert back to model and update
	updatedModel := r.domainToModel(permission)
	err = r.db.WithContext(ctx).Save(updatedModel).Error
	if err != nil {
		return errors.NewInternalError("failed to add tag to permission")
	}

	r.logger.Info("Tag added to permission successfully", logger.Fields{"permission_id": permissionID, "tag": tag})
	return nil
}

// RemoveTag removes a tag from a permission
func (r *PermissionRepository) RemoveTag(ctx context.Context, permissionID uuid.UUID, tag string) error {
	// Get the permission first
	var model models.Permission
	err := r.db.WithContext(ctx).First(&model, "id = ?", permissionID).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.NewNotFoundError("permission not found")
		}
		return errors.NewInternalError("failed to get permission")
	}

	// Convert to domain entity to use RemoveTag method
	permission := r.modelToDomain(&model)
	permission.RemoveTag(tag)

	// Convert back to model and update
	updatedModel := r.domainToModel(permission)
	err = r.db.WithContext(ctx).Save(updatedModel).Error
	if err != nil {
		return errors.NewInternalError("failed to remove tag from permission")
	}

	r.logger.Info("Tag removed from permission successfully", logger.Fields{"permission_id": permissionID, "tag": tag})
	return nil
}

// SetAttribute sets an attribute for a permission
func (r *PermissionRepository) SetAttribute(ctx context.Context, permissionID uuid.UUID, key, value string) error {
	// Get the permission first
	var model models.Permission
	err := r.db.WithContext(ctx).First(&model, "id = ?", permissionID).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.NewNotFoundError("permission not found")
		}
		return errors.NewInternalError("failed to get permission")
	}

	// Convert to domain entity to use SetAttribute method
	permission := r.modelToDomain(&model)
	permission.SetAttribute(key, value)

	// Convert back to model and update
	updatedModel := r.domainToModel(permission)
	err = r.db.WithContext(ctx).Save(updatedModel).Error
	if err != nil {
		return errors.NewInternalError("failed to set attribute for permission")
	}

	r.logger.Info("Attribute set for permission successfully", logger.Fields{"permission_id": permissionID, "key": key, "value": value})
	return nil
}

// GetAttribute gets an attribute for a permission
func (r *PermissionRepository) GetAttribute(ctx context.Context, permissionID uuid.UUID, key string) (string, error) {
	// Get the permission first
	var model models.Permission
	err := r.db.WithContext(ctx).First(&model, "id = ?", permissionID).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return "", errors.NewNotFoundError("permission not found")
		}
		return "", errors.NewInternalError("failed to get permission")
	}

	// Convert to domain entity to use GetAttribute method
	permission := r.modelToDomain(&model)
	value, exists := permission.GetAttribute(key)
	if !exists {
		return "", errors.NewNotFoundError("attribute not found")
	}

	return value, nil
}

// RemoveAttribute removes an attribute from a permission
func (r *PermissionRepository) RemoveAttribute(ctx context.Context, permissionID uuid.UUID, key string) error {
	// Get the permission first
	var model models.Permission
	err := r.db.WithContext(ctx).First(&model, "id = ?", permissionID).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.NewNotFoundError("permission not found")
		}
		return errors.NewInternalError("failed to get permission")
	}

	// Convert to domain entity to use RemoveAttribute method
	permission := r.modelToDomain(&model)
	permission.RemoveAttribute(key)

	// Convert back to model and update
	updatedModel := r.domainToModel(permission)
	err = r.db.WithContext(ctx).Save(updatedModel).Error
	if err != nil {
		return errors.NewInternalError("failed to remove attribute from permission")
	}

	r.logger.Info("Attribute removed from permission successfully", logger.Fields{"permission_id": permissionID, "key": key})
	return nil
}

// Archive archives a permission by ID
func (r *PermissionRepository) Archive(ctx context.Context, id uuid.UUID) error {
	return r.UpdateStatus(ctx, id, entity.PermissionStatusArchived)
}

// AssignToRole assigns a permission to a role
func (r *PermissionRepository) AssignToRole(ctx context.Context, permissionID, roleID uuid.UUID) error {
	// Check if permission exists
	var permission models.Permission
	if err := r.db.WithContext(ctx).First(&permission, permissionID).Error; err != nil {
		return fmt.Errorf("permission not found: %w", err)
	}

	// Check if role exists
	var role models.Role
	if err := r.db.WithContext(ctx).First(&role, roleID).Error; err != nil {
		return fmt.Errorf("role not found: %w", err)
	}

	// Associate permission with role
	if err := r.db.WithContext(ctx).Model(&role).Association("Permissions").Append(&permission); err != nil {
		return fmt.Errorf("failed to assign permission to role: %w", err)
	}

	return nil
}

// UnassignFromRole removes a permission from a role
func (r *PermissionRepository) UnassignFromRole(ctx context.Context, permissionID, roleID uuid.UUID) error {
	// Check if permission exists
	var permission models.Permission
	if err := r.db.WithContext(ctx).First(&permission, permissionID).Error; err != nil {
		return fmt.Errorf("permission not found: %w", err)
	}

	// Check if role exists
	var role models.Role
	if err := r.db.WithContext(ctx).First(&role, roleID).Error; err != nil {
		return fmt.Errorf("role not found: %w", err)
	}

	// Remove association
	if err := r.db.WithContext(ctx).Model(&role).Association("Permissions").Delete(&permission); err != nil {
		return fmt.Errorf("failed to unassign permission from role: %w", err)
	}

	return nil
}

// AssignToRoles assigns a permission to multiple roles
func (r *PermissionRepository) AssignToRoles(ctx context.Context, permissionID uuid.UUID, roleIDs []uuid.UUID) error {
	// Check if permission exists
	var permission models.Permission
	if err := r.db.WithContext(ctx).First(&permission, permissionID).Error; err != nil {
		return fmt.Errorf("permission not found: %w", err)
	}

	// Assign to each role
	for _, roleID := range roleIDs {
		if err := r.AssignToRole(ctx, permissionID, roleID); err != nil {
			return fmt.Errorf("failed to assign permission to role %s: %w", roleID, err)
		}
	}

	return nil
}

// UnassignFromRoles removes a permission from multiple roles
func (r *PermissionRepository) UnassignFromRoles(ctx context.Context, permissionID uuid.UUID, roleIDs []uuid.UUID) error {
	// Check if permission exists
	var permission models.Permission
	if err := r.db.WithContext(ctx).First(&permission, permissionID).Error; err != nil {
		return fmt.Errorf("permission not found: %w", err)
	}

	// Unassign from each role
	for _, roleID := range roleIDs {
		if err := r.UnassignFromRole(ctx, permissionID, roleID); err != nil {
			return fmt.Errorf("failed to unassign permission from role %s: %w", roleID, err)
		}
	}

	return nil
}

// AssignToUser assigns a permission to a user
func (r *PermissionRepository) AssignToUser(ctx context.Context, permissionID, userID uuid.UUID) error {
	// Check if permission exists
	var permission models.Permission
	if err := r.db.WithContext(ctx).First(&permission, permissionID).Error; err != nil {
		return fmt.Errorf("permission not found: %w", err)
	}

	// Check if user exists
	var user models.User
	if err := r.db.WithContext(ctx).First(&user, userID).Error; err != nil {
		return fmt.Errorf("user not found: %w", err)
	}

	// Create permission grant
	grant := &models.PermissionGrant{
		UserID:       userID,
		PermissionID: permissionID,
		GrantedAt:    time.Now(),
		IsActive:     true,
		Source:       "manual",
		GrantType:    "direct",
	}

	if err := r.db.WithContext(ctx).Create(grant).Error; err != nil {
		return fmt.Errorf("failed to assign permission to user: %w", err)
	}

	return nil
}

// UnassignFromUser removes a permission from a user
func (r *PermissionRepository) UnassignFromUser(ctx context.Context, permissionID, userID uuid.UUID) error {
	// Soft delete the permission grant
	result := r.db.WithContext(ctx).Where("permission_id = ? AND user_id = ? AND is_active = ?", permissionID, userID, true).Delete(&models.PermissionGrant{})
	if result.Error != nil {
		return fmt.Errorf("failed to unassign permission from user: %w", result.Error)
	}

	if result.RowsAffected == 0 {
		return fmt.Errorf("permission not assigned to user")
	}

	return nil
}

// AssignToUsers assigns a permission to multiple users
func (r *PermissionRepository) AssignToUsers(ctx context.Context, permissionID uuid.UUID, userIDs []uuid.UUID) error {
	// Check if permission exists
	var permission models.Permission
	if err := r.db.WithContext(ctx).First(&permission, permissionID).Error; err != nil {
		return fmt.Errorf("permission not found: %w", err)
	}

	// Assign to each user
	for _, userID := range userIDs {
		if err := r.AssignToUser(ctx, permissionID, userID); err != nil {
			return fmt.Errorf("failed to assign permission to user %s: %w", userID, err)
		}
	}

	return nil
}

// UnassignFromUsers removes a permission from multiple users
func (r *PermissionRepository) UnassignFromUsers(ctx context.Context, permissionID uuid.UUID, userIDs []uuid.UUID) error {
	// Check if permission exists
	var permission models.Permission
	if err := r.db.WithContext(ctx).First(&permission, permissionID).Error; err != nil {
		return fmt.Errorf("permission not found: %w", err)
	}

	// Unassign from each user
	for _, userID := range userIDs {
		if err := r.UnassignFromUser(ctx, permissionID, userID); err != nil {
			return fmt.Errorf("failed to unassign permission from user %s: %w", userID, err)
		}
	}

	return nil
}

// GetActivePermissions retrieves all active permissions
func (r *PermissionRepository) GetActivePermissions(ctx context.Context, pagination *valueobject.Pagination) ([]*entity.Permission, error) {
	var permissionModels []models.Permission

	query := r.db.WithContext(ctx).Where("status = ?", string(models.PermissionStatusActive))

	// Apply pagination if provided
	if pagination != nil {
		if pagination.Limit > 0 {
			query = query.Limit(pagination.Limit)
		}
		if pagination.Offset > 0 {
			query = query.Offset(pagination.Offset)
		}
		if len(pagination.Sort) > 0 {
			for _, sort := range pagination.Sort {
				if sort.Field != "" {
					direction := "ASC"
					if sort.Direction == "desc" {
						direction = "DESC"
					}
					query = query.Order(sort.Field + " " + direction)
				}
			}
		}
	}

	if err := query.Find(&permissionModels).Error; err != nil {
		return nil, fmt.Errorf("failed to get active permissions: %w", err)
	}

	// Convert to domain entities
	result := make([]*entity.Permission, len(permissionModels))
	for i, model := range permissionModels {
		result[i] = r.modelToDomain(&model)
	}

	return result, nil
}

// roleModelToDomain converts role model to domain entity
func (r *PermissionRepository) roleModelToDomain(model *models.Role) *entity.Role {
	description := ""
	if model.Description != nil {
		description = *model.Description
	}

	return &entity.Role{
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
		Description: description,
		Type:        entity.RoleType(model.RoleType),
		Status:      entity.RoleStatus(model.Status),
		Scope:       entity.RoleScope("global"), // Default scope
		Metadata: entity.RoleMetadata{
			Attributes: make(map[string]string),
			Tags:       make([]string, 0),
		},
	}
}

// GetConflicts retrieves all permissions that conflict with a given permission
func (r *PermissionRepository) GetConflicts(ctx context.Context, permissionID uuid.UUID) ([]*entity.Permission, error) {
	// This is a placeholder implementation - you may need to create a conflicts table
	// For now, we'll return an empty slice to satisfy the interface
	return []*entity.Permission{}, nil
}

// GetPermissionsByType retrieves permissions by type
func (r *PermissionRepository) GetPermissionsByType(ctx context.Context, permissionType entity.PermissionType) ([]*entity.Permission, error) {
	var models []models.Permission

	err := r.db.WithContext(ctx).
		Preload("Roles").
		Preload("Parent").
		Preload("Children").
		Preload("Dependencies").
		Where("permission_type = ?", string(permissionType)).
		Order("priority ASC, name ASC").
		Find(&models).Error

	if err != nil {
		return nil, errors.NewInternalError("failed to get permissions by type")
	}

	// Convert to domain entity
	permissions := make([]*entity.Permission, len(models))
	for i, model := range models {
		permissions[i] = r.modelToDomain(&model)
	}

	return permissions, nil
}

// GetPermissionsByScope retrieves permissions by scope
func (r *PermissionRepository) GetPermissionsByScope(ctx context.Context, scope entity.PermissionScope) ([]*entity.Permission, error) {
	var models []models.Permission

	err := r.db.WithContext(ctx).
		Preload("Roles").
		Preload("Parent").
		Preload("Children").
		Preload("Dependencies").
		Where("scope = ?", string(scope)).
		Order("priority ASC, name ASC").
		Find(&models).Error

	if err != nil {
		return nil, errors.NewInternalError("failed to get permissions by scope")
	}

	// Convert to domain entity
	permissions := make([]*entity.Permission, len(models))
	for i, model := range models {
		permissions[i] = r.modelToDomain(&model)
	}

	return permissions, nil
}

// CheckUserPermission checks if a user has a specific permission by action and resource
func (r *PermissionRepository) CheckUserPermission(ctx context.Context, userID uuid.UUID, action entity.PermissionAction, resource entity.PermissionResource) (bool, error) {
	// Check direct permissions
	var directCount int64
	err := r.db.WithContext(ctx).
		Table("permissions").
		Joins("JOIN permission_grants ON permissions.id = permission_grants.permission_id").
		Where("permission_grants.user_id = ? AND permission_grants.is_active = ?", userID, true).
		Where("(permission_grants.expires_at IS NULL OR permission_grants.expires_at > ?)", time.Now()).
		Where("permissions.action = ? AND permissions.resource = ?", string(action), string(resource)).
		Where("permissions.status = ?", models.PermissionStatusActive).
		Count(&directCount).Error

	if err != nil {
		return false, fmt.Errorf("failed to check direct user permissions: %w", err)
	}

	if directCount > 0 {
		return true, nil
	}

	// Check permissions through roles
	var roleCount int64
	err = r.db.WithContext(ctx).
		Table("permissions").
		Joins("JOIN role_permissions ON permissions.id = role_permissions.permission_id").
		Joins("JOIN user_roles ON role_permissions.role_id = user_roles.role_id").
		Where("user_roles.user_id = ? AND user_roles.is_active = ?", userID, true).
		Where("(user_roles.expires_at IS NULL OR user_roles.expires_at > ?)", time.Now()).
		Where("permissions.action = ? AND permissions.resource = ?", string(action), string(resource)).
		Where("permissions.status = ?", models.PermissionStatusActive).
		Count(&roleCount).Error

	if err != nil {
		return false, fmt.Errorf("failed to check role-based user permissions: %w", err)
	}

	return roleCount > 0, nil
}

// CheckUserPermissionByName checks if a user has a specific permission by name
func (r *PermissionRepository) CheckUserPermissionByName(ctx context.Context, userID uuid.UUID, permissionName string) (bool, error) {
	// Check direct permissions
	var directCount int64
	err := r.db.WithContext(ctx).
		Table("permissions").
		Joins("JOIN permission_grants ON permissions.id = permission_grants.permission_id").
		Where("permission_grants.user_id = ? AND permission_grants.is_active = ?", userID, true).
		Where("(permission_grants.expires_at IS NULL OR permission_grants.expires_at > ?)", time.Now()).
		Where("permissions.name = ?", permissionName).
		Where("permissions.status = ?", models.PermissionStatusActive).
		Count(&directCount).Error

	if err != nil {
		return false, fmt.Errorf("failed to check direct user permissions by name: %w", err)
	}

	if directCount > 0 {
		return true, nil
	}

	// Check permissions through roles
	var roleCount int64
	err = r.db.WithContext(ctx).
		Table("permissions").
		Joins("JOIN role_permissions ON permissions.id = role_permissions.permission_id").
		Joins("JOIN user_roles ON role_permissions.role_id = user_roles.role_id").
		Where("user_roles.user_id = ? AND user_roles.is_active = ?", userID, true).
		Where("(user_roles.expires_at IS NULL OR user_roles.expires_at > ?)", time.Now()).
		Where("permissions.name = ?", permissionName).
		Where("permissions.status = ?", models.PermissionStatusActive).
		Count(&roleCount).Error

	if err != nil {
		return false, fmt.Errorf("failed to check role-based user permissions by name: %w", err)
	}

	return roleCount > 0, nil
}

// CleanupExpiredPermissions removes expired permissions and permission grants
func (r *PermissionRepository) CleanupExpiredPermissions(ctx context.Context) (int64, error) {
	now := time.Now().UTC()
	totalCleaned := int64(0)

	// Clean up expired permission grants
	grantResult := r.db.WithContext(ctx).
		Model(&models.PermissionGrant{}).
		Where("expires_at IS NOT NULL AND expires_at < ?", now).
		Updates(map[string]interface{}{
			"is_active":  false,
			"revoked_at": now,
			"updated_at": now,
		})

	if grantResult.Error != nil {
		r.logger.Error("Failed to cleanup expired permission grants", logger.Fields{"error": grantResult.Error.Error()})
		return 0, errors.NewInternalError("failed to cleanup expired permission grants")
	}

	totalCleaned += grantResult.RowsAffected

	// Clean up expired role permissions
	rolePermResult := r.db.WithContext(ctx).
		Table("role_permissions").
		Where("expires_at IS NOT NULL AND expires_at < ?", now).
		Updates(map[string]interface{}{
			"is_active":  false,
			"updated_at": now,
		})

	if rolePermResult.Error != nil {
		r.logger.Error("Failed to cleanup expired role permissions", logger.Fields{"error": rolePermResult.Error.Error()})
		return totalCleaned, errors.NewInternalError("failed to cleanup expired role permissions")
	}

	totalCleaned += rolePermResult.RowsAffected

	// Clean up permissions with expired validity periods
	permResult := r.db.WithContext(ctx).
		Model(&models.Permission{}).
		Where("valid_to IS NOT NULL AND valid_to < ?", now).
		Where("status != ?", models.PermissionStatusInactive).
		Updates(map[string]interface{}{
			"status":     models.PermissionStatusInactive,
			"updated_at": now,
		})

	if permResult.Error != nil {
		r.logger.Error("Failed to cleanup expired permissions", logger.Fields{"error": permResult.Error.Error()})
		return totalCleaned, errors.NewInternalError("failed to cleanup expired permissions")
	}

	totalCleaned += permResult.RowsAffected

	r.logger.Info("Expired permissions cleaned up successfully", logger.Fields{
		"permission_grants": grantResult.RowsAffected,
		"role_permissions":  rolePermResult.RowsAffected,
		"permissions":       permResult.RowsAffected,
		"total_cleaned":     totalCleaned,
	})

	return totalCleaned, nil
}

// CleanupOrphanedPermissions removes permissions that have no valid references
func (r *PermissionRepository) CleanupOrphanedPermissions(ctx context.Context) (int64, error) {
	totalCleaned := int64(0)

	// Find permissions that have no active grants and no role assignments
	var orphanedPermissions []uuid.UUID
	err := r.db.WithContext(ctx).
		Table("permissions").
		Select("permissions.id").
		Where("permissions.status = ? AND permissions.is_system = ?", models.PermissionStatusInactive, false).
		Where("NOT EXISTS (SELECT 1 FROM permission_grants WHERE permission_id = permissions.id AND is_active = ?)", true).
		Where("NOT EXISTS (SELECT 1 FROM role_permissions WHERE permission_id = permissions.id AND is_active = ?)", true).
		Where("NOT EXISTS (SELECT 1 FROM permissions children WHERE children.parent_id = permissions.id)").
		Pluck("permissions.id", &orphanedPermissions).Error

	if err != nil {
		r.logger.Error("Failed to find orphaned permissions", logger.Fields{"error": err.Error()})
		return 0, errors.NewInternalError("failed to find orphaned permissions")
	}

	if len(orphanedPermissions) == 0 {
		r.logger.Debug("No orphaned permissions found")
		return 0, nil
	}

	// Clean up permission dependencies for orphaned permissions
	depResult := r.db.WithContext(ctx).
		Table("permission_dependencies").
		Where("permission_id IN ? OR depends_on_id IN ?", orphanedPermissions, orphanedPermissions).
		Delete(&models.PermissionDependency{})

	if depResult.Error != nil {
		r.logger.Error("Failed to cleanup orphaned permission dependencies", logger.Fields{"error": depResult.Error.Error()})
		return 0, errors.NewInternalError("failed to cleanup orphaned permission dependencies")
	}

	// Delete the orphaned permissions
	permResult := r.db.WithContext(ctx).
		Where("id IN ?", orphanedPermissions).
		Delete(&models.Permission{})

	if permResult.Error != nil {
		r.logger.Error("Failed to delete orphaned permissions", logger.Fields{"error": permResult.Error.Error()})
		return 0, errors.NewInternalError("failed to delete orphaned permissions")
	}

	totalCleaned = permResult.RowsAffected

	r.logger.Info("Orphaned permissions cleaned up successfully", logger.Fields{
		"dependencies_cleaned": depResult.RowsAffected,
		"permissions_deleted":  permResult.RowsAffected,
		"total_cleaned":        totalCleaned,
	})

	return totalCleaned, nil
}

// CleanupSoftDeletedPermissions permanently deletes soft-deleted permissions older than the specified time
func (r *PermissionRepository) CleanupSoftDeletedPermissions(ctx context.Context, olderThan time.Time) (int64, error) {
	// First, clean up related data for permissions that will be permanently deleted
	var permissionIDs []uuid.UUID
	err := r.db.WithContext(ctx).
		Model(&models.Permission{}).
		Unscoped().
		Where("deleted_at IS NOT NULL AND deleted_at < ?", olderThan).
		Pluck("id", &permissionIDs).Error

	if err != nil {
		r.logger.Error("Failed to find soft-deleted permissions", logger.Fields{"error": err.Error(), "older_than": olderThan})
		return 0, errors.NewInternalError("failed to find soft-deleted permissions")
	}

	if len(permissionIDs) == 0 {
		r.logger.Debug("No soft-deleted permissions found for cleanup", logger.Fields{"older_than": olderThan})
		return 0, nil
	}

	// Clean up permission grants
	grantResult := r.db.WithContext(ctx).
		Unscoped().
		Where("permission_id IN ?", permissionIDs).
		Delete(&models.PermissionGrant{})

	if grantResult.Error != nil {
		r.logger.Error("Failed to cleanup permission grants for soft-deleted permissions", logger.Fields{"error": grantResult.Error.Error()})
		return 0, errors.NewInternalError("failed to cleanup permission grants")
	}

	// Clean up role permissions
	rolePermResult := r.db.WithContext(ctx).
		Exec("DELETE FROM role_permissions WHERE permission_id = ANY(?)", pq.Array(permissionIDs))

	if rolePermResult.Error != nil {
		r.logger.Error("Failed to cleanup role permissions for soft-deleted permissions", logger.Fields{"error": rolePermResult.Error.Error()})
		return 0, errors.NewInternalError("failed to cleanup role permissions")
	}

	// Clean up permission dependencies
	depResult := r.db.WithContext(ctx).
		Table("permission_dependencies").
		Where("permission_id IN ? OR depends_on_id IN ?", permissionIDs, permissionIDs).
		Delete(&models.PermissionDependency{})

	if depResult.Error != nil {
		r.logger.Error("Failed to cleanup permission dependencies for soft-deleted permissions", logger.Fields{"error": depResult.Error.Error()})
		return 0, errors.NewInternalError("failed to cleanup permission dependencies")
	}

	// Finally, permanently delete the permissions
	permResult := r.db.WithContext(ctx).
		Unscoped().
		Where("deleted_at IS NOT NULL AND deleted_at < ?", olderThan).
		Delete(&models.Permission{})

	if permResult.Error != nil {
		r.logger.Error("Failed to permanently delete soft-deleted permissions", logger.Fields{"error": permResult.Error.Error(), "older_than": olderThan})
		return 0, errors.NewInternalError("failed to permanently delete soft-deleted permissions")
	}

	r.logger.Info("Soft-deleted permissions cleaned up successfully", logger.Fields{
		"permissions_deleted":  permResult.RowsAffected,
		"grants_cleaned":       grantResult.RowsAffected,
		"role_perms_cleaned":   rolePermResult.RowsAffected,
		"dependencies_cleaned": depResult.RowsAffected,
		"older_than":           olderThan,
	})

	return permResult.RowsAffected, nil
}

// ClearCache clears permission-related cache entries
func (r *PermissionRepository) ClearCache(ctx context.Context) error {
	// TODO: Implement cache clearing logic when cache is added
	// For now, this is a no-op since there's no cache implementation
	r.logger.Info("Permission cache cleared")
	return nil
}

// ClearPermissionCache clears cache for a specific permission
func (r *PermissionRepository) ClearPermissionCache(ctx context.Context, permissionID uuid.UUID) error {
	// TODO: Implement permission-specific cache clearing logic when cache is added
	// For now, this is a no-op since there's no cache implementation
	r.logger.Info("Permission cache cleared for specific permission", logger.Fields{"permission_id": permissionID})
	return nil
}

// ClearValidityPeriod removes the validity period constraints from a permission
func (r *PermissionRepository) ClearValidityPeriod(ctx context.Context, permissionID uuid.UUID) error {
	result := r.db.WithContext(ctx).
		Model(&models.Permission{}).
		Where("id = ?", permissionID).
		Updates(map[string]interface{}{
			"valid_from": nil,
			"valid_to":   nil,
			"updated_at": time.Now().UTC(),
		})

	if result.Error != nil {
		r.logger.Error("Failed to clear validity period", logger.Fields{"error": result.Error.Error(), "permission_id": permissionID})
		return errors.NewInternalError("failed to clear validity period")
	}

	if result.RowsAffected == 0 {
		r.logger.Warn("No permission found to clear validity period", logger.Fields{"permission_id": permissionID})
		return errors.NewNotFoundError("permission not found")
	}

	r.logger.Info("Permission validity period cleared successfully", logger.Fields{"permission_id": permissionID})
	return nil
}

// Count returns the total number of permissions
func (r *PermissionRepository) Count(ctx context.Context) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).
		Model(&models.Permission{}).
		Count(&count).Error

	if err != nil {
		return 0, errors.NewInternalError("failed to count permissions")
	}

	return count, nil
}

// CountByCriteria returns the count of permissions matching the given criteria
func (r *PermissionRepository) CountByCriteria(ctx context.Context, criteria repository.PermissionSearchCriteria) (int64, error) {
	query := r.db.WithContext(ctx).Model(&models.Permission{})

	// Apply search criteria filters
	if criteria.Name != nil {
		query = query.Where("name ILIKE ?", "%"+*criteria.Name+"%")
	}

	if criteria.Status != nil {
		query = query.Where("status = ?", string(*criteria.Status))
	}

	if len(criteria.IDs) > 0 {
		query = query.Where("id IN ?", criteria.IDs)
	}

	// Handle general search term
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
		return 0, errors.NewInternalError("failed to count permissions by criteria")
	}

	return count, nil
}

// GetUserPermissions retrieves permissions for a user
func (r *PermissionRepository) GetUserPermissions(ctx context.Context, userID uuid.UUID) ([]*entity.Permission, error) {
	var models []models.Permission

	err := r.db.WithContext(ctx).
		Table("permissions").
		Joins("JOIN permission_grants ON permissions.id = permission_grants.permission_id").
		Where("permission_grants.user_id = ? AND permission_grants.is_active = ?", userID, true).
		Where("permissions.status = ?", string(entity.PermissionStatusActive)).
		Preload("Roles").
		Preload("Parent").
		Preload("Children").
		Order("permissions.priority ASC, permissions.name ASC").
		Find(&models).Error

	if err != nil {
		return nil, errors.NewInternalError("failed to get user permissions")
	}

	// Convert to domain entity
	permissions := make([]*entity.Permission, len(models))
	for i, model := range models {
		permissions[i] = r.modelToDomain(&model)
	}

	return permissions, nil
}
