package router

import (
	"time"

	"github.com/gin-gonic/gin"

	"github.com/golang-devlab-boilerplate/internal/presentation/http/handler"
	"github.com/golang-devlab-boilerplate/internal/presentation/http/middleware"
	"github.com/golang-devlab-boilerplate/pkg/logger"
	"github.com/golang-devlab-boilerplate/pkg/metrics"
)

// AdminRouterConfig holds configuration for admin routes
type AdminRouterConfig struct {
	AdminHandler   *handler.AdminHandler
	AuthMiddleware gin.HandlerFunc
	RBACMiddleware gin.HandlerFunc
	Logger         logger.Logger
	Metrics        metrics.Metrics
	RequestTimeout time.Duration
	MaxRequestSize int64
	RateLimit      *AdminRateLimitConfig
}

// AdminRateLimitConfig defines rate limiting configuration for admin endpoints
type AdminRateLimitConfig struct {
	GetUsersLimit      int // requests per minute for getting users
	CreateUserLimit    int // requests per minute for creating users
	SuspendUserLimit   int // requests per minute for suspending users
	AssignRolesLimit   int // requests per minute for assigning roles
	BulkUpdateLimit    int // requests per minute for bulk updates
	SystemMetricsLimit int // requests per minute for system metrics
}

// DefaultAdminRateLimitConfig returns default rate limiting configuration for admin routes
func DefaultAdminRateLimitConfig() *AdminRateLimitConfig {
	return &AdminRateLimitConfig{
		GetUsersLimit:      100, // 100 user retrievals per minute
		CreateUserLimit:    20,  // 20 user creations per minute
		SuspendUserLimit:   10,  // 10 user suspensions per minute
		AssignRolesLimit:   30,  // 30 role assignments per minute
		BulkUpdateLimit:    5,   // 5 bulk updates per minute
		SystemMetricsLimit: 60,  // 60 system metrics requests per minute
	}
}

// SetupAdminRoutes configures admin management routes with RBAC
func SetupAdminRoutes(router *gin.RouterGroup, config *AdminRouterConfig) {
	// Validate configuration
	if config == nil {
		panic("admin router configuration cannot be nil")
	}
	if config.AdminHandler == nil {
		panic("admin handler cannot be nil")
	}
	if config.AuthMiddleware == nil {
		panic("auth middleware cannot be nil")
	}
	if config.RBACMiddleware == nil {
		panic("RBAC middleware cannot be nil")
	}

	// Set default rate limits if not provided
	if config.RateLimit == nil {
		config.RateLimit = DefaultAdminRateLimitConfig()
	}

	// Set default timeout if not provided
	if config.RequestTimeout == 0 {
		config.RequestTimeout = 30 * time.Second
	}

	// Set default max request size if not provided
	if config.MaxRequestSize == 0 {
		config.MaxRequestSize = 2 << 20 // 2MB for admin operations
	}

	// Create middleware instances
	requestIDMiddleware := middleware.NewDefaultRequestIDMiddleware(config.Logger, config.Metrics)
	loggingMiddleware := middleware.NewDefaultLoggingMiddleware(config.Logger, config.Metrics)
	securityMiddleware := middleware.Security(config.Logger)

	// Common middleware for all admin routes
	commonMiddleware := []gin.HandlerFunc{
		requestIDMiddleware.RequestID(),
		loggingMiddleware.Logging(),
		securityMiddleware,
		config.AuthMiddleware, // Authentication required
		config.RBACMiddleware, // Admin role required
	}

	// Apply common middleware to the router group
	for _, mw := range commonMiddleware {
		router.Use(mw)
	}

	// Admin user management routes
	{
		// GET /admin/users - Get all users with admin privileges
		router.GET("/users",
			middleware.NewIPRateLimit(float64(config.RateLimit.GetUsersLimit)/60.0, config.RateLimit.GetUsersLimit, config.Logger, config.Metrics),
			config.AdminHandler.GetUsers,
		)

		// POST /admin/users - Create user as admin
		router.POST("/users",
			middleware.NewIPRateLimit(float64(config.RateLimit.CreateUserLimit)/60.0, config.RateLimit.CreateUserLimit, config.Logger, config.Metrics),
			config.AdminHandler.CreateUser,
		)

		// POST /admin/users/:id/suspend - Suspend user
		router.POST("/users/:id/suspend",
			middleware.NewIPRateLimit(float64(config.RateLimit.SuspendUserLimit)/60.0, config.RateLimit.SuspendUserLimit, config.Logger, config.Metrics),
			config.AdminHandler.SuspendUser,
		)

		// POST /admin/users/:id/roles - Assign roles to user
		router.POST("/users/:id/roles",
			middleware.NewIPRateLimit(float64(config.RateLimit.AssignRolesLimit)/60.0, config.RateLimit.AssignRolesLimit, config.Logger, config.Metrics),
			config.AdminHandler.AssignRoles,
		)

		// PUT /admin/users/bulk - Bulk update users
		router.PUT("/users/bulk",
			middleware.NewIPRateLimit(float64(config.RateLimit.BulkUpdateLimit)/60.0, config.RateLimit.BulkUpdateLimit, config.Logger, config.Metrics),
			config.AdminHandler.BulkUpdateUsers,
		)
	}

	// Admin system management routes
	{
		// GET /admin/system/metrics - Get system metrics
		router.GET("/system/metrics",
			middleware.NewIPRateLimit(float64(config.RateLimit.SystemMetricsLimit)/60.0, config.RateLimit.SystemMetricsLimit, config.Logger, config.Metrics),
			config.AdminHandler.GetSystemMetrics,
		)
	}

	// Log route setup
	if config.Logger != nil {
		config.Logger.Info("Admin routes configured successfully")
	}
}
