package response

import (
	"time"
)

// SuccessResponse represents a standardized success response structure
type SuccessResponse struct {
	// Success flag (always true for success responses)
	Success bool `json:"success" example:"true"`
	// Human-readable success message
	Message string `json:"message" example:"Operation completed successfully"`
	// Response data
	Data interface{} `json:"data,omitempty"`
	// Timestamp when the response was generated
	Timestamp time.Time `json:"timestamp" example:"2024-01-15T10:30:00Z"`
	// Request ID for tracking
	RequestID string `json:"request_id,omitempty" example:"req_123456789"`
	// Correlation ID for distributed tracing
	CorrelationID string `json:"correlation_id,omitempty" example:"corr_987654321"`
	// HTTP status code
	StatusCode int `json:"status_code" example:"200"`
	// Path where the success occurred
	Path string `json:"path,omitempty" example:"/api/v1/users"`
	// Method that succeeded
	Method string `json:"method,omitempty" example:"POST"`
	// Additional response metadata
	Metadata map[string]interface{} `json:"metadata,omitempty"`
	// Processing duration
	ProcessingTime string `json:"processing_time,omitempty" example:"125ms"`
	// API version
	Version string `json:"version,omitempty" example:"v1"`
}

// NewSuccessResponse creates a new success response
func NewSuccessResponse(message string, data interface{}) *SuccessResponse {
	return &SuccessResponse{
		Success:   true,
		Message:   message,
		Data:      data,
		Timestamp: time.Now(),
	}
}

// WithRequestID sets the request ID
func (s *SuccessResponse) WithRequestID(requestID string) *SuccessResponse {
	s.RequestID = requestID
	return s
}

// WithCorrelationID sets the correlation ID
func (s *SuccessResponse) WithCorrelationID(correlationID string) *SuccessResponse {
	s.CorrelationID = correlationID
	return s
}

// WithStatusCode sets the HTTP status code
func (s *SuccessResponse) WithStatusCode(statusCode int) *SuccessResponse {
	s.StatusCode = statusCode
	return s
}

// WithPath sets the request path
func (s *SuccessResponse) WithPath(path string) *SuccessResponse {
	s.Path = path
	return s
}

// WithMethod sets the HTTP method
func (s *SuccessResponse) WithMethod(method string) *SuccessResponse {
	s.Method = method
	return s
}

// WithMetadata sets additional metadata
func (s *SuccessResponse) WithMetadata(metadata map[string]interface{}) *SuccessResponse {
	s.Metadata = metadata
	return s
}

// WithProcessingTime sets the processing time
func (s *SuccessResponse) WithProcessingTime(processingTime string) *SuccessResponse {
	s.ProcessingTime = processingTime
	return s
}

// WithVersion sets the API version
func (s *SuccessResponse) WithVersion(version string) *SuccessResponse {
	s.Version = version
	return s
}

// AddMetadata adds a single metadata key-value pair
func (s *SuccessResponse) AddMetadata(key string, value interface{}) *SuccessResponse {
	if s.Metadata == nil {
		s.Metadata = make(map[string]interface{})
	}
	s.Metadata[key] = value
	return s
}