package middleware

import (
	"fmt"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/golang-devlab-boilerplate/pkg/logger"
)

// SecurityMiddleware provides security headers and protection
type SecurityMiddleware struct {
	config *SecurityConfig
	logger logger.Logger
}

// SecurityConfig holds security middleware configuration
type SecurityConfig struct {
	// HSTS (HTTP Strict Transport Security)
	HSTSEnabled           bool
	HSTSMaxAge            int64  // in seconds
	HSTSIncludeSubdomains bool
	HSTSPreload           bool

	// Content Security Policy
	CSPEnabled   bool
	CSPDirective string
	CSPReportURI string

	// Frame Options
	FrameOptionsEnabled bool
	FrameOptionsValue   string // DENY, SAMEORIGIN, or ALLOW-FROM uri

	// Content Type Options
	ContentTypeOptionsEnabled bool

	// XSS Protection
	XSSProtectionEnabled bool
	XSSProtectionValue   string

	// Referrer Policy
	ReferrerPolicyEnabled bool
	ReferrerPolicyValue   string

	// Permissions Policy (formerly Feature Policy)
	PermissionsPolicyEnabled bool
	PermissionsPolicyValue   string

	// Cross-Origin Policies
	CrossOriginEmbedderPolicyEnabled bool
	CrossOriginEmbedderPolicyValue   string
	CrossOriginOpenerPolicyEnabled   bool
	CrossOriginOpenerPolicyValue     string
	CrossOriginResourcePolicyEnabled bool
	CrossOriginResourcePolicyValue   string

	// Security Headers
	RemoveServerHeader    bool
	RemovePoweredByHeader bool
	CustomHeaders         map[string]string

	// Content Security
	BlockMixedContent bool

	// Development Settings
	IsDevelopment bool
}

// DefaultSecurityConfig returns a secure default configuration
func DefaultSecurityConfig() *SecurityConfig {
	return &SecurityConfig{
		// HSTS - 1 year max age
		HSTSEnabled:           true,
		HSTSMaxAge:            31536000, // 1 year
		HSTSIncludeSubdomains: true,
		HSTSPreload:           true,

		// CSP - Restrictive default
		CSPEnabled: true,
		CSPDirective: "default-src 'self'; script-src 'self' 'unsafe-inline' 'unsafe-eval'; style-src 'self' 'unsafe-inline'; img-src 'self' data: https:; font-src 'self' data:; connect-src 'self'; media-src 'self'; object-src 'none'; child-src 'self'; frame-ancestors 'none'; form-action 'self'; base-uri 'self'",

		// Frame Options
		FrameOptionsEnabled: true,
		FrameOptionsValue:   "DENY",

		// Content Type Options
		ContentTypeOptionsEnabled: true,

		// XSS Protection
		XSSProtectionEnabled: true,
		XSSProtectionValue:   "1; mode=block",

		// Referrer Policy
		ReferrerPolicyEnabled: true,
		ReferrerPolicyValue:   "strict-origin-when-cross-origin",

		// Permissions Policy
		PermissionsPolicyEnabled: true,
		PermissionsPolicyValue:   "camera=(), microphone=(), geolocation=(), interest-cohort=()",

		// Cross-Origin Policies
		CrossOriginEmbedderPolicyEnabled: true,
		CrossOriginEmbedderPolicyValue:   "require-corp",
		CrossOriginOpenerPolicyEnabled:   true,
		CrossOriginOpenerPolicyValue:     "same-origin",
		CrossOriginResourcePolicyEnabled: true,
		CrossOriginResourcePolicyValue:   "same-origin",

		// Security Headers
		RemoveServerHeader:    true,
		RemovePoweredByHeader: true,

		// Content Security
		BlockMixedContent: true,

		// Development
		IsDevelopment: false,
	}
}

// DevelopmentSecurityConfig returns a more permissive configuration for development
func DevelopmentSecurityConfig() *SecurityConfig {
	config := DefaultSecurityConfig()
	config.IsDevelopment = true
	config.HSTSEnabled = false // Disable HSTS in development
	config.CSPDirective = "default-src 'self' 'unsafe-inline' 'unsafe-eval'; script-src 'self' 'unsafe-inline' 'unsafe-eval'; style-src 'self' 'unsafe-inline'; img-src 'self' data: https: http:; font-src 'self' data:; connect-src 'self' ws: wss:; media-src 'self'; object-src 'none'; child-src 'self'; frame-ancestors 'self'; form-action 'self'; base-uri 'self'"
	config.FrameOptionsValue = "SAMEORIGIN"
	config.CrossOriginEmbedderPolicyEnabled = false
	config.CrossOriginOpenerPolicyValue = "unsafe-none"
	config.CrossOriginResourcePolicyValue = "cross-origin"
	return config
}

// NewSecurityMiddleware creates a new security middleware instance
func NewSecurityMiddleware(config *SecurityConfig, logger logger.Logger) *SecurityMiddleware {
	if config == nil {
		config = DefaultSecurityConfig()
	}
	if logger == nil {
		panic("logger cannot be nil")
	}

	return &SecurityMiddleware{
		config: config,
		logger: logger,
	}
}

// Security returns the security middleware handler
func (m *SecurityMiddleware) Security() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Remove server identification headers
		if m.config.RemoveServerHeader {
			c.Header("Server", "")
		}
		if m.config.RemovePoweredByHeader {
			c.Header("X-Powered-By", "")
		}

		// HSTS (HTTP Strict Transport Security)
		if m.config.HSTSEnabled && c.Request.TLS != nil {
			hstsValue := fmt.Sprintf("max-age=%d", m.config.HSTSMaxAge)
			if m.config.HSTSIncludeSubdomains {
				hstsValue += "; includeSubDomains"
			}
			if m.config.HSTSPreload {
				hstsValue += "; preload"
			}
			c.Header("Strict-Transport-Security", hstsValue)
		}

		// Content Security Policy
		if m.config.CSPEnabled {
			c.Header("Content-Security-Policy", m.config.CSPDirective)
			if m.config.CSPReportURI != "" {
				// Add report-uri to CSP if specified
				cspWithReport := m.config.CSPDirective + "; report-uri " + m.config.CSPReportURI
				c.Header("Content-Security-Policy", cspWithReport)
			}
		}

		// X-Frame-Options
		if m.config.FrameOptionsEnabled {
			c.Header("X-Frame-Options", m.config.FrameOptionsValue)
		}

		// X-Content-Type-Options
		if m.config.ContentTypeOptionsEnabled {
			c.Header("X-Content-Type-Options", "nosniff")
		}

		// X-XSS-Protection
		if m.config.XSSProtectionEnabled {
			c.Header("X-XSS-Protection", m.config.XSSProtectionValue)
		}

		// Referrer-Policy
		if m.config.ReferrerPolicyEnabled {
			c.Header("Referrer-Policy", m.config.ReferrerPolicyValue)
		}

		// Permissions-Policy
		if m.config.PermissionsPolicyEnabled {
			c.Header("Permissions-Policy", m.config.PermissionsPolicyValue)
		}

		// Cross-Origin-Embedder-Policy
		if m.config.CrossOriginEmbedderPolicyEnabled {
			c.Header("Cross-Origin-Embedder-Policy", m.config.CrossOriginEmbedderPolicyValue)
		}

		// Cross-Origin-Opener-Policy
		if m.config.CrossOriginOpenerPolicyEnabled {
			c.Header("Cross-Origin-Opener-Policy", m.config.CrossOriginOpenerPolicyValue)
		}

		// Cross-Origin-Resource-Policy
		if m.config.CrossOriginResourcePolicyEnabled {
			c.Header("Cross-Origin-Resource-Policy", m.config.CrossOriginResourcePolicyValue)
		}

		// Block Mixed Content
		if m.config.BlockMixedContent {
			c.Header("Content-Security-Policy", "block-all-mixed-content")
		}

		// Custom headers
		for key, value := range m.config.CustomHeaders {
			c.Header(key, value)
		}

		// Security checks for suspicious requests
		m.performSecurityChecks(c)

		c.Next()
	}
}

// performSecurityChecks performs additional security validations
func (m *SecurityMiddleware) performSecurityChecks(c *gin.Context) {
	// Check for suspicious headers
	m.checkSuspiciousHeaders(c)

	// Check for suspicious user agents
	m.checkSuspiciousUserAgent(c)

	// Check for path traversal attempts
	m.checkPathTraversal(c)

	// Check for SQL injection patterns in query parameters
	m.checkSQLInjectionPatterns(c)
}

// checkSuspiciousHeaders checks for potentially malicious headers
func (m *SecurityMiddleware) checkSuspiciousHeaders(c *gin.Context) {
	suspiciousHeaders := []string{
		"X-Forwarded-Host",
		"X-Original-URL",
		"X-Rewrite-URL",
		"X-Originating-IP",
		"X-Remote-IP",
		"X-Remote-Addr",
	}

	for _, header := range suspiciousHeaders {
		if value := c.GetHeader(header); value != "" {
			m.logger.Warn("Suspicious header detected", map[string]interface{}{
				"header":     header,
				"value":      value,
				"remote_ip":  c.ClientIP(),
				"user_agent": c.GetHeader("User-Agent"),
				"path":       c.Request.URL.Path,
			})
		}
	}
}

// checkSuspiciousUserAgent checks for suspicious user agent patterns
func (m *SecurityMiddleware) checkSuspiciousUserAgent(c *gin.Context) {
	userAgent := c.GetHeader("User-Agent")
	if userAgent == "" {
		m.logger.Warn("Request with empty User-Agent", map[string]interface{}{
			"remote_ip": c.ClientIP(),
			"path":      c.Request.URL.Path,
		})
		return
	}

	// Check for common bot/scanner patterns
	suspiciousPatterns := []string{
		"sqlmap",
		"nikto",
		"nessus",
		"openvas",
		"nmap",
		"masscan",
		"zap",
		"burp",
		"w3af",
		"acunetix",
	}

	userAgentLower := strings.ToLower(userAgent)
	for _, pattern := range suspiciousPatterns {
		if strings.Contains(userAgentLower, pattern) {
			m.logger.Warn("Suspicious User-Agent detected", map[string]interface{}{
				"user_agent": userAgent,
				"pattern":    pattern,
				"remote_ip":  c.ClientIP(),
				"path":       c.Request.URL.Path,
			})
			break
		}
	}
}

// checkPathTraversal checks for path traversal attempts
func (m *SecurityMiddleware) checkPathTraversal(c *gin.Context) {
	path := c.Request.URL.Path
	traversalPatterns := []string{
		"../",
		"..\\",
		"%2e%2e%2f",
		"%2e%2e%5c",
		"..%2f",
		"..%5c",
		"%2e%2e/",
		"%2e%2e\\",
	}

	pathLower := strings.ToLower(path)
	for _, pattern := range traversalPatterns {
		if strings.Contains(pathLower, pattern) {
			m.logger.Warn("Path traversal attempt detected", map[string]interface{}{
				"path":       path,
				"pattern":    pattern,
				"remote_ip":  c.ClientIP(),
				"user_agent": c.GetHeader("User-Agent"),
			})
			break
		}
	}
}

// checkSQLInjectionPatterns checks for basic SQL injection patterns
func (m *SecurityMiddleware) checkSQLInjectionPatterns(c *gin.Context) {
	// Check query parameters
	for key, values := range c.Request.URL.Query() {
		for _, value := range values {
			if m.containsSQLInjectionPattern(value) {
				m.logger.Warn("Potential SQL injection attempt detected", map[string]interface{}{
					"parameter": key,
					"value":     value,
					"remote_ip": c.ClientIP(),
					"path":      c.Request.URL.Path,
				})
				break
			}
		}
	}
}

// containsSQLInjectionPattern checks if a string contains SQL injection patterns
func (m *SecurityMiddleware) containsSQLInjectionPattern(input string) bool {
	inputLower := strings.ToLower(input)
	sqlPatterns := []string{
		"' or '1'='1",
		"' or 1=1--",
		"' union select",
		"' drop table",
		"' insert into",
		"' delete from",
		"' update set",
		"<script",
		"javascript:",
		"vbscript:",
		"onload=",
		"onerror=",
	}

	for _, pattern := range sqlPatterns {
		if strings.Contains(inputLower, pattern) {
			return true
		}
	}
	return false
}

// Helper functions for creating middleware instances

// Security creates a security middleware with default configuration
func Security(logger logger.Logger) gin.HandlerFunc {
	middleware := NewSecurityMiddleware(DefaultSecurityConfig(), logger)
	return middleware.Security()
}

// SecurityWithConfig creates a security middleware with custom configuration
func SecurityWithConfig(config *SecurityConfig, logger logger.Logger) gin.HandlerFunc {
	middleware := NewSecurityMiddleware(config, logger)
	return middleware.Security()
}

// DevelopmentSecurity creates a security middleware with development-friendly settings
func DevelopmentSecurity(logger logger.Logger) gin.HandlerFunc {
	middleware := NewSecurityMiddleware(DevelopmentSecurityConfig(), logger)
	return middleware.Security()
}

// SecurityHeadersOnly creates a minimal security middleware that only sets headers
func SecurityHeadersOnly(logger logger.Logger) gin.HandlerFunc {
	config := &SecurityConfig{
		FrameOptionsEnabled:       true,
		FrameOptionsValue:         "DENY",
		ContentTypeOptionsEnabled: true,
		XSSProtectionEnabled:      true,
		XSSProtectionValue:        "1; mode=block",
		RemoveServerHeader:        true,
		RemovePoweredByHeader:     true,
	}
	middleware := NewSecurityMiddleware(config, logger)
	return middleware.Security()
}