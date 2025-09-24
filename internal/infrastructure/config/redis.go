package config

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
)

// RedisConfig represents Redis configuration
type RedisConfig struct {
	// Connection settings
	Host     string `mapstructure:"host" yaml:"host" json:"host"`
	Port     int    `mapstructure:"port" yaml:"port" json:"port"`
	Password string `mapstructure:"password" yaml:"password" json:"password"`
	DB       int    `mapstructure:"db" yaml:"db" json:"db"`
	Username string `mapstructure:"username" yaml:"username" json:"username"`

	// Connection pool settings
	Pool *RedisPoolConfig `mapstructure:"pool" yaml:"pool" json:"pool"`

	// Performance settings
	Performance *RedisPerformanceConfig `mapstructure:"performance" yaml:"performance" json:"performance"`

	// Security settings
	Security *RedisSecurityConfig `mapstructure:"security" yaml:"security" json:"security"`

	// Cluster settings
	Cluster *RedisClusterConfig `mapstructure:"cluster" yaml:"cluster" json:"cluster"`

	// Sentinel settings
	Sentinel *RedisSentinelConfig `mapstructure:"sentinel" yaml:"sentinel" json:"sentinel"`

	// Monitoring settings
	Monitoring *RedisMonitoringConfig `mapstructure:"monitoring" yaml:"monitoring" json:"monitoring"`

	// Cache settings
	Cache *RedisCacheConfig `mapstructure:"cache" yaml:"cache" json:"cache"`

	// Session settings
	Session *RedisSessionConfig `mapstructure:"session" yaml:"session" json:"session"`

	// Rate limiting settings
	RateLimit *RedisRateLimitConfig `mapstructure:"rate_limit" yaml:"rate_limit" json:"rate_limit"`

	// Pub/Sub settings
	PubSub *RedisPubSubConfig `mapstructure:"pubsub" yaml:"pubsub" json:"pubsub"`

	// Backup settings
	Backup *RedisBackupConfig `mapstructure:"backup" yaml:"backup" json:"backup"`
}

// RedisPoolConfig represents Redis connection pool configuration
type RedisPoolConfig struct {
	// Maximum number of socket connections
	PoolSize int `mapstructure:"pool_size" yaml:"pool_size" json:"pool_size"`

	// Minimum number of idle connections
	MinIdleConns int `mapstructure:"min_idle_conns" yaml:"min_idle_conns" json:"min_idle_conns"`

	// Maximum number of idle connections
	MaxIdleConns int `mapstructure:"max_idle_conns" yaml:"max_idle_conns" json:"max_idle_conns"`

	// Connection age at which client retires (closes) the connection
	MaxConnAge time.Duration `mapstructure:"max_conn_age" yaml:"max_conn_age" json:"max_conn_age"`

	// Amount of time client waits for connection if all connections are busy
	PoolTimeout time.Duration `mapstructure:"pool_timeout" yaml:"pool_timeout" json:"pool_timeout"`

	// Amount of time after which client closes idle connections
	IdleTimeout time.Duration `mapstructure:"idle_timeout" yaml:"idle_timeout" json:"idle_timeout"`

	// Frequency of idle checks made by idle connections reaper
	IdleCheckFrequency time.Duration `mapstructure:"idle_check_frequency" yaml:"idle_check_frequency" json:"idle_check_frequency"`

	// Connection timeout
	DialTimeout time.Duration `mapstructure:"dial_timeout" yaml:"dial_timeout" json:"dial_timeout"`

	// Read timeout
	ReadTimeout time.Duration `mapstructure:"read_timeout" yaml:"read_timeout" json:"read_timeout"`

	// Write timeout
	WriteTimeout time.Duration `mapstructure:"write_timeout" yaml:"write_timeout" json:"write_timeout"`

	// Context timeout for operations
	ContextTimeout time.Duration `mapstructure:"context_timeout" yaml:"context_timeout" json:"context_timeout"`
}

// RedisPerformanceConfig represents Redis performance optimization settings
type RedisPerformanceConfig struct {
	// Enable pipelining
	Pipelining bool `mapstructure:"pipelining" yaml:"pipelining" json:"pipelining"`

	// Pipeline buffer size
	PipelineBufferSize int `mapstructure:"pipeline_buffer_size" yaml:"pipeline_buffer_size" json:"pipeline_buffer_size"`

	// Enable connection multiplexing
	Multiplexing bool `mapstructure:"multiplexing" yaml:"multiplexing" json:"multiplexing"`

	// Enable compression
	Compression bool `mapstructure:"compression" yaml:"compression" json:"compression"`

	// Compression algorithm (gzip, lz4, snappy)
	CompressionAlgorithm string `mapstructure:"compression_algorithm" yaml:"compression_algorithm" json:"compression_algorithm"`

	// Compression threshold in bytes
	CompressionThreshold int `mapstructure:"compression_threshold" yaml:"compression_threshold" json:"compression_threshold"`

	// Enable lazy connections
	LazyConnect bool `mapstructure:"lazy_connect" yaml:"lazy_connect" json:"lazy_connect"`

	// Maximum retries for failed operations
	MaxRetries int `mapstructure:"max_retries" yaml:"max_retries" json:"max_retries"`

	// Minimum retry backoff
	MinRetryBackoff time.Duration `mapstructure:"min_retry_backoff" yaml:"min_retry_backoff" json:"min_retry_backoff"`

	// Maximum retry backoff
	MaxRetryBackoff time.Duration `mapstructure:"max_retry_backoff" yaml:"max_retry_backoff" json:"max_retry_backoff"`

	// Enable read-only commands on slave nodes
	ReadOnly bool `mapstructure:"read_only" yaml:"read_only" json:"read_only"`

	// Route read-only commands to slave nodes
	RouteByLatency bool `mapstructure:"route_by_latency" yaml:"route_by_latency" json:"route_by_latency"`

	// Route commands randomly
	RouteRandomly bool `mapstructure:"route_randomly" yaml:"route_randomly" json:"route_randomly"`
}

// RedisSecurityConfig represents Redis security configuration
type RedisSecurityConfig struct {
	// Enable TLS/SSL
	TLS bool `mapstructure:"tls" yaml:"tls" json:"tls"`

	// TLS certificate file path
	TLSCertFile string `mapstructure:"tls_cert_file" yaml:"tls_cert_file" json:"tls_cert_file"`

	// TLS key file path
	TLSKeyFile string `mapstructure:"tls_key_file" yaml:"tls_key_file" json:"tls_key_file"`

	// TLS CA certificate file path
	TLSCAFile string `mapstructure:"tls_ca_file" yaml:"tls_ca_file" json:"tls_ca_file"`

	// Skip TLS certificate verification
	TLSSkipVerify bool `mapstructure:"tls_skip_verify" yaml:"tls_skip_verify" json:"tls_skip_verify"`

	// TLS server name
	TLSServerName string `mapstructure:"tls_server_name" yaml:"tls_server_name" json:"tls_server_name"`

	// Enable client certificate authentication
	ClientCert bool `mapstructure:"client_cert" yaml:"client_cert" json:"client_cert"`

	// Client certificate file path
	ClientCertFile string `mapstructure:"client_cert_file" yaml:"client_cert_file" json:"client_cert_file"`

	// Client key file path
	ClientKeyFile string `mapstructure:"client_key_file" yaml:"client_key_file" json:"client_key_file"`

	// Enable encryption at rest
	EncryptionAtRest bool `mapstructure:"encryption_at_rest" yaml:"encryption_at_rest" json:"encryption_at_rest"`

	// Encryption key for at-rest encryption
	EncryptionKey string `mapstructure:"encryption_key" yaml:"encryption_key" json:"encryption_key"`

	// Allowed IP addresses
	AllowedIPs []string `mapstructure:"allowed_ips" yaml:"allowed_ips" json:"allowed_ips"`

	// Enable ACL (Access Control List)
	ACL bool `mapstructure:"acl" yaml:"acl" json:"acl"`

	// ACL rules
	ACLRules []RedisACLRule `mapstructure:"acl_rules" yaml:"acl_rules" json:"acl_rules"`
}

// RedisACLRule represents an ACL rule
type RedisACLRule struct {
	// Username
	Username string `mapstructure:"username" yaml:"username" json:"username"`

	// Password
	Password string `mapstructure:"password" yaml:"password" json:"password"`

	// Allowed commands
	AllowedCommands []string `mapstructure:"allowed_commands" yaml:"allowed_commands" json:"allowed_commands"`

	// Denied commands
	DeniedCommands []string `mapstructure:"denied_commands" yaml:"denied_commands" json:"denied_commands"`

	// Allowed key patterns
	AllowedKeys []string `mapstructure:"allowed_keys" yaml:"allowed_keys" json:"allowed_keys"`

	// Denied key patterns
	DeniedKeys []string `mapstructure:"denied_keys" yaml:"denied_keys" json:"denied_keys"`

	// Enable user
	Enabled bool `mapstructure:"enabled" yaml:"enabled" json:"enabled"`
}

// RedisClusterConfig represents Redis cluster configuration
type RedisClusterConfig struct {
	// Enable cluster mode
	Enabled bool `mapstructure:"enabled" yaml:"enabled" json:"enabled"`

	// Cluster nodes
	Nodes []string `mapstructure:"nodes" yaml:"nodes" json:"nodes"`

	// Maximum number of redirects
	MaxRedirects int `mapstructure:"max_redirects" yaml:"max_redirects" json:"max_redirects"`

	// Enable read-only mode
	ReadOnly bool `mapstructure:"read_only" yaml:"read_only" json:"read_only"`

	// Route by latency
	RouteByLatency bool `mapstructure:"route_by_latency" yaml:"route_by_latency" json:"route_by_latency"`

	// Route randomly
	RouteRandomly bool `mapstructure:"route_randomly" yaml:"route_randomly" json:"route_randomly"`

	// Cluster slots refresh interval
	SlotsRefreshInterval time.Duration `mapstructure:"slots_refresh_interval" yaml:"slots_refresh_interval" json:"slots_refresh_interval"`

	// Cluster slots refresh timeout
	SlotsRefreshTimeout time.Duration `mapstructure:"slots_refresh_timeout" yaml:"slots_refresh_timeout" json:"slots_refresh_timeout"`
}

// RedisSentinelConfig represents Redis Sentinel configuration
type RedisSentinelConfig struct {
	// Enable Sentinel mode
	Enabled bool `mapstructure:"enabled" yaml:"enabled" json:"enabled"`

	// Master name
	MasterName string `mapstructure:"master_name" yaml:"master_name" json:"master_name"`

	// Sentinel addresses
	Sentinels []string `mapstructure:"sentinels" yaml:"sentinels" json:"sentinels"`

	// Sentinel password
	SentinelPassword string `mapstructure:"sentinel_password" yaml:"sentinel_password" json:"sentinel_password"`

	// Sentinel username
	SentinelUsername string `mapstructure:"sentinel_username" yaml:"sentinel_username" json:"sentinel_username"`

	// Master password
	MasterPassword string `mapstructure:"master_password" yaml:"master_password" json:"master_password"`

	// Slave password
	SlavePassword string `mapstructure:"slave_password" yaml:"slave_password" json:"slave_password"`

	// Failover timeout
	FailoverTimeout time.Duration `mapstructure:"failover_timeout" yaml:"failover_timeout" json:"failover_timeout"`
}

// RedisMonitoringConfig represents Redis monitoring configuration
type RedisMonitoringConfig struct {
	// Enable monitoring
	Enabled bool `mapstructure:"enabled" yaml:"enabled" json:"enabled"`

	// Metrics collection interval
	Interval time.Duration `mapstructure:"interval" yaml:"interval" json:"interval"`

	// Enable connection metrics
	ConnectionMetrics bool `mapstructure:"connection_metrics" yaml:"connection_metrics" json:"connection_metrics"`

	// Enable command metrics
	CommandMetrics bool `mapstructure:"command_metrics" yaml:"command_metrics" json:"command_metrics"`

	// Enable memory metrics
	MemoryMetrics bool `mapstructure:"memory_metrics" yaml:"memory_metrics" json:"memory_metrics"`

	// Enable performance metrics
	PerformanceMetrics bool `mapstructure:"performance_metrics" yaml:"performance_metrics" json:"performance_metrics"`

	// Health check interval
	HealthCheckInterval time.Duration `mapstructure:"health_check_interval" yaml:"health_check_interval" json:"health_check_interval"`

	// Slow log threshold
	SlowLogThreshold time.Duration `mapstructure:"slow_log_threshold" yaml:"slow_log_threshold" json:"slow_log_threshold"`

	// Enable slow log
	SlowLog bool `mapstructure:"slow_log" yaml:"slow_log" json:"slow_log"`

	// Alert thresholds
	Alerts *RedisAlertConfig `mapstructure:"alerts" yaml:"alerts" json:"alerts"`
}

// RedisAlertConfig represents Redis alert configuration
type RedisAlertConfig struct {
	// Enable alerts
	Enabled bool `mapstructure:"enabled" yaml:"enabled" json:"enabled"`

	// Memory usage threshold percentage
	MemoryThreshold float64 `mapstructure:"memory_threshold" yaml:"memory_threshold" json:"memory_threshold"`

	// Connection threshold percentage
	ConnectionThreshold float64 `mapstructure:"connection_threshold" yaml:"connection_threshold" json:"connection_threshold"`

	// Command latency threshold
	LatencyThreshold time.Duration `mapstructure:"latency_threshold" yaml:"latency_threshold" json:"latency_threshold"`

	// Error rate threshold percentage
	ErrorRateThreshold float64 `mapstructure:"error_rate_threshold" yaml:"error_rate_threshold" json:"error_rate_threshold"`

	// CPU usage threshold percentage
	CPUThreshold float64 `mapstructure:"cpu_threshold" yaml:"cpu_threshold" json:"cpu_threshold"`
}

// RedisCacheWarmingConfig represents cache warming configuration
type RedisCacheWarmingConfig struct {
	// Enable cache warming
	Enabled bool `mapstructure:"enabled" yaml:"enabled" json:"enabled"`

	// Warming strategy (eager, lazy, scheduled)
	Strategy string `mapstructure:"strategy" yaml:"strategy" json:"strategy"`

	// Warming schedule (cron format)
	Schedule string `mapstructure:"schedule" yaml:"schedule" json:"schedule"`

	// Warming batch size
	BatchSize int `mapstructure:"batch_size" yaml:"batch_size" json:"batch_size"`

	// Warming timeout
	Timeout time.Duration `mapstructure:"timeout" yaml:"timeout" json:"timeout"`
}

// RedisSessionConfig represents Redis session configuration
type RedisSessionConfig struct {
	// Session key prefix
	KeyPrefix string `mapstructure:"key_prefix" yaml:"key_prefix" json:"key_prefix"`

	// Default session TTL
	DefaultTTL time.Duration `mapstructure:"default_ttl" yaml:"default_ttl" json:"default_ttl"`

	// Maximum session TTL
	MaxTTL time.Duration `mapstructure:"max_ttl" yaml:"max_ttl" json:"max_ttl"`

	// Session cleanup interval
	CleanupInterval time.Duration `mapstructure:"cleanup_interval" yaml:"cleanup_interval" json:"cleanup_interval"`

	// Enable session encryption
	Encryption bool `mapstructure:"encryption" yaml:"encryption" json:"encryption"`

	// Session encryption key
	EncryptionKey string `mapstructure:"encryption_key" yaml:"encryption_key" json:"encryption_key"`

	// Enable session compression
	Compression bool `mapstructure:"compression" yaml:"compression" json:"compression"`

	// Session serialization format
	Serialization string `mapstructure:"serialization" yaml:"serialization" json:"serialization"`
}

// RedisRateLimitConfig represents Redis rate limiting configuration
type RedisRateLimitConfig struct {
	// Rate limit key prefix
	KeyPrefix string `mapstructure:"key_prefix" yaml:"key_prefix" json:"key_prefix"`

	// Default rate limit window
	DefaultWindow time.Duration `mapstructure:"default_window" yaml:"default_window" json:"default_window"`

	// Default rate limit
	DefaultLimit int `mapstructure:"default_limit" yaml:"default_limit" json:"default_limit"`

	// Rate limit algorithm (fixed_window, sliding_window, token_bucket)
	Algorithm string `mapstructure:"algorithm" yaml:"algorithm" json:"algorithm"`

	// Enable distributed rate limiting
	Distributed bool `mapstructure:"distributed" yaml:"distributed" json:"distributed"`

	// Rate limit cleanup interval
	CleanupInterval time.Duration `mapstructure:"cleanup_interval" yaml:"cleanup_interval" json:"cleanup_interval"`
}

// RedisPubSubConfig represents Redis Pub/Sub configuration
type RedisPubSubConfig struct {
	// Channel prefix
	ChannelPrefix string `mapstructure:"channel_prefix" yaml:"channel_prefix" json:"channel_prefix"`

	// Maximum message size
	MaxMessageSize int `mapstructure:"max_message_size" yaml:"max_message_size" json:"max_message_size"`

	// Message TTL
	MessageTTL time.Duration `mapstructure:"message_ttl" yaml:"message_ttl" json:"message_ttl"`

	// Enable message persistence
	Persistence bool `mapstructure:"persistence" yaml:"persistence" json:"persistence"`

	// Message serialization format
	Serialization string `mapstructure:"serialization" yaml:"serialization" json:"serialization"`

	// Enable message compression
	Compression bool `mapstructure:"compression" yaml:"compression" json:"compression"`

	// Subscriber timeout
	SubscriberTimeout time.Duration `mapstructure:"subscriber_timeout" yaml:"subscriber_timeout" json:"subscriber_timeout"`

	// Publisher timeout
	PublisherTimeout time.Duration `mapstructure:"publisher_timeout" yaml:"publisher_timeout" json:"publisher_timeout"`

	// Enable pattern subscriptions
	PatternSubscriptions bool `mapstructure:"pattern_subscriptions" yaml:"pattern_subscriptions" json:"pattern_subscriptions"`
}

// RedisBackupConfig represents Redis backup configuration
type RedisBackupConfig struct {
	// Enable automatic backups
	Enabled bool `mapstructure:"enabled" yaml:"enabled" json:"enabled"`

	// Backup schedule (cron format)
	Schedule string `mapstructure:"schedule" yaml:"schedule" json:"schedule"`

	// Backup directory
	Directory string `mapstructure:"directory" yaml:"directory" json:"directory"`

	// Backup retention days
	RetentionDays int `mapstructure:"retention_days" yaml:"retention_days" json:"retention_days"`

	// Compression enabled
	Compression bool `mapstructure:"compression" yaml:"compression" json:"compression"`

	// Encryption enabled
	Encryption bool `mapstructure:"encryption" yaml:"encryption" json:"encryption"`

	// Encryption key
	EncryptionKey string `mapstructure:"encryption_key" yaml:"encryption_key" json:"encryption_key"`

	// Backup type (rdb, aof, both)
	BackupType string `mapstructure:"backup_type" yaml:"backup_type" json:"backup_type"`

	// S3 backup configuration
	S3 *RedisS3BackupConfig `mapstructure:"s3" yaml:"s3" json:"s3"`
}

// RedisS3BackupConfig represents S3 backup configuration for Redis
type RedisS3BackupConfig struct {
	// Enable S3 backup
	Enabled bool `mapstructure:"enabled" yaml:"enabled" json:"enabled"`

	// S3 bucket name
	Bucket string `mapstructure:"bucket" yaml:"bucket" json:"bucket"`

	// S3 region
	Region string `mapstructure:"region" yaml:"region" json:"region"`

	// S3 access key
	AccessKey string `mapstructure:"access_key" yaml:"access_key" json:"access_key"`

	// S3 secret key
	SecretKey string `mapstructure:"secret_key" yaml:"secret_key" json:"secret_key"`

	// S3 endpoint
	Endpoint string `mapstructure:"endpoint" yaml:"endpoint" json:"endpoint"`

	// Use SSL
	SSL bool `mapstructure:"ssl" yaml:"ssl" json:"ssl"`

	// S3 prefix for backup files
	Prefix string `mapstructure:"prefix" yaml:"prefix" json:"prefix"`
}

// RedisManager manages Redis connections and configurations
type RedisManager struct {
	config     *RedisConfig
	client     redis.UniversalClient
	cluster    *redis.ClusterClient
	sentinel   *redis.SentinelClient
	standalone *redis.Client
	logger     *zap.Logger
	ctx        context.Context
	cancelFunc context.CancelFunc
}

// NewRedisManager creates a new Redis manager
func NewRedisManager(config *RedisConfig, logger *zap.Logger) *RedisManager {
	ctx, cancel := context.WithCancel(context.Background())
	return &RedisManager{
		config:     config,
		logger:     logger,
		ctx:        ctx,
		cancelFunc: cancel,
	}
}

// Connect establishes Redis connection based on configuration
func (rm *RedisManager) Connect() error {
	if rm.config.Cluster != nil && rm.config.Cluster.Enabled {
		return rm.connectCluster()
	}

	if rm.config.Sentinel != nil && rm.config.Sentinel.Enabled {
		return rm.connectSentinel()
	}

	return rm.connectStandalone()
}

// connectStandalone connects to standalone Redis instance
func (rm *RedisManager) connectStandalone() error {
	opts := &redis.Options{
		Addr:     fmt.Sprintf("%s:%d", rm.config.Host, rm.config.Port),
		Password: rm.config.Password,
		DB:       rm.config.DB,
		Username: rm.config.Username,
	}

	// Configure connection pool
	rm.configurePoolOptions(opts)

	// Configure performance options
	rm.configurePerformanceOptions(opts)

	// Configure security options
	rm.configureSecurityOptions(opts)

	rm.standalone = redis.NewClient(opts)
	rm.client = rm.standalone

	// Test connection
	if err := rm.testConnection(); err != nil {
		return fmt.Errorf("failed to connect to Redis: %w", err)
	}

	rm.logger.Info("Connected to Redis standalone",
		zap.String("host", rm.config.Host),
		zap.Int("port", rm.config.Port),
		zap.Int("db", rm.config.DB))

	return nil
}

// connectCluster connects to Redis cluster
func (rm *RedisManager) connectCluster() error {
	opts := &redis.ClusterOptions{
		Addrs:    rm.config.Cluster.Nodes,
		Password: rm.config.Password,
		Username: rm.config.Username,
	}

	// Configure cluster-specific options
	if rm.config.Cluster.MaxRedirects > 0 {
		opts.MaxRedirects = rm.config.Cluster.MaxRedirects
	}

	opts.ReadOnly = rm.config.Cluster.ReadOnly
	opts.RouteByLatency = rm.config.Cluster.RouteByLatency
	opts.RouteRandomly = rm.config.Cluster.RouteRandomly

	// Configure connection pool for cluster
	rm.configureClusterPoolOptions(opts)

	// Configure performance options for cluster
	rm.configureClusterPerformanceOptions(opts)

	// Configure security options for cluster
	rm.configureClusterSecurityOptions(opts)

	rm.cluster = redis.NewClusterClient(opts)
	rm.client = rm.cluster

	// Test connection
	if err := rm.testConnection(); err != nil {
		return fmt.Errorf("failed to connect to Redis cluster: %w", err)
	}

	rm.logger.Info("Connected to Redis cluster",
		zap.Strings("nodes", rm.config.Cluster.Nodes))

	return nil
}

// connectSentinel connects to Redis via Sentinel
func (rm *RedisManager) connectSentinel() error {
	opts := &redis.FailoverOptions{
		MasterName:       rm.config.Sentinel.MasterName,
		SentinelAddrs:    rm.config.Sentinel.Sentinels,
		SentinelPassword: rm.config.Sentinel.SentinelPassword,
		SentinelUsername: rm.config.Sentinel.SentinelUsername,
		Password:         rm.config.Sentinel.MasterPassword,
		DB:               rm.config.DB,
	}

	// Configure connection pool for sentinel
	rm.configureSentinelPoolOptions(opts)

	// Configure performance options for sentinel
	rm.configureSentinelPerformanceOptions(opts)

	// Configure security options for sentinel
	rm.configureSentinelSecurityOptions(opts)

	rm.client = redis.NewFailoverClient(opts)

	// Test connection
	if err := rm.testConnection(); err != nil {
		return fmt.Errorf("failed to connect to Redis via Sentinel: %w", err)
	}

	rm.logger.Info("Connected to Redis via Sentinel",
		zap.String("master", rm.config.Sentinel.MasterName),
		zap.Strings("sentinels", rm.config.Sentinel.Sentinels))

	return nil
}

// configurePoolOptions configures connection pool options for standalone Redis
func (rm *RedisManager) configurePoolOptions(opts *redis.Options) {
	if rm.config.Pool == nil {
		return
	}

	if rm.config.Pool.PoolSize > 0 {
		opts.PoolSize = rm.config.Pool.PoolSize
	}
	if rm.config.Pool.MinIdleConns > 0 {
		opts.MinIdleConns = rm.config.Pool.MinIdleConns
	}
	if rm.config.Pool.MaxIdleConns > 0 {
		// MaxIdleConns is not available in redis.Options
	}
	if rm.config.Pool.MaxConnAge > 0 {
		opts.ConnMaxLifetime = rm.config.Pool.MaxConnAge
	}
	if rm.config.Pool.PoolTimeout > 0 {
		opts.PoolTimeout = rm.config.Pool.PoolTimeout
	}
	if rm.config.Pool.IdleTimeout > 0 {
		opts.ConnMaxIdleTime = rm.config.Pool.IdleTimeout
	}
	if rm.config.Pool.IdleCheckFrequency > 0 {
		// IdleCheckFrequency is not available in redis.Options
	}
	if rm.config.Pool.DialTimeout > 0 {
		opts.DialTimeout = rm.config.Pool.DialTimeout
	}
	if rm.config.Pool.ReadTimeout > 0 {
		opts.ReadTimeout = rm.config.Pool.ReadTimeout
	}
	if rm.config.Pool.WriteTimeout > 0 {
		opts.WriteTimeout = rm.config.Pool.WriteTimeout
	}
}

// configurePerformanceOptions configures performance options for standalone Redis
func (rm *RedisManager) configurePerformanceOptions(opts *redis.Options) {
	if rm.config.Performance == nil {
		return
	}

	if rm.config.Performance.MaxRetries > 0 {
		opts.MaxRetries = rm.config.Performance.MaxRetries
	}
	if rm.config.Performance.MinRetryBackoff > 0 {
		opts.MinRetryBackoff = rm.config.Performance.MinRetryBackoff
	}
	if rm.config.Performance.MaxRetryBackoff > 0 {
		opts.MaxRetryBackoff = rm.config.Performance.MaxRetryBackoff
	}
}

// configureSecurityOptions configures security options for standalone Redis
func (rm *RedisManager) configureSecurityOptions(opts *redis.Options) {
	if rm.config.Security == nil {
		return
	}

	if rm.config.Security.TLS {
		// TLS configuration would be implemented here
		// opts.TLSConfig = &tls.Config{...}
	}
}

// configureClusterPoolOptions configures connection pool options for Redis cluster
func (rm *RedisManager) configureClusterPoolOptions(opts *redis.ClusterOptions) {
	if rm.config.Pool == nil {
		return
	}

	if rm.config.Pool.PoolSize > 0 {
		opts.PoolSize = rm.config.Pool.PoolSize
	}
	if rm.config.Pool.MinIdleConns > 0 {
		opts.MinIdleConns = rm.config.Pool.MinIdleConns
	}
	if rm.config.Pool.MaxIdleConns > 0 {
		// MaxIdleConns is not available in redis.ClusterOptions
	}
	if rm.config.Pool.MaxConnAge > 0 {
		opts.ConnMaxLifetime = rm.config.Pool.MaxConnAge
	}
	if rm.config.Pool.PoolTimeout > 0 {
		opts.PoolTimeout = rm.config.Pool.PoolTimeout
	}
	if rm.config.Pool.IdleTimeout > 0 {
		opts.ConnMaxIdleTime = rm.config.Pool.IdleTimeout
	}
	if rm.config.Pool.IdleCheckFrequency > 0 {
		// IdleCheckFrequency is not available in redis.ClusterOptions
	}
	if rm.config.Pool.DialTimeout > 0 {
		opts.DialTimeout = rm.config.Pool.DialTimeout
	}
	if rm.config.Pool.ReadTimeout > 0 {
		opts.ReadTimeout = rm.config.Pool.ReadTimeout
	}
	if rm.config.Pool.WriteTimeout > 0 {
		opts.WriteTimeout = rm.config.Pool.WriteTimeout
	}
}

// configureClusterPerformanceOptions configures performance options for Redis cluster
func (rm *RedisManager) configureClusterPerformanceOptions(opts *redis.ClusterOptions) {
	if rm.config.Performance == nil {
		return
	}

	if rm.config.Performance.MaxRetries > 0 {
		opts.MaxRetries = rm.config.Performance.MaxRetries
	}
	if rm.config.Performance.MinRetryBackoff > 0 {
		opts.MinRetryBackoff = rm.config.Performance.MinRetryBackoff
	}
	if rm.config.Performance.MaxRetryBackoff > 0 {
		opts.MaxRetryBackoff = rm.config.Performance.MaxRetryBackoff
	}
}

// configureClusterSecurityOptions configures security options for Redis cluster
func (rm *RedisManager) configureClusterSecurityOptions(opts *redis.ClusterOptions) {
	if rm.config.Security == nil {
		return
	}

	if rm.config.Security.TLS {
		// TLS configuration would be implemented here
		// opts.TLSConfig = &tls.Config{...}
	}
}

// configureSentinelPoolOptions configures connection pool options for Redis Sentinel
func (rm *RedisManager) configureSentinelPoolOptions(opts *redis.FailoverOptions) {
	if rm.config.Pool == nil {
		return
	}

	if rm.config.Pool.PoolSize > 0 {
		opts.PoolSize = rm.config.Pool.PoolSize
	}
	if rm.config.Pool.MinIdleConns > 0 {
		opts.MinIdleConns = rm.config.Pool.MinIdleConns
	}
	if rm.config.Pool.MaxIdleConns > 0 {
		// MaxIdleConns is not available in redis.FailoverOptions
	}
	if rm.config.Pool.MaxConnAge > 0 {
		opts.ConnMaxLifetime = rm.config.Pool.MaxConnAge
	}
	if rm.config.Pool.PoolTimeout > 0 {
		opts.PoolTimeout = rm.config.Pool.PoolTimeout
	}
	if rm.config.Pool.IdleTimeout > 0 {
		opts.ConnMaxIdleTime = rm.config.Pool.IdleTimeout
	}
	if rm.config.Pool.IdleCheckFrequency > 0 {
		// IdleCheckFrequency is not available in redis.FailoverOptions
	}
	if rm.config.Pool.DialTimeout > 0 {
		opts.DialTimeout = rm.config.Pool.DialTimeout
	}
	if rm.config.Pool.ReadTimeout > 0 {
		opts.ReadTimeout = rm.config.Pool.ReadTimeout
	}
	if rm.config.Pool.WriteTimeout > 0 {
		opts.WriteTimeout = rm.config.Pool.WriteTimeout
	}
}

// configureSentinelPerformanceOptions configures performance options for Redis Sentinel
func (rm *RedisManager) configureSentinelPerformanceOptions(opts *redis.FailoverOptions) {
	if rm.config.Performance == nil {
		return
	}

	if rm.config.Performance.MaxRetries > 0 {
		opts.MaxRetries = rm.config.Performance.MaxRetries
	}
	if rm.config.Performance.MinRetryBackoff > 0 {
		opts.MinRetryBackoff = rm.config.Performance.MinRetryBackoff
	}
	if rm.config.Performance.MaxRetryBackoff > 0 {
		opts.MaxRetryBackoff = rm.config.Performance.MaxRetryBackoff
	}
}

// configureSentinelSecurityOptions configures security options for Redis Sentinel
func (rm *RedisManager) configureSentinelSecurityOptions(opts *redis.FailoverOptions) {
	if rm.config.Security == nil {
		return
	}

	if rm.config.Security.TLS {
		// TLS configuration would be implemented here
		// opts.TLSConfig = &tls.Config{...}
	}
}

// testConnection tests the Redis connection
func (rm *RedisManager) testConnection() error {
	ctx, cancel := context.WithTimeout(rm.ctx, 5*time.Second)
	defer cancel()

	pong, err := rm.client.Ping(ctx).Result()
	if err != nil {
		return fmt.Errorf("ping failed: %w", err)
	}

	if pong != "PONG" {
		return fmt.Errorf("unexpected ping response: %s", pong)
	}

	return nil
}

// GetClient returns the Redis client
func (rm *RedisManager) GetClient() redis.UniversalClient {
	return rm.client
}

// GetStandaloneClient returns the standalone Redis client
func (rm *RedisManager) GetStandaloneClient() *redis.Client {
	return rm.standalone
}

// GetClusterClient returns the cluster Redis client
func (rm *RedisManager) GetClusterClient() *redis.ClusterClient {
	return rm.cluster
}

// Close closes the Redis connection
func (rm *RedisManager) Close() error {
	rm.cancelFunc()

	if rm.client != nil {
		if err := rm.client.Close(); err != nil {
			return fmt.Errorf("failed to close Redis client: %w", err)
		}
	}

	rm.logger.Info("Redis connection closed successfully")
	return nil
}

// HealthCheck performs health check on Redis connection
func (rm *RedisManager) HealthCheck() error {
	ctx, cancel := context.WithTimeout(rm.ctx, 5*time.Second)
	defer cancel()

	pong, err := rm.client.Ping(ctx).Result()
	if err != nil {
		return fmt.Errorf("Redis health check failed: %w", err)
	}

	if pong != "PONG" {
		return fmt.Errorf("unexpected ping response: %s", pong)
	}

	rm.logger.Debug("Redis connection healthy")
	return nil
}

// GetInfo returns Redis server information
func (rm *RedisManager) GetInfo() (map[string]string, error) {
	ctx, cancel := context.WithTimeout(rm.ctx, 5*time.Second)
	defer cancel()

	info, err := rm.client.Info(ctx).Result()
	if err != nil {
		return nil, fmt.Errorf("failed to get Redis info: %w", err)
	}

	// Parse info string into map
	infoMap := make(map[string]string)
	lines := strings.Split(info, "\r\n")
	for _, line := range lines {
		if strings.Contains(line, ":") {
			parts := strings.SplitN(line, ":", 2)
			if len(parts) == 2 {
				infoMap[parts[0]] = parts[1]
			}
		}
	}

	return infoMap, nil
}

// GetStats returns Redis connection statistics
func (rm *RedisManager) GetStats() *redis.PoolStats {
	if rm.standalone != nil {
		return rm.standalone.PoolStats()
	}
	if rm.cluster != nil {
		return rm.cluster.PoolStats()
	}
	return nil
}

// FlushAll flushes all Redis databases (use with caution)
func (rm *RedisManager) FlushAll() error {
	ctx, cancel := context.WithTimeout(rm.ctx, 30*time.Second)
	defer cancel()

	if err := rm.client.FlushAll(ctx).Err(); err != nil {
		return fmt.Errorf("failed to flush all Redis databases: %w", err)
	}

	rm.logger.Warn("All Redis databases flushed")
	return nil
}

// GetRedisDefaults returns default Redis configuration values
func GetRedisDefaults() *RedisConfig {
	return &RedisConfig{
		Host:     "localhost",
		Port:     6379,
		DB:       0,
		Password: "",
		Username: "",
		Pool: &RedisPoolConfig{
			PoolSize:           10,
			MinIdleConns:       5,
			MaxIdleConns:       10,
			MaxConnAge:         0, // No limit
			PoolTimeout:        4 * time.Second,
			IdleTimeout:        5 * time.Minute,
			IdleCheckFrequency: 1 * time.Minute,
			DialTimeout:        5 * time.Second,
			ReadTimeout:        3 * time.Second,
			WriteTimeout:       3 * time.Second,
			ContextTimeout:     5 * time.Second,
		},
		Performance: &RedisPerformanceConfig{
			Pipelining:           false,
			PipelineBufferSize:   1000,
			Multiplexing:         true,
			Compression:          false,
			CompressionAlgorithm: "gzip",
			CompressionThreshold: 1024,
			LazyConnect:          false,
			MaxRetries:           3,
			MinRetryBackoff:      8 * time.Millisecond,
			MaxRetryBackoff:      512 * time.Millisecond,
			ReadOnly:             false,
			RouteByLatency:       false,
			RouteRandomly:        false,
		},
		Security: &RedisSecurityConfig{
			TLS:              false,
			TLSSkipVerify:    false,
			ClientCert:       false,
			EncryptionAtRest: false,
			ACL:              false,
			AllowedIPs:       []string{},
			ACLRules:         []RedisACLRule{},
		},
		Monitoring: &RedisMonitoringConfig{
			Enabled:             true,
			Interval:            30 * time.Second,
			ConnectionMetrics:   true,
			CommandMetrics:      true,
			MemoryMetrics:       true,
			PerformanceMetrics:  true,
			HealthCheckInterval: 1 * time.Minute,
			SlowLogThreshold:    100 * time.Millisecond,
			SlowLog:             true,
			Alerts: &RedisAlertConfig{
				Enabled:             true,
				MemoryThreshold:     85.0,
				ConnectionThreshold: 80.0,
				LatencyThreshold:    100 * time.Millisecond,
				ErrorRateThreshold:  5.0,
				CPUThreshold:        80.0,
			},
		},
		Cache: &RedisCacheConfig{
			Enabled:     true,
			TTL:         time.Hour,
			KeyPrefix:   "cache:",
			Compression: false,
		},
		Session: &RedisSessionConfig{
			KeyPrefix:       "session:",
			DefaultTTL:      24 * time.Hour,
			MaxTTL:          7 * 24 * time.Hour, // 7 days
			CleanupInterval: 1 * time.Hour,
			Encryption:      false,
			Compression:     false,
			Serialization:   "json",
		},
		RateLimit: &RedisRateLimitConfig{
			KeyPrefix:       "ratelimit:",
			DefaultWindow:   1 * time.Minute,
			DefaultLimit:    100,
			Algorithm:       "sliding_window",
			Distributed:     true,
			CleanupInterval: 5 * time.Minute,
		},
		PubSub: &RedisPubSubConfig{
			ChannelPrefix:        "pubsub:",
			MaxMessageSize:       1024 * 1024, // 1MB
			MessageTTL:           1 * time.Hour,
			Persistence:          false,
			Serialization:        "json",
			Compression:          false,
			SubscriberTimeout:    30 * time.Second,
			PublisherTimeout:     5 * time.Second,
			PatternSubscriptions: true,
		},
		Backup: &RedisBackupConfig{
			Enabled:       false,
			Schedule:      "0 3 * * *", // Daily at 3 AM
			Directory:     "redis-backups",
			RetentionDays: 7,
			Compression:   true,
			Encryption:    false,
			BackupType:    "rdb",
		},
	}
}
