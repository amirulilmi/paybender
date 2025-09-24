-- Drop audit_logs table and related objects
-- This migration reverses the audit_logs table creation

-- Drop triggers first
DROP TRIGGER IF EXISTS set_audit_log_processed_at_trigger ON audit_logs;

-- Drop functions
DROP FUNCTION IF EXISTS set_audit_log_processed_at();
DROP FUNCTION IF EXISTS cleanup_old_audit_logs(INTEGER);
DROP FUNCTION IF EXISTS get_audit_statistics(TIMESTAMPTZ, TIMESTAMPTZ);

-- Drop all indexes
DROP INDEX IF EXISTS idx_audit_logs_user_id;
DROP INDEX IF EXISTS idx_audit_logs_entity;
DROP INDEX IF EXISTS idx_audit_logs_action_type;
DROP INDEX IF EXISTS idx_audit_logs_category;
DROP INDEX IF EXISTS idx_audit_logs_status;
DROP INDEX IF EXISTS idx_audit_logs_severity;
DROP INDEX IF EXISTS idx_audit_logs_occurred_at;
DROP INDEX IF EXISTS idx_audit_logs_created_at;
DROP INDEX IF EXISTS idx_audit_logs_recent;
DROP INDEX IF EXISTS idx_audit_logs_session_id;
DROP INDEX IF EXISTS idx_audit_logs_request_id;
DROP INDEX IF EXISTS idx_audit_logs_correlation_id;
DROP INDEX IF EXISTS idx_audit_logs_trace_id;
DROP INDEX IF EXISTS idx_audit_logs_ip_address;
DROP INDEX IF EXISTS idx_audit_logs_high_severity;
DROP INDEX IF EXISTS idx_audit_logs_failures;
DROP INDEX IF EXISTS idx_audit_logs_anomalies;
DROP INDEX IF EXISTS idx_audit_logs_high_risk;
DROP INDEX IF EXISTS idx_audit_logs_compliance;
DROP INDEX IF EXISTS idx_audit_logs_retention;
DROP INDEX IF EXISTS idx_audit_logs_classification;
DROP INDEX IF EXISTS idx_audit_logs_source_system;
DROP INDEX IF EXISTS idx_audit_logs_archived;
DROP INDEX IF EXISTS idx_audit_logs_pending_approval;
DROP INDEX IF EXISTS idx_audit_logs_slow_operations;
DROP INDEX IF EXISTS idx_audit_logs_error_tracking;
DROP INDEX IF EXISTS idx_audit_logs_context;
DROP INDEX IF EXISTS idx_audit_logs_metadata;
DROP INDEX IF EXISTS idx_audit_logs_old_values;
DROP INDEX IF EXISTS idx_audit_logs_new_values;
DROP INDEX IF EXISTS idx_audit_logs_location;
DROP INDEX IF EXISTS idx_audit_logs_resource_usage;
DROP INDEX IF EXISTS idx_audit_logs_tags;
DROP INDEX IF EXISTS idx_audit_logs_changed_fields;
DROP INDEX IF EXISTS idx_audit_logs_risk_factors;
DROP INDEX IF EXISTS idx_audit_logs_user_action;
DROP INDEX IF EXISTS idx_audit_logs_entity_action;
DROP INDEX IF EXISTS idx_audit_logs_category_severity;
DROP INDEX IF EXISTS idx_audit_logs_status_category;
DROP INDEX IF EXISTS idx_audit_logs_user_session;
DROP INDEX IF EXISTS idx_audit_logs_search;
DROP INDEX IF EXISTS idx_audit_logs_partition_key;

-- Drop the audit_logs table
DROP TABLE IF EXISTS audit_logs;

-- Drop ENUM types
DROP TYPE IF EXISTS audit_category;
DROP TYPE IF EXISTS audit_status;
DROP TYPE IF EXISTS audit_severity_level;
DROP TYPE IF EXISTS audit_action_type;