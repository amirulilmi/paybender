package metrics

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/prometheus/client_golang/prometheus/push"
	dto "github.com/prometheus/client_model/go"
)

// PrometheusProvider implements MetricsProvider for Prometheus
type PrometheusProvider struct {
	registry *PrometheusRegistry
	config   *MetricsConfig
	server   *http.Server
	pusher   *push.Pusher
	mu       sync.RWMutex
	started  bool
}

// NewPrometheusProvider creates a new Prometheus metrics provider
func NewPrometheusProvider(config *MetricsConfig) *PrometheusProvider {
	registry := NewPrometheusRegistry(config)

	provider := &PrometheusProvider{
		registry: registry,
		config:   config,
	}

	// Setup push gateway if enabled
	if config.PushGateway.Enabled {
		provider.setupPushGateway()
	}

	return provider
}

// GetRegistry returns the Prometheus registry
func (p *PrometheusProvider) GetRegistry() Registry {
	return p.registry
}

// Start starts the Prometheus metrics provider
func (p *PrometheusProvider) Start(ctx context.Context) error {
	p.mu.Lock()
	defer p.mu.Unlock()

	if p.started {
		return fmt.Errorf("prometheus provider already started")
	}

	// Start HTTP server for metrics exposition
	if err := p.startHTTPServer(); err != nil {
		return fmt.Errorf("failed to start HTTP server: %w", err)
	}

	// Start push gateway if enabled
	if p.config.PushGateway.Enabled {
		go p.startPushGateway(ctx)
	}

	p.started = true
	return nil
}

// Stop stops the Prometheus metrics provider
func (p *PrometheusProvider) Stop(ctx context.Context) error {
	p.mu.Lock()
	defer p.mu.Unlock()

	if !p.started {
		return nil
	}

	var errs []error

	// Stop HTTP server
	if p.server != nil {
		if err := p.server.Shutdown(ctx); err != nil {
			errs = append(errs, fmt.Errorf("failed to shutdown HTTP server: %w", err))
		}
	}

	p.started = false

	if len(errs) > 0 {
		return fmt.Errorf("errors during shutdown: %v", errs)
	}

	return nil
}

// Health returns the health status of the Prometheus provider
func (p *PrometheusProvider) Health() error {
	p.mu.RLock()
	defer p.mu.RUnlock()

	if !p.started {
		return fmt.Errorf("prometheus provider not started")
	}

	return nil
}

// startHTTPServer starts the HTTP server for metrics exposition
func (p *PrometheusProvider) startHTTPServer() error {
	addr := fmt.Sprintf("%s:%d", p.config.Address, p.config.Port)

	mux := http.NewServeMux()
	mux.Handle(p.config.Path, promhttp.HandlerFor(
		p.registry.promRegistry,
		promhttp.HandlerOpts{
			EnableOpenMetrics: true,
			Timeout:           p.config.Timeout,
		},
	))

	// Add health check endpoint
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})

	// Add ready check endpoint
	mux.HandleFunc("/ready", func(w http.ResponseWriter, r *http.Request) {
		if err := p.Health(); err != nil {
			http.Error(w, err.Error(), http.StatusServiceUnavailable)
			return
		}
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("Ready"))
	})

	p.server = &http.Server{
		Addr:         addr,
		Handler:      mux,
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	go func() {
		if err := p.server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			// Log error in production, you might want to use a proper logger
			fmt.Printf("HTTP server error: %v\n", err)
		}
	}()

	return nil
}

// setupPushGateway sets up the push gateway
func (p *PrometheusProvider) setupPushGateway() {
	p.pusher = push.New(p.config.PushGateway.URL, p.config.PushGateway.Job).
		Gatherer(p.registry.promRegistry).
		Grouping("instance", p.config.PushGateway.Instance)

	// Add additional labels
	for key, value := range p.config.PushGateway.Labels {
		p.pusher = p.pusher.Grouping(key, value)
	}
}

// startPushGateway starts the push gateway routine
func (p *PrometheusProvider) startPushGateway(ctx context.Context) {
	ticker := time.NewTicker(p.config.PushGateway.Interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			ctx, cancel := context.WithTimeout(ctx, p.config.PushGateway.Timeout)
			if err := p.pusher.PushContext(ctx); err != nil {
				// Log error in production, you might want to use a proper logger
				fmt.Printf("Push gateway error: %v\n", err)
			}
			cancel()
		}
	}
}

// PrometheusRegistry implements Registry for Prometheus
type PrometheusRegistry struct {
	promRegistry *prometheus.Registry
	config       *MetricsConfig
	metrics      map[string]interface{}
	mu           sync.RWMutex
}

// NewPrometheusRegistry creates a new Prometheus registry
func NewPrometheusRegistry(config *MetricsConfig) *PrometheusRegistry {
	registry := prometheus.NewRegistry()

	// Register default collectors if needed
	registry.MustRegister(prometheus.NewGoCollector())
	registry.MustRegister(prometheus.NewProcessCollector(prometheus.ProcessCollectorOpts{}))

	return &PrometheusRegistry{
		promRegistry: registry,
		config:       config,
		metrics:      make(map[string]interface{}),
	}
}

// RegisterCounter registers a new counter metric
func (r *PrometheusRegistry) RegisterCounter(opts MetricOptions) (Counter, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.metrics[opts.Name]; exists {
		return nil, fmt.Errorf("metric %s already exists", opts.Name)
	}

	counter := prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Namespace:   r.config.Namespace,
			Subsystem:   r.config.Subsystem,
			Name:        opts.Name,
			Help:        opts.Description,
			ConstLabels: r.config.Labels,
		},
		opts.Labels,
	)

	if err := r.promRegistry.Register(counter); err != nil {
		return nil, fmt.Errorf("failed to register counter: %w", err)
	}

	promCounter := &PrometheusCounter{counter: counter}
	r.metrics[opts.Name] = promCounter

	return promCounter, nil
}

// RegisterGauge registers a new gauge metric
func (r *PrometheusRegistry) RegisterGauge(opts MetricOptions) (Gauge, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.metrics[opts.Name]; exists {
		return nil, fmt.Errorf("metric %s already exists", opts.Name)
	}

	gauge := prometheus.NewGaugeVec(
		prometheus.GaugeOpts{
			Namespace:   r.config.Namespace,
			Subsystem:   r.config.Subsystem,
			Name:        opts.Name,
			Help:        opts.Description,
			ConstLabels: r.config.Labels,
		},
		opts.Labels,
	)

	if err := r.promRegistry.Register(gauge); err != nil {
		return nil, fmt.Errorf("failed to register gauge: %w", err)
	}

	promGauge := &PrometheusGauge{gauge: gauge}
	r.metrics[opts.Name] = promGauge

	return promGauge, nil
}

// RegisterHistogram registers a new histogram metric
func (r *PrometheusRegistry) RegisterHistogram(opts MetricOptions) (Histogram, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.metrics[opts.Name]; exists {
		return nil, fmt.Errorf("metric %s already exists", opts.Name)
	}

	buckets := opts.Buckets
	if len(buckets) == 0 {
		buckets = prometheus.DefBuckets
	}

	histogram := prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Namespace:   r.config.Namespace,
			Subsystem:   r.config.Subsystem,
			Name:        opts.Name,
			Help:        opts.Description,
			ConstLabels: r.config.Labels,
			Buckets:     buckets,
		},
		opts.Labels,
	)

	if err := r.promRegistry.Register(histogram); err != nil {
		return nil, fmt.Errorf("failed to register histogram: %w", err)
	}

	promHistogram := &PrometheusHistogram{
		histogram: histogram,
		registry:  r,
		name:      opts.Name,
	}
	r.metrics[opts.Name] = promHistogram

	return promHistogram, nil
}

// RegisterSummary registers a new summary metric
func (r *PrometheusRegistry) RegisterSummary(opts MetricOptions) (Summary, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.metrics[opts.Name]; exists {
		return nil, fmt.Errorf("metric %s already exists", opts.Name)
	}

	objectives := opts.Objectives
	if len(objectives) == 0 {
		objectives = DefaultQuantiles
	}

	summary := prometheus.NewSummaryVec(
		prometheus.SummaryOpts{
			Namespace:   r.config.Namespace,
			Subsystem:   r.config.Subsystem,
			Name:        opts.Name,
			Help:        opts.Description,
			ConstLabels: r.config.Labels,
			Objectives:  objectives,
		},
		opts.Labels,
	)

	if err := r.promRegistry.Register(summary); err != nil {
		return nil, fmt.Errorf("failed to register summary: %w", err)
	}

	promSummary := &PrometheusSummary{
		summary:  summary,
		registry: r,
		name:     opts.Name,
	}
	r.metrics[opts.Name] = promSummary

	return promSummary, nil
}

// RegisterTimer registers a new timer metric (implemented as histogram)
func (r *PrometheusRegistry) RegisterTimer(opts MetricOptions) (Timer, error) {
	histogram, err := r.RegisterHistogram(opts)
	if err != nil {
		return nil, err
	}

	return &PrometheusTimer{histogram: histogram}, nil
}

// GetCounter retrieves a counter metric by name
func (r *PrometheusRegistry) GetCounter(name string) (Counter, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	metric, exists := r.metrics[name]
	if !exists {
		return nil, fmt.Errorf("counter %s not found", name)
	}

	counter, ok := metric.(*PrometheusCounter)
	if !ok {
		return nil, fmt.Errorf("metric %s is not a counter", name)
	}

	return counter, nil
}

// GetGauge retrieves a gauge metric by name
func (r *PrometheusRegistry) GetGauge(name string) (Gauge, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	metric, exists := r.metrics[name]
	if !exists {
		return nil, fmt.Errorf("gauge %s not found", name)
	}

	gauge, ok := metric.(*PrometheusGauge)
	if !ok {
		return nil, fmt.Errorf("metric %s is not a gauge", name)
	}

	return gauge, nil
}

// GetHistogram retrieves a histogram metric by name
func (r *PrometheusRegistry) GetHistogram(name string) (Histogram, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	metric, exists := r.metrics[name]
	if !exists {
		return nil, fmt.Errorf("histogram %s not found", name)
	}

	histogram, ok := metric.(*PrometheusHistogram)
	if !ok {
		return nil, fmt.Errorf("metric %s is not a histogram", name)
	}

	return histogram, nil
}

// GetSummary retrieves a summary metric by name
func (r *PrometheusRegistry) GetSummary(name string) (Summary, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	metric, exists := r.metrics[name]
	if !exists {
		return nil, fmt.Errorf("summary %s not found", name)
	}

	summary, ok := metric.(*PrometheusSummary)
	if !ok {
		return nil, fmt.Errorf("metric %s is not a summary", name)
	}

	return summary, nil
}

// GetTimer retrieves a timer metric by name
func (r *PrometheusRegistry) GetTimer(name string) (Timer, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	metric, exists := r.metrics[name]
	if !exists {
		return nil, fmt.Errorf("timer %s not found", name)
	}

	timer, ok := metric.(*PrometheusTimer)
	if !ok {
		return nil, fmt.Errorf("metric %s is not a timer", name)
	}

	return timer, nil
}

// Unregister removes a metric from the registry
func (r *PrometheusRegistry) Unregister(name string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	metric, exists := r.metrics[name]
	if !exists {
		return fmt.Errorf("metric %s not found", name)
	}

	// Unregister from Prometheus registry
	var collector prometheus.Collector
	switch m := metric.(type) {
	case *PrometheusCounter:
		collector = m.counter
	case *PrometheusGauge:
		collector = m.gauge
	case *PrometheusHistogram:
		collector = m.histogram
	case *PrometheusSummary:
		collector = m.summary
	case *PrometheusTimer:
		// Timer is implemented as histogram
		if hist, ok := m.histogram.(*PrometheusHistogram); ok {
			collector = hist.histogram
		}
	default:
		return fmt.Errorf("unknown metric type for %s", name)
	}

	if collector != nil {
		if !r.promRegistry.Unregister(collector) {
			return fmt.Errorf("failed to unregister metric %s", name)
		}
	}

	delete(r.metrics, name)
	return nil
}

// Clear removes all metrics from the registry
func (r *PrometheusRegistry) Clear() error {
	r.mu.Lock()
	defer r.mu.Unlock()

	// Create new registry
	r.promRegistry = prometheus.NewRegistry()
	r.metrics = make(map[string]interface{})

	// Re-register default collectors
	r.promRegistry.MustRegister(prometheus.NewGoCollector())
	r.promRegistry.MustRegister(prometheus.NewProcessCollector(prometheus.ProcessCollectorOpts{}))

	return nil
}

// Gather returns all metrics in a format suitable for exposition
func (r *PrometheusRegistry) Gather() ([]byte, error) {
	gatherer := prometheus.Gatherer(r.promRegistry)
	metricFamilies, err := gatherer.Gather()
	if err != nil {
		return nil, fmt.Errorf("failed to gather metrics: %w", err)
	}

	// Convert to exposition format
	var result []byte
	for _, mf := range metricFamilies {
		// In a real implementation, you would use prometheus exposition format
		// For now, we'll return a simple representation
		result = append(result, []byte(fmt.Sprintf("%s: %v\n", mf.GetName(), mf.GetMetric()))...)
	}

	return result, nil
}

// PrometheusCounter implements Counter for Prometheus
type PrometheusCounter struct {
	counter *prometheus.CounterVec
}

// Inc increments the counter by 1
func (c *PrometheusCounter) Inc(labels Labels) {
	c.counter.With(prometheus.Labels(labels)).Inc()
}

// Add adds the given value to the counter
func (c *PrometheusCounter) Add(value float64, labels Labels) {
	c.counter.With(prometheus.Labels(labels)).Add(value)
}

// Get returns the current value of the counter
func (c *PrometheusCounter) Get(labels Labels) float64 {
	metric := &dto.Metric{}
	c.counter.With(prometheus.Labels(labels)).Write(metric)
	return metric.GetCounter().GetValue()
}

// PrometheusGauge implements Gauge for Prometheus
type PrometheusGauge struct {
	gauge *prometheus.GaugeVec
}

// Set sets the gauge to the given value
func (g *PrometheusGauge) Set(value float64, labels Labels) {
	g.gauge.With(prometheus.Labels(labels)).Set(value)
}

// Inc increments the gauge by 1
func (g *PrometheusGauge) Inc(labels Labels) {
	g.gauge.With(prometheus.Labels(labels)).Inc()
}

// Dec decrements the gauge by 1
func (g *PrometheusGauge) Dec(labels Labels) {
	g.gauge.With(prometheus.Labels(labels)).Dec()
}

// Add adds the given value to the gauge
func (g *PrometheusGauge) Add(value float64, labels Labels) {
	g.gauge.With(prometheus.Labels(labels)).Add(value)
}

// Sub subtracts the given value from the gauge
func (g *PrometheusGauge) Sub(value float64, labels Labels) {
	g.gauge.With(prometheus.Labels(labels)).Sub(value)
}

// Get returns the current value of the gauge
func (g *PrometheusGauge) Get(labels Labels) float64 {
	metric := &dto.Metric{}
	g.gauge.With(prometheus.Labels(labels)).Write(metric)
	return metric.GetGauge().GetValue()
}

// PrometheusHistogram implements Histogram for Prometheus
type PrometheusHistogram struct {
	histogram *prometheus.HistogramVec
	registry  *PrometheusRegistry
	name      string
}

// Observe adds a single observation to the histogram
func (h *PrometheusHistogram) Observe(value float64, labels Labels) {
	h.histogram.With(prometheus.Labels(labels)).Observe(value)
}

// Time measures the time taken by a function
func (h *PrometheusHistogram) Time(labels Labels) func() {
	timer := prometheus.NewTimer(h.histogram.With(prometheus.Labels(labels)))
	return func() {
		timer.ObserveDuration()
	}
}

// GetCount returns the total number of observations
func (h *PrometheusHistogram) GetCount(labels Labels) uint64 {
	metricFamilies, err := h.registry.promRegistry.Gather()
	if err != nil {
		return 0
	}

	for _, mf := range metricFamilies {
		if mf.GetName() == h.getFullName() {
			for _, metric := range mf.GetMetric() {
				if h.labelsMatch(metric.GetLabel(), labels) {
					return metric.GetHistogram().GetSampleCount()
				}
			}
		}
	}
	return 0
}

// GetSum returns the sum of all observations
func (h *PrometheusHistogram) GetSum(labels Labels) float64 {
	metricFamilies, err := h.registry.promRegistry.Gather()
	if err != nil {
		return 0
	}

	for _, mf := range metricFamilies {
		if mf.GetName() == h.getFullName() {
			for _, metric := range mf.GetMetric() {
				if h.labelsMatch(metric.GetLabel(), labels) {
					return metric.GetHistogram().GetSampleSum()
				}
			}
		}
	}
	return 0
}

// Write returns the sum of all observations (for compatibility)
func (h *PrometheusHistogram) Write(labels Labels) (float64, error) {
	metricFamilies, err := h.registry.promRegistry.Gather()
	if err != nil {
		return 0, err
	}

	for _, mf := range metricFamilies {
		if mf.GetName() == h.getFullName() {
			for _, metric := range mf.GetMetric() {
				if h.labelsMatch(metric.GetLabel(), labels) {
					return metric.GetHistogram().GetSampleSum(), nil
				}
			}
		}
	}
	return 0, fmt.Errorf("metric not found")
}

// Read returns the sum of all observations (for compatibility)
func (h *PrometheusHistogram) Read(labels Labels) (float64, error) {
	return h.Write(labels)
}

// getFullName returns the full metric name with namespace and subsystem
func (h *PrometheusHistogram) getFullName() string {
	parts := []string{}
	if h.registry.config.Namespace != "" {
		parts = append(parts, h.registry.config.Namespace)
	}
	if h.registry.config.Subsystem != "" {
		parts = append(parts, h.registry.config.Subsystem)
	}
	parts = append(parts, h.name)
	return strings.Join(parts, "_")
}

// labelsMatch checks if metric labels match the provided labels
func (h *PrometheusHistogram) labelsMatch(metricLabels []*dto.LabelPair, labels Labels) bool {
	for _, labelPair := range metricLabels {
		value, exists := labels[labelPair.GetName()]
		if !exists || value != labelPair.GetValue() {
			return false
		}
	}
	return true
}

// PrometheusSummary implements Summary for Prometheus
type PrometheusSummary struct {
	summary  *prometheus.SummaryVec
	registry *PrometheusRegistry
	name     string
}

// Observe adds a single observation to the summary
func (s *PrometheusSummary) Observe(value float64, labels Labels) {
	s.summary.With(prometheus.Labels(labels)).Observe(value)
}

// Time measures the time taken by a function
func (s *PrometheusSummary) Time(labels Labels) func() {
	timer := prometheus.NewTimer(s.summary.With(prometheus.Labels(labels)))
	return func() {
		timer.ObserveDuration()
	}
}

// GetCount returns the total number of observations
func (s *PrometheusSummary) GetCount(labels Labels) uint64 {
	metricFamilies, err := s.registry.promRegistry.Gather()
	if err != nil {
		return 0
	}

	for _, mf := range metricFamilies {
		if mf.GetName() == s.getFullName() {
			for _, metric := range mf.GetMetric() {
				if s.labelsMatch(metric.GetLabel(), labels) {
					return metric.GetSummary().GetSampleCount()
				}
			}
		}
	}
	return 0
}

// GetSum returns the sum of all observations
func (s *PrometheusSummary) GetSum(labels Labels) float64 {
	metricFamilies, err := s.registry.promRegistry.Gather()
	if err != nil {
		return 0
	}

	for _, mf := range metricFamilies {
		if mf.GetName() == s.getFullName() {
			for _, metric := range mf.GetMetric() {
				if s.labelsMatch(metric.GetLabel(), labels) {
					return metric.GetSummary().GetSampleSum()
				}
			}
		}
	}
	return 0
}

// GetQuantile returns the value at the given quantile
func (s *PrometheusSummary) GetQuantile(quantile float64, labels Labels) float64 {
	metricFamilies, err := s.registry.promRegistry.Gather()
	if err != nil {
		return 0
	}

	for _, mf := range metricFamilies {
		if mf.GetName() == s.getFullName() {
			for _, metric := range mf.GetMetric() {
				if s.labelsMatch(metric.GetLabel(), labels) {
					for _, q := range metric.GetSummary().GetQuantile() {
						if q.GetQuantile() == quantile {
							return q.GetValue()
						}
					}
				}
			}
		}
	}
	return 0
}

// Write returns the sum of all observations (for compatibility)
func (s *PrometheusSummary) Write(labels Labels) (float64, error) {
	metricFamilies, err := s.registry.promRegistry.Gather()
	if err != nil {
		return 0, err
	}

	for _, mf := range metricFamilies {
		if mf.GetName() == s.getFullName() {
			for _, metric := range mf.GetMetric() {
				if s.labelsMatch(metric.GetLabel(), labels) {
					return metric.GetSummary().GetSampleSum(), nil
				}
			}
		}
	}
	return 0, fmt.Errorf("metric not found")
}

// Read returns the sum of all observations (for compatibility)
func (s *PrometheusSummary) Read(labels Labels) (float64, error) {
	return s.Write(labels)
}

// Quantile returns the value at the given quantile (for compatibility)
func (s *PrometheusSummary) Quantile(labels Labels, quantile float64) (float64, error) {
	metricFamilies, err := s.registry.promRegistry.Gather()
	if err != nil {
		return 0, err
	}

	for _, mf := range metricFamilies {
		if mf.GetName() == s.getFullName() {
			for _, metric := range mf.GetMetric() {
				if s.labelsMatch(metric.GetLabel(), labels) {
					for _, q := range metric.GetSummary().GetQuantile() {
						if q.GetQuantile() == quantile {
							return q.GetValue(), nil
						}
					}
				}
			}
		}
	}
	return 0, fmt.Errorf("quantile %f not found", quantile)
}

// getFullName returns the full metric name with namespace and subsystem
func (s *PrometheusSummary) getFullName() string {
	parts := []string{}
	if s.registry.config.Namespace != "" {
		parts = append(parts, s.registry.config.Namespace)
	}
	if s.registry.config.Subsystem != "" {
		parts = append(parts, s.registry.config.Subsystem)
	}
	parts = append(parts, s.name)
	return strings.Join(parts, "_")
}

// labelsMatch checks if metric labels match the provided labels
func (s *PrometheusSummary) labelsMatch(metricLabels []*dto.LabelPair, labels Labels) bool {
	for _, labelPair := range metricLabels {
		value, exists := labels[labelPair.GetName()]
		if !exists || value != labelPair.GetValue() {
			return false
		}
	}
	return true
}

// PrometheusTimer implements Timer for Prometheus
type PrometheusTimer struct {
	histogram Histogram
}

// Start starts the timer and returns a function to stop it
func (t *PrometheusTimer) Start(labels Labels) func() {
	start := time.Now()
	return func() {
		duration := time.Since(start)
		t.histogram.Observe(duration.Seconds(), labels)
	}
}

// Record records a duration
func (t *PrometheusTimer) Record(duration time.Duration, labels Labels) {
	t.histogram.Observe(duration.Seconds(), labels)
}

// Time measures the time taken by a function
func (t *PrometheusTimer) Time(labels Labels) func() {
	return t.histogram.Time(labels)
}

// DefaultPrometheusConfig returns a default Prometheus configuration
func DefaultPrometheusConfig() *MetricsConfig {
	return &MetricsConfig{
		Enabled:   true,
		Provider:  "prometheus",
		Address:   "0.0.0.0",
		Port:      9090,
		Path:      "/metrics",
		Namespace: "payment_gateway",
		Subsystem: "api",
		Labels: map[string]string{
			"service": "payment-gateway",
			"version": "1.0.0",
		},
		PushGateway: PushGatewayConfig{
			Enabled:  false,
			URL:      "http://localhost:9091",
			Job:      "payment-gateway",
			Instance: "localhost:8080",
			Interval: 15 * time.Second,
			Timeout:  5 * time.Second,
		},
		CollectionInterval: 15 * time.Second,
		RetentionPeriod:    24 * time.Hour,
		BatchSize:          1000,
		Timeout:            30 * time.Second,
	}
}
