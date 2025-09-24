package redis

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/golang-devlab-boilerplate/internal/infrastructure/config"
	"github.com/golang-devlab-boilerplate/pkg/errors"
	"github.com/golang-devlab-boilerplate/pkg/logger"

	"github.com/redis/go-redis/v9"
)

// ConnectionManager manages Redis connections with advanced features
type ConnectionManager struct {
	client         redis.UniversalClient
	standalone     *redis.Client
	cluster        *redis.ClusterClient
	sentinel       *redis.SentinelClient
	config         *config.RedisConfig
	logger         logger.Logger
	metrics        interface{} // Metrics interface placeholder
	ctx            context.Context
	cancelFunc     context.CancelFunc
	healthChecker  *HealthChecker
	connectionPool *ConnectionPool
	mu             sync.RWMutex
	isConnected    bool
	lastError      error
	retryCount     int
	maxRetries     int
}

// ConnectionPool manages connection pool statistics and monitoring
type ConnectionPool struct {
	stats          *redis.PoolStats
	lastStatsCheck time.Time
	mu             sync.RWMutex
}

// HealthChecker performs periodic health checks on Redis connections
type HealthChecker struct {
	manager    *ConnectionManager
	ticker     *time.Ticker
	ctx        context.Context
	cancelFunc context.CancelFunc
	isRunning  bool
	lastCheck  time.Time
	lastStatus HealthStatus
	mu         sync.RWMutex
}

// HealthStatus represents the health status of Redis connection
type HealthStatus struct {
	IsHealthy      bool                   `json:"is_healthy"`
	Latency        time.Duration          `json:"latency"`
	LastCheck      time.Time              `json:"last_check"`
	Error          string                 `json:"error,omitempty"`
	ConnectionInfo map[string]interface{} `json:"connection_info"`
	PoolStats      *redis.PoolStats       `json:"pool_stats,omitempty"`
}

// ConnectionOptions holds options for creating Redis connections
type ConnectionOptions struct {
	Config               *config.RedisConfig
	Logger               logger.Logger
	Metrics              interface{} // Metrics interface placeholder
	Context              context.Context
	EnableHealthCheck    bool
	HealthCheckInterval  time.Duration
	EnableMetrics        bool
	EnableConnectionPool bool
	MaxRetries           int
	RetryBackoff         time.Duration
}

// NewConnectionManager creates a new Redis connection manager
func NewConnectionManager(opts *ConnectionOptions) (*ConnectionManager, error) {
	if opts == nil {
		return nil, errors.NewValidationError("connection options are required")
	}

	if opts.Config == nil {
		return nil, errors.NewValidationError("Redis configuration is required")
	}

	if opts.Logger == nil {
		return nil, errors.NewValidationError("logger is required")
	}

	ctx := opts.Context
	if ctx == nil {
		ctx = context.Background()
	}

	ctx, cancel := context.WithCancel(ctx)

	maxRetries := opts.MaxRetries
	if maxRetries == 0 {
		maxRetries = 3
	}

	cm := &ConnectionManager{
		config:     opts.Config,
		logger:     opts.Logger,
		metrics:    opts.Metrics,
		ctx:        ctx,
		cancelFunc: cancel,
		maxRetries: maxRetries,
	}

	// Initialize connection pool if enabled
	if opts.EnableConnectionPool {
		cm.connectionPool = &ConnectionPool{
			lastStatsCheck: time.Now(),
		}
	}

	// Initialize health checker if enabled
	if opts.EnableHealthCheck {
		healthCheckInterval := opts.HealthCheckInterval
		if healthCheckInterval == 0 {
			healthCheckInterval = 30 * time.Second
		}

		cm.healthChecker = &HealthChecker{
			manager: cm,
			ticker:  time.NewTicker(healthCheckInterval),
		}
	}

	return cm, nil
}

// Connect establishes connection to Redis based on configuration
func (cm *ConnectionManager) Connect() error {
	cm.mu.Lock()
	defer cm.mu.Unlock()

	cm.logger.Info("Connecting to Redis",
		logger.Fields{
			"host":     cm.config.Host,
			"port":     cm.config.Port,
			"database": cm.config.DB,
			"cluster":  cm.config.Cluster != nil && cm.config.Cluster.Enabled,
			"sentinel": cm.config.Sentinel != nil && cm.config.Sentinel.Enabled,
		})

	var err error

	// Determine connection type and establish connection
	switch {
	case cm.config.Cluster != nil && cm.config.Cluster.Enabled:
		err = cm.connectCluster()
	case cm.config.Sentinel != nil && cm.config.Sentinel.Enabled:
		err = cm.connectSentinel()
	default:
		err = cm.connectStandalone()
	}

	if err != nil {
		cm.lastError = err
		cm.isConnected = false
		cm.logger.Error("Failed to connect to Redis",
			logger.Fields{
				"error":       err.Error(),
				"retry_count": cm.retryCount,
				"max_retries": cm.maxRetries,
			})
		return err
	}

	// Test the connection
	if err := cm.testConnection(); err != nil {
		cm.lastError = err
		cm.isConnected = false
		return fmt.Errorf("connection test failed: %w", err)
	}

	cm.isConnected = true
	cm.lastError = nil
	cm.retryCount = 0

	// Start health checker if configured
	if cm.healthChecker != nil {
		cm.startHealthChecker()
	}

	// Start metrics collection if configured
	if cm.metrics != nil {
		cm.startMetricsCollection()
	}

	cm.logger.Info("Successfully connected to Redis",
		logger.Fields{
			"connection_type": cm.getConnectionType(),
			"pool_size":       cm.getPoolSize(),
		})

	return nil
}

// connectStandalone establishes connection to standalone Redis instance
func (cm *ConnectionManager) connectStandalone() error {
	opts := &redis.Options{
		Addr:     fmt.Sprintf("%s:%d", cm.config.Host, cm.config.Port),
		Password: cm.config.Password,
		DB:       cm.config.DB,
		Username: cm.config.Username,
	}

	// Configure connection pool
	cm.configurePoolOptions(opts)

	// Configure performance options
	cm.configurePerformanceOptions(opts)

	// Configure security options
	cm.configureSecurityOptions(opts)

	cm.standalone = redis.NewClient(opts)
	cm.client = cm.standalone

	return nil
}

// connectCluster establishes connection to Redis cluster
func (cm *ConnectionManager) connectCluster() error {
	if cm.config.Cluster == nil {
		return errors.NewValidationError("cluster configuration is missing")
	}

	opts := &redis.ClusterOptions{
		Addrs:    cm.config.Cluster.Nodes,
		Password: cm.config.Password,
		Username: cm.config.Username,
	}

	// Configure cluster-specific options
	cm.configureClusterOptions(opts)

	// Configure performance options for cluster
	cm.configureClusterPerformanceOptions(opts)

	// Configure security options for cluster
	cm.configureClusterSecurityOptions(opts)

	cm.cluster = redis.NewClusterClient(opts)
	cm.client = cm.cluster

	return nil
}

// connectSentinel establishes connection to Redis Sentinel
func (cm *ConnectionManager) connectSentinel() error {
	if cm.config.Sentinel == nil {
		return errors.NewValidationError("sentinel configuration is missing")
	}

	opts := &redis.FailoverOptions{
		MasterName:       cm.config.Sentinel.MasterName,
		SentinelAddrs:    cm.config.Sentinel.Sentinels,
		SentinelPassword: cm.config.Sentinel.SentinelPassword,
		SentinelUsername: cm.config.Sentinel.SentinelUsername,
		Password:         cm.config.Password,
		Username:         cm.config.Username,
		DB:               cm.config.DB,
	}

	// Configure failover options
	cm.configureSentinelOptions(opts)

	// Configure performance options for sentinel
	cm.configureSentinelPerformanceOptions(opts)

	// Configure security options for sentinel
	cm.configureSentinelSecurityOptions(opts)

	client := redis.NewFailoverClient(opts)
	cm.client = client

	return nil
}

// configurePoolOptions configures connection pool settings
func (cm *ConnectionManager) configurePoolOptions(opts *redis.Options) {
	if cm.config.Pool == nil {
		return
	}

	opts.PoolSize = cm.config.Pool.PoolSize
	opts.MinIdleConns = cm.config.Pool.MinIdleConns
	opts.MaxIdleConns = cm.config.Pool.MaxIdleConns
	opts.ConnMaxLifetime = cm.config.Pool.MaxConnAge
	opts.PoolTimeout = cm.config.Pool.PoolTimeout
	opts.ConnMaxIdleTime = cm.config.Pool.IdleTimeout
	opts.DialTimeout = cm.config.Pool.DialTimeout
	opts.ReadTimeout = cm.config.Pool.ReadTimeout
	opts.WriteTimeout = cm.config.Pool.WriteTimeout
}

// configurePerformanceOptions configures performance settings
func (cm *ConnectionManager) configurePerformanceOptions(opts *redis.Options) {
	if cm.config.Performance == nil {
		return
	}

	opts.MaxRetries = cm.config.Performance.MaxRetries
	opts.MinRetryBackoff = cm.config.Performance.MinRetryBackoff
	opts.MaxRetryBackoff = cm.config.Performance.MaxRetryBackoff
}

// configureSecurityOptions configures security settings
func (cm *ConnectionManager) configureSecurityOptions(opts *redis.Options) {
	if cm.config.Security == nil {
		return
	}

	if cm.config.Security.TLS {
		// TLS configuration would be implemented here
		// opts.TLSConfig = &tls.Config{...}
	}
}

// configureClusterOptions configures cluster-specific options
func (cm *ConnectionManager) configureClusterOptions(opts *redis.ClusterOptions) {
	if cm.config.Cluster == nil {
		return
	}

	opts.MaxRedirects = cm.config.Cluster.MaxRedirects
	opts.ReadOnly = cm.config.Cluster.ReadOnly
	opts.RouteByLatency = cm.config.Cluster.RouteByLatency
	opts.RouteRandomly = cm.config.Cluster.RouteRandomly
}

// configureClusterPerformanceOptions configures cluster performance settings
func (cm *ConnectionManager) configureClusterPerformanceOptions(opts *redis.ClusterOptions) {
	if cm.config.Performance == nil {
		return
	}

	opts.MaxRetries = cm.config.Performance.MaxRetries
	opts.MinRetryBackoff = cm.config.Performance.MinRetryBackoff
	opts.MaxRetryBackoff = cm.config.Performance.MaxRetryBackoff

	// Configure pool settings for cluster
	if cm.config.Pool != nil {
		opts.PoolSize = cm.config.Pool.PoolSize
		opts.MinIdleConns = cm.config.Pool.MinIdleConns
		opts.MaxIdleConns = cm.config.Pool.MaxIdleConns
		opts.ConnMaxLifetime = cm.config.Pool.MaxConnAge
		opts.PoolTimeout = cm.config.Pool.PoolTimeout
		opts.ConnMaxIdleTime = cm.config.Pool.IdleTimeout
		opts.DialTimeout = cm.config.Pool.DialTimeout
		opts.ReadTimeout = cm.config.Pool.ReadTimeout
		opts.WriteTimeout = cm.config.Pool.WriteTimeout
	}
}

// configureClusterSecurityOptions configures cluster security settings
func (cm *ConnectionManager) configureClusterSecurityOptions(opts *redis.ClusterOptions) {
	if cm.config.Security == nil {
		return
	}

	if cm.config.Security.TLS {
		// TLS configuration would be implemented here
		// opts.TLSConfig = &tls.Config{...}
	}
}

// configureSentinelOptions configures sentinel-specific options
func (cm *ConnectionManager) configureSentinelOptions(opts *redis.FailoverOptions) {
	if cm.config.Sentinel == nil {
		return
	}

	// Configure sentinel-specific timeouts and settings
	if cm.config.Sentinel.FailoverTimeout > 0 {
		// Custom failover timeout configuration
	}
}

// configureSentinelPerformanceOptions configures sentinel performance settings
func (cm *ConnectionManager) configureSentinelPerformanceOptions(opts *redis.FailoverOptions) {
	if cm.config.Performance == nil {
		return
	}

	opts.MaxRetries = cm.config.Performance.MaxRetries
	opts.MinRetryBackoff = cm.config.Performance.MinRetryBackoff
	opts.MaxRetryBackoff = cm.config.Performance.MaxRetryBackoff

	// Configure pool settings for sentinel
	if cm.config.Pool != nil {
		opts.PoolSize = cm.config.Pool.PoolSize
		opts.MinIdleConns = cm.config.Pool.MinIdleConns
		opts.MaxIdleConns = cm.config.Pool.MaxIdleConns
		opts.ConnMaxLifetime = cm.config.Pool.MaxConnAge
		opts.PoolTimeout = cm.config.Pool.PoolTimeout
		opts.ConnMaxIdleTime = cm.config.Pool.IdleTimeout
		opts.DialTimeout = cm.config.Pool.DialTimeout
		opts.ReadTimeout = cm.config.Pool.ReadTimeout
		opts.WriteTimeout = cm.config.Pool.WriteTimeout
	}
}

// configureSentinelSecurityOptions configures sentinel security settings
func (cm *ConnectionManager) configureSentinelSecurityOptions(opts *redis.FailoverOptions) {
	if cm.config.Security == nil {
		return
	}

	if cm.config.Security.TLS {
		// TLS configuration would be implemented here
		// opts.TLSConfig = &tls.Config{...}
	}
}

// testConnection tests the Redis connection
func (cm *ConnectionManager) testConnection() error {
	ctx, cancel := context.WithTimeout(cm.ctx, 5*time.Second)
	defer cancel()

	start := time.Now()
	pong, err := cm.client.Ping(ctx).Result()
	latency := time.Since(start)

	if err != nil {
		return fmt.Errorf("ping failed: %w", err)
	}

	if pong != "PONG" {
		return fmt.Errorf("unexpected ping response: %s", pong)
	}

	cm.logger.Debug("Redis connection test successful",
		logger.Fields{
			"latency":  latency,
			"response": pong,
		})

	return nil
}

// GetClient returns the Redis client
func (cm *ConnectionManager) GetClient() redis.UniversalClient {
	cm.mu.RLock()
	defer cm.mu.RUnlock()
	return cm.client
}

// IsConnected returns the connection status
func (cm *ConnectionManager) IsConnected() bool {
	cm.mu.RLock()
	defer cm.mu.RUnlock()
	return cm.isConnected
}

// GetLastError returns the last connection error
func (cm *ConnectionManager) GetLastError() error {
	cm.mu.RLock()
	defer cm.mu.RUnlock()
	return cm.lastError
}

// getConnectionType returns the type of Redis connection
func (cm *ConnectionManager) getConnectionType() string {
	switch {
	case cm.cluster != nil:
		return "cluster"
	case cm.config.Sentinel != nil && cm.config.Sentinel.Enabled:
		return "sentinel"
	default:
		return "standalone"
	}
}

// getPoolSize returns the configured pool size
func (cm *ConnectionManager) getPoolSize() int {
	if cm.config.Pool != nil {
		return cm.config.Pool.PoolSize
	}
	return 10 // default
}

// GetPoolStats returns connection pool statistics
func (cm *ConnectionManager) GetPoolStats() *redis.PoolStats {
	cm.mu.RLock()
	defer cm.mu.RUnlock()

	if cm.client == nil {
		return nil
	}

	switch client := cm.client.(type) {
	case *redis.Client:
		return client.PoolStats()
	case *redis.ClusterClient:
		return client.PoolStats()
	default:
		return nil
	}
}

// GetHealthStatus returns the current health status
func (cm *ConnectionManager) GetHealthStatus() *HealthStatus {
	if cm.healthChecker == nil {
		return &HealthStatus{
			IsHealthy: cm.IsConnected(),
			LastCheck: time.Now(),
			Error:     "",
		}
	}

	cm.healthChecker.mu.RLock()
	defer cm.healthChecker.mu.RUnlock()

	status := cm.healthChecker.lastStatus
	status.PoolStats = cm.GetPoolStats()

	return &status
}

// startHealthChecker starts the health checker goroutine
func (cm *ConnectionManager) startHealthChecker() {
	if cm.healthChecker == nil {
		return
	}

	cm.healthChecker.ctx, cm.healthChecker.cancelFunc = context.WithCancel(cm.ctx)
	cm.healthChecker.isRunning = true

	go func() {
		defer func() {
			cm.healthChecker.mu.Lock()
			cm.healthChecker.isRunning = false
			cm.healthChecker.mu.Unlock()
		}()

		for {
			select {
			case <-cm.healthChecker.ctx.Done():
				return
			case <-cm.healthChecker.ticker.C:
				cm.performHealthCheck()
			}
		}
	}()

	cm.logger.Info("Health checker started")
}

// performHealthCheck performs a health check on the Redis connection
func (cm *ConnectionManager) performHealthCheck() {
	start := time.Now()
	ctx, cancel := context.WithTimeout(cm.ctx, 5*time.Second)
	defer cancel()

	status := HealthStatus{
		LastCheck: start,
		ConnectionInfo: map[string]interface{}{
			"type":      cm.getConnectionType(),
			"pool_size": cm.getPoolSize(),
		},
	}

	// Perform ping test
	pong, err := cm.client.Ping(ctx).Result()
	latency := time.Since(start)
	status.Latency = latency

	if err != nil {
		status.IsHealthy = false
		status.Error = err.Error()
		cm.logger.Warn("Redis health check failed",
			logger.Fields{
				"error":   err.Error(),
				"latency": latency,
			})
	} else if pong != "PONG" {
		status.IsHealthy = false
		status.Error = fmt.Sprintf("unexpected ping response: %s", pong)
		cm.logger.Warn("Redis health check failed",
			logger.Fields{
				"response": pong,
				"latency":  latency,
			})
	} else {
		status.IsHealthy = true
		cm.logger.Debug("Redis health check successful",
			logger.Fields{
				"latency": latency,
			})
	}

	// Update health checker status
	cm.healthChecker.mu.Lock()
	cm.healthChecker.lastStatus = status
	cm.healthChecker.lastCheck = start
	cm.healthChecker.mu.Unlock()

	// Update connection manager status
	cm.mu.Lock()
	cm.isConnected = status.IsHealthy
	if !status.IsHealthy {
		cm.lastError = fmt.Errorf(status.Error)
	} else {
		cm.lastError = nil
	}
	cm.mu.Unlock()
}

// startMetricsCollection starts collecting Redis metrics
func (cm *ConnectionManager) startMetricsCollection() {
	if cm.metrics == nil {
		return
	}

	go func() {
		ticker := time.NewTicker(30 * time.Second)
		defer ticker.Stop()

		for {
			select {
			case <-cm.ctx.Done():
				return
			case <-ticker.C:
				cm.collectMetrics()
			}
		}
	}()

	cm.logger.Info("Metrics collection started")
}

// collectMetrics collects and reports Redis metrics
func (cm *ConnectionManager) collectMetrics() {
	stats := cm.GetPoolStats()
	if stats == nil {
		return
	}

	// Report pool metrics (metrics interface is placeholder for now)
	if cm.metrics != nil {
		// Metrics collection would be implemented here when metrics package is available
		cm.logger.Debug("Redis metrics collected",
			logger.Fields{
				"pool_hits":        stats.Hits,
				"pool_misses":      stats.Misses,
				"pool_timeouts":    stats.Timeouts,
				"pool_total_conns": stats.TotalConns,
				"pool_idle_conns":  stats.IdleConns,
				"pool_stale_conns": stats.StaleConns,
			})
	}
}

// Reconnect attempts to reconnect to Redis
func (cm *ConnectionManager) Reconnect() error {
	cm.mu.Lock()
	defer cm.mu.Unlock()

	if cm.retryCount >= cm.maxRetries {
		return fmt.Errorf("maximum retry attempts (%d) exceeded", cm.maxRetries)
	}

	cm.retryCount++
	cm.logger.Info("Attempting to reconnect to Redis",
		logger.Fields{
			"retry_count": cm.retryCount,
			"max_retries": cm.maxRetries,
		})

	// Close existing connection
	if cm.client != nil {
		if err := cm.client.Close(); err != nil {
			cm.logger.Warn("Error closing existing Redis connection",
				logger.Fields{"error": err.Error()})
		}
	}

	// Attempt reconnection
	return cm.Connect()
}

// Close closes the Redis connection and stops all background processes
func (cm *ConnectionManager) Close() error {
	cm.mu.Lock()
	defer cm.mu.Unlock()

	cm.logger.Info("Closing Redis connection")

	// Stop health checker
	if cm.healthChecker != nil && cm.healthChecker.isRunning {
		cm.healthChecker.ticker.Stop()
		if cm.healthChecker.cancelFunc != nil {
			cm.healthChecker.cancelFunc()
		}
	}

	// Cancel context
	if cm.cancelFunc != nil {
		cm.cancelFunc()
	}

	// Close Redis client
	var err error
	if cm.client != nil {
		err = cm.client.Close()
		cm.client = nil
		cm.standalone = nil
		cm.cluster = nil
		cm.sentinel = nil
	}

	cm.isConnected = false
	cm.logger.Info("Redis connection closed")

	return err
}

// FlushAll flushes all Redis databases (use with extreme caution)
func (cm *ConnectionManager) FlushAll() error {
	ctx, cancel := context.WithTimeout(cm.ctx, 30*time.Second)
	defer cancel()

	if err := cm.client.FlushAll(ctx).Err(); err != nil {
		return fmt.Errorf("failed to flush all Redis databases: %w", err)
	}

	cm.logger.Warn("All Redis databases flushed")
	return nil
}

// FlushDB flushes the current Redis database
func (cm *ConnectionManager) FlushDB() error {
	ctx, cancel := context.WithTimeout(cm.ctx, 30*time.Second)
	defer cancel()

	if err := cm.client.FlushDB(ctx).Err(); err != nil {
		return fmt.Errorf("failed to flush Redis database: %w", err)
	}

	cm.logger.Warn("Redis database flushed",
		logger.Fields{"database": cm.config.DB})
	return nil
}

// GetInfo returns Redis server information
func (cm *ConnectionManager) GetInfo(section ...string) (string, error) {
	ctx, cancel := context.WithTimeout(cm.ctx, 10*time.Second)
	defer cancel()

	var args []interface{}
	for _, s := range section {
		args = append(args, s)
	}

	var sections []string
	for _, s := range section {
		sections = append(sections, s)
	}
	result, err := cm.client.Info(ctx, sections...).Result()
	if err != nil {
		return "", fmt.Errorf("failed to get Redis info: %w", err)
	}

	return result, nil
}

// GetConfig returns Redis configuration
func (cm *ConnectionManager) GetConfig(parameter string) (map[string]string, error) {
	ctx, cancel := context.WithTimeout(cm.ctx, 10*time.Second)
	defer cancel()

	result, err := cm.client.ConfigGet(ctx, parameter).Result()
	if err != nil {
		return nil, fmt.Errorf("failed to get Redis config: %w", err)
	}

	return result, nil
}

// ConnectionManagerInterface defines the interface for Redis connection management
type ConnectionManagerInterface interface {
	Connect() error
	Reconnect() error
	Close() error
	GetClient() redis.UniversalClient
	IsConnected() bool
	GetLastError() error
	GetPoolStats() *redis.PoolStats
	GetHealthStatus() *HealthStatus
	FlushAll() error
	FlushDB() error
	GetInfo(section ...string) (string, error)
	GetConfig(parameter string) (map[string]string, error)
}

// Ensure interface compliance
var _ ConnectionManagerInterface = (*ConnectionManager)(nil)
