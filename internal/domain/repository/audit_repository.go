package repository

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/golang-devlab-boilerplate/internal/domain/entity"
	"github.com/golang-devlab-boilerplate/internal/domain/valueobject"
)

// AuditSearchCriteria represents basic search criteria for audit logs
type AuditSearchCriteria struct {
	Action        *entity.AuditAction   `json:"action,omitempty"`
	Result        *entity.AuditResult   `json:"result,omitempty"`
	Severity      *entity.AuditSeverity `json:"severity,omitempty"`
	Category      *entity.AuditCategory `json:"category,omitempty"`
	UserID        *uuid.UUID            `json:"user_id,omitempty"`
	ActorID       *uuid.UUID            `json:"actor_id,omitempty"`
	ResourceType  *string               `json:"resource_type,omitempty"`
	ResourceID    *uuid.UUID            `json:"resource_id,omitempty"`
	IPAddress     *string               `json:"ip_address,omitempty"`
	TimestampFrom *time.Time            `json:"timestamp_from,omitempty"`
	TimestampTo   *time.Time            `json:"timestamp_to,omitempty"`
	SearchTerm    string                `json:"search_term,omitempty"`
}

// AuditUpdateFields represents basic fields that can be updated
type AuditUpdateFields struct {
	Description *string                 `json:"description,omitempty"`
	Message     *string                 `json:"message,omitempty"`
	Severity    *entity.AuditSeverity   `json:"severity,omitempty"`
	Category    *entity.AuditCategory   `json:"category,omitempty"`
	Metadata    *map[string]interface{} `json:"metadata,omitempty"`
	UpdatedBy   *uuid.UUID              `json:"updated_by,omitempty"`
}

// AuditBulkOperation represents bulk operation result
type AuditBulkOperation struct {
	SuccessCount int         `json:"success_count"`
	FailureCount int         `json:"failure_count"`
	Errors       []BulkError `json:"errors,omitempty"`
	ProcessedIDs []uuid.UUID `json:"processed_ids"`
}

// AuditRepository defines the essential contract for audit log data access
type AuditRepository interface {
	// Basic CRUD Operations
	Create(ctx context.Context, auditLog *entity.AuditLog) error
	GetByID(ctx context.Context, id uuid.UUID) (*entity.AuditLog, error)
	Update(ctx context.Context, auditLog *entity.AuditLog) error
	UpdateFields(ctx context.Context, id uuid.UUID, fields AuditUpdateFields) error
	Delete(ctx context.Context, id uuid.UUID) error
	SoftDelete(ctx context.Context, id uuid.UUID) error
	Restore(ctx context.Context, id uuid.UUID) error
	Exists(ctx context.Context, id uuid.UUID) (bool, error)

	// Essential Query Operations
	List(ctx context.Context, pagination *valueobject.Pagination) ([]*entity.AuditLog, error)
	Search(ctx context.Context, criteria AuditSearchCriteria, pagination *valueobject.Pagination) ([]*entity.AuditLog, error)
	Count(ctx context.Context) (int64, error)
	CountByCriteria(ctx context.Context, criteria AuditSearchCriteria) (int64, error)
	FindRecent(ctx context.Context, limit int) ([]*entity.AuditLog, error)
	FindByTimeRange(ctx context.Context, from, to time.Time, pagination *valueobject.Pagination) ([]*entity.AuditLog, error)

	// Essential Batch Operations
	GetByIDs(ctx context.Context, ids []uuid.UUID) ([]*entity.AuditLog, error)
	CreateBatch(ctx context.Context, auditLogs []*entity.AuditLog) (*AuditBulkOperation, error)
	DeleteBatch(ctx context.Context, ids []uuid.UUID) (*AuditBulkOperation, error)

	// Essential User/Actor Queries
	GetByUser(ctx context.Context, userID uuid.UUID, pagination *valueobject.Pagination) ([]*entity.AuditLog, error)
	GetByActor(ctx context.Context, actorID uuid.UUID, pagination *valueobject.Pagination) ([]*entity.AuditLog, error)

	// Essential Action/Result Queries
	GetByAction(ctx context.Context, action entity.AuditAction, pagination *valueobject.Pagination) ([]*entity.AuditLog, error)
	GetBySeverity(ctx context.Context, severity entity.AuditSeverity, pagination *valueobject.Pagination) ([]*entity.AuditLog, error)

	// Essential Security Queries
	GetByIPAddress(ctx context.Context, ipAddress string, pagination *valueobject.Pagination) ([]*entity.AuditLog, error)
	GetFailureEvents(ctx context.Context, pagination *valueobject.Pagination) ([]*entity.AuditLog, error)

	// Essential Maintenance Operations
	CleanupExpired(ctx context.Context) (int64, error)
	HealthCheck(ctx context.Context) error
}

// AuditRepositoryInterface is an alias for backward compatibility
type AuditRepositoryInterface interface {
	AuditRepository
}

// Ensure interface compliance
var _ AuditRepositoryInterface = (AuditRepository)(nil)
