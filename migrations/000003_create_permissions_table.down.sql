-- Drop permissions table and related objects
-- This migration reverses the permissions table creation

-- Drop triggers first
DROP TRIGGER IF EXISTS update_permissions_updated_at ON permissions;
DROP TRIGGER IF EXISTS update_permission_path_trigger ON permissions;

-- Drop functions
DROP FUNCTION IF EXISTS update_permission_path();

-- Drop all indexes
DROP INDEX IF EXISTS idx_permissions_name;
DROP INDEX IF EXISTS idx_permissions_slug;
DROP INDEX IF EXISTS idx_permissions_status;
DROP INDEX IF EXISTS idx_permissions_type;
DROP INDEX IF EXISTS idx_permissions_scope;
DROP INDEX IF EXISTS idx_permissions_category;
DROP INDEX IF EXISTS idx_permissions_subcategory;
DROP INDEX IF EXISTS idx_permissions_is_system;
DROP INDEX IF EXISTS idx_permissions_is_assignable;
DROP INDEX IF EXISTS idx_permissions_created_at;
DROP INDEX IF EXISTS idx_permissions_updated_at;
DROP INDEX IF EXISTS idx_permissions_deleted_at;
DROP INDEX IF EXISTS idx_permissions_parent_id;
DROP INDEX IF EXISTS idx_permissions_level;
DROP INDEX IF EXISTS idx_permissions_path;
DROP INDEX IF EXISTS idx_permissions_sort_order;
DROP INDEX IF EXISTS idx_permissions_resource;
DROP INDEX IF EXISTS idx_permissions_action;
DROP INDEX IF EXISTS idx_permissions_resource_action;
DROP INDEX IF EXISTS idx_permissions_risk_level;
DROP INDEX IF EXISTS idx_permissions_requires_mfa;
DROP INDEX IF EXISTS idx_permissions_audit_required;
DROP INDEX IF EXISTS idx_permissions_requires_approval;
DROP INDEX IF EXISTS idx_permissions_valid_from;
DROP INDEX IF EXISTS idx_permissions_valid_until;
DROP INDEX IF EXISTS idx_permissions_currently_valid;
DROP INDEX IF EXISTS idx_permissions_created_by;
DROP INDEX IF EXISTS idx_permissions_updated_by;
DROP INDEX IF EXISTS idx_permissions_deleted_by;
DROP INDEX IF EXISTS idx_permissions_depends_on;
DROP INDEX IF EXISTS idx_permissions_conflicts_with;
DROP INDEX IF EXISTS idx_permissions_implies;
DROP INDEX IF EXISTS idx_permissions_conditions;
DROP INDEX IF EXISTS idx_permissions_metadata;
DROP INDEX IF EXISTS idx_permissions_tags;
DROP INDEX IF EXISTS idx_permissions_status_type;
DROP INDEX IF EXISTS idx_permissions_category_subcategory;
DROP INDEX IF EXISTS idx_permissions_assignable_status;
DROP INDEX IF EXISTS idx_permissions_system_status;
DROP INDEX IF EXISTS idx_permissions_scope_type;
DROP INDEX IF EXISTS idx_permissions_search;

-- Drop the permissions table
DROP TABLE IF EXISTS permissions;

-- Drop ENUM types
DROP TYPE IF EXISTS permission_status;
DROP TYPE IF EXISTS permission_scope;
DROP TYPE IF EXISTS permission_type;