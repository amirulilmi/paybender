// PayBender API
// @title PayBender API
// @version 1.0.0
// @description PayBender Payment Gateway Aggregator Platform API
// @description
// @description ## Authentication
// @description This API uses JWT (JSON Web Token) for authentication. To access protected endpoints:
// @description
// @description 1. **Login**: Send POST request to `/api/v1/auth/login` with your credentials
// @description 2. **Get Token**: Extract `access_token` from the response
// @description 3. **Use Token**: Include the token in the Authorization header for all protected endpoints:
// @description    ```
// @description    Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...
// @description    ```
// @description
// @description ## Token Management
// @description - **Access Token**: Valid for 1 hour (3600 seconds)
// @description - **Refresh Token**: Valid for 7 days (604800 seconds)
// @description - **Token Refresh**: Use `/api/v1/auth/refresh` endpoint to get new tokens
// @description
// @description ## Security
// @description - All endpoints marked with 🔒 require authentication
// @description - JWT tokens are stateless and contain user permissions
// @description - Always use HTTPS in production environments
//
// @contact.name PayBender API Support
// @contact.email support@paybender.com
// @license.name MIT
// @license.url https://opensource.org/licenses/MIT
//
// @host localhost:8080
// @BasePath /
// @schemes http https
//
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description JWT Authorization header using the Bearer scheme. Example: 'Authorization: Bearer {token}'
package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/golang-devlab-boilerplate/internal/infrastructure/config"
	"github.com/golang-devlab-boilerplate/pkg/logger"
	"github.com/golang-devlab-boilerplate/pkg/metrics"
	"go.uber.org/zap"
)

// Application represents the main application structure
type Application struct {
	config    *config.Config
	logger    logger.Logger
	metrics   *metrics.MetricsManager
	server    *http.Server
	container *Container
}

// NewApplication creates a new application instance
func NewApplication() (*Application, error) {

	app := &Application{}

	// Load configuration
	if err := app.loadConfig(); err != nil {
		return nil, fmt.Errorf("failed to load configuration: %w", err)
	}

	// Initialize logger
	if err := app.initLogger(); err != nil {
		return nil, fmt.Errorf("failed to initialize logger: %w", err)
	}

	// Initialize metrics
	if err := app.initMetrics(); err != nil {
		return nil, fmt.Errorf("failed to initialize metrics: %w", err)
	}

	// Initialize dependencies using Wire
	container, err := InitializeContainer()
	if err != nil {
		return nil, fmt.Errorf("failed to initialize dependencies: %w", err)
	}
	app.container = container

	// Initialize HTTP server
	if err := app.initServer(container); err != nil {
		return nil, fmt.Errorf("failed to initialize server: %w", err)
	}

	return app, nil
}

// loadConfig loads application configuration
func (app *Application) loadConfig() error {
	// Create a basic logger for config loading
	basicLogger, err := zap.NewDevelopment()
	if err != nil {
		return fmt.Errorf("failed to create basic logger: %w", err)
	}
	defer basicLogger.Sync()

	// Load configuration
	configManager, err := config.NewConfigManager(basicLogger)
	if err != nil {
		return fmt.Errorf("failed to create config manager: %w", err)
	}

	app.config = configManager.Get()
	return nil
}

// initLogger initializes the application logger
func (app *Application) initLogger() error {
	// Configure logger based on config
	loggerConfig := &logger.Config{
		Type:         logger.ZapLogger, // Use zap logger by default
		Level:        app.config.Logging.Level,
		Format:       app.config.Logging.Format,
		Output:       app.config.Logging.Output,
		EnableColors: false, // Set based on environment
		EnableCaller: true,
		CallerSkip:   1,
		LocalTime:    true,
	}

	// Configure file logging if enabled
	if app.config.Logging.File != nil && app.config.Logging.File.Enabled {
		loggerConfig.Output = app.config.Logging.File.Path
		loggerConfig.MaxSize = app.config.Logging.File.MaxSize
		loggerConfig.MaxBackups = app.config.Logging.File.MaxBackups
		loggerConfig.MaxAge = app.config.Logging.File.MaxAge
		loggerConfig.Compress = app.config.Logging.File.Compress
	}

	var err error
	app.logger, err = logger.NewLogger(loggerConfig)
	if err != nil {
		return fmt.Errorf("failed to create logger: %w", err)
	}

	return nil
}

// initMetrics initializes the metrics system
func (app *Application) initMetrics() error {
	metricsConfig := &metrics.MetricsConfig{
		Enabled:   app.config.Monitoring.Metrics.Enabled,
		Path:      app.config.Monitoring.Metrics.Path,
		Namespace: app.config.Monitoring.Metrics.Namespace,
		Subsystem: app.config.Monitoring.Metrics.Subsystem,
		Address:   "0.0.0.0",
		Port:      9090, // Use separate port for Prometheus metrics
		PushGateway: metrics.PushGatewayConfig{
			Enabled: false, // Default to disabled
			URL:     "",    // Default empty
		},
	}

	// Configure push gateway if prometheus config exists
	if app.config.Monitoring.Metrics.Prometheus != nil {
		metricsConfig.PushGateway.Enabled = app.config.Monitoring.Metrics.Prometheus.Enabled
		metricsConfig.PushGateway.URL = app.config.Monitoring.Metrics.Prometheus.PushGateway
	}

	// Create Prometheus metrics provider
	provider := metrics.NewPrometheusProvider(metricsConfig)
	app.metrics = metrics.NewMetricsManager(metricsConfig, provider)

	// Initialize the metrics manager to set up all metric instances
	if err := app.metrics.Initialize(); err != nil {
		return fmt.Errorf("failed to initialize metrics manager: %w", err)
	}

	return nil
}

// initServer initializes the HTTP server
func (app *Application) initServer(container *Container) error {
	// Get router from container
	router := container.GetRouter()

	// Configure server
	app.server = &http.Server{
		Addr:         fmt.Sprintf("%s:%d", app.config.Server.Host, app.config.Server.Port),
		Handler:      router.Engine(),
		ReadTimeout:  app.config.Server.ReadTimeout,
		WriteTimeout: app.config.Server.WriteTimeout,
		IdleTimeout:  app.config.Server.IdleTimeout,
	}

	return nil
}

// Start starts the application
func (app *Application) Start(ctx context.Context) error {
	app.logger.Info("Starting application", logger.Fields{
		"version":     app.config.App.Version,
		"environment": app.config.App.Environment,
		"address":     app.server.Addr,
	})

	// Start metrics server if enabled
	if app.config.Monitoring.Metrics.Enabled && app.metrics != nil {
		go func() {
			if err := app.metrics.Start(ctx); err != nil {
				app.logger.Error("Failed to start metrics server", logger.Fields{
					"error": err.Error(),
				})
			}
		}()
	}

	// Start HTTP server
	go func() {
		if err := app.server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			app.logger.Error("Failed to start HTTP server", logger.Fields{
				"error": err.Error(),
			})
		}
	}()

	app.logger.Info("Application started successfully")
	return nil
}

// Stop gracefully stops the application
func (app *Application) Stop(ctx context.Context) error {
	app.logger.Info("Stopping application")

	// Stop HTTP server
	if err := app.server.Shutdown(ctx); err != nil {
		app.logger.Error("Failed to shutdown HTTP server gracefully", logger.Fields{
			"error": err.Error(),
		})
		return err
	}

	// Stop metrics
	if app.metrics != nil {
		if err := app.metrics.Stop(ctx); err != nil {
			app.logger.Error("Failed to stop metrics", logger.Fields{
				"error": err.Error(),
			})
		}
	}

	app.logger.Info("Application stopped successfully")
	return nil
}

// HealthCheck performs application health check
func (app *Application) HealthCheck(ctx context.Context) error {
	// Check if server is running
	if app.server == nil {
		return fmt.Errorf("server not initialized")
	}

	// Additional health checks can be added here
	// - Database connectivity
	// - Redis connectivity
	// - External service availability

	return nil
}

func main() {
	// Create application
	app, err := NewApplication()
	if err != nil {
		fmt.Printf("Failed to create application: %v\n", err)
		os.Exit(1)
	}

	// Create context for graceful shutdown
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Start application
	if err := app.Start(ctx); err != nil {
		app.logger.Error("Failed to start application", logger.Fields{
			"error": err.Error(),
		})
		os.Exit(1)
	}

	// Wait for interrupt signal
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	// Block until signal received
	sig := <-sigChan
	app.logger.Info("Received shutdown signal", logger.Fields{
		"signal": sig.String(),
	})

	// Create shutdown context with timeout
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer shutdownCancel()

	// Stop application
	if err := app.Stop(shutdownCtx); err != nil {
		app.logger.Error("Failed to stop application gracefully", logger.Fields{
			"error": err.Error(),
		})
		os.Exit(1)
	}

	app.logger.Info("Application shutdown completed")
}
