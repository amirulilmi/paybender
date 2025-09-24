-- Create roles table for Role-Based Access Control (RBAC)
-- This table stores role definitions with hierarchical support and metadata

-- Create ENUM types for role-related fields
CREATE TYPE role_type AS ENUM ('system', 'application', 'custom', 'temporary');
CREATE TYPE role_status AS ENUM ('active', 'inactive', 'archived', 'draft');

-- Create roles table
CREATE TABLE roles (
    -- Primary key and audit fields (from AuditableEntity)
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMPTZ,
    created_by UUID,
    updated_by UUID,
    deleted_by UUID,
    version BIGINT NOT NULL DEFAULT 1,

    -- Core role fields
    name VARCHAR(100) NOT NULL,
    display_name VARCHAR(150) NOT NULL,
    description TEXT,
    code VARCHAR(50),
    
    -- Role hierarchy and organization
    parent_id UUID REFERENCES roles(id) ON DELETE SET NULL,
    level INTEGER NOT NULL DEFAULT 0,
    path VARCHAR(500), -- Materialized path for hierarchy queries (e.g., '/1/2/3/')
    
    -- Priority and Ordering
    priority INTEGER NOT NULL DEFAULT 0,
    sort_order INTEGER NOT NULL DEFAULT 0,
    weight INTEGER NOT NULL DEFAULT 1,
    
    -- Role properties
    role_type role_type NOT NULL DEFAULT 'custom',
    status role_status NOT NULL DEFAULT 'active',
    is_system BOOLEAN NOT NULL DEFAULT FALSE,
    is_default BOOLEAN NOT NULL DEFAULT FALSE,
    is_assignable BOOLEAN NOT NULL DEFAULT TRUE,
    
    -- Constraints and Access Control
    max_users INTEGER, -- Maximum number of users that can have this role
    expires_at TIMESTAMPTZ, -- Role expiration date
    auto_assign BOOLEAN NOT NULL DEFAULT FALSE,
    requires_approval BOOLEAN NOT NULL DEFAULT FALSE,
    
    -- Security
    is_privileged BOOLEAN NOT NULL DEFAULT FALSE,
    can_delegate BOOLEAN NOT NULL DEFAULT FALSE,
    can_create_roles BOOLEAN NOT NULL DEFAULT FALSE,
    can_assign_roles BOOLEAN NOT NULL DEFAULT FALSE,
    inherit_permissions BOOLEAN NOT NULL DEFAULT TRUE,
    
    -- Metadata
    tags JSONB DEFAULT '[]',
    attributes JSONB DEFAULT '{}',
    settings JSONB DEFAULT '{}',
    metadata JSONB DEFAULT '{}',
    
    -- Constraints
    CONSTRAINT roles_name_not_empty CHECK (char_length(trim(name)) > 0),
    CONSTRAINT roles_display_name_not_empty CHECK (char_length(trim(display_name)) > 0),
    CONSTRAINT roles_code_format CHECK (code IS NULL OR code ~* '^[A-Z0-9_]+$'),
    CONSTRAINT roles_level_non_negative CHECK (level >= 0),
    CONSTRAINT roles_level_max CHECK (level <= 10), -- Prevent excessive nesting
    CONSTRAINT roles_priority_non_negative CHECK (priority >= 0),
    CONSTRAINT roles_sort_order_non_negative CHECK (sort_order >= 0),
    CONSTRAINT roles_weight_positive CHECK (weight > 0),
    CONSTRAINT roles_version_positive CHECK (version > 0),
    CONSTRAINT roles_max_users_positive CHECK (max_users IS NULL OR max_users > 0),
    CONSTRAINT roles_no_self_parent CHECK (id != parent_id),
    CONSTRAINT roles_system_immutable CHECK (NOT (is_system = TRUE AND role_type != 'system')),
    CONSTRAINT roles_default_assignable CHECK (NOT (is_default = TRUE AND is_assignable = FALSE))
);

-- Create indexes for performance optimization

-- Unique indexes
CREATE UNIQUE INDEX idx_roles_name ON roles (name) WHERE deleted_at IS NULL;
CREATE UNIQUE INDEX idx_roles_code ON roles (code) WHERE code IS NOT NULL AND deleted_at IS NULL;
CREATE UNIQUE INDEX idx_roles_default ON roles (is_default) WHERE is_default = TRUE AND deleted_at IS NULL;

-- Performance indexes
CREATE INDEX idx_roles_status ON roles (status) WHERE deleted_at IS NULL;
CREATE INDEX idx_roles_role_type ON roles (role_type) WHERE deleted_at IS NULL;
CREATE INDEX idx_roles_is_system ON roles (is_system) WHERE deleted_at IS NULL;
CREATE INDEX idx_roles_is_assignable ON roles (is_assignable) WHERE deleted_at IS NULL;
CREATE INDEX idx_roles_is_privileged ON roles (is_privileged) WHERE deleted_at IS NULL;
CREATE INDEX idx_roles_priority ON roles (priority) WHERE deleted_at IS NULL;
CREATE INDEX idx_roles_weight ON roles (weight) WHERE deleted_at IS NULL;
CREATE INDEX idx_roles_created_at ON roles (created_at);
CREATE INDEX idx_roles_updated_at ON roles (updated_at);
CREATE INDEX idx_roles_deleted_at ON roles (deleted_at) WHERE deleted_at IS NOT NULL;

-- Hierarchy indexes
CREATE INDEX idx_roles_parent_id ON roles (parent_id) WHERE parent_id IS NOT NULL AND deleted_at IS NULL;
CREATE INDEX idx_roles_level ON roles (level) WHERE deleted_at IS NULL;
CREATE INDEX idx_roles_path ON roles USING gin(string_to_array(path, '/')) WHERE path IS NOT NULL AND deleted_at IS NULL;
CREATE INDEX idx_roles_sort_order ON roles (sort_order) WHERE deleted_at IS NULL;

-- Audit indexes
CREATE INDEX idx_roles_created_by ON roles (created_by) WHERE created_by IS NOT NULL;
CREATE INDEX idx_roles_updated_by ON roles (updated_by) WHERE updated_by IS NOT NULL;
CREATE INDEX idx_roles_deleted_by ON roles (deleted_by) WHERE deleted_by IS NOT NULL;

-- Expiration and temporal indexes
CREATE INDEX idx_roles_expires_at ON roles (expires_at) WHERE expires_at IS NOT NULL;
CREATE INDEX idx_roles_active_unexpired ON roles (id) WHERE status = 'active' AND deleted_at IS NULL;

-- Metadata indexes
CREATE INDEX idx_roles_tags ON roles USING gin(tags) WHERE tags IS NOT NULL;
CREATE INDEX idx_roles_attributes ON roles USING gin(attributes) WHERE attributes IS NOT NULL;
CREATE INDEX idx_roles_settings ON roles USING gin(settings) WHERE settings IS NOT NULL;
CREATE INDEX idx_roles_metadata ON roles USING gin(metadata) WHERE metadata IS NOT NULL;

-- Composite indexes for common queries
CREATE INDEX idx_roles_status_role_type ON roles (status, role_type) WHERE deleted_at IS NULL;
CREATE INDEX idx_roles_parent_level ON roles (parent_id, level) WHERE deleted_at IS NULL;
CREATE INDEX idx_roles_assignable_status ON roles (is_assignable, status) WHERE deleted_at IS NULL;
CREATE INDEX idx_roles_system_status ON roles (is_system, status) WHERE deleted_at IS NULL;
CREATE INDEX idx_roles_priority_weight ON roles (priority, weight) WHERE deleted_at IS NULL;
CREATE INDEX idx_roles_privileged_status ON roles (is_privileged, status) WHERE deleted_at IS NULL;

-- Full-text search index for role names and descriptions
-- TODO: Uncomment after creating IMMUTABLE wrapper function for to_tsvector
-- CREATE INDEX idx_roles_search ON roles USING gin(to_tsvector('english', COALESCE(name, '') || ' ' || COALESCE(display_name, '') || ' ' || COALESCE(description, ''))) WHERE deleted_at IS NULL;

-- Create function for updated_at timestamp (if not exists)
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = CURRENT_TIMESTAMP;
    RETURN NEW;
END;
$$ language 'plpgsql';

-- Create trigger for updated_at timestamp
CREATE TRIGGER update_roles_updated_at
    BEFORE UPDATE ON roles
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

-- Create function to update materialized path
CREATE OR REPLACE FUNCTION update_role_path()
RETURNS TRIGGER AS $$
BEGIN
    -- Update the materialized path based on parent hierarchy
    IF NEW.parent_id IS NULL THEN
        NEW.path := '/' || NEW.id::text || '/';
        NEW.level := 0;
    ELSE
        -- Get parent's path and level
        SELECT 
            COALESCE(path, '/') || NEW.id::text || '/',
            COALESCE(level, 0) + 1
        INTO NEW.path, NEW.level
        FROM roles 
        WHERE id = NEW.parent_id AND deleted_at IS NULL;
        
        -- Prevent circular references by checking if new parent is a descendant
        IF EXISTS (
            SELECT 1 FROM roles 
            WHERE id = NEW.parent_id 
            AND path LIKE '%/' || NEW.id::text || '/%'
            AND deleted_at IS NULL
        ) THEN
            RAISE EXCEPTION 'Circular reference detected: role cannot be its own ancestor';
        END IF;
        
        -- Prevent excessive nesting
        IF NEW.level > 10 THEN
            RAISE EXCEPTION 'Maximum role hierarchy depth exceeded (10 levels)';
        END IF;
    END IF;
    
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- Create trigger for path updates
CREATE TRIGGER update_role_path_trigger
    BEFORE INSERT OR UPDATE OF parent_id ON roles
    FOR EACH ROW
    EXECUTE FUNCTION update_role_path();

-- Create function to update child paths when parent changes
CREATE OR REPLACE FUNCTION update_child_role_paths()
RETURNS TRIGGER AS $$
BEGIN
    -- Update all child role paths when parent path changes
    IF TG_OP = 'UPDATE' AND (OLD.path IS DISTINCT FROM NEW.path) THEN
        WITH RECURSIVE role_tree AS (
            -- Find all descendants
            SELECT id, parent_id, path, level
            FROM roles
            WHERE parent_id = NEW.id AND deleted_at IS NULL
            
            UNION ALL
            
            SELECT r.id, r.parent_id, r.path, r.level
            FROM roles r
            INNER JOIN role_tree rt ON r.parent_id = rt.id
            WHERE r.deleted_at IS NULL
        )
        UPDATE roles
        SET 
            path = NEW.path || substring(roles.path from length(OLD.path) + 1),
            level = NEW.level + (roles.level - OLD.level),
            updated_at = CURRENT_TIMESTAMP
        FROM role_tree
        WHERE roles.id = role_tree.id;
    END IF;
    
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- Create trigger for child path updates
CREATE TRIGGER update_child_role_paths_trigger
    AFTER UPDATE OF path ON roles
    FOR EACH ROW
    EXECUTE FUNCTION update_child_role_paths();

-- Add comments for documentation
COMMENT ON TABLE roles IS 'Roles table for Role-Based Access Control (RBAC) with hierarchical support';
COMMENT ON COLUMN roles.id IS 'Unique identifier for the role';
COMMENT ON COLUMN roles.name IS 'Unique name of the role';
COMMENT ON COLUMN roles.display_name IS 'Human-readable display name for the role';
COMMENT ON COLUMN roles.description IS 'Detailed description of the role and its purpose';
COMMENT ON COLUMN roles.code IS 'Optional unique code identifier for the role';
COMMENT ON COLUMN roles.parent_id IS 'Parent role ID for hierarchical roles';
COMMENT ON COLUMN roles.level IS 'Hierarchy level (0 = root level)';
COMMENT ON COLUMN roles.path IS 'Materialized path for efficient hierarchy queries';
COMMENT ON COLUMN roles.priority IS 'Priority level for role ordering and precedence';
COMMENT ON COLUMN roles.sort_order IS 'Sort order for display purposes';
COMMENT ON COLUMN roles.weight IS 'Weight for role precedence calculations';
COMMENT ON COLUMN roles.role_type IS 'Type of role (system, application, custom, temporary)';
COMMENT ON COLUMN roles.status IS 'Current status of the role (active, inactive, archived, draft)';
COMMENT ON COLUMN roles.is_system IS 'Whether this is a system-defined role (immutable)';
COMMENT ON COLUMN roles.is_default IS 'Whether this role is assigned to new users by default';
COMMENT ON COLUMN roles.is_assignable IS 'Whether this role can be manually assigned to users';
COMMENT ON COLUMN roles.max_users IS 'Maximum number of users that can have this role';
COMMENT ON COLUMN roles.expires_at IS 'Role expiration date';
COMMENT ON COLUMN roles.auto_assign IS 'Whether this role is automatically assigned';
COMMENT ON COLUMN roles.requires_approval IS 'Whether role assignment requires approval';
COMMENT ON COLUMN roles.is_privileged IS 'Whether this role has privileged access';
COMMENT ON COLUMN roles.can_delegate IS 'Whether users with this role can delegate permissions';
COMMENT ON COLUMN roles.can_create_roles IS 'Whether users with this role can create new roles';
COMMENT ON COLUMN roles.can_assign_roles IS 'Whether users with this role can assign roles to others';
COMMENT ON COLUMN roles.inherit_permissions IS 'Whether this role inherits permissions from parent roles';
COMMENT ON COLUMN roles.tags IS 'Tags for categorizing and filtering roles';
COMMENT ON COLUMN roles.attributes IS 'Additional role attributes as JSONB';
COMMENT ON COLUMN roles.settings IS 'Role-specific settings as JSONB';
COMMENT ON COLUMN roles.metadata IS 'Additional flexible metadata stored as JSONB';
COMMENT ON COLUMN roles.version IS 'Version number for optimistic locking';

-- Insert default system roles
INSERT INTO roles (id, name, display_name, description, code, role_type, status, is_system, is_default, is_assignable, is_privileged, can_delegate, can_create_roles, can_assign_roles, priority, weight, created_at, updated_at) VALUES
    (gen_random_uuid(), 'admin', 'Administrator', 'Full system access with all permissions', 'ADMIN', 'system', 'active', true, false, true, true, true, true, true, 100, 100, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
    (gen_random_uuid(), 'moderator', 'Moderator', 'Content moderation and user management', 'MOD', 'system', 'active', true, false, true, false, false, false, false, 80, 80, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
    (gen_random_uuid(), 'user', 'User', 'Standard user with basic permissions', 'USER', 'system', 'active', true, true, true, false, false, false, false, 50, 50, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
    (gen_random_uuid(), 'guest', 'Guest', 'Limited access for unauthenticated users', 'GUEST', 'system', 'active', true, false, false, false, false, false, false, 10, 10, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP);

-- Grant appropriate permissions (adjust as needed for your environment)
-- GRANT SELECT, INSERT, UPDATE, DELETE ON roles TO app_user;
-- GRANT USAGE, SELECT ON SEQUENCE roles_id_seq TO app_user;