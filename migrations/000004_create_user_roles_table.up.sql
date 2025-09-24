-- Create user_roles table for many-to-many relationship between users and roles
-- This table manages role assignments to users with additional metadata

-- Create ENUM types for user-role relationship
CREATE TYPE assignment_status AS ENUM ('active', 'inactive', 'pending', 'expired', 'revoked');
CREATE TYPE assignment_type AS ENUM ('direct', 'inherited', 'temporary', 'conditional', 'system');

-- Create user_roles table
CREATE TABLE user_roles (
    -- Primary key and audit fields (from AuditableEntity)
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMPTZ,
    created_by UUID,
    updated_by UUID,
    deleted_by UUID,
    version BIGINT NOT NULL DEFAULT 1,

    -- Foreign key relationships
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    role_id UUID NOT NULL REFERENCES roles(id) ON DELETE CASCADE,
    
    -- Assignment properties
    status assignment_status NOT NULL DEFAULT 'active',
    type assignment_type NOT NULL DEFAULT 'direct',
    
    -- Assignment context and scope
    scope VARCHAR(50), -- e.g., 'global', 'organization', 'project'
    scope_id UUID, -- ID of the scope entity (organization_id, project_id, etc.)
    context JSONB DEFAULT '{}', -- Additional context for the assignment
    
    -- Temporal constraints
    assigned_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    effective_from TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP,
    effective_until TIMESTAMPTZ,
    last_used_at TIMESTAMPTZ,
    
    -- Assignment metadata
    assigned_by UUID, -- Who assigned this role
    assignment_reason TEXT, -- Reason for assignment
    assignment_source VARCHAR(50), -- e.g., 'manual', 'automatic', 'import', 'api'
    
    -- Approval workflow
    requires_approval BOOLEAN NOT NULL DEFAULT FALSE,
    approved_by UUID,
    approved_at TIMESTAMPTZ,
    approval_notes TEXT,
    
    -- Inheritance and delegation
    inherited_from UUID REFERENCES user_roles(id) ON DELETE SET NULL,
    can_delegate BOOLEAN NOT NULL DEFAULT FALSE,
    delegation_level INTEGER NOT NULL DEFAULT 0,
    
    -- Conditions and restrictions
    conditions JSONB DEFAULT '{}', -- Conditions for role activation
    restrictions JSONB DEFAULT '{}', -- Restrictions on role usage
    
    -- Usage tracking
    usage_count BIGINT NOT NULL DEFAULT 0,
    last_activity_at TIMESTAMPTZ,
    
    -- Additional metadata
    metadata JSONB DEFAULT '{}',
    tags TEXT[] DEFAULT '{}',
    notes TEXT,
    
    -- Constraints
    CONSTRAINT user_roles_version_positive CHECK (version > 0),
    CONSTRAINT user_roles_delegation_level_non_negative CHECK (delegation_level >= 0),
    CONSTRAINT user_roles_delegation_level_max CHECK (delegation_level <= 3), -- Prevent excessive delegation
    CONSTRAINT user_roles_usage_count_non_negative CHECK (usage_count >= 0),
    CONSTRAINT user_roles_effective_period CHECK (effective_from IS NULL OR effective_until IS NULL OR effective_from < effective_until),
    CONSTRAINT user_roles_no_self_inheritance CHECK (id != inherited_from),
    CONSTRAINT user_roles_approval_consistency CHECK (
        (requires_approval = FALSE) OR 
        (requires_approval = TRUE AND approved_by IS NOT NULL AND approved_at IS NOT NULL)
    ),
    CONSTRAINT user_roles_assignment_source_valid CHECK (
        assignment_source IN ('manual', 'automatic', 'import', 'api', 'system', 'inheritance', 'delegation')
    )
);

-- Create unique constraint to prevent duplicate active assignments
CREATE UNIQUE INDEX idx_user_roles_unique_active ON user_roles (user_id, role_id, scope, scope_id) 
    WHERE status = 'active' AND deleted_at IS NULL;

-- Create indexes for performance optimization

-- Foreign key indexes
CREATE INDEX idx_user_roles_user_id ON user_roles (user_id) WHERE deleted_at IS NULL;
CREATE INDEX idx_user_roles_role_id ON user_roles (role_id) WHERE deleted_at IS NULL;
CREATE INDEX idx_user_roles_user_role ON user_roles (user_id, role_id) WHERE deleted_at IS NULL;

-- Status and type indexes
CREATE INDEX idx_user_roles_status ON user_roles (status) WHERE deleted_at IS NULL;
CREATE INDEX idx_user_roles_type ON user_roles (type) WHERE deleted_at IS NULL;
CREATE INDEX idx_user_roles_status_type ON user_roles (status, type) WHERE deleted_at IS NULL;

-- Scope indexes
CREATE INDEX idx_user_roles_scope ON user_roles (scope) WHERE scope IS NOT NULL AND deleted_at IS NULL;
CREATE INDEX idx_user_roles_scope_id ON user_roles (scope_id) WHERE scope_id IS NOT NULL AND deleted_at IS NULL;
CREATE INDEX idx_user_roles_scope_full ON user_roles (scope, scope_id) WHERE scope IS NOT NULL AND scope_id IS NOT NULL AND deleted_at IS NULL;

-- Temporal indexes
CREATE INDEX idx_user_roles_assigned_at ON user_roles (assigned_at);
CREATE INDEX idx_user_roles_effective_from ON user_roles (effective_from) WHERE effective_from IS NOT NULL;
CREATE INDEX idx_user_roles_effective_until ON user_roles (effective_until) WHERE effective_until IS NOT NULL;
CREATE INDEX idx_user_roles_last_used_at ON user_roles (last_used_at) WHERE last_used_at IS NOT NULL;
CREATE INDEX idx_user_roles_last_activity_at ON user_roles (last_activity_at) WHERE last_activity_at IS NOT NULL;

-- Currently effective assignments (commented out due to CURRENT_TIMESTAMP not being IMMUTABLE)
-- CREATE INDEX idx_user_roles_currently_effective ON user_roles (user_id, role_id) WHERE 
--     status = 'active' AND 
--     (effective_from IS NULL OR effective_from <= CURRENT_TIMESTAMP) AND 
--     (effective_until IS NULL OR effective_until > CURRENT_TIMESTAMP) AND 
--     deleted_at IS NULL;

-- Assignment tracking indexes
CREATE INDEX idx_user_roles_assigned_by ON user_roles (assigned_by) WHERE assigned_by IS NOT NULL;
CREATE INDEX idx_user_roles_assignment_source ON user_roles (assignment_source) WHERE deleted_at IS NULL;

-- Approval workflow indexes
CREATE INDEX idx_user_roles_requires_approval ON user_roles (requires_approval) WHERE requires_approval = TRUE AND deleted_at IS NULL;
CREATE INDEX idx_user_roles_approved_by ON user_roles (approved_by) WHERE approved_by IS NOT NULL;
CREATE INDEX idx_user_roles_approved_at ON user_roles (approved_at) WHERE approved_at IS NOT NULL;
CREATE INDEX idx_user_roles_pending_approval ON user_roles (id) WHERE 
    requires_approval = TRUE AND approved_by IS NULL AND status = 'pending' AND deleted_at IS NULL;

-- Inheritance and delegation indexes
CREATE INDEX idx_user_roles_inherited_from ON user_roles (inherited_from) WHERE inherited_from IS NOT NULL AND deleted_at IS NULL;
CREATE INDEX idx_user_roles_can_delegate ON user_roles (can_delegate) WHERE can_delegate = TRUE AND deleted_at IS NULL;
CREATE INDEX idx_user_roles_delegation_level ON user_roles (delegation_level) WHERE delegation_level > 0 AND deleted_at IS NULL;

-- Usage tracking indexes
CREATE INDEX idx_user_roles_usage_count ON user_roles (usage_count) WHERE usage_count > 0;
CREATE INDEX idx_user_roles_high_usage ON user_roles (user_id, role_id, usage_count) WHERE usage_count > 100 AND deleted_at IS NULL;

-- Audit indexes
CREATE INDEX idx_user_roles_created_at ON user_roles (created_at);
CREATE INDEX idx_user_roles_updated_at ON user_roles (updated_at);
CREATE INDEX idx_user_roles_deleted_at ON user_roles (deleted_at) WHERE deleted_at IS NOT NULL;
CREATE INDEX idx_user_roles_created_by ON user_roles (created_by) WHERE created_by IS NOT NULL;
CREATE INDEX idx_user_roles_updated_by ON user_roles (updated_by) WHERE updated_by IS NOT NULL;
CREATE INDEX idx_user_roles_deleted_by ON user_roles (deleted_by) WHERE deleted_by IS NOT NULL;

-- Metadata indexes
CREATE INDEX idx_user_roles_context ON user_roles USING gin(context) WHERE context IS NOT NULL;
CREATE INDEX idx_user_roles_conditions ON user_roles USING gin(conditions) WHERE conditions IS NOT NULL;
CREATE INDEX idx_user_roles_restrictions ON user_roles USING gin(restrictions) WHERE restrictions IS NOT NULL;
CREATE INDEX idx_user_roles_metadata ON user_roles USING gin(metadata) WHERE metadata IS NOT NULL;
CREATE INDEX idx_user_roles_tags ON user_roles USING gin(tags) WHERE tags IS NOT NULL;

-- Composite indexes for common queries
CREATE INDEX idx_user_roles_user_status ON user_roles (user_id, status) WHERE deleted_at IS NULL;
CREATE INDEX idx_user_roles_role_status ON user_roles (role_id, status) WHERE deleted_at IS NULL;
CREATE INDEX idx_user_roles_user_effective ON user_roles (user_id, effective_from, effective_until) WHERE deleted_at IS NULL;
CREATE INDEX idx_user_roles_role_effective ON user_roles (role_id, effective_from, effective_until) WHERE deleted_at IS NULL;
CREATE INDEX idx_user_roles_scope_status ON user_roles (scope, scope_id, status) WHERE scope IS NOT NULL AND deleted_at IS NULL;

-- Full-text search index (commented out due to IMMUTABLE function requirement)
-- CREATE INDEX idx_user_roles_search ON user_roles USING gin(to_tsvector('english', COALESCE(assignment_reason, '') || ' ' || COALESCE(approval_notes, '') || ' ' || COALESCE(notes, ''))) WHERE deleted_at IS NULL;

-- Create function for updated_at timestamp (if not exists)
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = CURRENT_TIMESTAMP;
    RETURN NEW;
END;
$$ language 'plpgsql';

-- Create trigger for updated_at timestamp
CREATE TRIGGER update_user_roles_updated_at
    BEFORE UPDATE ON user_roles
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

-- Create function to validate role assignment
CREATE OR REPLACE FUNCTION validate_user_role_assignment()
RETURNS TRIGGER AS $$
BEGIN
    -- Check if user exists and is active
    IF NOT EXISTS (
        SELECT 1 FROM users 
        WHERE id = NEW.user_id 
        AND status = 'active' 
        AND deleted_at IS NULL
    ) THEN
        RAISE EXCEPTION 'Cannot assign role to inactive or non-existent user';
    END IF;
    
    -- Check if role exists and is active
    IF NOT EXISTS (
        SELECT 1 FROM roles 
        WHERE id = NEW.role_id 
        AND status = 'active' 
        AND deleted_at IS NULL
    ) THEN
        RAISE EXCEPTION 'Cannot assign inactive or non-existent role';
    END IF;
    
    -- Validate delegation level
    IF NEW.delegation_level > 0 AND NEW.inherited_from IS NULL THEN
        RAISE EXCEPTION 'Delegation level can only be set for inherited roles';
    END IF;
    
    -- Validate inheritance chain
    IF NEW.inherited_from IS NOT NULL THEN
        -- Check for circular inheritance
        IF EXISTS (
            WITH RECURSIVE inheritance_chain AS (
                SELECT id, inherited_from, 1 as depth
                FROM user_roles 
                WHERE id = NEW.inherited_from
                
                UNION ALL
                
                SELECT ur.id, ur.inherited_from, ic.depth + 1
                FROM user_roles ur
                JOIN inheritance_chain ic ON ur.id = ic.inherited_from
                WHERE ic.depth < 10 -- Prevent infinite recursion
            )
            SELECT 1 FROM inheritance_chain WHERE id = NEW.id
        ) THEN
            RAISE EXCEPTION 'Circular inheritance detected in role assignment';
        END IF;
    END IF;
    
    -- Set default values
    IF NEW.assigned_at IS NULL THEN
        NEW.assigned_at := CURRENT_TIMESTAMP;
    END IF;
    
    IF NEW.effective_from IS NULL THEN
        NEW.effective_from := CURRENT_TIMESTAMP;
    END IF;
    
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- Create trigger for role assignment validation
CREATE TRIGGER validate_user_role_assignment_trigger
    BEFORE INSERT OR UPDATE ON user_roles
    FOR EACH ROW
    EXECUTE FUNCTION validate_user_role_assignment();

-- Create function to update usage statistics
CREATE OR REPLACE FUNCTION update_user_role_usage()
RETURNS TRIGGER AS $$
BEGIN
    -- Update usage count and last activity timestamp
    NEW.usage_count := OLD.usage_count + 1;
    NEW.last_activity_at := CURRENT_TIMESTAMP;
    NEW.last_used_at := CURRENT_TIMESTAMP;
    
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- Add comments for documentation
COMMENT ON TABLE user_roles IS 'Many-to-many relationship table between users and roles with assignment metadata';
COMMENT ON COLUMN user_roles.id IS 'Unique identifier for the user-role assignment';
COMMENT ON COLUMN user_roles.user_id IS 'Foreign key reference to users table';
COMMENT ON COLUMN user_roles.role_id IS 'Foreign key reference to roles table';
COMMENT ON COLUMN user_roles.status IS 'Current status of the role assignment';
COMMENT ON COLUMN user_roles.type IS 'Type of assignment (direct, inherited, temporary, etc.)';
COMMENT ON COLUMN user_roles.scope IS 'Scope of the role assignment (global, organization, project, etc.)';
COMMENT ON COLUMN user_roles.scope_id IS 'ID of the scope entity this assignment applies to';
COMMENT ON COLUMN user_roles.effective_from IS 'When this role assignment becomes effective';
COMMENT ON COLUMN user_roles.effective_until IS 'When this role assignment expires';
COMMENT ON COLUMN user_roles.assigned_by IS 'User who made this role assignment';
COMMENT ON COLUMN user_roles.assignment_reason IS 'Reason for this role assignment';
COMMENT ON COLUMN user_roles.inherited_from IS 'Parent assignment this role was inherited from';
COMMENT ON COLUMN user_roles.delegation_level IS 'Level of delegation (0 = direct, 1+ = delegated)';
COMMENT ON COLUMN user_roles.conditions IS 'Conditions that must be met for role to be active';
COMMENT ON COLUMN user_roles.restrictions IS 'Restrictions on how this role can be used';
COMMENT ON COLUMN user_roles.usage_count IS 'Number of times this role assignment has been used';
COMMENT ON COLUMN user_roles.context IS 'Additional context information for the assignment';
COMMENT ON COLUMN user_roles.metadata IS 'Additional flexible metadata stored as JSONB';
COMMENT ON COLUMN user_roles.version IS 'Version number for optimistic locking';

-- Grant appropriate permissions (adjust as needed for your environment)
-- GRANT SELECT, INSERT, UPDATE, DELETE ON user_roles TO app_user;
-- GRANT USAGE, SELECT ON SEQUENCE user_roles_id_seq TO app_user;