-- Drop roles table and related objects
-- This migration reverses the creation of the roles table

-- Drop triggers first
DROP TRIGGER IF EXISTS update_roles_updated_at ON roles;
DROP TRIGGER IF EXISTS update_role_path_trigger ON roles;
DROP TRIGGER IF EXISTS update_child_role_paths_trigger ON roles;

-- Drop functions
DROP FUNCTION IF EXISTS update_role_path();
DROP FUNCTION IF EXISTS update_child_role_paths();

-- Drop all indexes (PostgreSQL will automatically drop them when table is dropped, but explicit for clarity)
DROP INDEX IF EXISTS idx_roles_name;
DROP INDEX IF EXISTS idx_roles_slug;
DROP INDEX IF EXISTS idx_roles_default;
DROP INDEX IF EXISTS idx_roles_status;
DROP INDEX IF EXISTS idx_roles_type;
DROP INDEX IF EXISTS idx_roles_is_system;
DROP INDEX IF EXISTS idx_roles_is_assignable;
DROP INDEX IF EXISTS idx_roles_created_at;
DROP INDEX IF EXISTS idx_roles_updated_at;
DROP INDEX IF EXISTS idx_roles_deleted_at;
DROP INDEX IF EXISTS idx_roles_parent_id;
DROP INDEX IF EXISTS idx_roles_level;
DROP INDEX IF EXISTS idx_roles_path;
DROP INDEX IF EXISTS idx_roles_sort_order;
DROP INDEX IF EXISTS idx_roles_created_by;
DROP INDEX IF EXISTS idx_roles_updated_by;
DROP INDEX IF EXISTS idx_roles_deleted_by;
DROP INDEX IF EXISTS idx_roles_expires_at;
DROP INDEX IF EXISTS idx_roles_active_unexpired;
DROP INDEX IF EXISTS idx_roles_permissions;
DROP INDEX IF EXISTS idx_roles_capabilities;
DROP INDEX IF EXISTS idx_roles_restrictions;
DROP INDEX IF EXISTS idx_roles_metadata;
DROP INDEX IF EXISTS idx_roles_tags;
DROP INDEX IF EXISTS idx_roles_status_type;
DROP INDEX IF EXISTS idx_roles_parent_level;
DROP INDEX IF EXISTS idx_roles_assignable_status;
DROP INDEX IF EXISTS idx_roles_system_status;
DROP INDEX IF EXISTS idx_roles_search;

-- Drop the roles table
DROP TABLE IF EXISTS roles;

-- Drop ENUM types
DROP TYPE IF EXISTS role_type;
DROP TYPE IF EXISTS role_status;