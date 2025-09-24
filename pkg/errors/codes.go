package errors

import (
	"fmt"
	"net/http"
)

// ErrorCode represents a structured error code
type ErrorCode string

// Core error codes
const (
	// General error codes
	CodeUnknown           ErrorCode = "UNKNOWN"
	CodeInternal          ErrorCode = "INTERNAL_ERROR"
	CodeInvalidInput      ErrorCode = "INVALID_INPUT"
	CodeMissingParameter  ErrorCode = "MISSING_PARAMETER"
	CodeInvalidParameter  ErrorCode = "INVALID_PARAMETER"
	CodeOperationFailed   ErrorCode = "OPERATION_FAILED"
	CodeTimeout           ErrorCode = "TIMEOUT"
	CodeUnavailable       ErrorCode = "SERVICE_UNAVAILABLE"
	CodeMaintenance       ErrorCode = "MAINTENANCE_MODE"

	// Authentication error codes
	CodeAuthRequired      ErrorCode = "AUTH_REQUIRED"
	CodeAuthInvalid       ErrorCode = "AUTH_INVALID"
	CodeAuthExpired       ErrorCode = "AUTH_EXPIRED"
	CodeAuthRevoked       ErrorCode = "AUTH_REVOKED"
	CodeAuthMalformed     ErrorCode = "AUTH_MALFORMED"
	CodeAuthMissing       ErrorCode = "AUTH_MISSING"
	CodeInvalidCredentials ErrorCode = "INVALID_CREDENTIALS"
	CodeAccountLocked     ErrorCode = "ACCOUNT_LOCKED"
	CodeAccountDisabled   ErrorCode = "ACCOUNT_DISABLED"
	CodeTwoFactorRequired ErrorCode = "TWO_FACTOR_REQUIRED"
	CodeInvalidToken      ErrorCode = "INVALID_TOKEN"
	CodeTokenExpired      ErrorCode = "TOKEN_EXPIRED"

	// Authorization error codes
	CodeAccessDenied      ErrorCode = "ACCESS_DENIED"
	CodeInsufficientPermissions ErrorCode = "INSUFFICIENT_PERMISSIONS"
	CodeForbiddenResource ErrorCode = "FORBIDDEN_RESOURCE"
	CodeRoleRequired      ErrorCode = "ROLE_REQUIRED"
	CodeScopeInsufficient ErrorCode = "SCOPE_INSUFFICIENT"
	CodeResourceOwnerOnly ErrorCode = "RESOURCE_OWNER_ONLY"

	// Resource error codes
	CodeNotFound          ErrorCode = "NOT_FOUND"
	CodeAlreadyExists     ErrorCode = "ALREADY_EXISTS"
	CodeConflict          ErrorCode = "CONFLICT"
	CodeResourceLocked    ErrorCode = "RESOURCE_LOCKED"
	CodeResourceDeleted   ErrorCode = "RESOURCE_DELETED"
	CodeResourceExpired   ErrorCode = "RESOURCE_EXPIRED"
	CodeDependencyMissing ErrorCode = "DEPENDENCY_MISSING"
	CodeCircularDependency ErrorCode = "CIRCULAR_DEPENDENCY"

	// Validation error codes
	CodeValidationFailed  ErrorCode = "VALIDATION_FAILED"
	CodeFieldRequired     ErrorCode = "FIELD_REQUIRED"
	CodeFieldInvalid      ErrorCode = "FIELD_INVALID"
	CodeFieldTooShort     ErrorCode = "FIELD_TOO_SHORT"
	CodeFieldTooLong      ErrorCode = "FIELD_TOO_LONG"
	CodeFieldOutOfRange   ErrorCode = "FIELD_OUT_OF_RANGE"
	CodeInvalidFormat     ErrorCode = "INVALID_FORMAT"
	CodeInvalidEmail      ErrorCode = "INVALID_EMAIL"
	CodeInvalidPhone      ErrorCode = "INVALID_PHONE"
	CodeInvalidURL        ErrorCode = "INVALID_URL"
	CodeInvalidDate       ErrorCode = "INVALID_DATE"
	CodeInvalidUUID       ErrorCode = "INVALID_UUID"
	CodeInvalidJSON       ErrorCode = "INVALID_JSON"
	CodeInvalidXML        ErrorCode = "INVALID_XML"
	CodePasswordTooWeak   ErrorCode = "PASSWORD_TOO_WEAK"
	CodePasswordMismatch  ErrorCode = "PASSWORD_MISMATCH"

	// Rate limiting error codes
	CodeRateLimitExceeded ErrorCode = "RATE_LIMIT_EXCEEDED"
	CodeQuotaExceeded     ErrorCode = "QUOTA_EXCEEDED"
	CodeTooManyRequests   ErrorCode = "TOO_MANY_REQUESTS"
	CodeConcurrencyLimit  ErrorCode = "CONCURRENCY_LIMIT"
	CodeBandwidthLimit    ErrorCode = "BANDWIDTH_LIMIT"

	// External service error codes
	CodeExternalService   ErrorCode = "EXTERNAL_SERVICE_ERROR"
	CodeServiceTimeout    ErrorCode = "SERVICE_TIMEOUT"
	CodeServiceUnavailable ErrorCode = "SERVICE_UNAVAILABLE"
	CodeBadGateway        ErrorCode = "BAD_GATEWAY"
	CodeGatewayTimeout    ErrorCode = "GATEWAY_TIMEOUT"
	CodeUpstreamError     ErrorCode = "UPSTREAM_ERROR"
	CodeDownstreamError   ErrorCode = "DOWNSTREAM_ERROR"

	// Database error codes
	CodeDatabaseError     ErrorCode = "DATABASE_ERROR"
	CodeConnectionFailed  ErrorCode = "CONNECTION_FAILED"
	CodeQueryFailed       ErrorCode = "QUERY_FAILED"
	CodeTransactionFailed ErrorCode = "TRANSACTION_FAILED"
	CodeConstraintViolation ErrorCode = "CONSTRAINT_VIOLATION"
	CodeDuplicateKey      ErrorCode = "DUPLICATE_KEY"
	CodeForeignKeyViolation ErrorCode = "FOREIGN_KEY_VIOLATION"
	CodeDeadlock          ErrorCode = "DEADLOCK"
	CodeMigrationFailed   ErrorCode = "MIGRATION_FAILED"

	// File system error codes
	CodeFileNotFound      ErrorCode = "FILE_NOT_FOUND"
	CodeFileExists        ErrorCode = "FILE_EXISTS"
	CodeFilePermission    ErrorCode = "FILE_PERMISSION"
	CodeFileTooLarge      ErrorCode = "FILE_TOO_LARGE"
	CodeInvalidFileType   ErrorCode = "INVALID_FILE_TYPE"
	CodeDiskFull          ErrorCode = "DISK_FULL"
	CodeIOError           ErrorCode = "IO_ERROR"

	// Network error codes
	CodeNetworkError      ErrorCode = "NETWORK_ERROR"
	CodeConnectionTimeout ErrorCode = "CONNECTION_TIMEOUT"
	CodeConnectionRefused ErrorCode = "CONNECTION_REFUSED"
	CodeDNSError          ErrorCode = "DNS_ERROR"
	CodeSSLError          ErrorCode = "SSL_ERROR"
	CodeProxyError        ErrorCode = "PROXY_ERROR"

	// Business logic error codes
	CodeBusinessRule      ErrorCode = "BUSINESS_RULE_VIOLATION"
	CodeWorkflowError     ErrorCode = "WORKFLOW_ERROR"
	CodeStateTransition   ErrorCode = "INVALID_STATE_TRANSITION"
	CodePreconditionFailed ErrorCode = "PRECONDITION_FAILED"
	CodePostconditionFailed ErrorCode = "POSTCONDITION_FAILED"
	CodeInvariantViolation ErrorCode = "INVARIANT_VIOLATION"

	// Payment specific error codes
	CodePaymentFailed     ErrorCode = "PAYMENT_FAILED"
	CodeInsufficientFunds ErrorCode = "INSUFFICIENT_FUNDS"
	CodeCardDeclined      ErrorCode = "CARD_DECLINED"
	CodeCardExpired       ErrorCode = "CARD_EXPIRED"
	CodeInvalidCard       ErrorCode = "INVALID_CARD"
	CodePaymentTimeout    ErrorCode = "PAYMENT_TIMEOUT"
	CodeRefundFailed      ErrorCode = "REFUND_FAILED"
	CodeChargebackReceived ErrorCode = "CHARGEBACK_RECEIVED"
	CodeFraudDetected     ErrorCode = "FRAUD_DETECTED"
	CodeCurrencyNotSupported ErrorCode = "CURRENCY_NOT_SUPPORTED"
	CodeAmountTooSmall    ErrorCode = "AMOUNT_TOO_SMALL"
	CodeAmountTooLarge    ErrorCode = "AMOUNT_TOO_LARGE"

	// Security error codes
	CodeSecurityViolation ErrorCode = "SECURITY_VIOLATION"
	CodeSuspiciousActivity ErrorCode = "SUSPICIOUS_ACTIVITY"
	CodeBruteForceDetected ErrorCode = "BRUTE_FORCE_DETECTED"
	CodeIPBlocked         ErrorCode = "IP_BLOCKED"
	CodeCSRFTokenInvalid  ErrorCode = "CSRF_TOKEN_INVALID"
	CodeXSSDetected       ErrorCode = "XSS_DETECTED"
	CodeSQLInjectionDetected ErrorCode = "SQL_INJECTION_DETECTED"
	CodeEncryptionFailed  ErrorCode = "ENCRYPTION_FAILED"
	CodeDecryptionFailed  ErrorCode = "DECRYPTION_FAILED"
	CodeSignatureInvalid  ErrorCode = "SIGNATURE_INVALID"
)

// ErrorMessage represents a structured error message with internationalization support
type ErrorMessage struct {
	Code        ErrorCode              `json:"code"`
	Message     string                 `json:"message"`
	Description string                 `json:"description,omitempty"`
	Suggestion  string                 `json:"suggestion,omitempty"`
	HTTPStatus  int                    `json:"http_status"`
	Severity    Severity               `json:"severity"`
	Category    string                 `json:"category"`
	Retryable   bool                   `json:"retryable"`
	Metadata    map[string]interface{} `json:"metadata,omitempty"`
}

// ErrorCodeRegistry maintains a registry of all error codes and their messages
type ErrorCodeRegistry struct {
	messages map[ErrorCode]*ErrorMessage
	defaultLanguage string
}

// NewErrorCodeRegistry creates a new error code registry
func NewErrorCodeRegistry() *ErrorCodeRegistry {
	registry := &ErrorCodeRegistry{
		messages: make(map[ErrorCode]*ErrorMessage),
		defaultLanguage: "en",
	}
	
	// Register all default error messages
	registry.registerDefaultMessages()
	
	return registry
}

// Register adds or updates an error message in the registry
func (r *ErrorCodeRegistry) Register(code ErrorCode, message *ErrorMessage) {
	r.messages[code] = message
}

// Get retrieves an error message by code
func (r *ErrorCodeRegistry) Get(code ErrorCode) (*ErrorMessage, bool) {
	msg, exists := r.messages[code]
	return msg, exists
}

// GetMessage retrieves just the message text for a code
func (r *ErrorCodeRegistry) GetMessage(code ErrorCode) string {
	if msg, exists := r.messages[code]; exists {
		return msg.Message
	}
	return string(code)
}

// GetHTTPStatus retrieves the HTTP status code for an error code
func (r *ErrorCodeRegistry) GetHTTPStatus(code ErrorCode) int {
	if msg, exists := r.messages[code]; exists {
		return msg.HTTPStatus
	}
	return http.StatusInternalServerError
}

// IsRetryable checks if an error code represents a retryable error
func (r *ErrorCodeRegistry) IsRetryable(code ErrorCode) bool {
	if msg, exists := r.messages[code]; exists {
		return msg.Retryable
	}
	return false
}

// GetSeverity retrieves the severity level for an error code
func (r *ErrorCodeRegistry) GetSeverity(code ErrorCode) Severity {
	if msg, exists := r.messages[code]; exists {
		return msg.Severity
	}
	return SeverityMedium
}

// GetCategory retrieves the category for an error code
func (r *ErrorCodeRegistry) GetCategory(code ErrorCode) string {
	if msg, exists := r.messages[code]; exists {
		return msg.Category
	}
	return "general"
}

// ListByCategory returns all error codes in a specific category
func (r *ErrorCodeRegistry) ListByCategory(category string) []ErrorCode {
	var codes []ErrorCode
	for code, msg := range r.messages {
		if msg.Category == category {
			codes = append(codes, code)
		}
	}
	return codes
}

// ListBySeverity returns all error codes with a specific severity
func (r *ErrorCodeRegistry) ListBySeverity(severity Severity) []ErrorCode {
	var codes []ErrorCode
	for code, msg := range r.messages {
		if msg.Severity == severity {
			codes = append(codes, code)
		}
	}
	return codes
}

// registerDefaultMessages registers all default error messages
func (r *ErrorCodeRegistry) registerDefaultMessages() {
	// General errors
	r.Register(CodeUnknown, &ErrorMessage{
		Code: CodeUnknown,
		Message: "An unknown error occurred",
		Description: "An unexpected error occurred that could not be categorized",
		Suggestion: "Please try again or contact support if the problem persists",
		HTTPStatus: http.StatusInternalServerError,
		Severity: SeverityHigh,
		Category: "general",
		Retryable: true,
	})
	
	r.Register(CodeInternal, &ErrorMessage{
		Code: CodeInternal,
		Message: "Internal server error",
		Description: "An internal server error occurred while processing the request",
		Suggestion: "Please try again later or contact support",
		HTTPStatus: http.StatusInternalServerError,
		Severity: SeverityHigh,
		Category: "general",
		Retryable: true,
	})
	
	r.Register(CodeInvalidInput, &ErrorMessage{
		Code: CodeInvalidInput,
		Message: "Invalid input provided",
		Description: "The input provided is not valid or properly formatted",
		Suggestion: "Please check your input and try again",
		HTTPStatus: http.StatusBadRequest,
		Severity: SeverityLow,
		Category: "validation",
		Retryable: false,
	})
	
	r.Register(CodeTimeout, &ErrorMessage{
		Code: CodeTimeout,
		Message: "Request timeout",
		Description: "The request took too long to process and timed out",
		Suggestion: "Please try again with a smaller request or contact support",
		HTTPStatus: http.StatusRequestTimeout,
		Severity: SeverityMedium,
		Category: "general",
		Retryable: true,
	})
	
	// Authentication errors
	r.Register(CodeAuthRequired, &ErrorMessage{
		Code: CodeAuthRequired,
		Message: "Authentication required",
		Description: "This endpoint requires authentication",
		Suggestion: "Please provide valid authentication credentials",
		HTTPStatus: http.StatusUnauthorized,
		Severity: SeverityMedium,
		Category: "authentication",
		Retryable: false,
	})
	
	r.Register(CodeAuthInvalid, &ErrorMessage{
		Code: CodeAuthInvalid,
		Message: "Invalid authentication credentials",
		Description: "The provided authentication credentials are invalid",
		Suggestion: "Please check your credentials and try again",
		HTTPStatus: http.StatusUnauthorized,
		Severity: SeverityMedium,
		Category: "authentication",
		Retryable: false,
	})
	
	r.Register(CodeTokenExpired, &ErrorMessage{
		Code: CodeTokenExpired,
		Message: "Authentication token has expired",
		Description: "The provided authentication token is no longer valid",
		Suggestion: "Please refresh your token or log in again",
		HTTPStatus: http.StatusUnauthorized,
		Severity: SeverityMedium,
		Category: "authentication",
		Retryable: false,
	})
	
	// Authorization errors
	r.Register(CodeAccessDenied, &ErrorMessage{
		Code: CodeAccessDenied,
		Message: "Access denied",
		Description: "You do not have permission to access this resource",
		Suggestion: "Please contact an administrator for access",
		HTTPStatus: http.StatusForbidden,
		Severity: SeverityMedium,
		Category: "authorization",
		Retryable: false,
	})
	
	r.Register(CodeInsufficientPermissions, &ErrorMessage{
		Code: CodeInsufficientPermissions,
		Message: "Insufficient permissions",
		Description: "You do not have sufficient permissions to perform this action",
		Suggestion: "Please contact an administrator to request additional permissions",
		HTTPStatus: http.StatusForbidden,
		Severity: SeverityMedium,
		Category: "authorization",
		Retryable: false,
	})
	
	// Resource errors
	r.Register(CodeNotFound, &ErrorMessage{
		Code: CodeNotFound,
		Message: "Resource not found",
		Description: "The requested resource could not be found",
		Suggestion: "Please check the resource identifier and try again",
		HTTPStatus: http.StatusNotFound,
		Severity: SeverityLow,
		Category: "resource",
		Retryable: false,
	})
	
	r.Register(CodeAlreadyExists, &ErrorMessage{
		Code: CodeAlreadyExists,
		Message: "Resource already exists",
		Description: "A resource with the same identifier already exists",
		Suggestion: "Please use a different identifier or update the existing resource",
		HTTPStatus: http.StatusConflict,
		Severity: SeverityLow,
		Category: "resource",
		Retryable: false,
	})
	
	// Validation errors
	r.Register(CodeValidationFailed, &ErrorMessage{
		Code: CodeValidationFailed,
		Message: "Validation failed",
		Description: "One or more fields failed validation",
		Suggestion: "Please check the validation errors and correct the input",
		HTTPStatus: http.StatusUnprocessableEntity,
		Severity: SeverityLow,
		Category: "validation",
		Retryable: false,
	})
	
	r.Register(CodeFieldRequired, &ErrorMessage{
		Code: CodeFieldRequired,
		Message: "Required field is missing",
		Description: "A required field was not provided",
		Suggestion: "Please provide the required field",
		HTTPStatus: http.StatusUnprocessableEntity,
		Severity: SeverityLow,
		Category: "validation",
		Retryable: false,
	})
	
	r.Register(CodeInvalidEmail, &ErrorMessage{
		Code: CodeInvalidEmail,
		Message: "Invalid email address",
		Description: "The provided email address is not in a valid format",
		Suggestion: "Please provide a valid email address",
		HTTPStatus: http.StatusUnprocessableEntity,
		Severity: SeverityLow,
		Category: "validation",
		Retryable: false,
	})
	
	// Rate limiting errors
	r.Register(CodeRateLimitExceeded, &ErrorMessage{
		Code: CodeRateLimitExceeded,
		Message: "Rate limit exceeded",
		Description: "You have exceeded the allowed number of requests",
		Suggestion: "Please wait before making additional requests",
		HTTPStatus: http.StatusTooManyRequests,
		Severity: SeverityMedium,
		Category: "rate_limiting",
		Retryable: true,
	})
	
	// External service errors
	r.Register(CodeExternalService, &ErrorMessage{
		Code: CodeExternalService,
		Message: "External service error",
		Description: "An error occurred while communicating with an external service",
		Suggestion: "Please try again later",
		HTTPStatus: http.StatusBadGateway,
		Severity: SeverityHigh,
		Category: "external",
		Retryable: true,
	})
	
	r.Register(CodeServiceUnavailable, &ErrorMessage{
		Code: CodeServiceUnavailable,
		Message: "Service temporarily unavailable",
		Description: "The service is temporarily unavailable",
		Suggestion: "Please try again later",
		HTTPStatus: http.StatusServiceUnavailable,
		Severity: SeverityHigh,
		Category: "external",
		Retryable: true,
	})
	
	// Database errors
	r.Register(CodeDatabaseError, &ErrorMessage{
		Code: CodeDatabaseError,
		Message: "Database error",
		Description: "An error occurred while accessing the database",
		Suggestion: "Please try again later or contact support",
		HTTPStatus: http.StatusInternalServerError,
		Severity: SeverityHigh,
		Category: "database",
		Retryable: true,
	})
	
	r.Register(CodeDuplicateKey, &ErrorMessage{
		Code: CodeDuplicateKey,
		Message: "Duplicate key violation",
		Description: "A record with the same key already exists",
		Suggestion: "Please use a different key or update the existing record",
		HTTPStatus: http.StatusConflict,
		Severity: SeverityLow,
		Category: "database",
		Retryable: false,
	})
	
	// Payment errors
	r.Register(CodePaymentFailed, &ErrorMessage{
		Code: CodePaymentFailed,
		Message: "Payment failed",
		Description: "The payment could not be processed",
		Suggestion: "Please check your payment details and try again",
		HTTPStatus: http.StatusPaymentRequired,
		Severity: SeverityMedium,
		Category: "payment",
		Retryable: true,
	})
	
	r.Register(CodeInsufficientFunds, &ErrorMessage{
		Code: CodeInsufficientFunds,
		Message: "Insufficient funds",
		Description: "The account does not have sufficient funds for this transaction",
		Suggestion: "Please add funds to your account or use a different payment method",
		HTTPStatus: http.StatusPaymentRequired,
		Severity: SeverityMedium,
		Category: "payment",
		Retryable: false,
	})
	
	r.Register(CodeCardDeclined, &ErrorMessage{
		Code: CodeCardDeclined,
		Message: "Card declined",
		Description: "The payment card was declined by the issuer",
		Suggestion: "Please contact your card issuer or use a different payment method",
		HTTPStatus: http.StatusPaymentRequired,
		Severity: SeverityMedium,
		Category: "payment",
		Retryable: false,
	})
	
	// Security errors
	r.Register(CodeSecurityViolation, &ErrorMessage{
		Code: CodeSecurityViolation,
		Message: "Security violation detected",
		Description: "A potential security violation was detected",
		Suggestion: "Please contact support if you believe this is an error",
		HTTPStatus: http.StatusForbidden,
		Severity: SeverityHigh,
		Category: "security",
		Retryable: false,
	})
	
	r.Register(CodeFraudDetected, &ErrorMessage{
		Code: CodeFraudDetected,
		Message: "Fraudulent activity detected",
		Description: "This transaction has been flagged as potentially fraudulent",
		Suggestion: "Please verify your identity or contact support",
		HTTPStatus: http.StatusForbidden,
		Severity: SeverityHigh,
		Category: "security",
		Retryable: false,
	})
}

// Global registry instance
var DefaultRegistry = NewErrorCodeRegistry()

// Convenience functions using the default registry

// GetErrorMessage retrieves an error message by code from the default registry
func GetErrorMessage(code ErrorCode) string {
	return DefaultRegistry.GetMessage(code)
}

// GetErrorHTTPStatus retrieves the HTTP status code for an error code from the default registry
func GetErrorHTTPStatus(code ErrorCode) int {
	return DefaultRegistry.GetHTTPStatus(code)
}

// IsErrorRetryable checks if an error code represents a retryable error using the default registry
func IsErrorRetryable(code ErrorCode) bool {
	return DefaultRegistry.IsRetryable(code)
}

// GetErrorSeverity retrieves the severity level for an error code from the default registry
func GetErrorSeverity(code ErrorCode) Severity {
	return DefaultRegistry.GetSeverity(code)
}

// GetErrorCategory retrieves the category for an error code from the default registry
func GetErrorCategory(code ErrorCode) string {
	return DefaultRegistry.GetCategory(code)
}

// NewErrorWithCode creates a new error with a specific error code
func NewErrorWithCode(code ErrorCode, args ...interface{}) *Error {
	msg := GetErrorMessage(code)
	if len(args) > 0 {
		msg = fmt.Sprintf(msg, args...)
	}
	
	errorType := getErrorTypeFromCode(code)
	severity := GetErrorSeverity(code)
	
	return NewErrorBuilder().
		Code(string(code)).
		Message(msg).
		Type(errorType).
		Severity(severity).
		Build()
}

// NewHTTPErrorWithCode creates a new HTTP error with a specific error code
func NewHTTPErrorWithCode(code ErrorCode, args ...interface{}) *HTTPError {
	msg := GetErrorMessage(code)
	if len(args) > 0 {
		msg = fmt.Sprintf(msg, args...)
	}
	
	statusCode := GetErrorHTTPStatus(code)
	errorType := getErrorTypeFromCode(code)
	severity := GetErrorSeverity(code)
	
	return &HTTPError{
		Err: NewErrorBuilder().
			Code(string(code)).
			Message(msg).
			Type(errorType).
			Severity(severity).
			Build(),
		StatusCode: statusCode,
		Headers:    make(map[string]string),
	}
}

// getErrorTypeFromCode maps error codes to error types
func getErrorTypeFromCode(code ErrorCode) ErrorType {
	category := GetErrorCategory(code)
	
	switch category {
	case "validation":
		return ErrorTypeValidation
	case "authentication":
		return ErrorTypeAuthentication
	case "authorization":
		return ErrorTypeAuthorization
	case "resource":
		if code == CodeNotFound {
			return ErrorTypeNotFound
		}
		if code == CodeAlreadyExists || code == CodeConflict {
			return ErrorTypeConflict
		}
		return ErrorTypeBadRequest
	case "rate_limiting":
		return ErrorTypeRateLimit
	case "external":
		return ErrorTypeExternal
	case "database":
		return ErrorTypeInternal
	case "payment":
		return ErrorTypePayment
	case "security":
		return ErrorTypeSecurity
	default:
		return ErrorTypeInternal
	}
}

// ErrorCodeFromString converts a string to an ErrorCode
func ErrorCodeFromString(s string) ErrorCode {
	return ErrorCode(s)
}

// String returns the string representation of an ErrorCode
func (e ErrorCode) String() string {
	return string(e)
}

// IsValid checks if an error code is registered in the default registry
func (e ErrorCode) IsValid() bool {
	_, exists := DefaultRegistry.Get(e)
	return exists
}

// GetMessage returns the message for this error code
func (e ErrorCode) GetMessage() string {
	return GetErrorMessage(e)
}

// GetHTTPStatus returns the HTTP status code for this error code
func (e ErrorCode) GetHTTPStatus() int {
	return GetErrorHTTPStatus(e)
}

// IsRetryable returns whether this error code represents a retryable error
func (e ErrorCode) IsRetryable() bool {
	return IsErrorRetryable(e)
}

// GetSeverity returns the severity level for this error code
func (e ErrorCode) GetSeverity() Severity {
	return GetErrorSeverity(e)
}

// GetCategory returns the category for this error code
func (e ErrorCode) GetCategory() string {
	return GetErrorCategory(e)
}