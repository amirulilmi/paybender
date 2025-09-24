-- Drop users table and related objects
-- This migration reverses the creation of the users table

-- Drop trigger first
DROP TRIGGER IF EXISTS update_users_updated_at ON users;

-- Drop the trigger function
DROP FUNCTION IF EXISTS update_updated_at_column();

-- Drop all indexes (PostgreSQL will automatically drop them when table is dropped, but explicit for clarity)
DROP INDEX IF EXISTS idx_users_username;
DROP INDEX IF EXISTS idx_users_email;
DROP INDEX IF EXISTS idx_users_status;
DROP INDEX IF EXISTS idx_users_type;
DROP INDEX IF EXISTS idx_users_email_verified;
DROP INDEX IF EXISTS idx_users_created_at;
DROP INDEX IF EXISTS idx_users_updated_at;
DROP INDEX IF EXISTS idx_users_deleted_at;
DROP INDEX IF EXISTS idx_users_last_login_at;
DROP INDEX IF EXISTS idx_users_kyc_status;
DROP INDEX IF EXISTS idx_users_recovery_token;
DROP INDEX IF EXISTS idx_users_email_verify_token;
DROP INDEX IF EXISTS idx_users_locked_until;
DROP INDEX IF EXISTS idx_users_two_factor_enabled;
DROP INDEX IF EXISTS idx_users_created_by;
DROP INDEX IF EXISTS idx_users_updated_by;
DROP INDEX IF EXISTS idx_users_deleted_by;
DROP INDEX IF EXISTS idx_users_profile_name;
DROP INDEX IF EXISTS idx_users_profile_country;
DROP INDEX IF EXISTS idx_users_profile_city;
DROP INDEX IF EXISTS idx_users_metadata;
DROP INDEX IF EXISTS idx_users_profile_metadata;
DROP INDEX IF EXISTS idx_users_pref_metadata;
DROP INDEX IF EXISTS idx_users_tags;
DROP INDEX IF EXISTS idx_users_status_type;
DROP INDEX IF EXISTS idx_users_email_status;
DROP INDEX IF EXISTS idx_users_username_status;
DROP INDEX IF EXISTS idx_users_created_at_status;
DROP INDEX IF EXISTS idx_users_active;
DROP INDEX IF EXISTS idx_users_pending_verification;
DROP INDEX IF EXISTS idx_users_locked;
DROP INDEX IF EXISTS idx_users_expired_tokens;

-- Drop the users table
DROP TABLE IF EXISTS users;

-- Drop ENUM types
DROP TYPE IF EXISTS user_status;
DROP TYPE IF EXISTS user_type;

-- Note: We don't drop the UUID extensions as they might be used by other tables
-- DROP EXTENSION IF EXISTS "uuid-ossp";
-- DROP EXTENSION IF EXISTS "pgcrypto";