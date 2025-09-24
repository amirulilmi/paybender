package middleware

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-devlab-boilerplate/pkg/logger"
	"github.com/golang-devlab-boilerplate/pkg/metrics"
)

// CORSMiddleware handles Cross-Origin Resource Sharing configuration
type CORSMiddleware struct {
	config  *CORSConfig
	logger  logger.Logger
	metrics metrics.Metrics
}

// CORSConfig defines CORS configuration options
type CORSConfig struct {
	// AllowedOrigins is a list of origins a cross-domain request can be executed from
	AllowedOrigins []string
	// AllowedMethods is a list of methods the client is allowed to use with cross-domain requests
	AllowedMethods []string
	// AllowedHeaders is list of non simple headers the client is allowed to use with cross-domain requests
	AllowedHeaders []string
	// ExposedHeaders indicates which headers are safe to expose to the API of a CORS API specification
	ExposedHeaders []string
	// AllowCredentials indicates whether the request can include user credentials
	AllowCredentials bool
	// MaxAge indicates how long (in seconds) the results of a preflight request can be cached
	MaxAge time.Duration
	// AllowWildcard allows usage of wildcards or single wildcard origins
	AllowWildcard bool
	// AllowBrowserExtensions allows usage of popular browser extensions schemas
	AllowBrowserExtensions bool
	// AllowWebSockets allows usage of WebSocket protocol
	AllowWebSockets bool
	// AllowFiles allows usage of file:// schema (dangerous!) use it only when you 100% sure it's needed
	AllowFiles bool
}

// DefaultCORSConfig returns a default CORS configuration
func DefaultCORSConfig() *CORSConfig {
	return &CORSConfig{
		AllowedOrigins: []string{"*"},
		AllowedMethods: []string{
			http.MethodGet,
			http.MethodPost,
			http.MethodPut,
			http.MethodPatch,
			http.MethodDelete,
			http.MethodHead,
			http.MethodOptions,
		},
		AllowedHeaders: []string{
			"Origin",
			"Content-Length",
			"Content-Type",
			"Authorization",
			"Accept",
			"Accept-Encoding",
			"Accept-Language",
			"X-Requested-With",
			"X-CSRF-Token",
			"X-Request-ID",
		},
		ExposedHeaders: []string{
			"Content-Length",
			"X-Request-ID",
			"X-Response-Time",
		},
		AllowCredentials:       false,
		MaxAge:                 12 * time.Hour,
		AllowWildcard:          true,
		AllowBrowserExtensions: false,
		AllowWebSockets:        false,
		AllowFiles:             false,
	}
}

// DevelopmentCORSConfig returns a permissive CORS configuration for development
func DevelopmentCORSConfig() *CORSConfig {
	return &CORSConfig{
		AllowedOrigins: []string{
			"http://localhost:3000",
			"http://localhost:3001",
			"http://localhost:8080",
			"http://127.0.0.1:3000",
			"http://127.0.0.1:3001",
			"http://127.0.0.1:8080",
		},
		AllowedMethods: []string{
			http.MethodGet,
			http.MethodPost,
			http.MethodPut,
			http.MethodPatch,
			http.MethodDelete,
			http.MethodHead,
			http.MethodOptions,
		},
		AllowedHeaders: []string{
			"*",
		},
		ExposedHeaders: []string{
			"Content-Length",
			"X-Request-ID",
			"X-Response-Time",
		},
		AllowCredentials:       true,
		MaxAge:                 1 * time.Hour,
		AllowWildcard:          false,
		AllowBrowserExtensions: true,
		AllowWebSockets:        true,
		AllowFiles:             false,
	}
}

// ProductionCORSConfig returns a restrictive CORS configuration for production
func ProductionCORSConfig(allowedOrigins []string) *CORSConfig {
	return &CORSConfig{
		AllowedOrigins: allowedOrigins,
		AllowedMethods: []string{
			http.MethodGet,
			http.MethodPost,
			http.MethodPut,
			http.MethodPatch,
			http.MethodDelete,
			http.MethodOptions,
		},
		AllowedHeaders: []string{
			"Origin",
			"Content-Length",
			"Content-Type",
			"Authorization",
			"Accept",
			"X-Requested-With",
			"X-CSRF-Token",
			"X-Request-ID",
		},
		ExposedHeaders: []string{
			"Content-Length",
			"X-Request-ID",
		},
		AllowCredentials:       true,
		MaxAge:                 24 * time.Hour,
		AllowWildcard:          false,
		AllowBrowserExtensions: false,
		AllowWebSockets:        false,
		AllowFiles:             false,
	}
}

// NewCORSMiddleware creates a new CORS middleware instance
func NewCORSMiddleware(config *CORSConfig, logger logger.Logger, metrics metrics.Metrics) *CORSMiddleware {
	if config == nil {
		config = DefaultCORSConfig()
	}

	return &CORSMiddleware{
		config:  config,
		logger:  logger,
		metrics: metrics,
	}
}

// CORS returns the CORS middleware handler
func (m *CORSMiddleware) CORS() gin.HandlerFunc {
	return func(c *gin.Context) {
		origin := c.Request.Header.Get("Origin")
		method := c.Request.Method

		// Handle preflight requests
		if method == http.MethodOptions {
			m.handlePreflightRequest(c, origin)
			return
		}

		// Handle actual requests
		m.handleActualRequest(c, origin)
		c.Next()
	}
}

// handlePreflightRequest handles CORS preflight requests
func (m *CORSMiddleware) handlePreflightRequest(c *gin.Context, origin string) {
	if !m.isOriginAllowed(origin) {
		m.logger.Warn("CORS preflight request denied", map[string]interface{}{
			"origin": origin,
			"method": c.Request.Method,
			"path":   c.Request.URL.Path,
		})
		// Record CORS rejection as security violation
		m.metrics.RecordHTTPRequest(c.Request.Method, c.Request.URL.Path, strconv.Itoa(http.StatusForbidden), 0, 0, 0)
		c.AbortWithStatus(http.StatusForbidden)
		return
	}

	// Set CORS headers for preflight
	c.Header("Access-Control-Allow-Origin", m.getAllowedOrigin(origin))
	c.Header("Access-Control-Allow-Methods", strings.Join(m.config.AllowedMethods, ", "))
	c.Header("Access-Control-Allow-Headers", strings.Join(m.config.AllowedHeaders, ", "))

	if m.config.AllowCredentials {
		c.Header("Access-Control-Allow-Credentials", "true")
	}

	if m.config.MaxAge > 0 {
		c.Header("Access-Control-Max-Age", string(rune(int(m.config.MaxAge.Seconds()))))
	}

	// Record CORS preflight request
	m.metrics.RecordHTTPRequest(http.MethodOptions, c.Request.URL.Path, strconv.Itoa(http.StatusNoContent), 0, 0, 0)
	c.AbortWithStatus(http.StatusNoContent)
}

// handleActualRequest handles actual CORS requests
func (m *CORSMiddleware) handleActualRequest(c *gin.Context, origin string) {
	if origin == "" {
		// Same-origin request, no CORS headers needed
		return
	}

	if !m.isOriginAllowed(origin) {
		m.logger.Warn("CORS actual request denied", map[string]interface{}{
			"origin": origin,
			"method": c.Request.Method,
			"path":   c.Request.URL.Path,
		})
		// Record CORS rejection as security violation
		m.metrics.RecordHTTPRequest(c.Request.Method, c.Request.URL.Path, strconv.Itoa(http.StatusForbidden), 0, 0, 0)
		c.AbortWithStatus(http.StatusForbidden)
		return
	}

	// Set CORS headers for actual request
	c.Header("Access-Control-Allow-Origin", m.getAllowedOrigin(origin))

	if len(m.config.ExposedHeaders) > 0 {
		c.Header("Access-Control-Expose-Headers", strings.Join(m.config.ExposedHeaders, ", "))
	}

	if m.config.AllowCredentials {
		c.Header("Access-Control-Allow-Credentials", "true")
	}

	// Record successful CORS request
	m.metrics.RecordHTTPRequest(c.Request.Method, c.Request.URL.Path, "200", 0, 0, 0)
}

// isOriginAllowed checks if the given origin is allowed
func (m *CORSMiddleware) isOriginAllowed(origin string) bool {
	if origin == "" {
		return true // Same-origin request
	}

	// Check for wildcard
	if m.config.AllowWildcard {
		for _, allowedOrigin := range m.config.AllowedOrigins {
			if allowedOrigin == "*" {
				return true
			}
		}
	}

	// Check for exact match
	for _, allowedOrigin := range m.config.AllowedOrigins {
		if allowedOrigin == origin {
			return true
		}
	}

	// Check for browser extensions
	if m.config.AllowBrowserExtensions {
		if strings.HasPrefix(origin, "chrome-extension://") ||
			strings.HasPrefix(origin, "moz-extension://") ||
			strings.HasPrefix(origin, "safari-extension://") {
			return true
		}
	}

	// Check for WebSocket
	if m.config.AllowWebSockets {
		if strings.HasPrefix(origin, "ws://") || strings.HasPrefix(origin, "wss://") {
			return true
		}
	}

	// Check for file protocol
	if m.config.AllowFiles {
		if strings.HasPrefix(origin, "file://") {
			return true
		}
	}

	return false
}

// getAllowedOrigin returns the appropriate origin header value
func (m *CORSMiddleware) getAllowedOrigin(origin string) string {
	if m.config.AllowCredentials {
		// When credentials are allowed, we cannot use wildcard
		return origin
	}

	// Check if wildcard is configured
	for _, allowedOrigin := range m.config.AllowedOrigins {
		if allowedOrigin == "*" {
			return "*"
		}
	}

	return origin
}

// Helper functions for creating middleware instances

// NewDefaultCORS creates a CORS middleware with default configuration
func NewDefaultCORS(logger logger.Logger, metrics metrics.Metrics) gin.HandlerFunc {
	middleware := NewCORSMiddleware(DefaultCORSConfig(), logger, metrics)
	return middleware.CORS()
}

// NewDevelopmentCORS creates a CORS middleware with development configuration
func NewDevelopmentCORS(logger logger.Logger, metrics metrics.Metrics) gin.HandlerFunc {
	middleware := NewCORSMiddleware(DevelopmentCORSConfig(), logger, metrics)
	return middleware.CORS()
}

// NewProductionCORS creates a CORS middleware with production configuration
func NewProductionCORS(allowedOrigins []string, logger logger.Logger, metrics metrics.Metrics) gin.HandlerFunc {
	middleware := NewCORSMiddleware(ProductionCORSConfig(allowedOrigins), logger, metrics)
	return middleware.CORS()
}

// NewCustomCORS creates a CORS middleware with custom configuration
func NewCustomCORS(config *CORSConfig, logger logger.Logger, metrics metrics.Metrics) gin.HandlerFunc {
	middleware := NewCORSMiddleware(config, logger, metrics)
	return middleware.CORS()
}
