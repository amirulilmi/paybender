package main

import (
	"context"
	"database/sql"
	"flag"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/golang-devlab-boilerplate/internal/infrastructure/config"
	"github.com/golang-devlab-boilerplate/pkg/logger"

	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/spf13/viper"
)

const (
	// Exit codes
	ExitSuccess = 0
	ExitError   = 1

	// Migration commands
	CmdUp     = "up"
	CmdDown   = "down"
	CmdStatus = "status"
	CmdCreate = "create"
	CmdForce  = "force"
	CmdDrop   = "drop"
	CmdGoto   = "goto"

	// Default values
	DefaultMigrationsPath = "./migrations"
	DefaultConfigPath     = "./configs"
	DefaultEnvironment    = "development"
)

type MigrationRunner struct {
	migrate *migrate.Migrate
	db      *sql.DB
	logger  logger.Logger
	config  *config.DatabaseConfig
}

type Options struct {
	Command        string
	Steps          int
	Version        uint
	MigrationsPath string
	ConfigPath     string
	Environment    string
	DatabaseURL    string
	Verbose        bool
	DryRun         bool
	Force          bool
	Name           string
}

func main() {
	opts := parseFlags()

	if opts.Verbose {
		log.SetFlags(log.LstdFlags | log.Lshortfile)
	}

	// Initialize logger
	logger := initLogger(opts.Verbose)

	// Load configuration
	cfg, err := loadConfig(opts.ConfigPath, opts.Environment)
	if err != nil {
		logger.Fatalf("Failed to load configuration: %v", err)
		os.Exit(ExitError)
	}

	// Create migration runner
	runner, err := NewMigrationRunner(cfg.Database, opts.MigrationsPath, logger)
	if err != nil {
		logger.Fatalf("Failed to create migration runner: %v", err)
		os.Exit(ExitError)
	}
	defer runner.Close()

	// Execute command
	if err := runner.Execute(opts); err != nil {
		logger.Errorf("Migration command failed [%s]: %v", opts.Command, err)
		os.Exit(ExitError)
	}

	logger.Infof("Migration command completed successfully: %s", opts.Command)
	os.Exit(ExitSuccess)
}

func parseFlags() *Options {
	opts := &Options{}

	flag.StringVar(&opts.Command, "command", "", "Migration command (up, down, status, create, force, drop, goto)")
	flag.IntVar(&opts.Steps, "steps", 0, "Number of migration steps (for up/down commands)")
	flag.UintVar(&opts.Version, "version", 0, "Target migration version (for goto command)")
	flag.StringVar(&opts.MigrationsPath, "path", DefaultMigrationsPath, "Path to migrations directory")
	flag.StringVar(&opts.ConfigPath, "config", DefaultConfigPath, "Path to configuration directory")
	flag.StringVar(&opts.Environment, "env", DefaultEnvironment, "Environment (development, staging, production)")
	flag.StringVar(&opts.DatabaseURL, "database-url", "", "Database URL (overrides config)")
	flag.BoolVar(&opts.Verbose, "verbose", false, "Enable verbose logging")
	flag.BoolVar(&opts.DryRun, "dry-run", false, "Show what would be executed without running")
	flag.BoolVar(&opts.Force, "force", false, "Force migration (use with caution)")
	flag.StringVar(&opts.Name, "name", "", "Migration name (for create command)")

	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "Usage: %s [options]\n\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "Migration tool for Payment Gateway Aggregator Platform\n\n")
		fmt.Fprintf(os.Stderr, "Commands:\n")
		fmt.Fprintf(os.Stderr, "  up [N]      Apply all or N up migrations\n")
		fmt.Fprintf(os.Stderr, "  down [N]    Apply all or N down migrations\n")
		fmt.Fprintf(os.Stderr, "  status      Show migration status\n")
		fmt.Fprintf(os.Stderr, "  create NAME Create new migration files\n")
		fmt.Fprintf(os.Stderr, "  force V     Set migration version without running\n")
		fmt.Fprintf(os.Stderr, "  drop        Drop everything inside database\n")
		fmt.Fprintf(os.Stderr, "  goto V      Migrate to version V\n\n")
		fmt.Fprintf(os.Stderr, "Options:\n")
		flag.PrintDefaults()
		fmt.Fprintf(os.Stderr, "\nExamples:\n")
		fmt.Fprintf(os.Stderr, "  %s -command=up                    # Apply all pending migrations\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "  %s -command=up -steps=1           # Apply next migration\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "  %s -command=down -steps=1         # Rollback last migration\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "  %s -command=status                # Show migration status\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "  %s -command=create -name=add_users # Create new migration\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "  %s -command=goto -version=5       # Migrate to version 5\n", os.Args[0])
	}

	flag.Parse()

	// Handle positional arguments for backward compatibility
	args := flag.Args()
	if len(args) > 0 && opts.Command == "" {
		opts.Command = args[0]
		if len(args) > 1 {
			switch opts.Command {
			case CmdUp, CmdDown:
				if steps, err := strconv.Atoi(args[1]); err == nil {
					opts.Steps = steps
				}
			case CmdCreate:
				opts.Name = args[1]
			case CmdForce, CmdGoto:
				if version, err := strconv.ParseUint(args[1], 10, 32); err == nil {
					opts.Version = uint(version)
				}
			}
		}
	}

	if opts.Command == "" {
		flag.Usage()
		os.Exit(ExitError)
	}

	return opts
}

func initLogger(verbose bool) logger.Logger {
	level := "info"
	if verbose {
		level = "debug"
	}

	// Create logger config
	config := &logger.Config{
		Type:         logger.ZapLogger,
		Level:        level,
		Format:       "console",
		Output:       "stdout",
		EnableColors: true,
		EnableCaller: verbose,
	}

	// Create logger using factory
	l, err := logger.NewLogger(config)
	if err != nil {
		// Fallback to simple logger
		return &simpleLogger{verbose: verbose}
	}

	return l
}

type simpleLogger struct {
	verbose bool
}

func (l *simpleLogger) Debug(msg string, fields ...logger.Fields) {
	if l.verbose {
		log.Printf("[DEBUG] %s %v", msg, fields)
	}
}

func (l *simpleLogger) Info(msg string, fields ...logger.Fields) {
	log.Printf("[INFO] %s %v", msg, fields)
}

func (l *simpleLogger) Warn(msg string, fields ...logger.Fields) {
	log.Printf("[WARN] %s %v", msg, fields)
}

func (l *simpleLogger) Error(msg string, fields ...logger.Fields) {
	log.Printf("[ERROR] %s %v", msg, fields)
}

func (l *simpleLogger) Fatal(msg string, fields ...logger.Fields) {
	log.Fatalf("[FATAL] %s %v", msg, fields)
}

func (l *simpleLogger) Panic(msg string, fields ...logger.Fields) {
	log.Panicf("[PANIC] %s %v", msg, fields)
}

func (l *simpleLogger) Debugf(format string, args ...interface{}) {
	if l.verbose {
		log.Printf("[DEBUG] "+format, args...)
	}
}

func (l *simpleLogger) Infof(format string, args ...interface{}) {
	log.Printf("[INFO] "+format, args...)
}

func (l *simpleLogger) Warnf(format string, args ...interface{}) {
	log.Printf("[WARN] "+format, args...)
}

func (l *simpleLogger) Errorf(format string, args ...interface{}) {
	log.Printf("[ERROR] "+format, args...)
}

func (l *simpleLogger) Fatalf(format string, args ...interface{}) {
	log.Fatalf("[FATAL] "+format, args...)
}

func (l *simpleLogger) Panicf(format string, args ...interface{}) {
	log.Panicf("[PANIC] "+format, args...)
}

func (l *simpleLogger) WithContext(ctx context.Context) logger.Logger {
	return l
}

func (l *simpleLogger) WithFields(fields logger.Fields) logger.Logger {
	return l
}

func (l *simpleLogger) WithField(key string, value interface{}) logger.Logger {
	return l
}

func (l *simpleLogger) WithError(err error) logger.Logger {
	return l
}

func (l *simpleLogger) SetLevel(level logger.LogLevel) {}

func (l *simpleLogger) GetLevel() logger.LogLevel {
	return logger.InfoLevel
}

func (l *simpleLogger) SetOutput(output io.Writer) {}

func (l *simpleLogger) IsLevelEnabled(level logger.LogLevel) bool {
	return true
}

func (l *simpleLogger) Sync() error {
	return nil
}

func (l *simpleLogger) Close() error {
	return nil
}

func loadConfig(configPath, environment string) (*config.Config, error) {
	viper.SetConfigName(environment)
	viper.SetConfigType("yaml")
	viper.AddConfigPath(configPath)

	// Set default values
	viper.SetDefault("database.driver", "postgres")
	viper.SetDefault("database.host", "localhost")
	viper.SetDefault("database.port", 5432)
	viper.SetDefault("database.sslmode", "disable")
	viper.SetDefault("database.timezone", "UTC")

	// Read environment variables
	viper.AutomaticEnv()
	viper.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))

	if err := viper.ReadInConfig(); err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	var cfg config.Config
	if err := viper.Unmarshal(&cfg); err != nil {
		return nil, fmt.Errorf("failed to unmarshal config: %w", err)
	}

	return &cfg, nil
}

func NewMigrationRunner(dbConfig *config.DatabaseConfig, migrationsPath string, logger logger.Logger) (*MigrationRunner, error) {
	// Build database URL
	databaseURL := fmt.Sprintf("postgres://%s:%s@%s:%d/%s?sslmode=%s",
		dbConfig.Username,
		dbConfig.Password,
		dbConfig.Host,
		dbConfig.Port,
		dbConfig.Name,
		dbConfig.SSLMode,
	)

	// Open database connection
	db, err := sql.Open("pgx", databaseURL)
	if err != nil {
		return nil, fmt.Errorf("failed to open database connection: %w", err)
	}

	// Test connection
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := db.PingContext(ctx); err != nil {
		db.Close()
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	// Create postgres driver instance
	driver, err := postgres.WithInstance(db, &postgres.Config{})
	if err != nil {
		db.Close()
		return nil, fmt.Errorf("failed to create postgres driver: %w", err)
	}

	// Get absolute path for migrations
	absPath, err := filepath.Abs(migrationsPath)
	if err != nil {
		return nil, fmt.Errorf("failed to get absolute path for migrations: %w", err)
	}

	// Create migrate instance
	m, err := migrate.NewWithDatabaseInstance(
		fmt.Sprintf("file://%s", absPath),
		"postgres",
		driver,
	)
	if err != nil {
		db.Close()
		return nil, fmt.Errorf("failed to create migrate instance: %w", err)
	}

	return &MigrationRunner{
		migrate: m,
		db:      db,
		logger:  logger,
		config:  dbConfig,
	}, nil
}

func (mr *MigrationRunner) Execute(opts *Options) error {
	switch opts.Command {
	case CmdUp:
		return mr.Up(opts.Steps, opts.DryRun)
	case CmdDown:
		return mr.Down(opts.Steps, opts.DryRun)
	case CmdStatus:
		return mr.Status()
	case CmdCreate:
		return mr.Create(opts.Name)
	case CmdForce:
		return mr.Force(opts.Version, opts.Force)
	case CmdDrop:
		return mr.Drop(opts.Force)
	case CmdGoto:
		return mr.Goto(opts.Version, opts.DryRun)
	default:
		return fmt.Errorf("unknown command: %s", opts.Command)
	}
}

func (mr *MigrationRunner) Up(steps int, dryRun bool) error {
	if dryRun {
		mr.logger.Info("DRY RUN: Would apply up migrations", logger.Fields{"steps": steps})
		return mr.showPendingMigrations()
	}

	if steps == 0 {
		mr.logger.Info("Applying all pending migrations")
		err := mr.migrate.Up()
		if err != nil && err != migrate.ErrNoChange {
			return fmt.Errorf("failed to apply migrations: %w", err)
		}
		if err == migrate.ErrNoChange {
			mr.logger.Info("No pending migrations")
		}
	} else {
		mr.logger.Info("Applying migrations", logger.Fields{"steps": steps})
		err := mr.migrate.Steps(steps)
		if err != nil && err != migrate.ErrNoChange {
			return fmt.Errorf("failed to apply %d migrations: %w", steps, err)
		}
		if err == migrate.ErrNoChange {
			mr.logger.Info("No migrations to apply")
		}
	}

	return mr.Status()
}

func (mr *MigrationRunner) Down(steps int, dryRun bool) error {
	if dryRun {
		mr.logger.Info("DRY RUN: Would rollback migrations", logger.Fields{"steps": steps})
		return mr.showAppliedMigrations()
	}

	if steps == 0 {
		mr.logger.Warn("Rolling back ALL migrations - this will drop all data!")
		err := mr.migrate.Down()
		if err != nil && err != migrate.ErrNoChange {
			return fmt.Errorf("failed to rollback migrations: %w", err)
		}
		if err == migrate.ErrNoChange {
			mr.logger.Info("No migrations to rollback")
		}
	} else {
		mr.logger.Info("Rolling back migrations", logger.Fields{"steps": steps})
		err := mr.migrate.Steps(-steps)
		if err != nil && err != migrate.ErrNoChange {
			return fmt.Errorf("failed to rollback %d migrations: %w", steps, err)
		}
		if err == migrate.ErrNoChange {
			mr.logger.Info("No migrations to rollback")
		}
	}

	return mr.Status()
}

func (mr *MigrationRunner) Status() error {
	version, dirty, err := mr.migrate.Version()
	if err != nil && err != migrate.ErrNilVersion {
		return fmt.Errorf("failed to get migration version: %w", err)
	}

	if err == migrate.ErrNilVersion {
		mr.logger.Info("No migrations have been applied")
		return nil
	}

	mr.logger.Info("Migration Status", logger.Fields{
		"current_version": version,
		"dirty":           dirty,
		"database":        mr.config.Name,
		"host":            mr.config.Host,
	})

	if dirty {
		mr.logger.Warn("Database is in dirty state - manual intervention may be required")
	}

	return nil
}

func (mr *MigrationRunner) Create(name string) error {
	if name == "" {
		return fmt.Errorf("migration name is required")
	}

	// Generate timestamp
	timestamp := time.Now().Format("20060102150405")
	baseName := fmt.Sprintf("%s_%s", timestamp, name)

	// Create migration files
	upFile := filepath.Join("migrations", baseName+".up.sql")
	downFile := filepath.Join("migrations", baseName+".down.sql")

	// Create up migration file
	upContent := fmt.Sprintf("-- Migration: %s\n-- Created: %s\n-- Description: %s\n\nBEGIN;\n\n-- Add your up migration here\n\nCOMMIT;\n",
		name, time.Now().Format(time.RFC3339), name)

	if err := os.WriteFile(upFile, []byte(upContent), 0644); err != nil {
		return fmt.Errorf("failed to create up migration file: %w", err)
	}

	// Create down migration file
	downContent := fmt.Sprintf("-- Migration: %s (rollback)\n-- Created: %s\n-- Description: Rollback %s\n\nBEGIN;\n\n-- Add your down migration here\n\nCOMMIT;\n",
		name, time.Now().Format(time.RFC3339), name)

	if err := os.WriteFile(downFile, []byte(downContent), 0644); err != nil {
		return fmt.Errorf("failed to create down migration file: %w", err)
	}

	mr.logger.Info("Migration files created", logger.Fields{
		"up_file":   upFile,
		"down_file": downFile,
	})

	return nil
}

func (mr *MigrationRunner) Force(version uint, force bool) error {
	if !force {
		return fmt.Errorf("force flag is required for this operation")
	}

	mr.logger.Warn("Forcing migration version", logger.Fields{"version": version})

	if err := mr.migrate.Force(int(version)); err != nil {
		return fmt.Errorf("failed to force migration version: %w", err)
	}

	mr.logger.Info("Migration version forced", logger.Fields{"version": version})
	return mr.Status()
}

func (mr *MigrationRunner) Drop(force bool) error {
	if !force {
		return fmt.Errorf("force flag is required for drop operation")
	}

	mr.logger.Warn("Dropping all database objects - THIS WILL DELETE ALL DATA!")

	if err := mr.migrate.Drop(); err != nil {
		return fmt.Errorf("failed to drop database: %w", err)
	}

	mr.logger.Info("Database dropped successfully")
	return nil
}

func (mr *MigrationRunner) Goto(version uint, dryRun bool) error {
	if dryRun {
		mr.logger.Info("DRY RUN: Would migrate to version", logger.Fields{"version": version})
		return mr.Status()
	}

	mr.logger.Info("Migrating to version", logger.Fields{"version": version})

	if err := mr.migrate.Migrate(version); err != nil && err != migrate.ErrNoChange {
		return fmt.Errorf("failed to migrate to version %d: %w", version, err)
	} else if err == migrate.ErrNoChange {
		mr.logger.Info("Already at target version", logger.Fields{"version": version})
	}

	return mr.Status()
}

func (mr *MigrationRunner) showPendingMigrations() error {
	// This is a simplified implementation
	// In a real scenario, you might want to parse migration files
	mr.logger.Info("Pending migrations would be applied")
	return nil
}

func (mr *MigrationRunner) showAppliedMigrations() error {
	// This is a simplified implementation
	// In a real scenario, you might want to query the migration table
	mr.logger.Info("Applied migrations would be rolled back")
	return nil
}

func (mr *MigrationRunner) Close() error {
	if mr.db != nil {
		return mr.db.Close()
	}
	return nil
}
