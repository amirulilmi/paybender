-- Drop user_roles table and related objects
-- This migration reverses the user_roles table creation

-- Drop triggers first
DROP TRIGGER IF EXISTS update_user_roles_updated_at ON user_roles;
DROP TRIGGER IF EXISTS validate_user_role_assignment_trigger ON user_roles;

-- Drop functions
DROP FUNCTION IF EXISTS validate_user_role_assignment();
DROP FUNCTION IF EXISTS update_user_role_usage();

-- Drop all indexes
DROP INDEX IF EXISTS idx_user_roles_unique_active;
DROP INDEX IF EXISTS idx_user_roles_user_id;
DROP INDEX IF EXISTS idx_user_roles_role_id;
DROP INDEX IF EXISTS idx_user_roles_user_role;
DROP INDEX IF EXISTS idx_user_roles_status;
DROP INDEX IF EXISTS idx_user_roles_type;
DROP INDEX IF EXISTS idx_user_roles_status_type;
DROP INDEX IF EXISTS idx_user_roles_scope;
DROP INDEX IF EXISTS idx_user_roles_scope_id;
DROP INDEX IF EXISTS idx_user_roles_scope_full;
DROP INDEX IF EXISTS idx_user_roles_assigned_at;
DROP INDEX IF EXISTS idx_user_roles_effective_from;
DROP INDEX IF EXISTS idx_user_roles_effective_until;
DROP INDEX IF EXISTS idx_user_roles_last_used_at;
DROP INDEX IF EXISTS idx_user_roles_last_activity_at;
DROP INDEX IF EXISTS idx_user_roles_currently_effective;
DROP INDEX IF EXISTS idx_user_roles_assigned_by;
DROP INDEX IF EXISTS idx_user_roles_assignment_source;
DROP INDEX IF EXISTS idx_user_roles_requires_approval;
DROP INDEX IF EXISTS idx_user_roles_approved_by;
DROP INDEX IF EXISTS idx_user_roles_approved_at;
DROP INDEX IF EXISTS idx_user_roles_pending_approval;
DROP INDEX IF EXISTS idx_user_roles_inherited_from;
DROP INDEX IF EXISTS idx_user_roles_can_delegate;
DROP INDEX IF EXISTS idx_user_roles_delegation_level;
DROP INDEX IF EXISTS idx_user_roles_usage_count;
DROP INDEX IF EXISTS idx_user_roles_high_usage;
DROP INDEX IF EXISTS idx_user_roles_created_at;
DROP INDEX IF EXISTS idx_user_roles_updated_at;
DROP INDEX IF EXISTS idx_user_roles_deleted_at;
DROP INDEX IF EXISTS idx_user_roles_created_by;
DROP INDEX IF EXISTS idx_user_roles_updated_by;
DROP INDEX IF EXISTS idx_user_roles_deleted_by;
DROP INDEX IF EXISTS idx_user_roles_context;
DROP INDEX IF EXISTS idx_user_roles_conditions;
DROP INDEX IF EXISTS idx_user_roles_restrictions;
DROP INDEX IF EXISTS idx_user_roles_metadata;
DROP INDEX IF EXISTS idx_user_roles_tags;
DROP INDEX IF EXISTS idx_user_roles_user_status;
DROP INDEX IF EXISTS idx_user_roles_role_status;
DROP INDEX IF EXISTS idx_user_roles_user_effective;
DROP INDEX IF EXISTS idx_user_roles_role_effective;
DROP INDEX IF EXISTS idx_user_roles_scope_status;
DROP INDEX IF EXISTS idx_user_roles_search;

-- Drop the user_roles table
DROP TABLE IF EXISTS user_roles;

-- Drop ENUM types
DROP TYPE IF EXISTS assignment_type;
DROP TYPE IF EXISTS assignment_status;