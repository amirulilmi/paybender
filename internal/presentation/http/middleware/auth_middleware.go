package middleware

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/golang-devlab-boilerplate/internal/domain/valueobject"
	"github.com/golang-devlab-boilerplate/internal/infrastructure/security"
	"github.com/golang-devlab-boilerplate/pkg/errors"
	"github.com/golang-devlab-boilerplate/pkg/logger"
	"github.com/golang-devlab-boilerplate/pkg/metrics"
)

// AuthMiddleware provides JWT authentication middleware
type AuthMiddleware struct {
	jwtService security.JWTServiceInterface
	logger     logger.Logger
	metrics    metrics.Metrics
	timeout    time.Duration
}

// AuthMiddlewareConfig holds configuration for authentication middleware
type AuthMiddlewareConfig struct {
	JWTService security.JWTServiceInterface
	Logger     logger.Logger
	Metrics    metrics.Metrics
	Timeout    time.Duration
}

// NewAuthMiddleware creates a new authentication middleware instance
func NewAuthMiddleware(config *AuthMiddlewareConfig) *AuthMiddleware {
	if config == nil {
		panic("auth middleware configuration cannot be nil")
	}
	if config.JWTService == nil {
		panic("JWT service cannot be nil")
	}
	if config.Logger == nil {
		panic("logger cannot be nil")
	}
	if config.Metrics == nil {
		panic("metrics cannot be nil")
	}

	// Set default timeout if not provided
	timeout := config.Timeout
	if timeout == 0 {
		timeout = 10 * time.Second
	}

	return &AuthMiddleware{
		jwtService: config.JWTService,
		logger:     config.Logger,
		metrics:    config.Metrics,
		timeout:    timeout,
	}
}

// RequireAuth returns a middleware that requires valid JWT authentication
func (m *AuthMiddleware) RequireAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		defer func() {
			m.metrics.RecordAuthenticationDuration(time.Since(start))
		}()

		// Create context with timeout
		ctx, cancel := context.WithTimeout(c.Request.Context(), m.timeout)
		defer cancel()

		// Extract token from Authorization header
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			m.logger.Warn("Missing authorization header", map[string]interface{}{
				"request_id": c.GetString("request_id"),
				"path":       c.Request.URL.Path,
				"method":     c.Request.Method,
			})
			m.metrics.IncrementAuthenticationFailures("missing_header")
			c.JSON(http.StatusUnauthorized, gin.H{
				"error":   "MISSING_AUTHORIZATION",
				"message": "Authorization header is required",
			})
			c.Abort()
			return
		}

		// Extract token from header
		token, err := m.jwtService.ExtractTokenFromHeader(authHeader)
		if err != nil {
			m.logger.Warn("Invalid authorization header format", map[string]interface{}{
				"request_id": c.GetString("request_id"),
				"error":      err.Error(),
				"path":       c.Request.URL.Path,
				"method":     c.Request.Method,
			})
			m.metrics.IncrementAuthenticationFailures("invalid_header")
			c.JSON(http.StatusUnauthorized, gin.H{
				"error":   "INVALID_AUTHORIZATION",
				"message": "Invalid authorization header format",
			})
			c.Abort()
			return
		}

		// Validate access token
		claims, err := m.jwtService.ValidateAccessToken(ctx, token)
		if err != nil {
			m.handleTokenValidationError(c, err)
			return
		}

		// Check if token is blacklisted (if JTI is available)
		if claims.ID != "" {
			isBlacklisted, err := m.jwtService.IsTokenBlacklisted(ctx, claims.ID)
			if err != nil {
				m.logger.Error("Failed to check token blacklist", map[string]interface{}{
					"request_id": c.GetString("request_id"),
					"error":      err.Error(),
					"user_id":    claims.User.ID,
				})
				m.metrics.IncrementAuthenticationFailures("blacklist_check_error")
				c.JSON(http.StatusInternalServerError, gin.H{
					"error":   "INTERNAL_ERROR",
					"message": "Failed to validate token",
				})
				c.Abort()
				return
			}

			if isBlacklisted {
				m.logger.Warn("Blacklisted token used", map[string]interface{}{
					"request_id": c.GetString("request_id"),
					"user_id":    claims.User.ID,
					"jti":        claims.ID,
				})
				m.metrics.IncrementAuthenticationFailures("blacklisted_token")
				c.JSON(http.StatusUnauthorized, gin.H{
					"error":   "TOKEN_BLACKLISTED",
					"message": "Token has been revoked",
				})
				c.Abort()
				return
			}
		}

		// Set user information in context
		m.setUserContext(c, claims)

		// Log successful authentication
		m.logger.Debug("User authenticated successfully", map[string]interface{}{
			"request_id": c.GetString("request_id"),
			"user_id":    claims.User.ID,
			"username":   claims.User.Username,
			"session_id": claims.Session.SessionID,
		})
		m.metrics.IncrementAuthenticationSuccesses()

		c.Next()
	}
}

// RequireRole returns a middleware that requires specific roles
func (m *AuthMiddleware) RequireRole(requiredRoles ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Get user roles from context
		userRoles, exists := c.Get("user_roles")
		if !exists {
			m.logger.Warn("User roles not found in context", map[string]interface{}{
				"request_id": c.GetString("request_id"),
				"user_id":    c.GetString("user_id"),
			})
			m.metrics.IncrementAuthenticationFailures("missing_roles")
			c.JSON(http.StatusForbidden, gin.H{
				"error":   "ACCESS_DENIED",
				"message": "Insufficient permissions",
			})
			c.Abort()
			return
		}

		roles, ok := userRoles.([]string)
		if !ok {
			m.logger.Error("Invalid user roles format in context", map[string]interface{}{
				"request_id": c.GetString("request_id"),
				"user_id":    c.GetString("user_id"),
			})
			m.metrics.IncrementAuthenticationFailures("invalid_roles_format")
			c.JSON(http.StatusInternalServerError, gin.H{
				"error":   "INTERNAL_ERROR",
				"message": "Failed to validate permissions",
			})
			c.Abort()
			return
		}

		// Check if user has any of the required roles
		hasRole := false
		for _, requiredRole := range requiredRoles {
			for _, userRole := range roles {
				if userRole == requiredRole {
					hasRole = true
					break
				}
			}
			if hasRole {
				break
			}
		}

		if !hasRole {
			m.logger.Warn("User lacks required role", map[string]interface{}{
				"request_id":     c.GetString("request_id"),
				"user_id":        c.GetString("user_id"),
				"user_roles":     roles,
				"required_roles": requiredRoles,
			})
			m.metrics.IncrementAuthenticationFailures("insufficient_role")
			c.JSON(http.StatusForbidden, gin.H{
				"error":   "INSUFFICIENT_ROLE",
				"message": "Required role not found",
			})
			c.Abort()
			return
		}

		m.logger.Debug("Role authorization successful", map[string]interface{}{
			"request_id":     c.GetString("request_id"),
			"user_id":        c.GetString("user_id"),
			"required_roles": requiredRoles,
		})
		m.metrics.IncrementAuthenticationSuccesses()

		c.Next()
	}
}

// RequirePermission returns a middleware that requires specific permissions
func (m *AuthMiddleware) RequirePermission(requiredPermissions ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Get user permissions from context
		userPermissions, exists := c.Get("user_permissions")
		if !exists {
			m.logger.Warn("User permissions not found in context", map[string]interface{}{
				"request_id": c.GetString("request_id"),
				"user_id":    c.GetString("user_id"),
			})
			m.metrics.IncrementAuthenticationFailures("missing_permissions")
			c.JSON(http.StatusForbidden, gin.H{
				"error":   "ACCESS_DENIED",
				"message": "Insufficient permissions",
			})
			c.Abort()
			return
		}

		permissions, ok := userPermissions.([]string)
		if !ok {
			m.logger.Error("Invalid user permissions format in context", map[string]interface{}{
				"request_id": c.GetString("request_id"),
				"user_id":    c.GetString("user_id"),
			})
			m.metrics.IncrementAuthenticationFailures("invalid_permissions_format")
			c.JSON(http.StatusInternalServerError, gin.H{
				"error":   "INTERNAL_ERROR",
				"message": "Failed to validate permissions",
			})
			c.Abort()
			return
		}

		// Check if user has all required permissions
		for _, requiredPermission := range requiredPermissions {
			hasPermission := false
			for _, userPermission := range permissions {
				if userPermission == requiredPermission {
					hasPermission = true
					break
				}
			}
			if !hasPermission {
				m.logger.Warn("User lacks required permission", map[string]interface{}{
					"request_id":           c.GetString("request_id"),
					"user_id":              c.GetString("user_id"),
					"user_permissions":     permissions,
					"required_permissions": requiredPermissions,
					"missing_permission":   requiredPermission,
				})
				m.metrics.IncrementAuthenticationFailures("insufficient_permission")
				c.JSON(http.StatusForbidden, gin.H{
					"error":   "INSUFFICIENT_PERMISSION",
					"message": "Required permission not found",
				})
				c.Abort()
				return
			}
		}

		m.logger.Debug("Permission authorization successful", map[string]interface{}{
			"request_id":           c.GetString("request_id"),
			"user_id":              c.GetString("user_id"),
			"required_permissions": requiredPermissions,
		})
		m.metrics.IncrementAuthenticationSuccesses()

		c.Next()
	}
}

// handleTokenValidationError handles JWT token validation errors
func (m *AuthMiddleware) handleTokenValidationError(c *gin.Context, err error) {
	var errorCode, errorMessage string
	var statusCode int

	// Determine error type and appropriate response
	switch {
	case errors.HasType(err, errors.ErrorTypeValidation):
		errorCode = "INVALID_TOKEN"
		errorMessage = "Token validation failed"
		statusCode = http.StatusUnauthorized
		m.metrics.IncrementAuthenticationFailures("invalid_token")
	case errors.HasType(err, errors.ErrorTypeExternal), errors.HasType(err, errors.ErrorTypeUnavailable):
		errorCode = "TOKEN_SERVICE_ERROR"
		errorMessage = "Token validation service unavailable"
		statusCode = http.StatusServiceUnavailable
		m.metrics.IncrementAuthenticationFailures("service_error")
	default:
		errorCode = "TOKEN_ERROR"
		errorMessage = "Token validation failed"
		statusCode = http.StatusUnauthorized
		m.metrics.IncrementAuthenticationFailures("unknown_error")
	}

	m.logger.Warn("Token validation failed", map[string]interface{}{
		"request_id": c.GetString("request_id"),
		"error":      err.Error(),
		"path":       c.Request.URL.Path,
		"method":     c.Request.Method,
	})

	c.JSON(statusCode, gin.H{
		"error":   errorCode,
		"message": errorMessage,
	})
	c.Abort()
}

// setUserContext sets user information in the Gin context
func (m *AuthMiddleware) setUserContext(c *gin.Context, claims *valueobject.JWTClaims) {
	// Set user information
	c.Set("user_id", claims.User.ID)
	c.Set("username", claims.User.Username)
	c.Set("user_email", claims.User.Email)
	c.Set("user_roles", claims.Roles)
	c.Set("user_permissions", claims.Permissions)
	c.Set("session_id", claims.Session.SessionID)
	c.Set("token_id", claims.ID)
	c.Set("token_type", string(claims.TokenType))

	// Set organization information if available
	if claims.Organization != nil {
		c.Set("organization_id", claims.Organization.ID)
		c.Set("organization_name", claims.Organization.Name)
	}

	// Set security context
	c.Set("trusted_device", claims.Security.TrustedDevice)
	c.Set("require_reauth", claims.Security.RequireReauth)
	c.Set("risk_score", claims.Security.RiskScore)
}

// Optional: Helper functions for creating middleware instances

// RequireAuth creates a simple auth middleware function
func RequireAuth(jwtService security.JWTServiceInterface, logger logger.Logger, metrics metrics.Metrics) gin.HandlerFunc {
	middleware := NewAuthMiddleware(&AuthMiddlewareConfig{
		JWTService: jwtService,
		Logger:     logger,
		Metrics:    metrics,
	})
	return middleware.RequireAuth()
}

// RequireAdminRole creates a middleware that requires admin role
func RequireAdminRole(jwtService security.JWTServiceInterface, logger logger.Logger, metrics metrics.Metrics) gin.HandlerFunc {
	middleware := NewAuthMiddleware(&AuthMiddlewareConfig{
		JWTService: jwtService,
		Logger:     logger,
		Metrics:    metrics,
	})
	return gin.HandlerFunc(func(c *gin.Context) {
		// First require authentication
		middleware.RequireAuth()(c)
		if c.IsAborted() {
			return
		}
		// Then require admin role
		middleware.RequireRole("admin")(c)
	})
}