package router

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-contrib/gzip"
	"github.com/gin-contrib/requestid"
	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	"github.com/golang-devlab-boilerplate/internal/infrastructure/config"
	"github.com/golang-devlab-boilerplate/internal/presentation/http/handler"
	"github.com/golang-devlab-boilerplate/internal/presentation/http/middleware"
	"github.com/golang-devlab-boilerplate/pkg/logger"
	"github.com/golang-devlab-boilerplate/pkg/metrics"

	// Import swagger docs
	_ "github.com/golang-devlab-boilerplate/docs/swagger"
)

// RouterConfig holds configuration for the HTTP router
type RouterConfig struct {
	Config              *config.Config
	Logger              logger.Logger
	Metrics             metrics.Metrics
	AuthHandler         *handler.AuthHandler
	UserHandler         *handler.UserHandler
	AdminHandler        *handler.AdminHandler
	HealthHandler       *handler.HealthHandler
	AuthMiddleware      *middleware.AuthMiddleware
	RBACMiddleware      *middleware.RBACMiddleware
	SecurityMiddleware  *middleware.SecurityMiddleware
	CORSMiddleware      *middleware.CORSMiddleware
	RecoveryMiddleware  *middleware.RecoveryMiddleware
	RequestIDMiddleware *middleware.RequestIDMiddleware
	RequestTimeout      time.Duration
	MaxRequestSize      int64
	TrustedProxies      []string
	EnableProfiling     bool
}

// Router wraps gin.Engine with additional functionality
type Router struct {
	engine   *gin.Engine
	config   *RouterConfig
	logger   logger.Logger
	metrics  metrics.Metrics
	server   *http.Server
	shutdown chan struct{}
}

// NewRouter creates a new HTTP router with all middleware and routes configured
func NewRouter(cfg *RouterConfig) (*Router, error) {
	if cfg == nil {
		return nil, fmt.Errorf("router config cannot be nil")
	}

	// Validate required dependencies
	if err := validateConfig(cfg); err != nil {
		return nil, fmt.Errorf("invalid router config: %w", err)
	}

	// Set gin mode based on environment
	setGinMode(cfg.Config.App.Environment)

	// Create gin engine
	engine := gin.New()

	// Configure trusted proxies
	if len(cfg.TrustedProxies) > 0 {
		if err := engine.SetTrustedProxies(cfg.TrustedProxies); err != nil {
			cfg.Logger.Error("Failed to set trusted proxies", logger.Fields{
				"error":   err.Error(),
				"proxies": cfg.TrustedProxies,
			})
		}
	}

	// Create router instance
	router := &Router{
		engine:   engine,
		config:   cfg,
		logger:   cfg.Logger,
		metrics:  cfg.Metrics,
		shutdown: make(chan struct{}),
	}

	// Setup middleware chain
	if err := router.setupMiddleware(); err != nil {
		return nil, fmt.Errorf("failed to setup middleware: %w", err)
	}

	// Setup routes
	if err := router.setupRoutes(); err != nil {
		return nil, fmt.Errorf("failed to setup routes: %w", err)
	}

	// Setup HTTP server
	router.setupServer()

	return router, nil
}

// setupMiddleware configures the middleware chain in the correct order
func (r *Router) setupMiddleware() error {
	// Recovery middleware (should be first to catch panics)
	recoveryConfig := &middleware.RecoveryMiddlewareConfig{
		Logger:       r.logger,
		Metrics:      r.metrics,
		IncludeStack: r.config.Config.App.Environment != "production",
	}
	recoveryMiddleware := middleware.NewRecoveryMiddleware(recoveryConfig)
	r.engine.Use(recoveryMiddleware.Recovery())

	// Request ID middleware (early for tracing)
	r.engine.Use(requestid.New())

	// Create logging middleware instance
	loggingMiddleware := middleware.NewDefaultLoggingMiddleware(r.logger, r.metrics)
	r.engine.Use(loggingMiddleware.Logging())

	// Security middleware
	securityMiddleware := middleware.Security(r.logger)
	r.engine.Use(securityMiddleware)

	// CORS middleware
	r.engine.Use(r.setupCORS())

	// Compression middleware
	r.engine.Use(gzip.Gzip(gzip.DefaultCompression))

	// Rate limiting middleware
	globalRateLimit := middleware.NewDefaultRateLimit(r.logger, r.metrics)
	r.engine.Use(globalRateLimit)

	// Request size limit middleware
	if r.config.MaxRequestSize > 0 {
		r.engine.Use(func(c *gin.Context) {
			c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, r.config.MaxRequestSize)
			c.Next()
		})
	}

	return nil
}

// setupCORS configures CORS middleware
func (r *Router) setupCORS() gin.HandlerFunc {
	corsConfig := cors.Config{
		AllowOrigins: []string{"*"}, // Default to allow all origins in development
		AllowMethods: []string{"GET", "POST", "PUT", "PATCH", "DELETE", "HEAD", "OPTIONS"},
		AllowHeaders: []string{
			"Origin",
			"Content-Length",
			"Content-Type",
			"Accept",
			"Authorization",
			"X-Requested-With",
			"X-Request-ID",
			"X-API-Key",
		},
		ExposeHeaders: []string{
			"Content-Length",
			"Content-Type",
			"X-Request-ID",
			"X-RateLimit-Limit",
			"X-RateLimit-Remaining",
			"X-RateLimit-Reset",
		},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}

	// Allow all origins in development
	if r.config.Config.App.Environment == "development" {
		corsConfig.AllowOrigins = nil // Clear specific origins when allowing all
		corsConfig.AllowAllOrigins = true
		corsConfig.AllowCredentials = false // Cannot be true when AllowAllOrigins is true
	}

	return cors.New(corsConfig)
}

// setupRoutes configures all application routes
func (r *Router) setupRoutes() error {
	// Health check routes (no authentication required)
	r.setupHealthRoutes()

	// API version 1 routes
	v1 := r.engine.Group("/api/v1")
	{
		// Authentication routes (no auth middleware)
		authConfig := &AuthRouterConfig{
			AuthHandler:     r.config.AuthHandler,
			AuthMiddleware:  r.config.AuthMiddleware,
			Logger:          r.logger,
			Metrics:         r.metrics,
			RateLimitConfig: DefaultAuthRateLimitConfig(),
		}
		SetupAuthRoutes(v1, authConfig)

		// User routes (requires authentication)
		var authMiddleware gin.HandlerFunc
		if r.config.AuthMiddleware != nil {
			authMiddleware = r.config.AuthMiddleware.RequireAuth()
		}
		userConfig := &UserRouterConfig{
			UserHandler:    r.config.UserHandler,
			AuthMiddleware: authMiddleware,
			Logger:         r.logger,
			Metrics:        r.metrics,
			RequestTimeout: r.config.RequestTimeout,
			MaxRequestSize: r.config.MaxRequestSize,
			RateLimit:      DefaultUserRateLimitConfig(),
		}
		SetupUserRoutes(v1, userConfig)

		// Admin routes (requires authentication and admin role)
		var adminAuthMiddleware gin.HandlerFunc
		var rbacMiddleware gin.HandlerFunc
		if r.config.AuthMiddleware != nil {
			adminAuthMiddleware = r.config.AuthMiddleware.RequireAuth()
		}
		if r.config.RBACMiddleware != nil {
			rbacMiddleware = r.config.RBACMiddleware.RequireRole("admin")
		}
		adminConfig := &AdminRouterConfig{
			AdminHandler:   r.config.AdminHandler,
			AuthMiddleware: adminAuthMiddleware,
			RBACMiddleware: rbacMiddleware,
			Logger:         r.logger,
			Metrics:        r.metrics,
			RequestTimeout: r.config.RequestTimeout,
			MaxRequestSize: r.config.MaxRequestSize,
			RateLimit:      DefaultAdminRateLimitConfig(),
		}
		// Create admin subgroup to avoid path conflicts
		adminGroup := v1.Group("/admin")
		SetupAdminRoutes(adminGroup, adminConfig)
	}

	// Setup profiling routes if enabled
	if r.config.EnableProfiling && r.config.Config.App.Environment != "production" {
		r.setupProfilingRoutes()
	}

	// Setup metrics endpoint
	r.setupMetricsRoutes()

	// Setup Swagger documentation if enabled and not in production
	enableSwagger := r.config.Config.App.IsFeatureEnabled("enable_swagger")
	r.logger.Info("Checking Swagger configuration", logger.Fields{
		"enable_swagger": enableSwagger,
		"environment":    r.config.Config.App.Environment,
		"condition_met":  enableSwagger && r.config.Config.App.Environment != "production",
	})
	if enableSwagger && r.config.Config.App.Environment != "production" {
		r.setupSwaggerRoutes()
	}

	// Setup 404 handler
	r.engine.NoRoute(func(c *gin.Context) {
		c.JSON(http.StatusNotFound, gin.H{
			"error":   "Route not found",
			"code":    "ROUTE_NOT_FOUND",
			"path":    c.Request.URL.Path,
			"method":  c.Request.Method,
			"version": "v1",
		})
	})

	// Setup 405 handler
	r.engine.NoMethod(func(c *gin.Context) {
		c.JSON(http.StatusMethodNotAllowed, gin.H{
			"error":  "Method not allowed",
			"code":   "METHOD_NOT_ALLOWED",
			"path":   c.Request.URL.Path,
			"method": c.Request.Method,
		})
	})

	return nil
}

// setupHealthRoutes configures health check endpoints
func (r *Router) setupHealthRoutes() {
	health := r.engine.Group("/health")
	{
		health.GET("/live", r.config.HealthHandler.Health)   // Use Health method
		health.GET("/ready", r.config.HealthHandler.Ready)   // Use Ready method
		health.GET("/status", r.config.HealthHandler.Health) // Use Health method for status too
	}

	// Root health check
	r.engine.GET("/", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"service": r.config.Config.App.Name,
			"version": r.config.Config.App.Version,
			"status":  "healthy",
			"time":    time.Now().UTC().Format(time.RFC3339),
		})
	})
}

// setupProfilingRoutes configures profiling endpoints for development
func (r *Router) setupProfilingRoutes() {
	pprof := r.engine.Group("/debug/pprof")
	{
		pprof.GET("/", gin.WrapH(http.DefaultServeMux))
		pprof.GET("/cmdline", gin.WrapH(http.DefaultServeMux))
		pprof.GET("/profile", gin.WrapH(http.DefaultServeMux))
		pprof.POST("/symbol", gin.WrapH(http.DefaultServeMux))
		pprof.GET("/symbol", gin.WrapH(http.DefaultServeMux))
		pprof.GET("/trace", gin.WrapH(http.DefaultServeMux))
		pprof.GET("/allocs", gin.WrapH(http.DefaultServeMux))
		pprof.GET("/block", gin.WrapH(http.DefaultServeMux))
		pprof.GET("/goroutine", gin.WrapH(http.DefaultServeMux))
		pprof.GET("/heap", gin.WrapH(http.DefaultServeMux))
		pprof.GET("/mutex", gin.WrapH(http.DefaultServeMux))
		pprof.GET("/threadcreate", gin.WrapH(http.DefaultServeMux))
	}
}

// setupMetricsRoutes configures metrics endpoint
func (r *Router) setupMetricsRoutes() {
	// Metrics are now served by Prometheus provider on port 9090
	// No need for a separate /metrics endpoint on the main API port
	// Prometheus metrics are available at http://localhost:9090/metrics
}

// setupSwaggerRoutes configures Swagger UI endpoint
func (r *Router) setupSwaggerRoutes() {
	// Swagger UI endpoint with authorization persistence
	r.engine.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler,
		ginSwagger.PersistAuthorization(true),
		ginSwagger.DocExpansion("none"),
		ginSwagger.DeepLinking(true),
		ginSwagger.DefaultModelsExpandDepth(-1),
		ginSwagger.URL("http://localhost:8080/swagger/doc.json"),
	))

	// Log swagger setup
	r.logger.Info("Swagger UI configured", logger.Fields{
		"endpoint":    "/swagger/index.html",
		"environment": r.config.Config.App.Environment,
		"auth_persist": true,
		"swagger_url": "http://localhost:8080/swagger/doc.json",
	})
}

// setupServer configures the HTTP server
func (r *Router) setupServer() {
	r.server = &http.Server{
		Addr:           fmt.Sprintf(":%d", r.config.Config.Server.Port),
		Handler:        r.engine,
		ReadTimeout:    time.Duration(r.config.Config.Server.ReadTimeout) * time.Second,
		WriteTimeout:   time.Duration(r.config.Config.Server.WriteTimeout) * time.Second,
		IdleTimeout:    time.Duration(r.config.Config.Server.IdleTimeout) * time.Second,
		MaxHeaderBytes: r.config.Config.Server.MaxHeaderBytes,
	}
}

// Start starts the HTTP server
func (r *Router) Start() error {
	r.logger.Info("Starting HTTP server", logger.Fields{
		"port":        r.config.Config.Server.Port,
		"environment": r.config.Config.App.Environment,
		"service":     r.config.Config.App.Name,
		"version":     r.config.Config.App.Version,
	})

	if err := r.server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		return fmt.Errorf("failed to start server: %w", err)
	}

	return nil
}

// StartTLS starts the HTTPS server
func (r *Router) StartTLS(certFile, keyFile string) error {
	r.logger.Info("Starting HTTPS server", logger.Fields{
		"port":        r.config.Config.Server.Port,
		"environment": r.config.Config.App.Environment,
		"service":     r.config.Config.App.Name,
		"version":     r.config.Config.App.Version,
		"tls":         true,
	})

	if err := r.server.ListenAndServeTLS(certFile, keyFile); err != nil && err != http.ErrServerClosed {
		return fmt.Errorf("failed to start TLS server: %w", err)
	}

	return nil
}

// Shutdown gracefully shuts down the HTTP server
func (r *Router) Shutdown(ctx context.Context) error {
	r.logger.Info("Shutting down HTTP server")

	// Signal shutdown
	close(r.shutdown)

	// Shutdown server with context
	if err := r.server.Shutdown(ctx); err != nil {
		return fmt.Errorf("failed to shutdown server: %w", err)
	}

	r.logger.Info("HTTP server shutdown complete")
	return nil
}

// Engine returns the underlying gin.Engine for testing purposes
func (r *Router) Engine() *gin.Engine {
	return r.engine
}

// Server returns the underlying http.Server
func (r *Router) Server() *http.Server {
	return r.server
}

// IsShutdown returns true if the router is shutting down
func (r *Router) IsShutdown() bool {
	select {
	case <-r.shutdown:
		return true
	default:
		return false
	}
}

// validateConfig validates the router configuration
func validateConfig(cfg *RouterConfig) error {
	if cfg.Config == nil {
		return fmt.Errorf("config cannot be nil")
	}
	if cfg.Logger == nil {
		return fmt.Errorf("logger cannot be nil")
	}
	if cfg.Metrics == nil {
		return fmt.Errorf("metrics cannot be nil")
	}
	if cfg.AuthHandler == nil {
		return fmt.Errorf("auth handler cannot be nil")
	}
	if cfg.UserHandler == nil {
		return fmt.Errorf("user handler cannot be nil")
	}
	if cfg.AdminHandler == nil {
		return fmt.Errorf("admin handler cannot be nil")
	}
	if cfg.HealthHandler == nil {
		return fmt.Errorf("health handler cannot be nil")
	}
	return nil
}

// setGinMode sets the gin mode based on environment
func setGinMode(environment string) {
	switch environment {
	case "production":
		gin.SetMode(gin.ReleaseMode)
	case "testing":
		gin.SetMode(gin.TestMode)
	default:
		gin.SetMode(gin.DebugMode)
	}
}

// RouterInterface defines the contract for HTTP routers
type RouterInterface interface {
	Start() error
	StartTLS(certFile, keyFile string) error
	Shutdown(ctx context.Context) error
	Engine() *gin.Engine
	Server() *http.Server
	IsShutdown() bool
}

// Ensure interface compliance
var _ RouterInterface = (*Router)(nil)
