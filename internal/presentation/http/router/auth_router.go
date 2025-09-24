// Package router provides HTTP routing configuration for authentication endpoints
// This package implements authentication route setup with proper middleware chain,
// request validation, rate limiting, and comprehensive error handling.
package router

import (
	"errors"

	"github.com/gin-gonic/gin"

	"github.com/golang-devlab-boilerplate/internal/presentation/http/handler"
	"github.com/golang-devlab-boilerplate/internal/presentation/http/middleware"
	"github.com/golang-devlab-boilerplate/pkg/logger"
	"github.com/golang-devlab-boilerplate/pkg/metrics"
)

// AuthRouterConfig holds configuration for authentication routes
type AuthRouterConfig struct {
	AuthHandler     *handler.AuthHandler
	AuthMiddleware  *middleware.AuthMiddleware
	Logger          logger.Logger
	Metrics         metrics.Metrics
	RateLimitConfig *RateLimitConfig
}

// RateLimitConfig defines rate limiting configuration for auth endpoints
type RateLimitConfig struct {
	LoginLimit         int // requests per minute for login
	RegisterLimit      int // requests per minute for registration
	PasswordResetLimit int // requests per minute for password reset
	EmailVerifyLimit   int // requests per minute for email verification
	RefreshTokenLimit  int // requests per minute for token refresh
}

// DefaultAuthRateLimitConfig returns default rate limiting configuration
func DefaultAuthRateLimitConfig() *RateLimitConfig {
	return &RateLimitConfig{
		LoginLimit:         10, // 10 login attempts per minute
		RegisterLimit:      5,  // 5 registrations per minute
		PasswordResetLimit: 3,  // 3 password reset requests per minute
		EmailVerifyLimit:   10, // 10 email verification attempts per minute
		RefreshTokenLimit:  30, // 30 token refresh requests per minute
	}
}

// SetupAuthRoutes configures all authentication-related routes
// This function sets up the complete authentication routing with:
// - Public routes (login, register, password reset)
// - Protected routes (logout, change password)
// - Rate limiting per endpoint type
// - Request validation and error handling
// - Comprehensive logging and metrics
func SetupAuthRoutes(router *gin.RouterGroup, config *AuthRouterConfig) {
	if config == nil {
		panic("AuthRouterConfig cannot be nil")
	}

	if config.AuthHandler == nil {
		panic("AuthHandler cannot be nil")
	}

	if config.RateLimitConfig == nil {
		config.RateLimitConfig = DefaultAuthRateLimitConfig()
	}

	// Create auth route group
	auth := router.Group("/auth")
	{
		// Create middleware instances
		requestIDMiddleware := middleware.NewDefaultRequestIDMiddleware(config.Logger, config.Metrics)
		loggingMiddleware := middleware.NewDefaultLoggingMiddleware(config.Logger, config.Metrics)
		securityMiddleware := middleware.Security(config.Logger)

		// Apply common middleware for all auth routes
		auth.Use(requestIDMiddleware.RequestID())
		auth.Use(loggingMiddleware.Logging())
		auth.Use(securityMiddleware)

		// Public authentication routes (no auth required)
		public := auth.Group("/")
		{
			// Login endpoint with rate limiting
			public.POST("/login",
				middleware.NewIPRateLimit(float64(config.RateLimitConfig.LoginLimit)/60.0, config.RateLimitConfig.LoginLimit, config.Logger, config.Metrics),
				config.AuthHandler.Login,
			)

			// Registration endpoint with rate limiting
			public.POST("/register",
				middleware.NewIPRateLimit(float64(config.RateLimitConfig.RegisterLimit)/60.0, config.RateLimitConfig.RegisterLimit, config.Logger, config.Metrics),
				config.AuthHandler.Register,
			)

			// Token refresh endpoint
			public.POST("/refresh",
				middleware.NewIPRateLimit(float64(config.RateLimitConfig.RefreshTokenLimit)/60.0, config.RateLimitConfig.RefreshTokenLimit, config.Logger, config.Metrics),
				config.AuthHandler.RefreshToken,
			)

			// Email verification endpoint
			public.POST("/verify-email",
				middleware.NewIPRateLimit(float64(config.RateLimitConfig.EmailVerifyLimit)/60.0, config.RateLimitConfig.EmailVerifyLimit, config.Logger, config.Metrics),
				config.AuthHandler.VerifyEmail,
			)

			// Password reset request endpoint
			public.POST("/forgot-password",
				middleware.NewIPRateLimit(float64(config.RateLimitConfig.PasswordResetLimit)/60.0, config.RateLimitConfig.PasswordResetLimit, config.Logger, config.Metrics),
				config.AuthHandler.ForgotPassword,
			)

			// Password reset confirmation endpoint
			public.POST("/reset-password",
				middleware.NewIPRateLimit(float64(config.RateLimitConfig.PasswordResetLimit)/60.0, config.RateLimitConfig.PasswordResetLimit, config.Logger, config.Metrics),
				config.AuthHandler.ResetPassword,
			)
		}

		// Protected authentication routes (require valid JWT)
		protected := auth.Group("/")
		protected.Use(config.AuthMiddleware.RequireAuth())
		{
			// Logout endpoint (requires authentication)
			protected.POST("/logout",
				config.AuthHandler.Logout,
			)

			// Change password endpoint (requires authentication)
			protected.POST("/change-password",
				middleware.NewIPRateLimit(5.0/60.0, 5, config.Logger, config.Metrics), // 5 password changes per minute
				config.AuthHandler.ChangePassword,
			)
		}
	}

	// Log route setup completion
	config.Logger.Info("Authentication routes configured successfully", logger.Fields{
		"routes_count":     8,
		"public_routes":    6,
		"protected_routes": 2,
		"rate_limits": map[string]int{
			"login":           config.RateLimitConfig.LoginLimit,
			"register":        config.RateLimitConfig.RegisterLimit,
			"password_reset":  config.RateLimitConfig.PasswordResetLimit,
			"email_verify":    config.RateLimitConfig.EmailVerifyLimit,
			"refresh_token":   config.RateLimitConfig.RefreshTokenLimit,
			"change_password": 5,
		},
	})
}

// ValidateAuthRouterConfig validates the authentication router configuration
func ValidateAuthRouterConfig(config *AuthRouterConfig) error {
	if config == nil {
		return errors.New("auth router config cannot be nil")
	}

	if config.AuthHandler == nil {
		return errors.New("auth handler cannot be nil")
	}

	if config.AuthMiddleware == nil {
		return errors.New("auth middleware cannot be nil")
	}

	if config.Logger == nil {
		return errors.New("logger cannot be nil")
	}

	if config.Metrics == nil {
		return errors.New("metrics cannot be nil")
	}

	if config.RateLimitConfig != nil {
		if config.RateLimitConfig.LoginLimit <= 0 {
			return errors.New("login rate limit must be positive")
		}
		if config.RateLimitConfig.RegisterLimit <= 0 {
			return errors.New("register rate limit must be positive")
		}
		if config.RateLimitConfig.PasswordResetLimit <= 0 {
			return errors.New("password reset rate limit must be positive")
		}
		if config.RateLimitConfig.EmailVerifyLimit <= 0 {
			return errors.New("email verify rate limit must be positive")
		}
		if config.RateLimitConfig.RefreshTokenLimit <= 0 {
			return errors.New("refresh token rate limit must be positive")
		}
	}

	return nil
}
