package postgres

import (
	"context"
	"fmt"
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

// AuditRepository implements the repository.AuditRepository interface
type AuditRepository struct {
	db     *gorm.DB
	logger logger.Logger
}

// NewAuditRepository creates a new audit repository
func NewAuditRepository(db *gorm.DB, logger logger.Logger) repository.AuditRepository {
	return &AuditRepository{
		db:     db,
		logger: logger,
	}
}

// Create creates a new audit log
func (r *AuditRepository) Create(ctx context.Context, auditLog *entity.AuditLog) error {
	if auditLog == nil {
		r.logger.Error("Audit log is nil", logger.Fields{})
		return errors.NewInternalError("audit log cannot be nil")
	}

	auditModel := r.toModel(auditLog)
	if auditModel == nil {
		r.logger.Error("Failed to convert audit log to model", logger.Fields{})
		return errors.NewInternalError("failed to convert audit log to model")
	}

	if err := r.db.WithContext(ctx).Create(auditModel).Error; err != nil {
		r.logger.Error("Failed to create audit log", logger.Fields{"error": err.Error()})
		return errors.NewInternalError("failed to create audit log")
	}
	return nil
}

// GetByID retrieves an audit log by ID
func (r *AuditRepository) GetByID(ctx context.Context, id uuid.UUID) (*entity.AuditLog, error) {
	var auditModel models.AuditLog
	if err := r.db.WithContext(ctx).Where("id = ?", id).Preload("User").Preload("Actor").Preload("Reviewer").First(&auditModel).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.NewNotFoundError("audit log not found")
		}
		r.logger.Error("Failed to get audit log by ID", logger.Fields{"error": err.Error()})
		return nil, errors.NewInternalError("failed to get audit log")
	}
	return r.toEntity(&auditModel), nil
}

// List retrieves audit logs with pagination
func (r *AuditRepository) List(ctx context.Context, pagination *valueobject.Pagination) ([]*entity.AuditLog, error) {
	var auditModel []models.AuditLog
	query := r.db.WithContext(ctx).Model(&models.AuditLog{})

	// Apply pagination
	if pagination != nil {
		if pagination.Limit > 0 {
			query = query.Limit(pagination.Limit)
		}
		if pagination.Offset > 0 {
			query = query.Offset(pagination.Offset)
		}
	}

	if err := query.Preload("User").Preload("Actor").Preload("Reviewer").Order("created_at DESC").Find(&auditModel).Error; err != nil {
		r.logger.Error("Failed to list audit logs", logger.Fields{"error": err.Error()})
		return nil, errors.NewInternalError("failed to list audit logs")
	}

	entities := make([]*entity.AuditLog, len(auditModel))
	for i, model := range auditModel {
		entities[i] = r.toEntity(&model)
	}

	return entities, nil
}

// GetByUserID retrieves audit logs by user ID
func (r *AuditRepository) GetByUserID(ctx context.Context, userID uuid.UUID, pagination *valueobject.Pagination) ([]*entity.AuditLog, error) {
	var auditModel []models.AuditLog
	query := r.db.WithContext(ctx).Where("user_id = ?", userID)

	// Apply pagination
	if pagination != nil {
		if pagination.Limit > 0 {
			query = query.Limit(pagination.Limit)
		}
		if pagination.Offset > 0 {
			query = query.Offset(pagination.Offset)
		}
	}

	if err := query.Preload("User").Preload("Actor").Preload("Reviewer").Order("created_at DESC").Find(&auditModel).Error; err != nil {
		r.logger.Error("Failed to get audit logs by user ID", logger.Fields{"error": err.Error()})
		return nil, errors.NewInternalError("failed to get audit logs by user ID")
	}

	entities := make([]*entity.AuditLog, len(auditModel))
	for i, model := range auditModel {
		entities[i] = r.toEntity(&model)
	}

	return entities, nil
}

// GetByAction retrieves audit logs by action
func (r *AuditRepository) GetByAction(ctx context.Context, action entity.AuditAction, pagination *valueobject.Pagination) ([]*entity.AuditLog, error) {
	var auditModel []models.AuditLog
	query := r.db.WithContext(ctx).Where("action = ?", action)

	// Apply pagination
	if pagination != nil {
		if pagination.Limit > 0 {
			query = query.Limit(pagination.Limit)
		}
		if pagination.Offset > 0 {
			query = query.Offset(pagination.Offset)
		}
	}

	if err := query.Preload("User").Preload("Actor").Preload("Reviewer").Order("created_at DESC").Find(&auditModel).Error; err != nil {
		r.logger.Error("Failed to get audit logs by action", logger.Fields{"error": err.Error()})
		return nil, errors.NewInternalError("failed to get audit logs by action")
	}

	entities := make([]*entity.AuditLog, len(auditModel))
	for i, model := range auditModel {
		entities[i] = r.toEntity(&model)
	}

	return entities, nil
}

// GetBySeverity retrieves audit logs by severity
func (r *AuditRepository) GetBySeverity(ctx context.Context, severity entity.AuditSeverity, pagination *valueobject.Pagination) ([]*entity.AuditLog, error) {
	var auditModel []models.AuditLog
	query := r.db.WithContext(ctx).Where("severity = ?", severity)

	// Apply pagination
	if pagination != nil {
		if pagination.Limit > 0 {
			query = query.Limit(pagination.Limit)
		}
		if pagination.Offset > 0 {
			query = query.Offset(pagination.Offset)
		}
	}

	if err := query.Preload("User").Preload("Actor").Preload("Reviewer").Order("created_at DESC").Find(&auditModel).Error; err != nil {
		r.logger.Error("Failed to get audit logs by severity", logger.Fields{"error": err.Error()})
		return nil, errors.NewInternalError("failed to get audit logs by severity")
	}

	entities := make([]*entity.AuditLog, len(auditModel))
	for i, model := range auditModel {
		entities[i] = r.toEntity(&model)
	}

	return entities, nil
}

// GetByIPAddress retrieves audit logs by IP address
func (r *AuditRepository) GetByIPAddress(ctx context.Context, ipAddress string, pagination *valueobject.Pagination) ([]*entity.AuditLog, error) {
	var auditModel []models.AuditLog
	query := r.db.WithContext(ctx).Where("ip_address = ?", ipAddress)

	// Apply pagination
	if pagination != nil {
		if pagination.Limit > 0 {
			query = query.Limit(pagination.Limit)
		}
		if pagination.Offset > 0 {
			query = query.Offset(pagination.Offset)
		}
	}

	if err := query.Preload("User").Preload("Actor").Preload("Reviewer").Order("created_at DESC").Find(&auditModel).Error; err != nil {
		r.logger.Error("Failed to get audit logs by IP address", logger.Fields{"error": err.Error()})
		return nil, errors.NewInternalError("failed to get audit logs by IP address")
	}

	entities := make([]*entity.AuditLog, len(auditModel))
	for i, model := range auditModel {
		entities[i] = r.toEntity(&model)
	}

	return entities, nil
}

// Update updates an audit log
func (r *AuditRepository) Update(ctx context.Context, auditLog *entity.AuditLog) error {
	auditModel := r.toModel(auditLog)
	if err := r.db.WithContext(ctx).Save(auditModel).Error; err != nil {
		r.logger.Error("Failed to update audit log", logger.Fields{"error": err.Error()})
		return errors.NewInternalError("failed to update audit log")
	}
	return nil
}

// UpdateFields updates specific fields of an audit log
func (r *AuditRepository) UpdateFields(ctx context.Context, id uuid.UUID, fields repository.AuditUpdateFields) error {
	updates := make(map[string]interface{})

	if fields.Description != nil {
		updates["description"] = *fields.Description
	}
	if fields.Message != nil {
		updates["message"] = *fields.Message
	}
	if fields.Severity != nil {
		updates["severity"] = *fields.Severity
	}
	if fields.Category != nil {
		updates["category"] = *fields.Category
	}
	if fields.Metadata != nil {
		updates["metadata"] = *fields.Metadata
	}
	if fields.UpdatedBy != nil {
		updates["updated_by"] = *fields.UpdatedBy
	}

	if err := r.db.WithContext(ctx).Model(&models.AuditLog{}).Where("id = ?", id).Updates(updates).Error; err != nil {
		r.logger.Error("Failed to update audit log fields", logger.Fields{"error": err.Error()})
		return errors.NewInternalError("failed to update audit log fields")
	}
	return nil
}

// Delete hard deletes an audit log
func (r *AuditRepository) Delete(ctx context.Context, id uuid.UUID) error {
	if err := r.db.WithContext(ctx).Unscoped().Delete(&models.AuditLog{}, id).Error; err != nil {
		r.logger.Error("Failed to delete audit log", logger.Fields{"error": err.Error()})
		return errors.NewInternalError("failed to delete audit log")
	}
	return nil
}

// SoftDelete soft deletes an audit log
func (r *AuditRepository) SoftDelete(ctx context.Context, id uuid.UUID) error {
	if err := r.db.WithContext(ctx).Delete(&models.AuditLog{}, id).Error; err != nil {
		r.logger.Error("Failed to soft delete audit log", logger.Fields{"error": err.Error()})
		return errors.NewInternalError("failed to soft delete audit log")
	}
	return nil
}

// Restore restores a soft deleted audit log
func (r *AuditRepository) Restore(ctx context.Context, id uuid.UUID) error {
	if err := r.db.WithContext(ctx).Model(&models.AuditLog{}).Unscoped().Where("id = ?", id).Update("deleted_at", nil).Error; err != nil {
		r.logger.Error("Failed to restore audit log", logger.Fields{"error": err.Error()})
		return errors.NewInternalError("failed to restore audit log")
	}
	return nil
}

// Exists checks if an audit log exists
func (r *AuditRepository) Exists(ctx context.Context, id uuid.UUID) (bool, error) {
	var count int64
	if err := r.db.WithContext(ctx).Model(&models.AuditLog{}).Where("id = ?", id).Count(&count).Error; err != nil {
		r.logger.Error("Failed to check audit log existence", logger.Fields{"error": err.Error()})
		return false, errors.NewInternalError("failed to check audit log existence")
	}
	return count > 0, nil
}

// Count returns the total number of audit logs
func (r *AuditRepository) Count(ctx context.Context) (int64, error) {
	var count int64
	if err := r.db.WithContext(ctx).Model(&models.AuditLog{}).Count(&count).Error; err != nil {
		r.logger.Error("Failed to count audit logs", logger.Fields{"error": err.Error()})
		return 0, errors.NewInternalError("failed to count audit logs")
	}
	return count, nil
}

// CountByCriteria counts audit logs based on criteria
func (r *AuditRepository) CountByCriteria(ctx context.Context, criteria repository.AuditSearchCriteria) (int64, error) {
	var count int64
	query := r.db.WithContext(ctx).Model(&models.AuditLog{})

	// Apply search criteria
	if criteria.Action != nil {
		query = query.Where("action = ?", *criteria.Action)
	}
	if criteria.Result != nil {
		query = query.Where("result = ?", *criteria.Result)
	}
	if criteria.Severity != nil {
		query = query.Where("severity = ?", *criteria.Severity)
	}
	if criteria.Category != nil {
		query = query.Where("category = ?", *criteria.Category)
	}
	if criteria.UserID != nil {
		query = query.Where("user_id = ?", *criteria.UserID)
	}
	if criteria.ActorID != nil {
		query = query.Where("actor_id = ?", *criteria.ActorID)
	}
	if criteria.ResourceType != nil {
		query = query.Where("resource_type = ?", *criteria.ResourceType)
	}
	if criteria.ResourceID != nil {
		query = query.Where("resource_id = ?", *criteria.ResourceID)
	}
	if criteria.IPAddress != nil {
		query = query.Where("ip_address = ?", *criteria.IPAddress)
	}
	if criteria.TimestampFrom != nil {
		query = query.Where("created_at >= ?", *criteria.TimestampFrom)
	}
	if criteria.TimestampTo != nil {
		query = query.Where("created_at <= ?", *criteria.TimestampTo)
	}
	if criteria.SearchTerm != "" {
		query = query.Where("description ILIKE ? OR message ILIKE ?", "%"+criteria.SearchTerm+"%", "%"+criteria.SearchTerm+"%")
	}

	if err := query.Count(&count).Error; err != nil {
		r.logger.Error("Failed to count audit logs by criteria", logger.Fields{"error": err.Error()})
		return 0, errors.NewInternalError("failed to count audit logs by criteria")
	}

	return count, nil
}

// Search searches audit logs based on criteria
func (r *AuditRepository) Search(ctx context.Context, criteria repository.AuditSearchCriteria, pagination *valueobject.Pagination) ([]*entity.AuditLog, error) {
	var auditModel []models.AuditLog
	query := r.db.WithContext(ctx).Model(&models.AuditLog{})

	// Apply search criteria
	if criteria.Action != nil {
		query = query.Where("action = ?", *criteria.Action)
	}
	if criteria.Result != nil {
		query = query.Where("result = ?", *criteria.Result)
	}
	if criteria.Severity != nil {
		query = query.Where("severity = ?", *criteria.Severity)
	}
	if criteria.Category != nil {
		query = query.Where("category = ?", *criteria.Category)
	}
	if criteria.UserID != nil {
		query = query.Where("user_id = ?", *criteria.UserID)
	}
	if criteria.ActorID != nil {
		query = query.Where("actor_id = ?", *criteria.ActorID)
	}
	if criteria.ResourceType != nil {
		query = query.Where("resource_type = ?", *criteria.ResourceType)
	}
	if criteria.ResourceID != nil {
		query = query.Where("resource_id = ?", *criteria.ResourceID)
	}
	if criteria.IPAddress != nil {
		query = query.Where("ip_address = ?", *criteria.IPAddress)
	}
	if criteria.TimestampFrom != nil {
		query = query.Where("created_at >= ?", *criteria.TimestampFrom)
	}
	if criteria.TimestampTo != nil {
		query = query.Where("created_at <= ?", *criteria.TimestampTo)
	}
	if criteria.SearchTerm != "" {
		query = query.Where("description ILIKE ? OR message ILIKE ?", "%"+criteria.SearchTerm+"%", "%"+criteria.SearchTerm+"%")
	}

	// Apply pagination
	if pagination != nil {
		if pagination.Limit > 0 {
			query = query.Limit(pagination.Limit)
		}
		if pagination.Offset > 0 {
			query = query.Offset(pagination.Offset)
		}
	}

	if err := query.Preload("User").Preload("Actor").Preload("Reviewer").Order("created_at DESC").Find(&auditModel).Error; err != nil {
		r.logger.Error("Failed to search audit logs", logger.Fields{"error": err.Error()})
		return nil, errors.NewInternalError("failed to search audit logs")
	}

	entities := make([]*entity.AuditLog, len(auditModel))
	for i, model := range auditModel {
		entities[i] = r.toEntity(&model)
	}

	return entities, nil
}

// FindRecent finds recent audit logs
func (r *AuditRepository) FindRecent(ctx context.Context, limit int) ([]*entity.AuditLog, error) {
	var auditModel []models.AuditLog
	query := r.db.WithContext(ctx).Model(&models.AuditLog{}).Order("created_at DESC")

	if limit > 0 {
		query = query.Limit(limit)
	}

	if err := query.Preload("User").Preload("Actor").Preload("Reviewer").Find(&auditModel).Error; err != nil {
		r.logger.Error("Failed to find recent audit logs", logger.Fields{"error": err.Error()})
		return nil, errors.NewInternalError("failed to find recent audit logs")
	}

	entities := make([]*entity.AuditLog, len(auditModel))
	for i, model := range auditModel {
		entities[i] = r.toEntity(&model)
	}

	return entities, nil
}

// FindByTimeRange finds audit logs within a time range
func (r *AuditRepository) FindByTimeRange(ctx context.Context, from, to time.Time, pagination *valueobject.Pagination) ([]*entity.AuditLog, error) {
	var auditModel []models.AuditLog
	query := r.db.WithContext(ctx).Model(&models.AuditLog{}).Where("created_at >= ? AND created_at <= ?", from, to)

	// Apply pagination
	if pagination != nil {
		if pagination.Limit > 0 {
			query = query.Limit(pagination.Limit)
		}
		if pagination.Offset > 0 {
			query = query.Offset(pagination.Offset)
		}
	}

	if err := query.Preload("User").Preload("Actor").Preload("Reviewer").Order("created_at DESC").Find(&auditModel).Error; err != nil {
		r.logger.Error("Failed to find audit logs by time range", logger.Fields{"error": err.Error()})
		return nil, errors.NewInternalError("failed to find audit logs by time range")
	}

	entities := make([]*entity.AuditLog, len(auditModel))
	for i, model := range auditModel {
		entities[i] = r.toEntity(&model)
	}

	return entities, nil
}

// GetByIDs gets audit logs by multiple IDs
func (r *AuditRepository) GetByIDs(ctx context.Context, ids []uuid.UUID) ([]*entity.AuditLog, error) {
	var auditModel []models.AuditLog
	if err := r.db.WithContext(ctx).Where("id IN ?", ids).Preload("User").Preload("Actor").Preload("Reviewer").Find(&auditModel).Error; err != nil {
		r.logger.Error("Failed to get audit logs by IDs", logger.Fields{"error": err.Error()})
		return nil, errors.NewInternalError("failed to get audit logs by IDs")
	}

	entities := make([]*entity.AuditLog, len(auditModel))
	for i, model := range auditModel {
		entities[i] = r.toEntity(&model)
	}

	return entities, nil
}

// CreateBatch creates multiple audit logs in batch
func (r *AuditRepository) CreateBatch(ctx context.Context, auditLogs []*entity.AuditLog) (*repository.AuditBulkOperation, error) {
	result := &repository.AuditBulkOperation{
		ProcessedIDs: make([]uuid.UUID, 0, len(auditLogs)),
		Errors:       make([]repository.BulkError, 0),
	}

	auditModels := make([]*models.AuditLog, len(auditLogs))
	for i, auditLog := range auditLogs {
		auditModels[i] = r.toModel(auditLog)
	}

	if err := r.db.WithContext(ctx).CreateInBatches(auditModels, 100).Error; err != nil {
		r.logger.Error("Failed to create audit logs in batch", logger.Fields{"error": err.Error()})
		result.FailureCount = len(auditLogs)
		for i, auditLog := range auditLogs {
			fieldName := fmt.Sprintf("index_%d", i)
			result.Errors = append(result.Errors, repository.BulkError{
				ID:    auditLog.ID,
				Error: err.Error(),
				Field: fieldName,
			})
		}
		return result, nil
	}

	result.SuccessCount = len(auditLogs)
	for _, auditLog := range auditLogs {
		result.ProcessedIDs = append(result.ProcessedIDs, auditLog.ID)
	}

	return result, nil
}

// DeleteBatch deletes multiple audit logs by IDs
func (r *AuditRepository) DeleteBatch(ctx context.Context, ids []uuid.UUID) (*repository.AuditBulkOperation, error) {
	result := &repository.AuditBulkOperation{
		ProcessedIDs: make([]uuid.UUID, 0, len(ids)),
		Errors:       make([]repository.BulkError, 0),
	}

	tx := r.db.WithContext(ctx).Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	for _, id := range ids {
		if err := tx.Unscoped().Delete(&models.AuditLog{}, id).Error; err != nil {
			result.FailureCount++
			result.Errors = append(result.Errors, repository.BulkError{
				ID:    id,
				Error: err.Error(),
				Field: "id",
			})
		} else {
			result.SuccessCount++
			result.ProcessedIDs = append(result.ProcessedIDs, id)
		}
	}

	if err := tx.Commit().Error; err != nil {
		r.logger.Error("Failed to commit delete batch transaction", logger.Fields{"error": err.Error()})
		return nil, errors.NewInternalError("failed to commit delete batch transaction")
	}

	r.logger.Info("Delete batch completed", logger.Fields{
		"success_count": result.SuccessCount,
		"failure_count": result.FailureCount,
	})

	return result, nil
}

// GetByUser gets audit logs by user ID
func (r *AuditRepository) GetByUser(ctx context.Context, userID uuid.UUID, pagination *valueobject.Pagination) ([]*entity.AuditLog, error) {
	var auditModel []models.AuditLog
	query := r.db.WithContext(ctx).Where("user_id = ?", userID)

	// Apply pagination
	if pagination != nil {
		if pagination.Limit > 0 {
			query = query.Limit(pagination.Limit)
		}
		if pagination.Offset > 0 {
			query = query.Offset(pagination.Offset)
		}
	}

	if err := query.Preload("User").Preload("Actor").Preload("Reviewer").Order("created_at DESC").Find(&auditModel).Error; err != nil {
		r.logger.Error("Failed to get audit logs by user", logger.Fields{"error": err.Error()})
		return nil, errors.NewInternalError("failed to get audit logs by user")
	}

	entities := make([]*entity.AuditLog, len(auditModel))
	for i, model := range auditModel {
		entities[i] = r.toEntity(&model)
	}

	return entities, nil
}

// GetByActor gets audit logs by actor ID
func (r *AuditRepository) GetByActor(ctx context.Context, actorID uuid.UUID, pagination *valueobject.Pagination) ([]*entity.AuditLog, error) {
	var auditModel []models.AuditLog
	query := r.db.WithContext(ctx).Where("actor_id = ?", actorID)

	// Apply pagination
	if pagination != nil {
		if pagination.Limit > 0 {
			query = query.Limit(pagination.Limit)
		}
		if pagination.Offset > 0 {
			query = query.Offset(pagination.Offset)
		}
	}

	if err := query.Preload("User").Preload("Actor").Preload("Reviewer").Order("created_at DESC").Find(&auditModel).Error; err != nil {
		r.logger.Error("Failed to get audit logs by actor", logger.Fields{"error": err.Error()})
		return nil, errors.NewInternalError("failed to get audit logs by actor")
	}

	entities := make([]*entity.AuditLog, len(auditModel))
	for i, model := range auditModel {
		entities[i] = r.toEntity(&model)
	}

	return entities, nil
}

// GetFailureEvents gets failure audit events
func (r *AuditRepository) GetFailureEvents(ctx context.Context, pagination *valueobject.Pagination) ([]*entity.AuditLog, error) {
	var auditModel []models.AuditLog
	query := r.db.WithContext(ctx).Where("result = ?", entity.AuditResultFailure)

	// Apply pagination
	if pagination != nil {
		if pagination.Limit > 0 {
			query = query.Limit(pagination.Limit)
		}
		if pagination.Offset > 0 {
			query = query.Offset(pagination.Offset)
		}
	}

	if err := query.Preload("User").Preload("Actor").Preload("Reviewer").Order("created_at DESC").Find(&auditModel).Error; err != nil {
		r.logger.Error("Failed to get failure events", logger.Fields{"error": err.Error()})
		return nil, errors.NewInternalError("failed to get failure events")
	}

	entities := make([]*entity.AuditLog, len(auditModel))
	for i, model := range auditModel {
		entities[i] = r.toEntity(&model)
	}

	return entities, nil
}

// CleanupExpired cleans up expired audit logs
func (r *AuditRepository) CleanupExpired(ctx context.Context) (int64, error) {
	result := r.db.WithContext(ctx).Where("expires_at < ?", time.Now()).Delete(&models.AuditLog{})
	if result.Error != nil {
		r.logger.Error("Failed to cleanup expired audit logs", logger.Fields{"error": result.Error.Error()})
		return 0, errors.NewInternalError("failed to cleanup expired audit logs")
	}
	return result.RowsAffected, nil
}

// HealthCheck performs a health check on the repository
func (r *AuditRepository) HealthCheck(ctx context.Context) error {
	var count int64
	if err := r.db.WithContext(ctx).Model(&models.AuditLog{}).Limit(1).Count(&count).Error; err != nil {
		r.logger.Error("Health check failed", logger.Fields{"error": err.Error()})
		return errors.NewInternalError("audit repository health check failed")
	}
	return nil
}

// toModel converts entity.AuditLog to models.AuditLog
func (r *AuditRepository) toModel(audit *entity.AuditLog) *models.AuditLog {
	if audit == nil {
		return nil
	}

	// Additional safety check for BaseEntity
	if audit.BaseEntity == nil {
		r.logger.Error("audit log has nil BaseEntity")
		return nil
	}

	// Safely extract context fields
	var ipAddress, userAgent string
	var auditContext models.AuditContext

	// Check if Context is properly initialized before accessing its fields
	// Note: audit.Context is a struct, not a pointer, so we need to check if it has meaningful values
	if audit.Context.IPAddress != "" || audit.Context.UserAgent != "" {
		ipAddress = audit.Context.IPAddress
		userAgent = audit.Context.UserAgent
		auditContext = models.AuditContext(audit.Context)
	} else {
		// Initialize empty context if not provided
		auditContext = models.AuditContext{}
	}

	model := &models.AuditLog{
		AuditableModel: models.AuditableModel{
			BaseModel: models.BaseModel{
				ID:        audit.ID,
				CreatedAt: audit.CreatedAt,
				UpdatedAt: audit.UpdatedAt,
			},
			CreatedBy: func() uuid.UUID {
				if audit.ActorID != nil {
					return *audit.ActorID
				}
				return uuid.Nil
			}(),
			UpdatedBy: audit.ActorID,
		},
		Action:       models.AuditAction(audit.Action),
		Result:       models.AuditResult(audit.Result),
		Severity:     models.AuditSeverity(audit.Severity),
		Category:     models.AuditCategory(audit.Category),
		Description:  audit.Description,
		Message:      audit.Message,
		UserID:       audit.UserID,
		ActorID:      audit.ActorID,
		ActorType:    audit.ActorType,
		ActorName:    audit.ActorName,
		ResourceType: audit.ResourceType,
		ResourceID:   audit.ResourceID,
		Timestamp:    audit.Timestamp,
		IPAddress:    ipAddress,
		UserAgent:    userAgent,
		Context:      auditContext,
		Metadata:     models.JSONMap(audit.Metadata),
	}

	return model
}

// toEntity converts models.AuditLog to entity.AuditLog
func (r *AuditRepository) toEntity(model *models.AuditLog) *entity.AuditLog {
	if model == nil {
		return nil
	}

	return &entity.AuditLog{
		BaseEntity: &entity.BaseEntity{
			ID:        model.AuditableModel.BaseModel.ID,
			CreatedAt: model.AuditableModel.BaseModel.CreatedAt,
			UpdatedAt: model.AuditableModel.BaseModel.UpdatedAt,
		},
		Action:       entity.AuditAction(model.Action),
		Result:       entity.AuditResult(model.Result),
		Severity:     entity.AuditSeverity(model.Severity),
		Category:     entity.AuditCategory(model.Category),
		Description:  model.Description,
		Message:      model.Message,
		UserID:       model.UserID,
		ActorID:      model.ActorID,
		ActorType:    model.ActorType,
		ActorName:    model.ActorName,
		ResourceType: model.ResourceType,
		ResourceID:   model.ResourceID,
		Timestamp:    model.Timestamp,
		Context:      entity.AuditContext(model.Context),
		Metadata:     map[string]interface{}(model.Metadata),
	}
}
