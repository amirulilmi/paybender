package router

import (
	"time"

	"github.com/gin-gonic/gin"

	"github.com/golang-devlab-boilerplate/internal/presentation/http/handler"
	"github.com/golang-devlab-boilerplate/internal/presentation/http/middleware"

	// "github.com/golang-devlab-boilerplate/pkg/config"
	"github.com/golang-devlab-boilerplate/pkg/logger"
	"github.com/golang-devlab-boilerplate/pkg/metrics"
)

// UserRouterConfig holds configuration for user routes
type UserRouterConfig struct {
	UserHandler    *handler.UserHandler
	AuthMiddleware gin.HandlerFunc
	Logger         logger.Logger
	Metrics        metrics.Metrics
	RequestTimeout time.Duration
	MaxRequestSize int64
	RateLimit      *UserRateLimitConfig
}

// UserRateLimitConfig defines rate limiting configuration for user endpoints
type UserRateLimitConfig struct {
	CreateUserLimit int // requests per minute for creating users
	UpdateUserLimit int // requests per minute for updating users
	GetUserLimit    int // requests per minute for getting users
	DeleteUserLimit int // requests per minute for deleting users
	ListUsersLimit  int // requests per minute for listing users
}

// DefaultUserRateLimitConfig returns default rate limiting configuration for user routes
func DefaultUserRateLimitConfig() *UserRateLimitConfig {
	return &UserRateLimitConfig{
		CreateUserLimit: 10,  // 10 user creations per minute
		UpdateUserLimit: 20,  // 20 user updates per minute
		GetUserLimit:    100, // 100 user retrievals per minute
		DeleteUserLimit: 5,   // 5 user deletions per minute
		ListUsersLimit:  50,  // 50 user list requests per minute
	}
}

// SetupUserRoutes configures user management routes
func SetupUserRoutes(router *gin.RouterGroup, config *UserRouterConfig) {
	// Validate configuration
	if config == nil {
		panic("user router configuration cannot be nil")
	}
	if config.UserHandler == nil {
		panic("user handler cannot be nil")
	}
	if config.AuthMiddleware == nil {
		panic("auth middleware cannot be nil")
	}

	// Set default rate limits if not provided
	if config.RateLimit == nil {
		config.RateLimit = DefaultUserRateLimitConfig()
	}

	// Set default timeout if not provided
	if config.RequestTimeout == 0 {
		config.RequestTimeout = 30 * time.Second
	}

	// Set default max request size if not provided
	if config.MaxRequestSize == 0 {
		config.MaxRequestSize = 1 << 20 // 1MB
	}

	// Create middleware instances
	requestIDMiddleware := middleware.NewDefaultRequestIDMiddleware(config.Logger, config.Metrics)
	loggingMiddleware := middleware.NewDefaultLoggingMiddleware(config.Logger, config.Metrics)
	securityMiddleware := middleware.Security(config.Logger)

	// Common middleware for all user routes
	commonMiddleware := []gin.HandlerFunc{
		requestIDMiddleware.RequestID(),
		loggingMiddleware.Logging(),
		securityMiddleware,
		config.AuthMiddleware, // All user routes require authentication
	}

	// Apply common middleware to the router group
	for _, mw := range commonMiddleware {
		router.Use(mw)
	}

	// User management routes
	{
		// POST /users - Create a new user
		router.POST("/users",
			middleware.NewIPRateLimit(float64(config.RateLimit.CreateUserLimit)/60.0, config.RateLimit.CreateUserLimit, config.Logger, config.Metrics),
			config.UserHandler.CreateUser,
		)

		// GET /users - List users with pagination and filtering
		router.GET("/users",
			middleware.NewIPRateLimit(float64(config.RateLimit.ListUsersLimit)/60.0, config.RateLimit.ListUsersLimit, config.Logger, config.Metrics),
			config.UserHandler.ListUsers,
		)

		// GET /users/:id - Get user by ID
		router.GET("/users/:id",
			middleware.NewIPRateLimit(float64(config.RateLimit.GetUserLimit)/60.0, config.RateLimit.GetUserLimit, config.Logger, config.Metrics),
			config.UserHandler.GetUser,
		)

		// PUT /users/:id - Update user by ID
		router.PUT("/users/:id",
			middleware.NewIPRateLimit(float64(config.RateLimit.UpdateUserLimit)/60.0, config.RateLimit.UpdateUserLimit, config.Logger, config.Metrics),
			config.UserHandler.UpdateUser,
		)

		// DELETE /users/:id - Delete user by ID
		router.DELETE("/users/:id",
			middleware.NewIPRateLimit(float64(config.RateLimit.DeleteUserLimit)/60.0, config.RateLimit.DeleteUserLimit, config.Logger, config.Metrics),
			config.UserHandler.DeleteUser,
		)
	}

	// Log route setup
	if config.Logger != nil {
		config.Logger.Info("User routes configured successfully")
	}
}
