package config

import (
	"fmt"
	"time"
)

// AppConfig holds application configuration
type AppConfig struct {
	// Basic application settings
	Name        string `mapstructure:"name" validate:"required"`
	Version     string `mapstructure:"version" validate:"required"`
	Environment string `mapstructure:"environment" validate:"required,oneof=development staging production testing"`
	Debug       bool   `mapstructure:"debug"`

	// Server configuration
	Server ServerConfig `mapstructure:"server"`

	// API configuration
	API APIConfig `mapstructure:"api"`

	// CORS configuration
	CORS CORSConfig `mapstructure:"cors"`

	// Rate limiting
	RateLimit AppRateLimitConfig `mapstructure:"rate_limit"`

	// Session configuration
	Session AppSessionConfig `mapstructure:"session"`

	// Cookie configuration
	Cookie AppCookieConfig `mapstructure:"cookie"`

	// File upload configuration
	Upload UploadConfig `mapstructure:"upload"`

	// Pagination configuration
	Pagination PaginationConfig `mapstructure:"pagination"`

	// Validation configuration
	Validation AppValidationConfig `mapstructure:"validation"`

	// Localization configuration
	Localization LocalizationConfig `mapstructure:"localization"`

	// Feature flags
	Features FeatureConfig `mapstructure:"features"`

	// Health check configuration
	HealthCheck HealthCheckConfig `mapstructure:"health_check"`

	// Graceful shutdown configuration
	Shutdown ShutdownConfig `mapstructure:"shutdown"`

	// Worker configuration
	Workers AppWorkersConfig `mapstructure:"workers"`

	// Scheduler configuration
	Scheduler SchedulerConfig `mapstructure:"scheduler"`

	// Maintenance configuration
	Maintenance MaintenanceConfig `mapstructure:"maintenance"`

	// Audit configuration
	Audit AuditConfig `mapstructure:"audit"`

	// Notification configuration
	Notification NotificationConfig `mapstructure:"notification"`

	// Integration configuration
	Integrations IntegrationConfig `mapstructure:"integrations"`
}

// ServerConfig holds server configuration
type ServerConfig struct {
	Host         string        `mapstructure:"host"`
	Port         int           `mapstructure:"port" validate:"required,min=1,max=65535"`
	ReadTimeout  time.Duration `mapstructure:"read_timeout"`
	WriteTimeout time.Duration `mapstructure:"write_timeout"`
	IdleTimeout  time.Duration `mapstructure:"idle_timeout"`

	// TLS configuration
	TLS TLSConfig `mapstructure:"tls"`

	// HTTP/2 configuration
	HTTP2Enabled bool `mapstructure:"http2_enabled"`

	// Compression
	Compression CompressionConfig `mapstructure:"compression"`

	// Request limits
	MaxHeaderBytes int `mapstructure:"max_header_bytes"`
	MaxRequestSize int `mapstructure:"max_request_size"`

	// Keep-alive settings
	KeepAlive         bool          `mapstructure:"keep_alive"`
	KeepAlivePeriod   time.Duration `mapstructure:"keep_alive_period"`
	MaxConnections    int           `mapstructure:"max_connections"`
	ConnectionTimeout time.Duration `mapstructure:"connection_timeout"`
}

// TLSConfig holds TLS configuration
type TLSConfig struct {
	Enabled  bool   `mapstructure:"enabled"`
	CertFile string `mapstructure:"cert_file"`
	KeyFile  string `mapstructure:"key_file"`
	CAFile   string `mapstructure:"ca_file"`

	// TLS settings
	MinVersion          string   `mapstructure:"min_version" validate:"oneof=1.0 1.1 1.2 1.3"`
	MaxVersion          string   `mapstructure:"max_version" validate:"oneof=1.0 1.1 1.2 1.3"`
	CipherSuites        []string `mapstructure:"cipher_suites"`
	PreferServerCiphers bool     `mapstructure:"prefer_server_ciphers"`

	// Client certificate authentication
	ClientAuth     string `mapstructure:"client_auth" validate:"oneof=none request require verify_if_given require_and_verify"`
	ClientCAFile   string `mapstructure:"client_ca_file"`
	ClientCertFile string `mapstructure:"client_cert_file"`
	ClientKeyFile  string `mapstructure:"client_key_file"`
}

// CompressionConfig holds compression configuration
type CompressionConfig struct {
	Enabled bool     `mapstructure:"enabled"`
	Level   int      `mapstructure:"level" validate:"min=-1,max=9"`
	Types   []string `mapstructure:"types"`
	MinSize int      `mapstructure:"min_size"`
}

// APIConfig holds API configuration
type APIConfig struct {
	Prefix        string       `mapstructure:"prefix"`
	Version       string       `mapstructure:"version"`
	Documentation APIDocConfig `mapstructure:"documentation"`

	// API versioning
	Versioning APIVersioningConfig `mapstructure:"versioning"`

	// Response configuration
	Response APIResponseConfig `mapstructure:"response"`

	// Request configuration
	Request APIRequestConfig `mapstructure:"request"`
}

// APIDocConfig holds API documentation configuration
type APIDocConfig struct {
	Enabled     bool             `mapstructure:"enabled"`
	Path        string           `mapstructure:"path"`
	Title       string           `mapstructure:"title"`
	Description string           `mapstructure:"description"`
	Version     string           `mapstructure:"version"`
	Contact     APIContactConfig `mapstructure:"contact"`
	License     APILicenseConfig `mapstructure:"license"`
}

// APIContactConfig holds API contact information
type APIContactConfig struct {
	Name  string `mapstructure:"name"`
	Email string `mapstructure:"email" validate:"omitempty,email"`
	URL   string `mapstructure:"url" validate:"omitempty,url"`
}

// APILicenseConfig holds API license information
type APILicenseConfig struct {
	Name string `mapstructure:"name"`
	URL  string `mapstructure:"url" validate:"omitempty,url"`
}

// APIVersioningConfig holds API versioning configuration
type APIVersioningConfig struct {
	Strategy string `mapstructure:"strategy" validate:"oneof=header query path"`
	Header   string `mapstructure:"header"`
	Query    string `mapstructure:"query"`
	Default  string `mapstructure:"default"`
}

// APIResponseConfig holds API response configuration
type APIResponseConfig struct {
	Format          string `mapstructure:"format" validate:"oneof=json xml yaml"`
	PrettyPrint     bool   `mapstructure:"pretty_print"`
	IncludeMetadata bool   `mapstructure:"include_metadata"`
	TimestampFormat string `mapstructure:"timestamp_format"`
}

// APIRequestConfig holds API request configuration
type APIRequestConfig struct {
	MaxBodySize     int64         `mapstructure:"max_body_size"`
	Timeout         time.Duration `mapstructure:"timeout"`
	ValidateHeaders bool          `mapstructure:"validate_headers"`
	RequiredHeaders []string      `mapstructure:"required_headers"`
}

// CORSConfig holds CORS configuration
type CORSConfig struct {
	Enabled            bool     `mapstructure:"enabled"`
	AllowedOrigins     []string `mapstructure:"allowed_origins"`
	AllowedMethods     []string `mapstructure:"allowed_methods"`
	AllowedHeaders     []string `mapstructure:"allowed_headers"`
	ExposedHeaders     []string `mapstructure:"exposed_headers"`
	AllowCredentials   bool     `mapstructure:"allow_credentials"`
	MaxAge             int      `mapstructure:"max_age"`
	OptionsPassthrough bool     `mapstructure:"options_passthrough"`
}

// AppRateLimitConfig holds application rate limiting configuration
type AppRateLimitConfig struct {
	Enabled   bool              `mapstructure:"enabled"`
	Requests  int               `mapstructure:"requests"`
	Window    time.Duration     `mapstructure:"window"`
	BurstSize int               `mapstructure:"burst_size"`
	Storage   string            `mapstructure:"storage" validate:"oneof=redis memory"`
	KeyPrefix string            `mapstructure:"key_prefix"`
	SkipPaths []string          `mapstructure:"skip_paths"`
	Headers   map[string]string `mapstructure:"headers"`
}

// AppSessionConfig holds session configuration
type AppSessionConfig struct {
	Enabled  bool                 `mapstructure:"enabled"`
	Provider string               `mapstructure:"provider" validate:"oneof=memory redis database"`
	Name     string               `mapstructure:"name"`
	Secret   string               `mapstructure:"secret" validate:"required"`
	MaxAge   time.Duration        `mapstructure:"max_age"`
	Secure   bool                 `mapstructure:"secure"`
	HTTPOnly bool                 `mapstructure:"http_only"`
	SameSite string               `mapstructure:"same_site" validate:"oneof=strict lax none"`
	Domain   string               `mapstructure:"domain"`
	Path     string               `mapstructure:"path"`
	Cleanup  SessionCleanupConfig `mapstructure:"cleanup"`
}

// SessionCleanupConfig holds session cleanup configuration
type SessionCleanupConfig struct {
	Enabled  bool          `mapstructure:"enabled"`
	Interval time.Duration `mapstructure:"interval"`
	MaxAge   time.Duration `mapstructure:"max_age"`
}

// AppCookieConfig holds cookie configuration
type AppCookieConfig struct {
	Secure     bool   `mapstructure:"secure"`
	HTTPOnly   bool   `mapstructure:"http_only"`
	SameSite   string `mapstructure:"same_site" validate:"oneof=strict lax none"`
	Domain     string `mapstructure:"domain"`
	Path       string `mapstructure:"path"`
	MaxAge     int    `mapstructure:"max_age"`
	SigningKey string `mapstructure:"signing_key"`
}

// UploadConfig holds file upload configuration
type UploadConfig struct {
	Enabled         bool            `mapstructure:"enabled"`
	MaxFileSize     int64           `mapstructure:"max_file_size"`
	MaxFiles        int             `mapstructure:"max_files"`
	AllowedTypes    []string        `mapstructure:"allowed_types"`
	ForbiddenTypes  []string        `mapstructure:"forbidden_types"`
	StoragePath     string          `mapstructure:"storage_path"`
	TempPath        string          `mapstructure:"temp_path"`
	CleanupInterval time.Duration   `mapstructure:"cleanup_interval"`
	VirusScan       VirusScanConfig `mapstructure:"virus_scan"`
}

// VirusScanConfig holds virus scanning configuration
type VirusScanConfig struct {
	Enabled  bool          `mapstructure:"enabled"`
	Provider string        `mapstructure:"provider" validate:"oneof=clamav"`
	Endpoint string        `mapstructure:"endpoint"`
	Timeout  time.Duration `mapstructure:"timeout"`
}

// PaginationConfig holds pagination configuration
type PaginationConfig struct {
	DefaultLimit int    `mapstructure:"default_limit" validate:"min=1"`
	MaxLimit     int    `mapstructure:"max_limit" validate:"min=1"`
	PageParam    string `mapstructure:"page_param"`
	LimitParam   string `mapstructure:"limit_param"`
	OffsetParam  string `mapstructure:"offset_param"`
}

// AppValidationConfig holds validation configuration
type AppValidationConfig struct {
	Enabled         bool     `mapstructure:"enabled"`
	StrictMode      bool     `mapstructure:"strict_mode"`
	CustomRules     []string `mapstructure:"custom_rules"`
	ErrorFormat     string   `mapstructure:"error_format" validate:"oneof=simple detailed"`
	TranslateErrors bool     `mapstructure:"translate_errors"`
}

// LocalizationConfig holds localization configuration
type LocalizationConfig struct {
	Enabled            bool     `mapstructure:"enabled"`
	DefaultLanguage    string   `mapstructure:"default_language"`
	SupportedLanguages []string `mapstructure:"supported_languages"`
	Path               string   `mapstructure:"path"`
	Format             string   `mapstructure:"format" validate:"oneof=json yaml toml"`
	Fallback           bool     `mapstructure:"fallback"`
	CacheEnabled       bool     `mapstructure:"cache_enabled"`
}

// FeatureConfig holds feature flags configuration
type FeatureConfig struct {
	Enabled      bool              `mapstructure:"enabled"`
	Provider     string            `mapstructure:"provider" validate:"oneof=local redis database"`
	Flags        map[string]bool   `mapstructure:"flags"`
	Rules        map[string]string `mapstructure:"rules"`
	CacheEnabled bool              `mapstructure:"cache_enabled"`
	CacheTTL     time.Duration     `mapstructure:"cache_ttl"`
}

// HealthCheckConfig holds health check configuration
type HealthCheckConfig struct {
	Enabled  bool          `mapstructure:"enabled"`
	Path     string        `mapstructure:"path"`
	Interval time.Duration `mapstructure:"interval"`
	Timeout  time.Duration `mapstructure:"timeout"`
	Checks   []HealthCheck `mapstructure:"checks"`
}

// HealthCheck represents a single health check
type HealthCheck struct {
	Name     string        `mapstructure:"name"`
	Type     string        `mapstructure:"type" validate:"oneof=database redis http tcp"`
	Target   string        `mapstructure:"target"`
	Timeout  time.Duration `mapstructure:"timeout"`
	Interval time.Duration `mapstructure:"interval"`
	Critical bool          `mapstructure:"critical"`
}

// ShutdownConfig holds graceful shutdown configuration
type ShutdownConfig struct {
	Timeout      time.Duration `mapstructure:"timeout"`
	Signals      []string      `mapstructure:"signals"`
	CleanupTasks []string      `mapstructure:"cleanup_tasks"`
	WaitForTasks bool          `mapstructure:"wait_for_tasks"`
	ForceTimeout time.Duration `mapstructure:"force_timeout"`
}

// AppWorkersConfig holds worker configuration
type AppWorkersConfig struct {
	Enabled          bool          `mapstructure:"enabled"`
	Count            int           `mapstructure:"count" validate:"min=1"`
	QueueSize        int           `mapstructure:"queue_size" validate:"min=1"`
	MaxRetries       int           `mapstructure:"max_retries"`
	RetryDelay       time.Duration `mapstructure:"retry_delay"`
	Timeout          time.Duration `mapstructure:"timeout"`
	GracefulShutdown bool          `mapstructure:"graceful_shutdown"`
}

// SchedulerConfig holds scheduler configuration
type SchedulerConfig struct {
	Enabled   bool           `mapstructure:"enabled"`
	Workers   int            `mapstructure:"workers" validate:"min=1"`
	QueueSize int            `mapstructure:"queue_size" validate:"min=1"`
	Jobs      []ScheduledJob `mapstructure:"jobs"`
}

// ScheduledJob represents a scheduled job
type ScheduledJob struct {
	Name    string        `mapstructure:"name"`
	Cron    string        `mapstructure:"cron"`
	Handler string        `mapstructure:"handler"`
	Enabled bool          `mapstructure:"enabled"`
	Timeout time.Duration `mapstructure:"timeout"`
	Retries int           `mapstructure:"retries"`
}

// MaintenanceConfig holds maintenance mode configuration
type MaintenanceConfig struct {
	Enabled     bool     `mapstructure:"enabled"`
	Message     string   `mapstructure:"message"`
	RetryAfter  int      `mapstructure:"retry_after"`
	AllowedIPs  []string `mapstructure:"allowed_ips"`
	BypassToken string   `mapstructure:"bypass_token"`
}

// AuditConfig holds audit configuration
type AuditConfig struct {
	Enabled      bool          `mapstructure:"enabled"`
	Storage      string        `mapstructure:"storage" validate:"oneof=database file"`
	Events       []string      `mapstructure:"events"`
	ExcludePaths []string      `mapstructure:"exclude_paths"`
	Retention    time.Duration `mapstructure:"retention"`
	Compression  bool          `mapstructure:"compression"`
}

// NotificationConfig holds notification configuration
type NotificationConfig struct {
	Enabled   bool              `mapstructure:"enabled"`
	Channels  map[string]bool   `mapstructure:"channels"`
	Templates map[string]string `mapstructure:"templates"`
	Queue     bool              `mapstructure:"queue"`
	Retries   int               `mapstructure:"retries"`
}

// IntegrationConfig holds third-party integration configuration
type IntegrationConfig struct {
	Webhooks  WebhookIntegrationConfig   `mapstructure:"webhooks"`
	Analytics AnalyticsIntegrationConfig `mapstructure:"analytics"`
	Payments  PaymentIntegrationConfig   `mapstructure:"payments"`
	Social    SocialIntegrationConfig    `mapstructure:"social"`
}

// WebhookIntegrationConfig holds webhook integration configuration
type WebhookIntegrationConfig struct {
	Enabled   bool          `mapstructure:"enabled"`
	Endpoints []string      `mapstructure:"endpoints"`
	Secret    string        `mapstructure:"secret"`
	Timeout   time.Duration `mapstructure:"timeout"`
	Retries   int           `mapstructure:"retries"`
	VerifySSL bool          `mapstructure:"verify_ssl"`
}

// AnalyticsIntegrationConfig holds analytics integration configuration
type AnalyticsIntegrationConfig struct {
	Enabled   bool              `mapstructure:"enabled"`
	Providers map[string]string `mapstructure:"providers"`
	Sampling  float64           `mapstructure:"sampling" validate:"min=0,max=1"`
	Anonymize bool              `mapstructure:"anonymize"`
}

// PaymentIntegrationConfig holds payment integration configuration
type PaymentIntegrationConfig struct {
	Enabled   bool              `mapstructure:"enabled"`
	Providers map[string]string `mapstructure:"providers"`
	Webhooks  bool              `mapstructure:"webhooks"`
	Sandbox   bool              `mapstructure:"sandbox"`
}

// SocialIntegrationConfig holds social media integration configuration
type SocialIntegrationConfig struct {
	Enabled   bool              `mapstructure:"enabled"`
	Providers map[string]string `mapstructure:"providers"`
	Callbacks map[string]string `mapstructure:"callbacks"`
}

// AppManager manages application configuration
type AppManager struct {
	config *AppConfig
}

// NewAppManager creates a new application manager
func NewAppManager(config *AppConfig) (*AppManager, error) {
	if err := config.Validate(); err != nil {
		return nil, fmt.Errorf("invalid application configuration: %w", err)
	}

	if err := config.Initialize(); err != nil {
		return nil, fmt.Errorf("failed to initialize application configuration: %w", err)
	}

	return &AppManager{
		config: config,
	}, nil
}

// GetConfig returns the application configuration
func (m *AppManager) GetConfig() *AppConfig {
	return m.config
}

// Validate validates the application configuration
func (c *AppConfig) Validate() error {
	if c.Name == "" {
		return fmt.Errorf("application name is required")
	}

	if c.Version == "" {
		return fmt.Errorf("application version is required")
	}

	if c.Environment == "" {
		return fmt.Errorf("environment is required")
	}

	if c.Server.Port <= 0 || c.Server.Port > 65535 {
		return fmt.Errorf("server port must be between 1 and 65535")
	}

	if c.Session.Enabled && c.Session.Secret == "" {
		return fmt.Errorf("session secret is required when sessions are enabled")
	}

	return nil
}

// Initialize initializes the application configuration with defaults
func (c *AppConfig) Initialize() error {
	// Set server defaults
	if c.Server.Host == "" {
		c.Server.Host = "0.0.0.0"
	}

	if c.Server.Port == 0 {
		c.Server.Port = 8080
	}

	if c.Server.ReadTimeout == 0 {
		c.Server.ReadTimeout = 30 * time.Second
	}

	if c.Server.WriteTimeout == 0 {
		c.Server.WriteTimeout = 30 * time.Second
	}

	if c.Server.IdleTimeout == 0 {
		c.Server.IdleTimeout = 120 * time.Second
	}

	if c.Server.MaxHeaderBytes == 0 {
		c.Server.MaxHeaderBytes = 1 << 20 // 1MB
	}

	if c.Server.MaxRequestSize == 0 {
		c.Server.MaxRequestSize = 32 << 20 // 32MB
	}

	if c.Server.KeepAlivePeriod == 0 {
		c.Server.KeepAlivePeriod = 3 * time.Minute
	}

	if c.Server.MaxConnections == 0 {
		c.Server.MaxConnections = 1000
	}

	if c.Server.ConnectionTimeout == 0 {
		c.Server.ConnectionTimeout = 30 * time.Second
	}

	// Set TLS defaults
	if c.Server.TLS.MinVersion == "" {
		c.Server.TLS.MinVersion = "1.2"
	}

	if c.Server.TLS.MaxVersion == "" {
		c.Server.TLS.MaxVersion = "1.3"
	}

	// Set compression defaults
	if c.Server.Compression.Level == 0 {
		c.Server.Compression.Level = 6
	}

	if len(c.Server.Compression.Types) == 0 {
		c.Server.Compression.Types = []string{"text/html", "text/css", "text/javascript", "application/json", "application/xml"}
	}

	if c.Server.Compression.MinSize == 0 {
		c.Server.Compression.MinSize = 1024
	}

	// Set API defaults
	if c.API.Prefix == "" {
		c.API.Prefix = "/api"
	}

	if c.API.Version == "" {
		c.API.Version = "v1"
	}

	if c.API.Documentation.Path == "" {
		c.API.Documentation.Path = "/docs"
	}

	if c.API.Versioning.Strategy == "" {
		c.API.Versioning.Strategy = "header"
	}

	if c.API.Versioning.Header == "" {
		c.API.Versioning.Header = "X-API-Version"
	}

	if c.API.Response.Format == "" {
		c.API.Response.Format = "json"
	}

	if c.API.Response.TimestampFormat == "" {
		c.API.Response.TimestampFormat = "2006-01-02T15:04:05Z07:00"
	}

	if c.API.Request.MaxBodySize == 0 {
		c.API.Request.MaxBodySize = 32 << 20 // 32MB
	}

	if c.API.Request.Timeout == 0 {
		c.API.Request.Timeout = 30 * time.Second
	}

	// Set CORS defaults
	if len(c.CORS.AllowedMethods) == 0 {
		c.CORS.AllowedMethods = []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"}
	}

	if len(c.CORS.AllowedHeaders) == 0 {
		c.CORS.AllowedHeaders = []string{"Content-Type", "Authorization", "X-Requested-With"}
	}

	if c.CORS.MaxAge == 0 {
		c.CORS.MaxAge = 86400 // 24 hours
	}

	// Set rate limit defaults
	if c.RateLimit.Requests == 0 {
		c.RateLimit.Requests = 100
	}

	if c.RateLimit.Window == 0 {
		c.RateLimit.Window = 1 * time.Minute
	}

	if c.RateLimit.BurstSize == 0 {
		c.RateLimit.BurstSize = 10
	}

	if c.RateLimit.Storage == "" {
		c.RateLimit.Storage = "memory"
	}

	if c.RateLimit.KeyPrefix == "" {
		c.RateLimit.KeyPrefix = "rate_limit"
	}

	// Set session defaults
	if c.Session.Name == "" {
		c.Session.Name = "session_id"
	}

	if c.Session.MaxAge == 0 {
		c.Session.MaxAge = 24 * time.Hour
	}

	if c.Session.Path == "" {
		c.Session.Path = "/"
	}

	if c.Session.SameSite == "" {
		c.Session.SameSite = "lax"
	}

	if c.Session.Cleanup.Interval == 0 {
		c.Session.Cleanup.Interval = 1 * time.Hour
	}

	if c.Session.Cleanup.MaxAge == 0 {
		c.Session.Cleanup.MaxAge = 24 * time.Hour
	}

	// Set cookie defaults
	if c.Cookie.Path == "" {
		c.Cookie.Path = "/"
	}

	if c.Cookie.SameSite == "" {
		c.Cookie.SameSite = "lax"
	}

	if c.Cookie.MaxAge == 0 {
		c.Cookie.MaxAge = 86400 // 24 hours
	}

	// Set upload defaults
	if c.Upload.MaxFileSize == 0 {
		c.Upload.MaxFileSize = 10 << 20 // 10MB
	}

	if c.Upload.MaxFiles == 0 {
		c.Upload.MaxFiles = 5
	}

	if c.Upload.StoragePath == "" {
		c.Upload.StoragePath = "./uploads"
	}

	if c.Upload.TempPath == "" {
		c.Upload.TempPath = "./temp"
	}

	if c.Upload.CleanupInterval == 0 {
		c.Upload.CleanupInterval = 1 * time.Hour
	}

	if c.Upload.VirusScan.Timeout == 0 {
		c.Upload.VirusScan.Timeout = 30 * time.Second
	}

	// Set pagination defaults
	if c.Pagination.DefaultLimit == 0 {
		c.Pagination.DefaultLimit = 20
	}

	if c.Pagination.MaxLimit == 0 {
		c.Pagination.MaxLimit = 100
	}

	if c.Pagination.PageParam == "" {
		c.Pagination.PageParam = "page"
	}

	if c.Pagination.LimitParam == "" {
		c.Pagination.LimitParam = "limit"
	}

	if c.Pagination.OffsetParam == "" {
		c.Pagination.OffsetParam = "offset"
	}

	// Set validation defaults
	if c.Validation.ErrorFormat == "" {
		c.Validation.ErrorFormat = "detailed"
	}

	// Set localization defaults
	if c.Localization.DefaultLanguage == "" {
		c.Localization.DefaultLanguage = "en"
	}

	if len(c.Localization.SupportedLanguages) == 0 {
		c.Localization.SupportedLanguages = []string{"en"}
	}

	if c.Localization.Path == "" {
		c.Localization.Path = "./locales"
	}

	if c.Localization.Format == "" {
		c.Localization.Format = "json"
	}

	// Set feature flags defaults
	if c.Features.Provider == "" {
		c.Features.Provider = "local"
	}

	if c.Features.CacheTTL == 0 {
		c.Features.CacheTTL = 5 * time.Minute
	}

	// Set health check defaults
	if c.HealthCheck.Path == "" {
		c.HealthCheck.Path = "/health"
	}

	if c.HealthCheck.Interval == 0 {
		c.HealthCheck.Interval = 30 * time.Second
	}

	if c.HealthCheck.Timeout == 0 {
		c.HealthCheck.Timeout = 5 * time.Second
	}

	// Set shutdown defaults
	if c.Shutdown.Timeout == 0 {
		c.Shutdown.Timeout = 30 * time.Second
	}

	if len(c.Shutdown.Signals) == 0 {
		c.Shutdown.Signals = []string{"SIGTERM", "SIGINT"}
	}

	if c.Shutdown.ForceTimeout == 0 {
		c.Shutdown.ForceTimeout = 5 * time.Second
	}

	// Set worker defaults
	if c.Workers.Count == 0 {
		c.Workers.Count = 5
	}

	if c.Workers.QueueSize == 0 {
		c.Workers.QueueSize = 100
	}

	if c.Workers.MaxRetries == 0 {
		c.Workers.MaxRetries = 3
	}

	if c.Workers.RetryDelay == 0 {
		c.Workers.RetryDelay = 5 * time.Second
	}

	if c.Workers.Timeout == 0 {
		c.Workers.Timeout = 30 * time.Second
	}

	// Set scheduler defaults
	if c.Scheduler.Workers == 0 {
		c.Scheduler.Workers = 2
	}

	if c.Scheduler.QueueSize == 0 {
		c.Scheduler.QueueSize = 50
	}

	// Set maintenance defaults
	if c.Maintenance.Message == "" {
		c.Maintenance.Message = "System is under maintenance. Please try again later."
	}

	if c.Maintenance.RetryAfter == 0 {
		c.Maintenance.RetryAfter = 3600 // 1 hour
	}

	// Set audit defaults
	if c.Audit.Storage == "" {
		c.Audit.Storage = "database"
	}

	if c.Audit.Retention == 0 {
		c.Audit.Retention = 90 * 24 * time.Hour // 90 days
	}

	// Set notification defaults
	if c.Notification.Retries == 0 {
		c.Notification.Retries = 3
	}

	// Set integration defaults
	if c.Integrations.Webhooks.Timeout == 0 {
		c.Integrations.Webhooks.Timeout = 30 * time.Second
	}

	if c.Integrations.Webhooks.Retries == 0 {
		c.Integrations.Webhooks.Retries = 3
	}

	if c.Integrations.Analytics.Sampling == 0 {
		c.Integrations.Analytics.Sampling = 1.0
	}

	return nil
}

// GetServerAddress returns the server address
func (c *AppConfig) GetServerAddress() string {
	return fmt.Sprintf("%s:%d", c.Server.Host, c.Server.Port)
}

// IsProduction returns true if the environment is production
func (c *AppConfig) IsProduction() bool {
	return c.Environment == "production"
}

// IsDevelopment returns true if the environment is development
func (c *AppConfig) IsDevelopment() bool {
	return c.Environment == "development"
}

// IsStaging returns true if the environment is staging
func (c *AppConfig) IsStaging() bool {
	return c.Environment == "staging"
}

// IsTesting returns true if the environment is testing
func (c *AppConfig) IsTesting() bool {
	return c.Environment == "testing"
}

// IsDebugEnabled returns true if debug mode is enabled
func (c *AppConfig) IsDebugEnabled() bool {
	return c.Debug
}

// IsFeatureEnabled returns true if the specified feature is enabled
func (c *AppConfig) IsFeatureEnabled(feature string) bool {
	if !c.Features.Enabled {
		return false
	}
	return c.Features.Flags[feature]
}

// GetAPIPrefix returns the API prefix with version
func (c *AppConfig) GetAPIPrefix() string {
	return fmt.Sprintf("%s/%s", c.API.Prefix, c.API.Version)
}

// IsMaintenanceMode returns true if maintenance mode is enabled
func (c *AppConfig) IsMaintenanceMode() bool {
	return c.Maintenance.Enabled
}

// IsUploadEnabled returns true if file upload is enabled
func (c *AppConfig) IsUploadEnabled() bool {
	return c.Upload.Enabled
}

// IsSessionEnabled returns true if sessions are enabled
func (c *AppConfig) IsSessionEnabled() bool {
	return c.Session.Enabled
}

// IsCORSEnabled returns true if CORS is enabled
func (c *AppConfig) IsCORSEnabled() bool {
	return c.CORS.Enabled
}

// IsRateLimitEnabled returns true if rate limiting is enabled
func (c *AppConfig) IsRateLimitEnabled() bool {
	return c.RateLimit.Enabled
}

// IsHealthCheckEnabled returns true if health checks are enabled
func (c *AppConfig) IsHealthCheckEnabled() bool {
	return c.HealthCheck.Enabled
}

// IsWorkersEnabled returns true if workers are enabled
func (c *AppConfig) IsWorkersEnabled() bool {
	return c.Workers.Enabled
}

// IsSchedulerEnabled returns true if scheduler is enabled
func (c *AppConfig) IsSchedulerEnabled() bool {
	return c.Scheduler.Enabled
}

// IsAuditEnabled returns true if audit logging is enabled
func (c *AppConfig) IsAuditEnabled() bool {
	return c.Audit.Enabled
}

// IsNotificationEnabled returns true if notifications are enabled
func (c *AppConfig) IsNotificationEnabled() bool {
	return c.Notification.Enabled
}
