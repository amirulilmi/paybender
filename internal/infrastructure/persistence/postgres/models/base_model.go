package models

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// BaseModel provides common fields for all database models
type BaseModel struct {
	ID        uuid.UUID      `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	CreatedAt time.Time      `gorm:"not null;default:CURRENT_TIMESTAMP" json:"created_at"`
	UpdatedAt time.Time      `gorm:"not null;default:CURRENT_TIMESTAMP" json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty" swaggerignore:"true"`
	Version   int64          `gorm:"not null;default:1" json:"version"`
}

// AuditableModel extends BaseModel with audit trail fields
type AuditableModel struct {
	BaseModel
	CreatedBy uuid.UUID  `gorm:"type:uuid;index" json:"created_by,omitempty"`
	UpdatedBy *uuid.UUID `gorm:"type:uuid;index" json:"updated_by,omitempty"`
	DeletedBy *uuid.UUID `gorm:"type:uuid;index" json:"deleted_by,omitempty"`
}

// TimestampModel provides only timestamp fields without ID
type TimestampModel struct {
	CreatedAt time.Time      `gorm:"not null;default:CURRENT_TIMESTAMP" json:"created_at"`
	UpdatedAt time.Time      `gorm:"not null;default:CURRENT_TIMESTAMP" json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty" swaggerignore:"true"`
}

// SoftDeletable interface for models that support soft delete
type SoftDeletable interface {
	IsDeleted() bool
	SoftDelete(deletedBy *uuid.UUID) error
	Restore() error
}

// Versionable interface for models that support optimistic locking
type Versionable interface {
	GetVersion() int64
	IncrementVersion()
}

// Auditable interface for models that track user actions
type Auditable interface {
	SetCreatedBy(userID uuid.UUID)
	SetUpdatedBy(userID uuid.UUID)
	SetDeletedBy(userID uuid.UUID)
	GetCreatedBy() uuid.UUID
	GetUpdatedBy() *uuid.UUID
	GetDeletedBy() *uuid.UUID
}

// JSONMap represents a JSON object stored in database
type JSONMap map[string]interface{}

// Value implements driver.Valuer interface for JSONMap
func (j JSONMap) Value() (driver.Value, error) {
	if j == nil {
		return nil, nil
	}
	return json.Marshal(j)
}

// Scan implements sql.Scanner interface for JSONMap
func (j *JSONMap) Scan(value interface{}) error {
	if value == nil {
		*j = nil
		return nil
	}

	var bytes []byte
	switch v := value.(type) {
	case []byte:
		bytes = v
	case string:
		bytes = []byte(v)
	default:
		return fmt.Errorf("cannot scan %T into JSONMap", value)
	}

	return json.Unmarshal(bytes, j)
}

// JSONArray represents a JSON array stored in database
type JSONArray []interface{}

// Value implements driver.Valuer interface for JSONArray
func (j JSONArray) Value() (driver.Value, error) {
	if j == nil {
		return nil, nil
	}
	return json.Marshal(j)
}

// Scan implements sql.Scanner interface for JSONArray
func (j *JSONArray) Scan(value interface{}) error {
	if value == nil {
		*j = nil
		return nil
	}

	var bytes []byte
	switch v := value.(type) {
	case []byte:
		bytes = v
	case string:
		bytes = []byte(v)
	default:
		return fmt.Errorf("cannot scan %T into JSONArray", value)
	}

	return json.Unmarshal(bytes, j)
}

// BeforeCreate hook for BaseModel
func (bm *BaseModel) BeforeCreate(tx *gorm.DB) error {
	if bm.ID == uuid.Nil {
		bm.ID = uuid.New()
	}
	now := time.Now().UTC()
	bm.CreatedAt = now
	bm.UpdatedAt = now
	bm.Version = 1
	return nil
}

// BeforeUpdate hook for BaseModel
func (bm *BaseModel) BeforeUpdate(tx *gorm.DB) error {
	bm.UpdatedAt = time.Now().UTC()
	bm.Version++
	return nil
}

// BeforeSave hook for BaseModel
func (bm *BaseModel) BeforeSave(tx *gorm.DB) error {
	if bm.ID == uuid.Nil {
		bm.ID = uuid.New()
	}
	return nil
}

// IsDeleted checks if the model is soft deleted
func (bm *BaseModel) IsDeleted() bool {
	return bm.DeletedAt.Valid
}

// SoftDelete performs soft delete on the model
func (bm *BaseModel) SoftDelete(deletedBy *uuid.UUID) error {
	now := time.Now().UTC()
	bm.DeletedAt = gorm.DeletedAt{Time: now, Valid: true}
	return nil
}

// Restore restores a soft deleted model
func (bm *BaseModel) Restore() error {
	bm.DeletedAt = gorm.DeletedAt{Valid: false}
	return nil
}

// GetVersion returns the current version
func (bm *BaseModel) GetVersion() int64 {
	return bm.Version
}

// IncrementVersion increments the version counter
func (bm *BaseModel) IncrementVersion() {
	bm.Version++
}

// GetID returns the model ID
func (bm *BaseModel) GetID() uuid.UUID {
	return bm.ID
}

// SetID sets the model ID
func (bm *BaseModel) SetID(id uuid.UUID) {
	bm.ID = id
}

// GetCreatedAt returns the creation timestamp
func (bm *BaseModel) GetCreatedAt() time.Time {
	return bm.CreatedAt
}

// GetUpdatedAt returns the last update timestamp
func (bm *BaseModel) GetUpdatedAt() time.Time {
	return bm.UpdatedAt
}

// GetDeletedAt returns the deletion timestamp
func (bm *BaseModel) GetDeletedAt() *time.Time {
	if bm.DeletedAt.Valid {
		return &bm.DeletedAt.Time
	}
	return nil
}

// BeforeCreate hook for AuditableModel
func (am *AuditableModel) BeforeCreate(tx *gorm.DB) error {
	if err := am.BaseModel.BeforeCreate(tx); err != nil {
		return err
	}

	// Set created_by from context if available
	if userID := getUserIDFromContext(tx); userID != uuid.Nil {
		am.CreatedBy = userID
	}

	return nil
}

// BeforeUpdate hook for AuditableModel
func (am *AuditableModel) BeforeUpdate(tx *gorm.DB) error {
	if err := am.BaseModel.BeforeUpdate(tx); err != nil {
		return err
	}

	// Set updated_by from context if available
	if userID := getUserIDFromContext(tx); userID != uuid.Nil {
		am.UpdatedBy = &userID
	}

	return nil
}

// BeforeDelete hook for AuditableModel
func (am *AuditableModel) BeforeDelete(tx *gorm.DB) error {
	// Set deleted_by from context if available
	if userID := getUserIDFromContext(tx); userID != uuid.Nil {
		am.DeletedBy = &userID
	}

	return nil
}

// SoftDelete performs soft delete on auditable model
func (am *AuditableModel) SoftDelete(deletedBy *uuid.UUID) error {
	if err := am.BaseModel.SoftDelete(deletedBy); err != nil {
		return err
	}

	if deletedBy != nil {
		am.DeletedBy = deletedBy
	}

	return nil
}

// SetCreatedBy sets the user who created the record
func (am *AuditableModel) SetCreatedBy(userID uuid.UUID) {
	am.CreatedBy = userID
}

// SetUpdatedBy sets the user who updated the record
func (am *AuditableModel) SetUpdatedBy(userID uuid.UUID) {
	am.UpdatedBy = &userID
}

// SetDeletedBy sets the user who deleted the record
func (am *AuditableModel) SetDeletedBy(userID uuid.UUID) {
	am.DeletedBy = &userID
}

// GetCreatedBy returns the user who created the record
func (am *AuditableModel) GetCreatedBy() uuid.UUID {
	return am.CreatedBy
}

// GetUpdatedBy returns the user who last updated the record
func (am *AuditableModel) GetUpdatedBy() *uuid.UUID {
	return am.UpdatedBy
}

// GetDeletedBy returns the user who deleted the record
func (am *AuditableModel) GetDeletedBy() *uuid.UUID {
	return am.DeletedBy
}

// ModelWithMetadata extends BaseModel with metadata field
type ModelWithMetadata struct {
	BaseModel
	Metadata JSONMap `gorm:"type:jsonb" json:"metadata,omitempty"`
}

// SetMetadata sets a metadata key-value pair
func (mwm *ModelWithMetadata) SetMetadata(key string, value interface{}) {
	if mwm.Metadata == nil {
		mwm.Metadata = make(JSONMap)
	}
	mwm.Metadata[key] = value
}

// GetMetadata gets a metadata value by key
func (mwm *ModelWithMetadata) GetMetadata(key string) (interface{}, bool) {
	if mwm.Metadata == nil {
		return nil, false
	}
	value, exists := mwm.Metadata[key]
	return value, exists
}

// DeleteMetadata removes a metadata key
func (mwm *ModelWithMetadata) DeleteMetadata(key string) {
	if mwm.Metadata != nil {
		delete(mwm.Metadata, key)
	}
}

// HasMetadata checks if a metadata key exists
func (mwm *ModelWithMetadata) HasMetadata(key string) bool {
	if mwm.Metadata == nil {
		return false
	}
	_, exists := mwm.Metadata[key]
	return exists
}

// ClearMetadata removes all metadata
func (mwm *ModelWithMetadata) ClearMetadata() {
	mwm.Metadata = make(JSONMap)
}

// getUserIDFromContext extracts user ID from GORM context
func getUserIDFromContext(tx *gorm.DB) uuid.UUID {
	if tx.Statement == nil || tx.Statement.Context == nil {
		return uuid.Nil
	}

	// Try to get user ID from context
	if userID, ok := tx.Statement.Context.Value("user_id").(uuid.UUID); ok {
		return userID
	}

	if userIDStr, ok := tx.Statement.Context.Value("user_id").(string); ok {
		if userID, err := uuid.Parse(userIDStr); err == nil {
			return userID
		}
	}

	return uuid.Nil
}

// ValidationError represents a model validation error
type ValidationError struct {
	Field   string      `json:"field"`
	Message string      `json:"message"`
	Value   interface{} `json:"value,omitempty"`
}

// Error implements error interface
func (ve ValidationError) Error() string {
	return fmt.Sprintf("validation failed for field '%s': %s", ve.Field, ve.Message)
}

// ValidationErrors represents multiple validation errors
type ValidationErrors []ValidationError

// Error implements error interface
func (ves ValidationErrors) Error() string {
	if len(ves) == 0 {
		return "no validation errors"
	}
	if len(ves) == 1 {
		return ves[0].Error()
	}
	return fmt.Sprintf("%d validation errors occurred", len(ves))
}

// Add adds a validation error
func (ves *ValidationErrors) Add(field, message string, value interface{}) {
	*ves = append(*ves, ValidationError{
		Field:   field,
		Message: message,
		Value:   value,
	})
}

// HasErrors returns true if there are validation errors
func (ves ValidationErrors) HasErrors() bool {
	return len(ves) > 0
}

// Validator interface for model validation
type Validator interface {
	Validate() error
}

// BeforeCreateValidator interface for pre-create validation
type BeforeCreateValidator interface {
	ValidateBeforeCreate() error
}

// BeforeUpdateValidator interface for pre-update validation
type BeforeUpdateValidator interface {
	ValidateBeforeUpdate() error
}

// BeforeSaveValidator interface for pre-save validation
type BeforeSaveValidator interface {
	ValidateBeforeSave() error
}

// TableNamer interface for custom table names
type TableNamer interface {
	TableName() string
}

// ScopeApplier interface for applying query scopes
type ScopeApplier interface {
	ApplyScopes(db *gorm.DB) *gorm.DB
}

// DefaultScope applies default query conditions
func DefaultScope(db *gorm.DB) *gorm.DB {
	return db.Where("deleted_at IS NULL")
}

// WithDeletedScope includes soft deleted records
func WithDeletedScope(db *gorm.DB) *gorm.DB {
	return db.Unscoped()
}

// OnlyDeletedScope shows only soft deleted records
func OnlyDeletedScope(db *gorm.DB) *gorm.DB {
	return db.Unscoped().Where("deleted_at IS NOT NULL")
}

// OrderByCreatedAtDesc orders by created_at descending
func OrderByCreatedAtDesc(db *gorm.DB) *gorm.DB {
	return db.Order("created_at DESC")
}

// OrderByUpdatedAtDesc orders by updated_at descending
func OrderByUpdatedAtDesc(db *gorm.DB) *gorm.DB {
	return db.Order("updated_at DESC")
}

// LimitScope applies limit to query
func LimitScope(limit int) func(*gorm.DB) *gorm.DB {
	return func(db *gorm.DB) *gorm.DB {
		return db.Limit(limit)
	}
}

// OffsetScope applies offset to query
func OffsetScope(offset int) func(*gorm.DB) *gorm.DB {
	return func(db *gorm.DB) *gorm.DB {
		return db.Offset(offset)
	}
}

// PaginationScope applies pagination to query
func PaginationScope(page, pageSize int) func(*gorm.DB) *gorm.DB {
	return func(db *gorm.DB) *gorm.DB {
		offset := (page - 1) * pageSize
		return db.Offset(offset).Limit(pageSize)
	}
}

// CreatedBetweenScope filters by creation date range
func CreatedBetweenScope(start, end time.Time) func(*gorm.DB) *gorm.DB {
	return func(db *gorm.DB) *gorm.DB {
		return db.Where("created_at BETWEEN ? AND ?", start, end)
	}
}

// UpdatedBetweenScope filters by update date range
func UpdatedBetweenScope(start, end time.Time) func(*gorm.DB) *gorm.DB {
	return func(db *gorm.DB) *gorm.DB {
		return db.Where("updated_at BETWEEN ? AND ?", start, end)
	}
}

// CreatedByScope filters by creator
func CreatedByScope(userID uuid.UUID) func(*gorm.DB) *gorm.DB {
	return func(db *gorm.DB) *gorm.DB {
		return db.Where("created_by = ?", userID)
	}
}

// UpdatedByScope filters by updater
func UpdatedByScope(userID uuid.UUID) func(*gorm.DB) *gorm.DB {
	return func(db *gorm.DB) *gorm.DB {
		return db.Where("updated_by = ?", userID)
	}
}
