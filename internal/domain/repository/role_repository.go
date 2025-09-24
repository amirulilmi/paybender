package repository

import (
	"context"

	"github.com/google/uuid"

	"github.com/golang-devlab-boilerplate/internal/domain/entity"
	"github.com/golang-devlab-boilerplate/internal/domain/valueobject"
)

// RoleSearchCriteria represents search criteria for roles
type RoleSearchCriteria struct {
	Name       *string            `json:"name,omitempty"`
	Status     *entity.RoleStatus `json:"status,omitempty"`
	IDs        []uuid.UUID        `json:"ids,omitempty"`
	SearchTerm string             `json:"search_term,omitempty"`
}

// RoleUpdateFields represents fields that can be updated
type RoleUpdateFields struct {
	Name        *string            `json:"name,omitempty"`
	DisplayName *string            `json:"display_name,omitempty"`
	Description *string            `json:"description,omitempty"`
	Status      *entity.RoleStatus `json:"status,omitempty"`
	UpdatedBy   *uuid.UUID         `json:"updated_by,omitempty"`
}

// RoleBulkOperation represents bulk operation result
type RoleBulkOperation struct {
	SuccessCount int         `json:"success_count"`
	FailureCount int         `json:"failure_count"`
	Errors       []BulkError `json:"errors,omitempty"`
	ProcessedIDs []uuid.UUID `json:"processed_ids"`
}

// RoleRepository defines the contract for role data access
type RoleRepository interface {
	// Basic CRUD Operations
	Create(ctx context.Context, role *entity.Role) error
	GetByID(ctx context.Context, id uuid.UUID) (*entity.Role, error)
	GetByName(ctx context.Context, name string) (*entity.Role, error)
	Update(ctx context.Context, role *entity.Role) error
	UpdateFields(ctx context.Context, id uuid.UUID, fields RoleUpdateFields) error
	Delete(ctx context.Context, id uuid.UUID) error
	Exists(ctx context.Context, id uuid.UUID) (bool, error)

	// Batch Operations
	GetByIDs(ctx context.Context, ids []uuid.UUID) ([]*entity.Role, error)
	CreateBatch(ctx context.Context, roles []*entity.Role) (*RoleBulkOperation, error)

	// Query Operations
	List(ctx context.Context, pagination *valueobject.Pagination) ([]*entity.Role, error)
	Search(ctx context.Context, criteria RoleSearchCriteria, pagination *valueobject.Pagination) ([]*entity.Role, error)
	Count(ctx context.Context) (int64, error)
	CountByCriteria(ctx context.Context, criteria RoleSearchCriteria) (int64, error)
	FindActive(ctx context.Context, pagination *valueobject.Pagination) ([]*entity.Role, error)

	// Role Type and Status Operations
	GetByStatus(ctx context.Context, status entity.RoleStatus, pagination *valueobject.Pagination) ([]*entity.Role, error)

	// Permission Operations
	GetRolePermissions(ctx context.Context, roleID uuid.UUID) ([]*entity.Permission, error)
	AssignPermission(ctx context.Context, roleID, permissionID uuid.UUID) error
	UnassignPermission(ctx context.Context, roleID, permissionID uuid.UUID) error

	// User Assignment Operations
	GetUserRoles(ctx context.Context, userID uuid.UUID) ([]*entity.Role, error)
	AssignToUser(ctx context.Context, roleID, userID uuid.UUID) error
	UnassignFromUser(ctx context.Context, roleID, userID uuid.UUID) error

	// Status Management Operations
	Activate(ctx context.Context, roleID uuid.UUID) error
	Deactivate(ctx context.Context, roleID uuid.UUID) error
	SetStatus(ctx context.Context, roleID uuid.UUID, status entity.RoleStatus) error

	// Health Check Operations
	HealthCheck(ctx context.Context) error
}
