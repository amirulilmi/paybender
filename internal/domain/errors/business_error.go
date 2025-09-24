package errors

import (
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
)

// BusinessErrorType represents different types of business errors
type BusinessErrorType string

const (
	BusinessTypeRuleViolation     BusinessErrorType = "rule_violation"
	BusinessTypeInsufficientFunds BusinessErrorType = "insufficient_funds"
	BusinessTypeQuotaExceeded     BusinessErrorType = "quota_exceeded"
	BusinessTypeStateConflict     BusinessErrorType = "state_conflict"
	BusinessTypeWorkflowError     BusinessErrorType = "workflow_error"
	BusinessTypePermissionDenied  BusinessErrorType = "permission_denied"
	BusinessTypeResourceLocked    BusinessErrorType = "resource_locked"
	BusinessTypeDeadlineExpired   BusinessErrorType = "deadline_expired"
	BusinessTypeConstraintFailed  BusinessErrorType = "constraint_failed"
	BusinessTypeOperationFailed   BusinessErrorType = "operation_failed"
)

// BusinessRuleSeverity represents the severity of business rule violations
type BusinessRuleSeverity string

const (
	RuleSeverityWarning  BusinessRuleSeverity = "warning"
	RuleSeverityBlocking BusinessRuleSeverity = "blocking"
	RuleSeverityCritical BusinessRuleSeverity = "critical"
)

// BusinessRule represents a business rule that was violated
type BusinessRule struct {
	ID          string                 `json:"id"`
	Name        string                 `json:"name"`
	Description string                 `json:"description"`
	Type        BusinessErrorType      `json:"type"`
	Severity    BusinessRuleSeverity   `json:"severity"`
	Code        string                 `json:"code"`
	Message     string                 `json:"message"`
	Context     map[string]interface{} `json:"context,omitempty"`
	Remediation string                 `json:"remediation,omitempty"`
}

// BusinessContext represents the context in which a business error occurred
type BusinessContext struct {
	Entity    string                 `json:"entity,omitempty"`
	EntityID  string                 `json:"entity_id,omitempty"`
	Operation string                 `json:"operation,omitempty"`
	Workflow  string                 `json:"workflow,omitempty"`
	Step      string                 `json:"step,omitempty"`
	UserID    *uuid.UUID             `json:"user_id,omitempty"`
	SessionID string                 `json:"session_id,omitempty"`
	TenantID  string                 `json:"tenant_id,omitempty"`
	Metadata  map[string]interface{} `json:"metadata,omitempty"`
}

// BusinessError represents a comprehensive business logic error
type BusinessError struct {
	*DomainError
	Type            BusinessErrorType `json:"type"`
	BusinessRules   []BusinessRule    `json:"business_rules,omitempty"`
	Context         *BusinessContext  `json:"context,omitempty"`
	Recoverable     bool              `json:"recoverable"`
	RecoveryActions []string          `json:"recovery_actions,omitempty"`
	ImpactLevel     string            `json:"impact_level,omitempty"`
	AffectedUsers   []string          `json:"affected_users,omitempty"`
}

// Error implements the error interface
func (be *BusinessError) Error() string {
	if be.DomainError != nil && be.DomainError.Message != "" {
		return be.DomainError.Message
	}

	if len(be.BusinessRules) == 0 {
		return "business rule violation"
	}

	if len(be.BusinessRules) == 1 {
		return be.BusinessRules[0].Message
	}

	messages := make([]string, len(be.BusinessRules))
	for i, rule := range be.BusinessRules {
		messages[i] = rule.Message
	}
	return fmt.Sprintf("business rule violations: %s", strings.Join(messages, "; "))
}

// AddBusinessRule adds a business rule violation to the error
func (be *BusinessError) AddBusinessRule(rule BusinessRule) {
	be.BusinessRules = append(be.BusinessRules, rule)
}

// HasBusinessRules checks if there are any business rule violations
func (be *BusinessError) HasBusinessRules() bool {
	return len(be.BusinessRules) > 0
}

// GetBusinessRulesByType returns business rules filtered by type
func (be *BusinessError) GetBusinessRulesByType(ruleType BusinessErrorType) []BusinessRule {
	var filtered []BusinessRule
	for _, rule := range be.BusinessRules {
		if rule.Type == ruleType {
			filtered = append(filtered, rule)
		}
	}
	return filtered
}

// GetBusinessRulesBySeverity returns business rules filtered by severity
func (be *BusinessError) GetBusinessRulesBySeverity(severity BusinessRuleSeverity) []BusinessRule {
	var filtered []BusinessRule
	for _, rule := range be.BusinessRules {
		if rule.Severity == severity {
			filtered = append(filtered, rule)
		}
	}
	return filtered
}

// GetHighestRuleSeverity returns the highest severity among all business rules
func (be *BusinessError) GetHighestRuleSeverity() BusinessRuleSeverity {
	if len(be.BusinessRules) == 0 {
		return RuleSeverityWarning
	}

	highest := RuleSeverityWarning
	for _, rule := range be.BusinessRules {
		switch rule.Severity {
		case RuleSeverityCritical:
			return RuleSeverityCritical
		case RuleSeverityBlocking:
			highest = RuleSeverityBlocking
		}
	}
	return highest
}

// IsRecoverable checks if the business error is recoverable
func (be *BusinessError) IsRecoverable() bool {
	return be.Recoverable
}

// GetRecoveryActions returns the available recovery actions
func (be *BusinessError) GetRecoveryActions() []string {
	return be.RecoveryActions
}

// AddRecoveryAction adds a recovery action to the error
func (be *BusinessError) AddRecoveryAction(action string) {
	be.RecoveryActions = append(be.RecoveryActions, action)
}

// SetContext sets the business context for the error
func (be *BusinessError) SetContext(context *BusinessContext) {
	be.Context = context
}

// WithContext adds business context to the error
func (be *BusinessError) WithContext(context *BusinessContext) *BusinessError {
	be.Context = context
	return be
}

// WithRecoveryAction adds a recovery action and returns the error for chaining
func (be *BusinessError) WithRecoveryAction(action string) *BusinessError {
	be.AddRecoveryAction(action)
	return be
}

// WithImpactLevel sets the impact level and returns the error for chaining
func (be *BusinessError) WithImpactLevel(level string) *BusinessError {
	be.ImpactLevel = level
	return be
}

// WithAffectedUser adds an affected user and returns the error for chaining
func (be *BusinessError) WithAffectedUser(userID string) *BusinessError {
	be.AffectedUsers = append(be.AffectedUsers, userID)
	return be
}

// ToMap converts the business error to a map for JSON serialization
func (be *BusinessError) ToMap() map[string]interface{} {
	result := map[string]interface{}{
		"type":        "business_error",
		"error_type":  be.Type,
		"message":     be.Error(),
		"recoverable": be.Recoverable,
	}

	if be.DomainError != nil {
		result["id"] = be.DomainError.ID
		result["code"] = be.DomainError.Code
		result["timestamp"] = be.DomainError.Timestamp
		result["source"] = be.DomainError.Source
		result["user_id"] = be.DomainError.UserID
		result["request_id"] = be.DomainError.RequestID
	}

	if len(be.BusinessRules) > 0 {
		result["business_rules"] = be.BusinessRules
		result["highest_severity"] = be.GetHighestRuleSeverity()
	}

	if be.Context != nil {
		result["context"] = be.Context
	}

	if len(be.RecoveryActions) > 0 {
		result["recovery_actions"] = be.RecoveryActions
	}

	if be.ImpactLevel != "" {
		result["impact_level"] = be.ImpactLevel
	}

	if len(be.AffectedUsers) > 0 {
		result["affected_users"] = be.AffectedUsers
	}

	return result
}

// Constructor functions

// NewBusinessErrorWithMessage creates a new business error
func NewBusinessErrorWithMessage(errorType BusinessErrorType, message string) *BusinessError {
	domainErr := &DomainError{
		ID:        uuid.New(),
		Code:      "BUSINESS_ERROR",
		Message:   message,
		Category:  CategoryBusiness,
		Severity:  SeverityHigh,
		Timestamp: time.Now(),
		Retryable: false,
	}

	return &BusinessError{
		DomainError:     domainErr,
		Type:            errorType,
		BusinessRules:   make([]BusinessRule, 0),
		Recoverable:     false,
		RecoveryActions: make([]string, 0),
		AffectedUsers:   make([]string, 0),
	}
}

// NewBusinessErrorWithRules creates a business error with business rules
func NewBusinessErrorWithRules(errorType BusinessErrorType, message string, rules []BusinessRule) *BusinessError {
	be := NewBusinessErrorWithMessage(errorType, message)
	be.BusinessRules = rules
	return be
}

// NewRecoverableBusinessError creates a recoverable business error
func NewRecoverableBusinessError(errorType BusinessErrorType, message string, recoveryActions []string) *BusinessError {
	be := NewBusinessErrorWithMessage(errorType, message)
	be.Recoverable = true
	be.RecoveryActions = recoveryActions
	return be
}

// Helper functions for creating specific business errors

// NewInsufficientFundsError creates an insufficient funds business error
func NewInsufficientFundsError(required, available interface{}, currency string) *BusinessError {
	message := fmt.Sprintf("insufficient funds: required %v %s, available %v %s", required, currency, available, currency)
	be := NewBusinessErrorWithMessage(BusinessTypeInsufficientFunds, message)

	rule := BusinessRule{
		ID:          "insufficient_funds",
		Name:        "Sufficient Funds Check",
		Description: "Account must have sufficient funds for the transaction",
		Type:        BusinessTypeInsufficientFunds,
		Severity:    RuleSeverityBlocking,
		Code:        "INSUFFICIENT_FUNDS",
		Message:     message,
		Context: map[string]interface{}{
			"required":  required,
			"available": available,
			"currency":  currency,
		},
		Remediation: "Add funds to account or reduce transaction amount",
	}

	be.AddBusinessRule(rule)
	be.Recoverable = true
	be.AddRecoveryAction("Add funds to account")
	be.AddRecoveryAction("Reduce transaction amount")

	return be
}

// NewQuotaExceededError creates a quota exceeded business error
func NewQuotaExceededError(quotaType string, limit, current interface{}) *BusinessError {
	message := fmt.Sprintf("%s quota exceeded: limit %v, current %v", quotaType, limit, current)
	be := NewBusinessErrorWithMessage(BusinessTypeQuotaExceeded, message)

	rule := BusinessRule{
		ID:          "quota_exceeded",
		Name:        "Quota Limit Check",
		Description: fmt.Sprintf("Usage must not exceed %s quota limit", quotaType),
		Type:        BusinessTypeQuotaExceeded,
		Severity:    RuleSeverityBlocking,
		Code:        "QUOTA_EXCEEDED",
		Message:     message,
		Context: map[string]interface{}{
			"quota_type": quotaType,
			"limit":      limit,
			"current":    current,
		},
		Remediation: "Upgrade quota limit or reduce usage",
	}

	be.AddBusinessRule(rule)
	be.Recoverable = true
	be.AddRecoveryAction("Upgrade quota limit")
	be.AddRecoveryAction("Reduce current usage")

	return be
}

// NewStateConflictError creates a state conflict business error
func NewStateConflictError(entity, entityID, expectedState, actualState string) *BusinessError {
	message := fmt.Sprintf("%s %s state conflict: expected %s, actual %s", entity, entityID, expectedState, actualState)
	be := NewBusinessErrorWithMessage(BusinessTypeStateConflict, message)

	rule := BusinessRule{
		ID:          "state_conflict",
		Name:        "Entity State Check",
		Description: "Entity must be in the correct state for the operation",
		Type:        BusinessTypeStateConflict,
		Severity:    RuleSeverityBlocking,
		Code:        "STATE_CONFLICT",
		Message:     message,
		Context: map[string]interface{}{
			"entity":         entity,
			"entity_id":      entityID,
			"expected_state": expectedState,
			"actual_state":   actualState,
		},
		Remediation: "Change entity state or use appropriate operation for current state",
	}

	be.AddBusinessRule(rule)
	be.Recoverable = true
	be.AddRecoveryAction("Change entity state")
	be.AddRecoveryAction("Use operation appropriate for current state")

	return be
}

// NewWorkflowError creates a workflow business error
func NewWorkflowError(workflow, step, reason string) *BusinessError {
	message := fmt.Sprintf("workflow %s failed at step %s: %s", workflow, step, reason)
	be := NewBusinessErrorWithMessage(BusinessTypeWorkflowError, message)

	rule := BusinessRule{
		ID:          "workflow_error",
		Name:        "Workflow Execution Check",
		Description: "Workflow steps must execute successfully",
		Type:        BusinessTypeWorkflowError,
		Severity:    RuleSeverityBlocking,
		Code:        "WORKFLOW_ERROR",
		Message:     message,
		Context: map[string]interface{}{
			"workflow": workflow,
			"step":     step,
			"reason":   reason,
		},
		Remediation: "Fix workflow step conditions and retry",
	}

	be.AddBusinessRule(rule)
	be.Recoverable = true
	be.AddRecoveryAction("Fix workflow step conditions")
	be.AddRecoveryAction("Retry workflow execution")

	return be
}

// NewPermissionDeniedError creates a permission denied business error
func NewPermissionDeniedError(userID, resource, action string) *BusinessError {
	message := fmt.Sprintf("permission denied: user %s cannot %s on %s", userID, action, resource)
	be := NewBusinessErrorWithMessage(BusinessTypePermissionDenied, message)

	rule := BusinessRule{
		ID:          "permission_denied",
		Name:        "Permission Check",
		Description: "User must have required permissions for the operation",
		Type:        BusinessTypePermissionDenied,
		Severity:    RuleSeverityBlocking,
		Code:        "PERMISSION_DENIED",
		Message:     message,
		Context: map[string]interface{}{
			"user_id":  userID,
			"resource": resource,
			"action":   action,
		},
		Remediation: "Grant required permissions to user",
	}

	be.AddBusinessRule(rule)
	be.Recoverable = true
	be.AddRecoveryAction("Grant required permissions")
	be.AddRecoveryAction("Contact administrator")

	return be
}

// NewResourceLockedError creates a resource locked business error
func NewResourceLockedError(resource, resourceID, lockedBy string, lockExpiry *time.Time) *BusinessError {
	message := fmt.Sprintf("resource %s %s is locked by %s", resource, resourceID, lockedBy)
	if lockExpiry != nil {
		message += fmt.Sprintf(" until %s", lockExpiry.Format(time.RFC3339))
	}

	be := NewBusinessErrorWithMessage(BusinessTypeResourceLocked, message)

	context := map[string]interface{}{
		"resource":    resource,
		"resource_id": resourceID,
		"locked_by":   lockedBy,
	}
	if lockExpiry != nil {
		context["lock_expiry"] = lockExpiry
	}

	rule := BusinessRule{
		ID:          "resource_locked",
		Name:        "Resource Lock Check",
		Description: "Resource must not be locked by another process",
		Type:        BusinessTypeResourceLocked,
		Severity:    RuleSeverityBlocking,
		Code:        "RESOURCE_LOCKED",
		Message:     message,
		Context:     context,
		Remediation: "Wait for lock to expire or contact lock owner",
	}

	be.AddBusinessRule(rule)
	be.Recoverable = true
	be.AddRecoveryAction("Wait for lock to expire")
	be.AddRecoveryAction("Contact lock owner")
	be.AddRecoveryAction("Force unlock if authorized")

	return be
}

// NewDeadlineExpiredError creates a deadline expired business error
func NewDeadlineExpiredError(operation string, deadline time.Time) *BusinessError {
	message := fmt.Sprintf("operation %s deadline expired at %s", operation, deadline.Format(time.RFC3339))
	be := NewBusinessErrorWithMessage(BusinessTypeDeadlineExpired, message)

	rule := BusinessRule{
		ID:          "deadline_expired",
		Name:        "Deadline Check",
		Description: "Operation must complete before deadline",
		Type:        BusinessTypeDeadlineExpired,
		Severity:    RuleSeverityBlocking,
		Code:        "DEADLINE_EXPIRED",
		Message:     message,
		Context: map[string]interface{}{
			"operation": operation,
			"deadline":  deadline,
		},
		Remediation: "Extend deadline or restart operation",
	}

	be.AddBusinessRule(rule)
	be.Recoverable = true
	be.AddRecoveryAction("Extend deadline")
	be.AddRecoveryAction("Restart operation")

	return be
}

// NewCustomBusinessError creates a custom business error with a specific rule
func NewCustomBusinessError(errorType BusinessErrorType, rule BusinessRule) *BusinessError {
	be := NewBusinessErrorWithMessage(errorType, rule.Message)
	be.AddBusinessRule(rule)
	return be
}

// Interfaces for contract adherence

// BusinessErrorInterface defines the contract for business errors
type BusinessErrorInterface interface {
	Error() string
	AddBusinessRule(rule BusinessRule)
	HasBusinessRules() bool
	GetBusinessRulesByType(ruleType BusinessErrorType) []BusinessRule
	GetBusinessRulesBySeverity(severity BusinessRuleSeverity) []BusinessRule
	GetHighestRuleSeverity() BusinessRuleSeverity
	IsRecoverable() bool
	GetRecoveryActions() []string
	AddRecoveryAction(action string)
	SetContext(context *BusinessContext)
	WithContext(context *BusinessContext) *BusinessError
	WithRecoveryAction(action string) *BusinessError
	WithImpactLevel(level string) *BusinessError
	WithAffectedUser(userID string) *BusinessError
	ToMap() map[string]interface{}
}

// BusinessContextInterface defines the contract for business context
type BusinessContextInterface interface {
	// Context methods can be added here if needed
}

// Ensure interfaces are implemented
var (
	_ BusinessErrorInterface = (*BusinessError)(nil)
	_ error                  = (*BusinessError)(nil)
)
