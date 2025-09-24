package middleware

import (
	"bytes"
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-devlab-boilerplate/pkg/logger"
	"github.com/golang-devlab-boilerplate/pkg/metrics"
)

// LoggingMiddleware handles request/response logging
type LoggingMiddleware struct {
	logger  logger.Logger
	metrics metrics.Metrics
	config  *LoggingConfig
}

// LoggingConfig defines logging middleware configuration
type LoggingConfig struct {
	// EnableRequestBody enables logging of request body
	EnableRequestBody bool
	// EnableResponseBody enables logging of response body
	EnableResponseBody bool
	// MaxBodySize maximum body size to log (in bytes)
	MaxBodySize int64
	// SkipPaths paths to skip logging
	SkipPaths []string
	// LogLevel minimum log level
	LogLevel string
	// EnableMetrics enables metrics collection
	EnableMetrics bool
	// SensitiveHeaders headers to mask in logs
	SensitiveHeaders []string
}

// LogRequestInfo contains request information for logging
type LogRequestInfo struct {
	Method     string            `json:"method"`
	Path       string            `json:"path"`
	Query      string            `json:"query,omitempty"`
	Headers    map[string]string `json:"headers,omitempty"`
	Body       string            `json:"body,omitempty"`
	ClientIP   string            `json:"client_ip"`
	UserAgent  string            `json:"user_agent"`
	RequestID  string            `json:"request_id,omitempty"`
	UserID     string            `json:"user_id,omitempty"`
	StartTime  time.Time         `json:"start_time"`
}

// LogResponseInfo contains response information for logging
type LogResponseInfo struct {
	StatusCode   int               `json:"status_code"`
	Headers      map[string]string `json:"headers,omitempty"`
	Body         string            `json:"body,omitempty"`
	Size         int64             `json:"size"`
	Duration     time.Duration     `json:"duration"`
	EndTime      time.Time         `json:"end_time"`
}

// responseWriter wraps gin.ResponseWriter to capture response data
type responseWriter struct {
	gin.ResponseWriter
	body   *bytes.Buffer
	size   int64
	config *LoggingConfig
}

func (w *responseWriter) Write(data []byte) (int, error) {
	n, err := w.ResponseWriter.Write(data)
	w.size += int64(n)
	
	if w.config.EnableResponseBody && w.size <= w.config.MaxBodySize {
		w.body.Write(data)
	}
	
	return n, err
}

// DefaultLoggingConfig returns default logging configuration
func DefaultLoggingConfig() *LoggingConfig {
	return &LoggingConfig{
		EnableRequestBody:  true,
		EnableResponseBody: false,
		MaxBodySize:        1024 * 10, // 10KB
		SkipPaths: []string{
			"/health",
			"/metrics",
			"/favicon.ico",
		},
		LogLevel:      "info",
		EnableMetrics: true,
		SensitiveHeaders: []string{
			"authorization",
			"cookie",
			"x-api-key",
			"x-auth-token",
		},
	}
}

// DevelopmentLoggingConfig returns development logging configuration
func DevelopmentLoggingConfig() *LoggingConfig {
	config := DefaultLoggingConfig()
	config.EnableResponseBody = true
	config.MaxBodySize = 1024 * 50 // 50KB
	config.LogLevel = "debug"
	return config
}

// ProductionLoggingConfig returns production logging configuration
func ProductionLoggingConfig() *LoggingConfig {
	config := DefaultLoggingConfig()
	config.EnableRequestBody = false
	config.EnableResponseBody = false
	config.MaxBodySize = 1024 * 5 // 5KB
	config.LogLevel = "warn"
	return config
}

// NewLoggingMiddleware creates a new logging middleware instance
func NewLoggingMiddleware(logger logger.Logger, metrics metrics.Metrics, config *LoggingConfig) *LoggingMiddleware {
	if config == nil {
		config = DefaultLoggingConfig()
	}
	
	return &LoggingMiddleware{
		logger:  logger,
		metrics: metrics,
		config:  config,
	}
}

// Logging returns the logging middleware handler
func (m *LoggingMiddleware) Logging() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Skip logging for specified paths
		if m.shouldSkipPath(c.Request.URL.Path) {
			c.Next()
			return
		}
		
		startTime := time.Now()
		
		// Capture request information
		reqInfo := m.captureRequestInfo(c, startTime)
		
		// Wrap response writer to capture response data
		rw := &responseWriter{
			ResponseWriter: c.Writer,
			body:           &bytes.Buffer{},
			config:         m.config,
		}
		c.Writer = rw
		
		// Process request
		c.Next()
		
		// Capture response information
		respInfo := m.captureResponseInfo(rw, startTime)
		
		// Log request/response
		m.logRequest(reqInfo, respInfo)
		
		// Record metrics
		if m.config.EnableMetrics {
			m.recordMetrics(reqInfo, respInfo)
		}
	}
}

// shouldSkipPath checks if the path should be skipped from logging
func (m *LoggingMiddleware) shouldSkipPath(path string) bool {
	for _, skipPath := range m.config.SkipPaths {
		if path == skipPath {
			return true
		}
	}
	return false
}

// captureRequestInfo captures request information
func (m *LoggingMiddleware) captureRequestInfo(c *gin.Context, startTime time.Time) *LogRequestInfo {
	reqInfo := &LogRequestInfo{
		Method:    c.Request.Method,
		Path:      c.Request.URL.Path,
		Query:     c.Request.URL.RawQuery,
		ClientIP:  c.ClientIP(),
		UserAgent: c.Request.UserAgent(),
		StartTime: startTime,
	}
	
	// Capture request ID if available
	if requestID := c.GetString("request_id"); requestID != "" {
		reqInfo.RequestID = requestID
	}
	
	// Capture user ID if available
	if userID := c.GetString("user_id"); userID != "" {
		reqInfo.UserID = userID
	}
	
	// Capture headers
	reqInfo.Headers = m.captureHeaders(c.Request.Header)
	
	// Capture request body if enabled
	if m.config.EnableRequestBody {
		reqInfo.Body = m.captureRequestBody(c)
	}
	
	return reqInfo
}

// captureResponseInfo captures response information
func (m *LoggingMiddleware) captureResponseInfo(rw *responseWriter, startTime time.Time) *LogResponseInfo {
	endTime := time.Now()
	duration := endTime.Sub(startTime)
	
	respInfo := &LogResponseInfo{
		StatusCode: rw.Status(),
		Size:       rw.size,
		Duration:   duration,
		EndTime:    endTime,
	}
	
	// Capture response headers
	respInfo.Headers = m.captureResponseHeaders(rw.Header())
	
	// Capture response body if enabled
	if m.config.EnableResponseBody && rw.body.Len() > 0 {
		respInfo.Body = rw.body.String()
	}
	
	return respInfo
}

// captureHeaders captures and masks sensitive headers
func (m *LoggingMiddleware) captureHeaders(headers map[string][]string) map[string]string {
	captured := make(map[string]string)
	
	for name, values := range headers {
		lowerName := strings.ToLower(name)
		value := strings.Join(values, ", ")
		
		// Mask sensitive headers
		if m.isSensitiveHeader(lowerName) {
			value = "[MASKED]"
		}
		
		captured[name] = value
	}
	
	return captured
}

// captureResponseHeaders captures response headers
func (m *LoggingMiddleware) captureResponseHeaders(headers map[string][]string) map[string]string {
	captured := make(map[string]string)
	
	for name, values := range headers {
		captured[name] = strings.Join(values, ", ")
	}
	
	return captured
}

// captureRequestBody captures request body
func (m *LoggingMiddleware) captureRequestBody(c *gin.Context) string {
	if c.Request.Body == nil {
		return ""
	}
	
	// Read body
	body, err := io.ReadAll(c.Request.Body)
	if err != nil {
		return fmt.Sprintf("[ERROR reading body: %v]", err)
	}
	
	// Restore body for further processing
	c.Request.Body = io.NopCloser(bytes.NewBuffer(body))
	
	// Limit body size for logging
	if int64(len(body)) > m.config.MaxBodySize {
		return fmt.Sprintf("%s... [TRUNCATED]", string(body[:m.config.MaxBodySize]))
	}
	
	return string(body)
}

// isSensitiveHeader checks if a header is sensitive
func (m *LoggingMiddleware) isSensitiveHeader(headerName string) bool {
	for _, sensitive := range m.config.SensitiveHeaders {
		if strings.ToLower(sensitive) == headerName {
			return true
		}
	}
	return false
}

// logRequest logs the request and response information
func (m *LoggingMiddleware) logRequest(reqInfo *LogRequestInfo, respInfo *LogResponseInfo) {
	fields := map[string]interface{}{
		"method":      reqInfo.Method,
		"path":        reqInfo.Path,
		"status_code": respInfo.StatusCode,
		"duration":    respInfo.Duration.Milliseconds(),
		"size":        respInfo.Size,
		"client_ip":   reqInfo.ClientIP,
		"user_agent":  reqInfo.UserAgent,
	}
	
	// Add optional fields
	if reqInfo.Query != "" {
		fields["query"] = reqInfo.Query
	}
	if reqInfo.RequestID != "" {
		fields["request_id"] = reqInfo.RequestID
	}
	if reqInfo.UserID != "" {
		fields["user_id"] = reqInfo.UserID
	}
	if reqInfo.Body != "" {
		fields["request_body"] = reqInfo.Body
	}
	if respInfo.Body != "" {
		fields["response_body"] = respInfo.Body
	}
	
	// Determine log level based on status code
	message := fmt.Sprintf("%s %s - %d", reqInfo.Method, reqInfo.Path, respInfo.StatusCode)
	
	switch {
	case respInfo.StatusCode >= 500:
		m.logger.Error(message, fields)
	case respInfo.StatusCode >= 400:
		m.logger.Warn(message, fields)
	default:
		m.logger.Info(message, fields)
	}
}

// recordMetrics records request metrics
func (m *LoggingMiddleware) recordMetrics(reqInfo *LogRequestInfo, respInfo *LogResponseInfo) {
	// Record HTTP request metrics
	// Calculate request and response sizes (0 if not available)
	requestSize := int64(0)
	if reqInfo.Body != "" {
		requestSize = int64(len(reqInfo.Body))
	}
	
	m.metrics.RecordHTTPRequest(
		reqInfo.Method,
		reqInfo.Path,
		strconv.Itoa(respInfo.StatusCode),
		respInfo.Duration,
		requestSize,
		respInfo.Size,
	)
}

// Helper functions for creating different logging middleware instances

// NewDefaultLoggingMiddleware creates logging middleware with default configuration
func NewDefaultLoggingMiddleware(logger logger.Logger, metrics metrics.Metrics) *LoggingMiddleware {
	return NewLoggingMiddleware(logger, metrics, DefaultLoggingConfig())
}

// NewDevelopmentLoggingMiddleware creates logging middleware with development configuration
func NewDevelopmentLoggingMiddleware(logger logger.Logger, metrics metrics.Metrics) *LoggingMiddleware {
	return NewLoggingMiddleware(logger, metrics, DevelopmentLoggingConfig())
}

// NewProductionLoggingMiddleware creates logging middleware with production configuration
func NewProductionLoggingMiddleware(logger logger.Logger, metrics metrics.Metrics) *LoggingMiddleware {
	return NewLoggingMiddleware(logger, metrics, ProductionLoggingConfig())
}