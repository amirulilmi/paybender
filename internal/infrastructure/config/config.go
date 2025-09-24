// Package config provides comprehensive configuration management for the Payment Gateway Aggregator Platform
// This package implements a production-grade configuration system with environment-specific settings,
// validation, hot-reloading, and secure secret management using Viper and structured Go types.
package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/fsnotify/fsnotify"
	"github.com/spf13/viper"
	"go.uber.org/zap"
)

// Config represents the complete application configuration structure
// This is the root configuration object that contains all subsystem configurations
type Config struct {
	// Core application configuration
	App      *AppConfig      `mapstructure:"app" json:"app" yaml:"app"`
	Server   *ServerConfig   `mapstructure:"server" json:"server" yaml:"server"`
	Database *DatabaseConfig `mapstructure:"database" json:"database" yaml:"database"`
	Redis    *RedisConfig    `mapstructure:"redis" json:"redis" yaml:"redis"`

	// Security and authentication
	JWT      *JWTConfig      `mapstructure:"jwt" json:"jwt" yaml:"jwt"`
	Security *SecurityConfig `mapstructure:"security" json:"security" yaml:"security"`

	// Communication and notifications
	Email *EmailConfig `mapstructure:"email" json:"email" yaml:"email"`

	// Infrastructure services
	Logging    *LoggingConfig    `mapstructure:"logging" json:"logging" yaml:"logging"`
	Monitoring *MonitoringConfig `mapstructure:"monitoring" json:"monitoring" yaml:"monitoring"`
	Cache      *CacheConfig      `mapstructure:"cache" json:"cache" yaml:"cache"`
	Queue      *QueueConfig      `mapstructure:"queue" json:"queue" yaml:"queue"`
	Storage    *StorageConfig    `mapstructure:"storage" json:"storage" yaml:"storage"`

	// External integrations
	ExternalServices *ExternalServicesConfig `mapstructure:"external_services" json:"external_services" yaml:"external_services"`

	// Feature management
	FeatureFlags *FeatureFlagsConfig `mapstructure:"feature_flags" json:"feature_flags" yaml:"feature_flags"`

	// Testing configuration (only loaded in test environment)
	Test *TestConfig `mapstructure:"test" json:"test,omitempty" yaml:"test,omitempty"`

	// Test database configuration (only loaded in test environment)
	TestDatabase *TestDatabaseConfig `mapstructure:"test_database" json:"test_database,omitempty" yaml:"test_database,omitempty"`
}

// SecurityConfig defines security-related configuration
type SecurityConfig struct {
	Encryption *EncryptionConfig   `mapstructure:"encryption" json:"encryption" yaml:"encryption"`
	Password   *PasswordConfig     `mapstructure:"password" json:"password" yaml:"password"`
	Session    *SessionConfig      `mapstructure:"session" json:"session" yaml:"session"`
	CSRF       *CSRFConfig         `mapstructure:"csrf" json:"csrf" yaml:"csrf"`
	Headers    *HeadersConfig      `mapstructure:"headers" json:"headers" yaml:"headers"`
	API        *APISecurityConfig  `mapstructure:"api" json:"api" yaml:"api"`
	Test       *SecurityTestConfig `mapstructure:"test" json:"test,omitempty" yaml:"test,omitempty"`
}

// EncryptionConfig defines encryption settings
type EncryptionConfig struct {
	Key         string             `mapstructure:"key" json:"key" yaml:"key"`
	Algorithm   string             `mapstructure:"algorithm" json:"algorithm" yaml:"algorithm"`
	KeyRotation *KeyRotationConfig `mapstructure:"key_rotation" json:"key_rotation" yaml:"key_rotation"`
}

// KeyRotationConfig defines key rotation settings
type KeyRotationConfig struct {
	Enabled  bool          `mapstructure:"enabled" json:"enabled" yaml:"enabled"`
	Interval time.Duration `mapstructure:"interval" json:"interval" yaml:"interval"`
}

// PasswordConfig defines password hashing settings
type PasswordConfig struct {
	BcryptCost int    `mapstructure:"bcrypt_cost" json:"bcrypt_cost" yaml:"bcrypt_cost"`
	Pepper     string `mapstructure:"pepper" json:"pepper" yaml:"pepper"`
}

// SessionConfig defines session management settings
type SessionConfig struct {
	Name     string `mapstructure:"name" json:"name" yaml:"name"`
	Secret   string `mapstructure:"secret" json:"secret" yaml:"secret"`
	MaxAge   int    `mapstructure:"max_age" json:"max_age" yaml:"max_age"`
	Secure   bool   `mapstructure:"secure" json:"secure" yaml:"secure"`
	HTTPOnly bool   `mapstructure:"http_only" json:"http_only" yaml:"http_only"`
	SameSite string `mapstructure:"same_site" json:"same_site" yaml:"same_site"`
	Domain   string `mapstructure:"domain" json:"domain" yaml:"domain"`
}

// CSRFConfig defines CSRF protection settings
type CSRFConfig struct {
	Enabled bool `mapstructure:"enabled" json:"enabled" yaml:"enabled"`
}

// HeadersConfig defines security headers settings
type HeadersConfig struct {
	Enabled bool `mapstructure:"enabled" json:"enabled" yaml:"enabled"`
}

// APISecurityConfig defines API security settings
type APISecurityConfig struct {
	RateLimitPerIP   int      `mapstructure:"rate_limit_per_ip" json:"rate_limit_per_ip" yaml:"rate_limit_per_ip"`
	RateLimitPerUser int      `mapstructure:"rate_limit_per_user" json:"rate_limit_per_user" yaml:"rate_limit_per_user"`
	RequireAPIKey    bool     `mapstructure:"require_api_key" json:"require_api_key" yaml:"require_api_key"`
	AllowedIPs       []string `mapstructure:"allowed_ips" json:"allowed_ips" yaml:"allowed_ips"`
}

// LoggingConfig defines logging configuration
type LoggingConfig struct {
	Level    string             `mapstructure:"level" json:"level" yaml:"level"`
	Format   string             `mapstructure:"format" json:"format" yaml:"format"`
	Output   string             `mapstructure:"output" json:"output" yaml:"output"`
	File     *FileLoggingConfig `mapstructure:"file" json:"file" yaml:"file"`
	Fields   map[string]string  `mapstructure:"fields" json:"fields" yaml:"fields"`
	Sampling *SamplingConfig    `mapstructure:"sampling" json:"sampling" yaml:"sampling"`
	Test     *TestLoggingConfig `mapstructure:"test" json:"test,omitempty" yaml:"test,omitempty"`
}

// FileLoggingConfig defines file logging settings
type FileLoggingConfig struct {
	Enabled    bool   `mapstructure:"enabled" json:"enabled" yaml:"enabled"`
	Path       string `mapstructure:"path" json:"path" yaml:"path"`
	MaxSize    int    `mapstructure:"max_size" json:"max_size" yaml:"max_size"`
	MaxBackups int    `mapstructure:"max_backups" json:"max_backups" yaml:"max_backups"`
	MaxAge     int    `mapstructure:"max_age" json:"max_age" yaml:"max_age"`
	Compress   bool   `mapstructure:"compress" json:"compress" yaml:"compress"`
}

// SamplingConfig defines log sampling settings
type SamplingConfig struct {
	Enabled bool `mapstructure:"enabled" json:"enabled" yaml:"enabled"`
	Rate    int  `mapstructure:"rate" json:"rate" yaml:"rate"`
}

// TestLoggingConfig defines test-specific logging settings
type TestLoggingConfig struct {
	CaptureLogs        bool `mapstructure:"capture_logs" json:"capture_logs" yaml:"capture_logs"`
	LogAssertions      bool `mapstructure:"log_assertions" json:"log_assertions" yaml:"log_assertions"`
	VerboseErrors      bool `mapstructure:"verbose_errors" json:"verbose_errors" yaml:"verbose_errors"`
	IncludeStackTraces bool `mapstructure:"include_stack_traces" json:"include_stack_traces" yaml:"include_stack_traces"`
}

// MonitoringConfig defines monitoring and observability configuration
type MonitoringConfig struct {
	Metrics   *MetricsConfig        `mapstructure:"metrics" json:"metrics" yaml:"metrics"`
	Health    *HealthConfig         `mapstructure:"health" json:"health" yaml:"health"`
	Profiling *ProfilingConfig      `mapstructure:"profiling" json:"profiling" yaml:"profiling"`
	Tracing   *TracingConfig        `mapstructure:"tracing" json:"tracing" yaml:"tracing"`
	APM       *APMConfig            `mapstructure:"apm" json:"apm" yaml:"apm"`
	Test      *TestMonitoringConfig `mapstructure:"test" json:"test,omitempty" yaml:"test,omitempty"`
}

// MetricsConfig defines metrics collection settings
type MetricsConfig struct {
	Enabled    bool              `mapstructure:"enabled" json:"enabled" yaml:"enabled"`
	Path       string            `mapstructure:"path" json:"path" yaml:"path"`
	Namespace  string            `mapstructure:"namespace" json:"namespace" yaml:"namespace"`
	Subsystem  string            `mapstructure:"subsystem" json:"subsystem" yaml:"subsystem"`
	Prometheus *PrometheusConfig `mapstructure:"prometheus" json:"prometheus" yaml:"prometheus"`
}

// PrometheusConfig defines Prometheus-specific settings
type PrometheusConfig struct {
	Enabled     bool   `mapstructure:"enabled" json:"enabled" yaml:"enabled"`
	Endpoint    string `mapstructure:"endpoint" json:"endpoint" yaml:"endpoint"`
	PushGateway string `mapstructure:"push_gateway" json:"push_gateway" yaml:"push_gateway"`
}

// HealthConfig defines health check settings
type HealthConfig struct {
	Enabled  bool     `mapstructure:"enabled" json:"enabled" yaml:"enabled"`
	Path     string   `mapstructure:"path" json:"path" yaml:"path"`
	Detailed bool     `mapstructure:"detailed" json:"detailed" yaml:"detailed"`
	Checks   []string `mapstructure:"checks" json:"checks" yaml:"checks"`
}

// ProfilingConfig defines profiling settings
type ProfilingConfig struct {
	Enabled bool   `mapstructure:"enabled" json:"enabled" yaml:"enabled"`
	Path    string `mapstructure:"path" json:"path" yaml:"path"`
}

// TracingConfig defines distributed tracing settings
type TracingConfig struct {
	Enabled bool          `mapstructure:"enabled" json:"enabled" yaml:"enabled"`
	Jaeger  *JaegerConfig `mapstructure:"jaeger" json:"jaeger" yaml:"jaeger"`
}

// JaegerConfig defines Jaeger tracing settings
type JaegerConfig struct {
	Endpoint     string  `mapstructure:"endpoint" json:"endpoint" yaml:"endpoint"`
	ServiceName  string  `mapstructure:"service_name" json:"service_name" yaml:"service_name"`
	SamplerType  string  `mapstructure:"sampler_type" json:"sampler_type" yaml:"sampler_type"`
	SamplerParam float64 `mapstructure:"sampler_param" json:"sampler_param" yaml:"sampler_param"`
}

// APMConfig defines Application Performance Monitoring settings
type APMConfig struct {
	Enabled bool `mapstructure:"enabled" json:"enabled" yaml:"enabled"`
}

// TestMonitoringConfig defines test-specific monitoring settings
type TestMonitoringConfig struct {
	CollectMetrics        bool `mapstructure:"collect_metrics" json:"collect_metrics" yaml:"collect_metrics"`
	PerformanceBenchmarks bool `mapstructure:"performance_benchmarks" json:"performance_benchmarks" yaml:"performance_benchmarks"`
	MemoryProfiling       bool `mapstructure:"memory_profiling" json:"memory_profiling" yaml:"memory_profiling"`
	CPUProfiling          bool `mapstructure:"cpu_profiling" json:"cpu_profiling" yaml:"cpu_profiling"`
}

// CacheConfig defines caching configuration
type CacheConfig struct {
	DefaultTTL      time.Duration       `mapstructure:"default_ttl" json:"default_ttl" yaml:"default_ttl"`
	CleanupInterval time.Duration       `mapstructure:"cleanup_interval" json:"cleanup_interval" yaml:"cleanup_interval"`
	Layers          *CacheLayersConfig  `mapstructure:"layers" json:"layers" yaml:"layers"`
	Warming         *CacheWarmingConfig `mapstructure:"warming" json:"warming" yaml:"warming"`
	Test            *TestCacheConfig    `mapstructure:"test" json:"test,omitempty" yaml:"test,omitempty"`
}

// CacheLayersConfig defines cache layer settings
type CacheLayersConfig struct {
	L1Memory *MemoryCacheConfig `mapstructure:"l1_memory" json:"l1_memory" yaml:"l1_memory"`
	L2Redis  *RedisCacheConfig  `mapstructure:"l2_redis" json:"l2_redis" yaml:"l2_redis"`
	L3CDN    *CDNCacheConfig    `mapstructure:"l3_cdn" json:"l3_cdn" yaml:"l3_cdn"`
}

// MemoryCacheConfig defines in-memory cache settings
type MemoryCacheConfig struct {
	Enabled        bool          `mapstructure:"enabled" json:"enabled" yaml:"enabled"`
	MaxSize        string        `mapstructure:"max_size" json:"max_size" yaml:"max_size"`
	TTL            time.Duration `mapstructure:"ttl" json:"ttl" yaml:"ttl"`
	EvictionPolicy string        `mapstructure:"eviction_policy" json:"eviction_policy" yaml:"eviction_policy"`
}

// RedisCacheConfig defines Redis cache settings
type RedisCacheConfig struct {
	Enabled     bool          `mapstructure:"enabled" json:"enabled" yaml:"enabled"`
	TTL         time.Duration `mapstructure:"ttl" json:"ttl" yaml:"ttl"`
	KeyPrefix   string        `mapstructure:"key_prefix" json:"key_prefix" yaml:"key_prefix"`
	Compression bool          `mapstructure:"compression" json:"compression" yaml:"compression"`
}

// CDNCacheConfig defines CDN cache settings
type CDNCacheConfig struct {
	Enabled bool `mapstructure:"enabled" json:"enabled" yaml:"enabled"`
}

// CacheWarmingConfig defines cache warming settings
type CacheWarmingConfig struct {
	Enabled bool `mapstructure:"enabled" json:"enabled" yaml:"enabled"`
}

// TestCacheConfig defines test-specific cache settings
type TestCacheConfig struct {
	ClearCacheBeforeTest bool `mapstructure:"clear_cache_before_test" json:"clear_cache_before_test" yaml:"clear_cache_before_test"`
	ClearCacheAfterTest  bool `mapstructure:"clear_cache_after_test" json:"clear_cache_after_test" yaml:"clear_cache_after_test"`
	CacheAssertions      bool `mapstructure:"cache_assertions" json:"cache_assertions" yaml:"cache_assertions"`
	TrackCacheHits       bool `mapstructure:"track_cache_hits" json:"track_cache_hits" yaml:"track_cache_hits"`
}

// QueueConfig defines message queue configuration
type QueueConfig struct {
	Provider   string                 `mapstructure:"provider" json:"provider" yaml:"provider"`
	Redis      *RedisQueueConfig      `mapstructure:"redis" json:"redis" yaml:"redis"`
	Workers    *WorkersConfig         `mapstructure:"workers" json:"workers" yaml:"workers"`
	DeadLetter *DeadLetterConfig      `mapstructure:"dead_letter" json:"dead_letter" yaml:"dead_letter"`
	Monitoring *QueueMonitoringConfig `mapstructure:"monitoring" json:"monitoring" yaml:"monitoring"`
	Test       *TestQueueConfig       `mapstructure:"test" json:"test,omitempty" yaml:"test,omitempty"`
}

// RedisQueueConfig defines Redis queue settings
type RedisQueueConfig struct {
	KeyPrefix      string   `mapstructure:"key_prefix" json:"key_prefix" yaml:"key_prefix"`
	DefaultQueue   string   `mapstructure:"default_queue" json:"default_queue" yaml:"default_queue"`
	PriorityQueues []string `mapstructure:"priority_queues" json:"priority_queues" yaml:"priority_queues"`
}

// WorkersConfig defines worker settings
type WorkersConfig struct {
	Count         int           `mapstructure:"count" json:"count" yaml:"count"`
	Timeout       time.Duration `mapstructure:"timeout" json:"timeout" yaml:"timeout"`
	RetryAttempts int           `mapstructure:"retry_attempts" json:"retry_attempts" yaml:"retry_attempts"`
	RetryDelay    time.Duration `mapstructure:"retry_delay" json:"retry_delay" yaml:"retry_delay"`
	MaxRetryDelay time.Duration `mapstructure:"max_retry_delay" json:"max_retry_delay" yaml:"max_retry_delay"`
}

// DeadLetterConfig defines dead letter queue settings
type DeadLetterConfig struct {
	Enabled    bool          `mapstructure:"enabled" json:"enabled" yaml:"enabled"`
	Queue      string        `mapstructure:"queue" json:"queue" yaml:"queue"`
	MaxRetries int           `mapstructure:"max_retries" json:"max_retries" yaml:"max_retries"`
	Retention  time.Duration `mapstructure:"retention" json:"retention" yaml:"retention"`
}

// QueueMonitoringConfig defines queue monitoring settings
type QueueMonitoringConfig struct {
	Enabled bool `mapstructure:"enabled" json:"enabled" yaml:"enabled"`
}

// TestQueueConfig defines test-specific queue settings
type TestQueueConfig struct {
	SynchronousProcessing bool `mapstructure:"synchronous_processing" json:"synchronous_processing" yaml:"synchronous_processing"`
	CaptureJobs           bool `mapstructure:"capture_jobs" json:"capture_jobs" yaml:"capture_jobs"`
	JobAssertions         bool `mapstructure:"job_assertions" json:"job_assertions" yaml:"job_assertions"`
	ClearQueuesBeforeTest bool `mapstructure:"clear_queues_before_test" json:"clear_queues_before_test" yaml:"clear_queues_before_test"`
}

// StorageConfig defines file storage configuration
type StorageConfig struct {
	Provider          string               `mapstructure:"provider" json:"provider" yaml:"provider"`
	Local             *LocalStorageConfig  `mapstructure:"local" json:"local" yaml:"local"`
	S3                *S3StorageConfig     `mapstructure:"s3" json:"s3" yaml:"s3"`
	CDN               *CDNConfig           `mapstructure:"cdn" json:"cdn" yaml:"cdn"`
	MaxFileSize       string               `mapstructure:"max_file_size" json:"max_file_size" yaml:"max_file_size"`
	AllowedExtensions []string             `mapstructure:"allowed_extensions" json:"allowed_extensions" yaml:"allowed_extensions"`
	VirusScanning     *VirusScanningConfig `mapstructure:"virus_scanning" json:"virus_scanning" yaml:"virus_scanning"`
	Test              *TestStorageConfig   `mapstructure:"test" json:"test,omitempty" yaml:"test,omitempty"`
}

// LocalStorageConfig defines local storage settings
type LocalStorageConfig struct {
	BasePath   string `mapstructure:"base_path" json:"base_path" yaml:"base_path"`
	CreateDirs bool   `mapstructure:"create_dirs" json:"create_dirs" yaml:"create_dirs"`
}

// S3StorageConfig defines S3 storage settings
type S3StorageConfig struct {
	Bucket         string              `mapstructure:"bucket" json:"bucket" yaml:"bucket"`
	Region         string              `mapstructure:"region" json:"region" yaml:"region"`
	AccessKey      string              `mapstructure:"access_key" json:"access_key" yaml:"access_key"`
	SecretKey      string              `mapstructure:"secret_key" json:"secret_key" yaml:"secret_key"`
	Endpoint       string              `mapstructure:"endpoint" json:"endpoint" yaml:"endpoint"`
	ForcePathStyle bool                `mapstructure:"force_path_style" json:"force_path_style" yaml:"force_path_style"`
	Encryption     *S3EncryptionConfig `mapstructure:"encryption" json:"encryption" yaml:"encryption"`
	Lifecycle      *S3LifecycleConfig  `mapstructure:"lifecycle" json:"lifecycle" yaml:"lifecycle"`
}

// S3EncryptionConfig defines S3 encryption settings
type S3EncryptionConfig struct {
	Enabled bool `mapstructure:"enabled" json:"enabled" yaml:"enabled"`
}

// S3LifecycleConfig defines S3 lifecycle settings
type S3LifecycleConfig struct {
	Enabled bool `mapstructure:"enabled" json:"enabled" yaml:"enabled"`
}

// CDNConfig defines CDN settings
type CDNConfig struct {
	Enabled bool `mapstructure:"enabled" json:"enabled" yaml:"enabled"`
}

// VirusScanningConfig defines virus scanning settings
type VirusScanningConfig struct {
	Enabled bool `mapstructure:"enabled" json:"enabled" yaml:"enabled"`
}

// TestStorageConfig defines test-specific storage settings
type TestStorageConfig struct {
	CleanupFilesAfterTest bool `mapstructure:"cleanup_files_after_test" json:"cleanup_files_after_test" yaml:"cleanup_files_after_test"`
	TrackFileOperations   bool `mapstructure:"track_file_operations" json:"track_file_operations" yaml:"track_file_operations"`
	FileAssertions        bool `mapstructure:"file_assertions" json:"file_assertions" yaml:"file_assertions"`
}

// ExternalServicesConfig defines external service integrations
type ExternalServicesConfig struct {
	PaymentProviders *PaymentProvidersConfig `mapstructure:"payment_providers" json:"payment_providers" yaml:"payment_providers"`
	Notifications    *NotificationsConfig    `mapstructure:"notifications" json:"notifications" yaml:"notifications"`
	APIs             *ExternalAPIsConfig     `mapstructure:"apis" json:"apis" yaml:"apis"`
	MockServers      *MockServersConfig      `mapstructure:"mock_servers" json:"mock_servers,omitempty" yaml:"mock_servers,omitempty"`
}

// PaymentProvidersConfig defines payment provider settings
type PaymentProvidersConfig struct {
	Stripe *StripeConfig `mapstructure:"stripe" json:"stripe" yaml:"stripe"`
	PayPal *PayPalConfig `mapstructure:"paypal" json:"paypal" yaml:"paypal"`
	Square *SquareConfig `mapstructure:"square" json:"square" yaml:"square"`
}

// StripeConfig defines Stripe payment provider settings
type StripeConfig struct {
	Enabled        bool                  `mapstructure:"enabled" json:"enabled" yaml:"enabled"`
	BaseURL        string                `mapstructure:"base_url" json:"base_url" yaml:"base_url"`
	APIKey         string                `mapstructure:"api_key" json:"api_key" yaml:"api_key"`
	WebhookSecret  string                `mapstructure:"webhook_secret" json:"webhook_secret" yaml:"webhook_secret"`
	Timeout        time.Duration         `mapstructure:"timeout" json:"timeout" yaml:"timeout"`
	RetryAttempts  int                   `mapstructure:"retry_attempts" json:"retry_attempts" yaml:"retry_attempts"`
	CircuitBreaker *CircuitBreakerConfig `mapstructure:"circuit_breaker" json:"circuit_breaker" yaml:"circuit_breaker"`
}

// PayPalConfig defines PayPal payment provider settings
type PayPalConfig struct {
	Enabled        bool                  `mapstructure:"enabled" json:"enabled" yaml:"enabled"`
	BaseURL        string                `mapstructure:"base_url" json:"base_url" yaml:"base_url"`
	ClientID       string                `mapstructure:"client_id" json:"client_id" yaml:"client_id"`
	ClientSecret   string                `mapstructure:"client_secret" json:"client_secret" yaml:"client_secret"`
	Timeout        time.Duration         `mapstructure:"timeout" json:"timeout" yaml:"timeout"`
	RetryAttempts  int                   `mapstructure:"retry_attempts" json:"retry_attempts" yaml:"retry_attempts"`
	CircuitBreaker *CircuitBreakerConfig `mapstructure:"circuit_breaker" json:"circuit_breaker" yaml:"circuit_breaker"`
}

// SquareConfig defines Square payment provider settings
type SquareConfig struct {
	Enabled        bool                  `mapstructure:"enabled" json:"enabled" yaml:"enabled"`
	BaseURL        string                `mapstructure:"base_url" json:"base_url" yaml:"base_url"`
	AccessToken    string                `mapstructure:"access_token" json:"access_token" yaml:"access_token"`
	ApplicationID  string                `mapstructure:"application_id" json:"application_id" yaml:"application_id"`
	Timeout        time.Duration         `mapstructure:"timeout" json:"timeout" yaml:"timeout"`
	CircuitBreaker *CircuitBreakerConfig `mapstructure:"circuit_breaker" json:"circuit_breaker" yaml:"circuit_breaker"`
}

// CircuitBreakerConfig defines circuit breaker settings
type CircuitBreakerConfig struct {
	Enabled bool `mapstructure:"enabled" json:"enabled" yaml:"enabled"`
}

// NotificationsConfig defines notification service settings
type NotificationsConfig struct {
	Slack     *SlackConfig             `mapstructure:"slack" json:"slack" yaml:"slack"`
	PagerDuty *PagerDutyConfig         `mapstructure:"pagerduty" json:"pagerduty" yaml:"pagerduty"`
	Email     *EmailNotificationConfig `mapstructure:"email" json:"email" yaml:"email"`
}

// SlackConfig defines Slack notification settings
type SlackConfig struct {
	Enabled bool `mapstructure:"enabled" json:"enabled" yaml:"enabled"`
}

// PagerDutyConfig defines PagerDuty notification settings
type PagerDutyConfig struct {
	Enabled bool `mapstructure:"enabled" json:"enabled" yaml:"enabled"`
}

// EmailNotificationConfig defines email notification settings
type EmailNotificationConfig struct {
	Enabled         bool     `mapstructure:"enabled" json:"enabled" yaml:"enabled"`
	AlertRecipients []string `mapstructure:"alert_recipients" json:"alert_recipients" yaml:"alert_recipients"`
}

// ExternalAPIsConfig defines external API settings
type ExternalAPIsConfig struct {
	FraudDetection  *FraudDetectionConfig  `mapstructure:"fraud_detection" json:"fraud_detection" yaml:"fraud_detection"`
	KYCVerification *KYCVerificationConfig `mapstructure:"kyc_verification" json:"kyc_verification" yaml:"kyc_verification"`
}

// FraudDetectionConfig defines fraud detection API settings
type FraudDetectionConfig struct {
	Enabled        bool                  `mapstructure:"enabled" json:"enabled" yaml:"enabled"`
	Provider       string                `mapstructure:"provider" json:"provider" yaml:"provider"`
	BaseURL        string                `mapstructure:"base_url" json:"base_url" yaml:"base_url"`
	APIKey         string                `mapstructure:"api_key" json:"api_key" yaml:"api_key"`
	Timeout        time.Duration         `mapstructure:"timeout" json:"timeout" yaml:"timeout"`
	CircuitBreaker *CircuitBreakerConfig `mapstructure:"circuit_breaker" json:"circuit_breaker" yaml:"circuit_breaker"`
}

// KYCVerificationConfig defines KYC verification API settings
type KYCVerificationConfig struct {
	Enabled  bool          `mapstructure:"enabled" json:"enabled" yaml:"enabled"`
	Provider string        `mapstructure:"provider" json:"provider" yaml:"provider"`
	BaseURL  string        `mapstructure:"base_url" json:"base_url" yaml:"base_url"`
	APIKey   string        `mapstructure:"api_key" json:"api_key" yaml:"api_key"`
	Timeout  time.Duration `mapstructure:"timeout" json:"timeout" yaml:"timeout"`
}

// MockServersConfig defines mock server settings for testing
type MockServersConfig struct {
	Enabled           bool          `mapstructure:"enabled" json:"enabled" yaml:"enabled"`
	BasePort          int           `mapstructure:"base_port" json:"base_port" yaml:"base_port"`
	ResponseDelay     time.Duration `mapstructure:"response_delay" json:"response_delay" yaml:"response_delay"`
	FailureRate       float64       `mapstructure:"failure_rate" json:"failure_rate" yaml:"failure_rate"`
	RecordRequests    bool          `mapstructure:"record_requests" json:"record_requests" yaml:"record_requests"`
	PlaybackResponses bool          `mapstructure:"playback_responses" json:"playback_responses" yaml:"playback_responses"`
}

// FeatureFlagsConfig defines feature flag settings
type FeatureFlagsConfig struct {
	Payments *PaymentFeaturesConfig  `mapstructure:"payments" json:"payments" yaml:"payments"`
	Security *SecurityFeaturesConfig `mapstructure:"security" json:"security" yaml:"security"`
	Business *BusinessFeaturesConfig `mapstructure:"business" json:"business" yaml:"business"`
	UI       *UIFeaturesConfig       `mapstructure:"ui" json:"ui" yaml:"ui"`
	Testing  *TestingFeaturesConfig  `mapstructure:"testing" json:"testing,omitempty" yaml:"testing,omitempty"`
}

// PaymentFeaturesConfig defines payment-related feature flags
type PaymentFeaturesConfig struct {
	EnableCrypto         bool `mapstructure:"enable_crypto" json:"enable_crypto" yaml:"enable_crypto"`
	EnableBNPL           bool `mapstructure:"enable_bnpl" json:"enable_bnpl" yaml:"enable_bnpl"`
	EnableRecurring      bool `mapstructure:"enable_recurring" json:"enable_recurring" yaml:"enable_recurring"`
	EnableInstallments   bool `mapstructure:"enable_installments" json:"enable_installments" yaml:"enable_installments"`
	EnableRefunds        bool `mapstructure:"enable_refunds" json:"enable_refunds" yaml:"enable_refunds"`
	EnablePartialRefunds bool `mapstructure:"enable_partial_refunds" json:"enable_partial_refunds" yaml:"enable_partial_refunds"`
}

// SecurityFeaturesConfig defines security-related feature flags
type SecurityFeaturesConfig struct {
	Enable2FA                  bool `mapstructure:"enable_2fa" json:"enable_2fa" yaml:"enable_2fa"`
	EnableBiometric            bool `mapstructure:"enable_biometric" json:"enable_biometric" yaml:"enable_biometric"`
	EnableDeviceFingerprinting bool `mapstructure:"enable_device_fingerprinting" json:"enable_device_fingerprinting" yaml:"enable_device_fingerprinting"`
	EnableFraudDetection       bool `mapstructure:"enable_fraud_detection" json:"enable_fraud_detection" yaml:"enable_fraud_detection"`
	EnableRiskScoring          bool `mapstructure:"enable_risk_scoring" json:"enable_risk_scoring" yaml:"enable_risk_scoring"`
}

// BusinessFeaturesConfig defines business-related feature flags
type BusinessFeaturesConfig struct {
	EnableMultiMerchant bool `mapstructure:"enable_multi_merchant" json:"enable_multi_merchant" yaml:"enable_multi_merchant"`
	EnableMarketplace   bool `mapstructure:"enable_marketplace" json:"enable_marketplace" yaml:"enable_marketplace"`
	EnableWhiteLabel    bool `mapstructure:"enable_white_label" json:"enable_white_label" yaml:"enable_white_label"`
	EnableAPIAccess     bool `mapstructure:"enable_api_access" json:"enable_api_access" yaml:"enable_api_access"`
	EnableWebhooks      bool `mapstructure:"enable_webhooks" json:"enable_webhooks" yaml:"enable_webhooks"`
}

// UIFeaturesConfig defines UI-related feature flags
type UIFeaturesConfig struct {
	EnableDarkMode              bool `mapstructure:"enable_dark_mode" json:"enable_dark_mode" yaml:"enable_dark_mode"`
	EnableMobileApp             bool `mapstructure:"enable_mobile_app" json:"enable_mobile_app" yaml:"enable_mobile_app"`
	EnableProgressiveWebApp     bool `mapstructure:"enable_progressive_web_app" json:"enable_progressive_web_app" yaml:"enable_progressive_web_app"`
	EnableRealTimeNotifications bool `mapstructure:"enable_real_time_notifications" json:"enable_real_time_notifications" yaml:"enable_real_time_notifications"`
}

// TestingFeaturesConfig defines testing-related feature flags
type TestingFeaturesConfig struct {
	EnableTestMode              bool `mapstructure:"enable_test_mode" json:"enable_test_mode" yaml:"enable_test_mode"`
	EnableDebugEndpoints        bool `mapstructure:"enable_debug_endpoints" json:"enable_debug_endpoints" yaml:"enable_debug_endpoints"`
	EnableMockResponses         bool `mapstructure:"enable_mock_responses" json:"enable_mock_responses" yaml:"enable_mock_responses"`
	EnableTestDataGeneration    bool `mapstructure:"enable_test_data_generation" json:"enable_test_data_generation" yaml:"enable_test_data_generation"`
	EnablePerformanceMonitoring bool `mapstructure:"enable_performance_monitoring" json:"enable_performance_monitoring" yaml:"enable_performance_monitoring"`
	EnableMemoryProfiling       bool `mapstructure:"enable_memory_profiling" json:"enable_memory_profiling" yaml:"enable_memory_profiling"`
	EnableRequestLogging        bool `mapstructure:"enable_request_logging" json:"enable_request_logging" yaml:"enable_request_logging"`
	EnableResponseValidation    bool `mapstructure:"enable_response_validation" json:"enable_response_validation" yaml:"enable_response_validation"`
}

// TestConfig defines test-specific configuration
type TestConfig struct {
	Execution   *TestExecutionConfig   `mapstructure:"execution" json:"execution" yaml:"execution"`
	Data        *TestDataConfig        `mapstructure:"data" json:"data" yaml:"data"`
	Coverage    *TestCoverageConfig    `mapstructure:"coverage" json:"coverage" yaml:"coverage"`
	Integration *IntegrationTestConfig `mapstructure:"integration" json:"integration" yaml:"integration"`
	E2E         *E2ETestConfig         `mapstructure:"e2e" json:"e2e" yaml:"e2e"`
	Performance *PerformanceTestConfig `mapstructure:"performance" json:"performance" yaml:"performance"`
	Security    *SecurityTestConfig    `mapstructure:"security" json:"security" yaml:"security"`
	API         *APITestConfig         `mapstructure:"api" json:"api" yaml:"api"`
	Mocks       *MocksConfig           `mapstructure:"mocks" json:"mocks" yaml:"mocks"`
	Reporting   *TestReportingConfig   `mapstructure:"reporting" json:"reporting" yaml:"reporting"`
	CI          *CIConfig              `mapstructure:"ci" json:"ci" yaml:"ci"`
}

// TestExecutionConfig defines test execution settings
type TestExecutionConfig struct {
	Parallel    bool          `mapstructure:"parallel" json:"parallel" yaml:"parallel"`
	MaxParallel int           `mapstructure:"max_parallel" json:"max_parallel" yaml:"max_parallel"`
	Timeout     time.Duration `mapstructure:"timeout" json:"timeout" yaml:"timeout"`
	RetryFailed bool          `mapstructure:"retry_failed" json:"retry_failed" yaml:"retry_failed"`
	MaxRetries  int           `mapstructure:"max_retries" json:"max_retries" yaml:"max_retries"`
}

// TestDataConfig defines test data management settings
type TestDataConfig struct {
	FixturesEnabled  bool   `mapstructure:"fixtures_enabled" json:"fixtures_enabled" yaml:"fixtures_enabled"`
	FactoriesEnabled bool   `mapstructure:"factories_enabled" json:"factories_enabled" yaml:"factories_enabled"`
	SeedersEnabled   bool   `mapstructure:"seeders_enabled" json:"seeders_enabled" yaml:"seeders_enabled"`
	CleanupStrategy  string `mapstructure:"cleanup_strategy" json:"cleanup_strategy" yaml:"cleanup_strategy"`
}

// TestCoverageConfig defines test coverage settings
type TestCoverageConfig struct {
	Enabled      bool     `mapstructure:"enabled" json:"enabled" yaml:"enabled"`
	Threshold    int      `mapstructure:"threshold" json:"threshold" yaml:"threshold"`
	ExcludePaths []string `mapstructure:"exclude_paths" json:"exclude_paths" yaml:"exclude_paths"`
}

// IntegrationTestConfig defines integration test settings
type IntegrationTestConfig struct {
	Enabled                bool `mapstructure:"enabled" json:"enabled" yaml:"enabled"`
	DatabaseRequired       bool `mapstructure:"database_required" json:"database_required" yaml:"database_required"`
	RedisRequired          bool `mapstructure:"redis_required" json:"redis_required" yaml:"redis_required"`
	ExternalServicesMocked bool `mapstructure:"external_services_mocked" json:"external_services_mocked" yaml:"external_services_mocked"`
}

// E2ETestConfig defines end-to-end test settings
type E2ETestConfig struct {
	Enabled bool          `mapstructure:"enabled" json:"enabled" yaml:"enabled"`
	Browser string        `mapstructure:"browser" json:"browser" yaml:"browser"`
	BaseURL string        `mapstructure:"base_url" json:"base_url" yaml:"base_url"`
	Timeout time.Duration `mapstructure:"timeout" json:"timeout" yaml:"timeout"`
}

// PerformanceTestConfig defines performance test settings
type PerformanceTestConfig struct {
	Enabled       bool          `mapstructure:"enabled" json:"enabled" yaml:"enabled"`
	LoadTestUsers int           `mapstructure:"load_test_users" json:"load_test_users" yaml:"load_test_users"`
	Duration      time.Duration `mapstructure:"duration" json:"duration" yaml:"duration"`
	RampUp        time.Duration `mapstructure:"ramp_up" json:"ramp_up" yaml:"ramp_up"`
}

// SecurityTestConfig defines security test settings
type SecurityTestConfig struct {
	Enabled               bool `mapstructure:"enabled" json:"enabled" yaml:"enabled"`
	VulnerabilityScanning bool `mapstructure:"vulnerability_scanning" json:"vulnerability_scanning" yaml:"vulnerability_scanning"`
	PenetrationTesting    bool `mapstructure:"penetration_testing" json:"penetration_testing" yaml:"penetration_testing"`
}

// APITestConfig defines API test settings
type APITestConfig struct {
	Enabled               bool          `mapstructure:"enabled" json:"enabled" yaml:"enabled"`
	ContractTesting       bool          `mapstructure:"contract_testing" json:"contract_testing" yaml:"contract_testing"`
	SchemaValidation      bool          `mapstructure:"schema_validation" json:"schema_validation" yaml:"schema_validation"`
	ResponseTimeThreshold time.Duration `mapstructure:"response_time_threshold" json:"response_time_threshold" yaml:"response_time_threshold"`
}

// MocksConfig defines mock settings
type MocksConfig struct {
	Enabled        bool `mapstructure:"enabled" json:"enabled" yaml:"enabled"`
	RecordMode     bool `mapstructure:"record_mode" json:"record_mode" yaml:"record_mode"`
	PlaybackMode   bool `mapstructure:"playback_mode" json:"playback_mode" yaml:"playback_mode"`
	StrictMatching bool `mapstructure:"strict_matching" json:"strict_matching" yaml:"strict_matching"`
}

// TestReportingConfig defines test reporting settings
type TestReportingConfig struct {
	Enabled            bool   `mapstructure:"enabled" json:"enabled" yaml:"enabled"`
	Format             string `mapstructure:"format" json:"format" yaml:"format"`
	OutputPath         string `mapstructure:"output_path" json:"output_path" yaml:"output_path"`
	IncludeCoverage    bool   `mapstructure:"include_coverage" json:"include_coverage" yaml:"include_coverage"`
	IncludePerformance bool   `mapstructure:"include_performance" json:"include_performance" yaml:"include_performance"`
}

// CIConfig defines CI/CD integration settings
type CIConfig struct {
	Enabled       bool   `mapstructure:"enabled" json:"enabled" yaml:"enabled"`
	JUnitOutput   bool   `mapstructure:"junit_output" json:"junit_output" yaml:"junit_output"`
	JUnitPath     string `mapstructure:"junit_path" json:"junit_path" yaml:"junit_path"`
	ArtifactsPath string `mapstructure:"artifacts_path" json:"artifacts_path" yaml:"artifacts_path"`
}

// TestDatabaseConfig defines test database configuration
type TestDatabaseConfig struct {
	InMemory     *InMemoryDBConfig     `mapstructure:"in_memory" json:"in_memory" yaml:"in_memory"`
	Parallel     *ParallelDBConfig     `mapstructure:"parallel" json:"parallel" yaml:"parallel"`
	TestData     *TestDataDBConfig     `mapstructure:"test_data" json:"test_data" yaml:"test_data"`
	Transactions *TransactionsDBConfig `mapstructure:"transactions" json:"transactions" yaml:"transactions"`
}

// InMemoryDBConfig defines in-memory database settings
type InMemoryDBConfig struct {
	Enabled bool   `mapstructure:"enabled" json:"enabled" yaml:"enabled"`
	Driver  string `mapstructure:"driver" json:"driver" yaml:"driver"`
	DSN     string `mapstructure:"dsn" json:"dsn" yaml:"dsn"`
}

// ParallelDBConfig defines parallel test database settings
type ParallelDBConfig struct {
	Enabled          bool   `mapstructure:"enabled" json:"enabled" yaml:"enabled"`
	DatabasePrefix   string `mapstructure:"database_prefix" json:"database_prefix" yaml:"database_prefix"`
	MaxDatabases     int    `mapstructure:"max_databases" json:"max_databases" yaml:"max_databases"`
	CleanupAfterTest bool   `mapstructure:"cleanup_after_test" json:"cleanup_after_test" yaml:"cleanup_after_test"`
}

// TestDataDBConfig defines test data management settings
type TestDataDBConfig struct {
	FixturesPath    string `mapstructure:"fixtures_path" json:"fixtures_path" yaml:"fixtures_path"`
	SeedDataPath    string `mapstructure:"seed_data_path" json:"seed_data_path" yaml:"seed_data_path"`
	AutoSeed        bool   `mapstructure:"auto_seed" json:"auto_seed" yaml:"auto_seed"`
	CleanupStrategy string `mapstructure:"cleanup_strategy" json:"cleanup_strategy" yaml:"cleanup_strategy"`
}

// TransactionsDBConfig defines transaction management settings for tests
type TransactionsDBConfig struct {
	UseTransactions   bool   `mapstructure:"use_transactions" json:"use_transactions" yaml:"use_transactions"`
	RollbackAfterTest bool   `mapstructure:"rollback_after_test" json:"rollback_after_test" yaml:"rollback_after_test"`
	IsolationLevel    string `mapstructure:"isolation_level" json:"isolation_level" yaml:"isolation_level"`
}

// ConfigManager manages application configuration with hot-reloading and validation
type ConfigManager struct {
	v             *viper.Viper
	config        *Config
	logger        *zap.Logger
	watchCallback func(*Config)
}

// NewConfigManager creates a new configuration manager instance
// It initializes Viper, sets up configuration sources, and validates the configuration
func NewConfigManager(logger *zap.Logger) (*ConfigManager, error) {
	v := viper.New()

	cm := &ConfigManager{
		v:      v,
		logger: logger,
	}

	if err := cm.setupViper(); err != nil {
		return nil, fmt.Errorf("failed to setup viper: %w", err)
	}

	if err := cm.loadConfig(); err != nil {
		return nil, fmt.Errorf("failed to load config: %w", err)
	}

	if err := cm.validateConfig(); err != nil {
		return nil, fmt.Errorf("config validation failed: %w", err)
	}

	return cm, nil
}

// setupViper configures Viper with configuration sources and defaults
func (cm *ConfigManager) setupViper() error {
	// Set configuration file properties
	cm.v.SetConfigType("yaml")
	cm.v.SetConfigName("config")

	// Add configuration paths in order of priority
	cm.v.AddConfigPath("./configs")
	cm.v.AddConfigPath("./config")
	cm.v.AddConfigPath(".")
	cm.v.AddConfigPath("/etc/payment-gateway")

	// Environment variable configuration
	cm.v.SetEnvPrefix("PAY") // Payment Gateway prefix
	cm.v.SetEnvKeyReplacer(strings.NewReplacer(".", "_", "-", "_"))
	cm.v.AutomaticEnv()

	// Set default values for critical configuration
	cm.setDefaults()

	// Determine environment and load appropriate config file
	env := cm.getEnvironment()
	cm.v.SetConfigName(env)

	configPaths := []string{"default"}
	if cm.v.ConfigFileUsed() != "" {
		configPaths = []string{cm.v.ConfigFileUsed()}
	}

	cm.logger.Info("Loading configuration",
		zap.String("environment", env),
		zap.Strings("config_paths", configPaths),
	)

	return nil
}

// getEnvironment determines the current environment from various sources
func (cm *ConfigManager) getEnvironment() string {
	// Check environment variable first
	if env := os.Getenv("PAY_ENVIRONMENT"); env != "" {
		return env
	}
	if env := os.Getenv("ENVIRONMENT"); env != "" {
		return env
	}
	if env := os.Getenv("ENV"); env != "" {
		return env
	}

	// Check Go build tags or other indicators
	if os.Getenv("CI") == "true" || os.Getenv("GITHUB_ACTIONS") == "true" {
		return "testing"
	}

	// Default to development
	return "development"
}

// setDefaults sets default configuration values
func (cm *ConfigManager) setDefaults() {
	// Application defaults
	cm.v.SetDefault("app.name", "payment-gateway-aggregator")
	cm.v.SetDefault("app.version", "1.0.0")
	cm.v.SetDefault("app.environment", "development")
	cm.v.SetDefault("app.debug", false)
	cm.v.SetDefault("app.log_level", "info")
	cm.v.SetDefault("app.timezone", "UTC")
	cm.v.SetDefault("app.locale", "en")

	// Server defaults
	cm.v.SetDefault("server.host", "0.0.0.0")
	cm.v.SetDefault("server.port", 8080)
	cm.v.SetDefault("server.read_timeout", "30s")
	cm.v.SetDefault("server.write_timeout", "30s")
	cm.v.SetDefault("server.idle_timeout", "120s")
	cm.v.SetDefault("server.shutdown_timeout", "30s")
	cm.v.SetDefault("server.max_header_bytes", 1048576) // 1MB

	// Database defaults
	cm.v.SetDefault("database.driver", "postgres")
	cm.v.SetDefault("database.host", "localhost")
	cm.v.SetDefault("database.port", 5432)
	cm.v.SetDefault("database.sslmode", "require")
	cm.v.SetDefault("database.timezone", "UTC")
	cm.v.SetDefault("database.pool.max_open_connections", 25)
	cm.v.SetDefault("database.pool.max_idle_connections", 10)
	cm.v.SetDefault("database.pool.connection_max_lifetime", "5m")
	cm.v.SetDefault("database.pool.connection_max_idle_time", "5m")

	// Redis defaults
	cm.v.SetDefault("redis.host", "localhost")
	cm.v.SetDefault("redis.port", 6379)
	cm.v.SetDefault("redis.database", 0)
	cm.v.SetDefault("redis.pool.max_active", 100)
	cm.v.SetDefault("redis.pool.max_idle", 50)
	cm.v.SetDefault("redis.pool.idle_timeout", "300s")
	cm.v.SetDefault("redis.dial_timeout", "5s")
	cm.v.SetDefault("redis.read_timeout", "3s")
	cm.v.SetDefault("redis.write_timeout", "3s")

	// JWT defaults
	cm.v.SetDefault("jwt.access_token.expiry", "15m")
	cm.v.SetDefault("jwt.refresh_token.expiry", "168h") // 7 days
	cm.v.SetDefault("jwt.access_token.algorithm", "RS256")
	cm.v.SetDefault("jwt.refresh_token.algorithm", "RS256")
	cm.v.SetDefault("jwt.validate_issuer", true)
	cm.v.SetDefault("jwt.validate_audience", true)
	cm.v.SetDefault("jwt.validate_expiry", true)
	cm.v.SetDefault("jwt.validate_not_before", true)
	cm.v.SetDefault("jwt.clock_skew", "5m")

	// Logging defaults
	cm.v.SetDefault("logging.level", "info")
	cm.v.SetDefault("logging.format", "json")
	cm.v.SetDefault("logging.output", "stdout")

	// Monitoring defaults
	cm.v.SetDefault("monitoring.metrics.enabled", true)
	cm.v.SetDefault("monitoring.metrics.path", "/metrics")
	cm.v.SetDefault("monitoring.health.enabled", true)
	cm.v.SetDefault("monitoring.health.path", "/health")
	cm.v.SetDefault("monitoring.profiling.enabled", false)
	cm.v.SetDefault("monitoring.profiling.path", "/debug/pprof")

	// Cache defaults
	cm.v.SetDefault("cache.default_ttl", "1h")
	cm.v.SetDefault("cache.cleanup_interval", "10m")

	// Storage defaults
	cm.v.SetDefault("storage.provider", "local")
	cm.v.SetDefault("storage.max_file_size", "10MB")
}

// loadConfig loads and unmarshals the configuration
func (cm *ConfigManager) loadConfig() error {
	// Try to read the configuration file
	if err := cm.v.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); ok {
			cm.logger.Warn("Configuration file not found, using defaults and environment variables")
		} else {
			return fmt.Errorf("error reading config file: %w", err)
		}
	} else {
		cm.logger.Info("Configuration file loaded", zap.String("file", cm.v.ConfigFileUsed()))
	}

	// Unmarshal configuration into struct
	cm.config = &Config{}
	if err := cm.v.Unmarshal(cm.config); err != nil {
		return fmt.Errorf("failed to unmarshal config: %w", err)
	}

	return nil
}

// validateConfig validates the loaded configuration
func (cm *ConfigManager) validateConfig() error {
	if cm.config == nil {
		return fmt.Errorf("configuration is nil")
	}

	// Validate critical configuration sections
	if err := cm.validateAppConfig(); err != nil {
		return fmt.Errorf("app config validation failed: %w", err)
	}

	if err := cm.validateServerConfig(); err != nil {
		return fmt.Errorf("server config validation failed: %w", err)
	}

	if err := cm.validateDatabaseConfig(); err != nil {
		return fmt.Errorf("database config validation failed: %w", err)
	}

	if err := cm.validateRedisConfig(); err != nil {
		return fmt.Errorf("redis config validation failed: %w", err)
	}

	if err := cm.validateJWTConfig(); err != nil {
		return fmt.Errorf("jwt config validation failed: %w", err)
	}

	cm.logger.Info("Configuration validation completed successfully")
	return nil
}

// validateAppConfig validates application configuration
func (cm *ConfigManager) validateAppConfig() error {
	if cm.config.App == nil {
		return fmt.Errorf("app configuration is required")
	}

	if cm.config.App.Name == "" {
		return fmt.Errorf("app name is required")
	}

	if cm.config.App.Version == "" {
		return fmt.Errorf("app version is required")
	}

	validEnvironments := []string{"development", "staging", "production", "testing"}
	validEnv := false
	for _, env := range validEnvironments {
		if cm.config.App.Environment == env {
			validEnv = true
			break
		}
	}
	if !validEnv {
		return fmt.Errorf("invalid environment: %s, must be one of %v", cm.config.App.Environment, validEnvironments)
	}

	return nil
}

// validateServerConfig validates server configuration
func (cm *ConfigManager) validateServerConfig() error {
	if cm.config.Server == nil {
		return fmt.Errorf("server configuration is required")
	}

	if cm.config.Server.Port <= 0 || cm.config.Server.Port > 65535 {
		return fmt.Errorf("invalid server port: %d, must be between 1 and 65535", cm.config.Server.Port)
	}

	if cm.config.Server.ReadTimeout <= 0 {
		return fmt.Errorf("server read timeout must be positive")
	}

	if cm.config.Server.WriteTimeout <= 0 {
		return fmt.Errorf("server write timeout must be positive")
	}

	return nil
}

// validateDatabaseConfig validates database configuration
func (cm *ConfigManager) validateDatabaseConfig() error {
	if cm.config.Database == nil {
		return fmt.Errorf("database configuration is required")
	}

	if cm.config.Database.Host == "" {
		return fmt.Errorf("database host is required")
	}

	if cm.config.Database.Port <= 0 || cm.config.Database.Port > 65535 {
		return fmt.Errorf("invalid database port: %d", cm.config.Database.Port)
	}

	if cm.config.Database.Name == "" {
		return fmt.Errorf("database name is required")
	}

	if cm.config.Database.Username == "" {
		return fmt.Errorf("database username is required")
	}

	return nil
}

// validateRedisConfig validates Redis configuration
func (cm *ConfigManager) validateRedisConfig() error {
	if cm.config.Redis == nil {
		return fmt.Errorf("redis configuration is required")
	}

	if cm.config.Redis.Host == "" {
		return fmt.Errorf("redis host is required")
	}

	if cm.config.Redis.Port <= 0 || cm.config.Redis.Port > 65535 {
		return fmt.Errorf("invalid redis port: %d", cm.config.Redis.Port)
	}

	return nil
}

// validateJWTConfig validates JWT configuration
func (cm *ConfigManager) validateJWTConfig() error {
	if cm.config.JWT == nil {
		return fmt.Errorf("jwt configuration is required")
	}

	if cm.config.JWT.Secret == "" && cm.config.JWT.PrivateKeyPath == "" {
		return fmt.Errorf("jwt secret or private key path is required")
	}

	if cm.config.JWT.AccessTokenTTL <= 0 {
		return fmt.Errorf("jwt access token TTL must be greater than 0")
	}

	if cm.config.JWT.RefreshTokenTTL <= 0 {
		return fmt.Errorf("jwt refresh token TTL must be greater than 0")
	}

	return nil
}

// Get returns the current configuration
func (cm *ConfigManager) Get() *Config {
	return cm.config
}

// GetViper returns the underlying Viper instance
func (cm *ConfigManager) GetViper() *viper.Viper {
	return cm.v
}

// Reload reloads the configuration from file and environment variables
func (cm *ConfigManager) Reload() error {
	cm.logger.Info("Reloading configuration")

	if err := cm.loadConfig(); err != nil {
		return fmt.Errorf("failed to reload config: %w", err)
	}

	if err := cm.validateConfig(); err != nil {
		return fmt.Errorf("config validation failed after reload: %w", err)
	}

	// Notify callback if set
	if cm.watchCallback != nil {
		cm.watchCallback(cm.config)
	}

	cm.logger.Info("Configuration reloaded successfully")
	return nil
}

// WatchConfig enables configuration hot-reloading with callback
func (cm *ConfigManager) WatchConfig(callback func(*Config)) error {
	cm.watchCallback = callback

	cm.v.OnConfigChange(func(e fsnotify.Event) {
		cm.logger.Info("Configuration file changed", zap.String("file", e.Name))
		if err := cm.Reload(); err != nil {
			cm.logger.Error("Failed to reload configuration", zap.Error(err))
		}
	})

	cm.v.WatchConfig()
	cm.logger.Info("Configuration watching enabled")
	return nil
}

// GetString returns a string configuration value
func (cm *ConfigManager) GetString(key string) string {
	return cm.v.GetString(key)
}

// GetInt returns an integer configuration value
func (cm *ConfigManager) GetInt(key string) int {
	return cm.v.GetInt(key)
}

// GetBool returns a boolean configuration value
func (cm *ConfigManager) GetBool(key string) bool {
	return cm.v.GetBool(key)
}

// GetDuration returns a duration configuration value
func (cm *ConfigManager) GetDuration(key string) time.Duration {
	return cm.v.GetDuration(key)
}

// GetStringSlice returns a string slice configuration value
func (cm *ConfigManager) GetStringSlice(key string) []string {
	return cm.v.GetStringSlice(key)
}

// IsSet checks if a configuration key is set
func (cm *ConfigManager) IsSet(key string) bool {
	return cm.v.IsSet(key)
}

// GetConfigPath returns the path of the loaded configuration file
func (cm *ConfigManager) GetConfigPath() string {
	return cm.v.ConfigFileUsed()
}

// GetEnvironment returns the current environment
func (cm *ConfigManager) GetEnvironment() string {
	if cm.config != nil && cm.config.App != nil {
		return cm.config.App.Environment
	}
	return cm.getEnvironment()
}

// IsDevelopment returns true if running in development environment
func (cm *ConfigManager) IsDevelopment() bool {
	return cm.GetEnvironment() == "development"
}

// IsProduction returns true if running in production environment
func (cm *ConfigManager) IsProduction() bool {
	return cm.GetEnvironment() == "production"
}

// IsStaging returns true if running in staging environment
func (cm *ConfigManager) IsStaging() bool {
	return cm.GetEnvironment() == "staging"
}

// IsTesting returns true if running in testing environment
func (cm *ConfigManager) IsTesting() bool {
	return cm.GetEnvironment() == "testing"
}

// GetDSN returns the database DSN string
func (cm *ConfigManager) GetDSN() string {
	if cm.config == nil || cm.config.Database == nil {
		return ""
	}

	db := cm.config.Database
	return fmt.Sprintf("%s://%s:%s@%s:%d/%s?sslmode=%s&timezone=%s",
		db.Driver,
		db.Username,
		db.Password,
		db.Host,
		db.Port,
		db.Name,
		db.SSLMode,
		db.Timezone,
	)
}

// GetRedisAddr returns the Redis address string
func (cm *ConfigManager) GetRedisAddr() string {
	if cm.config == nil || cm.config.Redis == nil {
		return "localhost:6379"
	}

	return fmt.Sprintf("%s:%d", cm.config.Redis.Host, cm.config.Redis.Port)
}

// GetServerAddr returns the server address string
func (cm *ConfigManager) GetServerAddr() string {
	if cm.config == nil || cm.config.Server == nil {
		return ":8080"
	}

	return fmt.Sprintf("%s:%d", cm.config.Server.Host, cm.config.Server.Port)
}

// MustLoad creates a new configuration manager and panics on error
// This is a convenience function for applications that cannot continue without configuration
func MustLoad(logger *zap.Logger) *ConfigManager {
	cm, err := NewConfigManager(logger)
	if err != nil {
		panic(fmt.Sprintf("Failed to load configuration: %v", err))
	}
	return cm
}

// LoadFromFile loads configuration from a specific file path
func LoadFromFile(filePath string, logger *zap.Logger) (*ConfigManager, error) {
	v := viper.New()

	cm := &ConfigManager{
		v:      v,
		logger: logger,
	}

	// Set configuration file properties
	cm.v.SetConfigFile(filePath)
	cm.v.SetConfigType(filepath.Ext(filePath)[1:]) // Remove the dot from extension

	// Environment variable configuration
	cm.v.SetEnvPrefix("PAY")
	cm.v.SetEnvKeyReplacer(strings.NewReplacer(".", "_", "-", "_"))
	cm.v.AutomaticEnv()

	// Set defaults
	cm.setDefaults()

	// Load and validate
	if err := cm.loadConfig(); err != nil {
		return nil, fmt.Errorf("failed to load config from file %s: %w", filePath, err)
	}

	if err := cm.validateConfig(); err != nil {
		return nil, fmt.Errorf("config validation failed for file %s: %w", filePath, err)
	}

	return cm, nil
}

// LoadFromBytes loads configuration from byte slice
func LoadFromBytes(data []byte, configType string, logger *zap.Logger) (*ConfigManager, error) {
	v := viper.New()

	cm := &ConfigManager{
		v:      v,
		logger: logger,
	}

	// Set configuration properties
	cm.v.SetConfigType(configType)

	// Environment variable configuration
	cm.v.SetEnvPrefix("PAY")
	cm.v.SetEnvKeyReplacer(strings.NewReplacer(".", "_", "-", "_"))
	cm.v.AutomaticEnv()

	// Set defaults
	cm.setDefaults()

	// Read from bytes
	if err := cm.v.ReadConfig(strings.NewReader(string(data))); err != nil {
		return nil, fmt.Errorf("failed to read config from bytes: %w", err)
	}

	// Unmarshal and validate
	cm.config = &Config{}
	if err := cm.v.Unmarshal(cm.config); err != nil {
		return nil, fmt.Errorf("failed to unmarshal config: %w", err)
	}

	if err := cm.validateConfig(); err != nil {
		return nil, fmt.Errorf("config validation failed: %w", err)
	}

	return cm, nil
}
