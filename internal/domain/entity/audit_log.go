package entity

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
	*BaseEntity

	// Core audit fields
	Action      AuditAction   `json:"action" gorm:"size:50;not null;index" validate:"required"`
	Result      AuditResult   `json:"result" gorm:"size:20;not null;index" validate:"required,oneof=success failure error blocked pending"`
	Severity    AuditSeverity `json:"severity" gorm:"size:20;default:'low';index" validate:"oneof=low medium high critical"`
	Category    AuditCategory `json:"category" gorm:"size:30;not null;index" validate:"required"`
	Description string        `json:"description" gorm:"type:text" validate:"max=2000"`
	Message     string        `json:"message" gorm:"type:text" validate:"max=1000"`

	// User and actor information
	UserID    *uuid.UUID `json:"user_id" gorm:"type:uuid;index"`
	User      *User      `json:"user,omitempty" gorm:"foreignKey:UserID;constraint:OnDelete:SET NULL"`
	ActorID   *uuid.UUID `json:"actor_id" gorm:"type:uuid;index"`
	Actor     *User      `json:"actor,omitempty" gorm:"foreignKey:ActorID;constraint:OnDelete:SET NULL"`
	ActorType string     `json:"actor_type" gorm:"size:50;default:'user'" validate:"max=50"`
	ActorName string     `json:"actor_name" gorm:"size:200" validate:"max=200"`

	// Resource information
	ResourceType string     `json:"resource_type" gorm:"size:100;index" validate:"max=100"`
	ResourceID   *uuid.UUID `json:"resource_id" gorm:"type:uuid;index"`
	ResourceName string     `json:"resource_name" gorm:"size:200" validate:"max=200"`
	ResourcePath string     `json:"resource_path" gorm:"size:500" validate:"max=500"`

	// Context and metadata
	Context  AuditContext           `json:"context" gorm:"serializer:json"`
	Changes  *AuditChanges          `json:"changes,omitempty" gorm:"serializer:json"`
	Metadata map[string]interface{} `json:"metadata,omitempty" gorm:"serializer:json"`

	// Timing information
	Timestamp time.Time  `json:"timestamp" gorm:"not null;index"`
	Duration  *int64     `json:"duration,omitempty"` // Duration in milliseconds
	ExpiresAt *time.Time `json:"expires_at" gorm:"index"`

	// Error and debugging information
	ErrorCode    string `json:"error_code,omitempty" gorm:"size:100" validate:"max=100"`
	ErrorMessage string `json:"error_message,omitempty" gorm:"type:text" validate:"max=2000"`
	StackTrace   string `json:"stack_trace,omitempty" gorm:"type:text"`

	// Compliance and retention
	RetentionPeriod *int       `json:"retention_period,omitempty"` // Retention period in days
	ArchivedAt      *time.Time `json:"archived_at"`
	IsArchived      bool       `json:"is_archived" gorm:"default:false;index"`
	IsAnonymized    bool       `json:"is_anonymized" gorm:"default:false"`
	ComplianceFlags []string   `json:"compliance_flags,omitempty" gorm:"serializer:json"`

	// Risk and security scoring
	RiskScore      *float64   `json:"risk_score,omitempty" gorm:"index"`
	ThreatLevel    string     `json:"threat_level,omitempty" gorm:"size:20" validate:"max=20"`
	SecurityFlags  []string   `json:"security_flags,omitempty" gorm:"serializer:json"`
	RequiresReview bool       `json:"requires_review" gorm:"default:false;index"`
	ReviewedAt     *time.Time `json:"reviewed_at"`
	ReviewedBy     *uuid.UUID `json:"reviewed_by" gorm:"type:uuid"`
	Reviewer       *User      `json:"reviewer,omitempty" gorm:"foreignKey:ReviewedBy;constraint:OnDelete:SET NULL"`

	// Soft delete support
	DeletedAt gorm.DeletedAt `json:"-" gorm:"index" swaggerignore:"true"`
}

// TableName returns the table name for the AuditLog entity
func (a *AuditLog) TableName() string {
	return "audit_logs"
}

// BeforeCreate is a GORM hook that runs before creating an audit log
func (a *AuditLog) BeforeCreate(tx *gorm.DB) error {
	if err := a.BaseEntity.BeforeCreate(tx); err != nil {
		return err
	}

	// Set timestamp if not provided
	if a.Timestamp.IsZero() {
		a.Timestamp = time.Now()
	}

	// Set default values
	if a.Severity == "" {
		a.Severity = AuditSeverityLow
	}
	if a.ActorType == "" {
		a.ActorType = "user"
	}

	// Initialize maps if nil
	if a.Metadata == nil {
		a.Metadata = make(map[string]interface{})
	}
	if a.Context.Labels == nil {
		a.Context.Labels = make(map[string]string)
	}
	if a.Context.CustomFields == nil {
		a.Context.CustomFields = make(map[string]interface{})
	}
	if a.Context.Tags == nil {
		a.Context.Tags = make([]string, 0)
	}
	if a.ComplianceFlags == nil {
		a.ComplianceFlags = make([]string, 0)
	}
	if a.SecurityFlags == nil {
		a.SecurityFlags = make([]string, 0)
	}

	// Set category based on action if not provided
	if a.Category == "" {
		a.Category = a.inferCategoryFromAction()
	}

	// Set severity based on action if not explicitly set
	if a.Severity == AuditSeverityLow {
		a.Severity = a.inferSeverityFromAction()
	}

	// Set risk score based on action and severity
	if a.RiskScore == nil {
		riskScore := a.calculateRiskScore()
		a.RiskScore = &riskScore
	}

	// Set expiration based on retention policy
	if a.ExpiresAt == nil && a.RetentionPeriod != nil {
		expiresAt := a.Timestamp.AddDate(0, 0, *a.RetentionPeriod)
		a.ExpiresAt = &expiresAt
	}

	// Set requires review flag for high-risk events
	if a.Severity == AuditSeverityCritical || a.Severity == AuditSeverityHigh {
		a.RequiresReview = true
	}

	return nil
}

// BeforeUpdate is a GORM hook that runs before updating an audit log
func (a *AuditLog) BeforeUpdate(tx *gorm.DB) error {
	if err := a.BaseEntity.BeforeUpdate(tx); err != nil {
		return err
	}

	// Prevent modification of core audit fields after creation
	// Only allow updates to review fields, archival status, and metadata
	var original AuditLog
	if err := tx.First(&original, a.ID).Error; err != nil {
		return err
	}

	// Restore immutable fields
	a.Action = original.Action
	a.Result = original.Result
	a.UserID = original.UserID
	a.ActorID = original.ActorID
	a.ResourceType = original.ResourceType
	a.ResourceID = original.ResourceID
	a.Timestamp = original.Timestamp
	a.Context = original.Context
	a.Changes = original.Changes

	return nil
}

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

// calculateRiskScore calculates a risk score based on action and context
func (a *AuditLog) calculateRiskScore() float64 {
	baseScore := 0.0

	// Base score from severity
	switch a.Severity {
	case AuditSeverityCritical:
		baseScore = 9.0
	case AuditSeverityHigh:
		baseScore = 7.0
	case AuditSeverityMedium:
		baseScore = 5.0
	case AuditSeverityLow:
		baseScore = 2.0
	}

	// Adjust based on result
	switch a.Result {
	case AuditResultFailure, AuditResultError:
		baseScore += 1.0
	case AuditResultBlocked:
		baseScore += 2.0
	}

	// Adjust based on context
	if a.Context.IPAddress != "" {
		// Check if IP is from suspicious location or known bad IP
		if a.isSuspiciousIP(a.Context.IPAddress) {
			baseScore += 2.0
		}
	}

	// Cap at 10.0
	if baseScore > 10.0 {
		baseScore = 10.0
	}

	return baseScore
}

// isSuspiciousIP checks if an IP address is suspicious (simplified implementation)
func (a *AuditLog) isSuspiciousIP(ipStr string) bool {
	ip := net.ParseIP(ipStr)
	if ip == nil {
		return true // Invalid IP is suspicious
	}

	// Check for private IP ranges (less suspicious)
	if ip.IsPrivate() || ip.IsLoopback() {
		return false
	}

	// For production, this would check against threat intelligence feeds
	// For now, just return false
	return false
}

// Status and validation methods

// IsExpired checks if the audit log has expired
func (a *AuditLog) IsExpired() bool {
	if a.ExpiresAt == nil {
		return false
	}
	return time.Now().After(*a.ExpiresAt)
}

// IsHighRisk checks if the audit log represents a high-risk event
func (a *AuditLog) IsHighRisk() bool {
	return a.RiskScore != nil && *a.RiskScore >= 7.0
}

// IsCritical checks if the audit log is critical severity
func (a *AuditLog) IsCritical() bool {
	return a.Severity == AuditSeverityCritical
}

// IsSecurityEvent checks if the audit log is a security-related event
func (a *AuditLog) IsSecurityEvent() bool {
	return a.Category == AuditCategorySecurity || a.IsHighRisk()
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

// Archive and anonymization methods

// Archive archives the audit log
func (a *AuditLog) Archive() error {
	if !a.CanBeArchived() {
		return fmt.Errorf("audit log cannot be archived")
	}

	a.IsArchived = true
	now := time.Now()
	a.ArchivedAt = &now

	return nil
}

// Anonymize anonymizes sensitive data in the audit log
func (a *AuditLog) Anonymize() error {
	if !a.CanBeAnonymized() {
		return fmt.Errorf("audit log cannot be anonymized")
	}

	// Clear sensitive user information
	a.UserID = nil
	a.ActorID = nil
	a.ActorName = "[ANONYMIZED]"
	a.Context.IPAddress = "[ANONYMIZED]"
	a.Context.UserAgent = "[ANONYMIZED]"
	a.Context.DeviceID = "[ANONYMIZED]"
	a.Context.SessionID = "[ANONYMIZED]"

	// Clear custom fields that might contain sensitive data
	if a.Context.CustomFields != nil {
		for key := range a.Context.CustomFields {
			if a.isSensitiveField(key) {
				a.Context.CustomFields[key] = "[ANONYMIZED]"
			}
		}
	}

	// Clear sensitive metadata
	if a.Metadata != nil {
		for key := range a.Metadata {
			if a.isSensitiveField(key) {
				a.Metadata[key] = "[ANONYMIZED]"
			}
		}
	}

	a.IsAnonymized = true

	return nil
}

// isSensitiveField checks if a field name contains sensitive information
func (a *AuditLog) isSensitiveField(fieldName string) bool {
	sensitiveFields := []string{
		"email", "phone", "ssn", "credit_card", "password",
		"token", "key", "secret", "personal", "private",
		"address", "location", "ip", "device",
	}

	fieldLower := strings.ToLower(fieldName)
	for _, sensitive := range sensitiveFields {
		if strings.Contains(fieldLower, sensitive) {
			return true
		}
	}

	return false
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
		a.Metadata = make(map[string]interface{})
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

// SetChanges sets the changes for the audit log
func (a *AuditLog) SetChanges(before, after map[string]interface{}) {
	changes := &AuditChanges{
		Before: before,
		After:  after,
		Fields: make([]string, 0),
	}

	// Identify changed fields
	for key := range before {
		if afterValue, exists := after[key]; !exists || !a.isEqual(before[key], afterValue) {
			changes.Fields = append(changes.Fields, key)
		}
	}

	// Check for new fields
	for key := range after {
		if _, exists := before[key]; !exists {
			changes.Fields = append(changes.Fields, key)
		}
	}

	a.Changes = changes
}

// isEqual compares two values for equality (simplified implementation)
func (a *AuditLog) isEqual(v1, v2 interface{}) bool {
	// Convert to JSON for comparison (simple but effective)
	j1, err1 := json.Marshal(v1)
	j2, err2 := json.Marshal(v2)

	if err1 != nil || err2 != nil {
		return false
	}

	return string(j1) == string(j2)
}

// GetChangedFields returns the list of changed fields
func (a *AuditLog) GetChangedFields() []string {
	if a.Changes == nil {
		return []string{}
	}
	return a.Changes.Fields
}

// HasChanges checks if the audit log has change information
func (a *AuditLog) HasChanges() bool {
	return a.Changes != nil && len(a.Changes.Fields) > 0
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
		if existingFlag == flag {
			return
		}
	}

	a.ComplianceFlags = append(a.ComplianceFlags, flag)
}

// RemoveComplianceFlag removes a compliance flag
func (a *AuditLog) RemoveComplianceFlag(flag string) {
	for i, existingFlag := range a.ComplianceFlags {
		if existingFlag == flag {
			a.ComplianceFlags = append(a.ComplianceFlags[:i], a.ComplianceFlags[i+1:]...)
			return
		}
	}
}

// HasComplianceFlag checks if the audit log has a specific compliance flag
func (a *AuditLog) HasComplianceFlag(flag string) bool {
	for _, existingFlag := range a.ComplianceFlags {
		if existingFlag == flag {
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
		if existingFlag == flag {
			return
		}
	}

	a.SecurityFlags = append(a.SecurityFlags, flag)
}

// RemoveSecurityFlag removes a security flag
func (a *AuditLog) RemoveSecurityFlag(flag string) {
	for i, existingFlag := range a.SecurityFlags {
		if existingFlag == flag {
			a.SecurityFlags = append(a.SecurityFlags[:i], a.SecurityFlags[i+1:]...)
			return
		}
	}
}

// HasSecurityFlag checks if the audit log has a specific security flag
func (a *AuditLog) HasSecurityFlag(flag string) bool {
	for _, existingFlag := range a.SecurityFlags {
		if existingFlag == flag {
			return true
		}
	}
	return false
}

// Utility methods

// ToMap converts the audit log to a map for JSON serialization
func (a *AuditLog) ToMap() map[string]interface{} {
	return map[string]interface{}{
		"id":               a.ID,
		"action":           a.Action,
		"result":           a.Result,
		"severity":         a.Severity,
		"category":         a.Category,
		"description":      a.Description,
		"message":          a.Message,
		"user_id":          a.UserID,
		"actor_id":         a.ActorID,
		"actor_type":       a.ActorType,
		"actor_name":       a.ActorName,
		"resource_type":    a.ResourceType,
		"resource_id":      a.ResourceID,
		"resource_name":    a.ResourceName,
		"resource_path":    a.ResourcePath,
		"context":          a.Context,
		"changes":          a.Changes,
		"metadata":         a.Metadata,
		"timestamp":        a.Timestamp,
		"duration":         a.Duration,
		"expires_at":       a.ExpiresAt,
		"error_code":       a.ErrorCode,
		"error_message":    a.ErrorMessage,
		"retention_period": a.RetentionPeriod,
		"archived_at":      a.ArchivedAt,
		"is_archived":      a.IsArchived,
		"is_anonymized":    a.IsAnonymized,
		"compliance_flags": a.ComplianceFlags,
		"risk_score":       a.RiskScore,
		"threat_level":     a.ThreatLevel,
		"security_flags":   a.SecurityFlags,
		"requires_review":  a.RequiresReview,
		"reviewed_at":      a.ReviewedAt,
		"reviewed_by":      a.ReviewedBy,
		"created_at":       a.CreatedAt,
		"updated_at":       a.UpdatedAt,
	}
}

// ToSummaryMap converts the audit log to a summary map (minimal information)
func (a *AuditLog) ToSummaryMap() map[string]interface{} {
	return map[string]interface{}{
		"id":            a.ID,
		"action":        a.Action,
		"result":        a.Result,
		"severity":      a.Severity,
		"category":      a.Category,
		"user_id":       a.UserID,
		"actor_id":      a.ActorID,
		"actor_name":    a.ActorName,
		"resource_type": a.ResourceType,
		"resource_id":   a.ResourceID,
		"timestamp":     a.Timestamp,
		"risk_score":    a.RiskScore,
		"created_at":    a.CreatedAt,
	}
}

// Validation methods

// Validate validates the audit log entity
func (a *AuditLog) Validate() error {
	if a.Action == "" {
		return fmt.Errorf("audit action is required")
	}
	if a.Result == "" {
		return fmt.Errorf("audit result is required")
	}
	if a.Category == "" {
		return fmt.Errorf("audit category is required")
	}
	if len(a.Description) > 2000 {
		return fmt.Errorf("audit description must not exceed 2000 characters")
	}
	if len(a.Message) > 1000 {
		return fmt.Errorf("audit message must not exceed 1000 characters")
	}
	if len(a.ActorType) > 50 {
		return fmt.Errorf("actor type must not exceed 50 characters")
	}
	if len(a.ActorName) > 200 {
		return fmt.Errorf("actor name must not exceed 200 characters")
	}
	if len(a.ResourceType) > 100 {
		return fmt.Errorf("resource type must not exceed 100 characters")
	}
	if len(a.ResourceName) > 200 {
		return fmt.Errorf("resource name must not exceed 200 characters")
	}
	if len(a.ResourcePath) > 500 {
		return fmt.Errorf("resource path must not exceed 500 characters")
	}
	if len(a.ErrorCode) > 100 {
		return fmt.Errorf("error code must not exceed 100 characters")
	}
	if len(a.ErrorMessage) > 2000 {
		return fmt.Errorf("error message must not exceed 2000 characters")
	}
	if len(a.ThreatLevel) > 20 {
		return fmt.Errorf("threat level must not exceed 20 characters")
	}
	if a.Timestamp.IsZero() {
		return fmt.Errorf("audit timestamp is required")
	}

	return nil
}

// Helper functions for creating audit logs

// NewAuditLog creates a new audit log entry
func NewAuditLog(action AuditAction, result AuditResult, userID *uuid.UUID, description string) *AuditLog {
	return &AuditLog{
		BaseEntity: &BaseEntity{
			ID:        uuid.New(),
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		},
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

// Interfaces for contract adherence

// AuditLogInterface defines the contract for audit log entities
type AuditLogInterface interface {
	// Status and validation methods
	IsExpired() bool
	IsHighRisk() bool
	IsCritical() bool
	IsSecurityEvent() bool
	IsFailure() bool
	CanBeArchived() bool
	CanBeAnonymized() bool

	// Archive and anonymization methods
	Archive() error
	Anonymize() error

	// Review methods
	MarkReviewed(reviewerID uuid.UUID) error
	ClearReview()

	// Context and metadata methods
	SetContext(ctx AuditContext)
	AddContextTag(tag string)
	RemoveContextTag(tag string)
	SetContextLabel(key, value string)
	GetContextLabel(key string) (string, bool)
	SetContextCustomField(key string, value interface{})
	GetContextCustomField(key string) (interface{}, bool)
	SetMetadata(key string, value interface{})
	GetMetadata(key string) (interface{}, bool)

	// Changes tracking methods
	SetChanges(before, after map[string]interface{})
	GetChangedFields() []string
	HasChanges() bool

	// Compliance and security methods
	AddComplianceFlag(flag string)
	RemoveComplianceFlag(flag string)
	HasComplianceFlag(flag string) bool
	AddSecurityFlag(flag string)
	RemoveSecurityFlag(flag string)
	HasSecurityFlag(flag string) bool

	// Utility methods
	ToMap() map[string]interface{}
	ToSummaryMap() map[string]interface{}
	Validate() error
}

// Ensure interface is implemented
var _ AuditLogInterface = (*AuditLog)(nil)
