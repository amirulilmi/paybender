package config

import (
	"fmt"
	"time"
)

// EmailConfig holds email configuration
type EmailConfig struct {
	// Provider configuration
	Provider string `mapstructure:"provider" validate:"required,oneof=smtp sendgrid mailgun ses postmark"`
	Enabled  bool   `mapstructure:"enabled"`

	// SMTP configuration
	SMTP SMTPConfig `mapstructure:"smtp"`

	// SendGrid configuration
	SendGrid SendGridConfig `mapstructure:"sendgrid"`

	// Mailgun configuration
	Mailgun MailgunConfig `mapstructure:"mailgun"`

	// Amazon SES configuration
	SES SESConfig `mapstructure:"ses"`

	// Postmark configuration
	Postmark PostmarkConfig `mapstructure:"postmark"`

	// Default sender configuration
	DefaultSender SenderConfig `mapstructure:"default_sender"`

	// Template configuration
	Templates TemplateConfig `mapstructure:"templates"`

	// Queue configuration
	Queue EmailQueueConfig `mapstructure:"queue"`

	// Retry configuration
	Retry RetryConfig `mapstructure:"retry"`

	// Rate limiting
	RateLimit EmailRateLimitConfig `mapstructure:"rate_limit"`

	// Tracking configuration
	Tracking TrackingConfig `mapstructure:"tracking"`

	// Security configuration
	Security EmailSecurityConfig `mapstructure:"security"`

	// Logging configuration
	Logging EmailLoggingConfig `mapstructure:"logging"`

	// Metrics configuration
	Metrics EmailMetricsConfig `mapstructure:"metrics"`

	// Webhook configuration
	Webhooks WebhookConfig `mapstructure:"webhooks"`

	// Bounce handling
	BounceHandling BounceHandlingConfig `mapstructure:"bounce_handling"`

	// Suppression list
	Suppression SuppressionConfig `mapstructure:"suppression"`
}

// SMTPConfig holds SMTP server configuration
type SMTPConfig struct {
	Host     string `mapstructure:"host" validate:"required"`
	Port     int    `mapstructure:"port" validate:"required,min=1,max=65535"`
	Username string `mapstructure:"username"`
	Password string `mapstructure:"password"`
	UseTLS   bool   `mapstructure:"use_tls"`
	UseSSL   bool   `mapstructure:"use_ssl"`

	// Connection configuration
	ConnectionTimeout time.Duration `mapstructure:"connection_timeout"`
	SendTimeout       time.Duration `mapstructure:"send_timeout"`
	KeepAlive         bool          `mapstructure:"keep_alive"`
	MaxConnections    int           `mapstructure:"max_connections"`

	// Authentication
	AuthMethod string `mapstructure:"auth_method" validate:"oneof=plain login cram-md5"`

	// Local name for HELO/EHLO
	LocalName string `mapstructure:"local_name"`
}

// SendGridConfig holds SendGrid API configuration
type SendGridConfig struct {
	APIKey   string        `mapstructure:"api_key" validate:"required"`
	Endpoint string        `mapstructure:"endpoint"`
	Timeout  time.Duration `mapstructure:"timeout"`
}

// MailgunConfig holds Mailgun API configuration
type MailgunConfig struct {
	APIKey    string        `mapstructure:"api_key" validate:"required"`
	Domain    string        `mapstructure:"domain" validate:"required"`
	Region    string        `mapstructure:"region" validate:"oneof=us eu"`
	Endpoint  string        `mapstructure:"endpoint"`
	Timeout   time.Duration `mapstructure:"timeout"`
	PublicKey string        `mapstructure:"public_key"`
}

// SESConfig holds Amazon SES configuration
type SESConfig struct {
	Region          string        `mapstructure:"region" validate:"required"`
	AccessKeyID     string        `mapstructure:"access_key_id" validate:"required"`
	SecretAccessKey string        `mapstructure:"secret_access_key" validate:"required"`
	SessionToken    string        `mapstructure:"session_token"`
	Endpoint        string        `mapstructure:"endpoint"`
	Timeout         time.Duration `mapstructure:"timeout"`

	// Configuration set
	ConfigurationSet string `mapstructure:"configuration_set"`
}

// PostmarkConfig holds Postmark API configuration
type PostmarkConfig struct {
	ServerToken  string        `mapstructure:"server_token" validate:"required"`
	AccountToken string        `mapstructure:"account_token"`
	Endpoint     string        `mapstructure:"endpoint"`
	Timeout      time.Duration `mapstructure:"timeout"`
}

// SenderConfig holds default sender configuration
type SenderConfig struct {
	Name         string `mapstructure:"name" validate:"required"`
	Email        string `mapstructure:"email" validate:"required,email"`
	ReplyTo      string `mapstructure:"reply_to" validate:"omitempty,email"`
	ReturnPath   string `mapstructure:"return_path" validate:"omitempty,email"`
	Organization string `mapstructure:"organization"`
}

// TemplateConfig holds email template configuration
type TemplateConfig struct {
	Enabled      bool          `mapstructure:"enabled"`
	Path         string        `mapstructure:"path"`
	Extension    string        `mapstructure:"extension"`
	Engine       string        `mapstructure:"engine" validate:"oneof=html text markdown"`
	CacheEnabled bool          `mapstructure:"cache_enabled"`
	CacheTTL     time.Duration `mapstructure:"cache_ttl"`

	// Template validation
	ValidateOnLoad bool `mapstructure:"validate_on_load"`
	StrictMode     bool `mapstructure:"strict_mode"`

	// Default templates
	Defaults TemplateDefaults `mapstructure:"defaults"`
}

// TemplateDefaults holds default template names
type TemplateDefaults struct {
	Welcome           string `mapstructure:"welcome"`
	PasswordReset     string `mapstructure:"password_reset"`
	EmailVerification string `mapstructure:"email_verification"`
	Invoice           string `mapstructure:"invoice"`
	Notification      string `mapstructure:"notification"`
}

// EmailQueueConfig holds email queue configuration
type EmailQueueConfig struct {
	Enabled    bool          `mapstructure:"enabled"`
	Provider   string        `mapstructure:"provider" validate:"oneof=redis rabbitmq sqs memory"`
	QueueName  string        `mapstructure:"queue_name"`
	Workers    int           `mapstructure:"workers" validate:"min=1"`
	BatchSize  int           `mapstructure:"batch_size" validate:"min=1"`
	MaxRetries int           `mapstructure:"max_retries"`
	RetryDelay time.Duration `mapstructure:"retry_delay"`
	Timeout    time.Duration `mapstructure:"timeout"`
	Priority   bool          `mapstructure:"priority"`
	DeadLetter bool          `mapstructure:"dead_letter"`
}

// RetryConfig holds email retry configuration
type RetryConfig struct {
	Enabled         bool          `mapstructure:"enabled"`
	MaxAttempts     int           `mapstructure:"max_attempts" validate:"min=1"`
	InitialDelay    time.Duration `mapstructure:"initial_delay"`
	MaxDelay        time.Duration `mapstructure:"max_delay"`
	BackoffFactor   float64       `mapstructure:"backoff_factor" validate:"min=1"`
	Jitter          bool          `mapstructure:"jitter"`
	RetryableErrors []string      `mapstructure:"retryable_errors"`
}

// EmailRateLimitConfig holds email rate limiting configuration
type EmailRateLimitConfig struct {
	Enabled      bool          `mapstructure:"enabled"`
	MaxPerSecond int           `mapstructure:"max_per_second"`
	MaxPerMinute int           `mapstructure:"max_per_minute"`
	MaxPerHour   int           `mapstructure:"max_per_hour"`
	MaxPerDay    int           `mapstructure:"max_per_day"`
	BurstSize    int           `mapstructure:"burst_size"`
	Storage      string        `mapstructure:"storage" validate:"oneof=redis memory"`
	KeyPrefix    string        `mapstructure:"key_prefix"`
	Window       time.Duration `mapstructure:"window"`
}

// TrackingConfig holds email tracking configuration
type TrackingConfig struct {
	Enabled       bool   `mapstructure:"enabled"`
	OpenTracking  bool   `mapstructure:"open_tracking"`
	ClickTracking bool   `mapstructure:"click_tracking"`
	Unsubscribe   bool   `mapstructure:"unsubscribe"`
	PixelURL      string `mapstructure:"pixel_url"`
	RedirectURL   string `mapstructure:"redirect_url"`
	Domain        string `mapstructure:"domain"`
}

// EmailSecurityConfig holds email security configuration
type EmailSecurityConfig struct {
	DKIM  DKIMConfig  `mapstructure:"dkim"`
	SPF   SPFConfig   `mapstructure:"spf"`
	DMARC DMARCConfig `mapstructure:"dmarc"`

	// Content security
	SanitizeHTML      bool     `mapstructure:"sanitize_html"`
	AllowedDomains    []string `mapstructure:"allowed_domains"`
	BlockedDomains    []string `mapstructure:"blocked_domains"`
	MaxAttachmentSize int64    `mapstructure:"max_attachment_size"`
	AllowedMimeTypes  []string `mapstructure:"allowed_mime_types"`
}

// DKIMConfig holds DKIM configuration
type DKIMConfig struct {
	Enabled    bool   `mapstructure:"enabled"`
	Domain     string `mapstructure:"domain"`
	Selector   string `mapstructure:"selector"`
	PrivateKey string `mapstructure:"private_key"`
	KeyPath    string `mapstructure:"key_path"`
}

// SPFConfig holds SPF configuration
type SPFConfig struct {
	Enabled bool   `mapstructure:"enabled"`
	Record  string `mapstructure:"record"`
}

// DMARCConfig holds DMARC configuration
type DMARCConfig struct {
	Enabled bool   `mapstructure:"enabled"`
	Policy  string `mapstructure:"policy" validate:"oneof=none quarantine reject"`
	Record  string `mapstructure:"record"`
}

// EmailLoggingConfig holds email logging configuration
type EmailLoggingConfig struct {
	Enabled         bool     `mapstructure:"enabled"`
	Level           string   `mapstructure:"level" validate:"oneof=debug info warn error"`
	LogSent         bool     `mapstructure:"log_sent"`
	LogFailed       bool     `mapstructure:"log_failed"`
	LogBounces      bool     `mapstructure:"log_bounces"`
	LogComplaints   bool     `mapstructure:"log_complaints"`
	LogDeliveries   bool     `mapstructure:"log_deliveries"`
	SensitiveFields []string `mapstructure:"sensitive_fields"`
	MaxBodyLength   int      `mapstructure:"max_body_length"`
}

// EmailMetricsConfig holds email metrics configuration
type EmailMetricsConfig struct {
	Enabled              bool   `mapstructure:"enabled"`
	Namespace            string `mapstructure:"namespace"`
	Subsystem            string `mapstructure:"subsystem"`
	CollectSentMetrics   bool   `mapstructure:"collect_sent_metrics"`
	CollectErrorMetrics  bool   `mapstructure:"collect_error_metrics"`
	CollectTimingMetrics bool   `mapstructure:"collect_timing_metrics"`
	CollectQueueMetrics  bool   `mapstructure:"collect_queue_metrics"`
}

// WebhookConfig holds webhook configuration
type WebhookConfig struct {
	Enabled   bool              `mapstructure:"enabled"`
	Endpoints map[string]string `mapstructure:"endpoints"`
	Secret    string            `mapstructure:"secret"`
	Timeout   time.Duration     `mapstructure:"timeout"`
	Retries   int               `mapstructure:"retries"`
	Events    []string          `mapstructure:"events"`
}

// BounceHandlingConfig holds bounce handling configuration
type BounceHandlingConfig struct {
	Enabled           bool          `mapstructure:"enabled"`
	SoftBounceLimit   int           `mapstructure:"soft_bounce_limit"`
	HardBounceAction  string        `mapstructure:"hard_bounce_action" validate:"oneof=suppress block notify"`
	SoftBounceAction  string        `mapstructure:"soft_bounce_action" validate:"oneof=retry suppress notify"`
	ComplaintAction   string        `mapstructure:"complaint_action" validate:"oneof=suppress block notify"`
	AutoSuppression   bool          `mapstructure:"auto_suppression"`
	NotificationEmail string        `mapstructure:"notification_email" validate:"omitempty,email"`
	RetentionPeriod   time.Duration `mapstructure:"retention_period"`
}

// SuppressionConfig holds suppression list configuration
type SuppressionConfig struct {
	Enabled         bool          `mapstructure:"enabled"`
	Storage         string        `mapstructure:"storage" validate:"oneof=redis database memory"`
	AutoCleanup     bool          `mapstructure:"auto_cleanup"`
	CleanupInterval time.Duration `mapstructure:"cleanup_interval"`
	RetentionPeriod time.Duration `mapstructure:"retention_period"`
	GlobalList      bool          `mapstructure:"global_list"`
	ImportEnabled   bool          `mapstructure:"import_enabled"`
	ExportEnabled   bool          `mapstructure:"export_enabled"`
}

// EmailManager manages email operations
type EmailManager struct {
	config *EmailConfig
}

// NewEmailManager creates a new email manager
func NewEmailManager(config *EmailConfig) (*EmailManager, error) {
	if err := config.Validate(); err != nil {
		return nil, fmt.Errorf("invalid email configuration: %w", err)
	}

	if err := config.Initialize(); err != nil {
		return nil, fmt.Errorf("failed to initialize email configuration: %w", err)
	}

	return &EmailManager{
		config: config,
	}, nil
}

// GetConfig returns the email configuration
func (m *EmailManager) GetConfig() *EmailConfig {
	return m.config
}

// SendEmail sends an email
func (m *EmailManager) SendEmail(to, subject, body string) error {
	// Email sending would be implemented with actual email provider
	// This is a placeholder for the actual implementation
	return fmt.Errorf("email sending not implemented")
}

// SendTemplateEmail sends an email using a template
func (m *EmailManager) SendTemplateEmail(to, template string, data map[string]interface{}) error {
	// Template email sending would be implemented with actual email provider
	// This is a placeholder for the actual implementation
	return fmt.Errorf("template email sending not implemented")
}

// Validate validates the email configuration
func (c *EmailConfig) Validate() error {
	if !c.Enabled {
		return nil
	}

	if c.Provider == "" {
		return fmt.Errorf("email provider is required when email is enabled")
	}

	switch c.Provider {
	case "smtp":
		if err := c.SMTP.Validate(); err != nil {
			return fmt.Errorf("invalid SMTP configuration: %w", err)
		}
	case "sendgrid":
		if c.SendGrid.APIKey == "" {
			return fmt.Errorf("SendGrid API key is required")
		}
	case "mailgun":
		if c.Mailgun.APIKey == "" || c.Mailgun.Domain == "" {
			return fmt.Errorf("Mailgun API key and domain are required")
		}
	case "ses":
		if c.SES.Region == "" || c.SES.AccessKeyID == "" || c.SES.SecretAccessKey == "" {
			return fmt.Errorf("SES region, access key ID, and secret access key are required")
		}
	case "postmark":
		if c.Postmark.ServerToken == "" {
			return fmt.Errorf("Postmark server token is required")
		}
	}

	if c.DefaultSender.Email == "" {
		return fmt.Errorf("default sender email is required")
	}

	return nil
}

// Validate validates SMTP configuration
func (c *SMTPConfig) Validate() error {
	if c.Host == "" {
		return fmt.Errorf("SMTP host is required")
	}

	if c.Port <= 0 || c.Port > 65535 {
		return fmt.Errorf("SMTP port must be between 1 and 65535")
	}

	return nil
}

// Initialize initializes the email configuration
func (c *EmailConfig) Initialize() error {
	// Set defaults
	if c.SMTP.ConnectionTimeout == 0 {
		c.SMTP.ConnectionTimeout = 30 * time.Second
	}

	if c.SMTP.SendTimeout == 0 {
		c.SMTP.SendTimeout = 60 * time.Second
	}

	if c.SMTP.MaxConnections == 0 {
		c.SMTP.MaxConnections = 10
	}

	if c.SMTP.AuthMethod == "" {
		c.SMTP.AuthMethod = "plain"
	}

	if c.SendGrid.Endpoint == "" {
		c.SendGrid.Endpoint = "https://api.sendgrid.com"
	}

	if c.SendGrid.Timeout == 0 {
		c.SendGrid.Timeout = 30 * time.Second
	}

	if c.Mailgun.Region == "" {
		c.Mailgun.Region = "us"
	}

	if c.Mailgun.Timeout == 0 {
		c.Mailgun.Timeout = 30 * time.Second
	}

	if c.SES.Timeout == 0 {
		c.SES.Timeout = 30 * time.Second
	}

	if c.Postmark.Endpoint == "" {
		c.Postmark.Endpoint = "https://api.postmarkapp.com"
	}

	if c.Postmark.Timeout == 0 {
		c.Postmark.Timeout = 30 * time.Second
	}

	if c.Templates.Extension == "" {
		c.Templates.Extension = ".html"
	}

	if c.Templates.Engine == "" {
		c.Templates.Engine = "html"
	}

	if c.Templates.CacheTTL == 0 {
		c.Templates.CacheTTL = 1 * time.Hour
	}

	if c.Queue.QueueName == "" {
		c.Queue.QueueName = "emails"
	}

	if c.Queue.Workers == 0 {
		c.Queue.Workers = 5
	}

	if c.Queue.BatchSize == 0 {
		c.Queue.BatchSize = 10
	}

	if c.Queue.MaxRetries == 0 {
		c.Queue.MaxRetries = 3
	}

	if c.Queue.RetryDelay == 0 {
		c.Queue.RetryDelay = 5 * time.Minute
	}

	if c.Queue.Timeout == 0 {
		c.Queue.Timeout = 5 * time.Minute
	}

	if c.Retry.MaxAttempts == 0 {
		c.Retry.MaxAttempts = 3
	}

	if c.Retry.InitialDelay == 0 {
		c.Retry.InitialDelay = 1 * time.Second
	}

	if c.Retry.MaxDelay == 0 {
		c.Retry.MaxDelay = 5 * time.Minute
	}

	if c.Retry.BackoffFactor == 0 {
		c.Retry.BackoffFactor = 2.0
	}

	if c.RateLimit.KeyPrefix == "" {
		c.RateLimit.KeyPrefix = "email_rate_limit"
	}

	if c.RateLimit.Window == 0 {
		c.RateLimit.Window = 1 * time.Minute
	}

	if c.Webhooks.Timeout == 0 {
		c.Webhooks.Timeout = 30 * time.Second
	}

	if c.Webhooks.Retries == 0 {
		c.Webhooks.Retries = 3
	}

	if c.BounceHandling.SoftBounceLimit == 0 {
		c.BounceHandling.SoftBounceLimit = 5
	}

	if c.BounceHandling.RetentionPeriod == 0 {
		c.BounceHandling.RetentionPeriod = 30 * 24 * time.Hour // 30 days
	}

	if c.Suppression.CleanupInterval == 0 {
		c.Suppression.CleanupInterval = 24 * time.Hour
	}

	if c.Suppression.RetentionPeriod == 0 {
		c.Suppression.RetentionPeriod = 365 * 24 * time.Hour // 1 year
	}

	return nil
}

// GetProvider returns the email provider
func (c *EmailConfig) GetProvider() string {
	return c.Provider
}

// IsEnabled returns whether email is enabled
func (c *EmailConfig) IsEnabled() bool {
	return c.Enabled
}

// IsQueueEnabled returns whether email queue is enabled
func (c *EmailConfig) IsQueueEnabled() bool {
	return c.Queue.Enabled
}

// IsRetryEnabled returns whether email retry is enabled
func (c *EmailConfig) IsRetryEnabled() bool {
	return c.Retry.Enabled
}

// IsRateLimitEnabled returns whether email rate limiting is enabled
func (c *EmailConfig) IsRateLimitEnabled() bool {
	return c.RateLimit.Enabled
}

// IsTrackingEnabled returns whether email tracking is enabled
func (c *EmailConfig) IsTrackingEnabled() bool {
	return c.Tracking.Enabled
}

// IsLoggingEnabled returns whether email logging is enabled
func (c *EmailConfig) IsLoggingEnabled() bool {
	return c.Logging.Enabled
}

// IsMetricsEnabled returns whether email metrics collection is enabled
func (c *EmailConfig) IsMetricsEnabled() bool {
	return c.Metrics.Enabled
}

// IsWebhooksEnabled returns whether webhooks are enabled
func (c *EmailConfig) IsWebhooksEnabled() bool {
	return c.Webhooks.Enabled
}

// IsBounceHandlingEnabled returns whether bounce handling is enabled
func (c *EmailConfig) IsBounceHandlingEnabled() bool {
	return c.BounceHandling.Enabled
}

// IsSuppressionEnabled returns whether suppression list is enabled
func (c *EmailConfig) IsSuppressionEnabled() bool {
	return c.Suppression.Enabled
}

// GetDefaultSender returns the default sender configuration
func (c *EmailConfig) GetDefaultSender() SenderConfig {
	return c.DefaultSender
}

// GetSMTPConfig returns the SMTP configuration
func (c *EmailConfig) GetSMTPConfig() SMTPConfig {
	return c.SMTP
}

// GetTemplateConfig returns the template configuration
func (c *EmailConfig) GetTemplateConfig() TemplateConfig {
	return c.Templates
}
