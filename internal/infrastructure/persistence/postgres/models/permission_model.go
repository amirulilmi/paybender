package models

import (
	"fmt"
	"strings"
	"time"

	"github.com/golang-devlab-boilerplate/pkg/utils"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// PermissionType represents the type of permission
type PermissionType string

const (
	PermissionTypeSystem   PermissionType = "system"
	PermissionTypeResource PermissionType = "resource"
	PermissionTypeAction   PermissionType = "action"
	PermissionTypeCustom   PermissionType = "custom"
	PermissionTypeAPI      PermissionType = "api"
	PermissionTypeUI       PermissionType = "ui"
)

// PermissionScope represents the scope of permission
type PermissionScope string

const (
	PermissionScopeGlobal       PermissionScope = "global"
	PermissionScopeOrganization PermissionScope = "organization"
	PermissionScopeProject      PermissionScope = "project"
	PermissionScopeResource     PermissionScope = "resource"
	PermissionScopeUser         PermissionScope = "user"
)

// PermissionStatus represents the status of permission
type PermissionStatus string

const (
	PermissionStatusActive     PermissionStatus = "active"
	PermissionStatusInactive   PermissionStatus = "inactive"
	PermissionStatusDeprecated PermissionStatus = "deprecated"
	PermissionStatusDraft      PermissionStatus = "draft"
)

// Permission represents a permission in the system
type Permission struct {
	AuditableModel

	// Basic Information
	Name        string  `gorm:"uniqueIndex;not null;size:100" json:"name" validate:"required,min=2,max=100"`
	DisplayName string  `gorm:"not null;size:150" json:"display_name" validate:"required,min=2,max=150"`
	Description *string `gorm:"type:text" json:"description,omitempty" validate:"omitempty,max=1000"`
	Code        *string `gorm:"uniqueIndex;size:50" json:"code,omitempty" validate:"omitempty,min=2,max=50,alphanum"`

	// Permission Properties
	PermissionType PermissionType   `gorm:"not null;default:'custom';index" json:"permission_type"`
	Scope          PermissionScope  `gorm:"not null;default:'resource';index" json:"scope"`
	Status         PermissionStatus `gorm:"not null;default:'active';index" json:"status"`
	IsSystem       bool             `gorm:"default:false;index" json:"is_system"`
	IsGrantable    bool             `gorm:"default:true;index" json:"is_grantable"`

	// Resource and Action
	Resource string `gorm:"not null;size:100;index" json:"resource" validate:"required,min=1,max=100"`
	Action   string `gorm:"not null;size:100;index" json:"action" validate:"required,min=1,max=100"`
	Effect   string `gorm:"not null;default:'allow';size:20" json:"effect" validate:"required,oneof=allow deny"`

	// Hierarchy and Grouping
	ParentID *uuid.UUID `gorm:"type:uuid;index" json:"parent_id,omitempty"`
	Level    int        `gorm:"default:0;index" json:"level"`
	Path     string     `gorm:"size:500;index" json:"path"` // Materialized path for hierarchy
	Group    *string    `gorm:"size:100;index" json:"group,omitempty"`
	Category *string    `gorm:"size:100;index" json:"category,omitempty"`

	// Priority and Ordering
	Priority  int `gorm:"default:0;index" json:"priority"`
	SortOrder int `gorm:"default:0;index" json:"sort_order"`
	Weight    int `gorm:"default:1" json:"weight"` // For permission precedence

	// Constraints and Conditions
	Conditions   JSONMap `gorm:"type:jsonb" json:"conditions,omitempty"`   // Conditional logic
	Restrictions JSONMap `gorm:"type:jsonb" json:"restrictions,omitempty"` // Access restrictions
	Constraints  JSONMap `gorm:"type:jsonb" json:"constraints,omitempty"`  // Additional constraints

	// Time-based Constraints
	ValidFrom *time.Time `gorm:"index" json:"valid_from,omitempty"`
	ValidTo   *time.Time `gorm:"index" json:"valid_to,omitempty"`
	ExpiresAt *time.Time `gorm:"index" json:"expires_at,omitempty"`

	// Security and Risk
	RiskLevel        string `gorm:"size:20;default:'low';index" json:"risk_level" validate:"oneof=low medium high critical"`
	RequiresApproval bool   `gorm:"default:false" json:"requires_approval"`
	RequiresMFA      bool   `gorm:"default:false" json:"requires_mfa"`
	IsPrivileged     bool   `gorm:"default:false;index" json:"is_privileged"`
	IsDangerous      bool   `gorm:"default:false;index" json:"is_dangerous"`

	// Delegation and Inheritance
	CanDelegate     bool    `gorm:"default:false" json:"can_delegate"`
	CanInherit      bool    `gorm:"default:true" json:"can_inherit"`
	InheritanceRule *string `gorm:"size:50" json:"inheritance_rule,omitempty"`

	// Metadata and Configuration
	Tags       JSONArray `gorm:"type:jsonb" json:"tags,omitempty"`
	Attributes JSONMap   `gorm:"type:jsonb" json:"attributes,omitempty"`
	Settings   JSONMap   `gorm:"type:jsonb" json:"settings,omitempty"`
	Metadata   JSONMap   `gorm:"type:jsonb" json:"metadata,omitempty"`

	// API and UI Configuration
	APIEndpoints []string `gorm:"type:text[]" json:"api_endpoints,omitempty"`
	HTTPMethods  []string `gorm:"type:text[]" json:"http_methods,omitempty"`
	UIElements   []string `gorm:"type:text[]" json:"ui_elements,omitempty"`

	// Relationships
	Parent    *Permission  `gorm:"foreignKey:ParentID;constraint:OnUpdate:CASCADE,OnDelete:SET NULL" json:"parent,omitempty"`
	Children  []Permission `gorm:"foreignKey:ParentID;constraint:OnUpdate:CASCADE,OnDelete:SET NULL" json:"children,omitempty"`
	Roles     []Role       `gorm:"many2many:role_permissions;constraint:OnUpdate:CASCADE,OnDelete:CASCADE" json:"roles,omitempty"`
	Users     []User       `gorm:"many2many:user_permissions;constraint:OnUpdate:CASCADE,OnDelete:CASCADE" json:"users,omitempty"`
	AuditLogs []AuditLog   `gorm:"foreignKey:ResourceID;constraint:OnUpdate:CASCADE,OnDelete:SET NULL" json:"-"`
}

// PermissionGrant represents a direct permission grant to a user
type PermissionGrant struct {
	BaseModel
	UserID       uuid.UUID `gorm:"type:uuid;not null;index" json:"user_id"`
	PermissionID uuid.UUID `gorm:"type:uuid;not null;index" json:"permission_id"`

	// Grant Details
	GrantedBy        *uuid.UUID `gorm:"type:uuid;index" json:"granted_by,omitempty"`
	GrantedAt        time.Time  `gorm:"not null;index" json:"granted_at"`
	ExpiresAt        *time.Time `gorm:"index" json:"expires_at,omitempty"`
	RevokedAt        *time.Time `gorm:"index" json:"revoked_at,omitempty"`
	RevokedBy        *uuid.UUID `gorm:"type:uuid;index" json:"revoked_by,omitempty"`
	RevocationReason *string    `gorm:"size:500" json:"revocation_reason,omitempty"`

	// Status and Type
	IsActive    bool   `gorm:"default:true;index" json:"is_active"`
	IsTemporary bool   `gorm:"default:false" json:"is_temporary"`
	Source      string `gorm:"size:50;default:'manual'" json:"source"`     // manual, auto, inherited, delegated
	GrantType   string `gorm:"size:50;default:'direct'" json:"grant_type"` // direct, delegated, inherited

	// Context and Conditions
	Context      JSONMap `gorm:"type:jsonb" json:"context,omitempty"`
	Conditions   JSONMap `gorm:"type:jsonb" json:"conditions,omitempty"`
	Restrictions JSONMap `gorm:"type:jsonb" json:"restrictions,omitempty"`

	// Relationships
	User       User       `gorm:"foreignKey:UserID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE" json:"-"`
	Permission Permission `gorm:"foreignKey:PermissionID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE" json:"-"`
	Granter    *User      `gorm:"foreignKey:GrantedBy;constraint:OnUpdate:CASCADE,OnDelete:SET NULL" json:"granter,omitempty"`
	Revoker    *User      `gorm:"foreignKey:RevokedBy;constraint:OnUpdate:CASCADE,OnDelete:SET NULL" json:"revoker,omitempty"`
}

// PermissionDependency represents dependencies between permissions
type PermissionDependency struct {
	BaseModel
	PermissionID   uuid.UUID `gorm:"type:uuid;not null;index" json:"permission_id"`
	DependsOnID    uuid.UUID `gorm:"type:uuid;not null;index" json:"depends_on_id"`
	DependencyType string    `gorm:"size:50;not null" json:"dependency_type"` // requires, conflicts, implies
	IsRequired     bool      `gorm:"default:true" json:"is_required"`
	Description    *string   `gorm:"type:text" json:"description,omitempty"`

	// Relationships
	Permission Permission `gorm:"foreignKey:PermissionID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE" json:"-"`
	DependsOn  Permission `gorm:"foreignKey:DependsOnID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE" json:"-"`
}

// TableName returns the table name for Permission model
func (Permission) TableName() string {
	return "permissions"
}

// TableName returns the table name for PermissionGrant model
func (PermissionGrant) TableName() string {
	return "permission_grants"
}

// TableName returns the table name for PermissionDependency model
func (PermissionDependency) TableName() string {
	return "permission_dependencies"
}

// BeforeCreate hook for Permission model
func (p *Permission) BeforeCreate(tx *gorm.DB) error {
	if err := p.AuditableModel.BeforeCreate(tx); err != nil {
		return err
	}

	// Normalize fields
	p.Name = strings.TrimSpace(p.Name)
	p.Resource = strings.ToLower(strings.TrimSpace(p.Resource))
	p.Action = strings.ToLower(strings.TrimSpace(p.Action))

	if p.Code != nil {
		code := strings.ToUpper(strings.TrimSpace(*p.Code))
		p.Code = &code
	}

	// Set default values
	if p.PermissionType == "" {
		p.PermissionType = PermissionTypeCustom
	}
	if p.Scope == "" {
		p.Scope = PermissionScopeResource
	}
	if p.Status == "" {
		p.Status = PermissionStatusActive
	}
	if p.Effect == "" {
		p.Effect = "allow"
	}
	if p.RiskLevel == "" {
		p.RiskLevel = "low"
	}

	// Initialize JSON fields
	if p.Tags == nil {
		p.Tags = make(JSONArray, 0)
	}
	if p.Attributes == nil {
		p.Attributes = make(JSONMap)
	}
	if p.Settings == nil {
		p.Settings = make(JSONMap)
	}
	if p.Metadata == nil {
		p.Metadata = make(JSONMap)
	}
	if p.Conditions == nil {
		p.Conditions = make(JSONMap)
	}
	if p.Restrictions == nil {
		p.Restrictions = make(JSONMap)
	}
	if p.Constraints == nil {
		p.Constraints = make(JSONMap)
	}

	// Build path for hierarchy
	if err := p.buildPath(tx); err != nil {
		return fmt.Errorf("failed to build permission path: %w", err)
	}

	return nil
}

// BeforeUpdate hook for Permission model
func (p *Permission) BeforeUpdate(tx *gorm.DB) error {
	if err := p.AuditableModel.BeforeUpdate(tx); err != nil {
		return err
	}

	// Normalize fields
	p.Name = strings.TrimSpace(p.Name)
	p.Resource = strings.ToLower(strings.TrimSpace(p.Resource))
	p.Action = strings.ToLower(strings.TrimSpace(p.Action))

	if p.Code != nil {
		code := strings.ToUpper(strings.TrimSpace(*p.Code))
		p.Code = &code
	}

	// Update path if parent changed
	if err := p.buildPath(tx); err != nil {
		return fmt.Errorf("failed to update permission path: %w", err)
	}

	return nil
}

// buildPath builds the materialized path for permission hierarchy
func (p *Permission) buildPath(tx *gorm.DB) error {
	if p.ParentID == nil {
		p.Path = fmt.Sprintf("/%s", p.ID.String())
		p.Level = 0
		return nil
	}

	// Get parent permission
	var parent Permission
	if err := tx.First(&parent, "id = ?", *p.ParentID).Error; err != nil {
		return fmt.Errorf("parent permission not found: %w", err)
	}

	// Build path and level
	p.Path = fmt.Sprintf("%s/%s", parent.Path, p.ID.String())
	p.Level = parent.Level + 1

	// Prevent circular references
	if strings.Contains(parent.Path, p.ID.String()) {
		return fmt.Errorf("circular reference detected in permission hierarchy")
	}

	return nil
}

// Validate validates the Permission model
func (p *Permission) Validate() error {
	var errors ValidationErrors

	// Name validation
	if p.Name == "" {
		errors.Add("name", "permission name is required", p.Name)
	} else if len(p.Name) < 2 || len(p.Name) > 100 {
		errors.Add("name", "permission name must be between 2 and 100 characters", p.Name)
	}

	// Display name validation
	if p.DisplayName == "" {
		errors.Add("display_name", "display name is required", p.DisplayName)
	} else if len(p.DisplayName) < 2 || len(p.DisplayName) > 150 {
		errors.Add("display_name", "display name must be between 2 and 150 characters", p.DisplayName)
	}

	// Resource validation
	if p.Resource == "" {
		errors.Add("resource", "resource is required", p.Resource)
	} else if len(p.Resource) > 100 {
		errors.Add("resource", "resource cannot exceed 100 characters", p.Resource)
	}

	// Action validation
	if p.Action == "" {
		errors.Add("action", "action is required", p.Action)
	} else if len(p.Action) > 100 {
		errors.Add("action", "action cannot exceed 100 characters", p.Action)
	}

	// Effect validation
	if p.Effect != "allow" && p.Effect != "deny" {
		errors.Add("effect", "effect must be 'allow' or 'deny'", p.Effect)
	}

	// Risk level validation
	validRiskLevels := []string{"low", "medium", "high", "critical"}
	validRisk := false
	for _, level := range validRiskLevels {
		if p.RiskLevel == level {
			validRisk = true
			break
		}
	}
	if !validRisk {
		errors.Add("risk_level", "risk level must be one of: low, medium, high, critical", p.RiskLevel)
	}

	// Code validation
	if p.Code != nil && *p.Code != "" {
		if len(*p.Code) < 2 || len(*p.Code) > 50 {
			errors.Add("code", "permission code must be between 2 and 50 characters", *p.Code)
		}
	}

	// Description validation
	if p.Description != nil && len(*p.Description) > 1000 {
		errors.Add("description", "description cannot exceed 1000 characters", *p.Description)
	}

	// Time validation
	if p.ValidFrom != nil && p.ValidTo != nil && p.ValidFrom.After(*p.ValidTo) {
		errors.Add("valid_from", "valid from date cannot be after valid to date", p.ValidFrom)
	}

	if p.ExpiresAt != nil && p.ExpiresAt.Before(time.Now()) {
		errors.Add("expires_at", "expiry date cannot be in the past", p.ExpiresAt)
	}

	if errors.HasErrors() {
		return errors
	}

	return nil
}

// IsExpired checks if the permission has expired
func (p *Permission) IsExpired() bool {
	return p.ExpiresAt != nil && p.ExpiresAt.Before(time.Now())
}

// IsValid checks if the permission is currently valid
func (p *Permission) IsValid() bool {
	now := time.Now()

	// Check expiry
	if p.IsExpired() {
		return false
	}

	// Check validity period
	if p.ValidFrom != nil && now.Before(*p.ValidFrom) {
		return false
	}
	if p.ValidTo != nil && now.After(*p.ValidTo) {
		return false
	}

	return true
}

// IsActive checks if the permission is active and valid
func (p *Permission) IsActive() bool {
	return p.Status == PermissionStatusActive && p.IsValid()
}

// CanBeGranted checks if the permission can be granted
func (p *Permission) CanBeGranted() bool {
	return p.IsGrantable && p.IsActive()
}

// GetFullName returns the full permission name in format "resource:action"
func (p *Permission) GetFullName() string {
	return fmt.Sprintf("%s:%s", p.Resource, p.Action)
}

// GetAncestors returns all ancestor permissions in the hierarchy
func (p *Permission) GetAncestors(tx *gorm.DB) ([]Permission, error) {
	var ancestors []Permission
	if p.ParentID == nil {
		return ancestors, nil
	}

	// Parse path to get all ancestor IDs
	pathParts := strings.Split(strings.Trim(p.Path, "/"), "/")
	if len(pathParts) <= 1 {
		return ancestors, nil
	}

	// Get all ancestors except self
	ancestorIDs := pathParts[:len(pathParts)-1]
	if len(ancestorIDs) == 0 {
		return ancestors, nil
	}

	err := tx.Where("id IN ?", ancestorIDs).Order("level ASC").Find(&ancestors).Error
	return ancestors, err
}

// GetDescendants returns all descendant permissions in the hierarchy
func (p *Permission) GetDescendants(tx *gorm.DB) ([]Permission, error) {
	var descendants []Permission
	pattern := fmt.Sprintf("%s/%%", p.Path)
	err := tx.Where("path LIKE ?", pattern).Order("level ASC").Find(&descendants).Error
	return descendants, err
}

// GetChildren returns direct child permissions
func (p *Permission) GetChildren(tx *gorm.DB) ([]Permission, error) {
	var children []Permission
	err := tx.Where("parent_id = ?", p.ID).Order("sort_order ASC, name ASC").Find(&children).Error
	return children, err
}

// GetDependencies returns all permissions this permission depends on
func (p *Permission) GetDependencies(tx *gorm.DB) ([]Permission, error) {
	var dependencies []Permission
	err := tx.Table("permissions").
		Joins("JOIN permission_dependencies ON permissions.id = permission_dependencies.depends_on_id").
		Where("permission_dependencies.permission_id = ?", p.ID).
		Find(&dependencies).Error
	return dependencies, err
}

// GetDependents returns all permissions that depend on this permission
func (p *Permission) GetDependents(tx *gorm.DB) ([]Permission, error) {
	var dependents []Permission
	err := tx.Table("permissions").
		Joins("JOIN permission_dependencies ON permissions.id = permission_dependencies.permission_id").
		Where("permission_dependencies.depends_on_id = ?", p.ID).
		Find(&dependents).Error
	return dependents, err
}

// HasConflict checks if this permission conflicts with another
func (p *Permission) HasConflict(tx *gorm.DB, otherPermissionID uuid.UUID) (bool, error) {
	var count int64
	err := tx.Model(&PermissionDependency{}).
		Where("(permission_id = ? AND depends_on_id = ?) OR (permission_id = ? AND depends_on_id = ?)",
			p.ID, otherPermissionID, otherPermissionID, p.ID).
		Where("dependency_type = ?", "conflicts").
		Count(&count).Error
	return count > 0, err
}

// BeforeCreate hook for PermissionGrant model
func (pg *PermissionGrant) BeforeCreate(tx *gorm.DB) error {
	if err := pg.BaseModel.BeforeCreate(tx); err != nil {
		return err
	}

	// Set grant time if not provided
	if pg.GrantedAt.IsZero() {
		pg.GrantedAt = time.Now().UTC()
	}

	// Initialize JSON fields
	if pg.Context == nil {
		pg.Context = make(JSONMap)
	}
	if pg.Conditions == nil {
		pg.Conditions = make(JSONMap)
	}
	if pg.Restrictions == nil {
		pg.Restrictions = make(JSONMap)
	}

	return nil
}

// IsExpired checks if the permission grant has expired
func (pg *PermissionGrant) IsExpired() bool {
	return pg.ExpiresAt != nil && pg.ExpiresAt.Before(time.Now())
}

// IsRevoked checks if the permission grant has been revoked
func (pg *PermissionGrant) IsRevoked() bool {
	return pg.RevokedAt != nil
}

// IsEffective checks if the permission grant is currently effective
func (pg *PermissionGrant) IsEffective() bool {
	return pg.IsActive && !pg.IsExpired() && !pg.IsRevoked()
}

// Revoke revokes the permission grant
func (pg *PermissionGrant) Revoke(revokedBy uuid.UUID, reason string) {
	now := time.Now().UTC()
	pg.RevokedAt = &now
	pg.RevokedBy = &revokedBy
	if reason != "" {
		pg.RevocationReason = &reason
	}
	pg.IsActive = false
}

// Extend extends the permission grant expiry
func (pg *PermissionGrant) Extend(duration time.Duration) {
	if pg.ExpiresAt == nil {
		pg.ExpiresAt = &time.Time{}
		*pg.ExpiresAt = time.Now().Add(duration)
	} else {
		*pg.ExpiresAt = pg.ExpiresAt.Add(duration)
	}
}

// BeforeCreate hook for PermissionDependency model
func (pd *PermissionDependency) BeforeCreate(tx *gorm.DB) error {
	if err := pd.BaseModel.BeforeCreate(tx); err != nil {
		return err
	}

	// Prevent self-reference
	if pd.PermissionID == pd.DependsOnID {
		return fmt.Errorf("permission cannot depend on itself")
	}

	// Validate dependency type
	validTypes := []string{"requires", "conflicts", "implies"}
	validType := false
	for _, t := range validTypes {
		if pd.DependencyType == t {
			validType = true
			break
		}
	}
	if !validType {
		return fmt.Errorf("invalid dependency type: %s", pd.DependencyType)
	}

	return nil
}

// System permission constants
const (
	// System Administration
	SystemPermissionAdminAll         = "system:admin:*"
	SystemPermissionUserManage       = "system:user:manage"
	SystemPermissionRoleManage       = "system:role:manage"
	SystemPermissionPermissionManage = "system:permission:manage"
	SystemPermissionSystemConfig     = "system:config:manage"
	SystemPermissionAuditView        = "system:audit:view"

	// User Operations
	SystemPermissionUserCreate = "user:create"
	SystemPermissionUserRead   = "user:read"
	SystemPermissionUserUpdate = "user:update"
	SystemPermissionUserDelete = "user:delete"
	SystemPermissionUserList   = "user:list"

	// Role Operations
	SystemPermissionRoleCreate = "role:create"
	SystemPermissionRoleRead   = "role:read"
	SystemPermissionRoleUpdate = "role:update"
	SystemPermissionRoleDelete = "role:delete"
	SystemPermissionRoleList   = "role:list"
	SystemPermissionRoleAssign = "role:assign"

	// Permission Operations
	SystemPermissionPermissionCreate = "permission:create"
	SystemPermissionPermissionRead   = "permission:read"
	SystemPermissionPermissionUpdate = "permission:update"
	SystemPermissionPermissionDelete = "permission:delete"
	SystemPermissionPermissionList   = "permission:list"
	SystemPermissionPermissionGrant  = "permission:grant"
)

// GetSystemPermissions returns predefined system permissions
func GetSystemPermissions() []Permission {
	return []Permission{
		{
			Name:           "System Administrator",
			DisplayName:    "System Administrator",
			Description:    utils.StringPtr("Full system administration access"),
			Code:           utils.StringPtr("SYS_ADMIN"),
			PermissionType: PermissionTypeSystem,
			Scope:          PermissionScopeGlobal,
			Status:         PermissionStatusActive,
			IsSystem:       true,
			Resource:       "system",
			Action:         "admin",
			Effect:         "allow",
			RiskLevel:      "critical",
			IsPrivileged:   true,
			IsDangerous:    true,
			RequiresMFA:    true,
			Priority:       100,
			Weight:         100,
		},
		{
			Name:           "User Management",
			DisplayName:    "User Management",
			Description:    utils.StringPtr("Manage user accounts and profiles"),
			Code:           utils.StringPtr("USER_MANAGE"),
			PermissionType: PermissionTypeSystem,
			Scope:          PermissionScopeOrganization,
			Status:         PermissionStatusActive,
			IsSystem:       true,
			Resource:       "user",
			Action:         "manage",
			Effect:         "allow",
			RiskLevel:      "high",
			IsPrivileged:   true,
			Priority:       90,
			Weight:         90,
		},
		{
			Name:           "Role Management",
			DisplayName:    "Role Management",
			Description:    utils.StringPtr("Manage roles and role assignments"),
			Code:           utils.StringPtr("ROLE_MANAGE"),
			PermissionType: PermissionTypeSystem,
			Scope:          PermissionScopeOrganization,
			Status:         PermissionStatusActive,
			IsSystem:       true,
			Resource:       "role",
			Action:         "manage",
			Effect:         "allow",
			RiskLevel:      "high",
			IsPrivileged:   true,
			Priority:       85,
			Weight:         85,
		},
		{
			Name:           "Permission Management",
			DisplayName:    "Permission Management",
			Description:    utils.StringPtr("Manage permissions and grants"),
			Code:           utils.StringPtr("PERM_MANAGE"),
			PermissionType: PermissionTypeSystem,
			Scope:          PermissionScopeGlobal,
			Status:         PermissionStatusActive,
			IsSystem:       true,
			Resource:       "permission",
			Action:         "manage",
			Effect:         "allow",
			RiskLevel:      "critical",
			IsPrivileged:   true,
			IsDangerous:    true,
			RequiresMFA:    true,
			Priority:       95,
			Weight:         95,
		},
		{
			Name:           "User Read",
			DisplayName:    "Read User Information",
			Description:    utils.StringPtr("View user profiles and basic information"),
			Code:           utils.StringPtr("USER_READ"),
			PermissionType: PermissionTypeResource,
			Scope:          PermissionScopeResource,
			Status:         PermissionStatusActive,
			IsSystem:       true,
			Resource:       "user",
			Action:         "read",
			Effect:         "allow",
			RiskLevel:      "low",
			Priority:       50,
			Weight:         50,
		},
		{
			Name:           "User Create",
			DisplayName:    "Create User Accounts",
			Description:    utils.StringPtr("Create new user accounts"),
			Code:           utils.StringPtr("USER_CREATE"),
			PermissionType: PermissionTypeResource,
			Scope:          PermissionScopeOrganization,
			Status:         PermissionStatusActive,
			IsSystem:       true,
			Resource:       "user",
			Action:         "create",
			Effect:         "allow",
			RiskLevel:      "medium",
			Priority:       70,
			Weight:         70,
		},
	}
}
