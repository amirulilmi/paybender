-- Create permissions table for fine-grained access control
-- This table stores individual permissions that can be assigned to roles

-- Create ENUM types for permission-related fields
CREATE TYPE permission_type AS ENUM ('system', 'resource', 'action', 'custom', 'api', 'ui');
CREATE TYPE permission_scope AS ENUM ('global', 'organization', 'project', 'resource', 'user');
CREATE TYPE permission_status AS ENUM ('active', 'inactive', 'deprecated', 'draft');

-- Create permissions table
CREATE TABLE permissions (
    -- Primary key and audit fields (from AuditableEntity)
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMPTZ,
    created_by UUID,
    updated_by UUID,
    deleted_by UUID,
    version BIGINT NOT NULL DEFAULT 1,

    -- Basic Information
    name VARCHAR(100) NOT NULL,
    display_name VARCHAR(150) NOT NULL,
    description TEXT,
    code VARCHAR(50),
    
    -- Permission Properties
    permission_type permission_type NOT NULL DEFAULT 'custom',
    scope permission_scope NOT NULL DEFAULT 'resource',
    status permission_status NOT NULL DEFAULT 'active',
    is_system BOOLEAN NOT NULL DEFAULT FALSE,
    is_grantable BOOLEAN NOT NULL DEFAULT TRUE,
    
    -- Resource and Action
    resource VARCHAR(100) NOT NULL,
    action VARCHAR(100) NOT NULL,
    effect VARCHAR(20) NOT NULL DEFAULT 'allow',
    
    -- Hierarchy and Grouping
    parent_id UUID REFERENCES permissions(id) ON DELETE SET NULL,
    level INTEGER NOT NULL DEFAULT 0,
    path VARCHAR(500), -- Materialized path for hierarchy
    "group" VARCHAR(100),
    category VARCHAR(100),
    
    -- Priority and Ordering
    priority INTEGER NOT NULL DEFAULT 0,
    sort_order INTEGER NOT NULL DEFAULT 0,
    weight INTEGER NOT NULL DEFAULT 1,
    
    -- Constraints and Conditions
    conditions JSONB DEFAULT '{}',
    restrictions JSONB DEFAULT '{}',
    constraints JSONB DEFAULT '{}',
    
    -- Time-based Constraints
    valid_from TIMESTAMPTZ,
    valid_to TIMESTAMPTZ,
    expires_at TIMESTAMPTZ,
    
    -- Security and Risk
    risk_level VARCHAR(20) NOT NULL DEFAULT 'low',
    requires_approval BOOLEAN NOT NULL DEFAULT FALSE,
    requires_mfa BOOLEAN NOT NULL DEFAULT FALSE,
    is_privileged BOOLEAN NOT NULL DEFAULT FALSE,
    is_dangerous BOOLEAN NOT NULL DEFAULT FALSE,
    
    -- Delegation and Inheritance
    can_delegate BOOLEAN NOT NULL DEFAULT FALSE,
    can_inherit BOOLEAN NOT NULL DEFAULT TRUE,
    inheritance_rule VARCHAR(50),
    
    -- Metadata and Configuration
    tags JSONB DEFAULT '[]',
    attributes JSONB DEFAULT '{}',
    settings JSONB DEFAULT '{}',
    metadata JSONB DEFAULT '{}',
    
    -- API and UI configuration
    api_endpoints TEXT[] DEFAULT '{}',
    http_methods TEXT[] DEFAULT '{}',
    ui_elements TEXT[] DEFAULT '{}',
    
    -- Constraints
    CONSTRAINT permissions_name_not_empty CHECK (char_length(trim(name)) > 0),
    CONSTRAINT permissions_display_name_not_empty CHECK (char_length(trim(display_name)) > 0),
    CONSTRAINT permissions_code_format CHECK (code IS NULL OR code ~* '^[a-zA-Z0-9._-]+$'),
    CONSTRAINT permissions_level_non_negative CHECK (level >= 0),
    CONSTRAINT permissions_level_max CHECK (level <= 5), -- Prevent excessive nesting
    CONSTRAINT permissions_sort_order_non_negative CHECK (sort_order >= 0),
    CONSTRAINT permissions_priority_non_negative CHECK (priority >= 0),
    CONSTRAINT permissions_weight_positive CHECK (weight > 0),
    CONSTRAINT permissions_version_positive CHECK (version > 0),
    CONSTRAINT permissions_no_self_parent CHECK (id != parent_id),
    CONSTRAINT permissions_risk_level_valid CHECK (risk_level IN ('low', 'medium', 'high', 'critical')),
    CONSTRAINT permissions_effect_valid CHECK (effect IN ('allow', 'deny')),
    CONSTRAINT permissions_valid_period CHECK (valid_from IS NULL OR valid_to IS NULL OR valid_from < valid_to),
    CONSTRAINT permissions_resource_not_empty CHECK (char_length(trim(resource)) > 0),
    CONSTRAINT permissions_action_not_empty CHECK (char_length(trim(action)) > 0),
    CONSTRAINT permissions_system_immutable CHECK (NOT (is_system = TRUE AND permission_type != 'system'))
);

-- Create indexes for performance optimization

-- Unique indexes
CREATE UNIQUE INDEX idx_permissions_name ON permissions (name) WHERE deleted_at IS NULL;
CREATE UNIQUE INDEX idx_permissions_code ON permissions (code) WHERE code IS NOT NULL AND deleted_at IS NULL;

-- Performance indexes
CREATE INDEX idx_permissions_status ON permissions (status) WHERE deleted_at IS NULL;
CREATE INDEX idx_permissions_permission_type ON permissions (permission_type) WHERE deleted_at IS NULL;
CREATE INDEX idx_permissions_scope ON permissions (scope) WHERE deleted_at IS NULL;
CREATE INDEX idx_permissions_category ON permissions (category) WHERE category IS NOT NULL AND deleted_at IS NULL;
CREATE INDEX idx_permissions_group ON permissions ("group") WHERE "group" IS NOT NULL AND deleted_at IS NULL;
CREATE INDEX idx_permissions_is_system ON permissions (is_system) WHERE deleted_at IS NULL;
CREATE INDEX idx_permissions_is_grantable ON permissions (is_grantable) WHERE deleted_at IS NULL;
CREATE INDEX idx_permissions_is_privileged ON permissions (is_privileged) WHERE deleted_at IS NULL;
CREATE INDEX idx_permissions_is_dangerous ON permissions (is_dangerous) WHERE deleted_at IS NULL;
CREATE INDEX idx_permissions_created_at ON permissions (created_at);
CREATE INDEX idx_permissions_updated_at ON permissions (updated_at);
CREATE INDEX idx_permissions_deleted_at ON permissions (deleted_at) WHERE deleted_at IS NOT NULL;

-- Hierarchy indexes
CREATE INDEX idx_permissions_parent_id ON permissions (parent_id) WHERE parent_id IS NOT NULL AND deleted_at IS NULL;
CREATE INDEX idx_permissions_level ON permissions (level) WHERE deleted_at IS NULL;
-- TODO: Create IMMUTABLE wrapper function for string_to_array before enabling this index
-- CREATE INDEX idx_permissions_path ON permissions USING gin(string_to_array(path, '/')) WHERE path IS NOT NULL AND deleted_at IS NULL;
CREATE INDEX idx_permissions_sort_order ON permissions (sort_order) WHERE deleted_at IS NULL;
CREATE INDEX idx_permissions_priority ON permissions (priority) WHERE deleted_at IS NULL;
CREATE INDEX idx_permissions_weight ON permissions (weight) WHERE deleted_at IS NULL;

-- Resource and action indexes
CREATE INDEX idx_permissions_resource ON permissions (resource) WHERE resource IS NOT NULL AND deleted_at IS NULL;
CREATE INDEX idx_permissions_action ON permissions (action) WHERE action IS NOT NULL AND deleted_at IS NULL;
CREATE INDEX idx_permissions_resource_action ON permissions (resource, action) WHERE resource IS NOT NULL AND action IS NOT NULL AND deleted_at IS NULL;

-- Security and risk indexes
CREATE INDEX idx_permissions_risk_level ON permissions (risk_level) WHERE deleted_at IS NULL;
CREATE INDEX idx_permissions_requires_mfa ON permissions (requires_mfa) WHERE requires_mfa = TRUE AND deleted_at IS NULL;
CREATE INDEX idx_permissions_requires_approval ON permissions (requires_approval) WHERE requires_approval = TRUE AND deleted_at IS NULL;
CREATE INDEX idx_permissions_can_delegate ON permissions (can_delegate) WHERE can_delegate = TRUE AND deleted_at IS NULL;

-- Temporal indexes
CREATE INDEX idx_permissions_valid_from ON permissions (valid_from) WHERE valid_from IS NOT NULL;
CREATE INDEX idx_permissions_valid_to ON permissions (valid_to) WHERE valid_to IS NOT NULL;
CREATE INDEX idx_permissions_expires_at ON permissions (expires_at) WHERE expires_at IS NOT NULL;
CREATE INDEX idx_permissions_currently_valid ON permissions (id) WHERE 
    status = 'active' AND deleted_at IS NULL;

-- Audit indexes
CREATE INDEX idx_permissions_created_by ON permissions (created_by) WHERE created_by IS NOT NULL;
CREATE INDEX idx_permissions_updated_by ON permissions (updated_by) WHERE updated_by IS NOT NULL;
CREATE INDEX idx_permissions_deleted_by ON permissions (deleted_by) WHERE deleted_by IS NOT NULL;

-- API and UI indexes
CREATE INDEX idx_permissions_api_endpoints ON permissions USING gin(api_endpoints) WHERE api_endpoints IS NOT NULL;
CREATE INDEX idx_permissions_http_methods ON permissions USING gin(http_methods) WHERE http_methods IS NOT NULL;
CREATE INDEX idx_permissions_ui_elements ON permissions USING gin(ui_elements) WHERE ui_elements IS NOT NULL;

-- Metadata indexes
CREATE INDEX idx_permissions_conditions ON permissions USING gin(conditions) WHERE conditions IS NOT NULL;
CREATE INDEX idx_permissions_restrictions ON permissions USING gin(restrictions) WHERE restrictions IS NOT NULL;
CREATE INDEX idx_permissions_constraints ON permissions USING gin(constraints) WHERE constraints IS NOT NULL;
CREATE INDEX idx_permissions_tags ON permissions USING gin(tags) WHERE tags IS NOT NULL;
CREATE INDEX idx_permissions_attributes ON permissions USING gin(attributes) WHERE attributes IS NOT NULL;
CREATE INDEX idx_permissions_settings ON permissions USING gin(settings) WHERE settings IS NOT NULL;
CREATE INDEX idx_permissions_metadata ON permissions USING gin(metadata) WHERE metadata IS NOT NULL;

-- Composite indexes for common queries
CREATE INDEX idx_permissions_status_permission_type ON permissions (status, permission_type) WHERE deleted_at IS NULL;
-- CREATE INDEX idx_permissions_resource_action ON permissions (resource, action) WHERE deleted_at IS NULL;
CREATE INDEX idx_permissions_grantable_status ON permissions (is_grantable, status) WHERE deleted_at IS NULL;
CREATE INDEX idx_permissions_system_status ON permissions (is_system, status) WHERE deleted_at IS NULL;
CREATE INDEX idx_permissions_scope_permission_type ON permissions (scope, permission_type) WHERE deleted_at IS NULL;
CREATE INDEX idx_permissions_privileged_status ON permissions (is_privileged, status) WHERE deleted_at IS NULL;

-- Full-text search index (commented out due to IMMUTABLE function requirement)
-- CREATE INDEX idx_permissions_search ON permissions USING gin(to_tsvector('english', COALESCE(name, '') || ' ' || COALESCE(display_name, '') || ' ' || COALESCE(description, '') || ' ' || COALESCE(category, '') || ' ' || COALESCE(subcategory, ''))) WHERE deleted_at IS NULL;

-- Create function for updated_at timestamp (if not exists)
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = CURRENT_TIMESTAMP;
    RETURN NEW;
END;
$$ language 'plpgsql';

-- Create trigger for updated_at timestamp
CREATE TRIGGER update_permissions_updated_at
    BEFORE UPDATE ON permissions
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

-- Create function to update permission path
CREATE OR REPLACE FUNCTION update_permission_path()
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
        FROM permissions 
        WHERE id = NEW.parent_id AND deleted_at IS NULL;
        
        -- Prevent circular references
        IF EXISTS (
            SELECT 1 FROM permissions 
            WHERE id = NEW.parent_id 
            AND path LIKE '%/' || NEW.id::text || '/%'
            AND deleted_at IS NULL
        ) THEN
            RAISE EXCEPTION 'Circular reference detected: permission cannot be its own ancestor';
        END IF;
        
        -- Prevent excessive nesting
        IF NEW.level > 5 THEN
            RAISE EXCEPTION 'Maximum permission hierarchy depth exceeded (5 levels)';
        END IF;
    END IF;
    
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- Create trigger for path updates
CREATE TRIGGER update_permission_path_trigger
    BEFORE INSERT OR UPDATE OF parent_id ON permissions
    FOR EACH ROW
    EXECUTE FUNCTION update_permission_path();

-- Add comments for documentation
COMMENT ON TABLE permissions IS 'Permissions table for fine-grained access control with hierarchical support';
COMMENT ON COLUMN permissions.id IS 'Unique identifier for the permission';
COMMENT ON COLUMN permissions.name IS 'Unique name of the permission';
COMMENT ON COLUMN permissions.display_name IS 'Human-readable display name for the permission';
COMMENT ON COLUMN permissions.description IS 'Detailed description of what this permission allows';
COMMENT ON COLUMN permissions.code IS 'Optional unique code for the permission';
COMMENT ON COLUMN permissions.permission_type IS 'Type of permission (system, resource, action, custom, api, ui)';
COMMENT ON COLUMN permissions.scope IS 'Scope of the permission (global, organization, project, resource, user)';
COMMENT ON COLUMN permissions.resource IS 'The resource this permission applies to';
COMMENT ON COLUMN permissions.action IS 'The action this permission allows';
COMMENT ON COLUMN permissions.effect IS 'Effect of the permission (allow, deny)';
COMMENT ON COLUMN permissions."group" IS 'Group for organizing permissions';
COMMENT ON COLUMN permissions.category IS 'High-level category for grouping permissions';
COMMENT ON COLUMN permissions.priority IS 'Priority level for permission evaluation';
COMMENT ON COLUMN permissions.weight IS 'Weight for permission precedence';
COMMENT ON COLUMN permissions.is_grantable IS 'Whether this permission can be granted to users';
COMMENT ON COLUMN permissions.is_privileged IS 'Whether this is a privileged permission';
COMMENT ON COLUMN permissions.is_dangerous IS 'Whether this permission is considered dangerous';
COMMENT ON COLUMN permissions.can_delegate IS 'Whether this permission can be delegated';
COMMENT ON COLUMN permissions.can_inherit IS 'Whether this permission can be inherited';
COMMENT ON COLUMN permissions.inheritance_rule IS 'Rule for permission inheritance';
COMMENT ON COLUMN permissions.conditions IS 'Additional conditions for permission application as JSONB';
COMMENT ON COLUMN permissions.restrictions IS 'Access restrictions as JSONB';
COMMENT ON COLUMN permissions.constraints IS 'Additional constraints as JSONB';
COMMENT ON COLUMN permissions.tags IS 'Tags for categorization as JSONB array';
COMMENT ON COLUMN permissions.attributes IS 'Additional attributes as JSONB';
COMMENT ON COLUMN permissions.settings IS 'Permission settings as JSONB';
COMMENT ON COLUMN permissions.metadata IS 'Additional flexible metadata stored as JSONB';
COMMENT ON COLUMN permissions.api_endpoints IS 'API endpoints this permission applies to';
COMMENT ON COLUMN permissions.http_methods IS 'HTTP methods this permission allows';
COMMENT ON COLUMN permissions.ui_elements IS 'UI elements this permission controls';
COMMENT ON COLUMN permissions.version IS 'Version number for optimistic locking';

-- Insert default system permissions
INSERT INTO permissions (id, name, display_name, description, code, permission_type, scope, status, is_system, category, resource, action, effect, risk_level, is_privileged, created_at, updated_at) VALUES
    -- System permissions
    (gen_random_uuid(), 'system:admin:*', 'System Administrator', 'Full system administration access', 'SYS_ADMIN', 'system', 'global', 'active', true, 'system', '*', '*', 'allow', 'critical', true, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
    (gen_random_uuid(), 'system:read', 'System Read', 'Read system information', 'SYS_READ', 'system', 'global', 'active', true, 'system', 'system', 'read', 'allow', 'low', false, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
    
    -- User management permissions
    (gen_random_uuid(), 'user:create', 'User Create', 'Create new users', 'USER_CREATE', 'resource', 'global', 'active', false, 'user_management', 'user', 'create', 'allow', 'medium', false, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
    (gen_random_uuid(), 'user:read', 'User Read', 'View user information', 'USER_READ', 'resource', 'global', 'active', false, 'user_management', 'user', 'read', 'allow', 'low', false, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
    (gen_random_uuid(), 'user:update', 'User Update', 'Update user information', 'USER_UPDATE', 'resource', 'global', 'active', false, 'user_management', 'user', 'update', 'allow', 'medium', false, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
    (gen_random_uuid(), 'user:delete', 'User Delete', 'Delete users', 'USER_DELETE', 'resource', 'global', 'active', false, 'user_management', 'user', 'delete', 'allow', 'high', true, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
    
    -- Role management permissions
    (gen_random_uuid(), 'role:create', 'Role Create', 'Create new roles', 'ROLE_CREATE', 'resource', 'global', 'active', false, 'role_management', 'role', 'create', 'allow', 'high', true, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
    (gen_random_uuid(), 'role:read', 'Role Read', 'View role information', 'ROLE_READ', 'resource', 'global', 'active', false, 'role_management', 'role', 'read', 'allow', 'low', false, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
    (gen_random_uuid(), 'role:update', 'Role Update', 'Update role information', 'ROLE_UPDATE', 'resource', 'global', 'active', false, 'role_management', 'role', 'update', 'allow', 'high', true, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
    (gen_random_uuid(), 'role:delete', 'Role Delete', 'Delete roles', 'ROLE_DELETE', 'resource', 'global', 'active', false, 'role_management', 'role', 'delete', 'allow', 'high', true, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
    (gen_random_uuid(), 'role:assign', 'Role Assign', 'Assign roles to users', 'ROLE_ASSIGN', 'action', 'global', 'active', false, 'role_management', 'role', 'assign', 'allow', 'medium', false, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
    
    -- Permission management permissions
    (gen_random_uuid(), 'permission:create', 'Permission Create', 'Create new permissions', 'PERM_CREATE', 'resource', 'global', 'active', false, 'permission_management', 'permission', 'create', 'allow', 'critical', true, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
    (gen_random_uuid(), 'permission:read', 'Permission Read', 'View permission information', 'PERM_READ', 'resource', 'global', 'active', false, 'permission_management', 'permission', 'read', 'allow', 'low', false, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
    (gen_random_uuid(), 'permission:update', 'Permission Update', 'Update permission information', 'PERM_UPDATE', 'resource', 'global', 'active', false, 'permission_management', 'permission', 'update', 'allow', 'critical', true, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
    (gen_random_uuid(), 'permission:delete', 'Permission Delete', 'Delete permissions', 'PERM_DELETE', 'resource', 'global', 'active', false, 'permission_management', 'permission', 'delete', 'allow', 'critical', true, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
    (gen_random_uuid(), 'permission:grant', 'Permission Grant', 'Grant permissions to users', 'PERM_GRANT', 'action', 'global', 'active', false, 'permission_management', 'permission', 'grant', 'allow', 'high', true, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP);

-- Grant appropriate permissions (adjust as needed for your environment)
-- GRANT SELECT, INSERT, UPDATE, DELETE ON permissions TO app_user;
-- GRANT USAGE, SELECT ON SEQUENCE permissions_id_seq TO app_user;