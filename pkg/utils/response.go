package utils

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"
)

// APIResponse represents a standard API response structure
type APIResponse struct {
	Success   bool        `json:"success"`
	Message   string      `json:"message,omitempty"`
	Data      interface{} `json:"data,omitempty"`
	Error     *ErrorInfo  `json:"error,omitempty"`
	Meta      *MetaInfo   `json:"meta,omitempty"`
	Timestamp time.Time   `json:"timestamp"`
}

// ErrorInfo represents error information in API response
type ErrorInfo struct {
	Code    string                 `json:"code"`
	Message string                 `json:"message"`
	Details map[string]interface{} `json:"details,omitempty"`
	Field   string                 `json:"field,omitempty"`
}

// MetaInfo represents metadata in API response
type MetaInfo struct {
	RequestID   string                 `json:"request_id,omitempty"`
	Version     string                 `json:"version,omitempty"`
	ProcessTime string                 `json:"process_time,omitempty"`
	Extra       map[string]interface{} `json:"extra,omitempty"`
}

// ValidationError represents field validation errors
type ValidationError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
	Value   interface{} `json:"value,omitempty"`
}

// ValidationErrorResponse represents validation error response
type ValidationErrorResponse struct {
	Success bool              `json:"success"`
	Message string            `json:"message"`
	Errors  []ValidationError `json:"errors"`
	Timestamp time.Time       `json:"timestamp"`
}

// ResponseWriter provides methods for writing standardized API responses
type ResponseWriter struct {
	writer    http.ResponseWriter
	requestID string
	version   string
	startTime time.Time
}

// NewResponseWriter creates a new response writer
func NewResponseWriter(w http.ResponseWriter, requestID, version string) *ResponseWriter {
	return &ResponseWriter{
		writer:    w,
		requestID: requestID,
		version:   version,
		startTime: time.Now(),
	}
}

// Success writes a successful response
func (rw *ResponseWriter) Success(data interface{}, message string) {
	rw.WriteJSON(http.StatusOK, &APIResponse{
		Success:   true,
		Message:   message,
		Data:      data,
		Meta:      rw.buildMeta(),
		Timestamp: time.Now(),
	})
}

// Created writes a created response (201)
func (rw *ResponseWriter) Created(data interface{}, message string) {
	rw.WriteJSON(http.StatusCreated, &APIResponse{
		Success:   true,
		Message:   message,
		Data:      data,
		Meta:      rw.buildMeta(),
		Timestamp: time.Now(),
	})
}

// NoContent writes a no content response (204)
func (rw *ResponseWriter) NoContent() {
	rw.writer.Header().Set("Content-Type", "application/json")
	rw.writer.WriteHeader(http.StatusNoContent)
}

// Error writes an error response
func (rw *ResponseWriter) Error(statusCode int, code, message string, details map[string]interface{}) {
	errorInfo := &ErrorInfo{
		Code:    code,
		Message: message,
		Details: details,
	}
	
	rw.WriteJSON(statusCode, &APIResponse{
		Success:   false,
		Message:   message,
		Error:     errorInfo,
		Meta:      rw.buildMeta(),
		Timestamp: time.Now(),
	})
}

// BadRequest writes a bad request error (400)
func (rw *ResponseWriter) BadRequest(message string, details map[string]interface{}) {
	rw.Error(http.StatusBadRequest, "BAD_REQUEST", message, details)
}

// Unauthorized writes an unauthorized error (401)
func (rw *ResponseWriter) Unauthorized(message string) {
	if message == "" {
		message = "Authentication required"
	}
	rw.Error(http.StatusUnauthorized, "UNAUTHORIZED", message, nil)
}

// Forbidden writes a forbidden error (403)
func (rw *ResponseWriter) Forbidden(message string) {
	if message == "" {
		message = "Access forbidden"
	}
	rw.Error(http.StatusForbidden, "FORBIDDEN", message, nil)
}

// NotFound writes a not found error (404)
func (rw *ResponseWriter) NotFound(resource string) {
	message := "Resource not found"
	if resource != "" {
		message = fmt.Sprintf("%s not found", resource)
	}
	rw.Error(http.StatusNotFound, "NOT_FOUND", message, nil)
}

// Conflict writes a conflict error (409)
func (rw *ResponseWriter) Conflict(message string, details map[string]interface{}) {
	if message == "" {
		message = "Resource conflict"
	}
	rw.Error(http.StatusConflict, "CONFLICT", message, details)
}

// UnprocessableEntity writes an unprocessable entity error (422)
func (rw *ResponseWriter) UnprocessableEntity(message string, details map[string]interface{}) {
	if message == "" {
		message = "Unprocessable entity"
	}
	rw.Error(http.StatusUnprocessableEntity, "UNPROCESSABLE_ENTITY", message, details)
}

// TooManyRequests writes a too many requests error (429)
func (rw *ResponseWriter) TooManyRequests(message string) {
	if message == "" {
		message = "Too many requests"
	}
	rw.Error(http.StatusTooManyRequests, "TOO_MANY_REQUESTS", message, nil)
}

// InternalServerError writes an internal server error (500)
func (rw *ResponseWriter) InternalServerError(message string) {
	if message == "" {
		message = "Internal server error"
	}
	rw.Error(http.StatusInternalServerError, "INTERNAL_SERVER_ERROR", message, nil)
}

// ServiceUnavailable writes a service unavailable error (503)
func (rw *ResponseWriter) ServiceUnavailable(message string) {
	if message == "" {
		message = "Service unavailable"
	}
	rw.Error(http.StatusServiceUnavailable, "SERVICE_UNAVAILABLE", message, nil)
}

// ValidationErrors writes validation errors response (422)
func (rw *ResponseWriter) ValidationErrors(errors []ValidationError) {
	rw.WriteJSON(http.StatusUnprocessableEntity, &ValidationErrorResponse{
		Success:   false,
		Message:   "Validation failed",
		Errors:    errors,
		Timestamp: time.Now(),
	})
}

// Paginated writes a paginated response
func (rw *ResponseWriter) Paginated(data interface{}, pagination *PaginationResponse, message string) {
	response := &PaginatedResponse{
		Data:       data,
		Pagination: pagination,
		Meta:       map[string]interface{}{
			"request_id":   rw.requestID,
			"version":      rw.version,
			"process_time": rw.getProcessTime(),
		},
	}
	
	rw.WriteJSON(http.StatusOK, response)
}

// WriteJSON writes JSON response with proper headers
func (rw *ResponseWriter) WriteJSON(statusCode int, data interface{}) {
	rw.writer.Header().Set("Content-Type", "application/json")
	rw.writer.Header().Set("X-Content-Type-Options", "nosniff")
	rw.writer.WriteHeader(statusCode)
	
	encoder := json.NewEncoder(rw.writer)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(data); err != nil {
		// Fallback error response
		http.Error(rw.writer, "Internal Server Error", http.StatusInternalServerError)
	}
}

// buildMeta builds metadata for response
func (rw *ResponseWriter) buildMeta() *MetaInfo {
	return &MetaInfo{
		RequestID:   rw.requestID,
		Version:     rw.version,
		ProcessTime: rw.getProcessTime(),
	}
}

// getProcessTime calculates processing time
func (rw *ResponseWriter) getProcessTime() string {
	duration := time.Since(rw.startTime)
	return fmt.Sprintf("%.2fms", float64(duration.Nanoseconds())/1e6)
}

// Static helper functions for simple responses

// WriteSuccessResponse writes a success response to http.ResponseWriter
func WriteSuccessResponse(w http.ResponseWriter, data interface{}, message string) {
	response := &APIResponse{
		Success:   true,
		Message:   message,
		Data:      data,
		Timestamp: time.Now(),
	}
	
	writeJSONResponse(w, http.StatusOK, response)
}

// WriteErrorResponse writes an error response to http.ResponseWriter
func WriteErrorResponse(w http.ResponseWriter, statusCode int, code, message string, details map[string]interface{}) {
	errorInfo := &ErrorInfo{
		Code:    code,
		Message: message,
		Details: details,
	}
	
	response := &APIResponse{
		Success:   false,
		Message:   message,
		Error:     errorInfo,
		Timestamp: time.Now(),
	}
	
	writeJSONResponse(w, statusCode, response)
}

// WriteBadRequestResponse writes a bad request response
func WriteBadRequestResponse(w http.ResponseWriter, message string, details map[string]interface{}) {
	WriteErrorResponse(w, http.StatusBadRequest, "BAD_REQUEST", message, details)
}

// WriteUnauthorizedResponse writes an unauthorized response
func WriteUnauthorizedResponse(w http.ResponseWriter, message string) {
	if message == "" {
		message = "Authentication required"
	}
	WriteErrorResponse(w, http.StatusUnauthorized, "UNAUTHORIZED", message, nil)
}

// WriteForbiddenResponse writes a forbidden response
func WriteForbiddenResponse(w http.ResponseWriter, message string) {
	if message == "" {
		message = "Access forbidden"
	}
	WriteErrorResponse(w, http.StatusForbidden, "FORBIDDEN", message, nil)
}

// WriteNotFoundResponse writes a not found response
func WriteNotFoundResponse(w http.ResponseWriter, resource string) {
	message := "Resource not found"
	if resource != "" {
		message = fmt.Sprintf("%s not found", resource)
	}
	WriteErrorResponse(w, http.StatusNotFound, "NOT_FOUND", message, nil)
}

// WriteInternalServerErrorResponse writes an internal server error response
func WriteInternalServerErrorResponse(w http.ResponseWriter, message string) {
	if message == "" {
		message = "Internal server error"
	}
	WriteErrorResponse(w, http.StatusInternalServerError, "INTERNAL_SERVER_ERROR", message, nil)
}

// WriteValidationErrorResponse writes validation errors response
func WriteValidationErrorResponse(w http.ResponseWriter, errors []ValidationError) {
	response := &ValidationErrorResponse{
		Success:   false,
		Message:   "Validation failed",
		Errors:    errors,
		Timestamp: time.Now(),
	}
	
	writeJSONResponse(w, http.StatusUnprocessableEntity, response)
}

// WritePaginatedResponse writes a paginated response
func WritePaginatedResponse(w http.ResponseWriter, data interface{}, pagination *PaginationResponse) {
	response := &PaginatedResponse{
		Data:       data,
		Pagination: pagination,
	}
	
	writeJSONResponse(w, http.StatusOK, response)
}

// writeJSONResponse is a helper function to write JSON responses
func writeJSONResponse(w http.ResponseWriter, statusCode int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(statusCode)
	
	encoder := json.NewEncoder(w)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(data); err != nil {
		// Fallback error response
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
	}
}

// Response builder pattern

// ResponseBuilder provides a fluent interface for building responses
type ResponseBuilder struct {
	response *APIResponse
	status   int
}

// NewResponseBuilder creates a new response builder
func NewResponseBuilder() *ResponseBuilder {
	return &ResponseBuilder{
		response: &APIResponse{
			Timestamp: time.Now(),
		},
		status: http.StatusOK,
	}
}

// Success sets the response as successful
func (rb *ResponseBuilder) Success() *ResponseBuilder {
	rb.response.Success = true
	return rb
}

// Error sets the response as error
func (rb *ResponseBuilder) Error() *ResponseBuilder {
	rb.response.Success = false
	return rb
}

// WithMessage sets the response message
func (rb *ResponseBuilder) WithMessage(message string) *ResponseBuilder {
	rb.response.Message = message
	return rb
}

// WithData sets the response data
func (rb *ResponseBuilder) WithData(data interface{}) *ResponseBuilder {
	rb.response.Data = data
	return rb
}

// WithError sets the error information
func (rb *ResponseBuilder) WithError(code, message string, details map[string]interface{}) *ResponseBuilder {
	rb.response.Error = &ErrorInfo{
		Code:    code,
		Message: message,
		Details: details,
	}
	return rb
}

// WithMeta sets the metadata
func (rb *ResponseBuilder) WithMeta(meta *MetaInfo) *ResponseBuilder {
	rb.response.Meta = meta
	return rb
}

// WithStatus sets the HTTP status code
func (rb *ResponseBuilder) WithStatus(status int) *ResponseBuilder {
	rb.status = status
	return rb
}

// Build returns the built response and status code
func (rb *ResponseBuilder) Build() (*APIResponse, int) {
	return rb.response, rb.status
}

// WriteTo writes the response to http.ResponseWriter
func (rb *ResponseBuilder) WriteTo(w http.ResponseWriter) {
	writeJSONResponse(w, rb.status, rb.response)
}

// Health check response helpers

// HealthStatus represents health check status
type HealthStatus string

const (
	HealthStatusHealthy   HealthStatus = "healthy"
	HealthStatusUnhealthy HealthStatus = "unhealthy"
	HealthStatusDegraded  HealthStatus = "degraded"
)

// HealthResponse represents health check response
type HealthResponse struct {
	Status    HealthStatus           `json:"status"`
	Timestamp time.Time             `json:"timestamp"`
	Version   string                 `json:"version,omitempty"`
	Uptime    string                 `json:"uptime,omitempty"`
	Checks    map[string]interface{} `json:"checks,omitempty"`
}

// WriteHealthResponse writes a health check response
func WriteHealthResponse(w http.ResponseWriter, status HealthStatus, version, uptime string, checks map[string]interface{}) {
	response := &HealthResponse{
		Status:    status,
		Timestamp: time.Now(),
		Version:   version,
		Uptime:    uptime,
		Checks:    checks,
	}
	
	statusCode := http.StatusOK
	if status != HealthStatusHealthy {
		statusCode = http.StatusServiceUnavailable
	}
	
	writeJSONResponse(w, statusCode, response)
}

// JoinStrings joins a slice of strings with a separator
func JoinStrings(strings []string, separator string) string {
	if len(strings) == 0 {
		return ""
	}
	result := strings[0]
	for i := 1; i < len(strings); i++ {
		result += separator + strings[i]
	}
	return result
}

// IsValidationError checks if an error is a validation error
func IsValidationError(err error) bool {
	if err == nil {
		return false
	}
	// Check error message patterns
	errorMsg := err.Error()
	return strings.Contains(errorMsg, "validation") || 
		   strings.Contains(errorMsg, "invalid") ||
		   strings.Contains(errorMsg, "required")
}

// ExtractValidationErrors extracts validation errors from an error
func ExtractValidationErrors(err error) []ValidationError {
	if err == nil {
		return nil
	}
	
	// Return a generic validation error
	return []ValidationError{
		{
			Field:   "general",
			Message: err.Error(),
		},
	}
}

// IsNotFoundError checks if an error is a not found error
func IsNotFoundError(err error) bool {
	if err == nil {
		return false
	}
	errorMsg := strings.ToLower(err.Error())
	return strings.Contains(errorMsg, "not found") ||
		   strings.Contains(errorMsg, "does not exist") ||
		   strings.Contains(errorMsg, "missing")
}

// IsUnauthorizedError checks if an error is an unauthorized error
func IsUnauthorizedError(err error) bool {
	if err == nil {
		return false
	}
	errorMsg := strings.ToLower(err.Error())
	return strings.Contains(errorMsg, "unauthorized") ||
		   strings.Contains(errorMsg, "authentication") ||
		   strings.Contains(errorMsg, "invalid credentials")
}

// IsForbiddenError checks if an error is a forbidden error
func IsForbiddenError(err error) bool {
	if err == nil {
		return false
	}
	errorMsg := strings.ToLower(err.Error())
	return strings.Contains(errorMsg, "forbidden") ||
		   strings.Contains(errorMsg, "access denied") ||
		   strings.Contains(errorMsg, "permission denied") ||
		   strings.Contains(errorMsg, "insufficient privileges")
}

// IsConflictError checks if an error is a conflict error
func IsConflictError(err error) bool {
	if err == nil {
		return false
	}
	errorMsg := strings.ToLower(err.Error())
	return strings.Contains(errorMsg, "conflict") ||
		   strings.Contains(errorMsg, "already exists") ||
		   strings.Contains(errorMsg, "duplicate") ||
		   strings.Contains(errorMsg, "unique constraint")
}