package metrics

import (
	"context"
	"sync"
	"time"
)

// MetricType represents the type of metric
type MetricType string

const (
	MetricTypeCounter   MetricType = "counter"
	MetricTypeGauge     MetricType = "gauge"
	MetricTypeHistogram MetricType = "histogram"
	MetricTypeSummary   MetricType = "summary"
)

// Labels represents metric labels as key-value pairs
type Labels map[string]string

// MetricOptions contains options for metric creation
type MetricOptions struct {
	Name        string
	Description string
	Labels      []string
	Buckets     []float64           // For histograms
	Objectives  map[float64]float64 // For summaries
}

// Counter represents a counter metric that only increases
type Counter interface {
	// Inc increments the counter by 1
	Inc(labels Labels)

	// Add adds the given value to the counter
	Add(value float64, labels Labels)

	// Get returns the current value of the counter
	Get(labels Labels) float64
}

// Gauge represents a gauge metric that can go up and down
type Gauge interface {
	// Set sets the gauge to the given value
	Set(value float64, labels Labels)

	// Inc increments the gauge by 1
	Inc(labels Labels)

	// Dec decrements the gauge by 1
	Dec(labels Labels)

	// Add adds the given value to the gauge
	Add(value float64, labels Labels)

	// Sub subtracts the given value from the gauge
	Sub(value float64, labels Labels)

	// Get returns the current value of the gauge
	Get(labels Labels) float64
}

// Histogram represents a histogram metric for measuring distributions
type Histogram interface {
	// Observe adds a single observation to the histogram
	Observe(value float64, labels Labels)

	// Time measures the time taken by a function
	Time(labels Labels) func()

	// GetCount returns the total number of observations
	GetCount(labels Labels) uint64

	// GetSum returns the sum of all observations
	GetSum(labels Labels) float64
}

// Summary represents a summary metric for measuring distributions with quantiles
type Summary interface {
	// Observe adds a single observation to the summary
	Observe(value float64, labels Labels)

	// Time measures the time taken by a function
	Time(labels Labels) func()

	// GetCount returns the total number of observations
	GetCount(labels Labels) uint64

	// GetSum returns the sum of all observations
	GetSum(labels Labels) float64

	// GetQuantile returns the value at the given quantile
	GetQuantile(quantile float64, labels Labels) float64
}

// Timer represents a timer for measuring durations
type Timer interface {
	// Start starts the timer and returns a function to stop it
	Start(labels Labels) func()

	// Record records a duration
	Record(duration time.Duration, labels Labels)

	// Time measures the time taken by a function
	Time(labels Labels) func()
}

// Registry represents a metrics registry
type Registry interface {
	// RegisterCounter registers a new counter metric
	RegisterCounter(opts MetricOptions) (Counter, error)

	// RegisterGauge registers a new gauge metric
	RegisterGauge(opts MetricOptions) (Gauge, error)

	// RegisterHistogram registers a new histogram metric
	RegisterHistogram(opts MetricOptions) (Histogram, error)

	// RegisterSummary registers a new summary metric
	RegisterSummary(opts MetricOptions) (Summary, error)

	// RegisterTimer registers a new timer metric
	RegisterTimer(opts MetricOptions) (Timer, error)

	// GetCounter retrieves a counter metric by name
	GetCounter(name string) (Counter, error)

	// GetGauge retrieves a gauge metric by name
	GetGauge(name string) (Gauge, error)

	// GetHistogram retrieves a histogram metric by name
	GetHistogram(name string) (Histogram, error)

	// GetSummary retrieves a summary metric by name
	GetSummary(name string) (Summary, error)

	// GetTimer retrieves a timer metric by name
	GetTimer(name string) (Timer, error)

	// Unregister removes a metric from the registry
	Unregister(name string) error

	// Clear removes all metrics from the registry
	Clear() error

	// Gather returns all metrics in a format suitable for exposition
	Gather() ([]byte, error)
}

// Collector represents a metrics collector
type Collector interface {
	// Collect collects metrics and sends them to the given channel
	Collect(ch chan<- Metric)

	// Describe sends metric descriptions to the given channel
	Describe(ch chan<- *Description)
}

// Description represents a metric description
type Description struct {
	Name        string
	Help        string
	Type        MetricType
	LabelNames  []string
	ConstLabels Labels
}

// Metric represents a single metric sample
type Metric struct {
	Description *Description
	Labels      Labels
	Value       float64
	Timestamp   time.Time
}

// MetricsProvider represents a metrics provider interface
type MetricsProvider interface {
	// GetRegistry returns the metrics registry
	GetRegistry() Registry

	// Start starts the metrics provider
	Start(ctx context.Context) error

	// Stop stops the metrics provider
	Stop(ctx context.Context) error

	// Health returns the health status of the metrics provider
	Health() error
}

// Metrics represents the main metrics interface used by use cases
type Metrics interface {
	// Authentication metrics
	IncrementAuthenticationSuccesses()
	IncrementAuthenticationFailures(reason string)
	RecordAuthenticationDuration(duration time.Duration)
	RecordActiveSession(userID interface{}, sessionID interface{})

	// HTTP metrics
	RecordHTTPRequest(method, endpoint, statusCode string, duration time.Duration, requestSize, responseSize int64)

	// Payment metrics
	RecordPaymentRequest(gateway, method, currency, status string, amount float64, duration time.Duration)

	// Database metrics
	RecordDBOperation(database, operation, table, status string, duration time.Duration)

	// System metrics
	UpdateActiveConnections(httpConnections int, dbConnections map[string]int)

	// Security metrics
	RecordBruteForceAttack(sourceIP, targetUser string)
	RecordFraudDetection(gateway, fraudType, action string)
}

// ApplicationMetrics contains all application-specific metrics
type ApplicationMetrics struct {
	// HTTP Metrics
	HTTPRequestsTotal     Counter
	HTTPRequestDuration   Histogram
	HTTPRequestSize       Histogram
	HTTPResponseSize      Histogram
	HTTPActiveConnections Gauge

	// Database Metrics
	DBConnectionsActive   Gauge
	DBConnectionsIdle     Gauge
	DBConnectionsTotal    Counter
	DBQueryDuration       Histogram
	DBTransactionDuration Histogram
	DBErrorsTotal         Counter

	// Payment Gateway Metrics
	PaymentRequestsTotal      Counter
	PaymentSuccessTotal       Counter
	PaymentFailuresTotal      Counter
	PaymentProcessingDuration Histogram
	PaymentAmountTotal        Counter
	PaymentRefundsTotal       Counter
	PaymentChargebacksTotal   Counter
	PaymentFraudDetectedTotal Counter

	// Authentication Metrics
	AuthAttemptsTotal     Counter
	AuthSuccessTotal      Counter
	AuthFailuresTotal     Counter
	AuthTokensActive      Gauge
	AuthSessionDuration   Histogram
	AuthBruteForceAttacks Counter

	// Business Metrics
	ActiveUsers            Gauge
	UserRegistrationsTotal Counter
	UserSessionsActive     Gauge
	TransactionsTotal      Counter
	TransactionAmountTotal Counter
	RevenueTotal           Counter

	// System Metrics
	CPUUsage             Gauge
	MemoryUsage          Gauge
	DiskUsage            Gauge
	NetworkBytesReceived Counter
	NetworkBytesSent     Counter
	GoroutinesActive     Gauge
	GCDuration           Histogram

	// Cache Metrics
	CacheHitsTotal         Counter
	CacheMissesTotal       Counter
	CacheEvictionsTotal    Counter
	CacheSize              Gauge
	CacheOperationDuration Histogram

	// Queue Metrics
	QueueSize               Gauge
	QueueProcessedTotal     Counter
	QueueFailedTotal        Counter
	QueueProcessingDuration Histogram

	// External Service Metrics
	ExternalRequestsTotal   Counter
	ExternalRequestDuration Histogram
	ExternalErrorsTotal     Counter
	ExternalTimeoutsTotal   Counter

	// Security Metrics
	SecurityViolationsTotal Counter
	RateLimitExceededTotal  Counter
	SuspiciousActivityTotal Counter
	IPBlockedTotal          Counter
}

// MetricsConfig represents metrics configuration
type MetricsConfig struct {
	Enabled            bool              `yaml:"enabled" json:"enabled"`
	Provider           string            `yaml:"provider" json:"provider"`
	Address            string            `yaml:"address" json:"address"`
	Port               int               `yaml:"port" json:"port"`
	Path               string            `yaml:"path" json:"path"`
	Namespace          string            `yaml:"namespace" json:"namespace"`
	Subsystem          string            `yaml:"subsystem" json:"subsystem"`
	Labels             map[string]string `yaml:"labels" json:"labels"`
	PushGateway        PushGatewayConfig `yaml:"push_gateway" json:"push_gateway"`
	CollectionInterval time.Duration     `yaml:"collection_interval" json:"collection_interval"`
	RetentionPeriod    time.Duration     `yaml:"retention_period" json:"retention_period"`
	BatchSize          int               `yaml:"batch_size" json:"batch_size"`
	Timeout            time.Duration     `yaml:"timeout" json:"timeout"`
}

// PushGatewayConfig represents push gateway configuration
type PushGatewayConfig struct {
	Enabled  bool              `yaml:"enabled" json:"enabled"`
	URL      string            `yaml:"url" json:"url"`
	Job      string            `yaml:"job" json:"job"`
	Instance string            `yaml:"instance" json:"instance"`
	Labels   map[string]string `yaml:"labels" json:"labels"`
	Interval time.Duration     `yaml:"interval" json:"interval"`
	Timeout  time.Duration     `yaml:"timeout" json:"timeout"`
}

// MetricsManager manages all application metrics
type MetricsManager struct {
	registry    Registry
	metrics     *ApplicationMetrics
	config      *MetricsConfig
	provider    MetricsProvider
	initialized bool
	mu          sync.RWMutex
}

// NewMetricsManager creates a new metrics manager
func NewMetricsManager(config *MetricsConfig, provider MetricsProvider) *MetricsManager {
	return &MetricsManager{
		registry: provider.GetRegistry(),
		config:   config,
		provider: provider,
	}
}

// Initialize initializes all application metrics
func (m *MetricsManager) Initialize() error {
	m.mu.Lock()
	defer m.mu.Unlock()

	// Check if already initialized
	if m.initialized {
		return nil
	}

	m.registry = m.provider.GetRegistry()
	metrics := &ApplicationMetrics{}

	// Initialize HTTP metrics
	var err error
	metrics.HTTPRequestsTotal, err = m.registry.RegisterCounter(MetricOptions{
		Name:        "http_requests_total",
		Description: "Total number of HTTP requests",
		Labels:      []string{"method", "endpoint", "status_code"},
	})
	if err != nil {
		return err
	}

	metrics.HTTPRequestDuration, err = m.registry.RegisterHistogram(MetricOptions{
		Name:        "http_request_duration_seconds",
		Description: "HTTP request duration in seconds",
		Labels:      []string{"method", "endpoint", "status_code"},
		Buckets:     []float64{0.001, 0.005, 0.01, 0.025, 0.05, 0.1, 0.25, 0.5, 1, 2.5, 5, 10},
	})
	if err != nil {
		return err
	}

	metrics.HTTPRequestSize, err = m.registry.RegisterHistogram(MetricOptions{
		Name:        "http_request_size_bytes",
		Description: "HTTP request size in bytes",
		Labels:      []string{"method", "endpoint"},
		Buckets:     []float64{100, 1000, 10000, 100000, 1000000, 10000000},
	})
	if err != nil {
		return err
	}

	metrics.HTTPResponseSize, err = m.registry.RegisterHistogram(MetricOptions{
		Name:        "http_response_size_bytes",
		Description: "HTTP response size in bytes",
		Labels:      []string{"method", "endpoint", "status_code"},
		Buckets:     []float64{100, 1000, 10000, 100000, 1000000, 10000000},
	})
	if err != nil {
		return err
	}

	metrics.HTTPActiveConnections, err = m.registry.RegisterGauge(MetricOptions{
		Name:        "http_active_connections",
		Description: "Number of active HTTP connections",
		Labels:      []string{},
	})
	if err != nil {
		return err
	}

	// Initialize Database metrics
	metrics.DBConnectionsActive, err = m.registry.RegisterGauge(MetricOptions{
		Name:        "db_connections_active",
		Description: "Number of active database connections",
		Labels:      []string{"database"},
	})
	if err != nil {
		return err
	}

	metrics.DBConnectionsIdle, err = m.registry.RegisterGauge(MetricOptions{
		Name:        "db_connections_idle",
		Description: "Number of idle database connections",
		Labels:      []string{"database"},
	})
	if err != nil {
		return err
	}

	metrics.DBConnectionsTotal, err = m.registry.RegisterCounter(MetricOptions{
		Name:        "db_connections_total",
		Description: "Total number of database connections created",
		Labels:      []string{"database"},
	})
	if err != nil {
		return err
	}

	metrics.DBQueryDuration, err = m.registry.RegisterHistogram(MetricOptions{
		Name:        "db_query_duration_seconds",
		Description: "Database query duration in seconds",
		Labels:      []string{"database", "operation", "table"},
		Buckets:     []float64{0.001, 0.005, 0.01, 0.025, 0.05, 0.1, 0.25, 0.5, 1, 2.5, 5},
	})
	if err != nil {
		return err
	}

	metrics.DBTransactionDuration, err = m.registry.RegisterHistogram(MetricOptions{
		Name:        "db_transaction_duration_seconds",
		Description: "Database transaction duration in seconds",
		Labels:      []string{"database", "status"},
		Buckets:     []float64{0.001, 0.005, 0.01, 0.025, 0.05, 0.1, 0.25, 0.5, 1, 2.5, 5},
	})
	if err != nil {
		return err
	}

	metrics.DBErrorsTotal, err = m.registry.RegisterCounter(MetricOptions{
		Name:        "db_errors_total",
		Description: "Total number of database errors",
		Labels:      []string{"database", "operation", "error_type"},
	})
	if err != nil {
		return err
	}

	// Initialize Payment Gateway metrics
	metrics.PaymentRequestsTotal, err = m.registry.RegisterCounter(MetricOptions{
		Name:        "payment_requests_total",
		Description: "Total number of payment requests",
		Labels:      []string{"gateway", "method", "currency"},
	})
	if err != nil {
		return err
	}

	metrics.PaymentSuccessTotal, err = m.registry.RegisterCounter(MetricOptions{
		Name:        "payment_success_total",
		Description: "Total number of successful payments",
		Labels:      []string{"gateway", "method", "currency"},
	})
	if err != nil {
		return err
	}

	metrics.PaymentFailuresTotal, err = m.registry.RegisterCounter(MetricOptions{
		Name:        "payment_failures_total",
		Description: "Total number of failed payments",
		Labels:      []string{"gateway", "method", "currency", "error_code"},
	})
	if err != nil {
		return err
	}

	metrics.PaymentProcessingDuration, err = m.registry.RegisterHistogram(MetricOptions{
		Name:        "payment_processing_duration_seconds",
		Description: "Payment processing duration in seconds",
		Labels:      []string{"gateway", "method", "status"},
		Buckets:     []float64{0.1, 0.25, 0.5, 1, 2.5, 5, 10, 25, 50},
	})
	if err != nil {
		return err
	}

	metrics.PaymentAmountTotal, err = m.registry.RegisterCounter(MetricOptions{
		Name:        "payment_amount_total",
		Description: "Total payment amount processed",
		Labels:      []string{"gateway", "currency", "status"},
	})
	if err != nil {
		return err
	}

	metrics.PaymentRefundsTotal, err = m.registry.RegisterCounter(MetricOptions{
		Name:        "payment_refunds_total",
		Description: "Total number of payment refunds",
		Labels:      []string{"gateway", "currency", "reason"},
	})
	if err != nil {
		return err
	}

	metrics.PaymentChargebacksTotal, err = m.registry.RegisterCounter(MetricOptions{
		Name:        "payment_chargebacks_total",
		Description: "Total number of payment chargebacks",
		Labels:      []string{"gateway", "currency", "reason"},
	})
	if err != nil {
		return err
	}

	metrics.PaymentFraudDetectedTotal, err = m.registry.RegisterCounter(MetricOptions{
		Name:        "payment_fraud_detected_total",
		Description: "Total number of fraud detections",
		Labels:      []string{"gateway", "fraud_type", "action"},
	})
	if err != nil {
		return err
	}

	// Initialize Authentication metrics
	metrics.AuthAttemptsTotal, err = m.registry.RegisterCounter(MetricOptions{
		Name:        "auth_attempts_total",
		Description: "Total number of authentication attempts",
		Labels:      []string{"method", "result"},
	})
	if err != nil {
		return err
	}

	metrics.AuthSuccessTotal, err = m.registry.RegisterCounter(MetricOptions{
		Name:        "auth_success_total",
		Description: "Total number of successful authentications",
		Labels:      []string{"method"},
	})
	if err != nil {
		return err
	}

	metrics.AuthFailuresTotal, err = m.registry.RegisterCounter(MetricOptions{
		Name:        "auth_failures_total",
		Description: "Total number of authentication failures",
		Labels:      []string{"method", "reason"},
	})
	if err != nil {
		return err
	}

	metrics.AuthTokensActive, err = m.registry.RegisterGauge(MetricOptions{
		Name:        "auth_tokens_active",
		Description: "Number of active authentication tokens",
		Labels:      []string{"type"},
	})
	if err != nil {
		return err
	}

	metrics.AuthSessionDuration, err = m.registry.RegisterHistogram(MetricOptions{
		Name:        "auth_session_duration_seconds",
		Description: "Authentication session duration in seconds",
		Labels:      []string{"method"},
		Buckets:     []float64{60, 300, 900, 1800, 3600, 7200, 14400, 28800, 86400},
	})
	if err != nil {
		return err
	}

	metrics.AuthBruteForceAttacks, err = m.registry.RegisterCounter(MetricOptions{
		Name:        "auth_brute_force_attacks_total",
		Description: "Total number of brute force attacks detected",
		Labels:      []string{"source_ip", "target_user"},
	})
	if err != nil {
		return err
	}

	// Initialize User Session metrics
	metrics.UserSessionsActive, err = m.registry.RegisterGauge(MetricOptions{
		Name:        "user_sessions_active",
		Description: "Number of active user sessions",
		Labels:      []string{},
	})
	if err != nil {
		return err
	}

	m.metrics = metrics
	m.initialized = true
	return nil
}

// GetMetrics returns the application metrics
func (m *MetricsManager) GetMetrics() *ApplicationMetrics {
	return m.metrics
}

// Start starts the metrics manager
func (m *MetricsManager) Start(ctx context.Context) error {
	m.mu.RLock()
	alreadyInitialized := m.initialized
	m.mu.RUnlock()

	if !alreadyInitialized {
		if err := m.Initialize(); err != nil {
			return err
		}
	}

	return m.provider.Start(ctx)
}

// Stop stops the metrics manager
func (m *MetricsManager) Stop(ctx context.Context) error {
	return m.provider.Stop(ctx)
}

// Health returns the health status of the metrics manager
func (m *MetricsManager) Health() error {
	return m.provider.Health()
}

// RecordHTTPRequest records HTTP request metrics
func (m *MetricsManager) RecordHTTPRequest(method, endpoint, statusCode string, duration time.Duration, requestSize, responseSize int64) {
	labels := Labels{
		"method":      method,
		"endpoint":    endpoint,
		"status_code": statusCode,
	}

	m.metrics.HTTPRequestsTotal.Inc(labels)
	m.metrics.HTTPRequestDuration.Observe(duration.Seconds(), labels)
	m.metrics.HTTPRequestSize.Observe(float64(requestSize), Labels{"method": method, "endpoint": endpoint})
	m.metrics.HTTPResponseSize.Observe(float64(responseSize), labels)
}

// RecordPaymentRequest records payment request metrics
func (m *MetricsManager) RecordPaymentRequest(gateway, method, currency, status string, amount float64, duration time.Duration) {
	requestLabels := Labels{
		"gateway":  gateway,
		"method":   method,
		"currency": currency,
	}

	processingLabels := Labels{
		"gateway": gateway,
		"method":  method,
		"status":  status,
	}

	amountLabels := Labels{
		"gateway":  gateway,
		"currency": currency,
		"status":   status,
	}

	m.metrics.PaymentRequestsTotal.Inc(requestLabels)
	m.metrics.PaymentProcessingDuration.Observe(duration.Seconds(), processingLabels)
	m.metrics.PaymentAmountTotal.Add(amount, amountLabels)

	if status == "success" {
		m.metrics.PaymentSuccessTotal.Inc(requestLabels)
	} else {
		failureLabels := Labels{
			"gateway":    gateway,
			"method":     method,
			"currency":   currency,
			"error_code": status,
		}
		m.metrics.PaymentFailuresTotal.Inc(failureLabels)
	}
}

// RecordAuthAttempt records authentication attempt metrics
func (m *MetricsManager) RecordAuthAttempt(method, result, reason string) {
	attemptLabels := Labels{
		"method": method,
		"result": result,
	}

	m.metrics.AuthAttemptsTotal.Inc(attemptLabels)

	if result == "success" {
		m.metrics.AuthSuccessTotal.Inc(Labels{"method": method})
	} else {
		failureLabels := Labels{
			"method": method,
			"reason": reason,
		}
		m.metrics.AuthFailuresTotal.Inc(failureLabels)
	}
}

// RecordDBOperation records database operation metrics
func (m *MetricsManager) RecordDBOperation(database, operation, table, status string, duration time.Duration) {
	queryLabels := Labels{
		"database":  database,
		"operation": operation,
		"table":     table,
	}

	m.metrics.DBQueryDuration.Observe(duration.Seconds(), queryLabels)

	if status != "success" {
		errorLabels := Labels{
			"database":   database,
			"operation":  operation,
			"error_type": status,
		}
		m.metrics.DBErrorsTotal.Inc(errorLabels)
	}
}

// UpdateActiveConnections updates active connection metrics
func (m *MetricsManager) UpdateActiveConnections(httpConnections int, dbConnections map[string]int) {
	m.metrics.HTTPActiveConnections.Set(float64(httpConnections), Labels{})

	for database, count := range dbConnections {
		m.metrics.DBConnectionsActive.Set(float64(count), Labels{"database": database})
	}
}

// RecordFraudDetection records fraud detection metrics
func (m *MetricsManager) RecordFraudDetection(gateway, fraudType, action string) {
	labels := Labels{
		"gateway":    gateway,
		"fraud_type": fraudType,
		"action":     action,
	}

	m.metrics.PaymentFraudDetectedTotal.Inc(labels)
}

// RecordBruteForceAttack records brute force attack metrics
func (m *MetricsManager) RecordBruteForceAttack(sourceIP, targetUser string) {
	labels := Labels{
		"source_ip":   sourceIP,
		"target_user": targetUser,
	}

	m.metrics.AuthBruteForceAttacks.Inc(labels)
}

// IncrementAuthenticationSuccesses increments successful authentication counter
func (m *MetricsManager) IncrementAuthenticationSuccesses() {
	if m == nil || m.metrics == nil {
		return
	}
	m.metrics.AuthSuccessTotal.Inc(Labels{"method": "password"})
}

// IncrementAuthenticationFailures increments failed authentication counter
func (m *MetricsManager) IncrementAuthenticationFailures(reason string) {
	if m == nil || m.metrics == nil {
		return
	}
	labels := Labels{
		"method": "password",
		"reason": reason,
	}
	m.metrics.AuthFailuresTotal.Inc(labels)
}

// RecordAuthenticationDuration records authentication duration
func (m *MetricsManager) RecordAuthenticationDuration(duration time.Duration) {
	if m == nil || m.metrics == nil {
		return
	}
	labels := Labels{"method": "password"}
	m.metrics.AuthSessionDuration.Observe(duration.Seconds(), labels)
}

// RecordActiveSession records an active session
func (m *MetricsManager) RecordActiveSession(userID interface{}, sessionID interface{}) {
	if m == nil || m.metrics == nil {
		return
	}
	m.metrics.AuthTokensActive.Inc(Labels{"type": "access"})
	m.metrics.UserSessionsActive.Inc(Labels{})
}

// Ensure MetricsManager implements Metrics interface
var _ Metrics = (*MetricsManager)(nil)

// DefaultBuckets provides default histogram buckets for different metric types
var DefaultBuckets = struct {
	HTTPDuration    []float64
	PaymentDuration []float64
	DBDuration      []float64
	RequestSize     []float64
	ResponseSize    []float64
	SessionDuration []float64
}{
	HTTPDuration:    []float64{0.001, 0.005, 0.01, 0.025, 0.05, 0.1, 0.25, 0.5, 1, 2.5, 5, 10},
	PaymentDuration: []float64{0.1, 0.25, 0.5, 1, 2.5, 5, 10, 25, 50},
	DBDuration:      []float64{0.001, 0.005, 0.01, 0.025, 0.05, 0.1, 0.25, 0.5, 1, 2.5, 5},
	RequestSize:     []float64{100, 1000, 10000, 100000, 1000000, 10000000},
	ResponseSize:    []float64{100, 1000, 10000, 100000, 1000000, 10000000},
	SessionDuration: []float64{60, 300, 900, 1800, 3600, 7200, 14400, 28800, 86400},
}

// DefaultQuantiles provides default summary quantiles
var DefaultQuantiles = map[float64]float64{
	0.5:  0.05,
	0.9:  0.01,
	0.95: 0.005,
	0.99: 0.001,
}
