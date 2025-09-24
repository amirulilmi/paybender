package models

import (
	"encoding/json"
	"fmt"
	"net"
	"strings"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// AuditAction represents the type of action being audited
type AuditAction string

const (
	// Authentication actions
	AuditActionLogin            AuditAction = "login"
	AuditActionLogout           AuditAction = "logout"
	AuditActionLoginFailed      AuditAction = "login_failed"
	AuditActionPasswordChange   AuditAction = "password_change"
	AuditActionPasswordReset    AuditAction = "password_reset"
	AuditActionTwoFactorEnable  AuditAction = "two_factor_enable"
	AuditActionTwoFactorDisable AuditAction = "two_factor_disable"
	AuditActionEmailVerify      AuditAction = "email_verify"
	AuditActionAccountLock      AuditAction = "account_lock"
	AuditActionAccountUnlock    AuditAction = "account_unlock"

	// User management actions
	AuditActionUserCreate     AuditAction = "user_create"
	AuditActionUserUpdate     AuditAction = "user_update"
	AuditActionUserDelete     AuditAction = "user_delete"
	AuditActionUserActivate   AuditAction = "user_activate"
	AuditActionUserDeactivate AuditAction = "user_deactivate"
	AuditActionUserSuspend    AuditAction = "user_suspend"
	AuditActionProfileUpdate  AuditAction = "profile_update"

	// Role and permission actions
	AuditActionRoleAssign       AuditAction = "role_assign"
	AuditActionRoleRevoke       AuditAction = "role_revoke"
	AuditActionRoleCreate       AuditAction = "role_create"
	AuditActionRoleUpdate       AuditAction = "role_update"
	AuditActionRoleDelete       AuditAction = "role_delete"
	AuditActionPermissionGrant  AuditAction = "permission_grant"
	AuditActionPermissionRevoke AuditAction = "permission_revoke"

	// System actions
	AuditActionSystemAccess      AuditAction = "system_access"
	AuditActionSystemConfig      AuditAction = "system_config"
	AuditActionSystemMaintenance AuditAction = "system_maintenance"
	AuditActionDataExport        AuditAction = "data_export"
	AuditActionDataImport        AuditAction = "data_import"
	AuditActionBackupCreate      AuditAction = "backup_create"
	AuditActionBackupRestore     AuditAction = "backup_restore"

	// Resource actions
	AuditActionResourceCreate AuditAction = "resource_create"
	AuditActionResourceRead   AuditAction = "resource_read"
	AuditActionResourceUpdate AuditAction = "resource_update"
	AuditActionResourceDelete AuditAction = "resource_delete"
	AuditActionResourceAccess AuditAction = "resource_access"

	// Security actions
	AuditActionSecurityViolation  AuditAction = "security_violation"
	AuditActionAccessDenied       AuditAction = "access_denied"
	AuditActionSuspiciousActivity AuditAction = "suspicious_activity"
	AuditActionBruteForceAttempt  AuditAction = "brute_force_attempt"
	AuditActionUnauthorizedAccess AuditAction = "unauthorized_access"
)

// AuditResult represents the result of an audited action
type AuditResult string

const (
	AuditResultSuccess AuditResult = "success"
	AuditResultFailure AuditResult = "failure"
	AuditResultError   AuditResult = "error"
	AuditResultBlocked AuditResult = "blocked"
	AuditResultPending AuditResult = "pending"
)

// AuditSeverity represents the severity level of an audit event
type AuditSeverity string

const (
	AuditSeverityLow      AuditSeverity = "low"
	AuditSeverityMedium   AuditSeverity = "medium"
	AuditSeverityHigh     AuditSeverity = "high"
	AuditSeverityCritical AuditSeverity = "critical"
)

// AuditCategory represents the category of an audit event
type AuditCategory string

const (
	AuditCategoryAuthentication AuditCategory = "authentication"
	AuditCategoryAuthorization  AuditCategory = "authorization"
	AuditCategoryUserManagement AuditCategory = "user_management"
	AuditCategorySystemAccess   AuditCategory = "system_access"
	AuditCategoryDataAccess     AuditCategory = "data_access"
	AuditCategorySecurity       AuditCategory = "security"
	AuditCategoryConfiguration  AuditCategory = "configuration"
	AuditCategoryMaintenance    AuditCategory = "maintenance"
)

// AuditContext represents additional context information for an audit event
type AuditContext struct {
	// Request context
	RequestID     string `json:"request_id,omitempty"`
	SessionID     string `json:"session_id,omitempty"`
	CorrelationID string `json:"correlation_id,omitempty"`
	TraceID       string `json:"trace_id,omitempty"`
	SpanID        string `json:"span_id,omitempty"`

	// Network context
	IPAddress    string `json:"ip_address,omitempty"`
	UserAgent    string `json:"user_agent,omitempty"`
	Referer      string `json:"referer,omitempty"`
	ForwardedFor string `json:"forwarded_for,omitempty"`
	GeoLocation  string `json:"geo_location,omitempty"`

	// Application context
	Application string `json:"application,omitempty"`
	Module      string `json:"module,omitempty"`
	Component   string `json:"component,omitempty"`
	Version     string `json:"version,omitempty"`
	Environment string `json:"environment,omitempty"`

	// Device context
	DeviceID        string `json:"device_id,omitempty"`
	DeviceType      string `json:"device_type,omitempty"`
	Platform        string `json:"platform,omitempty"`
	Browser         string `json:"browser,omitempty"`
	OperatingSystem string `json:"operating_system,omitempty"`

	// Additional metadata
	Tags         []string               `json:"tags,omitempty"`
	Labels       map[string]string      `json:"labels,omitempty"`
	CustomFields map[string]interface{} `json:"custom_fields,omitempty"`
}

// AuditChanges represents the changes made in an audit event
type AuditChanges struct {
	Before map[string]interface{} `json:"before,omitempty"`
	After  map[string]interface{} `json:"after,omitempty"`
	Fields []string               `json:"fields,omitempty"`
}

// AuditLog represents an audit log entry for tracking user activities
type AuditLog struct {
	AuditableModel

	// Core audit fields
	Action      AuditAction   `gorm:"size:50;not null;index" json:"action" validate:"required"`
	Result      AuditResult   `gorm:"size:20;not null;index" json:"result" validate:"required,oneof=success failure error blocked pending"`
	Severity    AuditSeverity `gorm:"size:20;default:'low';index" json:"severity" validate:"oneof=low medium high critical"`
	Category    AuditCategory `gorm:"size:30;not null;index" json:"category" validate:"required"`
	Description string        `gorm:"type:text" json:"description" validate:"max=2000"`
	Message     string        `gorm:"type:text" json:"message" validate:"max=1000"`

	// User and actor information
	UserID    *uuid.UUID `gorm:"type:uuid;index" json:"user_id,omitempty"`
	User      *User      `gorm:"foreignKey:UserID;constraint:OnDelete:SET NULL" json:"user,omitempty"`
	ActorID   *uuid.UUID `gorm:"type:uuid;index" json:"actor_id,omitempty"`
	Actor     *User      `gorm:"foreignKey:ActorID;constraint:OnDelete:SET NULL" json:"actor,omitempty"`
	ActorType string     `gorm:"size:50;default:'user'" json:"actor_type" validate:"max=50"`
	ActorName string     `gorm:"size:200" json:"actor_name" validate:"max=200"`

	// Resource information
	ResourceType string     `gorm:"size:100;index" json:"resource_type" validate:"max=100"`
	ResourceID   *uuid.UUID `gorm:"type:uuid;index" json:"resource_id,omitempty"`
	ResourceName string     `gorm:"size:255" json:"resource_name" validate:"max=255"`
	ResourcePath string     `gorm:"size:500" json:"resource_path" validate:"max=500"`

	// Request and response information
	RequestMethod string `gorm:"size:10" json:"request_method" validate:"max=10"`
	RequestPath   string `gorm:"size:500" json:"request_path" validate:"max=500"`
	RequestQuery  string `gorm:"type:text" json:"request_query,omitempty"`
	RequestBody   string `gorm:"type:text" json:"request_body,omitempty"`
	ResponseCode  *int   `json:"response_code,omitempty"`
	ResponseSize  *int64 `json:"response_size,omitempty"`

	// Timing information
	Timestamp   time.Time      `gorm:"not null;index" json:"timestamp"`
	Duration    *time.Duration `json:"duration,omitempty"`
	ProcessedAt *time.Time     `gorm:"index" json:"processed_at,omitempty"`

	// Network and location information
	IPAddress    string   `gorm:"size:45;index" json:"ip_address" validate:"max=45"`
	UserAgent    string   `gorm:"size:1000" json:"user_agent" validate:"max=1000"`
	Referer      string   `gorm:"size:500" json:"referer" validate:"max=500"`
	ForwardedFor string   `gorm:"size:255" json:"forwarded_for" validate:"max=255"`
	GeoLocation  string   `gorm:"size:255" json:"geo_location" validate:"max=255"`
	CountryCode  string   `gorm:"size:2;index" json:"country_code" validate:"max=2"`
	Region       string   `gorm:"size:100" json:"region" validate:"max=100"`
	City         string   `gorm:"size:100" json:"city" validate:"max=100"`
	Latitude     *float64 `json:"latitude,omitempty"`
	Longitude    *float64 `json:"longitude,omitempty"`

	// Session and device information
	SessionID       string `gorm:"size:255;index" json:"session_id" validate:"max=255"`
	DeviceID        string `gorm:"size:255;index" json:"device_id" validate:"max=255"`
	DeviceType      string `gorm:"size:50" json:"device_type" validate:"max=50"`
	Platform        string `gorm:"size:50" json:"platform" validate:"max=50"`
	Browser         string `gorm:"size:100" json:"browser" validate:"max=100"`
	OperatingSystem string `gorm:"size:100" json:"operating_system" validate:"max=100"`

	// Application context
	Application   string `gorm:"size:100;index" json:"application" validate:"max=100"`
	Module        string `gorm:"size:100;index" json:"module" validate:"max=100"`
	Component     string `gorm:"size:100" json:"component" validate:"max=100"`
	Version       string `gorm:"size:50" json:"version" validate:"max=50"`
	Environment   string `gorm:"size:50;index" json:"environment" validate:"max=50"`
	RequestID     string `gorm:"size:255;index" json:"request_id" validate:"max=255"`
	CorrelationID string `gorm:"size:255;index" json:"correlation_id" validate:"max=255"`
	TraceID       string `gorm:"size:255;index" json:"trace_id" validate:"max=255"`
	SpanID        string `gorm:"size:255" json:"span_id" validate:"max=255"`

	// Error and exception information
	ErrorMessage string `gorm:"type:text" json:"error_message,omitempty"`
	ErrorCode    string `gorm:"size:100" json:"error_code" validate:"max=100"`
	StackTrace   string `gorm:"type:text" json:"stack_trace,omitempty"`
	Exception    string `gorm:"type:text" json:"exception,omitempty"`

	// Risk and compliance information
	RiskScore       *float64   `gorm:"index" json:"risk_score,omitempty"`
	ThreatLevel     string     `gorm:"size:20;index" json:"threat_level" validate:"max=20"`
	ComplianceFlags JSONArray  `gorm:"type:jsonb" json:"compliance_flags,omitempty"`
	SecurityFlags   JSONArray  `gorm:"type:jsonb" json:"security_flags,omitempty"`
	RequiresReview  bool       `gorm:"default:false;index" json:"requires_review"`
	ReviewedAt      *time.Time `gorm:"index" json:"reviewed_at,omitempty"`
	ReviewedBy      *uuid.UUID `gorm:"type:uuid;index" json:"reviewed_by,omitempty"`
	Reviewer        *User      `gorm:"foreignKey:ReviewedBy;constraint:OnDelete:SET NULL" json:"reviewer,omitempty"`

	// Data retention and archival
	RetentionPeriod *time.Duration `json:"retention_period,omitempty"`
	ExpiresAt       *time.Time     `gorm:"index" json:"expires_at,omitempty"`
	IsArchived      bool           `gorm:"default:false;index" json:"is_archived"`
	ArchivedAt      *time.Time     `gorm:"index" json:"archived_at,omitempty"`
	ArchivedBy      *uuid.UUID     `gorm:"type:uuid" json:"archived_by,omitempty"`
	IsAnonymized    bool           `gorm:"default:false;index" json:"is_anonymized"`
	AnonymizedAt    *time.Time     `gorm:"index" json:"anonymized_at,omitempty"`
	AnonymizedBy    *uuid.UUID     `gorm:"type:uuid" json:"anonymized_by,omitempty"`

	// Structured data fields
	Context  AuditContext `gorm:"type:jsonb" json:"context,omitempty"`
	Changes  AuditChanges `gorm:"type:jsonb" json:"changes,omitempty"`
	Metadata JSONMap      `gorm:"type:jsonb" json:"metadata,omitempty"`
	Tags     JSONArray    `gorm:"type:jsonb" json:"tags,omitempty"`
	Labels   JSONMap      `gorm:"type:jsonb" json:"labels,omitempty"`
}

// TableName returns the table name for the AuditLog model
func (AuditLog) TableName() string {
	return "audit_logs"
}

// BeforeCreate hook for AuditLog
func (a *AuditLog) BeforeCreate(tx *gorm.DB) error {
	// Set timestamp if not provided
	if a.Timestamp.IsZero() {
		a.Timestamp = time.Now()
	}

	// Auto-infer category if not set
	if a.Category == "" {
		a.Category = a.inferCategoryFromAction()
	}

	// Auto-infer severity if not set
	if a.Severity == "" {
		a.Severity = a.inferSeverityFromAction()
	}

	// Set requires review for high-risk events
	if a.Severity == AuditSeverityCritical || a.Severity == AuditSeverityHigh {
		a.RequiresReview = true
	}

	// Set expiration date based on retention policy
	if a.ExpiresAt == nil {
		a.setDefaultExpiration()
	}

	// Validate IP address format
	if a.IPAddress != "" && !a.isValidIPAddress(a.IPAddress) {
		return fmt.Errorf("invalid IP address format: %s", a.IPAddress)
	}

	// Set processed timestamp
	now := time.Now()
	a.ProcessedAt = &now

	return nil
}

// BeforeUpdate hook for AuditLog
func (a *AuditLog) BeforeUpdate(tx *gorm.DB) error {
	// Audit logs should generally be immutable after creation
	// Only allow updates to review status, archival, and anonymization fields
	return nil
}

// Validation method
func (a *AuditLog) Validate() error {
	if a.Action == "" {
		return fmt.Errorf("action is required")
	}

	if a.Result == "" {
		return fmt.Errorf("result is required")
	}

	if a.Category == "" {
		return fmt.Errorf("category is required")
	}

	if len(a.Description) > 2000 {
		return fmt.Errorf("description exceeds maximum length of 2000 characters")
	}

	if len(a.Message) > 1000 {
		return fmt.Errorf("message exceeds maximum length of 1000 characters")
	}

	if a.IPAddress != "" && !a.isValidIPAddress(a.IPAddress) {
		return fmt.Errorf("invalid IP address format: %s", a.IPAddress)
	}

	return nil
}

// Helper methods

// inferCategoryFromAction infers the audit category from the action
func (a *AuditLog) inferCategoryFromAction() AuditCategory {
	switch a.Action {
	case AuditActionLogin, AuditActionLogout, AuditActionLoginFailed,
		AuditActionPasswordChange, AuditActionPasswordReset,
		AuditActionTwoFactorEnable, AuditActionTwoFactorDisable,
		AuditActionEmailVerify:
		return AuditCategoryAuthentication

	case AuditActionRoleAssign, AuditActionRoleRevoke,
		AuditActionPermissionGrant, AuditActionPermissionRevoke,
		AuditActionAccessDenied:
		return AuditCategoryAuthorization

	case AuditActionUserCreate, AuditActionUserUpdate, AuditActionUserDelete,
		AuditActionUserActivate, AuditActionUserDeactivate, AuditActionUserSuspend,
		AuditActionProfileUpdate, AuditActionAccountLock, AuditActionAccountUnlock:
		return AuditCategoryUserManagement

	case AuditActionSystemAccess, AuditActionSystemConfig, AuditActionSystemMaintenance:
		return AuditCategorySystemAccess

	case AuditActionResourceCreate, AuditActionResourceRead,
		AuditActionResourceUpdate, AuditActionResourceDelete,
		AuditActionResourceAccess, AuditActionDataExport, AuditActionDataImport:
		return AuditCategoryDataAccess

	case AuditActionSecurityViolation, AuditActionSuspiciousActivity,
		AuditActionBruteForceAttempt, AuditActionUnauthorizedAccess:
		return AuditCategorySecurity

	case AuditActionRoleCreate, AuditActionRoleUpdate, AuditActionRoleDelete,
		AuditActionBackupCreate, AuditActionBackupRestore:
		return AuditCategoryConfiguration

	default:
		return AuditCategorySystemAccess
	}
}

// inferSeverityFromAction infers the audit severity from the action
func (a *AuditLog) inferSeverityFromAction() AuditSeverity {
	switch a.Action {
	case AuditActionSecurityViolation, AuditActionUnauthorizedAccess,
		AuditActionUserDelete, AuditActionSystemConfig,
		AuditActionBackupRestore, AuditActionDataExport:
		return AuditSeverityCritical

	case AuditActionLoginFailed, AuditActionBruteForceAttempt,
		AuditActionSuspiciousActivity, AuditActionAccessDenied,
		AuditActionAccountLock, AuditActionUserSuspend:
		return AuditSeverityHigh

	case AuditActionPasswordChange, AuditActionPasswordReset,
		AuditActionUserCreate, AuditActionUserUpdate,
		AuditActionRoleAssign, AuditActionRoleRevoke,
		AuditActionPermissionGrant, AuditActionPermissionRevoke:
		return AuditSeverityMedium

	default:
		return AuditSeverityLow
	}
}

// setDefaultExpiration sets the default expiration based on severity and category
func (a *AuditLog) setDefaultExpiration() {
	var retentionDays int

	// Set retention period based on severity and category
	switch a.Severity {
	case AuditSeverityCritical:
		retentionDays = 2555 // 7 years
	case AuditSeverityHigh:
		retentionDays = 1095 // 3 years
	case AuditSeverityMedium:
		retentionDays = 365 // 1 year
	default:
		retentionDays = 90 // 3 months
	}

	// Extend retention for security and compliance events
	if a.Category == AuditCategorySecurity || len(a.ComplianceFlags) > 0 {
		retentionDays = 2555 // 7 years
	}

	expiresAt := time.Now().AddDate(0, 0, retentionDays)
	a.ExpiresAt = &expiresAt
	retentionPeriod := time.Duration(retentionDays) * 24 * time.Hour
	a.RetentionPeriod = &retentionPeriod
}

// isValidIPAddress validates IP address format
func (a *AuditLog) isValidIPAddress(ip string) bool {
	return net.ParseIP(ip) != nil
}

// Status check methods

// IsExpired checks if the audit log has expired
func (a *AuditLog) IsExpired() bool {
	return a.ExpiresAt != nil && time.Now().After(*a.ExpiresAt)
}

// IsHighRisk checks if the audit log represents a high-risk event
func (a *AuditLog) IsHighRisk() bool {
	return a.Severity == AuditSeverityHigh || a.Severity == AuditSeverityCritical ||
		a.Category == AuditCategorySecurity || a.RiskScore != nil && *a.RiskScore >= 7.0
}

// IsCritical checks if the audit log is critical
func (a *AuditLog) IsCritical() bool {
	return a.Severity == AuditSeverityCritical
}

// IsSecurityEvent checks if the audit log is a security event
func (a *AuditLog) IsSecurityEvent() bool {
	return a.Category == AuditCategorySecurity || len(a.SecurityFlags) > 0
}

// IsFailure checks if the audit log represents a failed action
func (a *AuditLog) IsFailure() bool {
	return a.Result == AuditResultFailure || a.Result == AuditResultError || a.Result == AuditResultBlocked
}

// CanBeArchived checks if the audit log can be archived
func (a *AuditLog) CanBeArchived() bool {
	return !a.IsArchived && (a.IsExpired() || (a.RequiresReview && a.ReviewedAt != nil))
}

// CanBeAnonymized checks if the audit log can be anonymized
func (a *AuditLog) CanBeAnonymized() bool {
	return !a.IsAnonymized && a.IsArchived && a.IsExpired()
}

// Archive marks the audit log as archived
func (a *AuditLog) Archive() error {
	if a.IsArchived {
		return fmt.Errorf("audit log is already archived")
	}

	now := time.Now()
	a.IsArchived = true
	a.ArchivedAt = &now

	return nil
}

// Anonymize anonymizes sensitive data in the audit log
func (a *AuditLog) Anonymize() error {
	if a.IsAnonymized {
		return fmt.Errorf("audit log is already anonymized")
	}

	if !a.CanBeAnonymized() {
		return fmt.Errorf("audit log cannot be anonymized")
	}

	// Anonymize sensitive fields
	a.UserID = nil
	a.ActorID = nil
	a.ActorName = "[ANONYMIZED]"
	a.IPAddress = "[ANONYMIZED]"
	a.UserAgent = "[ANONYMIZED]"
	a.SessionID = "[ANONYMIZED]"
	a.DeviceID = "[ANONYMIZED]"
	a.RequestBody = ""
	a.ErrorMessage = "[ANONYMIZED]"
	a.StackTrace = ""
	a.Exception = ""

	// Clear context sensitive data
	a.Context = AuditContext{}
	a.Metadata = make(JSONMap)

	now := time.Now()
	a.IsAnonymized = true
	a.AnonymizedAt = &now

	return nil
}

// Review methods

// MarkReviewed marks the audit log as reviewed
func (a *AuditLog) MarkReviewed(reviewerID uuid.UUID) error {
	if !a.RequiresReview {
		return fmt.Errorf("audit log does not require review")
	}
	if a.ReviewedAt != nil {
		return fmt.Errorf("audit log has already been reviewed")
	}

	now := time.Now()
	a.ReviewedAt = &now
	a.ReviewedBy = &reviewerID

	return nil
}

// ClearReview clears the review status
func (a *AuditLog) ClearReview() {
	a.ReviewedAt = nil
	a.ReviewedBy = nil
}

// Context and metadata methods

// SetContext sets the audit context
func (a *AuditLog) SetContext(ctx AuditContext) {
	a.Context = ctx
}

// AddContextTag adds a tag to the context
func (a *AuditLog) AddContextTag(tag string) {
	tag = strings.TrimSpace(tag)
	if tag == "" {
		return
	}

	// Check if tag already exists
	for _, existingTag := range a.Context.Tags {
		if existingTag == tag {
			return
		}
	}

	a.Context.Tags = append(a.Context.Tags, tag)
}

// RemoveContextTag removes a tag from the context
func (a *AuditLog) RemoveContextTag(tag string) {
	for i, existingTag := range a.Context.Tags {
		if existingTag == tag {
			a.Context.Tags = append(a.Context.Tags[:i], a.Context.Tags[i+1:]...)
			return
		}
	}
}

// SetContextLabel sets a label in the context
func (a *AuditLog) SetContextLabel(key, value string) {
	if a.Context.Labels == nil {
		a.Context.Labels = make(map[string]string)
	}
	a.Context.Labels[key] = value
}

// GetContextLabel gets a label from the context
func (a *AuditLog) GetContextLabel(key string) (string, bool) {
	if a.Context.Labels == nil {
		return "", false
	}
	value, exists := a.Context.Labels[key]
	return value, exists
}

// SetContextCustomField sets a custom field in the context
func (a *AuditLog) SetContextCustomField(key string, value interface{}) {
	if a.Context.CustomFields == nil {
		a.Context.CustomFields = make(map[string]interface{})
	}
	a.Context.CustomFields[key] = value
}

// GetContextCustomField gets a custom field from the context
func (a *AuditLog) GetContextCustomField(key string) (interface{}, bool) {
	if a.Context.CustomFields == nil {
		return nil, false
	}
	value, exists := a.Context.CustomFields[key]
	return value, exists
}

// SetMetadata sets a metadata field
func (a *AuditLog) SetMetadata(key string, value interface{}) {
	if a.Metadata == nil {
		a.Metadata = make(JSONMap)
	}
	a.Metadata[key] = value
}

// GetMetadata gets a metadata field
func (a *AuditLog) GetMetadata(key string) (interface{}, bool) {
	if a.Metadata == nil {
		return nil, false
	}
	value, exists := a.Metadata[key]
	return value, exists
}

// Changes tracking methods

// SetChanges sets the changes information
func (a *AuditLog) SetChanges(before, after map[string]interface{}) {
	a.Changes = AuditChanges{
		Before: before,
		After:  after,
		Fields: a.getChangedFields(before, after),
	}
}

// GetChangedFields returns the list of changed fields
func (a *AuditLog) GetChangedFields() []string {
	return a.Changes.Fields
}

// HasChanges checks if there are any changes
func (a *AuditLog) HasChanges() bool {
	return len(a.Changes.Fields) > 0
}

// getChangedFields compares before and after maps to find changed fields
func (a *AuditLog) getChangedFields(before, after map[string]interface{}) []string {
	var fields []string
	allFields := make(map[string]bool)

	// Collect all field names
	for field := range before {
		allFields[field] = true
	}
	for field := range after {
		allFields[field] = true
	}

	// Check for changes
	for field := range allFields {
		beforeValue, beforeExists := before[field]
		afterValue, afterExists := after[field]

		if !beforeExists || !afterExists || !a.compareValues(beforeValue, afterValue) {
			fields = append(fields, field)
		}
	}

	return fields
}

// compareValues compares two values for equality
func (a *AuditLog) compareValues(v1, v2 interface{}) bool {
	// Simple comparison - can be enhanced for complex types
	return fmt.Sprintf("%v", v1) == fmt.Sprintf("%v", v2)
}

// Compliance and security methods

// AddComplianceFlag adds a compliance flag
func (a *AuditLog) AddComplianceFlag(flag string) {
	flag = strings.TrimSpace(flag)
	if flag == "" {
		return
	}

	// Check if flag already exists
	for _, existingFlag := range a.ComplianceFlags {
		if flagStr, ok := existingFlag.(string); ok && flagStr == flag {
			return
		}
	}

	a.ComplianceFlags = append(a.ComplianceFlags, flag)
}

// RemoveComplianceFlag removes a compliance flag
func (a *AuditLog) RemoveComplianceFlag(flag string) {
	for i, existingFlag := range a.ComplianceFlags {
		if flagStr, ok := existingFlag.(string); ok && flagStr == flag {
			a.ComplianceFlags = append(a.ComplianceFlags[:i], a.ComplianceFlags[i+1:]...)
			return
		}
	}
}

// HasComplianceFlag checks if a compliance flag exists
func (a *AuditLog) HasComplianceFlag(flag string) bool {
	for _, existingFlag := range a.ComplianceFlags {
		if flagStr, ok := existingFlag.(string); ok && flagStr == flag {
			return true
		}
	}
	return false
}

// AddSecurityFlag adds a security flag
func (a *AuditLog) AddSecurityFlag(flag string) {
	flag = strings.TrimSpace(flag)
	if flag == "" {
		return
	}

	// Check if flag already exists
	for _, existingFlag := range a.SecurityFlags {
		if flagStr, ok := existingFlag.(string); ok && flagStr == flag {
			return
		}
	}

	a.SecurityFlags = append(a.SecurityFlags, flag)
}

// RemoveSecurityFlag removes a security flag
func (a *AuditLog) RemoveSecurityFlag(flag string) {
	for i, existingFlag := range a.SecurityFlags {
		if flagStr, ok := existingFlag.(string); ok && flagStr == flag {
			a.SecurityFlags = append(a.SecurityFlags[:i], a.SecurityFlags[i+1:]...)
			return
		}
	}
}

// HasSecurityFlag checks if a security flag exists
func (a *AuditLog) HasSecurityFlag(flag string) bool {
	for _, existingFlag := range a.SecurityFlags {
		if flagStr, ok := existingFlag.(string); ok && flagStr == flag {
			return true
		}
	}
	return false
}

// Utility methods

// ToMap converts the audit log to a map representation
func (a *AuditLog) ToMap() map[string]interface{} {
	data, _ := json.Marshal(a)
	var result map[string]interface{}
	json.Unmarshal(data, &result)
	return result
}

// ToSummaryMap converts the audit log to a summary map representation
func (a *AuditLog) ToSummaryMap() map[string]interface{} {
	return map[string]interface{}{
		"id":          a.ID,
		"action":      a.Action,
		"result":      a.Result,
		"severity":    a.Severity,
		"category":    a.Category,
		"description": a.Description,
		"user_id":     a.UserID,
		"actor_id":    a.ActorID,
		"timestamp":   a.Timestamp,
		"ip_address":  a.IPAddress,
		"created_at":  a.CreatedAt,
	}
}

// Helper functions for creating audit logs

// NewAuditLog creates a new audit log entry
func NewAuditLog(action AuditAction, result AuditResult, userID *uuid.UUID, description string) *AuditLog {
	return &AuditLog{
		Action:      action,
		Result:      result,
		UserID:      userID,
		ActorID:     userID,
		Description: description,
		Timestamp:   time.Now(),
	}
}

// NewSuccessAuditLog creates a new successful audit log entry
func NewSuccessAuditLog(action AuditAction, userID *uuid.UUID, description string) *AuditLog {
	return NewAuditLog(action, AuditResultSuccess, userID, description)
}

// NewFailureAuditLog creates a new failed audit log entry
func NewFailureAuditLog(action AuditAction, userID *uuid.UUID, description string, errorMsg string) *AuditLog {
	auditLog := NewAuditLog(action, AuditResultFailure, userID, description)
	auditLog.ErrorMessage = errorMsg
	return auditLog
}

// NewSecurityAuditLog creates a new security-related audit log entry
func NewSecurityAuditLog(action AuditAction, result AuditResult, userID *uuid.UUID, description string, severity AuditSeverity) *AuditLog {
	auditLog := NewAuditLog(action, result, userID, description)
	auditLog.Category = AuditCategorySecurity
	auditLog.Severity = severity
	auditLog.RequiresReview = true
	return auditLog
}

// NewSystemAuditLog creates a new system-related audit log entry
func NewSystemAuditLog(action AuditAction, result AuditResult, description string) *AuditLog {
	auditLog := NewAuditLog(action, result, nil, description)
	auditLog.ActorType = "system"
	auditLog.ActorName = "System"
	auditLog.Category = AuditCategorySystemAccess
	return auditLog
}
