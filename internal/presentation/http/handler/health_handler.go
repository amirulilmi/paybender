package handler

import (
	"context"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/golang-devlab-boilerplate/internal/domain/service"
	"github.com/golang-devlab-boilerplate/internal/infrastructure/config"
	"github.com/golang-devlab-boilerplate/pkg/events"
	"github.com/golang-devlab-boilerplate/pkg/logger"
	"github.com/golang-devlab-boilerplate/pkg/metrics"
	"github.com/golang-devlab-boilerplate/pkg/utils"
)

// HealthHandler handles health check endpoints
type HealthHandler struct {
	logger       logger.Logger
	metrics      metrics.Metrics
	dbManager    *config.DatabaseManager
	cacheService service.CacheService
	emailService service.EmailService
	eventBus     events.EventBus
	startTime    time.Time
	version      string
}

// NewHealthHandler creates a new health handler instance
func NewHealthHandler(
	logger logger.Logger,
	metrics metrics.Metrics,
	dbManager *config.DatabaseManager,
	cacheService service.CacheService,
	emailService service.EmailService,
	eventBus events.EventBus,
	version string,
) *HealthHandler {
	return &HealthHandler{
		logger:       logger,
		metrics:      metrics,
		dbManager:    dbManager,
		cacheService: cacheService,
		emailService: emailService,
		eventBus:     eventBus,
		startTime:    time.Now(),
		version:      version,
	}
}

// Health performs a basic health check
// @Summary Health check endpoint
// @Description Returns basic health status of the application
// @Tags health
// @Accept json
// @Produce json
// @Success 200 {object} utils.HealthResponse
// @Failure 503 {object} utils.APIResponse
// @Router /health [get]
func (h *HealthHandler) Health(c *gin.Context) {
	start := time.Now()

	// Record metrics
	h.metrics.RecordHTTPRequest(c.Request.Method, c.Request.URL.Path, "200", time.Since(start), 0, 0)

	// Basic health response
	healthResponse := &utils.HealthResponse{
		Status:    utils.HealthStatusHealthy,
		Timestamp: time.Now(),
		Version:   h.version,
		Uptime:    time.Since(h.startTime).String(),
	}

	// Log health check
	h.logger.Info("Health check performed", logger.Fields{
		"duration": time.Since(start),
		"status":   string(healthResponse.Status),
	})

	utils.WriteHealthResponse(c.Writer, healthResponse.Status, h.version, time.Since(h.startTime).String(), nil)
}

// Ready performs a comprehensive readiness check
// @Summary Readiness check endpoint
// @Description Returns detailed readiness status including all dependencies
// @Tags health
// @Accept json
// @Produce json
// @Success 200 {object} utils.HealthResponse
// @Failure 503 {object} utils.APIResponse
// @Router /ready [get]
func (h *HealthHandler) Ready(c *gin.Context) {
	ctx := c.Request.Context()
	start := time.Now()

	// Perform comprehensive health checks
	checks := make(map[string]interface{})
	overallStatus := utils.HealthStatusHealthy

	// Check database health
	if dbHealth := h.checkDatabaseHealth(ctx); dbHealth != nil {
		checks["database"] = dbHealth
		if status, ok := dbHealth["status"].(string); ok && status != "healthy" {
			overallStatus = utils.HealthStatusUnhealthy
		}
	}

	// Check cache health
	if cacheHealth := h.checkCacheHealth(ctx); cacheHealth != nil {
		checks["cache"] = cacheHealth
		if status, ok := cacheHealth["status"].(string); ok && status != "healthy" {
			overallStatus = utils.HealthStatusDegraded
		}
	}

	// Check email service health
	if emailHealth := h.checkEmailHealth(ctx); emailHealth != nil {
		checks["email"] = emailHealth
		if status, ok := emailHealth["status"].(string); ok && status != "healthy" {
			overallStatus = utils.HealthStatusDegraded
		}
	}

	// Check event bus health
	if eventHealth := h.checkEventBusHealth(ctx); eventHealth != nil {
		checks["events"] = eventHealth
		if status, ok := eventHealth["status"].(string); ok && status != "healthy" {
			overallStatus = utils.HealthStatusDegraded
		}
	}

	// Create readiness response
	readinessResponse := &utils.HealthResponse{
		Status:    overallStatus,
		Timestamp: time.Now(),
		Version:   h.version,
		Uptime:    time.Since(h.startTime).String(),
		Checks:    checks,
	}

	// Record metrics
	h.metrics.RecordHTTPRequest(c.Request.Method, c.Request.URL.Path, "200", time.Since(start), 0, 0)

	// Log readiness check
	h.logger.Info("Readiness check performed", logger.Fields{
		"duration":     time.Since(start),
		"status":       string(readinessResponse.Status),
		"checks_count": len(checks),
	})

	utils.WriteHealthResponse(c.Writer, readinessResponse.Status, h.version, time.Since(h.startTime).String(), checks)
}

// checkDatabaseHealth performs database health check
func (h *HealthHandler) checkDatabaseHealth(ctx context.Context) map[string]interface{} {
	if h.dbManager == nil {
		return map[string]interface{}{
			"status": "unavailable",
			"error":  "database manager not configured",
		}
	}

	start := time.Now()
	err := h.dbManager.HealthCheck()
	latency := time.Since(start)

	if err != nil {
		h.logger.Error("Database health check failed", logger.Fields{
			"error":   err.Error(),
			"latency": latency,
		})
		return map[string]interface{}{
			"status":  "unhealthy",
			"error":   err.Error(),
			"latency": latency.String(),
		}
	}

	return map[string]interface{}{
		"status":  "healthy",
		"latency": latency.String(),
	}
}

// checkCacheHealth performs cache health check
func (h *HealthHandler) checkCacheHealth(ctx context.Context) map[string]interface{} {
	if h.cacheService == nil {
		return map[string]interface{}{
			"status": "unavailable",
			"error":  "cache service not configured",
		}
	}

	cacheHealth, err := h.cacheService.GetHealth(ctx)
	if err != nil {
		h.logger.Error("Cache health check failed", logger.Fields{
			"error": err.Error(),
		})
		return map[string]interface{}{
			"status": "unhealthy",
			"error":  err.Error(),
		}
	}

	return map[string]interface{}{
		"status":            cacheHealth.Status,
		"latency":           cacheHealth.Latency.String(),
		"connection_status": cacheHealth.ConnectionStatus,
		"memory_usage":      cacheHealth.MemoryUsage,
		"error_rate":        cacheHealth.ErrorRate,
		"last_check":        cacheHealth.LastHealthCheck,
	}
}

// checkEmailHealth performs email service health check
func (h *HealthHandler) checkEmailHealth(ctx context.Context) map[string]interface{} {
	if h.emailService == nil {
		return map[string]interface{}{
			"status": "unavailable",
			"error":  "email service not configured",
		}
	}

	emailHealth, err := h.emailService.GetServiceHealth(ctx)
	if err != nil {
		h.logger.Error("Email service health check failed", logger.Fields{
			"error": err.Error(),
		})
		return map[string]interface{}{
			"status": "unhealthy",
			"error":  err.Error(),
		}
	}

	return emailHealth
}

// checkEventBusHealth performs event bus health check
func (h *HealthHandler) checkEventBusHealth(ctx context.Context) map[string]interface{} {
	if h.eventBus == nil {
		return map[string]interface{}{
			"status": "unavailable",
			"error":  "event bus not configured",
		}
	}

	eventHealth := h.eventBus.Health()
	if eventHealth == nil {
		return map[string]interface{}{
			"status": "unknown",
			"error":  "health status unavailable",
		}
	}

	// Determine status based on event bus health
	status := "healthy"
	if running, ok := eventHealth["running"].(bool); ok && !running {
		status = "unhealthy"
	}

	eventHealth["status"] = status
	return eventHealth
}

// Ping performs a simple ping check
// @Summary Ping endpoint
// @Description Returns a simple pong response
// @Tags health
// @Accept json
// @Produce json
// @Success 200 {object} utils.APIResponse{data=string} "Pong response"
// @Router /ping [get]
func (h *HealthHandler) Ping(c *gin.Context) {
	// Record metrics
	h.metrics.RecordHTTPRequest(c.Request.Method, c.Request.URL.Path, "200", 0, 0, 0)

	// Create response writer
	requestID := utils.GetRequestID(c)
	rw := utils.NewResponseWriter(c.Writer, requestID, "v1")
	rw.Success("pong", "Pong response")
}

// Version returns application version information
// @Summary Version endpoint
// @Description Returns application version and build information
// @Tags health
// @Accept json
// @Produce json
// @Success 200 {object} utils.APIResponse{data=map[string]interface{}} "Version information retrieved"
// @Router /version [get]
func (h *HealthHandler) Version(c *gin.Context) {
	// Record metrics
	h.metrics.RecordHTTPRequest(c.Request.Method, c.Request.URL.Path, "200", 0, 0, 0)

	// Create version data
	versionData := map[string]interface{}{
		"version":   h.version,
		"uptime":    time.Since(h.startTime).String(),
		"timestamp": time.Now(),
	}

	// Create response writer
	requestID := utils.GetRequestID(c)
	rw := utils.NewResponseWriter(c.Writer, requestID, "v1")
	rw.Success(versionData, "Version information retrieved")
}
