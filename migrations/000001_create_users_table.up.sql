-- Create users table with comprehensive structure for production-grade payment gateway platform
-- This table stores core user information with security, audit, and profile data

-- Enable UUID extension if not already enabled
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";
CREATE EXTENSION IF NOT EXISTS "pgcrypto";

-- Create ENUM types for user-related fields
CREATE TYPE user_status AS ENUM ('active', 'inactive', 'suspended', 'pending', 'deleted');
CREATE TYPE user_type AS ENUM ('regular', 'admin', 'system', 'guest');

-- Create users table
CREATE TABLE users (
    -- Primary key and audit fields (from AuditableModel)
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMPTZ,
    created_by UUID,
    updated_by UUID,
    deleted_by UUID,
    version BIGINT NOT NULL DEFAULT 1,

    -- Basic Information
    username VARCHAR(50) NOT NULL,
    email VARCHAR(255) NOT NULL,
    phone_number VARCHAR(20),
    first_name VARCHAR(100) NOT NULL,
    last_name VARCHAR(100) NOT NULL,
    middle_name VARCHAR(100),
    display_name VARCHAR(150),
    date_of_birth DATE,

    -- Authentication
    password_hash VARCHAR(255) NOT NULL,
    salt VARCHAR(32) NOT NULL,
    last_login_at TIMESTAMPTZ,
    login_count BIGINT NOT NULL DEFAULT 0,
    failed_logins INTEGER NOT NULL DEFAULT 0,
    locked_until TIMESTAMPTZ,

    -- Account Status
    status user_status NOT NULL DEFAULT 'pending',
    user_type user_type NOT NULL DEFAULT 'regular',
    is_verified BOOLEAN NOT NULL DEFAULT FALSE,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    is_superuser BOOLEAN NOT NULL DEFAULT FALSE,

    -- Profile Information
    avatar VARCHAR(500),
    bio TEXT,
    website VARCHAR(255),
    location VARCHAR(255),
    timezone VARCHAR(50) DEFAULT 'UTC',
    language VARCHAR(10) DEFAULT 'en',
    theme VARCHAR(20) DEFAULT 'light',

    -- Security
    two_factor_enabled BOOLEAN NOT NULL DEFAULT FALSE,
    two_factor_secret VARCHAR(32),
    backup_codes JSONB,
    security_questions JSONB,
    password_changed_at TIMESTAMPTZ,
    must_change_password BOOLEAN NOT NULL DEFAULT FALSE,
    password_expires_at TIMESTAMPTZ,

    -- Preferences
    preferences JSONB,
    notification_settings JSONB,
    privacy_settings JSONB,

    -- Verification
    email_verified_at TIMESTAMPTZ,
    phone_verified_at TIMESTAMPTZ,
    verification_token VARCHAR(255),
    verification_expiry TIMESTAMPTZ,

    -- Reset Password
    reset_token VARCHAR(255),
    reset_token_expiry TIMESTAMPTZ,
    reset_attempts INTEGER NOT NULL DEFAULT 0,

    -- Metadata
    metadata JSONB,

    -- Constraints
    CONSTRAINT users_username_length CHECK (char_length(username) >= 3),
    CONSTRAINT users_email_format CHECK (email ~* '^[A-Za-z0-9._%+-]+@[A-Za-z0-9.-]+\.[A-Za-z]{2,}$'),
    CONSTRAINT users_password_hash_not_empty CHECK (char_length(password_hash) > 0),
    CONSTRAINT users_salt_not_empty CHECK (char_length(salt) > 0),
    CONSTRAINT users_login_count_non_negative CHECK (login_count >= 0),
    CONSTRAINT users_failed_logins_non_negative CHECK (failed_logins >= 0),
    CONSTRAINT users_reset_attempts_non_negative CHECK (reset_attempts >= 0),
    CONSTRAINT users_version_positive CHECK (version > 0),
    CONSTRAINT users_phone_format CHECK (phone_number IS NULL OR phone_number ~* '^\+?[1-9]\d{1,14}$'),
    CONSTRAINT users_first_name_not_empty CHECK (char_length(first_name) > 0),
    CONSTRAINT users_last_name_not_empty CHECK (char_length(last_name) > 0),
    CONSTRAINT users_display_name_length CHECK (display_name IS NULL OR char_length(display_name) <= 150),
    CONSTRAINT users_timezone_valid CHECK (timezone IS NULL OR char_length(timezone) <= 50),
    CONSTRAINT users_language_valid CHECK (language IS NULL OR char_length(language) <= 10),
    CONSTRAINT users_theme_valid CHECK (theme IS NULL OR theme IN ('light', 'dark', 'auto'))
);

-- Create indexes for performance optimization

-- Unique indexes
CREATE UNIQUE INDEX idx_users_username ON users (username) WHERE deleted_at IS NULL;
CREATE UNIQUE INDEX idx_users_email ON users (email) WHERE deleted_at IS NULL;
CREATE UNIQUE INDEX idx_users_phone_number ON users (phone_number) WHERE phone_number IS NOT NULL AND deleted_at IS NULL;

-- Performance indexes
CREATE INDEX idx_users_status ON users (status) WHERE deleted_at IS NULL;
CREATE INDEX idx_users_user_type ON users (user_type) WHERE deleted_at IS NULL;
CREATE INDEX idx_users_is_verified ON users (is_verified) WHERE deleted_at IS NULL;
CREATE INDEX idx_users_is_active ON users (is_active) WHERE deleted_at IS NULL;
CREATE INDEX idx_users_created_at ON users (created_at);
CREATE INDEX idx_users_updated_at ON users (updated_at);
CREATE INDEX idx_users_deleted_at ON users (deleted_at) WHERE deleted_at IS NOT NULL;
CREATE INDEX idx_users_last_login_at ON users (last_login_at) WHERE last_login_at IS NOT NULL;

-- Security indexes
CREATE INDEX idx_users_verification_token ON users (verification_token) WHERE verification_token IS NOT NULL;
CREATE INDEX idx_users_reset_token ON users (reset_token) WHERE reset_token IS NOT NULL;
CREATE INDEX idx_users_locked_until ON users (locked_until) WHERE locked_until IS NOT NULL;
CREATE INDEX idx_users_two_factor_enabled ON users (two_factor_enabled) WHERE deleted_at IS NULL;
CREATE INDEX idx_users_email_verified_at ON users (email_verified_at) WHERE email_verified_at IS NOT NULL;
CREATE INDEX idx_users_phone_verified_at ON users (phone_verified_at) WHERE phone_verified_at IS NOT NULL;

-- Audit indexes
CREATE INDEX idx_users_created_by ON users (created_by) WHERE created_by IS NOT NULL;
CREATE INDEX idx_users_updated_by ON users (updated_by) WHERE updated_by IS NOT NULL;
CREATE INDEX idx_users_deleted_by ON users (deleted_by) WHERE deleted_by IS NOT NULL;

-- Profile search indexes
CREATE INDEX idx_users_full_name ON users USING gin(to_tsvector('english', COALESCE(display_name, '') || ' ' || COALESCE(first_name, '') || ' ' || COALESCE(last_name, '') || ' ' || COALESCE(middle_name, ''))) WHERE deleted_at IS NULL;
CREATE INDEX idx_users_location ON users (location) WHERE location IS NOT NULL AND deleted_at IS NULL;
CREATE INDEX idx_users_timezone ON users (timezone) WHERE timezone IS NOT NULL AND deleted_at IS NULL;
CREATE INDEX idx_users_language ON users (language) WHERE language IS NOT NULL AND deleted_at IS NULL;

-- JSONB indexes for metadata and preferences
CREATE INDEX idx_users_metadata ON users USING gin(metadata) WHERE metadata IS NOT NULL;
CREATE INDEX idx_users_preferences ON users USING gin(preferences) WHERE preferences IS NOT NULL;
CREATE INDEX idx_users_notification_settings ON users USING gin(notification_settings) WHERE notification_settings IS NOT NULL;
CREATE INDEX idx_users_privacy_settings ON users USING gin(privacy_settings) WHERE privacy_settings IS NOT NULL;
CREATE INDEX idx_users_backup_codes ON users USING gin(backup_codes) WHERE backup_codes IS NOT NULL;
CREATE INDEX idx_users_security_questions ON users USING gin(security_questions) WHERE security_questions IS NOT NULL;

-- Composite indexes for common queries
CREATE INDEX idx_users_status_user_type ON users (status, user_type) WHERE deleted_at IS NULL;
CREATE INDEX idx_users_email_status ON users (email, status) WHERE deleted_at IS NULL;
CREATE INDEX idx_users_username_status ON users (username, status) WHERE deleted_at IS NULL;
CREATE INDEX idx_users_created_at_status ON users (created_at, status) WHERE deleted_at IS NULL;
CREATE INDEX idx_users_phone_status ON users (phone_number, status) WHERE phone_number IS NOT NULL AND deleted_at IS NULL;

-- Partial indexes for specific use cases
CREATE INDEX idx_users_active ON users (id) WHERE status = 'active' AND is_active = TRUE AND deleted_at IS NULL;
CREATE INDEX idx_users_pending_verification ON users (id) WHERE is_verified = FALSE AND status = 'pending' AND deleted_at IS NULL;
CREATE INDEX idx_users_locked ON users (id) WHERE locked_until IS NOT NULL AND deleted_at IS NULL;
CREATE INDEX idx_users_expired_tokens ON users (id) WHERE (verification_expiry IS NOT NULL) OR (reset_token_expiry IS NOT NULL);
CREATE INDEX idx_users_superuser ON users (id) WHERE is_superuser = TRUE AND deleted_at IS NULL;
CREATE INDEX idx_users_two_factor_users ON users (id) WHERE two_factor_enabled = TRUE AND deleted_at IS NULL;

-- Create trigger for updated_at timestamp
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = CURRENT_TIMESTAMP;
    RETURN NEW;
END;
$$ language 'plpgsql';

CREATE TRIGGER update_users_updated_at
    BEFORE UPDATE ON users
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

-- Add comments for documentation
COMMENT ON TABLE users IS 'Core users table storing user accounts, profiles, preferences, and security information for the payment gateway platform';
COMMENT ON COLUMN users.id IS 'Unique identifier for the user';
COMMENT ON COLUMN users.username IS 'Unique username for login (3-50 characters, alphanumeric)';
COMMENT ON COLUMN users.email IS 'Unique email address for the user';
COMMENT ON COLUMN users.phone_number IS 'Phone number for the user (optional, must be unique if provided)';
COMMENT ON COLUMN users.first_name IS 'User first name (required)';
COMMENT ON COLUMN users.last_name IS 'User last name (required)';
COMMENT ON COLUMN users.password_hash IS 'Bcrypt hashed password';
COMMENT ON COLUMN users.salt IS 'Salt used for password hashing';
COMMENT ON COLUMN users.two_factor_secret IS 'TOTP secret for two-factor authentication';
COMMENT ON COLUMN users.status IS 'Current status of the user account';
COMMENT ON COLUMN users.user_type IS 'Type of user account (regular, admin, system, guest)';
COMMENT ON COLUMN users.is_verified IS 'Whether the user has verified their account';
COMMENT ON COLUMN users.is_active IS 'Whether the user account is active';
COMMENT ON COLUMN users.is_superuser IS 'Whether the user has superuser privileges';
COMMENT ON COLUMN users.preferences IS 'User preferences stored as JSONB';
COMMENT ON COLUMN users.notification_settings IS 'User notification preferences stored as JSONB';
COMMENT ON COLUMN users.privacy_settings IS 'User privacy settings stored as JSONB';
COMMENT ON COLUMN users.metadata IS 'Additional flexible metadata stored as JSONB';
COMMENT ON COLUMN users.version IS 'Version number for optimistic locking';

-- Grant appropriate permissions (adjust as needed for your environment)
-- GRANT SELECT, INSERT, UPDATE, DELETE ON users TO app_user;
-- GRANT USAGE, SELECT ON SEQUENCE users_id_seq TO app_user;