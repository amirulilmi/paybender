package main

import (
	"context"
	"database/sql"
	"flag"
	"fmt"
	"io"
	"log"
	"os"
	"strings"
	"time"

	"github.com/golang-devlab-boilerplate/internal/infrastructure/config"
	"github.com/golang-devlab-boilerplate/pkg/logger"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/spf13/viper"
)

const (
	// Exit codes
	ExitSuccess = 0
	ExitError   = 1

	// Seeder commands
	CmdSeed   = "seed"
	CmdReset  = "reset"
	CmdStatus = "status"
	CmdList   = "list"

	// Default paths
	DefaultSeedersPath = "./seeders"
	DefaultConfigPath  = "./configs"
	DefaultEnvironment = "development"
)

type DatabaseSeeder struct {
	db      *sql.DB
	logger  logger.Logger
	config  *config.DatabaseConfig
	seeders map[string]Seeder
}

type Seeder interface {
	Name() string
	Description() string
	Dependencies() []string
	Seed(ctx context.Context, db *sql.DB) error
	Reset(ctx context.Context, db *sql.DB) error
	IsSeeded(ctx context.Context, db *sql.DB) (bool, error)
}

type Options struct {
	Command     string
	SeedersPath string
	ConfigPath  string
	Environment string
	DatabaseURL string
	Verbose     bool
	Force       bool
	SeederName  string
	DryRun      bool
}

func main() {
	opts := parseFlags()

	if opts.Command == "" {
		fmt.Println("Usage: seeder -command=<seed|reset|status|list> [options]")
		os.Exit(ExitError)
	}

	logger := initLogger(opts.Verbose)

	// Load configuration
	cfg, err := loadConfig(opts.ConfigPath, opts.Environment)
	if err != nil {
		logger.Fatalf("Failed to load configuration: %v", err)
		os.Exit(ExitError)
	}

	// Create database seeder
	seeder, err := NewDatabaseSeeder(cfg.Database, opts.SeedersPath, logger)
	if err != nil {
		logger.Fatalf("Failed to create database seeder: %v", err)
		os.Exit(ExitError)
	}
	defer seeder.Close()

	// Execute command
	if err := seeder.Execute(opts); err != nil {
		logger.Errorf("Seeder command failed [%s]: %v", opts.Command, err)
		os.Exit(ExitError)
	}

	logger.Infof("Seeder command completed successfully: %s", opts.Command)
	os.Exit(ExitSuccess)
}

func parseFlags() *Options {
	opts := &Options{}

	flag.StringVar(&opts.Command, "command", "", "Seeder command (seed, reset, status, list)")
	flag.StringVar(&opts.SeedersPath, "seeders-path", DefaultSeedersPath, "Path to seeders directory")
	flag.StringVar(&opts.ConfigPath, "config-path", DefaultConfigPath, "Path to configuration files")
	flag.StringVar(&opts.Environment, "env", DefaultEnvironment, "Environment (development, testing, staging, production)")
	flag.StringVar(&opts.DatabaseURL, "database-url", "", "Database URL (overrides config)")
	flag.BoolVar(&opts.Verbose, "verbose", false, "Enable verbose logging")
	flag.BoolVar(&opts.Force, "force", false, "Force operation (skip confirmations)")
	flag.StringVar(&opts.SeederName, "seeder", "", "Specific seeder to run")
	flag.BoolVar(&opts.DryRun, "dry-run", false, "Show what would be done without executing")

	flag.Parse()

	// Validate required flags
	if opts.Command == "" {
		fmt.Println("Error: -command flag is required")
		os.Exit(ExitError)
	}

	// Validate command
	validCommands := []string{CmdSeed, CmdReset, CmdStatus, CmdList}
	validCommand := false
	for _, cmd := range validCommands {
		if opts.Command == cmd {
			validCommand = true
			break
		}
	}
	if !validCommand {
		fmt.Printf("Error: Invalid command '%s'. Valid commands: %s\n", opts.Command, strings.Join(validCommands, ", "))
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

	if err := viper.ReadInConfig(); err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	var cfg config.Config
	if err := viper.Unmarshal(&cfg); err != nil {
		return nil, fmt.Errorf("failed to unmarshal config: %w", err)
	}

	return &cfg, nil
}

func NewDatabaseSeeder(dbConfig *config.DatabaseConfig, seedersPath string, logger logger.Logger) (*DatabaseSeeder, error) {
	// Build connection string
	dsn := fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=%s TimeZone=%s",
		dbConfig.Host,
		dbConfig.Port,
		dbConfig.Username,
		dbConfig.Password,
		dbConfig.Name,
		dbConfig.SSLMode,
		dbConfig.Timezone,
	)

	// Open database connection
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to open database connection: %w", err)
	}

	// Configure connection pool
	db.SetMaxOpenConns(dbConfig.Pool.MaxOpenConns)
	db.SetMaxIdleConns(dbConfig.Pool.MaxIdleConns)
	db.SetConnMaxLifetime(dbConfig.Pool.ConnMaxLifetime)

	// Test connection
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := db.PingContext(ctx); err != nil {
		db.Close()
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	seeder := &DatabaseSeeder{
		db:      db,
		logger:  logger,
		config:  dbConfig,
		seeders: make(map[string]Seeder),
	}

	// Register built-in seeders
	seeder.registerSeeders()

	return seeder, nil
}

func (ds *DatabaseSeeder) registerSeeders() {
	// Register built-in seeders
	ds.seeders["users"] = &UsersSeeder{}
	ds.seeders["roles"] = &RolesSeeder{}
	ds.seeders["permissions"] = &PermissionsSeeder{}
	ds.seeders["audit_logs"] = &AuditLogsSeeder{}
	ds.seeders["sessions"] = &SessionsSeeder{}
}

func (ds *DatabaseSeeder) Execute(opts *Options) error {
	ctx := context.Background()

	switch opts.Command {
	case CmdSeed:
		return ds.Seed(ctx, opts)
	case CmdReset:
		return ds.Reset(ctx, opts)
	case CmdStatus:
		return ds.Status(ctx, opts)
	case CmdList:
		return ds.List(ctx, opts)
	default:
		return fmt.Errorf("unknown command: %s", opts.Command)
	}
}

func (ds *DatabaseSeeder) Seed(ctx context.Context, opts *Options) error {
	if opts.DryRun {
		ds.logger.Infof("DRY RUN: Would seed database")
		return ds.showSeedPlan(ctx, opts)
	}

	if opts.SeederName != "" {
		// Seed specific seeder
		seeder, exists := ds.seeders[opts.SeederName]
		if !exists {
			return fmt.Errorf("seeder '%s' not found", opts.SeederName)
		}

		return ds.runSeeder(ctx, seeder, opts.Force)
	}

	// Seed all seeders in dependency order
	return ds.seedAll(ctx, opts.Force)
}

func (ds *DatabaseSeeder) Reset(ctx context.Context, opts *Options) error {
	if opts.DryRun {
		ds.logger.Infof("DRY RUN: Would reset database seeds")
		return ds.showResetPlan(ctx, opts)
	}

	if !opts.Force {
		ds.logger.Warnf("This will delete all seeded data. Use --force to confirm.")
		return fmt.Errorf("operation cancelled")
	}

	if opts.SeederName != "" {
		// Reset specific seeder
		seeder, exists := ds.seeders[opts.SeederName]
		if !exists {
			return fmt.Errorf("seeder '%s' not found", opts.SeederName)
		}

		return ds.resetSeeder(ctx, seeder)
	}

	// Reset all seeders in reverse dependency order
	return ds.resetAll(ctx)
}

func (ds *DatabaseSeeder) Status(ctx context.Context, opts *Options) error {
	ds.logger.Infof("Database Seeding Status:")
	ds.logger.Infof("Database: %s@%s:%d", ds.config.Name, ds.config.Host, ds.config.Port)
	ds.logger.Infof("")

	for name, seeder := range ds.seeders {
		seeded, err := seeder.IsSeeded(ctx, ds.db)
		if err != nil {
			ds.logger.Errorf("Failed to check seeder status '%s': %v", name, err)
			continue
		}

		status := "NOT SEEDED"
		if seeded {
			status = "SEEDED"
		}

		ds.logger.Infof("  %-20s: %s - %s", name, status, seeder.Description())
	}

	return nil
}

func (ds *DatabaseSeeder) List(ctx context.Context, opts *Options) error {
	ds.logger.Infof("Available Seeders:")
	ds.logger.Infof("")

	for name, seeder := range ds.seeders {
		ds.logger.Infof("  %-20s: %s", name, seeder.Description())
		if deps := seeder.Dependencies(); len(deps) > 0 {
			ds.logger.Infof("  %-20s  Dependencies: %s", "", strings.Join(deps, ", "))
		}
		ds.logger.Infof("")
	}

	return nil
}

func (ds *DatabaseSeeder) runSeeder(ctx context.Context, seeder Seeder, force bool) error {
	// Check if already seeded
	seeded, err := seeder.IsSeeded(ctx, ds.db)
	if err != nil {
		return fmt.Errorf("failed to check if seeder is already run: %w", err)
	}

	if seeded && !force {
		ds.logger.Infof("Seeder '%s' already run, skipping (use --force to re-run)", seeder.Name())
		return nil
	}

	// Check dependencies
	for _, dep := range seeder.Dependencies() {
		depSeeder, exists := ds.seeders[dep]
		if !exists {
			return fmt.Errorf("dependency '%s' not found for seeder '%s'", dep, seeder.Name())
		}

		depSeeded, err := depSeeder.IsSeeded(ctx, ds.db)
		if err != nil {
			return fmt.Errorf("failed to check dependency '%s': %w", dep, err)
		}

		if !depSeeded {
			ds.logger.Infof("Running dependency '%s' for seeder '%s'", dep, seeder.Name())
			if err := ds.runSeeder(ctx, depSeeder, force); err != nil {
				return fmt.Errorf("failed to run dependency '%s': %w", dep, err)
			}
		}
	}

	// Run the seeder
	ds.logger.Infof("Running seeder: %s", seeder.Name())
	start := time.Now()

	if err := seeder.Seed(ctx, ds.db); err != nil {
		return fmt.Errorf("failed to run seeder '%s': %w", seeder.Name(), err)
	}

	duration := time.Since(start)
	ds.logger.Infof("Seeder '%s' completed in %v", seeder.Name(), duration)

	return nil
}

func (ds *DatabaseSeeder) resetSeeder(ctx context.Context, seeder Seeder) error {
	ds.logger.Infof("Resetting seeder: %s", seeder.Name())
	start := time.Now()

	if err := seeder.Reset(ctx, ds.db); err != nil {
		return fmt.Errorf("failed to reset seeder '%s': %w", seeder.Name(), err)
	}

	duration := time.Since(start)
	ds.logger.Infof("Seeder '%s' reset completed in %v", seeder.Name(), duration)

	return nil
}

func (ds *DatabaseSeeder) seedAll(ctx context.Context, force bool) error {
	// Simple dependency resolution - run in order
	order := []string{"roles", "permissions", "users", "audit_logs", "sessions"}

	for _, name := range order {
		seeder, exists := ds.seeders[name]
		if !exists {
			continue
		}

		if err := ds.runSeeder(ctx, seeder, force); err != nil {
			return err
		}
	}

	return nil
}

func (ds *DatabaseSeeder) resetAll(ctx context.Context) error {
	// Reset in reverse order
	order := []string{"sessions", "audit_logs", "users", "permissions", "roles"}

	for _, name := range order {
		seeder, exists := ds.seeders[name]
		if !exists {
			continue
		}

		if err := ds.resetSeeder(ctx, seeder); err != nil {
			return err
		}
	}

	return nil
}

func (ds *DatabaseSeeder) showSeedPlan(ctx context.Context, opts *Options) error {
	ds.logger.Infof("Seed Plan:")
	ds.logger.Infof("")

	if opts.SeederName != "" {
		seeder, exists := ds.seeders[opts.SeederName]
		if !exists {
			return fmt.Errorf("seeder '%s' not found", opts.SeederName)
		}

		ds.logger.Infof("  Would run: %s - %s", seeder.Name(), seeder.Description())
	} else {
		order := []string{"roles", "permissions", "users", "audit_logs", "sessions"}
		for _, name := range order {
			seeder, exists := ds.seeders[name]
			if !exists {
				continue
			}

			ds.logger.Infof("  Would run: %s - %s", seeder.Name(), seeder.Description())
		}
	}

	return nil
}

func (ds *DatabaseSeeder) showResetPlan(ctx context.Context, opts *Options) error {
	ds.logger.Infof("Reset Plan:")
	ds.logger.Infof("")

	if opts.SeederName != "" {
		seeder, exists := ds.seeders[opts.SeederName]
		if !exists {
			return fmt.Errorf("seeder '%s' not found", opts.SeederName)
		}

		ds.logger.Infof("  Would reset: %s - %s", seeder.Name(), seeder.Description())
	} else {
		order := []string{"sessions", "audit_logs", "users", "permissions", "roles"}
		for _, name := range order {
			seeder, exists := ds.seeders[name]
			if !exists {
				continue
			}

			ds.logger.Infof("  Would reset: %s - %s", seeder.Name(), seeder.Description())
		}
	}

	return nil
}

func (ds *DatabaseSeeder) Close() error {
	if ds.db != nil {
		return ds.db.Close()
	}
	return nil
}

// Built-in Seeders

// UsersSeeder seeds the users table with sample data
type UsersSeeder struct{}

func (s *UsersSeeder) Name() string {
	return "users"
}

func (s *UsersSeeder) Description() string {
	return "Seeds users table with sample user accounts"
}

func (s *UsersSeeder) Dependencies() []string {
	return []string{"roles"}
}

func (s *UsersSeeder) Seed(ctx context.Context, db *sql.DB) error {
	users := []map[string]interface{}{
		{
			"id":         "01234567-89ab-cdef-0123-456789abcdef",
			"email":      "admin@example.com",
			"username":   "admin",
			"first_name": "Admin",
			"last_name":  "User",
			"role":       "admin",
			"is_active":  true,
		},
		{
			"id":         "11234567-89ab-cdef-0123-456789abcdef",
			"email":      "user@example.com",
			"username":   "user",
			"first_name": "Regular",
			"last_name":  "User",
			"role":       "user",
			"is_active":  true,
		},
	}

	for _, user := range users {
		_, err := db.ExecContext(ctx, `
			INSERT INTO users (id, email, username, first_name, last_name, role, is_active, created_at, updated_at)
			VALUES ($1, $2, $3, $4, $5, $6, $7, NOW(), NOW())
			ON CONFLICT (email) DO NOTHING
		`, user["id"], user["email"], user["username"], user["first_name"], user["last_name"], user["role"], user["is_active"])
		if err != nil {
			return fmt.Errorf("failed to insert user %s: %w", user["email"], err)
		}
	}

	return nil
}

func (s *UsersSeeder) Reset(ctx context.Context, db *sql.DB) error {
	_, err := db.ExecContext(ctx, "DELETE FROM users WHERE email IN ('admin@example.com', 'user@example.com')")
	return err
}

func (s *UsersSeeder) IsSeeded(ctx context.Context, db *sql.DB) (bool, error) {
	var count int
	err := db.QueryRowContext(ctx, "SELECT COUNT(*) FROM users WHERE email IN ('admin@example.com', 'user@example.com')").Scan(&count)
	return count > 0, err
}

// RolesSeeder seeds the roles table
type RolesSeeder struct{}

func (s *RolesSeeder) Name() string {
	return "roles"
}

func (s *RolesSeeder) Description() string {
	return "Seeds roles table with default roles"
}

func (s *RolesSeeder) Dependencies() []string {
	return []string{}
}

func (s *RolesSeeder) Seed(ctx context.Context, db *sql.DB) error {
	roles := []map[string]interface{}{
		{"name": "admin", "description": "Administrator role with full access"},
		{"name": "user", "description": "Regular user role with limited access"},
		{"name": "moderator", "description": "Moderator role with content management access"},
	}

	for _, role := range roles {
		_, err := db.ExecContext(ctx, `
			INSERT INTO roles (name, description, created_at, updated_at)
			VALUES ($1, $2, NOW(), NOW())
			ON CONFLICT (name) DO NOTHING
		`, role["name"], role["description"])
		if err != nil {
			return fmt.Errorf("failed to insert role %s: %w", role["name"], err)
		}
	}

	return nil
}

func (s *RolesSeeder) Reset(ctx context.Context, db *sql.DB) error {
	_, err := db.ExecContext(ctx, "DELETE FROM roles WHERE name IN ('admin', 'user', 'moderator')")
	return err
}

func (s *RolesSeeder) IsSeeded(ctx context.Context, db *sql.DB) (bool, error) {
	var count int
	err := db.QueryRowContext(ctx, "SELECT COUNT(*) FROM roles WHERE name IN ('admin', 'user', 'moderator')").Scan(&count)
	return count > 0, err
}

// PermissionsSeeder seeds the permissions table
type PermissionsSeeder struct{}

func (s *PermissionsSeeder) Name() string {
	return "permissions"
}

func (s *PermissionsSeeder) Description() string {
	return "Seeds permissions table with default permissions"
}

func (s *PermissionsSeeder) Dependencies() []string {
	return []string{}
}

func (s *PermissionsSeeder) Seed(ctx context.Context, db *sql.DB) error {
	permissions := []map[string]interface{}{
		{"name": "users.create", "description": "Create users"},
		{"name": "users.read", "description": "Read users"},
		{"name": "users.update", "description": "Update users"},
		{"name": "users.delete", "description": "Delete users"},
		{"name": "roles.create", "description": "Create roles"},
		{"name": "roles.read", "description": "Read roles"},
		{"name": "roles.update", "description": "Update roles"},
		{"name": "roles.delete", "description": "Delete roles"},
	}

	for _, permission := range permissions {
		_, err := db.ExecContext(ctx, `
			INSERT INTO permissions (name, description, created_at, updated_at)
			VALUES ($1, $2, NOW(), NOW())
			ON CONFLICT (name) DO NOTHING
		`, permission["name"], permission["description"])
		if err != nil {
			return fmt.Errorf("failed to insert permission %s: %w", permission["name"], err)
		}
	}

	return nil
}

func (s *PermissionsSeeder) Reset(ctx context.Context, db *sql.DB) error {
	_, err := db.ExecContext(ctx, "DELETE FROM permissions WHERE name LIKE 'users.%' OR name LIKE 'roles.%'")
	return err
}

func (s *PermissionsSeeder) IsSeeded(ctx context.Context, db *sql.DB) (bool, error) {
	var count int
	err := db.QueryRowContext(ctx, "SELECT COUNT(*) FROM permissions WHERE name LIKE 'users.%' OR name LIKE 'roles.%'").Scan(&count)
	return count > 0, err
}

// AuditLogsSeeder seeds the audit_logs table with sample data
type AuditLogsSeeder struct{}

func (s *AuditLogsSeeder) Name() string {
	return "audit_logs"
}

func (s *AuditLogsSeeder) Description() string {
	return "Seeds audit_logs table with sample audit entries"
}

func (s *AuditLogsSeeder) Dependencies() []string {
	return []string{"users"}
}

func (s *AuditLogsSeeder) Seed(ctx context.Context, db *sql.DB) error {
	auditLogs := []map[string]interface{}{
		{
			"user_id":     "01234567-89ab-cdef-0123-456789abcdef",
			"action":      "user.login",
			"resource":    "authentication",
			"description": "User logged in successfully",
			"ip_address":  "192.168.1.100",
			"user_agent":  "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36",
		},
		{
			"user_id":     "11234567-89ab-cdef-0123-456789abcdef",
			"action":      "user.profile.update",
			"resource":    "user_profile",
			"description": "User updated profile information",
			"ip_address":  "192.168.1.101",
			"user_agent":  "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36",
		},
	}

	for _, log := range auditLogs {
		_, err := db.ExecContext(ctx, `
			INSERT INTO audit_logs (user_id, action, resource, description, ip_address, user_agent, created_at)
			VALUES ($1, $2, $3, $4, $5, $6, NOW())
		`, log["user_id"], log["action"], log["resource"], log["description"], log["ip_address"], log["user_agent"])
		if err != nil {
			return fmt.Errorf("failed to insert audit log: %w", err)
		}
	}

	return nil
}

func (s *AuditLogsSeeder) Reset(ctx context.Context, db *sql.DB) error {
	_, err := db.ExecContext(ctx, "DELETE FROM audit_logs WHERE user_id IN ('01234567-89ab-cdef-0123-456789abcdef', '11234567-89ab-cdef-0123-456789abcdef')")
	return err
}

func (s *AuditLogsSeeder) IsSeeded(ctx context.Context, db *sql.DB) (bool, error) {
	var count int
	err := db.QueryRowContext(ctx, "SELECT COUNT(*) FROM audit_logs WHERE user_id IN ('01234567-89ab-cdef-0123-456789abcdef', '11234567-89ab-cdef-0123-456789abcdef')").Scan(&count)
	return count > 0, err
}

// SessionsSeeder seeds the sessions table with sample data
type SessionsSeeder struct{}

func (s *SessionsSeeder) Name() string {
	return "sessions"
}

func (s *SessionsSeeder) Description() string {
	return "Seeds sessions table with sample session data"
}

func (s *SessionsSeeder) Dependencies() []string {
	return []string{"users"}
}

func (s *SessionsSeeder) Seed(ctx context.Context, db *sql.DB) error {
	sessions := []map[string]interface{}{
		{
			"id":         "session-01234567-89ab-cdef-0123-456789abcdef",
			"user_id":    "01234567-89ab-cdef-0123-456789abcdef",
			"token":      "token_admin_session_example",
			"ip_address": "192.168.1.100",
			"user_agent": "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36",
			"status":     "active",
		},
		{
			"id":         "session-11234567-89ab-cdef-0123-456789abcdef",
			"user_id":    "11234567-89ab-cdef-0123-456789abcdef",
			"token":      "token_user_session_example",
			"ip_address": "192.168.1.101",
			"user_agent": "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36",
			"status":     "active",
		},
	}

	for _, session := range sessions {
		_, err := db.ExecContext(ctx, `
			INSERT INTO sessions (id, user_id, token, ip_address, user_agent, status, created_at, updated_at, expires_at)
			VALUES ($1, $2, $3, $4, $5, $6, NOW(), NOW(), NOW() + INTERVAL '7 days')
			ON CONFLICT (id) DO NOTHING
		`, session["id"], session["user_id"], session["token"], session["ip_address"], session["user_agent"], session["status"])
		if err != nil {
			return fmt.Errorf("failed to insert session: %w", err)
		}
	}

	return nil
}

func (s *SessionsSeeder) Reset(ctx context.Context, db *sql.DB) error {
	_, err := db.ExecContext(ctx, "DELETE FROM sessions WHERE user_id IN ('01234567-89ab-cdef-0123-456789abcdef', '11234567-89ab-cdef-0123-456789abcdef')")
	return err
}

func (s *SessionsSeeder) IsSeeded(ctx context.Context, db *sql.DB) (bool, error) {
	var count int
	err := db.QueryRowContext(ctx, "SELECT COUNT(*) FROM sessions WHERE user_id IN ('01234567-89ab-cdef-0123-456789abcdef', '11234567-89ab-cdef-0123-456789abcdef')").Scan(&count)
	return count > 0, err
}
