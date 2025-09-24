package response

import (
	"fmt"
	"time"

	"github.com/google/uuid"
)

// ErrorResponse represents a standardized error response structure
type ErrorResponse struct {
	// Error code (e.g., "VALIDATION_ERROR", "UNAUTHORIZED")
	Code string `json:"code" example:"VALIDATION_ERROR"`
	// Human-readable error message
	Message string `json:"message" example:"Validation failed for the provided data"`
	// Detailed error description
	Details string `json:"details,omitempty" example:"The email field is required and must be a valid email address"`
	// Timestamp when the error occurred
	Timestamp time.Time `json:"timestamp" example:"2024-01-15T10:30:00Z"`
	// Request ID for tracking
	RequestID string `json:"request_id,omitempty" example:"req_123456789"`
	// Correlation ID for distributed tracing
	CorrelationID string `json:"correlation_id,omitempty" example:"corr_987654321"`
	// HTTP status code
	StatusCode int `json:"status_code" example:"400"`
	// Path where the error occurred
	Path string `json:"path,omitempty" example:"/api/v1/users"`
	// Method that caused the error
	Method string `json:"method,omitempty" example:"POST"`
	// Additional error metadata
	Metadata map[string]interface{} `json:"metadata,omitempty"`
	// Field-specific validation errors
	FieldErrors []FieldError `json:"field_errors,omitempty"`
	// Stack trace (only in development)
	StackTrace string `json:"stack_trace,omitempty"`
	// Suggested actions for resolution
	Suggestions []string `json:"suggestions,omitempty" example:"[\"Check the email format\", \"Ensure all required fields are provided\"]"`
	// Help URL for more information
	HelpURL string `json:"help_url,omitempty" example:"https://docs.example.com/errors/validation"`
}

// FieldError represents a field-specific validation error
type FieldError struct {
	// Field name that caused the error
	Field string `json:"field" example:"email"`
	// Error code for this field
	Code string `json:"code" example:"INVALID_FORMAT"`
	// Error message for this field
	Message string `json:"message" example:"Email format is invalid"`
	// Rejected value
	RejectedValue interface{} `json:"rejected_value,omitempty"`
	// Expected format or constraint
	Constraint string `json:"constraint,omitempty" example:"Must be a valid email address"`
}

// ValidationErrorResponse represents validation-specific errors
type ValidationErrorResponse struct {
	*ErrorResponse
	// Total number of validation errors
	ErrorCount int `json:"error_count" example:"3"`
	// Validation context
	Context string `json:"context,omitempty" example:"user_registration"`
}

// AuthenticationErrorResponse represents authentication-specific errors
type AuthenticationErrorResponse struct {
	*ErrorResponse
	// Authentication method that failed
	AuthMethod string `json:"auth_method,omitempty" example:"bearer_token"`
	// Token expiry information
	TokenExpired bool `json:"token_expired,omitempty" example:"true"`
	// Time until token expires (if not expired)
	ExpiresIn *int64 `json:"expires_in,omitempty" example:"3600"`
	// Required permissions
	RequiredPermissions []string `json:"required_permissions,omitempty" example:"[\"user:read\", \"user:write\"]"`
	// User's current permissions
	UserPermissions []string `json:"user_permissions,omitempty" example:"[\"user:read\"]"`
}

// AuthorizationErrorResponse represents authorization-specific errors
type AuthorizationErrorResponse struct {
	*ErrorResponse
	// Resource being accessed
	Resource string `json:"resource,omitempty" example:"user"`
	// Action being performed
	Action string `json:"action,omitempty" example:"delete"`
	// Resource ID
	ResourceID string `json:"resource_id,omitempty" example:"user_123"`
	// Required role
	RequiredRole string `json:"required_role,omitempty" example:"admin"`
	// User's current role
	UserRole string `json:"user_role,omitempty" example:"user"`
	// Required permissions
	RequiredPermissions []string `json:"required_permissions,omitempty" example:"[\"user:delete\"]"`
	// User's current permissions
	UserPermissions []string `json:"user_permissions,omitempty" example:"[\"user:read\", \"user:update\"]"`
}

// BusinessLogicErrorResponse represents business rule violation errors
type BusinessLogicErrorResponse struct {
	*ErrorResponse
	// Business rule that was violated
	Rule string `json:"rule,omitempty" example:"unique_email"`
	// Rule description
	RuleDescription string `json:"rule_description,omitempty" example:"Email addresses must be unique across all users"`
	// Conflicting resource information
	ConflictingResource map[string]interface{} `json:"conflicting_resource,omitempty"`
}

// RateLimitErrorResponse represents rate limiting errors
type RateLimitErrorResponse struct {
	*ErrorResponse
	// Rate limit type
	LimitType string `json:"limit_type" example:"requests_per_minute"`
	// Current limit
	Limit int64 `json:"limit" example:"100"`
	// Current usage
	Usage int64 `json:"usage" example:"101"`
	// Time window in seconds
	Window int64 `json:"window" example:"60"`
	// Time until reset (seconds)
	ResetTime int64 `json:"reset_time" example:"45"`
	// Retry after (seconds)
	RetryAfter int64 `json:"retry_after" example:"45"`
}

// ExternalServiceErrorResponse represents errors from external services
type ExternalServiceErrorResponse struct {
	*ErrorResponse
	// External service name
	Service string `json:"service" example:"payment_gateway"`
	// External service endpoint
	Endpoint string `json:"endpoint,omitempty" example:"/api/v1/payments"`
	// External service error code
	ExternalCode string `json:"external_code,omitempty" example:"INSUFFICIENT_FUNDS"`
	// External service error message
	ExternalMessage string `json:"external_message,omitempty" example:"The account has insufficient funds"`
	// Service response time
	ResponseTime int64 `json:"response_time,omitempty" example:"1500"`
	// Retry information
	Retryable bool `json:"retryable" example:"false"`
	// Suggested retry delay (seconds)
	RetryDelay *int64 `json:"retry_delay,omitempty" example:"30"`
}

// SystemErrorResponse represents system-level errors
type SystemErrorResponse struct {
	*ErrorResponse
	// System component that failed
	Component string `json:"component,omitempty" example:"database"`
	// Error severity level
	Severity string `json:"severity" example:"high"`
	// Whether the system is degraded
	SystemDegraded bool `json:"system_degraded" example:"true"`
	// Estimated recovery time
	EstimatedRecovery *time.Time `json:"estimated_recovery,omitempty" example:"2024-01-15T11:00:00Z"`
	// Incident ID for tracking
	IncidentID string `json:"incident_id,omitempty" example:"inc_789012345"`
}

// BulkOperationErrorResponse represents errors in bulk operations
type BulkOperationErrorResponse struct {
	*ErrorResponse
	// Total items processed
	TotalItems int `json:"total_items" example:"100"`
	// Successfully processed items
	SuccessfulItems int `json:"successful_items" example:"85"`
	// Failed items
	FailedItems int `json:"failed_items" example:"15"`
	// Individual item errors
	ItemErrors []BulkItemError `json:"item_errors,omitempty"`
	// Operation that was being performed
	Operation string `json:"operation" example:"bulk_update"`
	// Batch information
	BatchID string `json:"batch_id,omitempty" example:"batch_123456"`
}

// BulkItemError represents an error for a specific item in a bulk operation
type BulkItemError struct {
	// Item identifier
	ItemID string `json:"item_id" example:"user_123"`
	// Item index in the batch
	Index int `json:"index" example:"5"`
	// Error code for this item
	Code string `json:"code" example:"VALIDATION_ERROR"`
	// Error message for this item
	Message string `json:"message" example:"Email format is invalid"`
	// Field-specific errors for this item
	FieldErrors []FieldError `json:"field_errors,omitempty"`
	// Item data that caused the error
	ItemData map[string]interface{} `json:"item_data,omitempty"`
}

// ErrorCollection represents multiple errors
type ErrorCollection struct {
	// Collection of errors
	Errors []ErrorResponse `json:"errors"`
	// Total error count
	Count int `json:"count" example:"3"`
	// Error summary
	Summary string `json:"summary,omitempty" example:"Multiple validation errors occurred"`
	// Request context
	Context map[string]interface{} `json:"context,omitempty"`
}

// Error codes constants
const (
	// Validation errors
	ErrorCodeValidation    = "VALIDATION_ERROR"
	ErrorCodeRequiredField = "REQUIRED_FIELD"
	ErrorCodeInvalidFormat = "INVALID_FORMAT"
	ErrorCodeInvalidValue  = "INVALID_VALUE"
	ErrorCodeInvalidLength = "INVALID_LENGTH"
	ErrorCodeInvalidRange  = "INVALID_RANGE"

	// Authentication errors
	ErrorCodeUnauthorized       = "UNAUTHORIZED"
	ErrorCodeInvalidCredentials = "INVALID_CREDENTIALS"
	ErrorCodeTokenExpired       = "TOKEN_EXPIRED"
	ErrorCodeTokenInvalid       = "TOKEN_INVALID"
	ErrorCodeTokenMissing       = "TOKEN_MISSING"

	// Authorization errors
	ErrorCodeForbidden               = "FORBIDDEN"
	ErrorCodeInsufficientPermissions = "INSUFFICIENT_PERMISSIONS"
	ErrorCodeInsufficientRole        = "INSUFFICIENT_ROLE"
	ErrorCodeResourceForbidden       = "RESOURCE_FORBIDDEN"

	// Resource errors
	ErrorCodeNotFound      = "NOT_FOUND"
	ErrorCodeAlreadyExists = "ALREADY_EXISTS"
	ErrorCodeConflict      = "CONFLICT"
	ErrorCodeGone          = "GONE"

	// Business logic errors
	ErrorCodeBusinessRule        = "BUSINESS_RULE_VIOLATION"
	ErrorCodeInvalidState        = "INVALID_STATE"
	ErrorCodeOperationNotAllowed = "OPERATION_NOT_ALLOWED"
	ErrorCodeQuotaExceeded       = "QUOTA_EXCEEDED"

	// Rate limiting errors
	ErrorCodeRateLimited     = "RATE_LIMITED"
	ErrorCodeTooManyRequests = "TOO_MANY_REQUESTS"

	// External service errors
	ErrorCodeExternalService    = "EXTERNAL_SERVICE_ERROR"
	ErrorCodeServiceUnavailable = "SERVICE_UNAVAILABLE"
	ErrorCodeTimeout            = "TIMEOUT"
	ErrorCodeCircuitBreaker     = "CIRCUIT_BREAKER_OPEN"

	// System errors
	ErrorCodeInternalError      = "INTERNAL_ERROR"
	ErrorCodeDatabaseError      = "DATABASE_ERROR"
	ErrorCodeCacheError         = "CACHE_ERROR"
	ErrorCodeConfigurationError = "CONFIGURATION_ERROR"

	// Request errors
	ErrorCodeBadRequest           = "BAD_REQUEST"
	ErrorCodeInvalidJSON          = "INVALID_JSON"
	ErrorCodeMissingHeader        = "MISSING_HEADER"
	ErrorCodeInvalidHeader        = "INVALID_HEADER"
	ErrorCodePayloadTooLarge      = "PAYLOAD_TOO_LARGE"
	ErrorCodeUnsupportedMediaType = "UNSUPPORTED_MEDIA_TYPE"
)

// HTTP status code mappings
var ErrorCodeToHTTPStatus = map[string]int{
	// 400 Bad Request
	ErrorCodeValidation:    400,
	ErrorCodeRequiredField: 400,
	ErrorCodeInvalidFormat: 400,
	ErrorCodeInvalidValue:  400,
	ErrorCodeInvalidLength: 400,
	ErrorCodeInvalidRange:  400,
	ErrorCodeBadRequest:    400,
	ErrorCodeInvalidJSON:   400,
	ErrorCodeMissingHeader: 400,
	ErrorCodeInvalidHeader: 400,
	ErrorCodeBusinessRule:  400,
	ErrorCodeInvalidState:  400,

	// 401 Unauthorized
	ErrorCodeUnauthorized:       401,
	ErrorCodeInvalidCredentials: 401,
	ErrorCodeTokenExpired:       401,
	ErrorCodeTokenInvalid:       401,
	ErrorCodeTokenMissing:       401,

	// 403 Forbidden
	ErrorCodeForbidden:               403,
	ErrorCodeInsufficientPermissions: 403,
	ErrorCodeInsufficientRole:        403,
	ErrorCodeResourceForbidden:       403,
	ErrorCodeOperationNotAllowed:     403,

	// 404 Not Found
	ErrorCodeNotFound: 404,

	// 409 Conflict
	ErrorCodeAlreadyExists: 409,
	ErrorCodeConflict:      409,

	// 410 Gone
	ErrorCodeGone: 410,

	// 413 Payload Too Large
	ErrorCodePayloadTooLarge: 413,

	// 415 Unsupported Media Type
	ErrorCodeUnsupportedMediaType: 415,

	// 422 Unprocessable Entity
	ErrorCodeQuotaExceeded: 422,

	// 429 Too Many Requests
	ErrorCodeRateLimited:     429,
	ErrorCodeTooManyRequests: 429,

	// 500 Internal Server Error
	ErrorCodeInternalError:      500,
	ErrorCodeDatabaseError:      500,
	ErrorCodeCacheError:         500,
	ErrorCodeConfigurationError: 500,

	// 502 Bad Gateway
	ErrorCodeExternalService: 502,

	// 503 Service Unavailable
	ErrorCodeServiceUnavailable: 503,
	ErrorCodeCircuitBreaker:     503,

	// 504 Gateway Timeout
	ErrorCodeTimeout: 504,
}

// Constructor functions

// NewErrorResponse creates a new error response
func NewErrorResponse(code, message string, statusCode int) *ErrorResponse {
	return &ErrorResponse{
		Code:       code,
		Message:    message,
		StatusCode: statusCode,
		Timestamp:  time.Now().UTC(),
		RequestID:  generateRequestID(),
	}
}

// NewValidationErrorResponse creates a new validation error response
func NewValidationErrorResponse(message string, fieldErrors []FieldError) *ValidationErrorResponse {
	return &ValidationErrorResponse{
		ErrorResponse: NewErrorResponse(ErrorCodeValidation, message, 400),
		ErrorCount:    len(fieldErrors),
	}
}

// NewAuthenticationErrorResponse creates a new authentication error response
func NewAuthenticationErrorResponse(message string, authMethod string) *AuthenticationErrorResponse {
	return &AuthenticationErrorResponse{
		ErrorResponse: NewErrorResponse(ErrorCodeUnauthorized, message, 401),
		AuthMethod:    authMethod,
	}
}

// NewAuthorizationErrorResponse creates a new authorization error response
func NewAuthorizationErrorResponse(message, resource, action string) *AuthorizationErrorResponse {
	return &AuthorizationErrorResponse{
		ErrorResponse: NewErrorResponse(ErrorCodeForbidden, message, 403),
		Resource:      resource,
		Action:        action,
	}
}

// NewBusinessLogicErrorResponse creates a new business logic error response
func NewBusinessLogicErrorResponse(message, rule string) *BusinessLogicErrorResponse {
	return &BusinessLogicErrorResponse{
		ErrorResponse:   NewErrorResponse(ErrorCodeBusinessRule, message, 400),
		Rule:            rule,
		RuleDescription: message,
	}
}

// NewRateLimitErrorResponse creates a new rate limit error response
func NewRateLimitErrorResponse(limitType string, limit, usage, resetTime int64) *RateLimitErrorResponse {
	return &RateLimitErrorResponse{
		ErrorResponse: NewErrorResponse(ErrorCodeRateLimited, "Rate limit exceeded", 429),
		LimitType:     limitType,
		Limit:         limit,
		Usage:         usage,
		ResetTime:     resetTime,
		RetryAfter:    resetTime,
	}
}

// NewExternalServiceErrorResponse creates a new external service error response
func NewExternalServiceErrorResponse(service, message string, retryable bool) *ExternalServiceErrorResponse {
	statusCode := 502
	if !retryable {
		statusCode = 500
	}
	return &ExternalServiceErrorResponse{
		ErrorResponse: NewErrorResponse(ErrorCodeExternalService, message, statusCode),
		Service:       service,
		Retryable:     retryable,
	}
}

// NewSystemErrorResponse creates a new system error response
func NewSystemErrorResponse(component, message, severity string) *SystemErrorResponse {
	return &SystemErrorResponse{
		ErrorResponse:  NewErrorResponse(ErrorCodeInternalError, message, 500),
		Component:      component,
		Severity:       severity,
		SystemDegraded: severity == "high" || severity == "critical",
	}
}

// NewBulkOperationErrorResponse creates a new bulk operation error response
func NewBulkOperationErrorResponse(operation string, totalItems, successfulItems, failedItems int) *BulkOperationErrorResponse {
	message := fmt.Sprintf("Bulk operation '%s' completed with %d failures out of %d items", operation, failedItems, totalItems)
	return &BulkOperationErrorResponse{
		ErrorResponse:   NewErrorResponse(ErrorCodeValidation, message, 400),
		TotalItems:      totalItems,
		SuccessfulItems: successfulItems,
		FailedItems:     failedItems,
		Operation:       operation,
	}
}

// Helper methods

// WithRequestID sets the request ID
func (e *ErrorResponse) WithRequestID(requestID string) *ErrorResponse {
	e.RequestID = requestID
	return e
}

// WithCorrelationID sets the correlation ID
func (e *ErrorResponse) WithCorrelationID(correlationID string) *ErrorResponse {
	e.CorrelationID = correlationID
	return e
}

// WithPath sets the request path
func (e *ErrorResponse) WithPath(path string) *ErrorResponse {
	e.Path = path
	return e
}

// WithMethod sets the request method
func (e *ErrorResponse) WithMethod(method string) *ErrorResponse {
	e.Method = method
	return e
}

// WithMetadata sets additional metadata
func (e *ErrorResponse) WithMetadata(metadata map[string]interface{}) *ErrorResponse {
	e.Metadata = metadata
	return e
}

// WithFieldErrors sets field-specific errors
func (e *ErrorResponse) WithFieldErrors(fieldErrors []FieldError) *ErrorResponse {
	e.FieldErrors = fieldErrors
	return e
}

// WithStackTrace sets the stack trace (development only)
func (e *ErrorResponse) WithStackTrace(stackTrace string) *ErrorResponse {
	e.StackTrace = stackTrace
	return e
}

// WithSuggestions sets suggested actions
func (e *ErrorResponse) WithSuggestions(suggestions []string) *ErrorResponse {
	e.Suggestions = suggestions
	return e
}

// WithHelpURL sets the help URL
func (e *ErrorResponse) WithHelpURL(helpURL string) *ErrorResponse {
	e.HelpURL = helpURL
	return e
}

// GetHTTPStatusCode returns the appropriate HTTP status code for the error
func (e *ErrorResponse) GetHTTPStatusCode() int {
	if e.StatusCode != 0 {
		return e.StatusCode
	}
	if status, exists := ErrorCodeToHTTPStatus[e.Code]; exists {
		return status
	}
	return 500 // Default to internal server error
}

// IsRetryable determines if the error is retryable
func (e *ErrorResponse) IsRetryable() bool {
	retryableCodes := []string{
		ErrorCodeTimeout,
		ErrorCodeServiceUnavailable,
		ErrorCodeCircuitBreaker,
		ErrorCodeRateLimited,
		ErrorCodeTooManyRequests,
	}

	for _, code := range retryableCodes {
		if e.Code == code {
			return true
		}
	}
	return false
}

// IsClientError determines if the error is a client error (4xx)
func (e *ErrorResponse) IsClientError() bool {
	status := e.GetHTTPStatusCode()
	return status >= 400 && status < 500
}

// IsServerError determines if the error is a server error (5xx)
func (e *ErrorResponse) IsServerError() bool {
	status := e.GetHTTPStatusCode()
	return status >= 500
}

// generateRequestID generates a unique request ID
func generateRequestID() string {
	return fmt.Sprintf("req_%s", uuid.New().String()[:8])
}

// NewFieldError creates a new field error
func NewFieldError(field, code, message string, rejectedValue interface{}) FieldError {
	return FieldError{
		Field:         field,
		Code:          code,
		Message:       message,
		RejectedValue: rejectedValue,
	}
}

// NewBulkItemError creates a new bulk item error
func NewBulkItemError(itemID string, index int, code, message string) BulkItemError {
	return BulkItemError{
		ItemID:  itemID,
		Index:   index,
		Code:    code,
		Message: message,
	}
}
