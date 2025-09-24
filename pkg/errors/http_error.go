package errors

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// HTTPError represents an HTTP error with status code and additional context
type HTTPError struct {
	Err        *Error            `json:"error"`
	StatusCode int               `json:"status_code"`
	Headers    map[string]string `json:"headers,omitempty"`
	RequestID  string            `json:"request_id,omitempty"`
	Path       string            `json:"path,omitempty"`
	Method     string            `json:"method,omitempty"`
	UserAgent  string            `json:"user_agent,omitempty"`
	ClientIP   string            `json:"client_ip,omitempty"`
}

// NewHTTPError creates a new HTTP error
func NewHTTPError(statusCode int, message string) *HTTPError {
	errorType := getErrorTypeFromStatusCode(statusCode)
	severity := getSeverityFromStatusCode(statusCode)
	
	return &HTTPError{
		Err: NewErrorBuilder().
			Message(message).
			Type(errorType).
			Severity(severity).
			Build(),
		StatusCode: statusCode,
		Headers:    make(map[string]string),
	}
}

// NewHTTPErrorf creates a new HTTP error with formatted message
func NewHTTPErrorf(statusCode int, format string, args ...interface{}) *HTTPError {
	return NewHTTPError(statusCode, fmt.Sprintf(format, args...))
}

// NewHTTPErrorFromError creates an HTTP error from a standard error
func NewHTTPErrorFromError(err error, statusCode int) *HTTPError {
	if err == nil {
		return nil
	}
	
	// If it's already our custom error, preserve its properties
	if customErr, ok := err.(*Error); ok {
		return &HTTPError{
			Err:        customErr,
			StatusCode: statusCode,
			Headers:    make(map[string]string),
		}
	}
	
	// If it's already an HTTP error, return it
	if httpErr, ok := err.(*HTTPError); ok {
		return httpErr
	}
	
	// Create new HTTP error from standard error
	errorType := getErrorTypeFromStatusCode(statusCode)
	severity := getSeverityFromStatusCode(statusCode)
	
	return &HTTPError{
		Err: NewErrorBuilder().
			Message(err.Error()).
			Type(errorType).
			Severity(severity).
			Cause(err).
			Build(),
		StatusCode: statusCode,
		Headers:    make(map[string]string),
	}
}

// WithHeader adds a header to the HTTP error
func (he *HTTPError) WithHeader(key, value string) *HTTPError {
	if he.Headers == nil {
		he.Headers = make(map[string]string)
	}
	he.Headers[key] = value
	return he
}

// WithHeaders adds multiple headers to the HTTP error
func (he *HTTPError) WithHeaders(headers map[string]string) *HTTPError {
	if he.Headers == nil {
		he.Headers = make(map[string]string)
	}
	for k, v := range headers {
		he.Headers[k] = v
	}
	return he
}

// WithRequestID sets the request ID
func (he *HTTPError) WithRequestID(requestID string) *HTTPError {
	he.RequestID = requestID
	return he
}

// WithPath sets the request path
func (he *HTTPError) WithPath(path string) *HTTPError {
	he.Path = path
	return he
}

// WithMethod sets the HTTP method
func (he *HTTPError) WithMethod(method string) *HTTPError {
	he.Method = method
	return he
}

// WithUserAgent sets the user agent
func (he *HTTPError) WithUserAgent(userAgent string) *HTTPError {
	he.UserAgent = userAgent
	return he
}

// WithClientIP sets the client IP
func (he *HTTPError) WithClientIP(clientIP string) *HTTPError {
	he.ClientIP = clientIP
	return he
}

// Error implements the error interface
func (he *HTTPError) Error() string {
	return fmt.Sprintf("HTTP %d: %s", he.StatusCode, he.Err.Error())
}

// MarshalJSON implements json.Marshaler
func (he *HTTPError) MarshalJSON() ([]byte, error) {
	type Alias HTTPError
	return json.Marshal(&struct {
		*Alias
		StatusText string `json:"status_text"`
	}{
		Alias:      (*Alias)(he),
		StatusText: http.StatusText(he.StatusCode),
	})
}

// HTTPErrorResponse represents the JSON response structure for HTTP errors
type HTTPErrorResponse struct {
	Error     *HTTPErrorDetail `json:"error"`
	Timestamp string           `json:"timestamp"`
	Path      string           `json:"path,omitempty"`
	Method    string           `json:"method,omitempty"`
	RequestID string           `json:"request_id,omitempty"`
	TraceID   string           `json:"trace_id,omitempty"`
}

// HTTPErrorDetail represents the error details in the response
type HTTPErrorDetail struct {
	Code       string                 `json:"code,omitempty"`
	Message    string                 `json:"message"`
	Type       string                 `json:"type"`
	StatusCode int                    `json:"status_code"`
	StatusText string                 `json:"status_text"`
	Context    map[string]interface{} `json:"context,omitempty"`
	Validation []ValidationError      `json:"validation,omitempty"`
}

// ValidationError represents a validation error detail
type ValidationError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
	Code    string `json:"code,omitempty"`
	Value   string `json:"value,omitempty"`
}

// ToResponse converts an HTTPError to an HTTPErrorResponse
func (he *HTTPError) ToResponse() *HTTPErrorResponse {
	return &HTTPErrorResponse{
		Error: &HTTPErrorDetail{
			Code:       he.Err.Code(),
			Message:    he.Err.Message(),
			Type:       string(he.Err.Type()),
			StatusCode: he.StatusCode,
			StatusText: http.StatusText(he.StatusCode),
			Context:    he.Err.Context(),
		},
		Timestamp: he.Err.Timestamp().Format(time.RFC3339),
		Path:      he.Path,
		Method:    he.Method,
		RequestID: he.RequestID,
	}
}

// ToResponseWithValidation converts an HTTPError to an HTTPErrorResponse with validation errors
func (he *HTTPError) ToResponseWithValidation(validationErrors []ValidationError) *HTTPErrorResponse {
	response := he.ToResponse()
	response.Error.Validation = validationErrors
	return response
}

// Common HTTP error constructors

// NewBadRequest creates a 400 Bad Request error
func NewBadRequest(message string) *HTTPError {
	return NewHTTPError(http.StatusBadRequest, message)
}

// NewBadRequestf creates a 400 Bad Request error with formatting
func NewBadRequestf(format string, args ...interface{}) *HTTPError {
	return NewHTTPErrorf(http.StatusBadRequest, format, args...)
}

// NewUnauthorized creates a 401 Unauthorized error
func NewUnauthorized(message string) *HTTPError {
	if message == "" {
		message = "Authentication required"
	}
	return NewHTTPError(http.StatusUnauthorized, message).
		WithHeader("WWW-Authenticate", "Bearer")
}

// NewForbidden creates a 403 Forbidden error
func NewForbidden(message string) *HTTPError {
	if message == "" {
		message = "Access denied"
	}
	return NewHTTPError(http.StatusForbidden, message)
}

// NewNotFound creates a 404 Not Found error
func NewNotFound(resource string) *HTTPError {
	message := "Resource not found"
	if resource != "" {
		message = fmt.Sprintf("%s not found", resource)
	}
	return NewHTTPError(http.StatusNotFound, message)
}

// NewMethodNotAllowed creates a 405 Method Not Allowed error
func NewMethodNotAllowed(method string, allowedMethods []string) *HTTPError {
	message := fmt.Sprintf("Method %s not allowed", method)
	err := NewHTTPError(http.StatusMethodNotAllowed, message)
	if len(allowedMethods) > 0 {
		err.WithHeader("Allow", strings.Join(allowedMethods, ", "))
	}
	return err
}

// NewConflict creates a 409 Conflict error
func NewConflict(message string) *HTTPError {
	if message == "" {
		message = "Resource conflict"
	}
	return NewHTTPError(http.StatusConflict, message)
}

// NewUnprocessableEntity creates a 422 Unprocessable Entity error
func NewUnprocessableEntity(message string) *HTTPError {
	if message == "" {
		message = "Validation failed"
	}
	return NewHTTPError(http.StatusUnprocessableEntity, message)
}

// NewTooManyRequests creates a 429 Too Many Requests error
func NewTooManyRequests(retryAfter int) *HTTPError {
	err := NewHTTPError(http.StatusTooManyRequests, "Rate limit exceeded")
	if retryAfter > 0 {
		err.WithHeader("Retry-After", strconv.Itoa(retryAfter))
	}
	return err
}

// NewInternalServerError creates a 500 Internal Server Error
func NewInternalServerError(message string) *HTTPError {
	if message == "" {
		message = "Internal server error"
	}
	return NewHTTPError(http.StatusInternalServerError, message)
}

// NewBadGateway creates a 502 Bad Gateway error
func NewBadGateway(service string) *HTTPError {
	message := "Bad gateway"
	if service != "" {
		message = fmt.Sprintf("Bad gateway: %s service unavailable", service)
	}
	return NewHTTPError(http.StatusBadGateway, message)
}

// NewServiceUnavailable creates a 503 Service Unavailable error
func NewServiceUnavailable(retryAfter int) *HTTPError {
	err := NewHTTPError(http.StatusServiceUnavailable, "Service temporarily unavailable")
	if retryAfter > 0 {
		err.WithHeader("Retry-After", strconv.Itoa(retryAfter))
	}
	return err
}

// NewGatewayTimeout creates a 504 Gateway Timeout error
func NewGatewayTimeout(service string) *HTTPError {
	message := "Gateway timeout"
	if service != "" {
		message = fmt.Sprintf("Gateway timeout: %s service did not respond", service)
	}
	return NewHTTPError(http.StatusGatewayTimeout, message)
}

// Validation error helpers

// NewValidationHTTPError creates an HTTP error for validation failures
func NewValidationHTTPError(validationErrors []ValidationError) *HTTPError {
	err := NewUnprocessableEntity("Validation failed")
	
	// Add validation errors to context
	if err.Err.context == nil {
		err.Err.context = make(map[string]interface{})
	}
	err.Err.context["validation_errors"] = validationErrors
	err.Err.context["validation_count"] = len(validationErrors)
	
	return err
}

// NewFieldValidationError creates a validation error for a specific field
func NewFieldValidationError(field, message, code, value string) ValidationError {
	return ValidationError{
		Field:   field,
		Message: message,
		Code:    code,
		Value:   value,
	}
}

// Utility functions

// getErrorTypeFromStatusCode maps HTTP status codes to error types
func getErrorTypeFromStatusCode(statusCode int) ErrorType {
	switch {
	case statusCode == http.StatusBadRequest:
		return ErrorTypeBadRequest
	case statusCode == http.StatusUnauthorized:
		return ErrorTypeAuthentication
	case statusCode == http.StatusForbidden:
		return ErrorTypeAuthorization
	case statusCode == http.StatusNotFound:
		return ErrorTypeNotFound
	case statusCode == http.StatusConflict:
		return ErrorTypeConflict
	case statusCode == http.StatusUnprocessableEntity:
		return ErrorTypeValidation
	case statusCode == http.StatusTooManyRequests:
		return ErrorTypeRateLimit
	case statusCode == http.StatusRequestTimeout:
		return ErrorTypeTimeout
	case statusCode >= 500:
		return ErrorTypeInternal
	case statusCode == http.StatusBadGateway || statusCode == http.StatusServiceUnavailable || statusCode == http.StatusGatewayTimeout:
		return ErrorTypeExternal
	default:
		return ErrorTypeInternal
	}
}

// getSeverityFromStatusCode maps HTTP status codes to severity levels
func getSeverityFromStatusCode(statusCode int) Severity {
	switch {
	case statusCode >= 500:
		return SeverityHigh
	case statusCode >= 400:
		return SeverityMedium
	default:
		return SeverityLow
	}
}

// IsHTTPError checks if an error is an HTTP error
func IsHTTPError(err error) bool {
	_, ok := err.(*HTTPError)
	return ok
}

// AsHTTPError converts an error to an HTTP error if possible
func AsHTTPError(err error) (*HTTPError, bool) {
	if httpErr, ok := err.(*HTTPError); ok {
		return httpErr, true
	}
	return nil, false
}

// GetHTTPStatusCode extracts the HTTP status code from an error
func GetHTTPStatusCode(err error) int {
	if httpErr, ok := AsHTTPError(err); ok {
		return httpErr.StatusCode
	}
	
	// Map custom error types to HTTP status codes
	if customErr, ok := err.(*Error); ok {
		switch customErr.Type() {
		case ErrorTypeValidation:
			return http.StatusUnprocessableEntity
		case ErrorTypeAuthentication:
			return http.StatusUnauthorized
		case ErrorTypeAuthorization:
			return http.StatusForbidden
		case ErrorTypeNotFound:
			return http.StatusNotFound
		case ErrorTypeConflict:
			return http.StatusConflict
		case ErrorTypeBadRequest:
			return http.StatusBadRequest
		case ErrorTypeTimeout:
			return http.StatusRequestTimeout
		case ErrorTypeRateLimit:
			return http.StatusTooManyRequests
		case ErrorTypeUnavailable:
			return http.StatusServiceUnavailable
		case ErrorTypeExternal:
			return http.StatusBadGateway
		default:
			return http.StatusInternalServerError
		}
	}
	
	return http.StatusInternalServerError
}

// ConvertToHTTPError converts any error to an HTTP error
func ConvertToHTTPError(err error) *HTTPError {
	if err == nil {
		return nil
	}
	
	if httpErr, ok := AsHTTPError(err); ok {
		return httpErr
	}
	
	statusCode := GetHTTPStatusCode(err)
	return NewHTTPErrorFromError(err, statusCode)
}

// HTTPErrorHandler provides middleware-style error handling
type HTTPErrorHandler struct {
	IncludeStackTrace bool
	IncludeContext    bool
	MaskInternalErrors bool
}

// NewHTTPErrorHandler creates a new HTTP error handler
func NewHTTPErrorHandler() *HTTPErrorHandler {
	return &HTTPErrorHandler{
		IncludeStackTrace:  false,
		IncludeContext:     true,
		MaskInternalErrors: true,
	}
}

// Handle processes an error and returns an appropriate HTTP error response
func (h *HTTPErrorHandler) Handle(err error) *HTTPErrorResponse {
	if err == nil {
		return nil
	}
	
	httpErr := ConvertToHTTPError(err)
	
	// Mask internal errors in production
	if h.MaskInternalErrors && httpErr.StatusCode >= 500 {
		httpErr.Err.message = "Internal server error"
		if !h.IncludeContext {
			httpErr.Err.context = nil
		}
	}
	
	response := httpErr.ToResponse()
	
	// Include stack trace if requested
	if h.IncludeStackTrace && httpErr.Err.stackTrace != nil {
		if response.Error.Context == nil {
			response.Error.Context = make(map[string]interface{})
		}
		response.Error.Context["stack_trace"] = httpErr.Err.stackTrace
	}
	
	return response
}

// HandleWithValidation processes an error with validation details
func (h *HTTPErrorHandler) HandleWithValidation(err error, validationErrors []ValidationError) *HTTPErrorResponse {
	if err == nil && len(validationErrors) == 0 {
		return nil
	}
	
	if len(validationErrors) > 0 {
		httpErr := NewValidationHTTPError(validationErrors)
		return h.Handle(httpErr)
	}
	
	return h.Handle(err)
}