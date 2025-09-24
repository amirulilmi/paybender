package config

import (
	"fmt"
	"time"

	"go.uber.org/zap"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// DatabaseConfig represents database configuration
type DatabaseConfig struct {
	// Connection settings
	Driver   string `mapstructure:"driver" yaml:"driver" json:"driver"`
	Host     string `mapstructure:"host" yaml:"host" json:"host"`
	Port     int    `mapstructure:"port" yaml:"port" json:"port"`
	Name     string `mapstructure:"name" yaml:"name" json:"name"`
	Username string `mapstructure:"username" yaml:"username" json:"username"`
	Password string `mapstructure:"password" yaml:"password" json:"password"`
	SSLMode  string `mapstructure:"ssl_mode" yaml:"ssl_mode" json:"ssl_mode"`
	Timezone string `mapstructure:"timezone" yaml:"timezone" json:"timezone"`

	// Connection pool settings
	Pool *DatabasePoolConfig `mapstructure:"pool" yaml:"pool" json:"pool"`

	// Performance settings
	Performance *DatabasePerformanceConfig `mapstructure:"performance" yaml:"performance" json:"performance"`

	// Logging settings
	Logging *DatabaseLoggingConfig `mapstructure:"logging" yaml:"logging" json:"logging"`

	// Migration settings
	Migration *DatabaseMigrationConfig `mapstructure:"migration" yaml:"migration" json:"migration"`

	// Backup settings
	Backup *DatabaseBackupConfig `mapstructure:"backup" yaml:"backup" json:"backup"`

	// Monitoring settings
	Monitoring *DatabaseMonitoringConfig `mapstructure:"monitoring" yaml:"monitoring" json:"monitoring"`

	// Security settings
	Security *DatabaseSecurityConfig `mapstructure:"security" yaml:"security" json:"security"`

	// Read replicas configuration
	ReadReplicas []*DatabaseReplicaConfig `mapstructure:"read_replicas" yaml:"read_replicas" json:"read_replicas"`

	// Sharding configuration
	Sharding *DatabaseShardingConfig `mapstructure:"sharding" yaml:"sharding" json:"sharding"`
}

// DatabasePoolConfig represents connection pool configuration
type DatabasePoolConfig struct {
	// Maximum number of open connections to the database
	MaxOpenConns int `mapstructure:"max_open_conns" yaml:"max_open_conns" json:"max_open_conns"`

	// Maximum number of connections in the idle connection pool
	MaxIdleConns int `mapstructure:"max_idle_conns" yaml:"max_idle_conns" json:"max_idle_conns"`

	// Maximum amount of time a connection may be reused
	ConnMaxLifetime time.Duration `mapstructure:"conn_max_lifetime" yaml:"conn_max_lifetime" json:"conn_max_lifetime"`

	// Maximum amount of time a connection may be idle
	ConnMaxIdleTime time.Duration `mapstructure:"conn_max_idle_time" yaml:"conn_max_idle_time" json:"conn_max_idle_time"`

	// Connection timeout
	ConnTimeout time.Duration `mapstructure:"conn_timeout" yaml:"conn_timeout" json:"conn_timeout"`

	// Read timeout
	ReadTimeout time.Duration `mapstructure:"read_timeout" yaml:"read_timeout" json:"read_timeout"`

	// Write timeout
	WriteTimeout time.Duration `mapstructure:"write_timeout" yaml:"write_timeout" json:"write_timeout"`
}

// DatabasePerformanceConfig represents performance optimization settings
type DatabasePerformanceConfig struct {
	// Enable prepared statement cache
	PreparedStatementCache bool `mapstructure:"prepared_statement_cache" yaml:"prepared_statement_cache" json:"prepared_statement_cache"`

	// Prepared statement cache size
	PreparedStatementCacheSize int `mapstructure:"prepared_statement_cache_size" yaml:"prepared_statement_cache_size" json:"prepared_statement_cache_size"`

	// Enable query cache
	QueryCache bool `mapstructure:"query_cache" yaml:"query_cache" json:"query_cache"`

	// Query cache size in MB
	QueryCacheSize int `mapstructure:"query_cache_size" yaml:"query_cache_size" json:"query_cache_size"`

	// Enable connection compression
	Compression bool `mapstructure:"compression" yaml:"compression" json:"compression"`

	// Batch size for bulk operations
	BatchSize int `mapstructure:"batch_size" yaml:"batch_size" json:"batch_size"`

	// Enable auto vacuum
	AutoVacuum bool `mapstructure:"auto_vacuum" yaml:"auto_vacuum" json:"auto_vacuum"`

	// Shared buffer size in MB
	SharedBuffers int `mapstructure:"shared_buffers" yaml:"shared_buffers" json:"shared_buffers"`

	// Work memory in MB
	WorkMem int `mapstructure:"work_mem" yaml:"work_mem" json:"work_mem"`

	// Maintenance work memory in MB
	MaintenanceWorkMem int `mapstructure:"maintenance_work_mem" yaml:"maintenance_work_mem" json:"maintenance_work_mem"`
}

// DatabaseLoggingConfig represents database logging configuration
type DatabaseLoggingConfig struct {
	// Enable SQL logging
	Enabled bool `mapstructure:"enabled" yaml:"enabled" json:"enabled"`

	// Log level (silent, error, warn, info)
	Level string `mapstructure:"level" yaml:"level" json:"level"`

	// Log slow queries
	SlowQueries bool `mapstructure:"slow_queries" yaml:"slow_queries" json:"slow_queries"`

	// Slow query threshold
	SlowQueryThreshold time.Duration `mapstructure:"slow_query_threshold" yaml:"slow_query_threshold" json:"slow_query_threshold"`

	// Log all queries
	LogAllQueries bool `mapstructure:"log_all_queries" yaml:"log_all_queries" json:"log_all_queries"`

	// Colorful logging
	Colorful bool `mapstructure:"colorful" yaml:"colorful" json:"colorful"`

	// Ignore record not found error
	IgnoreRecordNotFoundError bool `mapstructure:"ignore_record_not_found_error" yaml:"ignore_record_not_found_error" json:"ignore_record_not_found_error"`

	// Parameter values in logs
	ParameterizedQueries bool `mapstructure:"parameterized_queries" yaml:"parameterized_queries" json:"parameterized_queries"`
}

// DatabaseMigrationConfig represents migration configuration
type DatabaseMigrationConfig struct {
	// Enable auto migration
	AutoMigrate bool `mapstructure:"auto_migrate" yaml:"auto_migrate" json:"auto_migrate"`

	// Migration directory
	Directory string `mapstructure:"directory" yaml:"directory" json:"directory"`

	// Migration table name
	TableName string `mapstructure:"table_name" yaml:"table_name" json:"table_name"`

	// Enable migration locking
	Locking bool `mapstructure:"locking" yaml:"locking" json:"locking"`

	// Migration timeout
	Timeout time.Duration `mapstructure:"timeout" yaml:"timeout" json:"timeout"`

	// Validate migration checksums
	ValidateChecksums bool `mapstructure:"validate_checksums" yaml:"validate_checksums" json:"validate_checksums"`

	// Allow missing migrations
	AllowMissing bool `mapstructure:"allow_missing" yaml:"allow_missing" json:"allow_missing"`

	// Clean disabled migrations
	CleanDisabled bool `mapstructure:"clean_disabled" yaml:"clean_disabled" json:"clean_disabled"`
}

// DatabaseBackupConfig represents backup configuration
type DatabaseBackupConfig struct {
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

	// S3 backup configuration
	S3 *DatabaseS3BackupConfig `mapstructure:"s3" yaml:"s3" json:"s3"`
}

// DatabaseS3BackupConfig represents S3 backup configuration
type DatabaseS3BackupConfig struct {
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

	// S3 endpoint (for compatible services)
	Endpoint string `mapstructure:"endpoint" yaml:"endpoint" json:"endpoint"`

	// Use SSL
	SSL bool `mapstructure:"ssl" yaml:"ssl" json:"ssl"`

	// S3 prefix for backup files
	Prefix string `mapstructure:"prefix" yaml:"prefix" json:"prefix"`
}

// DatabaseMonitoringConfig represents monitoring configuration
type DatabaseMonitoringConfig struct {
	// Enable monitoring
	Enabled bool `mapstructure:"enabled" yaml:"enabled" json:"enabled"`

	// Metrics collection interval
	Interval time.Duration `mapstructure:"interval" yaml:"interval" json:"interval"`

	// Enable query metrics
	QueryMetrics bool `mapstructure:"query_metrics" yaml:"query_metrics" json:"query_metrics"`

	// Enable connection metrics
	ConnectionMetrics bool `mapstructure:"connection_metrics" yaml:"connection_metrics" json:"connection_metrics"`

	// Enable performance metrics
	PerformanceMetrics bool `mapstructure:"performance_metrics" yaml:"performance_metrics" json:"performance_metrics"`

	// Health check interval
	HealthCheckInterval time.Duration `mapstructure:"health_check_interval" yaml:"health_check_interval" json:"health_check_interval"`

	// Alert thresholds
	Alerts *DatabaseAlertConfig `mapstructure:"alerts" yaml:"alerts" json:"alerts"`
}

// DatabaseAlertConfig represents alert configuration
type DatabaseAlertConfig struct {
	// Enable alerts
	Enabled bool `mapstructure:"enabled" yaml:"enabled" json:"enabled"`

	// Connection threshold percentage
	ConnectionThreshold float64 `mapstructure:"connection_threshold" yaml:"connection_threshold" json:"connection_threshold"`

	// Query duration threshold
	QueryDurationThreshold time.Duration `mapstructure:"query_duration_threshold" yaml:"query_duration_threshold" json:"query_duration_threshold"`

	// Error rate threshold percentage
	ErrorRateThreshold float64 `mapstructure:"error_rate_threshold" yaml:"error_rate_threshold" json:"error_rate_threshold"`

	// Disk usage threshold percentage
	DiskUsageThreshold float64 `mapstructure:"disk_usage_threshold" yaml:"disk_usage_threshold" json:"disk_usage_threshold"`

	// Memory usage threshold percentage
	MemoryUsageThreshold float64 `mapstructure:"memory_usage_threshold" yaml:"memory_usage_threshold" json:"memory_usage_threshold"`
}

// DatabaseSecurityConfig represents security configuration
type DatabaseSecurityConfig struct {
	// Enable SSL/TLS
	SSL bool `mapstructure:"ssl" yaml:"ssl" json:"ssl"`

	// SSL certificate path
	SSLCert string `mapstructure:"ssl_cert" yaml:"ssl_cert" json:"ssl_cert"`

	// SSL key path
	SSLKey string `mapstructure:"ssl_key" yaml:"ssl_key" json:"ssl_key"`

	// SSL CA certificate path
	SSLCA string `mapstructure:"ssl_ca" yaml:"ssl_ca" json:"ssl_ca"`

	// Enable connection encryption
	Encryption bool `mapstructure:"encryption" yaml:"encryption" json:"encryption"`

	// Encryption algorithm
	EncryptionAlgorithm string `mapstructure:"encryption_algorithm" yaml:"encryption_algorithm" json:"encryption_algorithm"`

	// Enable audit logging
	AuditLogging bool `mapstructure:"audit_logging" yaml:"audit_logging" json:"audit_logging"`

	// Audit log directory
	AuditLogDirectory string `mapstructure:"audit_log_directory" yaml:"audit_log_directory" json:"audit_log_directory"`

	// Enable row-level security
	RowLevelSecurity bool `mapstructure:"row_level_security" yaml:"row_level_security" json:"row_level_security"`

	// Enable data masking
	DataMasking bool `mapstructure:"data_masking" yaml:"data_masking" json:"data_masking"`

	// Allowed IP addresses
	AllowedIPs []string `mapstructure:"allowed_ips" yaml:"allowed_ips" json:"allowed_ips"`

	// Connection rate limiting
	RateLimit *DatabaseRateLimitConfig `mapstructure:"rate_limit" yaml:"rate_limit" json:"rate_limit"`
}

// DatabaseRateLimitConfig represents rate limiting configuration
type DatabaseRateLimitConfig struct {
	// Enable rate limiting
	Enabled bool `mapstructure:"enabled" yaml:"enabled" json:"enabled"`

	// Maximum connections per IP
	MaxConnectionsPerIP int `mapstructure:"max_connections_per_ip" yaml:"max_connections_per_ip" json:"max_connections_per_ip"`

	// Maximum queries per second
	MaxQueriesPerSecond int `mapstructure:"max_queries_per_second" yaml:"max_queries_per_second" json:"max_queries_per_second"`

	// Rate limit window
	Window time.Duration `mapstructure:"window" yaml:"window" json:"window"`

	// Burst size
	Burst int `mapstructure:"burst" yaml:"burst" json:"burst"`
}

// DatabaseReplicaConfig represents read replica configuration
type DatabaseReplicaConfig struct {
	// Replica name
	Name string `mapstructure:"name" yaml:"name" json:"name"`

	// Connection settings
	Host     string `mapstructure:"host" yaml:"host" json:"host"`
	Port     int    `mapstructure:"port" yaml:"port" json:"port"`
	Username string `mapstructure:"username" yaml:"username" json:"username"`
	Password string `mapstructure:"password" yaml:"password" json:"password"`

	// Replica weight for load balancing
	Weight int `mapstructure:"weight" yaml:"weight" json:"weight"`

	// Enable replica
	Enabled bool `mapstructure:"enabled" yaml:"enabled" json:"enabled"`

	// Replica lag threshold
	LagThreshold time.Duration `mapstructure:"lag_threshold" yaml:"lag_threshold" json:"lag_threshold"`

	// Health check interval
	HealthCheckInterval time.Duration `mapstructure:"health_check_interval" yaml:"health_check_interval" json:"health_check_interval"`
}

// DatabaseShardingConfig represents sharding configuration
type DatabaseShardingConfig struct {
	// Enable sharding
	Enabled bool `mapstructure:"enabled" yaml:"enabled" json:"enabled"`

	// Sharding strategy (hash, range, directory)
	Strategy string `mapstructure:"strategy" yaml:"strategy" json:"strategy"`

	// Sharding key
	Key string `mapstructure:"key" yaml:"key" json:"key"`

	// Number of shards
	ShardCount int `mapstructure:"shard_count" yaml:"shard_count" json:"shard_count"`

	// Shard configurations
	Shards []*DatabaseShardConfig `mapstructure:"shards" yaml:"shards" json:"shards"`
}

// DatabaseShardConfig represents individual shard configuration
type DatabaseShardConfig struct {
	// Shard ID
	ID int `mapstructure:"id" yaml:"id" json:"id"`

	// Shard name
	Name string `mapstructure:"name" yaml:"name" json:"name"`

	// Connection settings
	Host     string `mapstructure:"host" yaml:"host" json:"host"`
	Port     int    `mapstructure:"port" yaml:"port" json:"port"`
	Database string `mapstructure:"database" yaml:"database" json:"database"`
	Username string `mapstructure:"username" yaml:"username" json:"username"`
	Password string `mapstructure:"password" yaml:"password" json:"password"`

	// Shard range (for range-based sharding)
	RangeStart interface{} `mapstructure:"range_start" yaml:"range_start" json:"range_start"`
	RangeEnd   interface{} `mapstructure:"range_end" yaml:"range_end" json:"range_end"`

	// Enable shard
	Enabled bool `mapstructure:"enabled" yaml:"enabled" json:"enabled"`
}

// DatabaseManager manages database connections and configurations
type DatabaseManager struct {
	config     *DatabaseConfig
	primaryDB  *gorm.DB
	replicaDBs map[string]*gorm.DB
	shardDBs   map[int]*gorm.DB
	logger     *zap.Logger
}

// NewDatabaseManager creates a new database manager
func NewDatabaseManager(config *DatabaseConfig, logger *zap.Logger) *DatabaseManager {
	return &DatabaseManager{
		config:     config,
		replicaDBs: make(map[string]*gorm.DB),
		shardDBs:   make(map[int]*gorm.DB),
		logger:     logger,
	}
}

// Connect establishes database connections
func (dm *DatabaseManager) Connect() error {
	// Connect to primary database
	if err := dm.connectPrimary(); err != nil {
		return fmt.Errorf("failed to connect to primary database: %w", err)
	}

	// Connect to read replicas
	if err := dm.connectReplicas(); err != nil {
		dm.logger.Warn("Failed to connect to some read replicas", zap.Error(err))
	}

	// Connect to shards
	if err := dm.connectShards(); err != nil {
		dm.logger.Warn("Failed to connect to some shards", zap.Error(err))
	}

	dm.logger.Info("Database connections established successfully")
	return nil
}

// connectPrimary connects to the primary database
func (dm *DatabaseManager) connectPrimary() error {
	dsn := dm.buildDSN(dm.config)

	gormConfig := dm.buildGormConfig()

	db, err := gorm.Open(postgres.Open(dsn), gormConfig)
	if err != nil {
		return fmt.Errorf("failed to connect to primary database: %w", err)
	}

	// Configure connection pool
	if err := dm.configureConnectionPool(db); err != nil {
		return fmt.Errorf("failed to configure connection pool: %w", err)
	}

	dm.primaryDB = db
	dm.logger.Info("Connected to primary database", zap.String("host", dm.config.Host))
	return nil
}

// connectReplicas connects to read replicas
func (dm *DatabaseManager) connectReplicas() error {
	for _, replica := range dm.config.ReadReplicas {
		if !replica.Enabled {
			continue
		}

		replicaConfig := &DatabaseConfig{
			Driver:   dm.config.Driver,
			Host:     replica.Host,
			Port:     replica.Port,
			Name:     dm.config.Name,
			Username: replica.Username,
			Password: replica.Password,
			SSLMode:  dm.config.SSLMode,
			Timezone: dm.config.Timezone,
			Pool:     dm.config.Pool,
		}

		dsn := dm.buildDSN(replicaConfig)
		gormConfig := dm.buildGormConfig()

		db, err := gorm.Open(postgres.Open(dsn), gormConfig)
		if err != nil {
			dm.logger.Error("Failed to connect to read replica",
				zap.String("name", replica.Name),
				zap.String("host", replica.Host),
				zap.Error(err))
			continue
		}

		if err := dm.configureConnectionPool(db); err != nil {
			dm.logger.Error("Failed to configure replica connection pool",
				zap.String("name", replica.Name),
				zap.Error(err))
			continue
		}

		dm.replicaDBs[replica.Name] = db
		dm.logger.Info("Connected to read replica",
			zap.String("name", replica.Name),
			zap.String("host", replica.Host))
	}

	return nil
}

// connectShards connects to database shards
func (dm *DatabaseManager) connectShards() error {
	if dm.config.Sharding == nil || !dm.config.Sharding.Enabled {
		return nil
	}

	for _, shard := range dm.config.Sharding.Shards {
		if !shard.Enabled {
			continue
		}

		shardConfig := &DatabaseConfig{
			Driver:   dm.config.Driver,
			Host:     shard.Host,
			Port:     shard.Port,
			Name:     shard.Database,
			Username: shard.Username,
			Password: shard.Password,
			SSLMode:  dm.config.SSLMode,
			Timezone: dm.config.Timezone,
			Pool:     dm.config.Pool,
		}

		dsn := dm.buildDSN(shardConfig)
		gormConfig := dm.buildGormConfig()

		db, err := gorm.Open(postgres.Open(dsn), gormConfig)
		if err != nil {
			dm.logger.Error("Failed to connect to shard",
				zap.Int("shard_id", shard.ID),
				zap.String("name", shard.Name),
				zap.String("host", shard.Host),
				zap.Error(err))
			continue
		}

		if err := dm.configureConnectionPool(db); err != nil {
			dm.logger.Error("Failed to configure shard connection pool",
				zap.Int("shard_id", shard.ID),
				zap.String("name", shard.Name),
				zap.Error(err))
			continue
		}

		dm.shardDBs[shard.ID] = db
		dm.logger.Info("Connected to shard",
			zap.Int("shard_id", shard.ID),
			zap.String("name", shard.Name),
			zap.String("host", shard.Host))
	}

	return nil
}

// buildDSN builds database connection string
func (dm *DatabaseManager) buildDSN(config *DatabaseConfig) string {
	return fmt.Sprintf("%s://%s:%s@%s:%d/%s?sslmode=%s&timezone=%s",
		config.Driver,
		config.Username,
		config.Password,
		config.Host,
		config.Port,
		config.Name,
		config.SSLMode,
		config.Timezone,
	)
}

// buildGormConfig builds GORM configuration
func (dm *DatabaseManager) buildGormConfig() *gorm.Config {
	gormConfig := &gorm.Config{
		DisableForeignKeyConstraintWhenMigrating: true,
	}

	// Configure logging
	if dm.config.Logging != nil && dm.config.Logging.Enabled {
		logLevel := logger.Silent
		switch dm.config.Logging.Level {
		case "error":
			logLevel = logger.Error
		case "warn":
			logLevel = logger.Warn
		case "info":
			logLevel = logger.Info
		}

		gormConfig.Logger = logger.New(
			&gormLogWriter{logger: dm.logger},
			logger.Config{
				SlowThreshold:             dm.config.Logging.SlowQueryThreshold,
				LogLevel:                  logLevel,
				IgnoreRecordNotFoundError: dm.config.Logging.IgnoreRecordNotFoundError,
				Colorful:                  dm.config.Logging.Colorful,
				ParameterizedQueries:      dm.config.Logging.ParameterizedQueries,
			},
		)
	}

	return gormConfig
}

// configureConnectionPool configures database connection pool
func (dm *DatabaseManager) configureConnectionPool(db *gorm.DB) error {
	sqlDB, err := db.DB()
	if err != nil {
		return fmt.Errorf("failed to get underlying sql.DB: %w", err)
	}

	if dm.config.Pool != nil {
		if dm.config.Pool.MaxOpenConns > 0 {
			sqlDB.SetMaxOpenConns(dm.config.Pool.MaxOpenConns)
		}
		if dm.config.Pool.MaxIdleConns > 0 {
			sqlDB.SetMaxIdleConns(dm.config.Pool.MaxIdleConns)
		}
		if dm.config.Pool.ConnMaxLifetime > 0 {
			sqlDB.SetConnMaxLifetime(dm.config.Pool.ConnMaxLifetime)
		}
		if dm.config.Pool.ConnMaxIdleTime > 0 {
			sqlDB.SetConnMaxIdleTime(dm.config.Pool.ConnMaxIdleTime)
		}
	}

	return nil
}

// GetPrimary returns the primary database connection
func (dm *DatabaseManager) GetPrimary() *gorm.DB {
	return dm.primaryDB
}

// GetReplica returns a read replica connection by name
func (dm *DatabaseManager) GetReplica(name string) *gorm.DB {
	if db, exists := dm.replicaDBs[name]; exists {
		return db
	}
	return dm.primaryDB // Fallback to primary
}

// GetShard returns a shard connection by ID
func (dm *DatabaseManager) GetShard(shardID int) *gorm.DB {
	if db, exists := dm.shardDBs[shardID]; exists {
		return db
	}
	return dm.primaryDB // Fallback to primary
}

// GetReadConnection returns an appropriate read connection (replica or primary)
func (dm *DatabaseManager) GetReadConnection() *gorm.DB {
	// Simple round-robin selection of read replicas
	for _, db := range dm.replicaDBs {
		return db
	}
	return dm.primaryDB // Fallback to primary
}

// Close closes all database connections
func (dm *DatabaseManager) Close() error {
	var errors []error

	// Close primary connection
	if dm.primaryDB != nil {
		if sqlDB, err := dm.primaryDB.DB(); err == nil {
			if err := sqlDB.Close(); err != nil {
				errors = append(errors, fmt.Errorf("failed to close primary database: %w", err))
			}
		}
	}

	// Close replica connections
	for name, db := range dm.replicaDBs {
		if sqlDB, err := db.DB(); err == nil {
			if err := sqlDB.Close(); err != nil {
				errors = append(errors, fmt.Errorf("failed to close replica %s: %w", name, err))
			}
		}
	}

	// Close shard connections
	for shardID, db := range dm.shardDBs {
		if sqlDB, err := db.DB(); err == nil {
			if err := sqlDB.Close(); err != nil {
				errors = append(errors, fmt.Errorf("failed to close shard %d: %w", shardID, err))
			}
		}
	}

	if len(errors) > 0 {
		return fmt.Errorf("errors closing database connections: %v", errors)
	}

	dm.logger.Info("All database connections closed successfully")
	return nil
}

// HealthCheck performs health check on all database connections
func (dm *DatabaseManager) HealthCheck() error {
	// Check primary database
	if err := dm.checkConnection(dm.primaryDB, "primary"); err != nil {
		return fmt.Errorf("primary database health check failed: %w", err)
	}

	// Check replica databases
	for name, db := range dm.replicaDBs {
		if err := dm.checkConnection(db, fmt.Sprintf("replica-%s", name)); err != nil {
			dm.logger.Warn("Replica health check failed",
				zap.String("replica", name),
				zap.Error(err))
		}
	}

	// Check shard databases
	for shardID, db := range dm.shardDBs {
		if err := dm.checkConnection(db, fmt.Sprintf("shard-%d", shardID)); err != nil {
			dm.logger.Warn("Shard health check failed",
				zap.Int("shard_id", shardID),
				zap.Error(err))
		}
	}

	return nil
}

// checkConnection checks if a database connection is healthy
func (dm *DatabaseManager) checkConnection(db *gorm.DB, name string) error {
	if db == nil {
		return fmt.Errorf("database connection is nil")
	}

	sqlDB, err := db.DB()
	if err != nil {
		return fmt.Errorf("failed to get underlying sql.DB: %w", err)
	}

	if err := sqlDB.Ping(); err != nil {
		return fmt.Errorf("ping failed: %w", err)
	}

	dm.logger.Debug("Database connection healthy", zap.String("connection", name))
	return nil
}

// gormLogWriter implements GORM's logger interface using zap
type gormLogWriter struct {
	logger *zap.Logger
}

// Printf implements the GORM logger interface
func (w *gormLogWriter) Printf(format string, args ...interface{}) {
	w.logger.Info(fmt.Sprintf(format, args...))
}

// GetDatabaseDefaults returns default database configuration values
func GetDatabaseDefaults() *DatabaseConfig {
	return &DatabaseConfig{
		Driver:   "postgres",
		Host:     "localhost",
		Port:     5432,
		SSLMode:  "disable",
		Timezone: "UTC",
		Pool: &DatabasePoolConfig{
			MaxOpenConns:    25,
			MaxIdleConns:    5,
			ConnMaxLifetime: 5 * time.Minute,
			ConnMaxIdleTime: 5 * time.Minute,
			ConnTimeout:     30 * time.Second,
			ReadTimeout:     30 * time.Second,
			WriteTimeout:    30 * time.Second,
		},
		Performance: &DatabasePerformanceConfig{
			PreparedStatementCache:     true,
			PreparedStatementCacheSize: 100,
			QueryCache:                 false,
			QueryCacheSize:             64,
			Compression:                false,
			BatchSize:                  1000,
			AutoVacuum:                 true,
			SharedBuffers:              128,
			WorkMem:                    4,
			MaintenanceWorkMem:         64,
		},
		Logging: &DatabaseLoggingConfig{
			Enabled:                   true,
			Level:                     "warn",
			SlowQueries:               true,
			SlowQueryThreshold:        200 * time.Millisecond,
			LogAllQueries:             false,
			Colorful:                  false,
			IgnoreRecordNotFoundError: true,
			ParameterizedQueries:      true,
		},
		Migration: &DatabaseMigrationConfig{
			AutoMigrate:       false,
			Directory:         "migrations",
			TableName:         "schema_migrations",
			Locking:           true,
			Timeout:           5 * time.Minute,
			ValidateChecksums: true,
			AllowMissing:      false,
			CleanDisabled:     false,
		},
		Backup: &DatabaseBackupConfig{
			Enabled:       false,
			Schedule:      "0 2 * * *", // Daily at 2 AM
			Directory:     "backups",
			RetentionDays: 30,
			Compression:   true,
			Encryption:    false,
		},
		Monitoring: &DatabaseMonitoringConfig{
			Enabled:             true,
			Interval:            30 * time.Second,
			QueryMetrics:        true,
			ConnectionMetrics:   true,
			PerformanceMetrics:  true,
			HealthCheckInterval: 1 * time.Minute,
			Alerts: &DatabaseAlertConfig{
				Enabled:                true,
				ConnectionThreshold:    80.0,
				QueryDurationThreshold: 1 * time.Second,
				ErrorRateThreshold:     5.0,
				DiskUsageThreshold:     85.0,
				MemoryUsageThreshold:   90.0,
			},
		},
		Security: &DatabaseSecurityConfig{
			SSL:                 false,
			Encryption:          false,
			EncryptionAlgorithm: "AES-256",
			AuditLogging:        false,
			RowLevelSecurity:    false,
			DataMasking:         false,
			RateLimit: &DatabaseRateLimitConfig{
				Enabled:             false,
				MaxConnectionsPerIP: 10,
				MaxQueriesPerSecond: 100,
				Window:              1 * time.Minute,
				Burst:               20,
			},
		},
	}
}
