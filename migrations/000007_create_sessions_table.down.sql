-- Drop sessions table and related objects
-- This migration reverses the sessions table creation

-- Drop triggers first
DROP TRIGGER IF EXISTS update_session_activity_trigger ON sessions;

-- Drop functions
DROP FUNCTION IF EXISTS update_session_activity();
DROP FUNCTION IF EXISTS cleanup_expired_sessions();
DROP FUNCTION IF EXISTS revoke_user_sessions(UUID, termination_reason, UUID);
DROP FUNCTION IF EXISTS get_session_statistics(TIMESTAMPTZ, TIMESTAMPTZ);
DROP FUNCTION IF EXISTS check_concurrent_sessions(UUID, INTEGER);

-- Drop all indexes
DROP INDEX IF EXISTS idx_sessions_session_token;
DROP INDEX IF EXISTS idx_sessions_refresh_token;
DROP INDEX IF EXISTS idx_sessions_user_id;
DROP INDEX IF EXISTS idx_sessions_device_id;
DROP INDEX IF EXISTS idx_sessions_status;
DROP INDEX IF EXISTS idx_sessions_active;
DROP INDEX IF EXISTS idx_sessions_expired;
DROP INDEX IF EXISTS idx_sessions_token_expired;
DROP INDEX IF EXISTS idx_sessions_created_at;
DROP INDEX IF EXISTS idx_sessions_last_activity;
DROP INDEX IF EXISTS idx_sessions_recent_activity;
DROP INDEX IF EXISTS idx_sessions_ip_address;
DROP INDEX IF EXISTS idx_sessions_high_risk;
DROP INDEX IF EXISTS idx_sessions_mfa_verified;
DROP INDEX IF EXISTS idx_sessions_suspicious;
DROP INDEX IF EXISTS idx_sessions_device_type;
DROP INDEX IF EXISTS idx_sessions_browser;
DROP INDEX IF EXISTS idx_sessions_os;
DROP INDEX IF EXISTS idx_sessions_client_version;
DROP INDEX IF EXISTS idx_sessions_country;
DROP INDEX IF EXISTS idx_sessions_location;
DROP INDEX IF EXISTS idx_sessions_type;
DROP INDEX IF EXISTS idx_sessions_access_level;
DROP INDEX IF EXISTS idx_sessions_impersonation;
DROP INDEX IF EXISTS idx_sessions_login_method;
DROP INDEX IF EXISTS idx_sessions_login_source;
DROP INDEX IF EXISTS idx_sessions_high_activity;
DROP INDEX IF EXISTS idx_sessions_token_refresh;
DROP INDEX IF EXISTS idx_sessions_refresh_needed;
DROP INDEX IF EXISTS idx_sessions_gdpr_consent;
DROP INDEX IF EXISTS idx_sessions_retention_policy;
DROP INDEX IF EXISTS idx_sessions_created_by;
DROP INDEX IF EXISTS idx_sessions_terminated_by;
DROP INDEX IF EXISTS idx_sessions_termination_reason;
DROP INDEX IF EXISTS idx_sessions_context;
DROP INDEX IF EXISTS idx_sessions_metadata;
DROP INDEX IF EXISTS idx_sessions_audit_trail;
DROP INDEX IF EXISTS idx_sessions_permissions;
DROP INDEX IF EXISTS idx_sessions_scopes;
DROP INDEX IF EXISTS idx_sessions_risk_factors;
DROP INDEX IF EXISTS idx_sessions_security_flags;
DROP INDEX IF EXISTS idx_sessions_mfa_methods;
DROP INDEX IF EXISTS idx_sessions_tags;
DROP INDEX IF EXISTS idx_sessions_user_status;
DROP INDEX IF EXISTS idx_sessions_user_device;
DROP INDEX IF EXISTS idx_sessions_user_type;
DROP INDEX IF EXISTS idx_sessions_ip_user;
DROP INDEX IF EXISTS idx_sessions_device_fingerprint;
DROP INDEX IF EXISTS idx_sessions_concurrent;

-- Drop the sessions table
DROP TABLE IF EXISTS sessions;

-- Drop ENUM types
DROP TYPE IF EXISTS termination_reason;
DROP TYPE IF EXISTS device_type;
DROP TYPE IF EXISTS session_type;
DROP TYPE IF EXISTS session_status;