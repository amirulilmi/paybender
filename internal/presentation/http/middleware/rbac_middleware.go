package middleware

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/golang-devlab-boilerplate/internal/domain/entity"
	"github.com/golang-devlab-boilerplate/internal/domain/repository"
	"github.com/golang-devlab-boilerplate/pkg/errors"
	"github.com/golang-devlab-boilerplate/pkg/logger"
	"github.com/golang-devlab-boilerplate/pkg/metrics"
)

// RBACMiddleware provides role-based access control enforcement
type RBACMiddleware struct {
	config           *RBACConfig
	logger           logger.Logger
	metrics          metrics.Metrics
	userRepo         repository.UserRepository
	roleRepo         repository.RoleRepository
	permissionRepo   repository.PermissionRepository
	timeout          time.Duration
}

// RBACConfig holds configuration for RBAC middleware
type RBACConfig struct {
	// Core repositories
	UserRepository       repository.UserRepository
	RoleRepository       repository.RoleRepository
	PermissionRepository repository.PermissionRepository
	Logger               logger.Logger
	Metrics              metrics.Metrics

	// Timeout settings
	Timeout time.Duration

	// Cache settings
	CacheEnabled     bool
	CacheTTL         time.Duration
	CacheMaxSize     int

	// Security settings
	StrictMode       bool // Deny access if role/permission check fails
	LogDenials       bool // Log access denials
	LogSuccesses     bool // Log successful access
	AuditEnabled     bool // Enable audit logging

	// Performance settings
	BatchSize        int  // Batch size for bulk operations
	AsyncLogging     bool // Enable async logging
	MetricsEnabled   bool // Enable metrics collection

	// Error handling
	FailureMode      RBACFailureMode // How to handle failures
	RetryAttempts    int             // Number of retry attempts
	RetryDelay       time.Duration   // Delay between retries

	// Development settings
	IsDevelopment    bool // Development mode settings
	DebugEnabled     bool // Enable debug logging
}

// RBACFailureMode defines how RBAC failures are handled
type RBACFailureMode string

const (
	RBACFailureModeStrict    RBACFailureMode = "strict"    // Deny access on any failure
	RBACFailureModePermissive RBACFailureMode = "permissive" // Allow access on system failures
	RBACFailureModeLogging   RBACFailureMode = "logging"   // Log failures but allow access
)

// RBACRule represents an access control rule
type RBACRule struct {
	Resource    string   `json:"resource"`
	Action      string   `json:"action"`
	Roles       []string `json:"roles,omitempty"`
	Permissions []string `json:"permissions,omitempty"`
	Conditions  []string `json:"conditions,omitempty"`
}

// RBACContext holds context information for RBAC evaluation
type RBACContext struct {
	UserID       string            `json:"user_id"`
	Username     string            `json:"username"`
	Roles        []string          `json:"roles"`
	Permissions  []string          `json:"permissions"`
	Resource     string            `json:"resource"`
	Action       string            `json:"action"`
	Path         string            `json:"path"`
	Method       string            `json:"method"`
	ClientIP     string            `json:"client_ip"`
	UserAgent    string            `json:"user_agent"`
	Timestamp    time.Time         `json:"timestamp"`
	Metadata     map[string]string `json:"metadata,omitempty"`
}

// RBACResult represents the result of RBAC evaluation
type RBACResult struct {
	Allowed     bool              `json:"allowed"`
	Reason      string            `json:"reason"`
	MatchedRule *RBACRule         `json:"matched_rule,omitempty"`
	Context     *RBACContext      `json:"context"`
	Duration    time.Duration     `json:"duration"`
	Metadata    map[string]string `json:"metadata,omitempty"`
}

// DefaultRBACConfig returns default RBAC configuration
func DefaultRBACConfig() *RBACConfig {
	return &RBACConfig{
		Timeout:          10 * time.Second,
		CacheEnabled:     true,
		CacheTTL:         5 * time.Minute,
		CacheMaxSize:     10000,
		StrictMode:       true,
		LogDenials:       true,
		LogSuccesses:     false,
		AuditEnabled:     true,
		BatchSize:        100,
		AsyncLogging:     true,
		MetricsEnabled:   true,
		FailureMode:      RBACFailureModeStrict,
		RetryAttempts:    3,
		RetryDelay:       100 * time.Millisecond,
		IsDevelopment:    false,
		DebugEnabled:     false,
	}
}

// DevelopmentRBACConfig returns development-friendly RBAC configuration
func DevelopmentRBACConfig() *RBACConfig {
	config := DefaultRBACConfig()
	config.StrictMode = false
	config.LogSuccesses = true
	config.FailureMode = RBACFailureModePermissive
	config.IsDevelopment = true
	config.DebugEnabled = true
	return config
}

// ProductionRBACConfig returns production-optimized RBAC configuration
func ProductionRBACConfig() *RBACConfig {
	config := DefaultRBACConfig()
	config.StrictMode = true
	config.LogDenials = true
	config.LogSuccesses = false
	config.AuditEnabled = true
	config.FailureMode = RBACFailureModeStrict
	config.AsyncLogging = true
	config.MetricsEnabled = true
	return config
}

// NewRBACMiddleware creates a new RBAC middleware instance
func NewRBACMiddleware(config *RBACConfig) *RBACMiddleware {
	if config == nil {
		panic("RBAC middleware configuration cannot be nil")
	}
	if config.UserRepository == nil {
		panic("user repository cannot be nil")
	}
	if config.RoleRepository == nil {
		panic("role repository cannot be nil")
	}
	if config.PermissionRepository == nil {
		panic("permission repository cannot be nil")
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

	return &RBACMiddleware{
		config:         config,
		logger:         config.Logger,
		metrics:        config.Metrics,
		userRepo:       config.UserRepository,
		roleRepo:       config.RoleRepository,
		permissionRepo: config.PermissionRepository,
		timeout:        timeout,
	}
}

// RequireRole returns middleware that requires specific roles
func (m *RBACMiddleware) RequireRole(requiredRoles ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		defer func() {
			if m.config.MetricsEnabled {
				m.metrics.RecordAuthenticationDuration(time.Since(start))
			}
		}()

		// Create RBAC context
		rbacCtx := m.createRBACContext(c, "", "role_check")

		// Get user roles from context
		userRoles := m.getUserRoles(c)
		if userRoles == nil {
			m.handleAccessDenied(c, rbacCtx, "user roles not found in context")
			return
		}

		// Check if user has any of the required roles
		hasRole := m.checkRoles(userRoles, requiredRoles)
		if !hasRole {
			reason := fmt.Sprintf("user lacks required roles: %v (has: %v)", requiredRoles, userRoles)
			m.handleAccessDenied(c, rbacCtx, reason)
			return
		}

		// Log successful access if enabled
		if m.config.LogSuccesses {
			m.logAccessGranted(rbacCtx, fmt.Sprintf("role check passed: %v", requiredRoles))
		}

		if m.config.MetricsEnabled {
			m.metrics.IncrementAuthenticationSuccesses()
		}

		c.Next()
	}
}

// RequirePermission returns middleware that requires specific permissions
func (m *RBACMiddleware) RequirePermission(requiredPermissions ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		defer func() {
			if m.config.MetricsEnabled {
				m.metrics.RecordAuthenticationDuration(time.Since(start))
			}
		}()

		// Create RBAC context
		rbacCtx := m.createRBACContext(c, "", "permission_check")

		// Get user permissions from context
		userPermissions := m.getUserPermissions(c)
		if userPermissions == nil {
			m.handleAccessDenied(c, rbacCtx, "user permissions not found in context")
			return
		}

		// Check if user has all required permissions
		hasPermissions := m.checkPermissions(userPermissions, requiredPermissions)
		if !hasPermissions {
			reason := fmt.Sprintf("user lacks required permissions: %v (has: %v)", requiredPermissions, userPermissions)
			m.handleAccessDenied(c, rbacCtx, reason)
			return
		}

		// Log successful access if enabled
		if m.config.LogSuccesses {
			m.logAccessGranted(rbacCtx, fmt.Sprintf("permission check passed: %v", requiredPermissions))
		}

		if m.config.MetricsEnabled {
			m.metrics.IncrementAuthenticationSuccesses()
		}

		c.Next()
	}
}

// RequireResourceAccess returns middleware that requires access to specific resource
func (m *RBACMiddleware) RequireResourceAccess(resource string, action entity.PermissionAction) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		defer func() {
			if m.config.MetricsEnabled {
				m.metrics.RecordAuthenticationDuration(time.Since(start))
			}
		}()

		// Create RBAC context
		rbacCtx := m.createRBACContext(c, resource, string(action))

		// Create context with timeout
		ctx, cancel := context.WithTimeout(c.Request.Context(), m.timeout)
		defer cancel()

		// Get user ID from context
		userID := c.GetString("user_id")
		if userID == "" {
			m.handleAccessDenied(c, rbacCtx, "user ID not found in context")
			return
		}

		// Check resource access
		hasAccess, err := m.checkResourceAccess(ctx, userID, resource, action)
		if err != nil {
			m.handleRBACError(c, rbacCtx, err)
			return
		}

		if !hasAccess {
			reason := fmt.Sprintf("user lacks access to resource '%s' with action '%s'", resource, action)
			m.handleAccessDenied(c, rbacCtx, reason)
			return
		}

		// Log successful access if enabled
		if m.config.LogSuccesses {
			m.logAccessGranted(rbacCtx, fmt.Sprintf("resource access granted: %s:%s", resource, action))
		}

		if m.config.MetricsEnabled {
			m.metrics.IncrementAuthenticationSuccesses()
		}

		c.Next()
	}
}

// RequireAnyRole returns middleware that requires any of the specified roles
func (m *RBACMiddleware) RequireAnyRole(requiredRoles ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		defer func() {
			if m.config.MetricsEnabled {
				m.metrics.RecordAuthenticationDuration(time.Since(start))
			}
		}()

		// Create RBAC context
		rbacCtx := m.createRBACContext(c, "", "any_role_check")

		// Get user roles from context
		userRoles := m.getUserRoles(c)
		if userRoles == nil {
			m.handleAccessDenied(c, rbacCtx, "user roles not found in context")
			return
		}

		// Check if user has any of the required roles
		hasAnyRole := m.checkAnyRole(userRoles, requiredRoles)
		if !hasAnyRole {
			reason := fmt.Sprintf("user lacks any required roles: %v (has: %v)", requiredRoles, userRoles)
			m.handleAccessDenied(c, rbacCtx, reason)
			return
		}

		// Log successful access if enabled
		if m.config.LogSuccesses {
			m.logAccessGranted(rbacCtx, fmt.Sprintf("any role check passed: %v", requiredRoles))
		}

		if m.config.MetricsEnabled {
			m.metrics.IncrementAuthenticationSuccesses()
		}

		c.Next()
	}
}

// RequireAnyPermission returns middleware that requires any of the specified permissions
func (m *RBACMiddleware) RequireAnyPermission(requiredPermissions ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		defer func() {
			if m.config.MetricsEnabled {
				m.metrics.RecordAuthenticationDuration(time.Since(start))
			}
		}()

		// Create RBAC context
		rbacCtx := m.createRBACContext(c, "", "any_permission_check")

		// Get user permissions from context
		userPermissions := m.getUserPermissions(c)
		if userPermissions == nil {
			m.handleAccessDenied(c, rbacCtx, "user permissions not found in context")
			return
		}

		// Check if user has any of the required permissions
		hasAnyPermission := m.checkAnyPermission(userPermissions, requiredPermissions)
		if !hasAnyPermission {
			reason := fmt.Sprintf("user lacks any required permissions: %v (has: %v)", requiredPermissions, userPermissions)
			m.handleAccessDenied(c, rbacCtx, reason)
			return
		}

		// Log successful access if enabled
		if m.config.LogSuccesses {
			m.logAccessGranted(rbacCtx, fmt.Sprintf("any permission check passed: %v", requiredPermissions))
		}

		if m.config.MetricsEnabled {
			m.metrics.IncrementAuthenticationSuccesses()
		}

		c.Next()
	}
}

// createRBACContext creates RBAC context from Gin context
func (m *RBACMiddleware) createRBACContext(c *gin.Context, resource, action string) *RBACContext {
	return &RBACContext{
		UserID:      c.GetString("user_id"),
		Username:    c.GetString("username"),
		Roles:       m.getUserRoles(c),
		Permissions: m.getUserPermissions(c),
		Resource:    resource,
		Action:      action,
		Path:        c.Request.URL.Path,
		Method:      c.Request.Method,
		ClientIP:    c.ClientIP(),
		UserAgent:   c.GetHeader("User-Agent"),
		Timestamp:   time.Now(),
		Metadata:    make(map[string]string),
	}
}

// getUserRoles extracts user roles from context
func (m *RBACMiddleware) getUserRoles(c *gin.Context) []string {
	userRoles, exists := c.Get("user_roles")
	if !exists {
		return nil
	}

	roles, ok := userRoles.([]string)
	if !ok {
		m.logger.Error("Invalid user roles format in context", logger.Fields{
			"request_id": c.GetString("request_id"),
			"user_id":    c.GetString("user_id"),
			"type":       fmt.Sprintf("%T", userRoles),
		})
		return nil
	}

	return roles
}

// getUserPermissions extracts user permissions from context
func (m *RBACMiddleware) getUserPermissions(c *gin.Context) []string {
	userPermissions, exists := c.Get("user_permissions")
	if !exists {
		return nil
	}

	permissions, ok := userPermissions.([]string)
	if !ok {
		m.logger.Error("Invalid user permissions format in context", logger.Fields{
			"request_id": c.GetString("request_id"),
			"user_id":    c.GetString("user_id"),
			"type":       fmt.Sprintf("%T", userPermissions),
		})
		return nil
	}

	return permissions
}

// checkRoles checks if user has all required roles
func (m *RBACMiddleware) checkRoles(userRoles, requiredRoles []string) bool {
	for _, requiredRole := range requiredRoles {
		hasRole := false
		for _, userRole := range userRoles {
			if userRole == requiredRole {
				hasRole = true
				break
			}
		}
		if !hasRole {
			return false
		}
	}
	return true
}

// checkAnyRole checks if user has any of the required roles
func (m *RBACMiddleware) checkAnyRole(userRoles, requiredRoles []string) bool {
	for _, requiredRole := range requiredRoles {
		for _, userRole := range userRoles {
			if userRole == requiredRole {
				return true
			}
		}
	}
	return false
}

// checkPermissions checks if user has all required permissions
func (m *RBACMiddleware) checkPermissions(userPermissions, requiredPermissions []string) bool {
	for _, requiredPermission := range requiredPermissions {
		hasPermission := false
		for _, userPermission := range userPermissions {
			if userPermission == requiredPermission {
				hasPermission = true
				break
			}
		}
		if !hasPermission {
			return false
		}
	}
	return true
}

// checkAnyPermission checks if user has any of the required permissions
func (m *RBACMiddleware) checkAnyPermission(userPermissions, requiredPermissions []string) bool {
	for _, requiredPermission := range requiredPermissions {
		for _, userPermission := range userPermissions {
			if userPermission == requiredPermission {
				return true
			}
		}
	}
	return false
}

// checkResourceAccess checks if user has access to specific resource with action
func (m *RBACMiddleware) checkResourceAccess(ctx context.Context, userID string, resource string, action entity.PermissionAction) (bool, error) {
	// Parse user ID to UUID
	uuid, err := uuid.Parse(userID)
	if err != nil {
		return false, errors.NewErrorBuilder().
			Message("invalid user ID format").
			Code("RBAC_INVALID_USER_ID").
			Type(errors.ErrorTypeValidation).
			Cause(err).
			Build()
	}

	// Get user's effective permissions
	userPermissions, err := m.permissionRepo.GetUserEffectivePermissions(ctx, uuid)
	if err != nil {
		return false, errors.NewErrorBuilder().
			Message("failed to get user permissions").
			Code("RBAC_PERMISSION_FETCH_FAILED").
			Type(errors.ErrorTypeInternal).
			Cause(err).
			Build()
	}

	// Check if user has permission for the resource and action
	for _, permission := range userPermissions {
		if permission.Matches(action, entity.PermissionResource(resource)) {
			return true, nil
		}
	}

	return false, nil
}

// handleAccessDenied handles access denied scenarios
func (m *RBACMiddleware) handleAccessDenied(c *gin.Context, rbacCtx *RBACContext, reason string) {
	// Log denial if enabled
	if m.config.LogDenials {
		m.logAccessDenied(rbacCtx, reason)
	}

	// Record metrics if enabled
	if m.config.MetricsEnabled {
		m.metrics.IncrementAuthenticationFailures("access_denied")
	}

	// Audit log if enabled
	if m.config.AuditEnabled {
		m.auditAccessDenied(rbacCtx, reason)
	}

	c.JSON(http.StatusForbidden, gin.H{
		"error":   "ACCESS_DENIED",
		"message": "Insufficient permissions",
	})
	c.Abort()
}

// handleRBACError handles RBAC system errors
func (m *RBACMiddleware) handleRBACError(c *gin.Context, rbacCtx *RBACContext, err error) {
	// Log error
	m.logger.Error("RBAC system error", logger.Fields{
		"error":      err,
		"user_id":    rbacCtx.UserID,
		"resource":   rbacCtx.Resource,
		"action":     rbacCtx.Action,
		"request_id": c.GetString("request_id"),
	})

	// Record metrics if enabled
	if m.config.MetricsEnabled {
		m.metrics.IncrementAuthenticationFailures("rbac_error")
	}

	// Handle based on failure mode
	switch m.config.FailureMode {
	case RBACFailureModeStrict:
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "RBAC_ERROR",
			"message": "Access control system error",
		})
		c.Abort()
	case RBACFailureModePermissive:
		m.logger.Warn("RBAC error in permissive mode, allowing access", logger.Fields{
			"error":      err,
			"user_id":    rbacCtx.UserID,
			"request_id": c.GetString("request_id"),
		})
		c.Next()
	case RBACFailureModeLogging:
		m.logger.Error("RBAC error in logging mode, allowing access", logger.Fields{
			"error":      err,
			"user_id":    rbacCtx.UserID,
			"request_id": c.GetString("request_id"),
		})
		c.Next()
	default:
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "RBAC_ERROR",
			"message": "Access control system error",
		})
		c.Abort()
	}
}

// logAccessGranted logs successful access
func (m *RBACMiddleware) logAccessGranted(rbacCtx *RBACContext, reason string) {
	m.logger.Info("Access granted", logger.Fields{
		"user_id":    rbacCtx.UserID,
		"username":   rbacCtx.Username,
		"resource":   rbacCtx.Resource,
		"action":     rbacCtx.Action,
		"path":       rbacCtx.Path,
		"method":     rbacCtx.Method,
		"client_ip":  rbacCtx.ClientIP,
		"reason":     reason,
		"timestamp":  rbacCtx.Timestamp,
	})
}

// logAccessDenied logs access denials
func (m *RBACMiddleware) logAccessDenied(rbacCtx *RBACContext, reason string) {
	m.logger.Warn("Access denied", logger.Fields{
		"user_id":    rbacCtx.UserID,
		"username":   rbacCtx.Username,
		"resource":   rbacCtx.Resource,
		"action":     rbacCtx.Action,
		"path":       rbacCtx.Path,
		"method":     rbacCtx.Method,
		"client_ip":  rbacCtx.ClientIP,
		"user_agent": rbacCtx.UserAgent,
		"reason":     reason,
		"timestamp":  rbacCtx.Timestamp,
	})
}

// auditAccessDenied creates audit log for access denials
func (m *RBACMiddleware) auditAccessDenied(rbacCtx *RBACContext, reason string) {
	// This would typically integrate with an audit logging system
	m.logger.Info("AUDIT: Access denied", logger.Fields{
		"event_type": "access_denied",
		"user_id":    rbacCtx.UserID,
		"username":   rbacCtx.Username,
		"resource":   rbacCtx.Resource,
		"action":     rbacCtx.Action,
		"path":       rbacCtx.Path,
		"method":     rbacCtx.Method,
		"client_ip":  rbacCtx.ClientIP,
		"user_agent": rbacCtx.UserAgent,
		"reason":     reason,
		"timestamp":  rbacCtx.Timestamp,
		"roles":      strings.Join(rbacCtx.Roles, ","),
		"permissions": strings.Join(rbacCtx.Permissions, ","),
	})
}

// Helper functions for creating middleware instances

// RequireRole creates a role-based access control middleware
func RequireRole(userRepo repository.UserRepository, roleRepo repository.RoleRepository, permissionRepo repository.PermissionRepository, logger logger.Logger, metrics metrics.Metrics, roles ...string) gin.HandlerFunc {
	middleware := NewRBACMiddleware(&RBACConfig{
		UserRepository:       userRepo,
		RoleRepository:       roleRepo,
		PermissionRepository: permissionRepo,
		Logger:               logger,
		Metrics:              metrics,
	})
	return middleware.RequireRole(roles...)
}

// RequirePermission creates a permission-based access control middleware
func RequirePermission(userRepo repository.UserRepository, roleRepo repository.RoleRepository, permissionRepo repository.PermissionRepository, logger logger.Logger, metrics metrics.Metrics, permissions ...string) gin.HandlerFunc {
	middleware := NewRBACMiddleware(&RBACConfig{
		UserRepository:       userRepo,
		RoleRepository:       roleRepo,
		PermissionRepository: permissionRepo,
		Logger:               logger,
		Metrics:              metrics,
	})
	return middleware.RequirePermission(permissions...)
}

// RequireManagerRole creates a middleware that requires manager role
func RequireManagerRole(userRepo repository.UserRepository, roleRepo repository.RoleRepository, permissionRepo repository.PermissionRepository, logger logger.Logger, metrics metrics.Metrics) gin.HandlerFunc {
	return RequireRole(userRepo, roleRepo, permissionRepo, logger, metrics, "manager")
}

// RequireUserRole creates a middleware that requires user role
func RequireUserRole(userRepo repository.UserRepository, roleRepo repository.RoleRepository, permissionRepo repository.PermissionRepository, logger logger.Logger, metrics metrics.Metrics) gin.HandlerFunc {
	return RequireRole(userRepo, roleRepo, permissionRepo, logger, metrics, "user")
}

// RequireResourceAccess creates a resource-based access control middleware
func RequireResourceAccess(userRepo repository.UserRepository, roleRepo repository.RoleRepository, permissionRepo repository.PermissionRepository, logger logger.Logger, metrics metrics.Metrics, resource string, action entity.PermissionAction) gin.HandlerFunc {
	middleware := NewRBACMiddleware(&RBACConfig{
		UserRepository:       userRepo,
		RoleRepository:       roleRepo,
		PermissionRepository: permissionRepo,
		Logger:               logger,
		Metrics:              metrics,
	})
	return middleware.RequireResourceAccess(resource, action)
}

// RequireAnyRole creates a middleware that requires any of the specified roles
func RequireAnyRole(userRepo repository.UserRepository, roleRepo repository.RoleRepository, permissionRepo repository.PermissionRepository, logger logger.Logger, metrics metrics.Metrics, roles ...string) gin.HandlerFunc {
	middleware := NewRBACMiddleware(&RBACConfig{
		UserRepository:       userRepo,
		RoleRepository:       roleRepo,
		PermissionRepository: permissionRepo,
		Logger:               logger,
		Metrics:              metrics,
	})
	return middleware.RequireAnyRole(roles...)
}

// RequireAnyPermission creates a middleware that requires any of the specified permissions
func RequireAnyPermission(userRepo repository.UserRepository, roleRepo repository.RoleRepository, permissionRepo repository.PermissionRepository, logger logger.Logger, metrics metrics.Metrics, permissions ...string) gin.HandlerFunc {
	middleware := NewRBACMiddleware(&RBACConfig{
		UserRepository:       userRepo,
		RoleRepository:       roleRepo,
		PermissionRepository: permissionRepo,
		Logger:               logger,
		Metrics:              metrics,
	})
	return middleware.RequireAnyPermission(permissions...)
}