package models

import (
	"fmt"
	"strings"
	"time"

	"github.com/golang-devlab-boilerplate/pkg/utils"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// RoleType represents the type of role
type RoleType string

const (
	RoleTypeSystem      RoleType = "system"
	RoleTypeApplication RoleType = "application"
	RoleTypeCustom      RoleType = "custom"
	RoleTypeTemporary   RoleType = "temporary"
)

// RoleStatus represents the status of a role
type RoleStatus string

const (
	RoleStatusActive   RoleStatus = "active"
	RoleStatusInactive RoleStatus = "inactive"
	RoleStatusArchived RoleStatus = "archived"
	RoleStatusDraft    RoleStatus = "draft"
)

// Role represents a role in the system
type Role struct {
	AuditableModel

	// Basic Information
	Name        string  `gorm:"uniqueIndex;not null;size:100" json:"name" validate:"required,min=2,max=100"`
	DisplayName string  `gorm:"not null;size:150" json:"display_name" validate:"required,min=2,max=150"`
	Description *string `gorm:"type:text" json:"description,omitempty" validate:"omitempty,max=1000"`
	Code        *string `gorm:"uniqueIndex;size:50" json:"code,omitempty" validate:"omitempty,min=2,max=50,alphanum"`

	// Role Properties
	RoleType     RoleType   `gorm:"not null;default:'custom';index" json:"role_type"`
	Status       RoleStatus `gorm:"not null;default:'active';index" json:"status"`
	IsSystem     bool       `gorm:"default:false;index" json:"is_system"`
	IsDefault    bool       `gorm:"default:false;index" json:"is_default"`
	IsAssignable bool       `gorm:"default:true;index" json:"is_assignable"`

	// Hierarchy
	ParentID *uuid.UUID `gorm:"type:uuid;index" json:"parent_id,omitempty"`
	Level    int        `gorm:"default:0;index" json:"level"`
	Path     string     `gorm:"size:500;index" json:"path"` // Materialized path for hierarchy

	// Priority and Ordering
	Priority  int `gorm:"default:0;index" json:"priority"`
	SortOrder int `gorm:"default:0;index" json:"sort_order"`
	Weight    int `gorm:"default:1" json:"weight"` // For role precedence

	// Constraints
	MaxUsers         *int       `gorm:"default:null" json:"max_users,omitempty"`
	ExpiresAt        *time.Time `gorm:"index" json:"expires_at,omitempty"`
	AutoAssign       bool       `gorm:"default:false" json:"auto_assign"`
	RequiresApproval bool       `gorm:"default:false" json:"requires_approval"`

	// Security
	IsPrivileged       bool `gorm:"default:false;index" json:"is_privileged"`
	CanDelegate        bool `gorm:"default:false" json:"can_delegate"`
	CanCreateRoles     bool `gorm:"default:false" json:"can_create_roles"`
	CanAssignRoles     bool `gorm:"default:false" json:"can_assign_roles"`
	InheritPermissions bool `gorm:"default:true" json:"inherit_permissions"`

	// Metadata
	Tags       JSONArray `gorm:"type:jsonb" json:"tags,omitempty"`
	Attributes JSONMap   `gorm:"type:jsonb" json:"attributes,omitempty"`
	Settings   JSONMap   `gorm:"type:jsonb" json:"settings,omitempty"`
	Metadata   JSONMap   `gorm:"type:jsonb" json:"metadata,omitempty"`

	// Relationships
	Parent      *Role        `gorm:"foreignKey:ParentID;constraint:OnUpdate:CASCADE,OnDelete:SET NULL" json:"parent,omitempty"`
	Children    []Role       `gorm:"foreignKey:ParentID;constraint:OnUpdate:CASCADE,OnDelete:SET NULL" json:"children,omitempty"`
	Users       []User       `gorm:"many2many:user_roles;constraint:OnUpdate:CASCADE,OnDelete:CASCADE" json:"users,omitempty"`
	Permissions []Permission `gorm:"many2many:role_permissions;constraint:OnUpdate:CASCADE,OnDelete:CASCADE" json:"permissions,omitempty"`
	AuditLogs   []AuditLog   `gorm:"foreignKey:ResourceID;constraint:OnUpdate:CASCADE,OnDelete:SET NULL" json:"-"`
}

// RoleAssignment represents a user-role assignment with additional context
type RoleAssignment struct {
	BaseModel
	UserID uuid.UUID `gorm:"type:uuid;not null;index" json:"user_id"`
	RoleID uuid.UUID `gorm:"type:uuid;not null;index" json:"role_id"`

	// Assignment Details
	AssignedBy       *uuid.UUID `gorm:"type:uuid;index" json:"assigned_by,omitempty"`
	AssignedAt       time.Time  `gorm:"not null;index" json:"assigned_at"`
	ExpiresAt        *time.Time `gorm:"index" json:"expires_at,omitempty"`
	RevokedAt        *time.Time `gorm:"index" json:"revoked_at,omitempty"`
	RevokedBy        *uuid.UUID `gorm:"type:uuid;index" json:"revoked_by,omitempty"`
	RevocationReason *string    `gorm:"size:500" json:"revocation_reason,omitempty"`

	// Status
	IsActive    bool   `gorm:"default:true;index" json:"is_active"`
	IsTemporary bool   `gorm:"default:false" json:"is_temporary"`
	Source      string `gorm:"size:50;default:'manual'" json:"source"` // manual, auto, inherited, etc.

	// Context
	Context      JSONMap `gorm:"type:jsonb" json:"context,omitempty"`
	Conditions   JSONMap `gorm:"type:jsonb" json:"conditions,omitempty"`
	Restrictions JSONMap `gorm:"type:jsonb" json:"restrictions,omitempty"`

	// Relationships
	User     User  `gorm:"foreignKey:UserID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE" json:"-"`
	Role     Role  `gorm:"foreignKey:RoleID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE" json:"-"`
	Assigner *User `gorm:"foreignKey:AssignedBy;constraint:OnUpdate:CASCADE,OnDelete:SET NULL" json:"assigner,omitempty"`
	Revoker  *User `gorm:"foreignKey:RevokedBy;constraint:OnUpdate:CASCADE,OnDelete:SET NULL" json:"revoker,omitempty"`
}

// RoleHierarchy represents role inheritance relationships
type RoleHierarchy struct {
	BaseModel
	ParentRoleID uuid.UUID `gorm:"type:uuid;not null;index" json:"parent_role_id"`
	ChildRoleID  uuid.UUID `gorm:"type:uuid;not null;index" json:"child_role_id"`
	Depth        int       `gorm:"not null;index" json:"depth"`
	Path         string    `gorm:"size:1000" json:"path"`

	// Inheritance Rules
	InheritPermissions bool `gorm:"default:true" json:"inherit_permissions"`
	InheritAttributes  bool `gorm:"default:false" json:"inherit_attributes"`
	InheritSettings    bool `gorm:"default:false" json:"inherit_settings"`

	// Relationships
	ParentRole Role `gorm:"foreignKey:ParentRoleID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE" json:"-"`
	ChildRole  Role `gorm:"foreignKey:ChildRoleID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE" json:"-"`
}

// TableName returns the table name for Role model
func (Role) TableName() string {
	return "roles"
}

// TableName returns the table name for RoleAssignment model
func (RoleAssignment) TableName() string {
	return "role_assignments"
}

// TableName returns the table name for RoleHierarchy model
func (RoleHierarchy) TableName() string {
	return "role_hierarchies"
}

// BeforeCreate hook for Role model
func (r *Role) BeforeCreate(tx *gorm.DB) error {
	if err := r.AuditableModel.BeforeCreate(tx); err != nil {
		return err
	}

	// Normalize name and code
	r.Name = strings.TrimSpace(r.Name)
	if r.Code != nil {
		code := strings.ToUpper(strings.TrimSpace(*r.Code))
		r.Code = &code
	}

	// Set default values
	if r.RoleType == "" {
		r.RoleType = RoleTypeCustom
	}
	if r.Status == "" {
		r.Status = RoleStatusActive
	}

	// Initialize JSON fields
	if r.Tags == nil {
		r.Tags = make(JSONArray, 0)
	}
	if r.Attributes == nil {
		r.Attributes = make(JSONMap)
	}
	if r.Settings == nil {
		r.Settings = make(JSONMap)
	}
	if r.Metadata == nil {
		r.Metadata = make(JSONMap)
	}

	// Build path for hierarchy
	if err := r.buildPath(tx); err != nil {
		return fmt.Errorf("failed to build role path: %w", err)
	}

	return nil
}

// BeforeUpdate hook for Role model
func (r *Role) BeforeUpdate(tx *gorm.DB) error {
	if err := r.AuditableModel.BeforeUpdate(tx); err != nil {
		return err
	}

	// Normalize name and code
	r.Name = strings.TrimSpace(r.Name)
	if r.Code != nil {
		code := strings.ToUpper(strings.TrimSpace(*r.Code))
		r.Code = &code
	}

	// Update path if parent changed
	if err := r.buildPath(tx); err != nil {
		return fmt.Errorf("failed to update role path: %w", err)
	}

	return nil
}

// buildPath builds the materialized path for role hierarchy
func (r *Role) buildPath(tx *gorm.DB) error {
	if r.ParentID == nil {
		r.Path = fmt.Sprintf("/%s", r.ID.String())
		r.Level = 0
		return nil
	}

	// Get parent role
	var parent Role
	if err := tx.First(&parent, "id = ?", *r.ParentID).Error; err != nil {
		return fmt.Errorf("parent role not found: %w", err)
	}

	// Build path and level
	r.Path = fmt.Sprintf("%s/%s", parent.Path, r.ID.String())
	r.Level = parent.Level + 1

	// Prevent circular references
	if strings.Contains(parent.Path, r.ID.String()) {
		return fmt.Errorf("circular reference detected in role hierarchy")
	}

	return nil
}

// Validate validates the Role model
func (r *Role) Validate() error {
	var errors ValidationErrors

	// Name validation
	if r.Name == "" {
		errors.Add("name", "role name is required", r.Name)
	} else if len(r.Name) < 2 || len(r.Name) > 100 {
		errors.Add("name", "role name must be between 2 and 100 characters", r.Name)
	}

	// Display name validation
	if r.DisplayName == "" {
		errors.Add("display_name", "display name is required", r.DisplayName)
	} else if len(r.DisplayName) < 2 || len(r.DisplayName) > 150 {
		errors.Add("display_name", "display name must be between 2 and 150 characters", r.DisplayName)
	}

	// Code validation
	if r.Code != nil && *r.Code != "" {
		if len(*r.Code) < 2 || len(*r.Code) > 50 {
			errors.Add("code", "role code must be between 2 and 50 characters", *r.Code)
		}
	}

	// Description validation
	if r.Description != nil && len(*r.Description) > 1000 {
		errors.Add("description", "description cannot exceed 1000 characters", *r.Description)
	}

	// Max users validation
	if r.MaxUsers != nil && *r.MaxUsers < 0 {
		errors.Add("max_users", "max users cannot be negative", *r.MaxUsers)
	}

	// Expiry validation
	if r.ExpiresAt != nil && r.ExpiresAt.Before(time.Now()) {
		errors.Add("expires_at", "expiry date cannot be in the past", r.ExpiresAt)
	}

	if errors.HasErrors() {
		return errors
	}

	return nil
}

// IsExpired checks if the role has expired
func (r *Role) IsExpired() bool {
	return r.ExpiresAt != nil && r.ExpiresAt.Before(time.Now())
}

// IsActive checks if the role is active and not expired
func (r *Role) IsActive() bool {
	return r.Status == RoleStatusActive && !r.IsExpired()
}

// CanBeAssigned checks if the role can be assigned to users
func (r *Role) CanBeAssigned() bool {
	return r.IsAssignable && r.IsActive()
}

// GetAncestors returns all ancestor roles in the hierarchy
func (r *Role) GetAncestors(tx *gorm.DB) ([]Role, error) {
	var ancestors []Role
	if r.ParentID == nil {
		return ancestors, nil
	}

	// Parse path to get all ancestor IDs
	pathParts := strings.Split(strings.Trim(r.Path, "/"), "/")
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

// GetDescendants returns all descendant roles in the hierarchy
func (r *Role) GetDescendants(tx *gorm.DB) ([]Role, error) {
	var descendants []Role
	pattern := fmt.Sprintf("%s/%%", r.Path)
	err := tx.Where("path LIKE ?", pattern).Order("level ASC").Find(&descendants).Error
	return descendants, err
}

// GetChildren returns direct child roles
func (r *Role) GetChildren(tx *gorm.DB) ([]Role, error) {
	var children []Role
	err := tx.Where("parent_id = ?", r.ID).Order("sort_order ASC, name ASC").Find(&children).Error
	return children, err
}

// GetAllPermissions returns all permissions including inherited ones
func (r *Role) GetAllPermissions(tx *gorm.DB) ([]Permission, error) {
	permissionMap := make(map[uuid.UUID]Permission)

	// Add direct permissions
	var directPermissions []Permission
	if err := tx.Model(r).Association("Permissions").Find(&directPermissions); err != nil {
		return nil, fmt.Errorf("failed to get direct permissions: %w", err)
	}

	for _, perm := range directPermissions {
		permissionMap[perm.ID] = perm
	}

	// Add inherited permissions if enabled
	if r.InheritPermissions {
		ancestors, err := r.GetAncestors(tx)
		if err != nil {
			return nil, fmt.Errorf("failed to get ancestors: %w", err)
		}

		for _, ancestor := range ancestors {
			var ancestorPermissions []Permission
			if err := tx.Model(&ancestor).Association("Permissions").Find(&ancestorPermissions); err != nil {
				continue // Skip on error
			}

			for _, perm := range ancestorPermissions {
				permissionMap[perm.ID] = perm
			}
		}
	}

	// Convert map to slice
	permissions := make([]Permission, 0, len(permissionMap))
	for _, perm := range permissionMap {
		permissions = append(permissions, perm)
	}

	return permissions, nil
}

// HasPermission checks if the role has a specific permission (including inherited)
func (r *Role) HasPermission(tx *gorm.DB, permissionName string) (bool, error) {
	permissions, err := r.GetAllPermissions(tx)
	if err != nil {
		return false, err
	}

	for _, perm := range permissions {
		if perm.Name == permissionName {
			return true, nil
		}
	}

	return false, nil
}

// GetUserCount returns the number of users assigned to this role
func (r *Role) GetUserCount(tx *gorm.DB) (int64, error) {
	var count int64
	err := tx.Model(&User{}).Joins("JOIN user_roles ON users.id = user_roles.user_id").Where("user_roles.role_id = ?", r.ID).Count(&count).Error
	return count, err
}

// CanAcceptMoreUsers checks if the role can accept more user assignments
func (r *Role) CanAcceptMoreUsers(tx *gorm.DB) (bool, error) {
	if r.MaxUsers == nil {
		return true, nil // No limit
	}

	currentCount, err := r.GetUserCount(tx)
	if err != nil {
		return false, err
	}

	return currentCount < int64(*r.MaxUsers), nil
}

// BeforeCreate hook for RoleAssignment model
func (ra *RoleAssignment) BeforeCreate(tx *gorm.DB) error {
	if err := ra.BaseModel.BeforeCreate(tx); err != nil {
		return err
	}

	// Set assignment time if not provided
	if ra.AssignedAt.IsZero() {
		ra.AssignedAt = time.Now().UTC()
	}

	// Initialize JSON fields
	if ra.Context == nil {
		ra.Context = make(JSONMap)
	}
	if ra.Conditions == nil {
		ra.Conditions = make(JSONMap)
	}
	if ra.Restrictions == nil {
		ra.Restrictions = make(JSONMap)
	}

	return nil
}

// IsExpired checks if the role assignment has expired
func (ra *RoleAssignment) IsExpired() bool {
	return ra.ExpiresAt != nil && ra.ExpiresAt.Before(time.Now())
}

// IsRevoked checks if the role assignment has been revoked
func (ra *RoleAssignment) IsRevoked() bool {
	return ra.RevokedAt != nil
}

// IsEffective checks if the role assignment is currently effective
func (ra *RoleAssignment) IsEffective() bool {
	return ra.IsActive && !ra.IsExpired() && !ra.IsRevoked()
}

// Revoke revokes the role assignment
func (ra *RoleAssignment) Revoke(revokedBy uuid.UUID, reason string) {
	now := time.Now().UTC()
	ra.RevokedAt = &now
	ra.RevokedBy = &revokedBy
	if reason != "" {
		ra.RevocationReason = &reason
	}
	ra.IsActive = false
}

// Extend extends the role assignment expiry
func (ra *RoleAssignment) Extend(duration time.Duration) {
	if ra.ExpiresAt == nil {
		ra.ExpiresAt = &time.Time{}
		*ra.ExpiresAt = time.Now().Add(duration)
	} else {
		*ra.ExpiresAt = ra.ExpiresAt.Add(duration)
	}
}

// BeforeCreate hook for RoleHierarchy model
func (rh *RoleHierarchy) BeforeCreate(tx *gorm.DB) error {
	if err := rh.BaseModel.BeforeCreate(tx); err != nil {
		return err
	}

	// Prevent self-reference
	if rh.ParentRoleID == rh.ChildRoleID {
		return fmt.Errorf("role cannot be parent of itself")
	}

	// Build path
	if err := rh.buildHierarchyPath(tx); err != nil {
		return fmt.Errorf("failed to build hierarchy path: %w", err)
	}

	return nil
}

// buildHierarchyPath builds the hierarchy path
func (rh *RoleHierarchy) buildHierarchyPath(tx *gorm.DB) error {
	// Get parent and child roles
	var parent, child Role
	if err := tx.First(&parent, "id = ?", rh.ParentRoleID).Error; err != nil {
		return fmt.Errorf("parent role not found: %w", err)
	}
	if err := tx.First(&child, "id = ?", rh.ChildRoleID).Error; err != nil {
		return fmt.Errorf("child role not found: %w", err)
	}

	// Calculate depth and path
	rh.Depth = parent.Level + 1
	rh.Path = fmt.Sprintf("%s -> %s", parent.Name, child.Name)

	// Check for circular reference
	if strings.Contains(child.Path, parent.ID.String()) {
		return fmt.Errorf("circular reference detected in role hierarchy")
	}

	return nil
}

// System role constants
const (
	SystemRoleAdmin     = "admin"
	SystemRoleModerator = "moderator"
	SystemRoleUser      = "user"
	SystemRoleGuest     = "guest"
	SystemRoleSupport   = "support"
	SystemRoleDeveloper = "developer"
	SystemRoleAuditor   = "auditor"
)

// GetSystemRoles returns predefined system roles
func GetSystemRoles() []Role {
	return []Role{
		{
			Name:           SystemRoleAdmin,
			DisplayName:    "Administrator",
			Description:    utils.StringPtr("Full system access with all permissions"),
			Code:           utils.StringPtr("ADMIN"),
			RoleType:       RoleTypeSystem,
			Status:         RoleStatusActive,
			IsSystem:       true,
			IsPrivileged:   true,
			CanDelegate:    true,
			CanCreateRoles: true,
			CanAssignRoles: true,
			Priority:       100,
			Weight:         100,
		},
		{
			Name:        SystemRoleModerator,
			DisplayName: "Moderator",
			Description: utils.StringPtr("Content moderation and user management"),
			Code:        utils.StringPtr("MOD"),
			RoleType:    RoleTypeSystem,
			Status:      RoleStatusActive,
			IsSystem:    true,
			Priority:    80,
			Weight:      80,
		},
		{
			Name:        SystemRoleUser,
			DisplayName: "User",
			Description: utils.StringPtr("Standard user with basic permissions"),
			Code:        utils.StringPtr("USER"),
			RoleType:    RoleTypeSystem,
			Status:      RoleStatusActive,
			IsSystem:    true,
			IsDefault:   true,
			AutoAssign:  true,
			Priority:    50,
			Weight:      50,
		},
		{
			Name:        SystemRoleGuest,
			DisplayName: "Guest",
			Description: utils.StringPtr("Limited access for unauthenticated users"),
			Code:        utils.StringPtr("GUEST"),
			RoleType:    RoleTypeSystem,
			Status:      RoleStatusActive,
			IsSystem:    true,
			Priority:    10,
			Weight:      10,
		},
	}
}
