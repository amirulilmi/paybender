-- Create sessions table for comprehensive session management
-- This table manages user sessions, authentication tokens, and security tracking

-- Create ENUM types for sessions
CREATE TYPE session_status AS ENUM (
    'active',
    'expired',
    'revoked',
    'suspended',
    'terminated'
);

CREATE TYPE session_type AS ENUM (
    'web',
    'mobile',
    'api',
    'desktop',
    'embedded',
    'service',
    'admin',
    'temporary',
    'impersonation'
);

CREATE TYPE device_type AS ENUM (
    'desktop',
    'mobile',
    'tablet',
    'tv',
    'watch',
    'iot',
    'unknown'
);

CREATE TYPE termination_reason AS ENUM (
    'logout',
    'timeout',
    'revoked_by_user',
    'revoked_by_admin',
    'security_violation',
    'concurrent_limit',
    'password_change',
    'account_locked',
    'system_maintenance',
    'policy_violation',
    'suspicious_activity',
    'other'
);

-- Create sessions table
CREATE TABLE sessions (
    -- Primary identification
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    session_token VARCHAR(255) UNIQUE NOT NULL, -- Main session identifier
    refresh_token VARCHAR(255) UNIQUE, -- For token refresh
    
    -- User and authentication
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    impersonated_by UUID REFERENCES users(id) ON DELETE SET NULL, -- For admin impersonation
    
    -- Session properties
    session_type session_type NOT NULL DEFAULT 'web',
    status session_status NOT NULL DEFAULT 'active',
    
    -- Device and client information
    device_type device_type DEFAULT 'unknown',
    device_id VARCHAR(255), -- Unique device identifier
    device_name VARCHAR(255), -- User-friendly device name
    device_fingerprint TEXT, -- Device fingerprinting data
    
    -- Network and location
    ip_address INET NOT NULL,
    ip_country VARCHAR(2), -- ISO country code
    ip_region VARCHAR(100),
    ip_city VARCHAR(100),
    location JSONB, -- Detailed location data
    
    -- User agent and client details
    user_agent TEXT,
    browser_name VARCHAR(100),
    browser_version VARCHAR(50),
    os_name VARCHAR(100),
    os_version VARCHAR(50),
    client_version VARCHAR(50), -- Application version
    
    -- Security and risk assessment
    risk_score INTEGER CHECK (risk_score >= 0 AND risk_score <= 100) DEFAULT 0,
    risk_factors TEXT[], -- List of risk indicators
    security_flags TEXT[], -- Security-related flags
    mfa_verified BOOLEAN DEFAULT FALSE,
    mfa_methods TEXT[], -- MFA methods used
    
    -- Session lifecycle
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    last_activity_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    expires_at TIMESTAMPTZ NOT NULL,
    terminated_at TIMESTAMPTZ,
    termination_reason termination_reason,
    
    -- Token management
    token_issued_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    token_expires_at TIMESTAMPTZ NOT NULL,
    refresh_token_expires_at TIMESTAMPTZ,
    token_refresh_count INTEGER DEFAULT 0,
    
    -- Session limits and policies
    max_idle_time INTERVAL DEFAULT INTERVAL '30 minutes',
    max_session_time INTERVAL DEFAULT INTERVAL '8 hours',
    concurrent_sessions_allowed INTEGER DEFAULT 5,
    
    -- Activity tracking
    login_method VARCHAR(50), -- password, oauth, sso, etc.
    login_source VARCHAR(100), -- web, mobile_app, api, etc.
    page_views INTEGER DEFAULT 0,
    api_calls INTEGER DEFAULT 0,
    data_transferred BIGINT DEFAULT 0, -- bytes
    
    -- Permissions and scope
    permissions TEXT[], -- Session-specific permissions
    scopes TEXT[], -- OAuth/API scopes
    access_level VARCHAR(50) DEFAULT 'standard', -- standard, elevated, admin
    
    -- Compliance and audit
    gdpr_consent BOOLEAN DEFAULT FALSE,
    data_retention_policy VARCHAR(100) DEFAULT 'standard',
    audit_trail JSONB, -- Session audit events
    
    -- Additional context
    context JSONB, -- Additional session context
    metadata JSONB, -- System metadata
    tags TEXT[], -- Searchable tags
    
    -- Administrative
    notes TEXT, -- Admin notes
    created_by UUID REFERENCES users(id) ON DELETE SET NULL,
    terminated_by UUID REFERENCES users(id) ON DELETE SET NULL,
    
    -- Constraints
    CONSTRAINT sessions_valid_expiry CHECK (expires_at > created_at),
    CONSTRAINT sessions_valid_token_expiry CHECK (token_expires_at > token_issued_at),
    CONSTRAINT sessions_valid_refresh_expiry CHECK (
        refresh_token_expires_at IS NULL OR 
        refresh_token_expires_at > token_expires_at
    ),
    CONSTRAINT sessions_valid_termination CHECK (
        (status IN ('active', 'suspended') AND terminated_at IS NULL) OR
        (status IN ('expired', 'revoked', 'terminated') AND terminated_at IS NOT NULL)
    ),
    CONSTRAINT sessions_valid_activity CHECK (last_activity_at >= created_at),
    CONSTRAINT sessions_valid_impersonation CHECK (
        (session_type != 'impersonation' AND impersonated_by IS NULL) OR
        (session_type = 'impersonation' AND impersonated_by IS NOT NULL)
    )
);

-- Create indexes for performance and security

-- Primary lookup indexes
CREATE UNIQUE INDEX idx_sessions_session_token ON sessions(session_token);
CREATE UNIQUE INDEX idx_sessions_refresh_token ON sessions(refresh_token) WHERE refresh_token IS NOT NULL;
CREATE INDEX idx_sessions_user_id ON sessions(user_id);
CREATE INDEX idx_sessions_device_id ON sessions(device_id) WHERE device_id IS NOT NULL;

-- Status and lifecycle indexes
CREATE INDEX idx_sessions_status ON sessions(status);
CREATE INDEX idx_sessions_active ON sessions(user_id, status, last_activity_at DESC) WHERE status = 'active';
CREATE INDEX idx_sessions_expired ON sessions(expires_at) WHERE status = 'active';
CREATE INDEX idx_sessions_token_expired ON sessions(token_expires_at) WHERE status = 'active';

-- Time-based indexes
CREATE INDEX idx_sessions_created_at ON sessions(created_at DESC);
CREATE INDEX idx_sessions_last_activity ON sessions(last_activity_at DESC);
-- TODO: Create IMMUTABLE wrapper function for date calculations
-- CREATE INDEX idx_sessions_recent_activity ON sessions(last_activity_at DESC) WHERE last_activity_at >= CURRENT_TIMESTAMP - INTERVAL '24 hours';

-- Security and monitoring indexes
CREATE INDEX idx_sessions_ip_address ON sessions(ip_address);
CREATE INDEX idx_sessions_high_risk ON sessions(risk_score DESC, created_at DESC) WHERE risk_score >= 70;
CREATE INDEX idx_sessions_mfa_verified ON sessions(mfa_verified, created_at DESC);
CREATE INDEX idx_sessions_suspicious ON sessions(created_at DESC) WHERE array_length(security_flags, 1) > 0;

-- Device and client indexes
CREATE INDEX idx_sessions_device_type ON sessions(device_type);
CREATE INDEX idx_sessions_browser ON sessions(browser_name, browser_version);
CREATE INDEX idx_sessions_os ON sessions(os_name, os_version);
CREATE INDEX idx_sessions_client_version ON sessions(client_version);

-- Geographic indexes
CREATE INDEX idx_sessions_country ON sessions(ip_country) WHERE ip_country IS NOT NULL;
CREATE INDEX idx_sessions_location ON sessions USING GIN(location) WHERE location IS NOT NULL;

-- Session type and access indexes
CREATE INDEX idx_sessions_type ON sessions(session_type);
CREATE INDEX idx_sessions_access_level ON sessions(access_level);
CREATE INDEX idx_sessions_impersonation ON sessions(impersonated_by, created_at DESC) WHERE impersonated_by IS NOT NULL;

-- Activity and usage indexes
CREATE INDEX idx_sessions_login_method ON sessions(login_method);
CREATE INDEX idx_sessions_login_source ON sessions(login_source);
CREATE INDEX idx_sessions_high_activity ON sessions(page_views DESC, api_calls DESC, created_at DESC) WHERE page_views > 100 OR api_calls > 1000;

-- Token management indexes
CREATE INDEX idx_sessions_token_refresh ON sessions(token_refresh_count DESC, created_at DESC) WHERE token_refresh_count > 0;
CREATE INDEX idx_sessions_refresh_needed ON sessions(token_expires_at) WHERE status = 'active' AND refresh_token IS NOT NULL;

-- Compliance and audit indexes
CREATE INDEX idx_sessions_gdpr_consent ON sessions(gdpr_consent, created_at DESC);
CREATE INDEX idx_sessions_retention_policy ON sessions(data_retention_policy, created_at);

-- Administrative indexes
CREATE INDEX idx_sessions_created_by ON sessions(created_by) WHERE created_by IS NOT NULL;
CREATE INDEX idx_sessions_terminated_by ON sessions(terminated_by) WHERE terminated_by IS NOT NULL;
CREATE INDEX idx_sessions_termination_reason ON sessions(termination_reason) WHERE termination_reason IS NOT NULL;

-- JSONB indexes for flexible querying
CREATE INDEX idx_sessions_context ON sessions USING GIN(context) WHERE context IS NOT NULL;
CREATE INDEX idx_sessions_metadata ON sessions USING GIN(metadata) WHERE metadata IS NOT NULL;
CREATE INDEX idx_sessions_audit_trail ON sessions USING GIN(audit_trail) WHERE audit_trail IS NOT NULL;

-- Array indexes
CREATE INDEX idx_sessions_permissions ON sessions USING GIN(permissions) WHERE permissions IS NOT NULL;
CREATE INDEX idx_sessions_scopes ON sessions USING GIN(scopes) WHERE scopes IS NOT NULL;
CREATE INDEX idx_sessions_risk_factors ON sessions USING GIN(risk_factors) WHERE risk_factors IS NOT NULL;
CREATE INDEX idx_sessions_security_flags ON sessions USING GIN(security_flags) WHERE security_flags IS NOT NULL;
CREATE INDEX idx_sessions_mfa_methods ON sessions USING GIN(mfa_methods) WHERE mfa_methods IS NOT NULL;
CREATE INDEX idx_sessions_tags ON sessions USING GIN(tags) WHERE tags IS NOT NULL;

-- Composite indexes for common query patterns
CREATE INDEX idx_sessions_user_status ON sessions(user_id, status, last_activity_at DESC);
CREATE INDEX idx_sessions_user_device ON sessions(user_id, device_id, created_at DESC) WHERE device_id IS NOT NULL;
CREATE INDEX idx_sessions_user_type ON sessions(user_id, session_type, created_at DESC);
CREATE INDEX idx_sessions_ip_user ON sessions(ip_address, user_id, created_at DESC);
CREATE INDEX idx_sessions_device_fingerprint ON sessions(device_fingerprint, user_id) WHERE device_fingerprint IS NOT NULL;

-- Concurrent sessions monitoring
CREATE INDEX idx_sessions_concurrent ON sessions(user_id, status, created_at DESC) WHERE status = 'active';

-- Create trigger function to update last_activity_at
CREATE OR REPLACE FUNCTION update_session_activity()
RETURNS TRIGGER AS $$
BEGIN
    -- Update last_activity_at when session is accessed
    IF TG_OP = 'UPDATE' AND OLD.last_activity_at = NEW.last_activity_at THEN
        NEW.last_activity_at = CURRENT_TIMESTAMP;
    END IF;
    
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- Create trigger to automatically update activity timestamp
CREATE TRIGGER update_session_activity_trigger
    BEFORE UPDATE ON sessions
    FOR EACH ROW
    EXECUTE FUNCTION update_session_activity();

-- Create function to clean up expired sessions
CREATE OR REPLACE FUNCTION cleanup_expired_sessions()
RETURNS INTEGER AS $$
DECLARE
    updated_count INTEGER;
BEGIN
    -- Mark expired sessions
    UPDATE sessions 
    SET status = 'expired',
        terminated_at = CURRENT_TIMESTAMP,
        termination_reason = 'timeout'
    WHERE status = 'active' 
      AND (expires_at < CURRENT_TIMESTAMP OR token_expires_at < CURRENT_TIMESTAMP);
    
    GET DIAGNOSTICS updated_count = ROW_COUNT;
    
    RETURN updated_count;
END;
$$ LANGUAGE plpgsql;

-- Create function to revoke user sessions
CREATE OR REPLACE FUNCTION revoke_user_sessions(
    target_user_id UUID,
    reason termination_reason DEFAULT 'revoked_by_admin',
    exclude_session_id UUID DEFAULT NULL
)
RETURNS INTEGER AS $$
DECLARE
    revoked_count INTEGER;
BEGIN
    UPDATE sessions 
    SET status = 'revoked',
        terminated_at = CURRENT_TIMESTAMP,
        termination_reason = reason
    WHERE user_id = target_user_id 
      AND status = 'active'
      AND (exclude_session_id IS NULL OR id != exclude_session_id);
    
    GET DIAGNOSTICS revoked_count = ROW_COUNT;
    
    RETURN revoked_count;
END;
$$ LANGUAGE plpgsql;

-- Create function to get session statistics
CREATE OR REPLACE FUNCTION get_session_statistics(
    start_date TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP - INTERVAL '30 days',
    end_date TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP
)
RETURNS TABLE(
    total_sessions BIGINT,
    active_sessions BIGINT,
    unique_users BIGINT,
    unique_devices BIGINT,
    avg_session_duration INTERVAL,
    total_page_views BIGINT,
    total_api_calls BIGINT,
    high_risk_sessions BIGINT
) AS $$
BEGIN
    RETURN QUERY
    SELECT 
        COUNT(*) as total_sessions,
        COUNT(*) FILTER (WHERE status = 'active') as active_sessions,
        COUNT(DISTINCT user_id) as unique_users,
        COUNT(DISTINCT device_id) FILTER (WHERE device_id IS NOT NULL) as unique_devices,
        AVG(COALESCE(terminated_at, CURRENT_TIMESTAMP) - created_at) as avg_session_duration,
        SUM(page_views) as total_page_views,
        SUM(api_calls) as total_api_calls,
        COUNT(*) FILTER (WHERE risk_score >= 70) as high_risk_sessions
    FROM sessions
    WHERE created_at BETWEEN start_date AND end_date;
END;
$$ LANGUAGE plpgsql;

-- Create function to detect concurrent sessions
CREATE OR REPLACE FUNCTION check_concurrent_sessions(
    target_user_id UUID,
    max_allowed INTEGER DEFAULT 5
)
RETURNS BOOLEAN AS $$
DECLARE
    current_count INTEGER;
BEGIN
    SELECT COUNT(*) INTO current_count
    FROM sessions
    WHERE user_id = target_user_id 
      AND status = 'active';
    
    RETURN current_count < max_allowed;
END;
$$ LANGUAGE plpgsql;

-- Add comments for documentation
COMMENT ON TABLE sessions IS 'Comprehensive session management table for tracking user sessions, authentication tokens, and security';
COMMENT ON COLUMN sessions.id IS 'Unique identifier for the session';
COMMENT ON COLUMN sessions.session_token IS 'Main session token for authentication';
COMMENT ON COLUMN sessions.refresh_token IS 'Token used for refreshing expired session tokens';
COMMENT ON COLUMN sessions.user_id IS 'User who owns this session';
COMMENT ON COLUMN sessions.impersonated_by IS 'Admin user who is impersonating (if applicable)';
COMMENT ON COLUMN sessions.device_fingerprint IS 'Unique device fingerprint for security tracking';
COMMENT ON COLUMN sessions.risk_score IS 'Security risk score (0-100) for this session';
COMMENT ON COLUMN sessions.mfa_verified IS 'Whether multi-factor authentication was used';
COMMENT ON COLUMN sessions.last_activity_at IS 'Timestamp of last session activity';
COMMENT ON COLUMN sessions.expires_at IS 'When the session expires';
COMMENT ON COLUMN sessions.token_expires_at IS 'When the session token expires';
COMMENT ON COLUMN sessions.concurrent_sessions_allowed IS 'Maximum concurrent sessions allowed for this user';