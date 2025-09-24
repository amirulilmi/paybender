-- Create role_permissions table for role-permission relationships
-- This table manages the many-to-many relationship between roles and permissions

-- Create ENUM types for role-permission assignments
CREATE TYPE permission_assignment_status AS ENUM (
    'active',
    'inactive',
    'suspended',
    'revoked',
    'pending_approval',
    'denied'
);

CREATE TYPE permission_assignment_type AS ENUM (
    'direct',
    'inherited',
    'delegated',
    'temporary',
    'conditional',
    'system_generated'
);

-- Create role_permissions table
CREATE TABLE role_permissions (
    -- Primary identifiers
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    role_id UUID NOT NULL,
    permission_id UUID NOT NULL,
    
    -- Assignment properties
    assignment_status permission_assignment_status NOT NULL DEFAULT 'active',
    assignment_type permission_assignment_type NOT NULL DEFAULT 'direct',
    priority INTEGER NOT NULL DEFAULT 0,
    weight DECIMAL(5,2) NOT NULL DEFAULT 1.0,
    
    -- Scope and context
    scope VARCHAR(100),
    scope_id UUID,
    context JSONB DEFAULT '{}',
    
    -- Temporal constraints
    assigned_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    effective_from TIMESTAMPTZ,
    effective_until TIMESTAMPTZ,
    last_used_at TIMESTAMPTZ,
    last_activity_at TIMESTAMPTZ,
    
    -- Approval workflow
    requires_approval BOOLEAN NOT NULL DEFAULT false,
    assigned_by UUID,
    approved_by UUID,
    approved_at TIMESTAMPTZ,
    approval_notes TEXT,
    assignment_source VARCHAR(100),
    
    -- Inheritance and delegation
    inherited_from UUID,
    can_delegate BOOLEAN NOT NULL DEFAULT false,
    delegation_level INTEGER NOT NULL DEFAULT 0,
    delegation_path TEXT[],
    
    -- Conditions and restrictions
    conditions JSONB DEFAULT '{}',
    restrictions JSONB DEFAULT '{}',
    resource_filters JSONB DEFAULT '{}',
    
    -- Usage tracking
    usage_count INTEGER NOT NULL DEFAULT 0,
    last_usage_context JSONB DEFAULT '{}',
    usage_statistics JSONB DEFAULT '{}',
    
    -- Metadata and tags
    metadata JSONB DEFAULT '{}',
    tags TEXT[],
    notes TEXT,
    
    -- Audit fields
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMPTZ,
    created_by UUID,
    updated_by UUID,
    deleted_by UUID,
    
    -- Constraints
    CONSTRAINT fk_role_permissions_role FOREIGN KEY (role_id) REFERENCES roles(id) ON DELETE CASCADE,
    CONSTRAINT fk_role_permissions_permission FOREIGN KEY (permission_id) REFERENCES permissions(id) ON DELETE CASCADE,
    CONSTRAINT fk_role_permissions_assigned_by FOREIGN KEY (assigned_by) REFERENCES users(id),
    CONSTRAINT fk_role_permissions_approved_by FOREIGN KEY (approved_by) REFERENCES users(id),
    CONSTRAINT fk_role_permissions_inherited_from FOREIGN KEY (inherited_from) REFERENCES role_permissions(id),
    CONSTRAINT fk_role_permissions_created_by FOREIGN KEY (created_by) REFERENCES users(id),
    CONSTRAINT fk_role_permissions_updated_by FOREIGN KEY (updated_by) REFERENCES users(id),
    CONSTRAINT fk_role_permissions_deleted_by FOREIGN KEY (deleted_by) REFERENCES users(id),
    
    -- Business logic constraints
    CONSTRAINT chk_role_permissions_priority CHECK (priority >= 0 AND priority <= 1000),
    CONSTRAINT chk_role_permissions_weight CHECK (weight >= 0.0 AND weight <= 100.0),
    CONSTRAINT chk_role_permissions_delegation_level CHECK (delegation_level >= 0 AND delegation_level <= 10),
    CONSTRAINT chk_role_permissions_usage_count CHECK (usage_count >= 0),
    CONSTRAINT chk_role_permissions_effective_dates CHECK (
        effective_from IS NULL OR effective_until IS NULL OR effective_from <= effective_until
    ),
    CONSTRAINT chk_role_permissions_approval_consistency CHECK (
        (requires_approval = false) OR 
        (requires_approval = true AND assignment_status IN ('pending_approval', 'active', 'denied'))
    ),
    CONSTRAINT chk_role_permissions_approved_fields CHECK (
        (approved_by IS NULL AND approved_at IS NULL) OR 
        (approved_by IS NOT NULL AND approved_at IS NOT NULL)
    ),
    CONSTRAINT chk_role_permissions_inheritance_consistency CHECK (
        (assignment_type != 'inherited') OR 
        (assignment_type = 'inherited' AND inherited_from IS NOT NULL)
    ),
    CONSTRAINT chk_role_permissions_delegation_consistency CHECK (
        (assignment_type != 'delegated') OR 
        (assignment_type = 'delegated' AND delegation_level > 0)
    )
);

-- Create unique constraint for active role-permission assignments
CREATE UNIQUE INDEX idx_role_permissions_unique_active 
ON role_permissions (role_id, permission_id, scope, scope_id) 
WHERE assignment_status = 'active' AND deleted_at IS NULL;

-- Performance indexes
CREATE INDEX idx_role_permissions_role_id ON role_permissions (role_id) WHERE deleted_at IS NULL;
CREATE INDEX idx_role_permissions_permission_id ON role_permissions (permission_id) WHERE deleted_at IS NULL;
CREATE INDEX idx_role_permissions_role_permission ON role_permissions (role_id, permission_id) WHERE deleted_at IS NULL;
CREATE INDEX idx_role_permissions_status ON role_permissions (assignment_status) WHERE deleted_at IS NULL;
CREATE INDEX idx_role_permissions_type ON role_permissions (assignment_type) WHERE deleted_at IS NULL;
CREATE INDEX idx_role_permissions_status_type ON role_permissions (assignment_status, assignment_type) WHERE deleted_at IS NULL;

-- Scope and context indexes
CREATE INDEX idx_role_permissions_scope ON role_permissions (scope) WHERE deleted_at IS NULL;
CREATE INDEX idx_role_permissions_scope_id ON role_permissions (scope_id) WHERE deleted_at IS NULL;
CREATE INDEX idx_role_permissions_scope_full ON role_permissions (scope, scope_id) WHERE deleted_at IS NULL;

-- Temporal indexes
CREATE INDEX idx_role_permissions_assigned_at ON role_permissions (assigned_at) WHERE deleted_at IS NULL;
CREATE INDEX idx_role_permissions_effective_from ON role_permissions (effective_from) WHERE deleted_at IS NULL;
CREATE INDEX idx_role_permissions_effective_until ON role_permissions (effective_until) WHERE deleted_at IS NULL;
CREATE INDEX idx_role_permissions_last_used_at ON role_permissions (last_used_at) WHERE deleted_at IS NULL;
CREATE INDEX idx_role_permissions_last_activity_at ON role_permissions (last_activity_at) WHERE deleted_at IS NULL;

-- Currently effective permissions index (commented out due to CURRENT_TIMESTAMP not being IMMUTABLE)
-- TODO: Create an IMMUTABLE wrapper function for CURRENT_TIMESTAMP to enable this index
-- CREATE INDEX idx_role_permissions_currently_effective 
-- ON role_permissions (role_id, permission_id, assignment_status) 
-- WHERE assignment_status = 'active' 
--   AND deleted_at IS NULL 
--   AND (effective_from IS NULL OR effective_from <= CURRENT_TIMESTAMP) 
--   AND (effective_until IS NULL OR effective_until > CURRENT_TIMESTAMP);

-- Approval workflow indexes
CREATE INDEX idx_role_permissions_assigned_by ON role_permissions (assigned_by) WHERE deleted_at IS NULL;
CREATE INDEX idx_role_permissions_assignment_source ON role_permissions (assignment_source) WHERE deleted_at IS NULL;
CREATE INDEX idx_role_permissions_requires_approval ON role_permissions (requires_approval) WHERE deleted_at IS NULL;
CREATE INDEX idx_role_permissions_approved_by ON role_permissions (approved_by) WHERE deleted_at IS NULL;
CREATE INDEX idx_role_permissions_approved_at ON role_permissions (approved_at) WHERE deleted_at IS NULL;
CREATE INDEX idx_role_permissions_pending_approval ON role_permissions (role_id, assignment_status) WHERE assignment_status = 'pending_approval' AND deleted_at IS NULL;

-- Inheritance and delegation indexes
CREATE INDEX idx_role_permissions_inherited_from ON role_permissions (inherited_from) WHERE deleted_at IS NULL;
CREATE INDEX idx_role_permissions_can_delegate ON role_permissions (can_delegate) WHERE deleted_at IS NULL;
CREATE INDEX idx_role_permissions_delegation_level ON role_permissions (delegation_level) WHERE deleted_at IS NULL;

-- Usage tracking indexes
CREATE INDEX idx_role_permissions_usage_count ON role_permissions (usage_count) WHERE deleted_at IS NULL;
CREATE INDEX idx_role_permissions_high_usage ON role_permissions (role_id, usage_count) WHERE usage_count > 100 AND deleted_at IS NULL;

-- Audit indexes
CREATE INDEX idx_role_permissions_created_at ON role_permissions (created_at) WHERE deleted_at IS NULL;
CREATE INDEX idx_role_permissions_updated_at ON role_permissions (updated_at) WHERE deleted_at IS NULL;
CREATE INDEX idx_role_permissions_deleted_at ON role_permissions (deleted_at) WHERE deleted_at IS NOT NULL;
CREATE INDEX idx_role_permissions_created_by ON role_permissions (created_by) WHERE deleted_at IS NULL;
CREATE INDEX idx_role_permissions_updated_by ON role_permissions (updated_by) WHERE deleted_at IS NULL;
CREATE INDEX idx_role_permissions_deleted_by ON role_permissions (deleted_by) WHERE deleted_at IS NOT NULL;

-- JSONB indexes for efficient querying
CREATE INDEX idx_role_permissions_context ON role_permissions USING GIN (context) WHERE deleted_at IS NULL;
CREATE INDEX idx_role_permissions_conditions ON role_permissions USING GIN (conditions) WHERE deleted_at IS NULL;
CREATE INDEX idx_role_permissions_restrictions ON role_permissions USING GIN (restrictions) WHERE deleted_at IS NULL;
CREATE INDEX idx_role_permissions_resource_filters ON role_permissions USING GIN (resource_filters) WHERE deleted_at IS NULL;
CREATE INDEX idx_role_permissions_metadata ON role_permissions USING GIN (metadata) WHERE deleted_at IS NULL;
CREATE INDEX idx_role_permissions_usage_statistics ON role_permissions USING GIN (usage_statistics) WHERE deleted_at IS NULL;

-- Array indexes
CREATE INDEX idx_role_permissions_tags ON role_permissions USING GIN (tags) WHERE deleted_at IS NULL;
CREATE INDEX idx_role_permissions_delegation_path ON role_permissions USING GIN (delegation_path) WHERE deleted_at IS NULL;

-- Composite indexes for common queries
CREATE INDEX idx_role_permissions_role_status ON role_permissions (role_id, assignment_status) WHERE deleted_at IS NULL;
CREATE INDEX idx_role_permissions_permission_status ON role_permissions (permission_id, assignment_status) WHERE deleted_at IS NULL;
CREATE INDEX idx_role_permissions_role_effective ON role_permissions (role_id, effective_from, effective_until) WHERE deleted_at IS NULL;
CREATE INDEX idx_role_permissions_permission_effective ON role_permissions (permission_id, effective_from, effective_until) WHERE deleted_at IS NULL;
CREATE INDEX idx_role_permissions_scope_status ON role_permissions (scope, scope_id, assignment_status) WHERE deleted_at IS NULL;
CREATE INDEX idx_role_permissions_priority_weight ON role_permissions (priority DESC, weight DESC) WHERE deleted_at IS NULL;

-- Full-text search index (commented out due to to_tsvector not being IMMUTABLE)
-- TODO: Create an IMMUTABLE wrapper function for to_tsvector to enable this index
-- CREATE INDEX idx_role_permissions_search ON role_permissions USING GIN (
--     to_tsvector('english', COALESCE(notes, '') || ' ' || COALESCE(approval_notes, ''))
-- ) WHERE deleted_at IS NULL;

-- Create function for updated_at timestamp (if not exists)
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = CURRENT_TIMESTAMP;
    RETURN NEW;
END;
$$ language 'plpgsql';

-- Create trigger for updated_at
CREATE TRIGGER update_role_permissions_updated_at
    BEFORE UPDATE ON role_permissions
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

-- Create function to validate role-permission assignments
CREATE OR REPLACE FUNCTION validate_role_permission_assignment()
RETURNS TRIGGER AS $$
BEGIN
    -- Validate role exists and is active
    IF NOT EXISTS (
        SELECT 1 FROM roles 
        WHERE id = NEW.role_id 
        AND status = 'active' 
        AND deleted_at IS NULL
    ) THEN
        RAISE EXCEPTION 'Role must exist and be active for permission assignment';
    END IF;
    
    -- Validate permission exists and is active
    IF NOT EXISTS (
        SELECT 1 FROM permissions 
        WHERE id = NEW.permission_id 
        AND status = 'active' 
        AND deleted_at IS NULL
    ) THEN
        RAISE EXCEPTION 'Permission must exist and be active for role assignment';
    END IF;
    
    -- Validate inheritance chain doesn't create cycles
    IF NEW.inherited_from IS NOT NULL THEN
        IF NEW.inherited_from = NEW.id THEN
            RAISE EXCEPTION 'Role-permission assignment cannot inherit from itself';
        END IF;
        
        -- Check for circular inheritance (simplified check)
        IF EXISTS (
            WITH RECURSIVE inheritance_chain AS (
                SELECT id, inherited_from, 1 as depth
                FROM role_permissions 
                WHERE id = NEW.inherited_from
                
                UNION ALL
                
                SELECT rp.id, rp.inherited_from, ic.depth + 1
                FROM role_permissions rp
                JOIN inheritance_chain ic ON rp.id = ic.inherited_from
                WHERE ic.depth < 10
            )
            SELECT 1 FROM inheritance_chain WHERE inherited_from = NEW.id
        ) THEN
            RAISE EXCEPTION 'Circular inheritance detected in role-permission assignment';
        END IF;
    END IF;
    
    -- Update usage statistics if this is an update
    IF TG_OP = 'UPDATE' AND OLD.last_used_at != NEW.last_used_at THEN
        NEW.usage_count = OLD.usage_count + 1;
        NEW.usage_statistics = jsonb_set(
            COALESCE(NEW.usage_statistics, '{}'),
            '{last_increment}',
            to_jsonb(CURRENT_TIMESTAMP)
        );
    END IF;
    
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- Create trigger for role-permission assignment validation
CREATE TRIGGER validate_role_permission_assignment_trigger
    BEFORE INSERT OR UPDATE ON role_permissions
    FOR EACH ROW
    EXECUTE FUNCTION validate_role_permission_assignment();

-- Create function to update permission usage statistics
CREATE OR REPLACE FUNCTION update_role_permission_usage()
RETURNS TRIGGER AS $$
BEGIN
    -- Update role usage statistics
    UPDATE roles 
    SET 
        usage_statistics = jsonb_set(
            COALESCE(usage_statistics, '{}'),
            '{permission_assignments}',
            to_jsonb(COALESCE((usage_statistics->>'permission_assignments')::integer, 0) + 1)
        ),
        updated_at = CURRENT_TIMESTAMP
    WHERE id = NEW.role_id;
    
    -- Update permission usage statistics
    UPDATE permissions 
    SET 
        usage_statistics = jsonb_set(
            COALESCE(usage_statistics, '{}'),
            '{role_assignments}',
            to_jsonb(COALESCE((usage_statistics->>'role_assignments')::integer, 0) + 1)
        ),
        updated_at = CURRENT_TIMESTAMP
    WHERE id = NEW.permission_id;
    
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- Create trigger for usage statistics updates
CREATE TRIGGER update_role_permission_usage_trigger
    AFTER INSERT ON role_permissions
    FOR EACH ROW
    EXECUTE FUNCTION update_role_permission_usage();

-- Add table comment
COMMENT ON TABLE role_permissions IS 'Role-permission assignments for RBAC system with advanced features including inheritance, delegation, temporal constraints, and approval workflows';

-- Add column comments
COMMENT ON COLUMN role_permissions.id IS 'Unique identifier for the role-permission assignment';
COMMENT ON COLUMN role_permissions.role_id IS 'Reference to the role being assigned the permission';
COMMENT ON COLUMN role_permissions.permission_id IS 'Reference to the permission being assigned to the role';
COMMENT ON COLUMN role_permissions.assignment_status IS 'Current status of the permission assignment';
COMMENT ON COLUMN role_permissions.assignment_type IS 'Type of assignment (direct, inherited, delegated, etc.)';
COMMENT ON COLUMN role_permissions.priority IS 'Priority level for permission resolution conflicts';
COMMENT ON COLUMN role_permissions.weight IS 'Weight factor for permission calculations';
COMMENT ON COLUMN role_permissions.scope IS 'Scope context for the permission assignment';
COMMENT ON COLUMN role_permissions.scope_id IS 'Specific scope identifier (e.g., organization, project)';
COMMENT ON COLUMN role_permissions.context IS 'Additional context data for the assignment';
COMMENT ON COLUMN role_permissions.assigned_at IS 'Timestamp when the permission was assigned';
COMMENT ON COLUMN role_permissions.effective_from IS 'When the permission assignment becomes effective';
COMMENT ON COLUMN role_permissions.effective_until IS 'When the permission assignment expires';
COMMENT ON COLUMN role_permissions.last_used_at IS 'Last time this permission was used';
COMMENT ON COLUMN role_permissions.last_activity_at IS 'Last activity timestamp for this assignment';
COMMENT ON COLUMN role_permissions.requires_approval IS 'Whether this assignment requires approval';
COMMENT ON COLUMN role_permissions.assigned_by IS 'User who assigned this permission';
COMMENT ON COLUMN role_permissions.approved_by IS 'User who approved this assignment';
COMMENT ON COLUMN role_permissions.approved_at IS 'Timestamp of approval';
COMMENT ON COLUMN role_permissions.approval_notes IS 'Notes from the approval process';
COMMENT ON COLUMN role_permissions.assignment_source IS 'Source system or process that created this assignment';
COMMENT ON COLUMN role_permissions.inherited_from IS 'Parent assignment this was inherited from';
COMMENT ON COLUMN role_permissions.can_delegate IS 'Whether this permission can be delegated';
COMMENT ON COLUMN role_permissions.delegation_level IS 'Current delegation level (0 = original)';
COMMENT ON COLUMN role_permissions.delegation_path IS 'Path of delegation from original assignment';
COMMENT ON COLUMN role_permissions.conditions IS 'Conditional rules for permission activation';
COMMENT ON COLUMN role_permissions.restrictions IS 'Restrictions on permission usage';
COMMENT ON COLUMN role_permissions.resource_filters IS 'Resource-specific filters for the permission';
COMMENT ON COLUMN role_permissions.usage_count IS 'Number of times this permission has been used';
COMMENT ON COLUMN role_permissions.last_usage_context IS 'Context of the last permission usage';
COMMENT ON COLUMN role_permissions.usage_statistics IS 'Detailed usage statistics and analytics';
COMMENT ON COLUMN role_permissions.metadata IS 'Additional metadata for the assignment';
COMMENT ON COLUMN role_permissions.tags IS 'Tags for categorization and filtering';
COMMENT ON COLUMN role_permissions.notes IS 'Administrative notes about the assignment';