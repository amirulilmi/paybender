package entity

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// BaseEntity represents the common fields for all domain entities
// It provides audit trail capabilities and soft delete functionality
type BaseEntity struct {
	// ID is the unique identifier for the entity
	ID uuid.UUID `json:"id" gorm:"type:uuid;primary_key;default:gen_random_uuid()" validate:"required"`

	// CreatedAt tracks when the entity was first created
	CreatedAt time.Time `json:"created_at" gorm:"not null;default:CURRENT_TIMESTAMP" validate:"required"`

	// UpdatedAt tracks when the entity was last modified
	UpdatedAt time.Time `json:"updated_at" gorm:"not null;default:CURRENT_TIMESTAMP" validate:"required"`

	// DeletedAt enables soft delete functionality
	// When set, the entity is considered deleted but remains in the database
	DeletedAt gorm.DeletedAt `json:"deleted_at,omitempty" gorm:"index" swaggerignore:"true"`
}

// BeforeCreate is a GORM hook that runs before creating a new entity
// It ensures proper initialization of timestamps and UUID
func (b *BaseEntity) BeforeCreate(tx *gorm.DB) error {
	if b.ID == uuid.Nil {
		b.ID = uuid.New()
	}

	now := time.Now().UTC()
	if b.CreatedAt.IsZero() {
		b.CreatedAt = now
	}
	if b.UpdatedAt.IsZero() {
		b.UpdatedAt = now
	}

	return nil
}

// BeforeUpdate is a GORM hook that runs before updating an entity
// It ensures the UpdatedAt timestamp is properly maintained
func (b *BaseEntity) BeforeUpdate(tx *gorm.DB) error {
	b.UpdatedAt = time.Now().UTC()
	return nil
}

// IsDeleted checks if the entity has been soft deleted
func (b *BaseEntity) IsDeleted() bool {
	return b.DeletedAt.Valid
}

// GetID returns the entity's unique identifier
func (b *BaseEntity) GetID() uuid.UUID {
	return b.ID
}

// GetCreatedAt returns when the entity was created
func (b *BaseEntity) GetCreatedAt() time.Time {
	return b.CreatedAt
}

// GetUpdatedAt returns when the entity was last updated
func (b *BaseEntity) GetUpdatedAt() time.Time {
	return b.UpdatedAt
}

// GetDeletedAt returns when the entity was deleted (if applicable)
func (b *BaseEntity) GetDeletedAt() *time.Time {
	if b.DeletedAt.Valid {
		return &b.DeletedAt.Time
	}
	return nil
}

// SetID sets the entity's unique identifier
// This should only be used in specific scenarios like data migration
func (b *BaseEntity) SetID(id uuid.UUID) {
	b.ID = id
}

// Touch updates the UpdatedAt timestamp without modifying other fields
func (b *BaseEntity) Touch() {
	b.UpdatedAt = time.Now().UTC()
}

// EntityInterface defines the contract that all domain entities must implement
type EntityInterface interface {
	GetID() uuid.UUID
	GetCreatedAt() time.Time
	GetUpdatedAt() time.Time
	GetDeletedAt() *time.Time
	IsDeleted() bool
	Touch()
}

// Ensure BaseEntity implements EntityInterface
var _ EntityInterface = (*BaseEntity)(nil)

// AuditableEntity extends BaseEntity with additional audit fields
// Use this for entities that require detailed audit trails
type AuditableEntity struct {
	BaseEntity

	// CreatedBy tracks which user created the entity
	CreatedBy *uuid.UUID `json:"created_by,omitempty" gorm:"type:uuid;index"`

	// UpdatedBy tracks which user last updated the entity
	UpdatedBy *uuid.UUID `json:"updated_by,omitempty" gorm:"type:uuid;index"`

	// DeletedBy tracks which user deleted the entity
	DeletedBy *uuid.UUID `json:"deleted_by,omitempty" gorm:"type:uuid;index"`

	// Version provides optimistic locking support
	Version int64 `json:"version" gorm:"not null;default:1" validate:"min=1"`
}

// BeforeUpdate extends the base BeforeUpdate to handle version increment
func (a *AuditableEntity) BeforeUpdate(tx *gorm.DB) error {
	// Call parent BeforeUpdate
	if err := a.BaseEntity.BeforeUpdate(tx); err != nil {
		return err
	}

	// Increment version for optimistic locking
	a.Version++

	return nil
}

// SetCreatedBy sets the user who created this entity
func (a *AuditableEntity) SetCreatedBy(userID uuid.UUID) {
	a.CreatedBy = &userID
}

// SetUpdatedBy sets the user who last updated this entity
func (a *AuditableEntity) SetUpdatedBy(userID uuid.UUID) {
	a.UpdatedBy = &userID
}

// SetDeletedBy sets the user who deleted this entity
func (a *AuditableEntity) SetDeletedBy(userID uuid.UUID) {
	a.DeletedBy = &userID
}

// GetCreatedBy returns the user who created this entity
func (a *AuditableEntity) GetCreatedBy() *uuid.UUID {
	return a.CreatedBy
}

// GetUpdatedBy returns the user who last updated this entity
func (a *AuditableEntity) GetUpdatedBy() *uuid.UUID {
	return a.UpdatedBy
}

// GetDeletedBy returns the user who deleted this entity
func (a *AuditableEntity) GetDeletedBy() *uuid.UUID {
	return a.DeletedBy
}

// GetVersion returns the current version for optimistic locking
func (a *AuditableEntity) GetVersion() int64 {
	return a.Version
}

// AuditableEntityInterface extends EntityInterface with audit capabilities
type AuditableEntityInterface interface {
	EntityInterface
	GetCreatedBy() *uuid.UUID
	GetUpdatedBy() *uuid.UUID
	GetDeletedBy() *uuid.UUID
	GetVersion() int64
	SetCreatedBy(uuid.UUID)
	SetUpdatedBy(uuid.UUID)
	SetDeletedBy(uuid.UUID)
}

// Ensure AuditableEntity implements AuditableEntityInterface
var _ AuditableEntityInterface = (*AuditableEntity)(nil)
