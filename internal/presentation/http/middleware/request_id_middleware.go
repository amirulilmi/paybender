package middleware

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-devlab-boilerplate/pkg/logger"
	"github.com/golang-devlab-boilerplate/pkg/metrics"
)

// RequestIDMiddleware handles request ID generation and propagation
type RequestIDMiddleware struct {
	config  *RequestIDConfig
	logger  logger.Logger
	metrics metrics.Metrics
}

// RequestIDConfig defines request ID middleware configuration
type RequestIDConfig struct {
	// Header name for request ID
	HeaderName string
	// Response header name for request ID
	ResponseHeaderName string
	// Context key for request ID
	ContextKey string
	// Generator function for request ID
	Generator RequestIDGenerator
	// Enable request ID validation
	ValidateRequestID bool
	// Maximum length for request ID
	MaxLength int
	// Minimum length for request ID
	MinLength int
	// Allow external request IDs
	AllowExternal bool
	// Prefix for generated request IDs
	Prefix string
	// Include timestamp in request ID
	IncludeTimestamp bool
	// Include node identifier
	IncludeNodeID bool
	// Node identifier
	NodeID string
}

// RequestIDGenerator defines the function signature for request ID generation
type RequestIDGenerator func() string

// RequestIDInfo contains request ID information
type RequestIDInfo struct {
	ID        string    `json:"id"`
	Generated bool      `json:"generated"`
	Source    string    `json:"source"`
	Timestamp time.Time `json:"timestamp"`
	NodeID    string    `json:"node_id,omitempty"`
}

// DefaultRequestIDConfig returns default request ID configuration
func DefaultRequestIDConfig() *RequestIDConfig {
	return &RequestIDConfig{
		HeaderName:         "X-Request-ID",
		ResponseHeaderName: "X-Request-ID",
		ContextKey:         "request_id",
		Generator:          UUIDGenerator,
		ValidateRequestID:  true,
		MaxLength:          128,
		MinLength:          8,
		AllowExternal:      true,
		Prefix:             "",
		IncludeTimestamp:   false,
		IncludeNodeID:      false,
		NodeID:             "",
	}
}

// DevelopmentRequestIDConfig returns development request ID configuration
func DevelopmentRequestIDConfig() *RequestIDConfig {
	config := DefaultRequestIDConfig()
	config.Prefix = "dev-"
	config.IncludeTimestamp = true
	config.Generator = TimestampUUIDGenerator
	return config
}

// ProductionRequestIDConfig returns production request ID configuration
func ProductionRequestIDConfig() *RequestIDConfig {
	config := DefaultRequestIDConfig()
	config.Prefix = "prod-"
	config.IncludeNodeID = true
	config.Generator = SecureUUIDGenerator
	return config
}

// TracingRequestIDConfig returns tracing-optimized request ID configuration
func TracingRequestIDConfig() *RequestIDConfig {
	config := DefaultRequestIDConfig()
	config.HeaderName = "X-Trace-ID"
	config.ResponseHeaderName = "X-Trace-ID"
	config.ContextKey = "trace_id"
	config.Generator = TraceIDGenerator
	config.IncludeTimestamp = true
	config.IncludeNodeID = true
	return config
}

// UUIDGenerator generates a standard UUID v4
func UUIDGenerator() string {
	b := make([]byte, 16)
	_, err := rand.Read(b)
	if err != nil {
		return fmt.Sprintf("%d", time.Now().UnixNano())
	}

	// Set version (4) and variant bits
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80

	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}

// SecureUUIDGenerator generates a cryptographically secure UUID
func SecureUUIDGenerator() string {
	b := make([]byte, 32)
	_, err := rand.Read(b)
	if err != nil {
		return UUIDGenerator()
	}
	return hex.EncodeToString(b)
}

// TimestampUUIDGenerator generates a UUID with timestamp prefix
func TimestampUUIDGenerator() string {
	timestamp := time.Now().Unix()
	uuid := UUIDGenerator()
	return fmt.Sprintf("%d-%s", timestamp, uuid)
}

// TraceIDGenerator generates a trace ID compatible with distributed tracing
func TraceIDGenerator() string {
	b := make([]byte, 16)
	_, err := rand.Read(b)
	if err != nil {
		return fmt.Sprintf("%016x%016x", time.Now().UnixNano(), time.Now().UnixNano())
	}
	return hex.EncodeToString(b)
}

// ShortIDGenerator generates a short alphanumeric ID
func ShortIDGenerator() string {
	b := make([]byte, 8)
	_, err := rand.Read(b)
	if err != nil {
		return fmt.Sprintf("%d", time.Now().UnixNano())
	}
	return hex.EncodeToString(b)
}

// NewRequestIDMiddleware creates a new request ID middleware instance
func NewRequestIDMiddleware(config *RequestIDConfig, logger logger.Logger, metrics metrics.Metrics) *RequestIDMiddleware {
	if config == nil {
		config = DefaultRequestIDConfig()
	}

	// Set default node ID if not provided and needed
	if config.IncludeNodeID && config.NodeID == "" {
		config.NodeID = generateNodeID()
	}

	return &RequestIDMiddleware{
		config:  config,
		logger:  logger,
		metrics: metrics,
	}
}

// RequestID returns the request ID middleware handler
func (m *RequestIDMiddleware) RequestID() gin.HandlerFunc {
	return func(c *gin.Context) {
		var requestID string
		var generated bool
		var source string

		// Try to get request ID from header
		if m.config.AllowExternal {
			requestID = c.GetHeader(m.config.HeaderName)
			if requestID != "" {
				if m.isValidRequestID(requestID) {
					source = "external"
				} else {
					m.logger.Warn("Invalid external request ID received", logger.Fields{
						"request_id": requestID,
						"reason":     "validation_failed",
					})
					requestID = ""
				}
			}
		}

		// Generate new request ID if not provided or invalid
		if requestID == "" {
			requestID = m.generateRequestID()
			generated = true
			source = "generated"
		}

		// Create request ID info
		requestIDInfo := &RequestIDInfo{
			ID:        requestID,
			Generated: generated,
			Source:    source,
			Timestamp: time.Now(),
			NodeID:    m.config.NodeID,
		}

		// Set request ID in context
		ctx := context.WithValue(c.Request.Context(), m.config.ContextKey, requestID)
		ctx = context.WithValue(ctx, "request_id_info", requestIDInfo)
		c.Request = c.Request.WithContext(ctx)

		// Set request ID in Gin context for easy access
		c.Set(m.config.ContextKey, requestID)
		c.Set("request_id_info", requestIDInfo)

		// Set response header
		c.Header(m.config.ResponseHeaderName, requestID)

		// Add to logger context if logger supports it
		if contextLogger, ok := m.logger.(interface {
			WithField(string, interface{}) logger.Logger
		}); ok {
			contextLogger.WithField("request_id", requestID)
		}

		// Record metrics
		m.recordMetrics(source, generated)

		// Continue processing
		c.Next()
	}
}

// generateRequestID generates a new request ID based on configuration
func (m *RequestIDMiddleware) generateRequestID() string {
	var requestID string

	// Generate base ID
	if m.config.Generator != nil {
		requestID = m.config.Generator()
	} else {
		requestID = UUIDGenerator()
	}

	// Add prefix if configured
	if m.config.Prefix != "" {
		requestID = m.config.Prefix + requestID
	}

	// Add timestamp if configured
	if m.config.IncludeTimestamp {
		timestamp := time.Now().Unix()
		requestID = fmt.Sprintf("%d-%s", timestamp, requestID)
	}

	// Add node ID if configured
	if m.config.IncludeNodeID && m.config.NodeID != "" {
		requestID = fmt.Sprintf("%s-%s", m.config.NodeID, requestID)
	}

	return requestID
}

// isValidRequestID validates a request ID
func (m *RequestIDMiddleware) isValidRequestID(requestID string) bool {
	if !m.config.ValidateRequestID {
		return true
	}

	// Check length
	if len(requestID) < m.config.MinLength || len(requestID) > m.config.MaxLength {
		return false
	}

	// Check for valid characters (alphanumeric, hyphens, underscores)
	for _, char := range requestID {
		if !((char >= 'a' && char <= 'z') ||
			(char >= 'A' && char <= 'Z') ||
			(char >= '0' && char <= '9') ||
			char == '-' || char == '_') {
			return false
		}
	}

	return true
}

// generateNodeID generates a unique node identifier
func generateNodeID() string {
	b := make([]byte, 4)
	_, err := rand.Read(b)
	if err != nil {
		return "node"
	}
	return fmt.Sprintf("node-%s", hex.EncodeToString(b))
}

// recordMetrics records request ID metrics
func (m *RequestIDMiddleware) recordMetrics(source string, generated bool) {
	if m.metrics != nil {
		status := "200"
		if generated {
			status = "201" // Indicate generation
		}

		m.metrics.RecordHTTPRequest(
			"REQUEST_ID",
			source,
			status,
			0, // duration not applicable
			0, // request size not applicable
			0, // response size not applicable
		)
	}
}

// GetRequestID extracts request ID from Gin context
func GetRequestID(c *gin.Context) string {
	if requestID, exists := c.Get("request_id"); exists {
		if id, ok := requestID.(string); ok {
			return id
		}
	}
	return ""
}

// GetRequestIDInfo extracts request ID info from Gin context
func GetRequestIDInfo(c *gin.Context) *RequestIDInfo {
	if info, exists := c.Get("request_id_info"); exists {
		if requestIDInfo, ok := info.(*RequestIDInfo); ok {
			return requestIDInfo
		}
	}
	return nil
}

// GetRequestIDFromContext extracts request ID from context
func GetRequestIDFromContext(ctx context.Context, key string) string {
	if key == "" {
		key = "request_id"
	}
	if requestID := ctx.Value(key); requestID != nil {
		if id, ok := requestID.(string); ok {
			return id
		}
	}
	return ""
}

// NewDefaultRequestIDMiddleware creates request ID middleware with default config
func NewDefaultRequestIDMiddleware(logger logger.Logger, metrics metrics.Metrics) *RequestIDMiddleware {
	return NewRequestIDMiddleware(DefaultRequestIDConfig(), logger, metrics)
}

// NewDevelopmentRequestIDMiddleware creates request ID middleware with development config
func NewDevelopmentRequestIDMiddleware(logger logger.Logger, metrics metrics.Metrics) *RequestIDMiddleware {
	return NewRequestIDMiddleware(DevelopmentRequestIDConfig(), logger, metrics)
}

// NewProductionRequestIDMiddleware creates request ID middleware with production config
func NewProductionRequestIDMiddleware(logger logger.Logger, metrics metrics.Metrics) *RequestIDMiddleware {
	return NewRequestIDMiddleware(ProductionRequestIDConfig(), logger, metrics)
}

// NewTracingRequestIDMiddleware creates request ID middleware with tracing config
func NewTracingRequestIDMiddleware(logger logger.Logger, metrics metrics.Metrics) *RequestIDMiddleware {
	return NewRequestIDMiddleware(TracingRequestIDConfig(), logger, metrics)
}
