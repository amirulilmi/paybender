-- Create audit_logs table for comprehensive activity tracking
-- This table stores all system activities for compliance and security monitoring

-- Create ENUM types for audit logs
CREATE TYPE audit_action AS ENUM (
    'login',
    'logout',
    'login_failed',
    'password_change',
    'password_reset',
    'two_factor_enable',
    'two_factor_disable',
    'email_verify',
    'account_lock',
    'account_unlock',
    'user_create',
    'user_update',
    'user_delete',
    'user_activate',
    'user_deactivate',
    'user_suspend',
    'profile_update',
    'role_assign',
    'role_revoke',
    'role_create',
    'role_update',
    'role_delete',
    'permission_grant',
    'permission_revoke',
    'system_access',
    'system_config',
    'system_maintenance',
    'data_export',
    'data_import',
    'backup_create',
    'backup_restore',
    'resource_create',
    'resource_read',
    'resource_update',
    'resource_delete',
    'resource_access',
    'security_violation',
    'access_denied',
    'suspicious_activity',
    'brute_force_attempt',
    'unauthorized_access'
);

CREATE TYPE audit_severity AS ENUM (
    'low',
    'medium',
    'high',
    'critical'
);

CREATE TYPE audit_result AS ENUM (
    'success',
    'failure',
    'error',
    'blocked',
    'pending'
);

CREATE TYPE audit_category AS ENUM (
    'authentication',
    'authorization',
    'data_access',
    'data_modification',
    'system_administration',
    'user_management',
    'security',
    'compliance',
    'performance',
    'error',
    'business_logic',
    'integration',
    'other'
);

-- Create audit_logs table
CREATE TABLE audit_logs (
    -- Primary identification
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    
    -- Base model fields
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMPTZ,
    
    -- Auditable model fields
    created_by UUID REFERENCES users(id) ON DELETE SET NULL,
    updated_by UUID REFERENCES users(id) ON DELETE SET NULL,
    deleted_by UUID REFERENCES users(id) ON DELETE SET NULL,
    
    -- Core audit fields
    action audit_action NOT NULL,
    result audit_result NOT NULL,
    severity audit_severity NOT NULL DEFAULT 'low',
    category audit_category NOT NULL,
    description TEXT,
    message TEXT,
    
    -- User and actor information
    user_id UUID REFERENCES users(id) ON DELETE SET NULL,
    actor_id UUID REFERENCES users(id) ON DELETE SET NULL,
    actor_type VARCHAR(50) DEFAULT 'user',
    actor_name VARCHAR(200),
    
    -- Resource information
    resource_type VARCHAR(100),
    resource_id UUID,
    resource_name VARCHAR(255),
    resource_path VARCHAR(500),
    
    -- Request and response information
    request_method VARCHAR(10),
    request_path VARCHAR(500),
    request_query TEXT,
    request_body TEXT,
    response_code INTEGER,
    response_size BIGINT,
    
    -- Timing information
    timestamp TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    duration INTERVAL,
    processed_at TIMESTAMPTZ,
    
    -- Network and location information
    ip_address VARCHAR(45),
    user_agent VARCHAR(1000),
    referer VARCHAR(500),
    forwarded_for VARCHAR(255),
    geo_location VARCHAR(255),
    country_code VARCHAR(2),
    region VARCHAR(100),
    city VARCHAR(100),
    latitude DECIMAL(10,8),
    longitude DECIMAL(11,8),
    
    -- Session and device information
    session_id VARCHAR(255),
    device_id VARCHAR(255),
    device_type VARCHAR(50),
    platform VARCHAR(50),
    browser VARCHAR(100),
    operating_system VARCHAR(100),
    
    -- Application context
    application VARCHAR(100),
    module VARCHAR(100),
    component VARCHAR(100),
    version VARCHAR(50),
    environment VARCHAR(50),
    request_id VARCHAR(255),
    correlation_id VARCHAR(255),
    trace_id VARCHAR(255),
    span_id VARCHAR(255),
    
    -- Error and exception information
    error_message TEXT,
    error_code VARCHAR(100),
    stack_trace TEXT,
    exception TEXT,
    
    -- Risk and compliance information
    risk_score DECIMAL(3,1),
    threat_level VARCHAR(20),
    compliance_flags JSONB,
    security_flags JSONB,
    requires_review BOOLEAN DEFAULT FALSE,
    reviewed_at TIMESTAMPTZ,
    reviewed_by UUID REFERENCES users(id) ON DELETE SET NULL,
    
    -- Data retention and archival
    retention_period INTERVAL,
    expires_at TIMESTAMPTZ,
    is_archived BOOLEAN DEFAULT FALSE,
    archived_at TIMESTAMPTZ,
    archived_by UUID REFERENCES users(id) ON DELETE SET NULL,
    is_anonymized BOOLEAN DEFAULT FALSE,
    anonymized_at TIMESTAMPTZ,
    anonymized_by UUID REFERENCES users(id) ON DELETE SET NULL,
    
    -- Structured data fields
    context JSONB,
    changes JSONB,
    metadata JSONB,
    tags JSONB,
    labels JSONB,
    
    -- Constraints
    CONSTRAINT audit_logs_valid_timestamp CHECK (timestamp <= CURRENT_TIMESTAMP + INTERVAL '1 hour'),
    CONSTRAINT audit_logs_valid_risk_score CHECK (risk_score IS NULL OR (risk_score >= 0 AND risk_score <= 10)),
    CONSTRAINT audit_logs_valid_latitude CHECK (latitude IS NULL OR (latitude >= -90 AND latitude <= 90)),
    CONSTRAINT audit_logs_valid_longitude CHECK (longitude IS NULL OR (longitude >= -180 AND longitude <= 180)),
    CONSTRAINT audit_logs_review_consistency CHECK (
        (requires_review = FALSE) OR 
        (requires_review = TRUE AND reviewed_by IS NOT NULL AND reviewed_at IS NOT NULL)
    ),
    CONSTRAINT audit_logs_archive_consistency CHECK (
        (is_archived = FALSE) OR 
        (is_archived = TRUE AND archived_at IS NOT NULL)
    ),
    CONSTRAINT audit_logs_anonymize_consistency CHECK (
        (is_anonymized = FALSE) OR 
        (is_anonymized = TRUE AND anonymized_at IS NOT NULL)
    )
);

-- Create indexes for performance and querying

-- Primary query indexes
CREATE INDEX idx_audit_logs_user_id ON audit_logs(user_id) WHERE user_id IS NOT NULL;
CREATE INDEX idx_audit_logs_actor_id ON audit_logs(actor_id) WHERE actor_id IS NOT NULL;
CREATE INDEX idx_audit_logs_resource ON audit_logs(resource_type, resource_id) WHERE resource_id IS NOT NULL;
CREATE INDEX idx_audit_logs_action ON audit_logs(action);
CREATE INDEX idx_audit_logs_category ON audit_logs(category);
CREATE INDEX idx_audit_logs_result ON audit_logs(result);
CREATE INDEX idx_audit_logs_severity ON audit_logs(severity);

-- Time-based indexes for efficient querying
CREATE INDEX idx_audit_logs_timestamp ON audit_logs(timestamp DESC);
CREATE INDEX idx_audit_logs_created_at ON audit_logs(created_at DESC);
CREATE INDEX idx_audit_logs_processed_at ON audit_logs(processed_at DESC) WHERE processed_at IS NOT NULL;

-- Session and request tracking
CREATE INDEX idx_audit_logs_session_id ON audit_logs(session_id) WHERE session_id IS NOT NULL;
CREATE INDEX idx_audit_logs_request_id ON audit_logs(request_id) WHERE request_id IS NOT NULL;
CREATE INDEX idx_audit_logs_correlation_id ON audit_logs(correlation_id) WHERE correlation_id IS NOT NULL;
CREATE INDEX idx_audit_logs_trace_id ON audit_logs(trace_id) WHERE trace_id IS NOT NULL;

-- Security and monitoring indexes
CREATE INDEX idx_audit_logs_ip_address ON audit_logs(ip_address) WHERE ip_address IS NOT NULL;
CREATE INDEX idx_audit_logs_high_severity ON audit_logs(severity, timestamp DESC) WHERE severity IN ('high', 'critical');
CREATE INDEX idx_audit_logs_failures ON audit_logs(result, timestamp DESC) WHERE result IN ('failure', 'error', 'blocked');
CREATE INDEX idx_audit_logs_high_risk ON audit_logs(risk_score, timestamp DESC) WHERE risk_score >= 7.0;
CREATE INDEX idx_audit_logs_threat_level ON audit_logs(threat_level, timestamp DESC) WHERE threat_level IS NOT NULL;

-- Compliance and retention indexes
CREATE INDEX idx_audit_logs_compliance ON audit_logs USING GIN(compliance_flags) WHERE compliance_flags IS NOT NULL;
-- CREATE INDEX idx_audit_logs_security_flags ON audit_logs USING GIN(security_flags) WHERE security_flags IS NOT NULL;
CREATE INDEX idx_audit_logs_retention ON audit_logs(retention_period, created_at) WHERE retention_period IS NOT NULL;
CREATE INDEX idx_audit_logs_expires_at ON audit_logs(expires_at) WHERE expires_at IS NOT NULL;

-- Administrative indexes
CREATE INDEX idx_audit_logs_application ON audit_logs(application, module) WHERE application IS NOT NULL;
CREATE INDEX idx_audit_logs_environment ON audit_logs(environment) WHERE environment IS NOT NULL;
CREATE INDEX idx_audit_logs_archived ON audit_logs(is_archived, archived_at) WHERE is_archived = TRUE;
CREATE INDEX idx_audit_logs_anonymized ON audit_logs(is_anonymized, anonymized_at) WHERE is_anonymized = TRUE;
CREATE INDEX idx_audit_logs_pending_review ON audit_logs(requires_review, reviewed_at) WHERE requires_review = TRUE AND reviewed_at IS NULL;

-- Performance monitoring indexes
CREATE INDEX idx_audit_logs_slow_operations ON audit_logs(duration DESC, timestamp DESC) WHERE duration > INTERVAL '1 second';
CREATE INDEX idx_audit_logs_error_tracking ON audit_logs(error_code, timestamp DESC) WHERE error_code IS NOT NULL;

-- JSONB indexes for flexible querying
CREATE INDEX idx_audit_logs_context ON audit_logs USING GIN(context) WHERE context IS NOT NULL;
CREATE INDEX idx_audit_logs_metadata ON audit_logs USING GIN(metadata) WHERE metadata IS NOT NULL;
CREATE INDEX idx_audit_logs_changes ON audit_logs USING GIN(changes) WHERE changes IS NOT NULL;
CREATE INDEX idx_audit_logs_compliance_flags ON audit_logs USING GIN(compliance_flags) WHERE compliance_flags IS NOT NULL;
CREATE INDEX idx_audit_logs_security_flags ON audit_logs USING GIN(security_flags) WHERE security_flags IS NOT NULL;
CREATE INDEX idx_audit_logs_labels ON audit_logs USING GIN(labels) WHERE labels IS NOT NULL;

-- Array indexes for tags and fields
CREATE INDEX idx_audit_logs_tags ON audit_logs USING GIN(tags) WHERE tags IS NOT NULL;

-- Composite indexes for common query patterns
CREATE INDEX idx_audit_logs_user_action ON audit_logs(user_id, action, timestamp DESC) WHERE user_id IS NOT NULL;
CREATE INDEX idx_audit_logs_resource_action ON audit_logs(resource_type, resource_id, action, timestamp DESC) WHERE resource_id IS NOT NULL;
CREATE INDEX idx_audit_logs_category_severity ON audit_logs(category, severity, timestamp DESC);
CREATE INDEX idx_audit_logs_result_category ON audit_logs(result, category, timestamp DESC);
CREATE INDEX idx_audit_logs_user_session ON audit_logs(user_id, session_id, timestamp DESC) WHERE user_id IS NOT NULL AND session_id IS NOT NULL;

-- Full-text search index
-- TODO: Create IMMUTABLE wrapper function for to_tsvector
-- CREATE INDEX idx_audit_logs_search ON audit_logs USING GIN(
--     to_tsvector('english', 
--         COALESCE(action_name, '') || ' ' ||
--         COALESCE(action_description, '') || ' ' ||
--         COALESCE(entity_name, '') || ' ' ||
--         COALESCE(error_message, '')
--     )
-- );

-- Partitioning preparation index (for future partitioning by date)
-- TODO: Create IMMUTABLE wrapper function for DATE extraction
-- CREATE INDEX idx_audit_logs_partition_key ON audit_logs(DATE(occurred_at), id);

-- Create trigger function to automatically set processed_at
CREATE OR REPLACE FUNCTION set_audit_log_processed_at()
RETURNS TRIGGER AS $$
BEGIN
    -- Set processed_at when the record is first created
    IF TG_OP = 'INSERT' THEN
        NEW.processed_at = CURRENT_TIMESTAMP;
    ELSIF TG_OP = 'UPDATE' AND NEW.result = 'processed' AND OLD.result != 'processed' THEN
        NEW.processed_at = CURRENT_TIMESTAMP;
    END IF;
    
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- Create trigger to automatically set processed_at
CREATE TRIGGER set_audit_log_processed_at_trigger
    BEFORE INSERT OR UPDATE ON audit_logs
    FOR EACH ROW
    EXECUTE FUNCTION set_audit_log_processed_at();

-- Create function for audit log cleanup (for scheduled maintenance)
CREATE OR REPLACE FUNCTION cleanup_old_audit_logs(
    retention_days INTEGER DEFAULT 2555 -- ~7 years default
)
RETURNS INTEGER AS $$
DECLARE
    deleted_count INTEGER;
BEGIN
    -- Archive old logs before deletion
    UPDATE audit_logs 
    SET is_archived = TRUE, 
        archived_at = CURRENT_TIMESTAMP,
        archived_by = NULL -- System cleanup
    WHERE timestamp < CURRENT_TIMESTAMP - (retention_days || ' days')::INTERVAL
      AND is_archived = FALSE;
    
    -- Delete very old archived logs (beyond retention policy)
    DELETE FROM audit_logs 
    WHERE timestamp < CURRENT_TIMESTAMP - ((retention_days + 365) || ' days')::INTERVAL
      AND is_archived = TRUE;
    
    GET DIAGNOSTICS deleted_count = ROW_COUNT;
    
    RETURN deleted_count;
END;
$$ LANGUAGE plpgsql;

-- Create function for audit statistics
CREATE OR REPLACE FUNCTION get_audit_statistics(
    start_date TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP - INTERVAL '30 days',
    end_date TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP
)
RETURNS TABLE(
    total_events BIGINT,
    unique_users BIGINT,
    unique_resources BIGINT,
    success_rate NUMERIC,
    avg_duration_seconds NUMERIC,
    high_risk_events BIGINT,
    critical_events BIGINT
) AS $$
BEGIN
    RETURN QUERY
    SELECT 
        COUNT(*) as total_events,
        COUNT(DISTINCT user_id) as unique_users,
        COUNT(DISTINCT CONCAT(resource_type, ':', resource_id)) as unique_resources,
        ROUND(
            (COUNT(*) FILTER (WHERE result = 'success')::NUMERIC / COUNT(*)) * 100, 2
        ) as success_rate,
        ROUND(EXTRACT(EPOCH FROM AVG(duration)), 2) as avg_duration_seconds,
        COUNT(*) FILTER (WHERE risk_score >= 7.0) as high_risk_events,
        COUNT(*) FILTER (WHERE severity = 'critical') as critical_events
    FROM audit_logs
    WHERE timestamp BETWEEN start_date AND end_date;
END;
$$ LANGUAGE plpgsql;

-- Add comments for documentation
COMMENT ON TABLE audit_logs IS 'Comprehensive audit log table for tracking all system activities, security events, and compliance requirements';
COMMENT ON COLUMN audit_logs.id IS 'Unique identifier for the audit log entry';
COMMENT ON COLUMN audit_logs.action IS 'Type of action performed (login, logout, user_create, etc.)';
COMMENT ON COLUMN audit_logs.result IS 'Result of the action (success, failure, error, blocked, pending)';
COMMENT ON COLUMN audit_logs.severity IS 'Severity level of the audit event (low, medium, high, critical)';
COMMENT ON COLUMN audit_logs.category IS 'Category of the audit event (authentication, authorization, etc.)';
COMMENT ON COLUMN audit_logs.resource_type IS 'Type of resource affected by the action';
COMMENT ON COLUMN audit_logs.resource_id IS 'Unique identifier of the affected resource';
COMMENT ON COLUMN audit_logs.user_id IS 'User who performed the action';
COMMENT ON COLUMN audit_logs.session_id IS 'Session identifier for the action';
COMMENT ON COLUMN audit_logs.ip_address IS 'IP address from which the action was performed';
COMMENT ON COLUMN audit_logs.changes IS 'JSON object containing old and new values for update operations';
COMMENT ON COLUMN audit_logs.risk_score IS 'Risk score (0-10) associated with the action';
COMMENT ON COLUMN audit_logs.timestamp IS 'When the audited action actually occurred';
COMMENT ON COLUMN audit_logs.processed_at IS 'When the audit log entry was processed by the system';
COMMENT ON COLUMN audit_logs.duration IS 'Duration of the operation as an interval';
COMMENT ON COLUMN audit_logs.context IS 'Additional context information as JSON';
COMMENT ON COLUMN audit_logs.metadata IS 'Additional metadata as JSON';