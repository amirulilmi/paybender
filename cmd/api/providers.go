package main

import (
	"context"
	"fmt"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
	"gorm.io/gorm"

	"github.com/golang-devlab-boilerplate/internal/application/mapper"
	"github.com/golang-devlab-boilerplate/internal/application/usecase/auth"
	"github.com/golang-devlab-boilerplate/internal/application/usecase/user"
	"github.com/golang-devlab-boilerplate/internal/domain/repository"
	"github.com/golang-devlab-boilerplate/internal/domain/service"
	"github.com/golang-devlab-boilerplate/internal/infrastructure/config"
	"github.com/golang-devlab-boilerplate/internal/infrastructure/persistence/postgres"
	redis_persistence "github.com/golang-devlab-boilerplate/internal/infrastructure/persistence/redis"
	"github.com/golang-devlab-boilerplate/internal/infrastructure/security"
	"github.com/golang-devlab-boilerplate/internal/presentation/http/handler"
	"github.com/golang-devlab-boilerplate/internal/presentation/http/middleware"
	"github.com/golang-devlab-boilerplate/internal/presentation/http/router"
	"github.com/golang-devlab-boilerplate/internal/presentation/http/validator"
	"github.com/golang-devlab-boilerplate/pkg/events"
	"github.com/golang-devlab-boilerplate/pkg/logger"
	"github.com/golang-devlab-boilerplate/pkg/metrics"
	"github.com/golang-devlab-boilerplate/pkg/utils"
)

// Container holds all dependencies
type Container struct {
	// Core infrastructure
	Config  *config.Config
	Logger  logger.Logger
	Metrics *metrics.MetricsManager

	// Database connections
	DB    *gorm.DB
	Redis *redis.Client

	// Repository instances
	UserRepository       repository.UserRepository
	RoleRepository       repository.RoleRepository
	PermissionRepository repository.PermissionRepository
	AuditRepository      repository.AuditRepositoryInterface

	// Services
	AuthService  service.AuthenticationService
	UserService  service.UserService
	TokenService service.TokenService
	CacheService service.CacheService
	EmailService service.EmailService
	JWTService   security.JWTServiceInterface

	// Use cases
	LoginUseCase          *auth.LoginUseCase
	LogoutUseCase         *auth.LogoutUseCase
	RegisterUseCase       *auth.RegisterUseCase
	RefreshTokenUseCase   *auth.RefreshTokenUseCase
	VerifyEmailUseCase    *auth.VerifyEmailUseCase
	ForgotPasswordUseCase *auth.ForgotPasswordUseCase
	ResetPasswordUseCase  *auth.ResetPasswordUseCase
	ChangePasswordUseCase *user.ChangePasswordUseCase

	// Validation
	Validator *validator.HTTPValidator

	// Handlers
	AuthHandler   *handler.AuthHandler
	UserHandler   *handler.UserHandler
	AdminHandler  *handler.AdminHandler
	HealthHandler *handler.HealthHandler

	// Middleware
	AuthMiddleware      *middleware.AuthMiddleware
	RBACMiddleware      *middleware.RBACMiddleware
	SecurityMiddleware  *middleware.SecurityMiddleware
	CORSMiddleware      *middleware.CORSMiddleware
	RecoveryMiddleware  *middleware.RecoveryMiddleware
	RequestIDMiddleware *middleware.RequestIDMiddleware

	// Router
	Router *router.Router
}

// GetRouter returns the router instance
func (c *Container) GetRouter() *router.Router {
	return c.Router
}

// Infrastructure Providers

func ProvideConfig() (*config.Config, error) {
	// Create a basic logger for config loading
	basicLogger, err := zap.NewDevelopment()
	if err != nil {
		return nil, fmt.Errorf("failed to create basic logger: %w", err)
	}
	defer basicLogger.Sync()

	// Load configuration
	configManager, err := config.NewConfigManager(basicLogger)
	if err != nil {
		return nil, fmt.Errorf("failed to create config manager: %w", err)
	}

	return configManager.Get(), nil
}

func ProvideLogger(config *config.Config) (logger.Logger, error) {
	loggerConfig := &logger.Config{
		Type:         logger.ZapLogger,
		Level:        config.Logging.Level,
		Format:       config.Logging.Format,
		Output:       config.Logging.Output,
		EnableColors: false,
		EnableCaller: true,
		CallerSkip:   1,
		LocalTime:    true,
	}

	// Configure file logging if enabled
	if config.Logging.File != nil && config.Logging.File.Enabled {
		loggerConfig.Output = config.Logging.File.Path
		loggerConfig.MaxSize = config.Logging.File.MaxSize
		loggerConfig.MaxBackups = config.Logging.File.MaxBackups
		loggerConfig.MaxAge = config.Logging.File.MaxAge
		loggerConfig.Compress = config.Logging.File.Compress
	}

	return logger.NewLogger(loggerConfig)
}

func ProvideDB(config *config.Config, logger logger.Logger) (*gorm.DB, error) {
	dbManager := ProvideDatabaseManager(config, logger)
	if err := dbManager.Connect(); err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}
	return dbManager.GetPrimary(), nil
}

func ProvideRedis(config *config.Config, logger logger.Logger) (*redis.Client, error) {
	return ProvideRedisConnection(config, logger)
}

func ProvidePostgresConnection(config *config.Config, logger logger.Logger) (*gorm.DB, error) {
	dbConnection, err := postgres.NewDatabaseConnection(config.Database, logger)
	if err != nil {
		return nil, err
	}
	return dbConnection.DB(), nil
}

func ProvideRedisConnection(config *config.Config, logger logger.Logger) (*redis.Client, error) {
	if config.Redis == nil {
		return nil, fmt.Errorf("Redis configuration is missing")
	}

	// Create Redis client options
	opts := &redis.Options{
		Addr:     fmt.Sprintf("%s:%d", config.Redis.Host, config.Redis.Port),
		Password: config.Redis.Password,
		DB:       config.Redis.DB,
		Username: config.Redis.Username,
	}

	// Configure connection pool if available
	if config.Redis.Pool != nil {
		opts.PoolSize = config.Redis.Pool.PoolSize
		opts.MinIdleConns = config.Redis.Pool.MinIdleConns
		opts.MaxIdleConns = config.Redis.Pool.MaxIdleConns
		opts.ConnMaxLifetime = config.Redis.Pool.MaxConnAge
		opts.PoolTimeout = config.Redis.Pool.PoolTimeout
		opts.ConnMaxIdleTime = config.Redis.Pool.IdleTimeout
		opts.DialTimeout = config.Redis.Pool.DialTimeout
		opts.ReadTimeout = config.Redis.Pool.ReadTimeout
		opts.WriteTimeout = config.Redis.Pool.WriteTimeout
	}

	// Configure performance settings if available
	if config.Redis.Performance != nil {
		opts.MaxRetries = config.Redis.Performance.MaxRetries
		opts.MinRetryBackoff = config.Redis.Performance.MinRetryBackoff
		opts.MaxRetryBackoff = config.Redis.Performance.MaxRetryBackoff
	}

	// Create Redis client
	client := redis.NewClient(opts)

	// Test connection
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := client.Ping(ctx).Err(); err != nil {
		client.Close()
		return nil, fmt.Errorf("failed to connect to Redis: %w", err)
	}

	logger.Info("Redis connection established successfully")
	return client, nil
}

func ProvideDatabaseManager(cfg *config.Config, log logger.Logger) *config.DatabaseManager {
	zapLoggerImpl, ok := log.(*logger.ZapLoggerImpl)
	if !ok {
		return nil
	}

	zapLogger := zapLoggerImpl.GetZapLogger()
	return config.NewDatabaseManager(cfg.Database, zapLogger)
}

func ProvideTransactionManager(db *gorm.DB, userRepo func(*gorm.DB) repository.UserRepository, roleRepo func(*gorm.DB) repository.RoleRepository, permissionRepo func(*gorm.DB) repository.PermissionRepository, auditRepo func(*gorm.DB) repository.AuditRepository) repository.TransactionManager {
	return postgres.NewTransactionManager(
		db,
		userRepo,
		roleRepo,
		permissionRepo,
		auditRepo,
	)
}

// Repository Providers

func ProvideUserRepository(db *gorm.DB, logger logger.Logger) repository.UserRepository {
	return postgres.NewUserRepository(db, logger)
}

func ProvideRoleRepository(db *gorm.DB, logger logger.Logger) repository.RoleRepository {
	return postgres.NewRoleRepository(db, logger)
}

func ProvidePermissionRepository(db *gorm.DB, logger logger.Logger) repository.PermissionRepository {
	return postgres.NewPermissionRepository(db, logger)
}

func ProvideAuditRepository(db *gorm.DB, logger logger.Logger) repository.AuditRepositoryInterface {
	return postgres.NewAuditRepository(db, logger)
}

// Repository Factory Providers for TransactionManager

func ProvideUserRepositoryFactory(logger logger.Logger) func(*gorm.DB) repository.UserRepository {
	return func(db *gorm.DB) repository.UserRepository {
		return postgres.NewUserRepository(db, logger)
	}
}

func ProvideRoleRepositoryFactory(logger logger.Logger) func(*gorm.DB) repository.RoleRepository {
	return func(db *gorm.DB) repository.RoleRepository {
		return postgres.NewRoleRepository(db, logger)
	}
}

func ProvidePermissionRepositoryFactory(logger logger.Logger) func(*gorm.DB) repository.PermissionRepository {
	return func(db *gorm.DB) repository.PermissionRepository {
		return postgres.NewPermissionRepository(db, logger)
	}
}

func ProvideAuditRepositoryFactory(logger logger.Logger) func(*gorm.DB) repository.AuditRepository {
	return func(db *gorm.DB) repository.AuditRepository {
		return postgres.NewAuditRepository(db, logger)
	}
}

// Service Providers

func ProvideAuthConfig() *service.AuthConfig {
	return &service.AuthConfig{
		MinPasswordLength:          8,
		MaxPasswordLength:          128,
		RequireUppercase:           true,
		RequireLowercase:           true,
		RequireNumbers:             true,
		RequireSpecialChars:        true,
		PasswordHistoryCount:       5,
		PasswordExpiryDays:         90,
		SessionDuration:            24 * time.Hour,
		RememberMeDuration:         30 * 24 * time.Hour,
		RefreshTokenDuration:       7 * 24 * time.Hour,
		MaxActiveSessions:          5,
		MaxFailedAttempts:          5,
		LockoutDuration:            15 * time.Minute,
		RiskThreshold:              0.8,
		Require2FA:                 false,
		RequireEmailVerification:   true,
		LoginRateLimit:             10,
		PasswordResetRateLimit:     3,
		EmailVerificationRateLimit: 5,
		JWTSecret:                  "your-jwt-secret-key",
	}
}

func ProvideAuthService(
	userRepo repository.UserRepository,
	auditRepo repository.AuditRepositoryInterface,
	tokenService service.TokenService,
	emailService service.EmailService,
	cacheService service.CacheService,
	config *service.AuthConfig,
) service.AuthenticationService {
	return service.NewAuthenticationService(
		userRepo,
		auditRepo,
		tokenService,
		emailService,
		cacheService,
		config,
	)
}

func ProvideUserService(
	userRepo repository.UserRepository,
	roleRepo repository.RoleRepository,
	permissionRepo repository.PermissionRepository,
	auditRepo repository.AuditRepositoryInterface,
	emailService service.EmailService,
	cacheService service.CacheService,
	logger logger.Logger,
	metrics metrics.Metrics,
) service.UserService {
	return service.NewUserService(userRepo, roleRepo, permissionRepo, auditRepo, emailService, cacheService)
}

func ProvideTokenService(config *config.Config, logger logger.Logger) service.TokenService {
	return service.NewTokenService()
}

func ProvideRedisConnectionManager(redisClient *redis.Client, logger logger.Logger, config *config.Config) (*redis_persistence.ConnectionManager, error) {
	if redisClient == nil {
		return nil, fmt.Errorf("Redis client is required")
	}

	connectionOptions := &redis_persistence.ConnectionOptions{
		Config:  config.Redis,
		Logger:  logger,
		Context: context.Background(),
	}

	connectionManager, err := redis_persistence.NewConnectionManager(connectionOptions)
	if err != nil {
		return nil, fmt.Errorf("failed to create connection manager: %w", err)
	}

	// Connect to Redis to initialize the client
	if err := connectionManager.Connect(); err != nil {
		return nil, fmt.Errorf("failed to connect to Redis: %w", err)
	}

	return connectionManager, nil
}

// CacheServiceAdapter adapts the Redis cache service to match the domain interface
type CacheServiceAdapter struct {
	redisCache *redis_persistence.CacheService
}

// BulkOperation adapts the Redis implementation to match the domain interface
func (a *CacheServiceAdapter) BulkOperation(ctx context.Context, operations []service.CacheBulkOperation) ([]service.CacheBulkResult, error) {
	// Call the Redis BulkOperation method with the slice of operations
	return a.redisCache.BulkOperation(ctx, operations)
}

// Delegate all other methods to the Redis cache service
func (a *CacheServiceAdapter) Get(ctx context.Context, key string) (interface{}, error) {
	return a.redisCache.Get(ctx, key)
}

func (a *CacheServiceAdapter) Set(ctx context.Context, key string, value interface{}, options *service.CacheOptions) error {
	return a.redisCache.Set(ctx, key, value, options)
}

func (a *CacheServiceAdapter) Delete(ctx context.Context, key string) error {
	return a.redisCache.Delete(ctx, key)
}

func (a *CacheServiceAdapter) Exists(ctx context.Context, key string) (bool, error) {
	return a.redisCache.Exists(ctx, key)
}

func (a *CacheServiceAdapter) Expire(ctx context.Context, key string, ttl time.Duration) error {
	return a.redisCache.Expire(ctx, key, ttl)
}

func (a *CacheServiceAdapter) TTL(ctx context.Context, key string) (time.Duration, error) {
	return a.redisCache.TTL(ctx, key)
}

func (a *CacheServiceAdapter) SetWithTTL(ctx context.Context, key string, value interface{}, ttl time.Duration) error {
	return a.redisCache.SetWithTTL(ctx, key, value, ttl)
}

func (a *CacheServiceAdapter) GetMultiple(ctx context.Context, keys []string) (map[string]interface{}, error) {
	return a.redisCache.GetMultiple(ctx, keys)
}

func (a *CacheServiceAdapter) SetMultiple(ctx context.Context, entries map[string]interface{}, options *service.CacheOptions) error {
	return a.redisCache.SetMultiple(ctx, entries, options)
}

func (a *CacheServiceAdapter) DeleteMultiple(ctx context.Context, keys []string) (int64, error) {
	return a.redisCache.DeleteMultiple(ctx, keys)
}

func (a *CacheServiceAdapter) GetWithMetadata(ctx context.Context, key string) (*service.CacheEntry, error) {
	return a.redisCache.GetWithMetadata(ctx, key)
}

func (a *CacheServiceAdapter) SetWithMetadata(ctx context.Context, key string, entry *service.CacheEntry) error {
	// This method is not implemented in Redis cache service, return not implemented error
	return fmt.Errorf("CACHE_NOT_IMPLEMENTED: SetWithMetadata operation not implemented")
}

func (a *CacheServiceAdapter) GetPattern(ctx context.Context, pattern string) (map[string]interface{}, error) {
	// This method is not directly available, use GetKeys and GetMultiple
	keys, err := a.redisCache.GetKeys(ctx, pattern)
	if err != nil {
		return nil, err
	}
	return a.redisCache.GetMultiple(ctx, keys)
}

func (a *CacheServiceAdapter) DeletePattern(ctx context.Context, pattern string) (int64, error) {
	return a.redisCache.DeletePattern(ctx, pattern)
}

func (a *CacheServiceAdapter) Keys(ctx context.Context, pattern string) ([]string, error) {
	return a.redisCache.GetKeys(ctx, pattern)
}

func (a *CacheServiceAdapter) Flush(ctx context.Context) error {
	return a.redisCache.Flush(ctx)
}

func (a *CacheServiceAdapter) Clear(ctx context.Context) error {
	return a.redisCache.Clear(ctx)
}

func (a *CacheServiceAdapter) Size(ctx context.Context) (int64, error) {
	// This method is not implemented in Redis cache service, return not implemented error
	return 0, fmt.Errorf("CACHE_NOT_IMPLEMENTED: Size operation not implemented")
}

func (a *CacheServiceAdapter) Stats(ctx context.Context) (*service.CacheStatistics, error) {
	return a.redisCache.GetStatistics(ctx)
}

func (a *CacheServiceAdapter) Ping(ctx context.Context) error {
	return a.redisCache.Ping(ctx)
}

func (a *CacheServiceAdapter) GetHealth(ctx context.Context) (*service.CacheHealth, error) {
	return a.redisCache.GetHealth(ctx)
}

func (a *CacheServiceAdapter) Subscribe(ctx context.Context, pattern string, callback func(string, interface{})) error {
	// This method is not implemented in Redis cache service, return not implemented error
	return fmt.Errorf("CACHE_NOT_IMPLEMENTED: Subscribe operation not implemented")
}

func (a *CacheServiceAdapter) Unsubscribe(ctx context.Context, pattern string) error {
	// This method is not implemented in Redis cache service, return not implemented error
	return fmt.Errorf("CACHE_NOT_IMPLEMENTED: Unsubscribe operation not implemented")
}

func ProvideCacheService(
	redisClient *redis.Client,
	logger logger.Logger,
	metrics *metrics.MetricsManager,
	config *config.Config,
) (service.CacheService, error) {
	// Create connection manager
	connectionManager, err := ProvideRedisConnectionManager(redisClient, logger, config)
	if err != nil {
		return nil, fmt.Errorf("failed to create Redis connection manager: %w", err)
	}

	// Create cache service options
	cacheOptions := &redis_persistence.CacheServiceOptions{
		ConnectionManager: connectionManager,
		Config:           config.Cache,
		Logger:           logger,
		DefaultNamespace: "paybender",
	}

	redisCache, err := redis_persistence.NewCacheService(cacheOptions)
	if err != nil {
		return nil, fmt.Errorf("failed to create Redis cache service: %w", err)
	}

	// Return the adapter that implements the domain interface
	return &CacheServiceAdapter{redisCache: redisCache}, nil
}

func ProvideEmailService() service.EmailService {
	return service.NewEmailService()
}

func ProvideBlacklistService(cacheService service.CacheService, logger logger.Logger) security.BlacklistServiceInterface {
	return security.NewBlacklistService(cacheService, logger)
}

func ProvideJWTService(
	config *config.Config,
	logger logger.Logger,
	blacklistService security.BlacklistServiceInterface,
) security.JWTServiceInterface {
	jwtService, err := security.NewJWTService(config.JWT, logger, blacklistService)
	if err != nil {
		panic(fmt.Sprintf("failed to create JWT service: %v", err))
	}
	return jwtService
}

// Middleware Configuration Providers

func ProvideRBACConfig(
	userRepo repository.UserRepository,
	roleRepo repository.RoleRepository,
	permissionRepo repository.PermissionRepository,
	logger logger.Logger,
	metrics metrics.Metrics,
) *middleware.RBACConfig {
	return &middleware.RBACConfig{
		UserRepository:       userRepo,
		RoleRepository:       roleRepo,
		PermissionRepository: permissionRepo,
		Logger:               logger,
		Metrics:              metrics,
		CacheEnabled:         true,
		CacheTTL:             5 * time.Minute,
	}
}

func ProvideSecurityConfig() *middleware.SecurityConfig {
	return &middleware.SecurityConfig{
		CSPEnabled:                true,
		CSPDirective:              "default-src 'self'",
		HSTSEnabled:               true,
		HSTSMaxAge:                31536000,
		HSTSIncludeSubdomains:     true,
		FrameOptionsEnabled:       true,
		FrameOptionsValue:         "DENY",
		ContentTypeOptionsEnabled: true,
		ReferrerPolicyEnabled:     true,
		ReferrerPolicyValue:       "strict-origin-when-cross-origin",
	}
}

func ProvideCORSConfig() *middleware.CORSConfig {
	return &middleware.CORSConfig{
		AllowedOrigins:   []string{"http://localhost:3000"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Origin", "Content-Type", "Accept", "Authorization"},
		ExposedHeaders:   []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}
}

func ProvideRecoveryMiddlewareConfig(config *config.Config, logger logger.Logger, metrics metrics.Metrics) *middleware.RecoveryMiddlewareConfig {
	return &middleware.RecoveryMiddlewareConfig{
		Logger:       logger,
		Metrics:      metrics,
		IncludeStack: config.App.Environment != "production",
	}
}

func ProvideRequestIDConfig() *middleware.RequestIDConfig {
	return middleware.DefaultRequestIDConfig()
}

// Validator Providers

func ProvideValidator(
	logger logger.Logger,
	metrics *metrics.MetricsManager,
) *validator.HTTPValidator {
	config := &validator.ValidationConfig{
		StrictMode:      true,
		ErrorFormat:     "detailed",
		TranslateErrors: true,
		MaxErrors:       10,
	}
	return validator.NewHTTPValidator(config, logger)
}

func ProvideUtilsValidator() *utils.Validator {
	return utils.NewValidator()
}

// Metrics Providers

func ProvideMetrics(config *config.Config) *metrics.MetricsManager {
	metricsConfig := &metrics.MetricsConfig{
		Enabled:   config.Monitoring.Metrics.Enabled,
		Path:      config.Monitoring.Metrics.Path,
		Namespace: config.Monitoring.Metrics.Namespace,
		Subsystem: config.Monitoring.Metrics.Subsystem,
		Provider:  "prometheus",
		Address:   "0.0.0.0",
		Port:      9090, // Use separate port for Prometheus metrics
	}
	provider := metrics.NewPrometheusProvider(metricsConfig)
	manager := metrics.NewMetricsManager(metricsConfig, provider)

	// Initialize the metrics manager to set up all metric instances
	if err := manager.Initialize(); err != nil {
		panic(fmt.Sprintf("Failed to initialize metrics manager: %v", err))
	}

	return manager
}

// ProvideMetricsInterface provides metrics.Metrics interface from MetricsManager
func ProvideMetricsInterface(manager *metrics.MetricsManager) metrics.Metrics {
	return manager
}

// Mapper Providers

func ProvideAuthMapper() *mapper.AuthMapper {
	return mapper.NewAuthMapper()
}

func ProvideUserMapper() *mapper.UserMapper {
	return mapper.NewUserMapper()
}

// Event Providers

func ProvideEventBus() events.EventBus {
	config := &events.EventBusConfig{
		MaxWorkers:     10,
		BufferSize:     1000,
		HandlerTimeout: 30 * time.Second,
		RetryAttempts:  3,
		RetryDelay:     time.Second,
		EnableMetrics:  true,
		EnableTracing:  true,
	}
	return events.NewInMemoryEventBus(config)
}

// Use Case Providers

func ProvideLoginUseCase(
	userRepo repository.UserRepository,
	authService service.AuthenticationService,
	jwtService security.JWTServiceInterface,
	userService service.UserService,
	mapper *mapper.AuthMapper,
	logger logger.Logger,
	metrics metrics.Metrics,
	transactionMgr repository.TransactionManager,
) *auth.LoginUseCase {
	return auth.NewLoginUseCase(userRepo, authService, jwtService, userService, mapper, logger, metrics, transactionMgr)
}

func ProvideLogoutUseCase(
	userRepo repository.UserRepository,
	authService service.AuthenticationService,
	jwtService security.JWTServiceInterface,
	mapper *mapper.AuthMapper,
	logger logger.Logger,
	metrics metrics.Metrics,
	transactionMgr repository.TransactionManager,
) *auth.LogoutUseCase {
	return auth.NewLogoutUseCase(userRepo, authService, jwtService, mapper, logger, metrics, transactionMgr)
}

func ProvideRegisterUseCase(
	userRepo repository.UserRepository,
	userService service.UserService,
	jwtService security.JWTServiceInterface,
	transactionMgr repository.TransactionManager,
	emailService service.EmailService,
	mapper *mapper.AuthMapper,
	validator *utils.Validator,
	logger logger.Logger,
) *auth.RegisterUseCase {
	return auth.NewRegisterUseCase(
		userRepo,
		userService,
		jwtService,
		transactionMgr,
		emailService,
		mapper,
		validator,
		logger,
	)
}

func ProvideRefreshTokenUseCase(
	userRepo repository.UserRepository,
	authService service.AuthenticationService,
	jwtService security.JWTServiceInterface,
	mapper *mapper.AuthMapper,
	logger logger.Logger,
	metrics metrics.Metrics,
	transactionMgr repository.TransactionManager,
) *auth.RefreshTokenUseCase {
	return auth.NewRefreshTokenUseCase(userRepo, authService, jwtService, mapper, logger, metrics, transactionMgr)
}

func ProvideVerifyEmailUseCase(
	userRepo repository.UserRepository,
	transactionMgr repository.TransactionManager,
	mapper *mapper.AuthMapper,
	logger logger.Logger,
) *auth.VerifyEmailUseCase {
	return auth.NewVerifyEmailUseCase(userRepo, transactionMgr, mapper, logger)
}

func ProvideForgotPasswordUseCase(
	userRepo repository.UserRepository,
	emailService service.EmailService,
	transactionMgr repository.TransactionManager,
	mapper *mapper.AuthMapper,
	logger logger.Logger,
) *auth.ForgotPasswordUseCase {
	return auth.NewForgotPasswordUseCase(userRepo, emailService, transactionMgr, mapper, logger)
}

func ProvideResetPasswordUseCase(
	userRepo repository.UserRepository,
	authService service.AuthenticationService,
	jwtService security.JWTServiceInterface,
	transactionMgr repository.TransactionManager,
	mapper *mapper.AuthMapper,
	logger logger.Logger,
	metrics metrics.Metrics,
) *auth.ResetPasswordUseCase {
	return auth.NewResetPasswordUseCase(userRepo, authService, jwtService, transactionMgr, mapper, logger, metrics)
}

func ProvideChangePasswordUseCase(
	userRepo repository.UserRepository,
	userService service.UserService,
	authService service.AuthenticationService,
	emailService service.EmailService,
	mapper *mapper.UserMapper,
	logger logger.Logger,
) *user.ChangePasswordUseCase {
	return user.NewChangePasswordUseCase(userRepo, userService, authService, emailService, mapper, logger)
}

// User Use Case Providers

func ProvideCreateUserUseCase(
	userRepo repository.UserRepository,
	roleRepo repository.RoleRepository,
	permissionRepo repository.PermissionRepository,
	userService service.UserService,
	authService service.AuthenticationService,
	emailService service.EmailService,
	mapper *mapper.UserMapper,
	logger logger.Logger,
) *user.CreateUserUseCase {
	return user.NewCreateUserUseCase(userRepo, roleRepo, permissionRepo, userService, authService, emailService, mapper, logger)
}

func ProvideGetUserUseCase(
	userRepo repository.UserRepository,
	userService service.UserService,
	cacheService service.CacheService,
	logger logger.Logger,
	mapper *mapper.UserMapper,
) *user.GetUserUseCase {
	return user.NewGetUserUseCase(userRepo, userService, cacheService, logger, *mapper)
}

func ProvideListUsersUseCase(
	userRepo repository.UserRepository,
	userService service.UserService,
	cacheService service.CacheService,
	mapper *mapper.UserMapper,
	logger logger.Logger,
) *user.ListUsersUseCase {
	return user.NewListUsersUseCase(userRepo, userService, cacheService, mapper, logger)
}

func ProvideUpdateUserUseCase(
	userRepo repository.UserRepository,
	userService service.UserService,
	cacheService service.CacheService,
	mapper *mapper.UserMapper,
	logger logger.Logger,
) *user.UpdateUserUseCase {
	return user.NewUpdateUserUseCase(userRepo, cacheService, logger)
}

func ProvideDeleteUserUseCase(
	userRepo repository.UserRepository,
	userService service.UserService,
	cacheService service.CacheService,
	mapper *mapper.UserMapper,
	logger logger.Logger,
) *user.DeleteUserUseCase {
	return user.NewDeleteUserUseCase(userRepo, userService, cacheService, logger)
}

// Handler Providers

func ProvideAuthHandler(
	loginUseCase *auth.LoginUseCase,
	logoutUseCase *auth.LogoutUseCase,
	registerUseCase *auth.RegisterUseCase,
	refreshTokenUseCase *auth.RefreshTokenUseCase,
	verifyEmailUseCase *auth.VerifyEmailUseCase,
	forgotPasswordUseCase *auth.ForgotPasswordUseCase,
	resetPasswordUseCase *auth.ResetPasswordUseCase,
	changePasswordUseCase *user.ChangePasswordUseCase,
	validator *validator.HTTPValidator,
	logger logger.Logger,
	metrics *metrics.MetricsManager,
) *handler.AuthHandler {
	return handler.NewAuthHandler(
		loginUseCase,
		logoutUseCase,
		registerUseCase,
		refreshTokenUseCase,
		verifyEmailUseCase,
		forgotPasswordUseCase,
		resetPasswordUseCase,
		changePasswordUseCase,
		validator.GetValidator(),
		logger,
		metrics,
	)
}

func ProvideUserHandler(
	createUserUseCase *user.CreateUserUseCase,
	updateUserUseCase *user.UpdateUserUseCase,
	getUserUseCase *user.GetUserUseCase,
	deleteUserUseCase *user.DeleteUserUseCase,
	listUsersUseCase *user.ListUsersUseCase,
	validator *validator.HTTPValidator,
	logger logger.Logger,
	metrics *metrics.MetricsManager,
) *handler.UserHandler {
	return handler.NewUserHandler(
		createUserUseCase,
		updateUserUseCase,
		getUserUseCase,
		deleteUserUseCase,
		listUsersUseCase,
		validator.GetValidator(),
		logger,
		metrics,
	)
}

func ProvideAdminHandler(
	userService service.UserService,
	validator *validator.HTTPValidator,
	logger logger.Logger,
	metrics *metrics.MetricsManager,
) *handler.AdminHandler {
	return handler.NewAdminHandler(userService)
}

func ProvideHealthHandler(
	config *config.Config,
	logger logger.Logger,
	metrics *metrics.MetricsManager,
	dbManager *config.DatabaseManager,
	cacheService service.CacheService,
	emailService service.EmailService,
	eventBus events.EventBus,
) *handler.HealthHandler {
	return handler.NewHealthHandler(
		logger,
		metrics,
		dbManager,
		cacheService,
		emailService,
		eventBus,
		config.App.Version,
	)
}

// Middleware Providers

func ProvideAuthMiddleware(
	jwtService security.JWTServiceInterface,
	logger logger.Logger,
	metrics *metrics.MetricsManager,
) *middleware.AuthMiddleware {
	config := &middleware.AuthMiddlewareConfig{
		JWTService: jwtService,
		Logger:     logger,
		Metrics:    metrics,
	}
	return middleware.NewAuthMiddleware(config)
}

func ProvideRBACMiddleware(config *middleware.RBACConfig) *middleware.RBACMiddleware {
	return middleware.NewRBACMiddleware(config)
}

func ProvideSecurityMiddleware(
	config *middleware.SecurityConfig,
	logger logger.Logger,
) *middleware.SecurityMiddleware {
	return middleware.NewSecurityMiddleware(config, logger)
}

func ProvideCORSMiddleware(
	config *middleware.CORSConfig,
	logger logger.Logger,
	metrics *metrics.MetricsManager,
) *middleware.CORSMiddleware {
	return middleware.NewCORSMiddleware(config, logger, metrics)
}

func ProvideRecoveryMiddleware(config *middleware.RecoveryMiddlewareConfig) *middleware.RecoveryMiddleware {
	return middleware.NewRecoveryMiddleware(config)
}

func ProvideRequestIDMiddleware(
	config *middleware.RequestIDConfig,
	logger logger.Logger,
	metrics *metrics.MetricsManager,
) *middleware.RequestIDMiddleware {
	return middleware.NewRequestIDMiddleware(config, logger, metrics)
}

// Router Provider

func ProvideRouter(
	config *config.Config,
	logger logger.Logger,
	metrics *metrics.MetricsManager,
	authHandler *handler.AuthHandler,
	userHandler *handler.UserHandler,
	adminHandler *handler.AdminHandler,
	healthHandler *handler.HealthHandler,
	authMiddleware *middleware.AuthMiddleware,
	rbacMiddleware *middleware.RBACMiddleware,
	securityMiddleware *middleware.SecurityMiddleware,
	corsMiddleware *middleware.CORSMiddleware,
	recoveryMiddleware *middleware.RecoveryMiddleware,
	requestIDMiddleware *middleware.RequestIDMiddleware,
) (*router.Router, error) {
	if config.App.Environment == "production" {
		gin.SetMode(gin.ReleaseMode)
	} else if config.App.Environment == "test" {
		gin.SetMode(gin.TestMode)
	} else {
		gin.SetMode(gin.DebugMode)
	}

	routerConfig := &router.RouterConfig{
		Config:              config,
		Logger:              logger,
		Metrics:             metrics,
		AuthHandler:         authHandler,
		UserHandler:         userHandler,
		AdminHandler:        adminHandler,
		HealthHandler:       healthHandler,
		AuthMiddleware:      authMiddleware,
		RBACMiddleware:      rbacMiddleware,
		SecurityMiddleware:  securityMiddleware,
		CORSMiddleware:      corsMiddleware,
		RecoveryMiddleware:  recoveryMiddleware,
		RequestIDMiddleware: requestIDMiddleware,
		RequestTimeout:      30 * time.Second,
		MaxRequestSize:      10 << 20,
		TrustedProxies:      []string{},
		EnableProfiling:     config.App.Environment != "production",
	}

	return router.NewRouter(routerConfig)
}

// Container Provider

func ProvideContainer(
	config *config.Config,
	logger logger.Logger,
	metrics *metrics.MetricsManager,
	db *gorm.DB,
	redis *redis.Client,
	userRepo repository.UserRepository,
	roleRepo repository.RoleRepository,
	permissionRepo repository.PermissionRepository,
	auditRepo repository.AuditRepositoryInterface,
	authService service.AuthenticationService,
	userService service.UserService,
	tokenService service.TokenService,
	cacheService service.CacheService,
	emailService service.EmailService,
	jwtService security.JWTServiceInterface,
	loginUseCase *auth.LoginUseCase,
	logoutUseCase *auth.LogoutUseCase,
	registerUseCase *auth.RegisterUseCase,
	refreshTokenUseCase *auth.RefreshTokenUseCase,
	verifyEmailUseCase *auth.VerifyEmailUseCase,
	forgotPasswordUseCase *auth.ForgotPasswordUseCase,
	resetPasswordUseCase *auth.ResetPasswordUseCase,
	changePasswordUseCase *user.ChangePasswordUseCase,
	validator *validator.HTTPValidator,
	authHandler *handler.AuthHandler,
	userHandler *handler.UserHandler,
	adminHandler *handler.AdminHandler,
	healthHandler *handler.HealthHandler,
	authMiddleware *middleware.AuthMiddleware,
	rbacMiddleware *middleware.RBACMiddleware,
	securityMiddleware *middleware.SecurityMiddleware,
	corsMiddleware *middleware.CORSMiddleware,
	recoveryMiddleware *middleware.RecoveryMiddleware,
	requestIDMiddleware *middleware.RequestIDMiddleware,
	router *router.Router,
) *Container {
	return &Container{
		Config:                config,
		Logger:                logger,
		Metrics:               metrics,
		DB:                    db,
		Redis:                 redis,
		UserRepository:        userRepo,
		RoleRepository:        roleRepo,
		PermissionRepository:  permissionRepo,
		AuditRepository:       auditRepo,
		AuthService:           authService,
		UserService:           userService,
		TokenService:          tokenService,
		CacheService:          cacheService,
		EmailService:          emailService,
		JWTService:            jwtService,
		LoginUseCase:          loginUseCase,
		LogoutUseCase:         logoutUseCase,
		RegisterUseCase:       registerUseCase,
		RefreshTokenUseCase:   refreshTokenUseCase,
		VerifyEmailUseCase:    verifyEmailUseCase,
		ForgotPasswordUseCase: forgotPasswordUseCase,
		ResetPasswordUseCase:  resetPasswordUseCase,
		ChangePasswordUseCase: changePasswordUseCase,
		Validator:             validator,
		AuthHandler:           authHandler,
		UserHandler:           userHandler,
		AdminHandler:          adminHandler,
		HealthHandler:         healthHandler,
		AuthMiddleware:        authMiddleware,
		RBACMiddleware:        rbacMiddleware,
		SecurityMiddleware:    securityMiddleware,
		CORSMiddleware:        corsMiddleware,
		RecoveryMiddleware:    recoveryMiddleware,
		RequestIDMiddleware:   requestIDMiddleware,
		Router:                router,
	}
}
