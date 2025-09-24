package errors

import (
	"fmt"
	"time"

	"github.com/google/uuid"
)

// ErrorSeverity defines the severity level of domain errors
type ErrorSeverity string

const (
	// SeverityLow indicates minor issues that don't affect core functionality
	SeverityLow ErrorSeverity = "low"
	// SeverityMedium indicates issues that may affect some functionality
	SeverityMedium ErrorSeverity = "medium"
	// SeverityHigh indicates critical issues that affect core functionality
	SeverityHigh ErrorSeverity = "high"
	// SeverityCritical indicates system-threatening issues
	SeverityCritical ErrorSeverity = "critical"
)

// ErrorCategory defines the category of domain errors
type ErrorCategory string

const (
	// CategoryValidation for validation-related errors
	CategoryValidation ErrorCategory = "validation"
	// CategoryBusiness for business logic errors
	CategoryBusiness ErrorCategory = "business"
	// CategorySecurity for security-related errors
	CategorySecurity ErrorCategory = "security"
	// CategoryInfrastructure for infrastructure-related errors
	CategoryInfrastructure ErrorCategory = "infrastructure"
	// CategoryExternal for external service errors
	CategoryExternal ErrorCategory = "external"
	// CategorySystem for system-level errors
	CategorySystem ErrorCategory = "system"
)

// DomainError represents a domain-specific error with rich context
type DomainError struct {
	// ID uniquely identifies this error instance
	ID uuid.UUID `json:"id"`

	// Code is a machine-readable error identifier
	Code string `json:"code"`

	// Message is a human-readable error description
	Message string `json:"message"`

	// Details provides additional context about the error
	Details map[string]interface{} `json:"details,omitempty"`

	// Category classifies the type of error
	Category ErrorCategory `json:"category"`

	// Severity indicates the impact level of the error
	Severity ErrorSeverity `json:"severity"`

	// Timestamp records when the error occurred
	Timestamp time.Time `json:"timestamp"`

	// Source identifies where the error originated
	Source string `json:"source,omitempty"`

	// UserID identifies the user associated with the error (if applicable)
	UserID *uuid.UUID `json:"user_id,omitempty"`

	// RequestID links the error to a specific request
	RequestID *string `json:"request_id,omitempty"`

	// Cause holds the underlying error that caused this domain error
	Cause error `json:"-"`

	// Stack provides stack trace information for debugging
	Stack string `json:"stack,omitempty"`

	// Retryable indicates if the operation can be retried
	Retryable bool `json:"retryable"`

	// RetryAfter suggests when to retry (if retryable)
	RetryAfter *time.Duration `json:"retry_after,omitempty"`
}

// Error implements the error interface
func (e *DomainError) Error() string {
	if e.Source != "" {
		return fmt.Sprintf("[%s] %s: %s (code: %s)", e.Source, e.Category, e.Message, e.Code)
	}
	return fmt.Sprintf("%s: %s (code: %s)", e.Category, e.Message, e.Code)
}

// Unwrap returns the underlying cause error
func (e *DomainError) Unwrap() error {
	return e.Cause
}

// Is checks if the error matches the target error
func (e *DomainError) Is(target error) bool {
	if targetDomainError, ok := target.(*DomainError); ok {
		return e.Code == targetDomainError.Code
	}
	return false
}

// WithDetail adds a detail to the error
func (e *DomainError) WithDetail(key string, value interface{}) *DomainError {
	if e.Details == nil {
		e.Details = make(map[string]interface{})
	}
	e.Details[key] = value
	return e
}

// WithSource sets the source of the error
func (e *DomainError) WithSource(source string) *DomainError {
	e.Source = source
	return e
}

// WithUserID associates a user with the error
func (e *DomainError) WithUserID(userID uuid.UUID) *DomainError {
	e.UserID = &userID
	return e
}

// WithRequestID associates a request with the error
func (e *DomainError) WithRequestID(requestID string) *DomainError {
	e.RequestID = &requestID
	return e
}

// WithCause sets the underlying cause error
func (e *DomainError) WithCause(cause error) *DomainError {
	e.Cause = cause
	return e
}

// WithStack adds stack trace information
func (e *DomainError) WithStack(stack string) *DomainError {
	e.Stack = stack
	return e
}

// WithRetry marks the error as retryable with optional retry delay
func (e *DomainError) WithRetry(retryAfter *time.Duration) *DomainError {
	e.Retryable = true
	e.RetryAfter = retryAfter
	return e
}

// GetID returns the error's unique identifier
func (e *DomainError) GetID() uuid.UUID {
	return e.ID
}

// GetCode returns the error code
func (e *DomainError) GetCode() string {
	return e.Code
}

// GetMessage returns the error message
func (e *DomainError) GetMessage() string {
	return e.Message
}

// GetCategory returns the error category
func (e *DomainError) GetCategory() ErrorCategory {
	return e.Category
}

// GetSeverity returns the error severity
func (e *DomainError) GetSeverity() ErrorSeverity {
	return e.Severity
}

// GetDetails returns the error details
func (e *DomainError) GetDetails() map[string]interface{} {
	return e.Details
}

// IsRetryable checks if the error allows retry
func (e *DomainError) IsRetryable() bool {
	return e.Retryable
}

// GetRetryAfter returns the suggested retry delay
func (e *DomainError) GetRetryAfter() *time.Duration {
	return e.RetryAfter
}

// NewDomainError creates a new domain error with required fields
func NewDomainError(code, message string, category ErrorCategory, severity ErrorSeverity) *DomainError {
	return &DomainError{
		ID:        uuid.New(),
		Code:      code,
		Message:   message,
		Category:  category,
		Severity:  severity,
		Timestamp: time.Now().UTC(),
		Details:   make(map[string]interface{}),
		Retryable: false,
	}
}

// NewValidationError creates a validation-specific domain error
func NewValidationError(code, message string) *DomainError {
	return NewDomainError(code, message, CategoryValidation, SeverityMedium)
}

// NewBusinessError creates a business logic-specific domain error
func NewBusinessError(code, message string) *DomainError {
	return NewDomainError(code, message, CategoryBusiness, SeverityHigh)
}

// NewSecurityError creates a security-specific domain error
func NewSecurityError(code, message string) *DomainError {
	return NewDomainError(code, message, CategorySecurity, SeverityCritical)
}

// NewInfrastructureError creates an infrastructure-specific domain error
func NewInfrastructureError(code, message string) *DomainError {
	return NewDomainError(code, message, CategoryInfrastructure, SeverityHigh)
}

// NewExternalError creates an external service-specific domain error
func NewExternalError(code, message string) *DomainError {
	return NewDomainError(code, message, CategoryExternal, SeverityMedium).WithRetry(nil)
}

// NewSystemError creates a system-level domain error
func NewSystemError(code, message string) *DomainError {
	return NewDomainError(code, message, CategorySystem, SeverityCritical)
}

// ErrorCollection represents a collection of domain errors
type ErrorCollection struct {
	Errors []*DomainError `json:"errors"`
}

// NewErrorCollection creates a new error collection
func NewErrorCollection() *ErrorCollection {
	return &ErrorCollection{
		Errors: make([]*DomainError, 0),
	}
}

// Add adds an error to the collection
func (ec *ErrorCollection) Add(err *DomainError) {
	ec.Errors = append(ec.Errors, err)
}

// AddError adds a regular error as a domain error to the collection
func (ec *ErrorCollection) AddError(err error, code string, category ErrorCategory, severity ErrorSeverity) {
	domainErr := NewDomainError(code, err.Error(), category, severity).WithCause(err)
	ec.Add(domainErr)
}

// HasErrors checks if the collection contains any errors
func (ec *ErrorCollection) HasErrors() bool {
	return len(ec.Errors) > 0
}

// Count returns the number of errors in the collection
func (ec *ErrorCollection) Count() int {
	return len(ec.Errors)
}

// GetErrors returns all errors in the collection
func (ec *ErrorCollection) GetErrors() []*DomainError {
	return ec.Errors
}

// GetErrorsByCategory returns errors filtered by category
func (ec *ErrorCollection) GetErrorsByCategory(category ErrorCategory) []*DomainError {
	var filtered []*DomainError
	for _, err := range ec.Errors {
		if err.Category == category {
			filtered = append(filtered, err)
		}
	}
	return filtered
}

// GetErrorsBySeverity returns errors filtered by severity
func (ec *ErrorCollection) GetErrorsBySeverity(severity ErrorSeverity) []*DomainError {
	var filtered []*DomainError
	for _, err := range ec.Errors {
		if err.Severity == severity {
			filtered = append(filtered, err)
		}
	}
	return filtered
}

// GetHighestSeverity returns the highest severity level in the collection
func (ec *ErrorCollection) GetHighestSeverity() ErrorSeverity {
	if len(ec.Errors) == 0 {
		return SeverityLow
	}

	highest := SeverityLow
	for _, err := range ec.Errors {
		if err.Severity == SeverityCritical {
			return SeverityCritical
		}
		if err.Severity == SeverityHigh && highest != SeverityCritical {
			highest = SeverityHigh
		}
		if err.Severity == SeverityMedium && highest == SeverityLow {
			highest = SeverityMedium
		}
	}
	return highest
}

// Error implements the error interface for ErrorCollection
func (ec *ErrorCollection) Error() string {
	if len(ec.Errors) == 0 {
		return "no errors"
	}
	if len(ec.Errors) == 1 {
		return ec.Errors[0].Error()
	}
	return fmt.Sprintf("multiple errors (%d total): %s", len(ec.Errors), ec.Errors[0].Error())
}

// Clear removes all errors from the collection
func (ec *ErrorCollection) Clear() {
	ec.Errors = make([]*DomainError, 0)
}

// Merge combines another error collection into this one
func (ec *ErrorCollection) Merge(other *ErrorCollection) {
	ec.Errors = append(ec.Errors, other.Errors...)
}

// DomainErrorInterface defines the contract for domain errors
type DomainErrorInterface interface {
	error
	GetID() uuid.UUID
	GetCode() string
	GetMessage() string
	GetCategory() ErrorCategory
	GetSeverity() ErrorSeverity
	GetDetails() map[string]interface{}
	IsRetryable() bool
	GetRetryAfter() *time.Duration
	WithDetail(key string, value interface{}) *DomainError
	WithSource(source string) *DomainError
	WithUserID(userID uuid.UUID) *DomainError
	WithRequestID(requestID string) *DomainError
	WithCause(cause error) *DomainError
	WithStack(stack string) *DomainError
	WithRetry(retryAfter *time.Duration) *DomainError
}

// Ensure DomainError implements DomainErrorInterface
var _ DomainErrorInterface = (*DomainError)(nil)

// ErrorCollectionInterface defines the contract for error collections
type ErrorCollectionInterface interface {
	error
	Add(err *DomainError)
	AddError(err error, code string, category ErrorCategory, severity ErrorSeverity)
	HasErrors() bool
	Count() int
	GetErrors() []*DomainError
	GetErrorsByCategory(category ErrorCategory) []*DomainError
	GetErrorsBySeverity(severity ErrorSeverity) []*DomainError
	GetHighestSeverity() ErrorSeverity
	Clear()
	Merge(other *ErrorCollection)
}

// Ensure ErrorCollection implements ErrorCollectionInterface
var _ ErrorCollectionInterface = (*ErrorCollection)(nil)
