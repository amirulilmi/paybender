package postgres

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/golang-devlab-boilerplate/internal/infrastructure/config"
	"github.com/golang-devlab-boilerplate/pkg/errors"
	"github.com/golang-devlab-boilerplate/pkg/logger"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"
	"gorm.io/plugin/dbresolver"
)

type DatabaseConnection struct {
	db     *gorm.DB
	sqlDB  *sql.DB
	config *config.DatabaseConfig
	logger logger.Logger
}

type ConnectionOptions struct {
	MaxOpenConns    int
	MaxIdleConns    int
	ConnMaxLifetime time.Duration
	ConnMaxIdleTime time.Duration
	RetryAttempts   int
	RetryDelay      time.Duration
}

func NewDatabaseConnection(cfg *config.DatabaseConfig, log logger.Logger) (*DatabaseConnection, error) {
	conn := &DatabaseConnection{
		config: cfg,
		logger: log,
	}

	if err := conn.connect(); err != nil {
		return nil, errors.NewErrorBuilder().
			Message("failed to establish database connection").
			Code("DB_CONNECTION_FAILED").
			Type(errors.ErrorTypeInternal).
			Cause(err).
			Build()
	}

	return conn, nil
}

func (dc *DatabaseConnection) connect() error {
	opts := dc.getConnectionOptions()

	var db *gorm.DB
	var err error

	// Retry connection with exponential backoff
	for attempt := 1; attempt <= opts.RetryAttempts; attempt++ {
		db, err = dc.attemptConnection()
		if err == nil {
			break
		}

		dc.logger.Warn("Database connection attempt failed", logger.Fields{
			"attempt":      attempt,
			"max_attempts": opts.RetryAttempts,
			"error":        err.Error(),
		})

		if attempt < opts.RetryAttempts {
			time.Sleep(opts.RetryDelay * time.Duration(attempt))
		}
	}

	if err != nil {
		return errors.NewErrorBuilder().
			Message(fmt.Sprintf("failed to connect to database after %d attempts", opts.RetryAttempts)).
			Code("DB_CONNECTION_RETRY_FAILED").
			Type(errors.ErrorTypeInternal).
			Cause(err).
			Build()
	}

	dc.db = db

	// Get underlying sql.DB for connection pool configuration
	sqlDB, err := db.DB()
	if err != nil {
		return errors.NewErrorBuilder().
			Message("failed to get underlying sql.DB").
			Code("DB_SQL_DB_ACCESS_FAILED").
			Type(errors.ErrorTypeInternal).
			Cause(err).
			Build()
	}

	dc.sqlDB = sqlDB
	dc.configureConnectionPool(opts)

	dc.logger.Info("Database connection established successfully", logger.Fields{
		"host":     dc.config.Host,
		"port":     dc.config.Port,
		"database": dc.config.Name,
	})

	return nil
}

func (dc *DatabaseConnection) attemptConnection() (*gorm.DB, error) {
	dsn := dc.buildDSN()

	gormConfig := &gorm.Config{
		Logger: dc.getGormLogger(),
		NowFunc: func() time.Time {
			return time.Now().UTC()
		},
		DisableForeignKeyConstraintWhenMigrating: false,
		SkipDefaultTransaction:                   true,
		PrepareStmt:                              true,
	}

	db, err := gorm.Open(postgres.Open(dsn), gormConfig)
	if err != nil {
		return nil, errors.NewErrorBuilder().
			Message("failed to open database connection").
			Code("DB_OPEN_FAILED").
			Type(errors.ErrorTypeInternal).
			Cause(err).
			Build()
	}

	// Configure read/write splitting if replica is configured
	if len(dc.config.ReadReplicas) > 0 {
		replicas := make([]gorm.Dialector, 0, len(dc.config.ReadReplicas))
		for _, replica := range dc.config.ReadReplicas {
			if replica.Enabled {
				replicaDSN := dc.buildReplicaDSN(replica)
				replicas = append(replicas, postgres.Open(replicaDSN))
			}
		}
		if len(replicas) > 0 {
			err = db.Use(dbresolver.Register(dbresolver.Config{
				Replicas: replicas,
				Policy:   dbresolver.RandomPolicy{},
			}))
			if err != nil {
				return nil, errors.NewErrorBuilder().
					Message("failed to configure database resolver").
					Code("DB_RESOLVER_CONFIG_FAILED").
					Type(errors.ErrorTypeInternal).
					Cause(err).
					Build()
			}
		}
	}

	return db, nil
}

func (dc *DatabaseConnection) buildDSN() string {
	return fmt.Sprintf(
		"host=%s port=%d user=%s password=%s dbname=%s sslmode=%s TimeZone=%s",
		dc.config.Host,
		dc.config.Port,
		dc.config.Username,
		dc.config.Password,
		dc.config.Name,
		dc.config.SSLMode,
		dc.config.Timezone,
	)
}

func (dc *DatabaseConnection) buildReplicaDSN(replica *config.DatabaseReplicaConfig) string {
	return fmt.Sprintf(
		"host=%s port=%d user=%s password=%s dbname=%s sslmode=%s TimeZone=%s",
		replica.Host,
		replica.Port,
		replica.Username,
		replica.Password,
		dc.config.Name,
		dc.config.SSLMode,
		dc.config.Timezone,
	)
}

func (dc *DatabaseConnection) getConnectionOptions() ConnectionOptions {
	pool := dc.config.Pool
	if pool == nil {
		// Default values if pool config is not provided
		return ConnectionOptions{
			MaxOpenConns:    25,
			MaxIdleConns:    10,
			ConnMaxLifetime: 5 * time.Minute,
			ConnMaxIdleTime: 5 * time.Minute,
			RetryAttempts:   3,
			RetryDelay:      1 * time.Second,
		}
	}
	return ConnectionOptions{
		MaxOpenConns:    pool.MaxOpenConns,
		MaxIdleConns:    pool.MaxIdleConns,
		ConnMaxLifetime: pool.ConnMaxLifetime,
		ConnMaxIdleTime: pool.ConnMaxIdleTime,
		RetryAttempts:   3,               // Default retry attempts
		RetryDelay:      1 * time.Second, // Default retry delay
	}
}

func (dc *DatabaseConnection) configureConnectionPool(opts ConnectionOptions) {
	dc.sqlDB.SetMaxOpenConns(opts.MaxOpenConns)
	dc.sqlDB.SetMaxIdleConns(opts.MaxIdleConns)
	dc.sqlDB.SetConnMaxLifetime(opts.ConnMaxLifetime)
	dc.sqlDB.SetConnMaxIdleTime(opts.ConnMaxIdleTime)

	dc.logger.Info("Database connection pool configured", logger.Fields{
		"max_open_conns":     opts.MaxOpenConns,
		"max_idle_conns":     opts.MaxIdleConns,
		"conn_max_lifetime":  opts.ConnMaxLifetime,
		"conn_max_idle_time": opts.ConnMaxIdleTime,
	})
}

func (dc *DatabaseConnection) getGormLogger() gormlogger.Interface {
	logLevel := gormlogger.Silent

	if dc.config.Logging != nil {
		switch dc.config.Logging.Level {
		case "error":
			logLevel = gormlogger.Error
		case "warn":
			logLevel = gormlogger.Warn
		case "info":
			logLevel = gormlogger.Info
		default:
			logLevel = gormlogger.Silent
		}
	}

	slowThreshold := 200 * time.Millisecond
	if dc.config.Logging != nil {
		slowThreshold = dc.config.Logging.SlowQueryThreshold
	}

	return gormlogger.New(
		&gormLogWriter{logger: dc.logger},
		gormlogger.Config{
			SlowThreshold:             slowThreshold,
			LogLevel:                  logLevel,
			IgnoreRecordNotFoundError: dc.config.Logging != nil && dc.config.Logging.IgnoreRecordNotFoundError,
			ParameterizedQueries:      dc.config.Logging != nil && dc.config.Logging.ParameterizedQueries,
			Colorful:                  dc.config.Logging != nil && dc.config.Logging.Colorful,
		},
	)
}

// gormLogWriter implements GORM's logger interface using our logger
type gormLogWriter struct {
	logger logger.Logger
}

// Printf implements the GORM logger interface
func (w *gormLogWriter) Printf(format string, args ...interface{}) {
	w.logger.Infof(format, args...)
}

// DB returns the GORM database instance
func (dc *DatabaseConnection) DB() *gorm.DB {
	return dc.db
}

// SqlDB returns the underlying sql.DB instance
func (dc *DatabaseConnection) SqlDB() *sql.DB {
	return dc.sqlDB
}

// Ping checks if the database connection is alive
func (dc *DatabaseConnection) Ping(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	return dc.sqlDB.PingContext(ctx)
}

// Close closes the database connection
func (dc *DatabaseConnection) Close() error {
	if dc.sqlDB != nil {
		dc.logger.Info("Closing database connection")
		return dc.sqlDB.Close()
	}
	return nil
}

// GetStats returns database connection statistics
func (dc *DatabaseConnection) GetStats() sql.DBStats {
	if dc.sqlDB != nil {
		return dc.sqlDB.Stats()
	}
	return sql.DBStats{}
}

// HealthCheck performs a comprehensive health check
func (dc *DatabaseConnection) HealthCheck(ctx context.Context) error {
	// Check connection
	if err := dc.Ping(ctx); err != nil {
		return errors.NewErrorBuilder().
			Message("database ping failed").
			Code("DB_PING_FAILED").
			Type(errors.ErrorTypeInternal).
			Cause(err).
			Build()
	}

	// Check connection pool stats
	stats := dc.GetStats()
	if stats.OpenConnections == 0 {
		return errors.NewErrorBuilder().
			Message("no open database connections").
			Code("DB_NO_CONNECTIONS").
			Type(errors.ErrorTypeInternal).
			Build()
	}

	// Perform a simple query
	var result int
	if err := dc.db.WithContext(ctx).Raw("SELECT 1").Scan(&result).Error; err != nil {
		return errors.NewErrorBuilder().
			Message("database query test failed").
			Code("DB_QUERY_TEST_FAILED").
			Type(errors.ErrorTypeInternal).
			Cause(err).
			Build()
	}

	if result != 1 {
		return errors.NewErrorBuilder().
			Message(fmt.Sprintf("database query returned unexpected result: %d", result)).
			Code("DB_QUERY_UNEXPECTED_RESULT").
			Type(errors.ErrorTypeInternal).
			Build()
	}

	return nil
}

// BeginTransaction starts a new database transaction
func (dc *DatabaseConnection) BeginTransaction(ctx context.Context) *gorm.DB {
	return dc.db.WithContext(ctx).Begin()
}

// WithContext returns a new GORM instance with the given context
func (dc *DatabaseConnection) WithContext(ctx context.Context) *gorm.DB {
	return dc.db.WithContext(ctx)
}

// Migrate runs database migrations for the given models
func (dc *DatabaseConnection) Migrate(models ...interface{}) error {
	dc.logger.Info("Running database migrations")

	for _, model := range models {
		if err := dc.db.AutoMigrate(model); err != nil {
			return errors.NewErrorBuilder().
				Message(fmt.Sprintf("failed to migrate model %T", model)).
				Code("DB_MIGRATION_FAILED").
				Type(errors.ErrorTypeInternal).
				Cause(err).
				Build()
		}
	}

	dc.logger.Info("Database migrations completed successfully")
	return nil
}
