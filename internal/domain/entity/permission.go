package entity

import (
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// PermissionType represents the type of permission
type PermissionType string

const (
	PermissionTypeSystem   PermissionType = "system"
	PermissionTypeBuiltIn  PermissionType = "builtin"
	PermissionTypeCustom   PermissionType = "custom"
	PermissionTypeResource PermissionType = "resource"
)

// PermissionStatus represents the status of a permission
type PermissionStatus string

const (
	PermissionStatusActive   PermissionStatus = "active"
	PermissionStatusInactive PermissionStatus = "inactive"
	PermissionStatusArchived PermissionStatus = "archived"
	PermissionStatusDraft    PermissionStatus = "draft"
)

// PermissionScope represents the scope of a permission
type PermissionScope string

const (
	PermissionScopeGlobal       PermissionScope = "global"
	PermissionScopeOrganization PermissionScope = "organization"
	PermissionScopeProject      PermissionScope = "project"
	PermissionScopeResource     PermissionScope = "resource"
	PermissionScopeUser         PermissionScope = "user"
)

// PermissionAction represents the action type of a permission
type PermissionAction string

const (
	PermissionActionCreate  PermissionAction = "create"
	PermissionActionRead    PermissionAction = "read"
	PermissionActionUpdate  PermissionAction = "update"
	PermissionActionDelete  PermissionAction = "delete"
	PermissionActionList    PermissionAction = "list"
	PermissionActionExecute PermissionAction = "execute"
	PermissionActionManage  PermissionAction = "manage"
	PermissionActionAdmin   PermissionAction = "admin"
)

// PermissionResource represents the resource type of a permission
type PermissionResource string

const (
	PermissionResourceUser         PermissionResource = "user"
	PermissionResourceRole         PermissionResource = "role"
	PermissionResourcePermission   PermissionResource = "permission"
	PermissionResourceAuditLog     PermissionResource = "audit_log"
	PermissionResourceSystem       PermissionResource = "system"
	PermissionResourceOrganization PermissionResource = "organization"
	PermissionResourceProject      PermissionResource = "project"
	PermissionResourceFile         PermissionResource = "file"
	PermissionResourceReport       PermissionResource = "report"
	PermissionResourceSetting      PermissionResource = "setting"
)

// PermissionCondition represents conditions for permission evaluation
type PermissionCondition struct {
	Field    string      `json:"field"`
	Operator string      `json:"operator"`
	Value    interface{} `json:"value"`
}

// PermissionConstraint represents constraints for permission usage
type PermissionConstraint struct {
	Type       string                 `json:"type"`
	Conditions []PermissionCondition  `json:"conditions"`
	TimeWindow *time.Duration         `json:"time_window,omitempty"`
	MaxUsage   *int                   `json:"max_usage,omitempty"`
	Attributes map[string]interface{} `json:"attributes,omitempty"`
}

// PermissionMetadata represents additional metadata for a permission
type PermissionMetadata struct {
	Category     string                 `json:"category" gorm:"size:100"`
	Tags         []string               `json:"tags" gorm:"serializer:json"`
	Attributes   map[string]string      `json:"attributes" gorm:"serializer:json"`
	Constraints  []PermissionConstraint `json:"constraints" gorm:"serializer:json"`
	Dependencies []string               `json:"dependencies" gorm:"serializer:json"`
	Conflicts    []string               `json:"conflicts" gorm:"serializer:json"`
	Priority     int                    `json:"priority" gorm:"default:0"`
	Weight       int                    `json:"weight" gorm:"default:1"`
	RiskLevel    string                 `json:"risk_level" gorm:"size:20;default:'low'"`
}

// Permission represents a permission entity in the RBAC system
type Permission struct {
	*AuditableEntity

	// Core permission fields
	Name        string `json:"name" gorm:"uniqueIndex;size:200;not null" validate:"required,min=2,max=200"`
	DisplayName string `json:"display_name" gorm:"size:200" validate:"max=200"`
	Description string `json:"description" gorm:"type:text" validate:"max=1000"`

	// Permission classification
	Type     PermissionType     `json:"type" gorm:"size:20;default:'custom'" validate:"required,oneof=system builtin custom resource"`
	Status   PermissionStatus   `json:"status" gorm:"size:20;default:'active'" validate:"required,oneof=active inactive archived draft"`
	Scope    PermissionScope    `json:"scope" gorm:"size:20;default:'global'" validate:"required,oneof=global organization project resource user"`
	Action   PermissionAction   `json:"action" gorm:"size:20;not null" validate:"required,oneof=create read update delete list execute manage admin"`
	Resource PermissionResource `json:"resource" gorm:"size:50;not null" validate:"required"`

	// Permission hierarchy and grouping
	ParentID *uuid.UUID   `json:"parent_id" gorm:"type:uuid;index"`
	Parent   *Permission  `json:"parent,omitempty" gorm:"foreignKey:ParentID;constraint:OnDelete:SET NULL"`
	Children []Permission `json:"children,omitempty" gorm:"foreignKey:ParentID;constraint:OnDelete:SET NULL"`

	// Permission metadata
	Metadata PermissionMetadata `json:"metadata" gorm:"embedded;embeddedPrefix:meta_"`

	// Usage tracking
	UsageCount  int        `json:"usage_count" gorm:"default:0"`
	LastUsedAt  *time.Time `json:"last_used_at"`
	IsSystem    bool       `json:"is_system" gorm:"default:false"`
	IsImmutable bool       `json:"is_immutable" gorm:"default:false"`
	IsDefault   bool       `json:"is_default" gorm:"default:false"`
	IsWildcard  bool       `json:"is_wildcard" gorm:"default:false"`

	// Validity and expiration
	ValidFrom  *time.Time `json:"valid_from"`
	ValidUntil *time.Time `json:"valid_until"`

	// Relationships
	Roles []Role `json:"-" gorm:"many2many:role_permissions;constraint:OnDelete:CASCADE"`
	Users []User `json:"-" gorm:"many2many:user_permissions;constraint:OnDelete:CASCADE"`

	// Soft delete support
	DeletedAt gorm.DeletedAt `json:"-" gorm:"index" swaggerignore:"true"`
}

// TableName returns the table name for the Permission entity
func (p *Permission) TableName() string {
	return "permissions"
}

// BeforeCreate is a GORM hook that runs before creating a permission
func (p *Permission) BeforeCreate(tx *gorm.DB) error {
	if err := p.AuditableEntity.BeforeCreate(tx); err != nil {
		return err
	}

	// Set default values
	if p.Type == "" {
		p.Type = PermissionTypeCustom
	}
	if p.Status == "" {
		p.Status = PermissionStatusActive
	}
	if p.Scope == "" {
		p.Scope = PermissionScopeGlobal
	}

	// Normalize name
	p.Name = strings.ToLower(strings.TrimSpace(p.Name))

	// Generate name if not provided (action:resource format)
	if p.Name == "" {
		p.Name = fmt.Sprintf("%s:%s", p.Action, p.Resource)
	}

	// Set display name if not provided
	if p.DisplayName == "" {
		p.DisplayName = p.formatDisplayName()
	}

	// Initialize metadata if not set
	if p.Metadata.Attributes == nil {
		p.Metadata.Attributes = make(map[string]string)
	}
	if p.Metadata.Tags == nil {
		p.Metadata.Tags = make([]string, 0)
	}
	if p.Metadata.Dependencies == nil {
		p.Metadata.Dependencies = make([]string, 0)
	}
	if p.Metadata.Conflicts == nil {
		p.Metadata.Conflicts = make([]string, 0)
	}
	if p.Metadata.Constraints == nil {
		p.Metadata.Constraints = make([]PermissionConstraint, 0)
	}
	if p.Metadata.Weight == 0 {
		p.Metadata.Weight = 1
	}
	if p.Metadata.RiskLevel == "" {
		p.Metadata.RiskLevel = "low"
	}

	// Set system flags based on type
	if p.Type == PermissionTypeSystem {
		p.IsSystem = true
		p.IsImmutable = true
	}

	// Set wildcard flag for admin permissions
	if p.Action == PermissionActionAdmin || p.Action == PermissionActionManage {
		p.IsWildcard = true
	}

	return nil
}

// BeforeUpdate is a GORM hook that runs before updating a permission
func (p *Permission) BeforeUpdate(tx *gorm.DB) error {
	if err := p.AuditableEntity.BeforeUpdate(tx); err != nil {
		return err
	}

	// Prevent modification of immutable permissions
	if p.IsImmutable {
		return fmt.Errorf("cannot modify immutable permission: %s", p.Name)
	}

	// Normalize name
	p.Name = strings.ToLower(strings.TrimSpace(p.Name))

	// Update display name if not explicitly set
	if p.DisplayName == "" || p.DisplayName == p.formatDisplayName() {
		p.DisplayName = p.formatDisplayName()
	}

	return nil
}

// formatDisplayName formats the display name from the permission components
func (p *Permission) formatDisplayName() string {
	action := strings.Title(strings.ToLower(string(p.Action)))
	resource := strings.Title(strings.ToLower(string(p.Resource)))
	return fmt.Sprintf("%s %s", action, resource)
}

// Status and validation methods

// IsActive checks if the permission is active
func (p *Permission) IsActive() bool {
	return p.Status == PermissionStatusActive
}

// IsValid checks if the permission is currently valid
func (p *Permission) IsValid() bool {
	if !p.IsActive() {
		return false
	}

	now := time.Now()

	// Check validity period
	if p.ValidFrom != nil && now.Before(*p.ValidFrom) {
		return false
	}
	if p.ValidUntil != nil && now.After(*p.ValidUntil) {
		return false
	}

	return true
}

// IsExpired checks if the permission has expired
func (p *Permission) IsExpired() bool {
	if p.ValidUntil == nil {
		return false
	}
	return time.Now().After(*p.ValidUntil)
}

// CanBeAssigned checks if the permission can be assigned to roles/users
func (p *Permission) CanBeAssigned() bool {
	return p.IsValid() && !p.IsSystem
}

// CanBeModified checks if the permission can be modified
func (p *Permission) CanBeModified() bool {
	return !p.IsImmutable && !p.IsSystem
}

// CanBeDeleted checks if the permission can be deleted
func (p *Permission) CanBeDeleted() bool {
	return p.CanBeModified() && p.UsageCount == 0 && !p.IsDefault
}

// Activation and deactivation methods

// Activate activates the permission
func (p *Permission) Activate() error {
	if !p.CanBeModified() {
		return fmt.Errorf("cannot activate immutable permission: %s", p.Name)
	}
	p.Status = PermissionStatusActive
	return nil
}

// Deactivate deactivates the permission
func (p *Permission) Deactivate() error {
	if !p.CanBeModified() {
		return fmt.Errorf("cannot deactivate immutable permission: %s", p.Name)
	}
	if p.IsDefault {
		return fmt.Errorf("cannot deactivate default permission: %s", p.Name)
	}
	p.Status = PermissionStatusInactive
	return nil
}

// Archive archives the permission
func (p *Permission) Archive() error {
	if !p.CanBeModified() {
		return fmt.Errorf("cannot archive immutable permission: %s", p.Name)
	}
	if p.IsDefault {
		return fmt.Errorf("cannot archive default permission: %s", p.Name)
	}
	p.Status = PermissionStatusArchived
	return nil
}

// Permission matching and evaluation methods

// Matches checks if this permission matches the given action and resource
func (p *Permission) Matches(action PermissionAction, resource PermissionResource) bool {
	if !p.IsValid() {
		return false
	}

	// Wildcard permissions (admin/manage) match everything
	if p.IsWildcard {
		return true
	}

	// Exact match
	if p.Action == action && p.Resource == resource {
		return true
	}

	// Admin action matches all actions on the same resource
	if p.Action == PermissionActionAdmin && p.Resource == resource {
		return true
	}

	// Manage action matches CRUD actions on the same resource
	if p.Action == PermissionActionManage && p.Resource == resource {
		manageActions := []PermissionAction{
			PermissionActionCreate,
			PermissionActionRead,
			PermissionActionUpdate,
			PermissionActionDelete,
			PermissionActionList,
		}
		for _, manageAction := range manageActions {
			if action == manageAction {
				return true
			}
		}
	}

	return false
}

// MatchesString checks if this permission matches the given permission string (action:resource)
func (p *Permission) MatchesString(permissionString string) bool {
	parts := strings.Split(permissionString, ":")
	if len(parts) != 2 {
		return false
	}

	action := PermissionAction(parts[0])
	resource := PermissionResource(parts[1])

	return p.Matches(action, resource)
}

// Implies checks if this permission implies another permission
func (p *Permission) Implies(other *Permission) bool {
	if other == nil || !p.IsValid() || !other.IsValid() {
		return false
	}

	// Same permission
	if p.ID == other.ID {
		return true
	}

	// Wildcard permissions imply everything
	if p.IsWildcard {
		return true
	}

	// Admin permission implies all permissions on the same resource
	if p.Action == PermissionActionAdmin && p.Resource == other.Resource {
		return true
	}

	// Manage permission implies CRUD permissions on the same resource
	if p.Action == PermissionActionManage && p.Resource == other.Resource {
		manageActions := []PermissionAction{
			PermissionActionCreate,
			PermissionActionRead,
			PermissionActionUpdate,
			PermissionActionDelete,
			PermissionActionList,
		}
		for _, manageAction := range manageActions {
			if other.Action == manageAction {
				return true
			}
		}
	}

	return false
}

// Hierarchy methods

// GetAncestors returns all ancestor permissions in the hierarchy
func (p *Permission) GetAncestors() []Permission {
	var ancestors []Permission
	current := p.Parent

	for current != nil {
		ancestors = append(ancestors, *current)
		current = current.Parent
	}

	return ancestors
}

// GetDescendants returns all descendant permissions in the hierarchy
func (p *Permission) GetDescendants() []Permission {
	var descendants []Permission

	for _, child := range p.Children {
		descendants = append(descendants, child)
		descendants = append(descendants, child.GetDescendants()...)
	}

	return descendants
}

// IsAncestorOf checks if this permission is an ancestor of the given permission
func (p *Permission) IsAncestorOf(permission *Permission) bool {
	if permission == nil {
		return false
	}

	current := permission.Parent
	for current != nil {
		if current.ID == p.ID {
			return true
		}
		current = current.Parent
	}

	return false
}

// IsDescendantOf checks if this permission is a descendant of the given permission
func (p *Permission) IsDescendantOf(permission *Permission) bool {
	if permission == nil {
		return false
	}
	return permission.IsAncestorOf(p)
}

// GetLevel returns the level of the permission in the hierarchy (0 = root)
func (p *Permission) GetLevel() int {
	level := 0
	current := p.Parent

	for current != nil {
		level++
		current = current.Parent
	}

	return level
}

// Usage tracking methods

// IncrementUsage increments the usage count
func (p *Permission) IncrementUsage() {
	p.UsageCount++
	now := time.Now()
	p.LastUsedAt = &now
}

// DecrementUsage decrements the usage count
func (p *Permission) DecrementUsage() {
	if p.UsageCount > 0 {
		p.UsageCount--
	}
}

// ResetUsage resets the usage count
func (p *Permission) ResetUsage() {
	p.UsageCount = 0
	p.LastUsedAt = nil
}

// Metadata management methods

// AddTag adds a tag to the permission
func (p *Permission) AddTag(tag string) {
	tag = strings.TrimSpace(tag)
	if tag == "" {
		return
	}

	// Check if tag already exists
	for _, existingTag := range p.Metadata.Tags {
		if existingTag == tag {
			return
		}
	}

	p.Metadata.Tags = append(p.Metadata.Tags, tag)
}

// RemoveTag removes a tag from the permission
func (p *Permission) RemoveTag(tag string) {
	for i, existingTag := range p.Metadata.Tags {
		if existingTag == tag {
			p.Metadata.Tags = append(p.Metadata.Tags[:i], p.Metadata.Tags[i+1:]...)
			return
		}
	}
}

// HasTag checks if the permission has a specific tag
func (p *Permission) HasTag(tag string) bool {
	for _, existingTag := range p.Metadata.Tags {
		if existingTag == tag {
			return true
		}
	}
	return false
}

// SetAttribute sets a metadata attribute
func (p *Permission) SetAttribute(key, value string) {
	if p.Metadata.Attributes == nil {
		p.Metadata.Attributes = make(map[string]string)
	}
	p.Metadata.Attributes[key] = value
}

// GetAttribute gets a metadata attribute
func (p *Permission) GetAttribute(key string) (string, bool) {
	if p.Metadata.Attributes == nil {
		return "", false
	}
	value, exists := p.Metadata.Attributes[key]
	return value, exists
}

// RemoveAttribute removes a metadata attribute
func (p *Permission) RemoveAttribute(key string) {
	if p.Metadata.Attributes != nil {
		delete(p.Metadata.Attributes, key)
	}
}

// AddDependency adds a dependency permission
func (p *Permission) AddDependency(permissionName string) {
	permissionName = strings.TrimSpace(permissionName)
	if permissionName == "" {
		return
	}

	// Check if dependency already exists
	for _, existingDep := range p.Metadata.Dependencies {
		if existingDep == permissionName {
			return
		}
	}

	p.Metadata.Dependencies = append(p.Metadata.Dependencies, permissionName)
}

// RemoveDependency removes a dependency permission
func (p *Permission) RemoveDependency(permissionName string) {
	for i, existingDep := range p.Metadata.Dependencies {
		if existingDep == permissionName {
			p.Metadata.Dependencies = append(p.Metadata.Dependencies[:i], p.Metadata.Dependencies[i+1:]...)
			return
		}
	}
}

// HasDependency checks if the permission has a specific dependency
func (p *Permission) HasDependency(permissionName string) bool {
	for _, existingDep := range p.Metadata.Dependencies {
		if existingDep == permissionName {
			return true
		}
	}
	return false
}

// AddConflict adds a conflicting permission
func (p *Permission) AddConflict(permissionName string) {
	permissionName = strings.TrimSpace(permissionName)
	if permissionName == "" {
		return
	}

	// Check if conflict already exists
	for _, existingConflict := range p.Metadata.Conflicts {
		if existingConflict == permissionName {
			return
		}
	}

	p.Metadata.Conflicts = append(p.Metadata.Conflicts, permissionName)
}

// RemoveConflict removes a conflicting permission
func (p *Permission) RemoveConflict(permissionName string) {
	for i, existingConflict := range p.Metadata.Conflicts {
		if existingConflict == permissionName {
			p.Metadata.Conflicts = append(p.Metadata.Conflicts[:i], p.Metadata.Conflicts[i+1:]...)
			return
		}
	}
}

// HasConflict checks if the permission has a specific conflict
func (p *Permission) HasConflict(permissionName string) bool {
	for _, existingConflict := range p.Metadata.Conflicts {
		if existingConflict == permissionName {
			return true
		}
	}
	return false
}

// ConflictsWith checks if this permission conflicts with another permission
func (p *Permission) ConflictsWith(other *Permission) bool {
	if other == nil {
		return false
	}

	// Check if other permission is in this permission's conflicts
	if p.HasConflict(other.Name) {
		return true
	}

	// Check if this permission is in other permission's conflicts
	if other.HasConflict(p.Name) {
		return true
	}

	return false
}

// Validity period methods

// SetValidityPeriod sets the validity period for the permission
func (p *Permission) SetValidityPeriod(from, until *time.Time) error {
	if from != nil && until != nil && from.After(*until) {
		return fmt.Errorf("validity start time cannot be after end time")
	}

	p.ValidFrom = from
	p.ValidUntil = until
	return nil
}

// ExtendValidity extends the validity period
func (p *Permission) ExtendValidity(duration time.Duration) {
	if p.ValidUntil == nil {
		now := time.Now()
		extended := now.Add(duration)
		p.ValidUntil = &extended
	} else {
		extended := p.ValidUntil.Add(duration)
		p.ValidUntil = &extended
	}
}

// ClearValidityPeriod removes the validity period constraints
func (p *Permission) ClearValidityPeriod() {
	p.ValidFrom = nil
	p.ValidUntil = nil
}

// Utility methods

// Clone creates a deep copy of the permission
func (p *Permission) Clone() *Permission {
	clone := &Permission{
		Name:        p.Name + "_copy",
		DisplayName: p.DisplayName + " (Copy)",
		Description: p.Description,
		Type:        PermissionTypeCustom,
		Status:      PermissionStatusDraft,
		Scope:       p.Scope,
		Action:      p.Action,
		Resource:    p.Resource,
		Metadata:    p.Metadata,
	}

	// Reset system flags
	clone.IsSystem = false
	clone.IsImmutable = false
	clone.IsDefault = false
	clone.IsWildcard = p.IsWildcard

	return clone
}

// ToString returns the string representation of the permission (action:resource)
func (p *Permission) ToString() string {
	return fmt.Sprintf("%s:%s", p.Action, p.Resource)
}

// ToMap converts the permission to a map for JSON serialization
func (p *Permission) ToMap() map[string]interface{} {
	return map[string]interface{}{
		"id":           p.ID,
		"name":         p.Name,
		"display_name": p.DisplayName,
		"description":  p.Description,
		"type":         p.Type,
		"status":       p.Status,
		"scope":        p.Scope,
		"action":       p.Action,
		"resource":     p.Resource,
		"parent_id":    p.ParentID,
		"metadata":     p.Metadata,
		"usage_count":  p.UsageCount,
		"last_used_at": p.LastUsedAt,
		"is_system":    p.IsSystem,
		"is_immutable": p.IsImmutable,
		"is_default":   p.IsDefault,
		"is_wildcard":  p.IsWildcard,
		"valid_from":   p.ValidFrom,
		"valid_until":  p.ValidUntil,
		"created_at":   p.CreatedAt,
		"updated_at":   p.UpdatedAt,
		"level":        p.GetLevel(),
	}
}

// ToSummaryMap converts the permission to a summary map (minimal information)
func (p *Permission) ToSummaryMap() map[string]interface{} {
	return map[string]interface{}{
		"id":           p.ID,
		"name":         p.Name,
		"display_name": p.DisplayName,
		"action":       p.Action,
		"resource":     p.Resource,
		"type":         p.Type,
		"status":       p.Status,
		"scope":        p.Scope,
		"is_system":    p.IsSystem,
		"is_default":   p.IsDefault,
		"created_at":   p.CreatedAt,
	}
}

// Validation methods

// Validate validates the permission entity
func (p *Permission) Validate() error {
	if p.Name == "" {
		return fmt.Errorf("permission name is required")
	}
	if len(p.Name) < 2 || len(p.Name) > 200 {
		return fmt.Errorf("permission name must be between 2 and 200 characters")
	}
	if len(p.DisplayName) > 200 {
		return fmt.Errorf("permission display name must not exceed 200 characters")
	}
	if len(p.Description) > 1000 {
		return fmt.Errorf("permission description must not exceed 1000 characters")
	}
	if p.Action == "" {
		return fmt.Errorf("permission action is required")
	}
	if p.Resource == "" {
		return fmt.Errorf("permission resource is required")
	}

	// Validate validity period
	if p.ValidFrom != nil && p.ValidUntil != nil && p.ValidFrom.After(*p.ValidUntil) {
		return fmt.Errorf("validity start time cannot be after end time")
	}

	// Validate hierarchy (prevent circular references)
	if p.ParentID != nil && *p.ParentID == p.ID {
		return fmt.Errorf("permission cannot be its own parent")
	}

	return nil
}

// Helper functions for creating common permissions

// NewSystemPermission creates a new system permission
func NewSystemPermission(action PermissionAction, resource PermissionResource, description string) *Permission {
	return &Permission{
		Name:        fmt.Sprintf("%s:%s", action, resource),
		Description: description,
		Type:        PermissionTypeSystem,
		Status:      PermissionStatusActive,
		Scope:       PermissionScopeGlobal,
		Action:      action,
		Resource:    resource,
		IsSystem:    true,
		IsImmutable: true,
	}
}

// NewBuiltInPermission creates a new built-in permission
func NewBuiltInPermission(action PermissionAction, resource PermissionResource, description string) *Permission {
	return &Permission{
		Name:        fmt.Sprintf("%s:%s", action, resource),
		Description: description,
		Type:        PermissionTypeBuiltIn,
		Status:      PermissionStatusActive,
		Scope:       PermissionScopeGlobal,
		Action:      action,
		Resource:    resource,
		IsDefault:   true,
	}
}

// NewCustomPermission creates a new custom permission
func NewCustomPermission(name string, action PermissionAction, resource PermissionResource, description string) *Permission {
	return &Permission{
		Name:        name,
		Description: description,
		Type:        PermissionTypeCustom,
		Status:      PermissionStatusDraft,
		Scope:       PermissionScopeGlobal,
		Action:      action,
		Resource:    resource,
	}
}

// NewResourcePermission creates a new resource-specific permission
func NewResourcePermission(action PermissionAction, resource PermissionResource, scope PermissionScope, description string) *Permission {
	return &Permission{
		Name:        fmt.Sprintf("%s:%s:%s", action, resource, scope),
		Description: description,
		Type:        PermissionTypeResource,
		Status:      PermissionStatusActive,
		Scope:       scope,
		Action:      action,
		Resource:    resource,
	}
}

// Interfaces for contract adherence

// PermissionInterface defines the contract for permission entities
type PermissionInterface interface {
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

	// Permission matching and evaluation methods
	Matches(action PermissionAction, resource PermissionResource) bool
	MatchesString(permissionString string) bool
	Implies(other *Permission) bool

	// Hierarchy methods
	GetAncestors() []Permission
	GetDescendants() []Permission
	IsAncestorOf(permission *Permission) bool
	IsDescendantOf(permission *Permission) bool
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
	AddDependency(permissionName string)
	RemoveDependency(permissionName string)
	HasDependency(permissionName string) bool
	AddConflict(permissionName string)
	RemoveConflict(permissionName string)
	HasConflict(permissionName string) bool
	ConflictsWith(other *Permission) bool

	// Validity period methods
	SetValidityPeriod(from, until *time.Time) error
	ExtendValidity(duration time.Duration)
	ClearValidityPeriod()

	// Utility methods
	Clone() *Permission
	ToString() string
	ToMap() map[string]interface{}
	ToSummaryMap() map[string]interface{}
	Validate() error
}

// Ensure interface is implemented
var _ PermissionInterface = (*Permission)(nil)
