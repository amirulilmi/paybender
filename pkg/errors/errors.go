package errors

import (
	"encoding/json"
	"fmt"
	"runtime"
	"strings"
	"time"
)

// ErrorType represents the type of error
type ErrorType string

const (
	ErrorTypeUnknown        ErrorType = "unknown"
	ErrorTypeValidation     ErrorType = "validation"
	ErrorTypeAuthentication ErrorType = "authentication"
	ErrorTypeAuthorization  ErrorType = "authorization"
	ErrorTypeNotFound       ErrorType = "not_found"
	ErrorTypeConflict       ErrorType = "conflict"
	ErrorTypeInternal       ErrorType = "internal"
	ErrorTypeExternal       ErrorType = "external"
	ErrorTypeTimeout        ErrorType = "timeout"
	ErrorTypeRateLimit      ErrorType = "rate_limit"
	ErrorTypeBadRequest     ErrorType = "bad_request"
	ErrorTypeUnavailable    ErrorType = "unavailable"
	ErrorTypeNetwork        ErrorType = "network"
	ErrorTypeDatabase       ErrorType = "database"
	ErrorTypeFileSystem     ErrorType = "file_system"
	ErrorTypeBusiness       ErrorType = "business"
	ErrorTypePayment        ErrorType = "payment"
	ErrorTypeSecurity       ErrorType = "security"
)

// Severity represents the severity level of an error
type Severity string

const (
	SeverityLow      Severity = "low"
	SeverityMedium   Severity = "medium"
	SeverityHigh     Severity = "high"
	SeverityCritical Severity = "critical"
)

// StackFrame represents a single frame in the stack trace
type StackFrame struct {
	Function string `json:"function"`
	File     string `json:"file"`
	Line     int    `json:"line"`
}

// StackTrace represents a collection of stack frames
type StackTrace []StackFrame

// String returns a string representation of the stack trace
func (st StackTrace) String() string {
	var builder strings.Builder
	for i, frame := range st {
		if i > 0 {
			builder.WriteString("\n")
		}
		builder.WriteString(fmt.Sprintf("%s\n\t%s:%d", frame.Function, frame.File, frame.Line))
	}
	return builder.String()
}

// Error represents a structured error with context and stack trace
type Error struct {
	message    string                 `json:"message"`
	code       string                 `json:"code,omitempty"`
	errorType  ErrorType              `json:"type"`
	severity   Severity               `json:"severity"`
	cause      error                  `json:"-"`
	context    map[string]interface{} `json:"context,omitempty"`
	stackTrace StackTrace             `json:"stack_trace,omitempty"`
	timestamp  time.Time              `json:"timestamp"`
	operator   string                 `json:"operator,omitempty"`
	service    string                 `json:"service,omitempty"`
}

// Error implements the error interface
func (e *Error) Error() string {
	if e.code != "" {
		return fmt.Sprintf("[%s] %s: %s", e.code, e.errorType, e.message)
	}
	return fmt.Sprintf("%s: %s", e.errorType, e.message)
}

// Unwrap returns the underlying cause of the error
func (e *Error) Unwrap() error {
	return e.cause
}

// Message returns the error message
func (e *Error) Message() string {
	return e.message
}

// Code returns the error code
func (e *Error) Code() string {
	return e.code
}

// Type returns the error type
func (e *Error) Type() ErrorType {
	return e.errorType
}

// Severity returns the error severity
func (e *Error) Severity() Severity {
	return e.severity
}

// Cause returns the underlying cause
func (e *Error) Cause() error {
	return e.cause
}

// Context returns the error context
func (e *Error) Context() map[string]interface{} {
	return e.context
}

// StackTrace returns the stack trace
func (e *Error) StackTrace() StackTrace {
	return e.stackTrace
}

// Timestamp returns the error timestamp
func (e *Error) Timestamp() time.Time {
	return e.timestamp
}

// Operator returns the operator that caused the error
func (e *Error) Operator() string {
	return e.operator
}

// Service returns the service that generated the error
func (e *Error) Service() string {
	return e.service
}

// WithContext adds context to the error
func (e *Error) WithContext(key string, value interface{}) *Error {
	if e.context == nil {
		e.context = make(map[string]interface{})
	}
	e.context[key] = value
	return e
}

// WithContextMap adds multiple context values to the error
func (e *Error) WithContextMap(ctx map[string]interface{}) *Error {
	if e.context == nil {
		e.context = make(map[string]interface{})
	}
	for k, v := range ctx {
		e.context[k] = v
	}
	return e
}

// WithOperator sets the operator for the error
func (e *Error) WithOperator(operator string) *Error {
	e.operator = operator
	return e
}

// WithService sets the service for the error
func (e *Error) WithService(service string) *Error {
	e.service = service
	return e
}

// MarshalJSON implements json.Marshaler
func (e *Error) MarshalJSON() ([]byte, error) {
	type Alias Error
	return json.Marshal(&struct {
		*Alias
		Cause string `json:"cause,omitempty"`
	}{
		Alias: (*Alias)(e),
		Cause: func() string {
			if e.cause != nil {
				return e.cause.Error()
			}
			return ""
		}(),
	})
}

// captureStackTrace captures the current stack trace
func captureStackTrace(skip int) StackTrace {
	var frames []StackFrame
	for i := skip; ; i++ {
		pc, file, line, ok := runtime.Caller(i)
		if !ok {
			break
		}
		fn := runtime.FuncForPC(pc)
		if fn == nil {
			continue
		}
		frames = append(frames, StackFrame{
			Function: fn.Name(),
			File:     file,
			Line:     line,
		})
	}
	return frames
}

// ErrorBuilder provides a fluent interface for building errors
type ErrorBuilder struct {
	error *Error
}

// NewErrorBuilder creates a new error builder
func NewErrorBuilder() *ErrorBuilder {
	return &ErrorBuilder{
		error: &Error{
			timestamp:  time.Now(),
			stackTrace: captureStackTrace(2),
			severity:   SeverityMedium,
		},
	}
}

// Message sets the error message
func (eb *ErrorBuilder) Message(message string) *ErrorBuilder {
	eb.error.message = message
	return eb
}

// Messagef sets the error message with formatting
func (eb *ErrorBuilder) Messagef(format string, args ...interface{}) *ErrorBuilder {
	eb.error.message = fmt.Sprintf(format, args...)
	return eb
}

// Code sets the error code
func (eb *ErrorBuilder) Code(code string) *ErrorBuilder {
	eb.error.code = code
	return eb
}

// Type sets the error type
func (eb *ErrorBuilder) Type(errorType ErrorType) *ErrorBuilder {
	eb.error.errorType = errorType
	return eb
}

// Severity sets the error severity
func (eb *ErrorBuilder) Severity(severity Severity) *ErrorBuilder {
	eb.error.severity = severity
	return eb
}

// Cause sets the underlying cause
func (eb *ErrorBuilder) Cause(cause error) *ErrorBuilder {
	eb.error.cause = cause
	return eb
}

// Context adds context to the error
func (eb *ErrorBuilder) Context(key string, value interface{}) *ErrorBuilder {
	if eb.error.context == nil {
		eb.error.context = make(map[string]interface{})
	}
	eb.error.context[key] = value
	return eb
}

// ContextMap adds multiple context values
func (eb *ErrorBuilder) ContextMap(ctx map[string]interface{}) *ErrorBuilder {
	if eb.error.context == nil {
		eb.error.context = make(map[string]interface{})
	}
	for k, v := range ctx {
		eb.error.context[k] = v
	}
	return eb
}

// Operator sets the operator
func (eb *ErrorBuilder) Operator(operator string) *ErrorBuilder {
	eb.error.operator = operator
	return eb
}

// Service sets the service
func (eb *ErrorBuilder) Service(service string) *ErrorBuilder {
	eb.error.service = service
	return eb
}

// Build returns the constructed error
func (eb *ErrorBuilder) Build() *Error {
	return eb.error
}

// Convenience functions for creating common error types

// New creates a new error with the given message
func New(message string) *Error {
	return NewErrorBuilder().Message(message).Type(ErrorTypeInternal).Build()
}

// Newf creates a new error with formatted message
func Newf(format string, args ...interface{}) *Error {
	return NewErrorBuilder().Messagef(format, args...).Type(ErrorTypeInternal).Build()
}

// Wrap wraps an existing error with additional context
func Wrap(err error, message string) *Error {
	if err == nil {
		return nil
	}
	return NewErrorBuilder().Message(message).Cause(err).Type(ErrorTypeInternal).Build()
}

// Wrapf wraps an existing error with formatted message
func Wrapf(err error, format string, args ...interface{}) *Error {
	if err == nil {
		return nil
	}
	return NewErrorBuilder().Messagef(format, args...).Cause(err).Type(ErrorTypeInternal).Build()
}

// NewValidationError creates a validation error
func NewValidationError(message string) *Error {
	return NewErrorBuilder().Message(message).Type(ErrorTypeValidation).Severity(SeverityLow).Build()
}

// NewValidationErrorf creates a validation error with formatting
func NewValidationErrorf(format string, args ...interface{}) *Error {
	return NewErrorBuilder().Messagef(format, args...).Type(ErrorTypeValidation).Severity(SeverityLow).Build()
}

// NewAuthenticationError creates an authentication error
func NewAuthenticationError(message string) *Error {
	return NewErrorBuilder().Message(message).Type(ErrorTypeAuthentication).Severity(SeverityMedium).Build()
}

// NewAuthorizationError creates an authorization error
func NewAuthorizationError(message string) *Error {
	return NewErrorBuilder().Message(message).Type(ErrorTypeAuthorization).Severity(SeverityMedium).Build()
}

// NewNotFoundError creates a not found error
func NewNotFoundError(resource string) *Error {
	return NewErrorBuilder().Messagef("%s not found", resource).Type(ErrorTypeNotFound).Severity(SeverityLow).Build()
}

// NewConflictError creates a conflict error
func NewConflictError(message string) *Error {
	return NewErrorBuilder().Message(message).Type(ErrorTypeConflict).Severity(SeverityMedium).Build()
}

// NewInternalError creates an internal error
func NewInternalError(message string) *Error {
	return NewErrorBuilder().Message(message).Type(ErrorTypeInternal).Severity(SeverityHigh).Build()
}

// NewExternalError creates an external error
func NewExternalError(service, message string) *Error {
	return NewErrorBuilder().Message(message).Type(ErrorTypeExternal).Severity(SeverityMedium).Context("external_service", service).Build()
}

// NewTimeoutError creates a timeout error
func NewTimeoutError(operation string, timeout time.Duration) *Error {
	return NewErrorBuilder().
		Messagef("operation '%s' timed out after %v", operation, timeout).
		Type(ErrorTypeTimeout).
		Severity(SeverityMedium).
		Context("operation", operation).
		Context("timeout", timeout.String()).
		Build()
}

// NewRateLimitError creates a rate limit error
func NewRateLimitError(limit int, window time.Duration) *Error {
	return NewErrorBuilder().
		Messagef("rate limit exceeded: %d requests per %v", limit, window).
		Type(ErrorTypeRateLimit).
		Severity(SeverityLow).
		Context("limit", limit).
		Context("window", window.String()).
		Build()
}

// NewBadRequestError creates a bad request error
func NewBadRequestError(message string) *Error {
	return NewErrorBuilder().Message(message).Type(ErrorTypeBadRequest).Severity(SeverityLow).Build()
}

// NewUnavailableError creates an unavailable error
func NewUnavailableError(service string) *Error {
	return NewErrorBuilder().
		Messagef("service '%s' is currently unavailable", service).
		Type(ErrorTypeUnavailable).
		Severity(SeverityHigh).
		Context("service", service).
		Build()
}

// Error checking utilities

// Is checks if the error is of a specific type
func Is(err error, target error) bool {
	if err == nil || target == nil {
		return err == target
	}
	
	// Check if it's our custom error type
	if customErr, ok := err.(*Error); ok {
		if targetCustom, ok := target.(*Error); ok {
			return customErr.errorType == targetCustom.errorType && customErr.code == targetCustom.code
		}
	}
	
	// Fallback to standard error comparison
	return err.Error() == target.Error()
}

// As finds the first error in err's chain that matches target
func As(err error, target interface{}) bool {
	if err == nil {
		return false
	}
	
	for {
		if customErr, ok := err.(*Error); ok {
			if targetPtr, ok := target.(**Error); ok {
				*targetPtr = customErr
				return true
			}
			err = customErr.cause
		} else {
			break
		}
		if err == nil {
			break
		}
	}
	return false
}

// HasType checks if the error or any error in its chain has the specified type
func HasType(err error, errorType ErrorType) bool {
	for err != nil {
		if customErr, ok := err.(*Error); ok {
			if customErr.errorType == errorType {
				return true
			}
			err = customErr.cause
		} else {
			break
		}
	}
	return false
}

// HasCode checks if the error or any error in its chain has the specified code
func HasCode(err error, code string) bool {
	for err != nil {
		if customErr, ok := err.(*Error); ok {
			if customErr.code == code {
				return true
			}
			err = customErr.cause
		} else {
			break
		}
	}
	return false
}

// GetRootCause returns the root cause of an error chain
func GetRootCause(err error) error {
	for err != nil {
		if customErr, ok := err.(*Error); ok {
			if customErr.cause == nil {
				return err
			}
			err = customErr.cause
		} else {
			return err
		}
	}
	return err
}

// GetAllErrors returns all errors in the error chain
func GetAllErrors(err error) []error {
	var errors []error
	for err != nil {
		errors = append(errors, err)
		if customErr, ok := err.(*Error); ok {
			err = customErr.cause
		} else {
			break
		}
	}
	return errors
}

// ErrorChain represents a chain of errors
type ErrorChain struct {
	errors []error
}

// NewErrorChain creates a new error chain
func NewErrorChain(err error) *ErrorChain {
	return &ErrorChain{
		errors: GetAllErrors(err),
	}
}

// Errors returns all errors in the chain
func (ec *ErrorChain) Errors() []error {
	return ec.errors
}

// Root returns the root error
func (ec *ErrorChain) Root() error {
	if len(ec.errors) == 0 {
		return nil
	}
	return ec.errors[len(ec.errors)-1]
}

// Top returns the top-level error
func (ec *ErrorChain) Top() error {
	if len(ec.errors) == 0 {
		return nil
	}
	return ec.errors[0]
}

// String returns a string representation of the error chain
func (ec *ErrorChain) String() string {
	var builder strings.Builder
	for i, err := range ec.errors {
		if i > 0 {
			builder.WriteString(" -> ")
		}
		builder.WriteString(err.Error())
	}
	return builder.String()
}

// ErrorCollector collects multiple errors
type ErrorCollector struct {
	errors []*Error
}

// NewErrorCollector creates a new error collector
func NewErrorCollector() *ErrorCollector {
	return &ErrorCollector{}
}

// Add adds an error to the collector
func (ec *ErrorCollector) Add(err *Error) {
	if err != nil {
		ec.errors = append(ec.errors, err)
	}
}

// AddError adds a standard error to the collector
func (ec *ErrorCollector) AddError(err error) {
	if err != nil {
		if customErr, ok := err.(*Error); ok {
			ec.errors = append(ec.errors, customErr)
		} else {
			ec.errors = append(ec.errors, Wrap(err, "collected error"))
		}
	}
}

// HasErrors returns true if there are any errors
func (ec *ErrorCollector) HasErrors() bool {
	return len(ec.errors) > 0
}

// Count returns the number of errors
func (ec *ErrorCollector) Count() int {
	return len(ec.errors)
}

// Errors returns all collected errors
func (ec *ErrorCollector) Errors() []*Error {
	return ec.errors
}

// First returns the first error
func (ec *ErrorCollector) First() *Error {
	if len(ec.errors) == 0 {
		return nil
	}
	return ec.errors[0]
}

// Last returns the last error
func (ec *ErrorCollector) Last() *Error {
	if len(ec.errors) == 0 {
		return nil
	}
	return ec.errors[len(ec.errors)-1]
}

// Clear clears all errors
func (ec *ErrorCollector) Clear() {
	ec.errors = nil
}

// ToError converts the collected errors to a single error
func (ec *ErrorCollector) ToError() *Error {
	if len(ec.errors) == 0 {
		return nil
	}
	if len(ec.errors) == 1 {
		return ec.errors[0]
	}
	
	messages := make([]string, len(ec.errors))
	for i, err := range ec.errors {
		messages[i] = err.Error()
	}
	
	return NewErrorBuilder().
		Message(fmt.Sprintf("multiple errors occurred: %s", strings.Join(messages, "; "))).
		Type(ErrorTypeInternal).
		Severity(SeverityHigh).
		Context("error_count", len(ec.errors)).
		Build()
}