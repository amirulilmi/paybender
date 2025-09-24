package repository

import (
	"context"

	"github.com/google/uuid"

	"github.com/golang-devlab-boilerplate/internal/domain/entity"
	"github.com/golang-devlab-boilerplate/internal/domain/valueobject"
)

// PermissionSearchCriteria represents search criteria for permissions
type PermissionSearchCriteria struct {
	Name       *string                  `json:"name,omitempty"`
	Status     *entity.PermissionStatus `json:"status,omitempty"`
	SearchTerm string                   `json:"search_term,omitempty"`
	IDs        []uuid.UUID              `json:"ids,omitempty"`
}

// PermissionUpdateFields represents fields that can be updated
type PermissionUpdateFields struct {
	Name        *string                  `json:"name,omitempty"`
	DisplayName *string                  `json:"display_name,omitempty"`
	Description *string                  `json:"description,omitempty"`
	Status      *entity.PermissionStatus `json:"status,omitempty"`
	UpdatedBy   *uuid.UUID               `json:"updated_by,omitempty"`
}

// PermissionBulkOperation represents bulk operation result
type PermissionBulkOperation struct {
	SuccessCount int         `json:"success_count"`
	FailureCount int         `json:"failure_count"`
	Errors       []BulkError `json:"errors,omitempty"`
	ProcessedIDs []uuid.UUID `json:"processed_ids"`
}

// PermissionRepository defines the contract for permission data access
type PermissionRepository interface {
	// Basic CRUD Operations
	Create(ctx context.Context, permission *entity.Permission) error
	GetByID(ctx context.Context, id uuid.UUID) (*entity.Permission, error)
	GetByName(ctx context.Context, name string) (*entity.Permission, error)
	Update(ctx context.Context, permission *entity.Permission) error
	UpdateFields(ctx context.Context, id uuid.UUID, fields PermissionUpdateFields) error
	Delete(ctx context.Context, id uuid.UUID) error
	Exists(ctx context.Context, id uuid.UUID) (bool, error)
	ExistsByName(ctx context.Context, name string) (bool, error)

	// Batch Operations
	GetByIDs(ctx context.Context, ids []uuid.UUID) ([]*entity.Permission, error)
	CreateBatch(ctx context.Context, permissions []*entity.Permission) (*PermissionBulkOperation, error)

	// Query Operations
	List(ctx context.Context, pagination *valueobject.Pagination) ([]*entity.Permission, error)
	Search(ctx context.Context, criteria PermissionSearchCriteria, pagination *valueobject.Pagination) ([]*entity.Permission, error)
	Count(ctx context.Context) (int64, error)
	CountByCriteria(ctx context.Context, criteria PermissionSearchCriteria) (int64, error)
	FindActive(ctx context.Context, pagination *valueobject.Pagination) ([]*entity.Permission, error)

	// Permission Type and Status Operations
	GetByType(ctx context.Context, permissionType entity.PermissionType, pagination *valueobject.Pagination) ([]*entity.Permission, error)
	GetByStatus(ctx context.Context, status entity.PermissionStatus, pagination *valueobject.Pagination) ([]*entity.Permission, error)
	GetByAction(ctx context.Context, action entity.PermissionAction, pagination *valueobject.Pagination) ([]*entity.Permission, error)
	GetByResource(ctx context.Context, resource entity.PermissionResource, pagination *valueobject.Pagination) ([]*entity.Permission, error)
	GetByActionAndResource(ctx context.Context, action entity.PermissionAction, resource entity.PermissionResource, pagination *valueobject.Pagination) ([]*entity.Permission, error)

	// Role Assignment Operations
	GetRolePermissions(ctx context.Context, roleID uuid.UUID) ([]*entity.Permission, error)
	AssignToRole(ctx context.Context, permissionID, roleID uuid.UUID) error
	UnassignFromRole(ctx context.Context, permissionID, roleID uuid.UUID) error

	// User Assignment Operations
	GetUserPermissions(ctx context.Context, userID uuid.UUID) ([]*entity.Permission, error)
	GetUserEffectivePermissions(ctx context.Context, userID uuid.UUID) ([]*entity.Permission, error)
	AssignToUser(ctx context.Context, permissionID, userID uuid.UUID) error
	UnassignFromUser(ctx context.Context, permissionID, userID uuid.UUID) error
	CheckUserPermission(ctx context.Context, userID uuid.UUID, action entity.PermissionAction, resource entity.PermissionResource) (bool, error)
	CheckUserPermissionByName(ctx context.Context, userID uuid.UUID, permissionName string) (bool, error)

	// Status Operations
	Activate(ctx context.Context, permissionID uuid.UUID) error
	Deactivate(ctx context.Context, permissionID uuid.UUID) error
	SetStatus(ctx context.Context, permissionID uuid.UUID, status entity.PermissionStatus) error

	// Health Check
	HealthCheck(ctx context.Context) error
}
