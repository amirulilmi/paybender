package entity

import (
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// RoleType represents the type of role
type RoleType string

const (
	RoleTypeSystem   RoleType = "system"
	RoleTypeBuiltIn  RoleType = "builtin"
	RoleTypeCustom   RoleType = "custom"
	RoleTypeTemplate RoleType = "template"
)

// RoleStatus represents the status of a role
type RoleStatus string

const (
	RoleStatusActive   RoleStatus = "active"
	RoleStatusInactive RoleStatus = "inactive"
	RoleStatusArchived RoleStatus = "archived"
	RoleStatusDraft    RoleStatus = "draft"
)

// RoleScope represents the scope of a role
type RoleScope string

const (
	RoleScopeGlobal       RoleScope = "global"
	RoleScopeOrganization RoleScope = "organization"
	RoleScopeProject      RoleScope = "project"
	RoleScopeResource     RoleScope = "resource"
)

// RoleMetadata represents additional metadata for a role
type RoleMetadata struct {
	Category    string            `json:"category" gorm:"size:100"`
	Tags        []string          `json:"tags" gorm:"serializer:json"`
	Attributes  map[string]string `json:"attributes" gorm:"serializer:json"`
	Constraints map[string]string `json:"constraints" gorm:"serializer:json"`
	Priority    int               `json:"priority" gorm:"default:0"`
	Weight      int               `json:"weight" gorm:"default:1"`
}

// Role represents a role entity in the RBAC system
type Role struct {
	*AuditableEntity

	// Core role fields
	Name        string `json:"name" gorm:"uniqueIndex;size:100;not null" validate:"required,min=2,max=100"`
	DisplayName string `json:"display_name" gorm:"size:200" validate:"max=200"`
	Description string `json:"description" gorm:"type:text" validate:"max=1000"`

	// Role classification
	Type   RoleType   `json:"type" gorm:"size:20;default:'custom'" validate:"required,oneof=system builtin custom template"`
	Status RoleStatus `json:"status" gorm:"size:20;default:'active'" validate:"required,oneof=active inactive archived draft"`
	Scope  RoleScope  `json:"scope" gorm:"size:20;default:'global'" validate:"required,oneof=global organization project resource"`

	// Role hierarchy and inheritance
	ParentID     *uuid.UUID `json:"parent_id" gorm:"index"`
	Parent       *Role      `json:"parent,omitempty" gorm:"foreignKey:ParentID;constraint:OnDelete:SET NULL"`
	Children     []Role     `json:"children,omitempty" gorm:"foreignKey:ParentID;constraint:OnDelete:SET NULL"`
	InheritsFrom []Role     `json:"inherits_from,omitempty" gorm:"many2many:role_inheritance;joinForeignKey:role_id;joinReferences:inherits_from_id;constraint:OnDelete:CASCADE"`

	// Role metadata
	Metadata RoleMetadata `json:"metadata" gorm:"embedded;embeddedPrefix:meta_"`

	// Permissions and access control
	Permissions []Permission `json:"permissions" gorm:"many2many:role_permissions;constraint:OnDelete:CASCADE"`

	// Usage tracking
	UsageCount  int        `json:"usage_count" gorm:"default:0"`
	LastUsedAt  *time.Time `json:"last_used_at"`
	IsDefault   bool       `json:"is_default" gorm:"default:false"`
	IsSystem    bool       `json:"is_system" gorm:"default:false"`
	IsImmutable bool       `json:"is_immutable" gorm:"default:false"`
	IsTemplate  bool       `json:"is_template" gorm:"default:false"`

	// Validity and expiration
	ValidFrom  *time.Time `json:"valid_from"`
	ValidUntil *time.Time `json:"valid_until"`

	// Relationships
	Users []User `json:"-" gorm:"many2many:user_roles;constraint:OnDelete:CASCADE"`

	// Soft delete support
	DeletedAt gorm.DeletedAt `json:"-" gorm:"index" swaggerignore:"true"`
}

// TableName returns the table name for the Role entity
func (r *Role) TableName() string {
	return "roles"
}

// BeforeCreate is a GORM hook that runs before creating a role
func (r *Role) BeforeCreate(tx *gorm.DB) error {
	if err := r.AuditableEntity.BeforeCreate(tx); err != nil {
		return err
	}

	// Set default values
	if r.Type == "" {
		r.Type = RoleTypeCustom
	}
	if r.Status == "" {
		r.Status = RoleStatusActive
	}
	if r.Scope == "" {
		r.Scope = RoleScopeGlobal
	}

	// Normalize name
	r.Name = strings.ToLower(strings.TrimSpace(r.Name))

	// Set display name if not provided
	if r.DisplayName == "" {
		r.DisplayName = r.formatDisplayName()
	}

	// Initialize metadata if not set
	if r.Metadata.Attributes == nil {
		r.Metadata.Attributes = make(map[string]string)
	}
	if r.Metadata.Constraints == nil {
		r.Metadata.Constraints = make(map[string]string)
	}
	if r.Metadata.Tags == nil {
		r.Metadata.Tags = make([]string, 0)
	}
	if r.Metadata.Weight == 0 {
		r.Metadata.Weight = 1
	}

	// Set system flags based on type
	if r.Type == RoleTypeSystem {
		r.IsSystem = true
		r.IsImmutable = true
	}
	if r.Type == RoleTypeTemplate {
		r.IsTemplate = true
	}

	return nil
}

// BeforeUpdate is a GORM hook that runs before updating a role
func (r *Role) BeforeUpdate(tx *gorm.DB) error {
	if err := r.AuditableEntity.BeforeUpdate(tx); err != nil {
		return err
	}

	// Prevent modification of immutable roles
	if r.IsImmutable {
		return fmt.Errorf("cannot modify immutable role: %s", r.Name)
	}

	// Normalize name
	r.Name = strings.ToLower(strings.TrimSpace(r.Name))

	// Update display name if not explicitly set
	if r.DisplayName == "" || r.DisplayName == r.formatDisplayName() {
		r.DisplayName = r.formatDisplayName()
	}

	return nil
}

// formatDisplayName formats the display name from the role name
func (r *Role) formatDisplayName() string {
	parts := strings.Split(r.Name, "_")
	for i, part := range parts {
		parts[i] = strings.Title(strings.ToLower(part))
	}
	return strings.Join(parts, " ")
}

// Status and validation methods

// IsActive checks if the role is active
func (r *Role) IsActive() bool {
	return r.Status == RoleStatusActive
}

// IsValid checks if the role is currently valid
func (r *Role) IsValid() bool {
	if !r.IsActive() {
		return false
	}

	now := time.Now()

	// Check validity period
	if r.ValidFrom != nil && now.Before(*r.ValidFrom) {
		return false
	}
	if r.ValidUntil != nil && now.After(*r.ValidUntil) {
		return false
	}

	return true
}

// IsExpired checks if the role has expired
func (r *Role) IsExpired() bool {
	if r.ValidUntil == nil {
		return false
	}
	return time.Now().After(*r.ValidUntil)
}

// CanBeAssigned checks if the role can be assigned to users
func (r *Role) CanBeAssigned() bool {
	return r.IsValid() && !r.IsTemplate && !r.IsSystem
}

// CanBeModified checks if the role can be modified
func (r *Role) CanBeModified() bool {
	return !r.IsImmutable && !r.IsSystem
}

// CanBeDeleted checks if the role can be deleted
func (r *Role) CanBeDeleted() bool {
	return r.CanBeModified() && r.UsageCount == 0 && !r.IsDefault
}

// Activation and deactivation methods

// Activate activates the role
func (r *Role) Activate() error {
	if !r.CanBeModified() {
		return fmt.Errorf("cannot activate immutable role: %s", r.Name)
	}
	r.Status = RoleStatusActive
	return nil
}

// Deactivate deactivates the role
func (r *Role) Deactivate() error {
	if !r.CanBeModified() {
		return fmt.Errorf("cannot deactivate immutable role: %s", r.Name)
	}
	if r.IsDefault {
		return fmt.Errorf("cannot deactivate default role: %s", r.Name)
	}
	r.Status = RoleStatusInactive
	return nil
}

// Archive archives the role
func (r *Role) Archive() error {
	if !r.CanBeModified() {
		return fmt.Errorf("cannot archive immutable role: %s", r.Name)
	}
	if r.IsDefault {
		return fmt.Errorf("cannot archive default role: %s", r.Name)
	}
	r.Status = RoleStatusArchived
	return nil
}

// Permission management methods

// HasPermission checks if the role has a specific permission
func (r *Role) HasPermission(permissionName string) bool {
	// Check direct permissions
	for _, permission := range r.Permissions {
		if permission.Name == permissionName {
			return true
		}
	}

	// Check inherited permissions
	for _, inheritedRole := range r.InheritsFrom {
		if inheritedRole.HasPermission(permissionName) {
			return true
		}
	}

	// Check parent permissions
	if r.Parent != nil {
		return r.Parent.HasPermission(permissionName)
	}

	return false
}

// HasAnyPermission checks if the role has any of the specified permissions
func (r *Role) HasAnyPermission(permissionNames ...string) bool {
	for _, permissionName := range permissionNames {
		if r.HasPermission(permissionName) {
			return true
		}
	}
	return false
}

// HasAllPermissions checks if the role has all of the specified permissions
func (r *Role) HasAllPermissions(permissionNames ...string) bool {
	for _, permissionName := range permissionNames {
		if !r.HasPermission(permissionName) {
			return false
		}
	}
	return true
}

// GetAllPermissions returns all permissions (direct + inherited + parent)
func (r *Role) GetAllPermissions() []Permission {
	permissionMap := make(map[string]Permission)

	// Add direct permissions
	for _, permission := range r.Permissions {
		permissionMap[permission.Name] = permission
	}

	// Add inherited permissions
	for _, inheritedRole := range r.InheritsFrom {
		for _, permission := range inheritedRole.GetAllPermissions() {
			permissionMap[permission.Name] = permission
		}
	}

	// Add parent permissions
	if r.Parent != nil {
		for _, permission := range r.Parent.GetAllPermissions() {
			permissionMap[permission.Name] = permission
		}
	}

	permissions := make([]Permission, 0, len(permissionMap))
	for _, permission := range permissionMap {
		permissions = append(permissions, permission)
	}

	return permissions
}

// GetPermissionNames returns a slice of permission names (direct + inherited + parent)
func (r *Role) GetPermissionNames() []string {
	permissionMap := make(map[string]bool)

	// Add direct permissions
	for _, permission := range r.Permissions {
		permissionMap[permission.Name] = true
	}

	// Add inherited permissions
	for _, inheritedRole := range r.InheritsFrom {
		for _, permissionName := range inheritedRole.GetPermissionNames() {
			permissionMap[permissionName] = true
		}
	}

	// Add parent permissions
	if r.Parent != nil {
		for _, permissionName := range r.Parent.GetPermissionNames() {
			permissionMap[permissionName] = true
		}
	}

	permissions := make([]string, 0, len(permissionMap))
	for permission := range permissionMap {
		permissions = append(permissions, permission)
	}

	return permissions
}

// Hierarchy methods

// GetAncestors returns all ancestor roles in the hierarchy
func (r *Role) GetAncestors() []Role {
	var ancestors []Role
	current := r.Parent

	for current != nil {
		ancestors = append(ancestors, *current)
		current = current.Parent
	}

	return ancestors
}

// GetDescendants returns all descendant roles in the hierarchy
func (r *Role) GetDescendants() []Role {
	var descendants []Role

	for _, child := range r.Children {
		descendants = append(descendants, child)
		descendants = append(descendants, child.GetDescendants()...)
	}

	return descendants
}

// IsAncestorOf checks if this role is an ancestor of the given role
func (r *Role) IsAncestorOf(role *Role) bool {
	if role == nil {
		return false
	}

	current := role.Parent
	for current != nil {
		if current.ID == r.ID {
			return true
		}
		current = current.Parent
	}

	return false
}

// IsDescendantOf checks if this role is a descendant of the given role
func (r *Role) IsDescendantOf(role *Role) bool {
	if role == nil {
		return false
	}
	return role.IsAncestorOf(r)
}

// GetLevel returns the level of the role in the hierarchy (0 = root)
func (r *Role) GetLevel() int {
	level := 0
	current := r.Parent

	for current != nil {
		level++
		current = current.Parent
	}

	return level
}

// Usage tracking methods

// IncrementUsage increments the usage count
func (r *Role) IncrementUsage() {
	r.UsageCount++
	now := time.Now()
	r.LastUsedAt = &now
}

// DecrementUsage decrements the usage count
func (r *Role) DecrementUsage() {
	if r.UsageCount > 0 {
		r.UsageCount--
	}
}

// ResetUsage resets the usage count
func (r *Role) ResetUsage() {
	r.UsageCount = 0
	r.LastUsedAt = nil
}

// Metadata management methods

// AddTag adds a tag to the role
func (r *Role) AddTag(tag string) {
	tag = strings.TrimSpace(tag)
	if tag == "" {
		return
	}

	// Check if tag already exists
	for _, existingTag := range r.Metadata.Tags {
		if existingTag == tag {
			return
		}
	}

	r.Metadata.Tags = append(r.Metadata.Tags, tag)
}

// RemoveTag removes a tag from the role
func (r *Role) RemoveTag(tag string) {
	for i, existingTag := range r.Metadata.Tags {
		if existingTag == tag {
			r.Metadata.Tags = append(r.Metadata.Tags[:i], r.Metadata.Tags[i+1:]...)
			return
		}
	}
}

// HasTag checks if the role has a specific tag
func (r *Role) HasTag(tag string) bool {
	for _, existingTag := range r.Metadata.Tags {
		if existingTag == tag {
			return true
		}
	}
	return false
}

// SetAttribute sets a metadata attribute
func (r *Role) SetAttribute(key, value string) {
	if r.Metadata.Attributes == nil {
		r.Metadata.Attributes = make(map[string]string)
	}
	r.Metadata.Attributes[key] = value
}

// GetAttribute gets a metadata attribute
func (r *Role) GetAttribute(key string) (string, bool) {
	if r.Metadata.Attributes == nil {
		return "", false
	}
	value, exists := r.Metadata.Attributes[key]
	return value, exists
}

// RemoveAttribute removes a metadata attribute
func (r *Role) RemoveAttribute(key string) {
	if r.Metadata.Attributes != nil {
		delete(r.Metadata.Attributes, key)
	}
}

// SetConstraint sets a constraint
func (r *Role) SetConstraint(key, value string) {
	if r.Metadata.Constraints == nil {
		r.Metadata.Constraints = make(map[string]string)
	}
	r.Metadata.Constraints[key] = value
}

// GetConstraint gets a constraint
func (r *Role) GetConstraint(key string) (string, bool) {
	if r.Metadata.Constraints == nil {
		return "", false
	}
	value, exists := r.Metadata.Constraints[key]
	return value, exists
}

// RemoveConstraint removes a constraint
func (r *Role) RemoveConstraint(key string) {
	if r.Metadata.Constraints != nil {
		delete(r.Metadata.Constraints, key)
	}
}

// Validity period methods

// SetValidityPeriod sets the validity period for the role
func (r *Role) SetValidityPeriod(from, until *time.Time) error {
	if from != nil && until != nil && from.After(*until) {
		return fmt.Errorf("validity start time cannot be after end time")
	}

	r.ValidFrom = from
	r.ValidUntil = until
	return nil
}

// ExtendValidity extends the validity period
func (r *Role) ExtendValidity(duration time.Duration) {
	if r.ValidUntil == nil {
		now := time.Now()
		extended := now.Add(duration)
		r.ValidUntil = &extended
	} else {
		extended := r.ValidUntil.Add(duration)
		r.ValidUntil = &extended
	}
}

// ClearValidityPeriod removes the validity period constraints
func (r *Role) ClearValidityPeriod() {
	r.ValidFrom = nil
	r.ValidUntil = nil
}

// Template methods

// CreateFromTemplate creates a new role from this template
func (r *Role) CreateFromTemplate(name, displayName string) (*Role, error) {
	if !r.IsTemplate {
		return nil, fmt.Errorf("role %s is not a template", r.Name)
	}

	newRole := &Role{
		Name:        name,
		DisplayName: displayName,
		Description: r.Description,
		Type:        RoleTypeCustom,
		Status:      RoleStatusDraft,
		Scope:       r.Scope,
		Metadata:    r.Metadata,
		Permissions: r.Permissions,
		IsTemplate:  false,
	}

	// Copy metadata but reset usage tracking
	newRole.Metadata.Priority = r.Metadata.Priority
	newRole.Metadata.Weight = r.Metadata.Weight
	newRole.Metadata.Category = r.Metadata.Category

	// Copy tags
	if len(r.Metadata.Tags) > 0 {
		newRole.Metadata.Tags = make([]string, len(r.Metadata.Tags))
		copy(newRole.Metadata.Tags, r.Metadata.Tags)
	}

	// Copy attributes
	if len(r.Metadata.Attributes) > 0 {
		newRole.Metadata.Attributes = make(map[string]string)
		for k, v := range r.Metadata.Attributes {
			newRole.Metadata.Attributes[k] = v
		}
	}

	// Copy constraints
	if len(r.Metadata.Constraints) > 0 {
		newRole.Metadata.Constraints = make(map[string]string)
		for k, v := range r.Metadata.Constraints {
			newRole.Metadata.Constraints[k] = v
		}
	}

	return newRole, nil
}

// Utility methods

// Clone creates a deep copy of the role
func (r *Role) Clone() *Role {
	clone := &Role{
		Name:        r.Name + "_copy",
		DisplayName: r.DisplayName + " (Copy)",
		Description: r.Description,
		Type:        RoleTypeCustom,
		Status:      RoleStatusDraft,
		Scope:       r.Scope,
		Metadata:    r.Metadata,
		Permissions: r.Permissions,
	}

	// Reset system flags
	clone.IsSystem = false
	clone.IsImmutable = false
	clone.IsDefault = false
	clone.IsTemplate = false

	return clone
}

// ToMap converts the role to a map for JSON serialization
func (r *Role) ToMap() map[string]interface{} {
	return map[string]interface{}{
		"id":           r.ID,
		"name":         r.Name,
		"display_name": r.DisplayName,
		"description":  r.Description,
		"type":         r.Type,
		"status":       r.Status,
		"scope":        r.Scope,
		"parent_id":    r.ParentID,
		"metadata":     r.Metadata,
		"usage_count":  r.UsageCount,
		"last_used_at": r.LastUsedAt,
		"is_default":   r.IsDefault,
		"is_system":    r.IsSystem,
		"is_immutable": r.IsImmutable,
		"is_template":  r.IsTemplate,
		"valid_from":   r.ValidFrom,
		"valid_until":  r.ValidUntil,
		"created_at":   r.CreatedAt,
		"updated_at":   r.UpdatedAt,
		"permissions":  r.GetPermissionNames(),
		"level":        r.GetLevel(),
	}
}

// ToSummaryMap converts the role to a summary map (minimal information)
func (r *Role) ToSummaryMap() map[string]interface{} {
	return map[string]interface{}{
		"id":           r.ID,
		"name":         r.Name,
		"display_name": r.DisplayName,
		"type":         r.Type,
		"status":       r.Status,
		"scope":        r.Scope,
		"is_system":    r.IsSystem,
		"is_default":   r.IsDefault,
		"created_at":   r.CreatedAt,
	}
}

// Validation methods

// Validate validates the role entity
func (r *Role) Validate() error {
	if r.Name == "" {
		return fmt.Errorf("role name is required")
	}
	if len(r.Name) < 2 || len(r.Name) > 100 {
		return fmt.Errorf("role name must be between 2 and 100 characters")
	}
	if len(r.DisplayName) > 200 {
		return fmt.Errorf("role display name must not exceed 200 characters")
	}
	if len(r.Description) > 1000 {
		return fmt.Errorf("role description must not exceed 1000 characters")
	}

	// Validate validity period
	if r.ValidFrom != nil && r.ValidUntil != nil && r.ValidFrom.After(*r.ValidUntil) {
		return fmt.Errorf("validity start time cannot be after end time")
	}

	// Validate hierarchy (prevent circular references)
	if r.ParentID != nil && *r.ParentID == r.ID {
		return fmt.Errorf("role cannot be its own parent")
	}

	return nil
}

// Interfaces for contract adherence

// RoleInterface defines the contract for role entities
type RoleInterface interface {
	// Status and validation methods
	IsActive() bool
	IsValid() bool
	IsExpired() bool
	CanBeAssigned() bool
	CanBeModified() bool
	CanBeDeleted() bool

	// Activation and deactivation methods
	Activate() error
	Deactivate() error
	Archive() error

	// Permission management methods
	HasPermission(permissionName string) bool
	HasAnyPermission(permissionNames ...string) bool
	HasAllPermissions(permissionNames ...string) bool
	GetAllPermissions() []Permission
	GetPermissionNames() []string

	// Hierarchy methods
	GetAncestors() []Role
	GetDescendants() []Role
	IsAncestorOf(role *Role) bool
	IsDescendantOf(role *Role) bool
	GetLevel() int

	// Usage tracking methods
	IncrementUsage()
	DecrementUsage()
	ResetUsage()

	// Metadata management methods
	AddTag(tag string)
	RemoveTag(tag string)
	HasTag(tag string) bool
	SetAttribute(key, value string)
	GetAttribute(key string) (string, bool)
	RemoveAttribute(key string)
	SetConstraint(key, value string)
	GetConstraint(key string) (string, bool)
	RemoveConstraint(key string)

	// Validity period methods
	SetValidityPeriod(from, until *time.Time) error
	ExtendValidity(duration time.Duration)
	ClearValidityPeriod()

	// Template methods
	CreateFromTemplate(name, displayName string) (*Role, error)

	// Utility methods
	Clone() *Role
	ToMap() map[string]interface{}
	ToSummaryMap() map[string]interface{}
	Validate() error
}

// Ensure interface is implemented
var _ RoleInterface = (*Role)(nil)
