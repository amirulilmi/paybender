-- Drop role_permissions table and related objects
-- This migration reverses the role_permissions table creation

-- Drop triggers first
DROP TRIGGER IF EXISTS update_role_permissions_updated_at ON role_permissions;
DROP TRIGGER IF EXISTS validate_role_permission_assignment_trigger ON role_permissions;
DROP TRIGGER IF EXISTS update_role_permission_usage_trigger ON role_permissions;

-- Drop functions
DROP FUNCTION IF EXISTS validate_role_permission_assignment();
DROP FUNCTION IF EXISTS update_role_permission_usage();

-- Drop all indexes
DROP INDEX IF EXISTS idx_role_permissions_unique_active;
DROP INDEX IF EXISTS idx_role_permissions_role_id;
DROP INDEX IF EXISTS idx_role_permissions_permission_id;
DROP INDEX IF EXISTS idx_role_permissions_role_permission;
DROP INDEX IF EXISTS idx_role_permissions_status;
DROP INDEX IF EXISTS idx_role_permissions_type;
DROP INDEX IF EXISTS idx_role_permissions_status_type;
DROP INDEX IF EXISTS idx_role_permissions_scope;
DROP INDEX IF EXISTS idx_role_permissions_scope_id;
DROP INDEX IF EXISTS idx_role_permissions_scope_full;
DROP INDEX IF EXISTS idx_role_permissions_assigned_at;
DROP INDEX IF EXISTS idx_role_permissions_effective_from;
DROP INDEX IF EXISTS idx_role_permissions_effective_until;
DROP INDEX IF EXISTS idx_role_permissions_last_used_at;
DROP INDEX IF EXISTS idx_role_permissions_last_activity_at;
DROP INDEX IF EXISTS idx_role_permissions_currently_effective;
DROP INDEX IF EXISTS idx_role_permissions_assigned_by;
DROP INDEX IF EXISTS idx_role_permissions_assignment_source;
DROP INDEX IF EXISTS idx_role_permissions_requires_approval;
DROP INDEX IF EXISTS idx_role_permissions_approved_by;
DROP INDEX IF EXISTS idx_role_permissions_approved_at;
DROP INDEX IF EXISTS idx_role_permissions_pending_approval;
DROP INDEX IF EXISTS idx_role_permissions_inherited_from;
DROP INDEX IF EXISTS idx_role_permissions_can_delegate;
DROP INDEX IF EXISTS idx_role_permissions_delegation_level;
DROP INDEX IF EXISTS idx_role_permissions_usage_count;
DROP INDEX IF EXISTS idx_role_permissions_high_usage;
DROP INDEX IF EXISTS idx_role_permissions_created_at;
DROP INDEX IF EXISTS idx_role_permissions_updated_at;
DROP INDEX IF EXISTS idx_role_permissions_deleted_at;
DROP INDEX IF EXISTS idx_role_permissions_created_by;
DROP INDEX IF EXISTS idx_role_permissions_updated_by;
DROP INDEX IF EXISTS idx_role_permissions_deleted_by;
DROP INDEX IF EXISTS idx_role_permissions_context;
DROP INDEX IF EXISTS idx_role_permissions_conditions;
DROP INDEX IF EXISTS idx_role_permissions_restrictions;
DROP INDEX IF EXISTS idx_role_permissions_resource_filters;
DROP INDEX IF EXISTS idx_role_permissions_metadata;
DROP INDEX IF EXISTS idx_role_permissions_usage_statistics;
DROP INDEX IF EXISTS idx_role_permissions_tags;
DROP INDEX IF EXISTS idx_role_permissions_delegation_path;
DROP INDEX IF EXISTS idx_role_permissions_role_status;
DROP INDEX IF EXISTS idx_role_permissions_permission_status;
DROP INDEX IF EXISTS idx_role_permissions_role_effective;
DROP INDEX IF EXISTS idx_role_permissions_permission_effective;
DROP INDEX IF EXISTS idx_role_permissions_scope_status;
DROP INDEX IF EXISTS idx_role_permissions_priority_weight;
DROP INDEX IF EXISTS idx_role_permissions_search;

-- Drop the role_permissions table
DROP TABLE IF EXISTS role_permissions;

-- Drop ENUM types
DROP TYPE IF EXISTS permission_assignment_type;
DROP TYPE IF EXISTS permission_assignment_status;