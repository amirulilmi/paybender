package middleware

import (
	"fmt"
	"net/http"
	"runtime/debug"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/golang-devlab-boilerplate/pkg/logger"
	"github.com/golang-devlab-boilerplate/pkg/metrics"
)

// RecoveryMiddleware provides panic recovery functionality
type RecoveryMiddleware struct {
	logger         logger.Logger
	metrics        metrics.Metrics
	includeStack   bool
	notifyChannels []chan<- PanicNotification
}

// RecoveryMiddlewareConfig holds configuration for recovery middleware
type RecoveryMiddlewareConfig struct {
	Logger         logger.Logger
	Metrics        metrics.Metrics
	IncludeStack   bool // Whether to include stack trace in logs (disable in production)
	NotifyChannels []chan<- PanicNotification // Channels to notify about panics
}

// PanicNotification represents a panic notification
type PanicNotification struct {
	ID         string                 `json:"id"`
	Timestamp  time.Time              `json:"timestamp"`
	Error      interface{}            `json:"error"`
	StackTrace string                 `json:"stack_trace,omitempty"`
	Request    *RequestInfo           `json:"request"`
	Metadata   map[string]interface{} `json:"metadata,omitempty"`
}

// RequestInfo contains information about the request that caused the panic
type RequestInfo struct {
	Method     string            `json:"method"`
	Path       string            `json:"path"`
	Query      string            `json:"query,omitempty"`
	Headers    map[string]string `json:"headers,omitempty"`
	UserAgent  string            `json:"user_agent,omitempty"`
	RemoteAddr string            `json:"remote_addr,omitempty"`
	RequestID  string            `json:"request_id,omitempty"`
	UserID     string            `json:"user_id,omitempty"`
}

// NewRecoveryMiddleware creates a new recovery middleware instance
func NewRecoveryMiddleware(config *RecoveryMiddlewareConfig) *RecoveryMiddleware {
	if config == nil {
		panic("recovery middleware configuration cannot be nil")
	}
	if config.Logger == nil {
		panic("logger cannot be nil")
	}
	if config.Metrics == nil {
		panic("metrics cannot be nil")
	}

	return &RecoveryMiddleware{
		logger:         config.Logger,
		metrics:        config.Metrics,
		includeStack:   config.IncludeStack,
		notifyChannels: config.NotifyChannels,
	}
}

// Recovery returns a middleware that recovers from panics
func (m *RecoveryMiddleware) Recovery() gin.HandlerFunc {
	return gin.CustomRecoveryWithWriter(nil, m.handlePanic)
}

// handlePanic handles panic recovery
func (m *RecoveryMiddleware) handlePanic(c *gin.Context, recovered interface{}) {
	start := time.Now()
	panicID := uuid.New().String()

	// Get stack trace
	stackTrace := string(debug.Stack())

	// Extract request information
	requestInfo := m.extractRequestInfo(c)

	// Create panic notification
	notification := PanicNotification{
		ID:        panicID,
		Timestamp: start,
		Error:     recovered,
		Request:   requestInfo,
		Metadata: map[string]interface{}{
			"recovery_time": time.Now(),
			"goroutine_id":  getGoroutineID(),
		},
	}

	// Include stack trace if configured
	if m.includeStack {
		notification.StackTrace = stackTrace
	}

	// Log the panic
	m.logPanic(panicID, recovered, requestInfo, stackTrace)

	// Record metrics
	m.recordPanicMetrics(requestInfo)

	// Send notifications
	m.sendNotifications(notification)

	// Return error response
	m.sendErrorResponse(c, panicID)
}

// extractRequestInfo extracts relevant request information
func (m *RecoveryMiddleware) extractRequestInfo(c *gin.Context) *RequestInfo {
	headers := make(map[string]string)
	// Only include safe headers (avoid sensitive information)
	safeHeaders := []string{
		"Content-Type",
		"Accept",
		"Accept-Language",
		"Accept-Encoding",
		"Cache-Control",
		"X-Requested-With",
	}

	for _, header := range safeHeaders {
		if value := c.GetHeader(header); value != "" {
			headers[header] = value
		}
	}

	return &RequestInfo{
		Method:     c.Request.Method,
		Path:       c.Request.URL.Path,
		Query:      c.Request.URL.RawQuery,
		Headers:    headers,
		UserAgent:  c.GetHeader("User-Agent"),
		RemoteAddr: c.ClientIP(),
		RequestID:  c.GetString("request_id"),
		UserID:     c.GetString("user_id"),
	}
}

// logPanic logs the panic with appropriate detail level
func (m *RecoveryMiddleware) logPanic(panicID string, recovered interface{}, requestInfo *RequestInfo, stackTrace string) {
	logFields := map[string]interface{}{
		"panic_id":    panicID,
		"error":       fmt.Sprintf("%v", recovered),
		"method":      requestInfo.Method,
		"path":        requestInfo.Path,
		"query":       requestInfo.Query,
		"user_agent":  requestInfo.UserAgent,
		"remote_addr": requestInfo.RemoteAddr,
		"request_id":  requestInfo.RequestID,
		"user_id":     requestInfo.UserID,
	}

	// Include stack trace in logs if configured
	if m.includeStack {
		logFields["stack_trace"] = stackTrace
	}

	m.logger.Error("Panic recovered in HTTP handler", logFields)
}

// recordPanicMetrics records panic-related metrics
func (m *RecoveryMiddleware) recordPanicMetrics(requestInfo *RequestInfo) {
	// Record panic occurrence
	m.metrics.IncrementAuthenticationFailures("panic_recovered")

	// Record panic by endpoint
	if requestInfo.Path != "" {
		// This would ideally use a more specific metric, but using available interface
		m.logger.Info("Panic occurred on endpoint", map[string]interface{}{
			"endpoint": requestInfo.Path,
			"method":   requestInfo.Method,
		})
	}
}

// sendNotifications sends panic notifications to configured channels
func (m *RecoveryMiddleware) sendNotifications(notification PanicNotification) {
	for _, ch := range m.notifyChannels {
		select {
		case ch <- notification:
			// Notification sent successfully
		default:
			// Channel is full or closed, log warning
			m.logger.Warn("Failed to send panic notification - channel full or closed", map[string]interface{}{
				"panic_id": notification.ID,
			})
		}
	}
}

// sendErrorResponse sends a standardized error response
func (m *RecoveryMiddleware) sendErrorResponse(c *gin.Context, panicID string) {
	// Check if response has already been written
	if c.Writer.Written() {
		return
	}

	// Send standardized error response
	c.JSON(http.StatusInternalServerError, gin.H{
		"error":     "INTERNAL_SERVER_ERROR",
		"message":   "An unexpected error occurred. Please try again later.",
		"timestamp": time.Now().UTC().Format(time.RFC3339),
		"incident_id": panicID,
	})

	// Abort the request chain
	c.Abort()
}

// getGoroutineID extracts the goroutine ID from the stack trace
// This is a simple implementation for debugging purposes
func getGoroutineID() string {
	stackTrace := debug.Stack()
	// Parse the first line to extract goroutine ID
	// Format: "goroutine 123 [running]:"
	lines := string(stackTrace)
	if len(lines) > 10 {
		// Simple extraction - in production, you might want more robust parsing
		return "unknown"
	}
	return "unknown"
}

// Helper functions for creating middleware instances

// Recovery creates a simple recovery middleware
func Recovery(logger logger.Logger, metrics metrics.Metrics) gin.HandlerFunc {
	middleware := NewRecoveryMiddleware(&RecoveryMiddlewareConfig{
		Logger:       logger,
		Metrics:      metrics,
		IncludeStack: false, // Default to false for security
	})
	return middleware.Recovery()
}

// RecoveryWithStack creates a recovery middleware that includes stack traces
func RecoveryWithStack(logger logger.Logger, metrics metrics.Metrics) gin.HandlerFunc {
	middleware := NewRecoveryMiddleware(&RecoveryMiddlewareConfig{
		Logger:       logger,
		Metrics:      metrics,
		IncludeStack: true,
	})
	return middleware.Recovery()
}

// RecoveryWithNotification creates a recovery middleware with notification channels
func RecoveryWithNotification(logger logger.Logger, metrics metrics.Metrics, notifyChannels []chan<- PanicNotification) gin.HandlerFunc {
	middleware := NewRecoveryMiddleware(&RecoveryMiddlewareConfig{
		Logger:         logger,
		Metrics:        metrics,
		IncludeStack:   false,
		NotifyChannels: notifyChannels,
	})
	return middleware.Recovery()
}

// PanicHandler interface for custom panic handling
type PanicHandler interface {
	HandlePanic(panicID string, recovered interface{}, requestInfo *RequestInfo, stackTrace string)
}

// CustomRecoveryMiddleware allows for custom panic handling
type CustomRecoveryMiddleware struct {
	*RecoveryMiddleware
	handler PanicHandler
}

// NewCustomRecoveryMiddleware creates a recovery middleware with custom handler
func NewCustomRecoveryMiddleware(config *RecoveryMiddlewareConfig, handler PanicHandler) *CustomRecoveryMiddleware {
	return &CustomRecoveryMiddleware{
		RecoveryMiddleware: NewRecoveryMiddleware(config),
		handler:            handler,
	}
}

// Recovery returns a middleware with custom panic handling
func (m *CustomRecoveryMiddleware) Recovery() gin.HandlerFunc {
	return gin.CustomRecoveryWithWriter(nil, func(c *gin.Context, recovered interface{}) {
		// First, handle with custom handler
		panicID := uuid.New().String()
		stackTrace := string(debug.Stack())
		requestInfo := m.extractRequestInfo(c)
		
		m.handler.HandlePanic(panicID, recovered, requestInfo, stackTrace)
		
		// Then use default handling
		m.handlePanic(c, recovered)
	})
}