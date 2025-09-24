package tracer

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
)

// JaegerConfig represents the configuration for Jaeger tracer
type JaegerConfig struct {
	ServiceName     string
	ServiceVersion  string
	Environment     string
	AgentEndpoint   string
	CollectorURL    string
	SamplingRate    float64
	MaxTagLength    int
	FlushInterval   time.Duration
	QueueSize       int
	BatchSize       int
	Timeout         time.Duration
	Tags            map[string]string
	Disabled        bool
	LogSpans        bool
	Reporter        SpanReporter
	Sampler         Sampler
}

// DefaultJaegerConfig returns a default Jaeger configuration
func DefaultJaegerConfig() *JaegerConfig {
	return &JaegerConfig{
		ServiceName:   "payment-gateway",
		ServiceVersion: "1.0.0",
		Environment:   "development",
		AgentEndpoint: "localhost:6831",
		CollectorURL:  "http://localhost:14268/api/traces",
		SamplingRate:  1.0,
		MaxTagLength:  1024,
		FlushInterval: 1 * time.Second,
		QueueSize:     1000,
		BatchSize:     100,
		Timeout:       5 * time.Second,
		Tags:          make(map[string]string),
		Disabled:      false,
		LogSpans:      false,
	}
}

// SpanReporter represents a span reporter interface
type SpanReporter interface {
	// Report reports a span
	Report(span *JaegerSpan)
	// Close closes the reporter
	Close() error
	// Flush flushes any pending spans
	Flush() error
}

// JaegerTracerProvider represents a Jaeger tracer provider
type JaegerTracerProvider struct {
	config   *JaegerConfig
	reporter SpanReporter
	sampler  Sampler
	mu       sync.RWMutex
	closed   bool
}

// NewJaegerTracerProvider creates a new Jaeger tracer provider
func NewJaegerTracerProvider(config *JaegerConfig) (*JaegerTracerProvider, error) {
	if config == nil {
		config = DefaultJaegerConfig()
	}
	
	// Create reporter
	var reporter SpanReporter
	var err error
	
	if config.Reporter != nil {
		reporter = config.Reporter
	} else {
		reporter, err = NewHTTPReporter(config)
		if err != nil {
			return nil, fmt.Errorf("failed to create reporter: %w", err)
		}
	}
	
	// Create sampler
	var sampler Sampler
	if config.Sampler != nil {
		sampler = config.Sampler
	} else {
		sampler = NewProbabilisticSampler(config.SamplingRate)
	}
	
	return &JaegerTracerProvider{
		config:   config,
		reporter: reporter,
		sampler:  sampler,
	}, nil
}

// Tracer returns a tracer with the given name and options
func (tp *JaegerTracerProvider) Tracer(name string, options ...TracerOption) Tracer {
	tp.mu.RLock()
	defer tp.mu.RUnlock()
	
	if tp.closed {
		return &NoOpTracer{}
	}
	
	config := &TracerConfig{}
	for _, option := range options {
		option.apply(config)
	}
	
	return &JaegerTracer{
		serviceName: tp.config.ServiceName,
		reporter:    tp.reporter,
		sampler:     tp.sampler,
		config:      tp.config,
		tracerName:  name,
		tracerConfig: config,
	}
}

// Shutdown shuts down the tracer provider
func (tp *JaegerTracerProvider) Shutdown(ctx context.Context) error {
	tp.mu.Lock()
	defer tp.mu.Unlock()
	
	if tp.closed {
		return nil
	}
	
	tp.closed = true
	
	if tp.reporter != nil {
		return tp.reporter.Close()
	}
	
	return nil
}

// ForceFlush forces a flush of all pending spans
func (tp *JaegerTracerProvider) ForceFlush(ctx context.Context) error {
	tp.mu.RLock()
	defer tp.mu.RUnlock()
	
	if tp.closed || tp.reporter == nil {
		return nil
	}
	
	return tp.reporter.Flush()
}

// Close implements io.Closer interface
func (tp *JaegerTracerProvider) Close() error {
	return tp.Shutdown(context.Background())
}

// JaegerTracer represents a Jaeger tracer implementation
type JaegerTracer struct {
	serviceName  string
	reporter     SpanReporter
	sampler      Sampler
	config       *JaegerConfig
	tracerName   string
	tracerConfig *TracerConfig
}

// Start starts a new span
func (t *JaegerTracer) Start(ctx context.Context, operationName string, options ...SpanStartOption) (context.Context, Span) {
	if t.config.Disabled {
		return ctx, &NoOpSpan{}
	}
	
	config := &SpanStartConfig{
		SpanKind: SpanKindInternal,
	}
	
	for _, option := range options {
		option.apply(config)
	}
	
	// Get parent span context if exists
	var parentSpanContext SpanContext
	if parentSpan := SpanFromContext(ctx); parentSpan != nil {
		parentSpanContext = parentSpan.SpanContext()
	}
	
	// Generate trace and span IDs
	traceID := t.generateTraceID(parentSpanContext)
	spanID := t.generateSpanID()
	
	// Create span context
	spanContext := &JaegerSpanContext{
		traceID:    traceID,
		spanID:     spanID,
		traceFlags: 0x01, // sampled
		traceState: "",
		sampled:    true,
		remote:     false,
	}
	
	// Check sampling decision
	samplingResult := t.sampler.ShouldSample(ctx, traceID, operationName, config.SpanKind, config.Attributes, config.Links)
	spanContext.sampled = samplingResult.Decision == SamplingDecisionRecordAndSample
	
	// Create span
	span := &JaegerSpan{
		spanContext:   spanContext,
		operationName: operationName,
		startTime:     time.Now(),
		spanKind:      config.SpanKind,
		attributes:    make(map[string]interface{}),
		events:        make([]Event, 0),
		links:         config.Links,
		status:        SpanStatusUnset,
		reporter:      t.reporter,
		serviceName:   t.serviceName,
		logSpans:      t.config.LogSpans,
	}
	
	// Set parent span ID if exists
	if parentSpanContext != nil {
		span.parentSpanID = parentSpanContext.SpanID()
	}
	
	// Set initial attributes
	for _, attr := range config.Attributes {
		span.attributes[attr.Key] = attr.Value
	}
	
	// Add sampling attributes
	for _, attr := range samplingResult.Attributes {
		span.attributes[attr.Key] = attr.Value
	}
	
	// Set service attributes
	span.attributes[ServiceNameKey] = t.serviceName
	if t.config.ServiceVersion != "" {
		span.attributes[ServiceVersionKey] = t.config.ServiceVersion
	}
	if t.config.Environment != "" {
		span.attributes["environment"] = t.config.Environment
	}
	
	// Add custom tags
	for key, value := range t.config.Tags {
		span.attributes[key] = value
	}
	
	ctx = ContextWithSpan(ctx, span)
	return ctx, span
}

// StartSpan starts a new span (for compatibility)
func (t *JaegerTracer) StartSpan(operationName string, options ...SpanStartOption) Span {
	_, span := t.Start(context.Background(), operationName, options...)
	return span
}

// StartSpanFromContext starts a new span from context (for compatibility)
func (t *JaegerTracer) StartSpanFromContext(ctx context.Context, operationName string, options ...SpanStartOption) (Span, context.Context) {
	newCtx, span := t.Start(ctx, operationName, options...)
	return span, newCtx
}

// Extract extracts span context from carrier
func (t *JaegerTracer) Extract(format interface{}, carrier interface{}) (SpanContext, error) {
	switch format {
	case HTTPHeadersFormat:
		if httpCarrier, ok := carrier.(HTTPCarrier); ok {
			return t.extractFromHTTPHeaders(httpCarrier)
		}
	case TextMapFormat:
		if textMapCarrier, ok := carrier.(TextMapCarrier); ok {
			return t.extractFromTextMap(textMapCarrier)
		}
	}
	return nil, fmt.Errorf("unsupported format or carrier type")
}

// Inject injects span context into carrier
func (t *JaegerTracer) Inject(spanContext SpanContext, format interface{}, carrier interface{}) error {
	switch format {
	case HTTPHeadersFormat:
		if httpCarrier, ok := carrier.(HTTPCarrier); ok {
			return t.injectToHTTPHeaders(spanContext, httpCarrier)
		}
	case TextMapFormat:
		if textMapCarrier, ok := carrier.(TextMapCarrier); ok {
			return t.injectToTextMap(spanContext, textMapCarrier)
		}
	}
	return fmt.Errorf("unsupported format or carrier type")
}

// Close closes the tracer
func (t *JaegerTracer) Close() error {
	if t.reporter != nil {
		return t.reporter.Close()
	}
	return nil
}

// generateTraceID generates a new trace ID
func (t *JaegerTracer) generateTraceID(parentSpanContext SpanContext) string {
	if parentSpanContext != nil && parentSpanContext.IsValid() {
		return parentSpanContext.TraceID()
	}
	
	bytes := make([]byte, 16)
	_, _ = rand.Read(bytes)
	return hex.EncodeToString(bytes)
}

// generateSpanID generates a new span ID
func (t *JaegerTracer) generateSpanID() string {
	bytes := make([]byte, 8)
	_, _ = rand.Read(bytes)
	return hex.EncodeToString(bytes)
}

// extractFromHTTPHeaders extracts span context from HTTP headers
func (t *JaegerTracer) extractFromHTTPHeaders(carrier HTTPCarrier) (SpanContext, error) {
	// Jaeger trace header format: {trace-id}:{span-id}:{parent-span-id}:{flags}
	uberTraceID := carrier.Get("uber-trace-id")
	if uberTraceID == "" {
		return nil, fmt.Errorf("no trace header found")
	}
	
	parts := strings.Split(uberTraceID, ":")
	if len(parts) != 4 {
		return nil, fmt.Errorf("invalid trace header format")
	}
	
	traceID := parts[0]
	spanID := parts[1]
	flags, err := strconv.ParseUint(parts[3], 16, 8)
	if err != nil {
		return nil, fmt.Errorf("invalid flags: %w", err)
	}
	
	return &JaegerSpanContext{
		traceID:    traceID,
		spanID:     spanID,
		traceFlags: byte(flags),
		traceState: "",
		sampled:    flags&0x01 != 0,
		remote:     true,
	}, nil
}

// extractFromTextMap extracts span context from text map
func (t *JaegerTracer) extractFromTextMap(carrier TextMapCarrier) (SpanContext, error) {
	uberTraceID := carrier.Get("uber-trace-id")
	if uberTraceID == "" {
		return nil, fmt.Errorf("no trace header found")
	}
	
	parts := strings.Split(uberTraceID, ":")
	if len(parts) != 4 {
		return nil, fmt.Errorf("invalid trace header format")
	}
	
	traceID := parts[0]
	spanID := parts[1]
	flags, err := strconv.ParseUint(parts[3], 16, 8)
	if err != nil {
		return nil, fmt.Errorf("invalid flags: %w", err)
	}
	
	return &JaegerSpanContext{
		traceID:    traceID,
		spanID:     spanID,
		traceFlags: byte(flags),
		traceState: "",
		sampled:    flags&0x01 != 0,
		remote:     true,
	}, nil
}

// injectToHTTPHeaders injects span context to HTTP headers
func (t *JaegerTracer) injectToHTTPHeaders(spanContext SpanContext, carrier HTTPCarrier) error {
	if !spanContext.IsValid() {
		return fmt.Errorf("invalid span context")
	}
	
	// Jaeger trace header format: {trace-id}:{span-id}:{parent-span-id}:{flags}
	uberTraceID := fmt.Sprintf("%s:%s:0:%02x",
		spanContext.TraceID(),
		spanContext.SpanID(),
		spanContext.TraceFlags(),
	)
	
	carrier.Set("uber-trace-id", uberTraceID)
	return nil
}

// injectToTextMap injects span context to text map
func (t *JaegerTracer) injectToTextMap(spanContext SpanContext, carrier TextMapCarrier) error {
	if !spanContext.IsValid() {
		return fmt.Errorf("invalid span context")
	}
	
	// Jaeger trace header format: {trace-id}:{span-id}:{parent-span-id}:{flags}
	uberTraceID := fmt.Sprintf("%s:%s:0:%02x",
		spanContext.TraceID(),
		spanContext.SpanID(),
		spanContext.TraceFlags(),
	)
	
	carrier.Set("uber-trace-id", uberTraceID)
	return nil
}

// JaegerSpanContext represents a Jaeger span context implementation
type JaegerSpanContext struct {
	traceID    string
	spanID     string
	traceFlags byte
	traceState string
	sampled    bool
	remote     bool
}

// TraceID returns the trace ID
func (sc *JaegerSpanContext) TraceID() string {
	return sc.traceID
}

// SpanID returns the span ID
func (sc *JaegerSpanContext) SpanID() string {
	return sc.spanID
}

// TraceFlags returns the trace flags
func (sc *JaegerSpanContext) TraceFlags() byte {
	return sc.traceFlags
}

// TraceState returns the trace state
func (sc *JaegerSpanContext) TraceState() string {
	return sc.traceState
}

// IsValid returns true if the span context is valid
func (sc *JaegerSpanContext) IsValid() bool {
	return sc.traceID != "" && sc.spanID != ""
}

// IsSampled returns true if the span is sampled
func (sc *JaegerSpanContext) IsSampled() bool {
	return sc.sampled
}

// IsRemote returns true if the span context is remote
func (sc *JaegerSpanContext) IsRemote() bool {
	return sc.remote
}

// WithTraceState returns a copy with the given trace state
func (sc *JaegerSpanContext) WithTraceState(traceState string) SpanContext {
	newSc := *sc
	newSc.traceState = traceState
	return &newSc
}

// JaegerSpan represents a Jaeger span implementation
type JaegerSpan struct {
	spanContext    SpanContext
	parentSpanID   string
	operationName  string
	startTime      time.Time
	endTime        time.Time
	spanKind       SpanKind
	attributes     map[string]interface{}
	events         []Event
	links          []Link
	status         SpanStatus
	statusMessage  string
	reporter       SpanReporter
	serviceName    string
	logSpans       bool
	mu             sync.RWMutex
	ended          bool
}

// End ends the span
func (s *JaegerSpan) End() {
	s.EndWithOptions()
}

// EndWithOptions ends the span with options
func (s *JaegerSpan) EndWithOptions(options ...SpanEndOption) {
	s.mu.Lock()
	defer s.mu.Unlock()
	
	if s.ended {
		return
	}
	
	config := &SpanEndConfig{
		EndTime: time.Now(),
	}
	
	for _, option := range options {
		option.apply(config)
	}
	
	s.endTime = config.EndTime
	s.ended = true
	
	// Report the span
	if s.reporter != nil && s.spanContext.IsSampled() {
		s.reporter.Report(s)
	}
}

// AddEvent adds an event to the span
func (s *JaegerSpan) AddEvent(name string, attributes ...Attribute) {
	s.AddEventWithTimestamp(name, time.Now(), attributes...)
}

// AddEventWithTimestamp adds an event with timestamp to the span
func (s *JaegerSpan) AddEventWithTimestamp(name string, timestamp time.Time, attributes ...Attribute) {
	s.mu.Lock()
	defer s.mu.Unlock()
	
	if s.ended {
		return
	}
	
	event := Event{
		Name:       name,
		Timestamp:  timestamp,
		Attributes: attributes,
	}
	
	s.events = append(s.events, event)
}

// SetAttributes sets attributes on the span
func (s *JaegerSpan) SetAttributes(attributes ...Attribute) {
	s.mu.Lock()
	defer s.mu.Unlock()
	
	if s.ended {
		return
	}
	
	for _, attr := range attributes {
		s.attributes[attr.Key] = attr.Value
	}
}

// SetAttribute sets a single attribute on the span
func (s *JaegerSpan) SetAttribute(key string, value interface{}) {
	s.SetAttributes(Attribute{Key: key, Value: value})
}

// SetName sets the name of the span
func (s *JaegerSpan) SetName(name string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	
	if s.ended {
		return
	}
	
	s.operationName = name
}

// SetStatus sets the status of the span
func (s *JaegerSpan) SetStatus(status SpanStatus, description string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	
	if s.ended {
		return
	}
	
	s.status = status
	s.statusMessage = description
}

// RecordError records an error on the span
func (s *JaegerSpan) RecordError(err error, attributes ...Attribute) {
	if err == nil {
		return
	}
	
	s.mu.Lock()
	defer s.mu.Unlock()
	
	if s.ended {
		return
	}
	
	// Set error attributes
	s.attributes[ErrorKey] = true
	s.attributes[ErrorTypeKey] = fmt.Sprintf("%T", err)
	s.attributes[ErrorMessageKey] = err.Error()
	
	// Add additional attributes
	for _, attr := range attributes {
		s.attributes[attr.Key] = attr.Value
	}
	
	// Add error event
	errorEvent := Event{
		Name:      "error",
		Timestamp: time.Now(),
		Attributes: append(attributes,
			StringAttribute("error.object", err.Error()),
			StringAttribute("event", "error"),
		),
	}
	
	s.events = append(s.events, errorEvent)
	s.status = SpanStatusError
	s.statusMessage = err.Error()
}

// IsRecording returns true if the span is recording
func (s *JaegerSpan) IsRecording() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return !s.ended
}

// SpanContext returns the span context
func (s *JaegerSpan) SpanContext() SpanContext {
	return s.spanContext
}

// AddLink adds a link to another span
func (s *JaegerSpan) AddLink(link Link) {
	s.mu.Lock()
	defer s.mu.Unlock()
	
	if s.ended {
		return
	}
	
	s.links = append(s.links, link)
}

// SetTag sets a tag on the span (for compatibility)
func (s *JaegerSpan) SetTag(key string, value interface{}) {
	s.SetAttribute(key, value)
}

// GetBaggageItem gets a baggage item (for compatibility)
func (s *JaegerSpan) GetBaggageItem(key string) string {
	// Jaeger baggage is not implemented in this basic version
	return ""
}

// SetBaggageItem sets a baggage item (for compatibility)
func (s *JaegerSpan) SetBaggageItem(key, value string) {
	// Jaeger baggage is not implemented in this basic version
}

// HTTPReporter represents an HTTP span reporter
type HTTPReporter struct {
	collectorURL string
	client       *http.Client
	batchSize    int
	queueSize    int
	flushInterval time.Duration
	spanQueue    chan *JaegerSpan
	batch        []*JaegerSpan
	mu           sync.Mutex
	closed       bool
	done         chan struct{}
	wg           sync.WaitGroup
}

// NewHTTPReporter creates a new HTTP reporter
func NewHTTPReporter(config *JaegerConfig) (*HTTPReporter, error) {
	if config.CollectorURL == "" {
		return nil, fmt.Errorf("collector URL is required")
	}
	
	reporter := &HTTPReporter{
		collectorURL:  config.CollectorURL,
		client:        &http.Client{Timeout: config.Timeout},
		batchSize:     config.BatchSize,
		queueSize:     config.QueueSize,
		flushInterval: config.FlushInterval,
		spanQueue:     make(chan *JaegerSpan, config.QueueSize),
		batch:         make([]*JaegerSpan, 0, config.BatchSize),
		done:          make(chan struct{}),
	}
	
	// Start background goroutine for batch processing
	reporter.wg.Add(1)
	go reporter.batchProcessor()
	
	return reporter, nil
}

// Report reports a span
func (r *HTTPReporter) Report(span *JaegerSpan) {
	r.mu.Lock()
	defer r.mu.Unlock()
	
	if r.closed {
		return
	}
	
	select {
	case r.spanQueue <- span:
		// Span queued successfully
	default:
		// Queue is full, drop the span
		// In production, you might want to log this
	}
}

// Close closes the reporter
func (r *HTTPReporter) Close() error {
	r.mu.Lock()
	defer r.mu.Unlock()
	
	if r.closed {
		return nil
	}
	
	r.closed = true
	close(r.done)
	r.wg.Wait()
	
	// Flush remaining spans
	return r.flushBatch()
}

// Flush flushes any pending spans
func (r *HTTPReporter) Flush() error {
	r.mu.Lock()
	defer r.mu.Unlock()
	
	if r.closed {
		return nil
	}
	
	return r.flushBatch()
}

// batchProcessor processes spans in batches
func (r *HTTPReporter) batchProcessor() {
	defer r.wg.Done()
	
	ticker := time.NewTicker(r.flushInterval)
	defer ticker.Stop()
	
	for {
		select {
		case span := <-r.spanQueue:
			r.mu.Lock()
			r.batch = append(r.batch, span)
			if len(r.batch) >= r.batchSize {
				_ = r.flushBatch()
			}
			r.mu.Unlock()
			
		case <-ticker.C:
			r.mu.Lock()
			if len(r.batch) > 0 {
				_ = r.flushBatch()
			}
			r.mu.Unlock()
			
		case <-r.done:
			return
		}
	}
}

// flushBatch flushes the current batch of spans
func (r *HTTPReporter) flushBatch() error {
	if len(r.batch) == 0 {
		return nil
	}
	
	// Convert spans to Jaeger format and send to collector
	// This is a simplified implementation
	// In a real implementation, you would convert to Jaeger Thrift format
	
	// For now, just clear the batch
	r.batch = r.batch[:0]
	
	return nil
}

// ProbabilisticSampler represents a probabilistic sampler
type ProbabilisticSampler struct {
	samplingRate float64
}

// NewProbabilisticSampler creates a new probabilistic sampler
func NewProbabilisticSampler(samplingRate float64) *ProbabilisticSampler {
	if samplingRate < 0 {
		samplingRate = 0
	}
	if samplingRate > 1 {
		samplingRate = 1
	}
	
	return &ProbabilisticSampler{
		samplingRate: samplingRate,
	}
}

// ShouldSample determines if a span should be sampled
func (s *ProbabilisticSampler) ShouldSample(ctx context.Context, traceID string, spanName string, spanKind SpanKind, attributes []Attribute, links []Link) SamplingResult {
	if s.samplingRate >= 1.0 {
		return SamplingResult{
			Decision: SamplingDecisionRecordAndSample,
		}
	}
	
	if s.samplingRate <= 0.0 {
		return SamplingResult{
			Decision: SamplingDecisionDrop,
		}
	}
	
	// Simple hash-based sampling based on trace ID
	hash := s.hashTraceID(traceID)
	threshold := uint64(s.samplingRate * float64(^uint64(0)))
	
	if hash < threshold {
		return SamplingResult{
			Decision: SamplingDecisionRecordAndSample,
			Attributes: []Attribute{
				Float64Attribute("sampling.probability", s.samplingRate),
			},
		}
	}
	
	return SamplingResult{
		Decision: SamplingDecisionDrop,
	}
}

// Description returns a description of the sampler
func (s *ProbabilisticSampler) Description() string {
	return fmt.Sprintf("ProbabilisticSampler{samplingRate=%.6f}", s.samplingRate)
}

// hashTraceID creates a hash from trace ID for sampling
func (s *ProbabilisticSampler) hashTraceID(traceID string) uint64 {
	// Simple FNV-1a hash
	const (
		offset64 = 14695981039346656037
		prime64  = 1099511628211
	)
	
	hash := uint64(offset64)
	for _, b := range []byte(traceID) {
		hash ^= uint64(b)
		hash *= prime64
	}
	
	return hash
}

// ConstSampler represents a constant sampler
type ConstSampler struct {
	decision SamplingDecision
}

// NewConstSampler creates a new constant sampler
func NewConstSampler(sample bool) *ConstSampler {
	decision := SamplingDecisionDrop
	if sample {
		decision = SamplingDecisionRecordAndSample
	}
	
	return &ConstSampler{
		decision: decision,
	}
}

// ShouldSample determines if a span should be sampled
func (s *ConstSampler) ShouldSample(ctx context.Context, traceID string, spanName string, spanKind SpanKind, attributes []Attribute, links []Link) SamplingResult {
	return SamplingResult{
		Decision: s.decision,
	}
}

// Description returns a description of the sampler
func (s *ConstSampler) Description() string {
	return fmt.Sprintf("ConstSampler{decision=%s}", s.decision.String())
}

// RateLimitingSampler represents a rate limiting sampler
type RateLimitingSampler struct {
	maxTracesPerSecond float64
	lastTick           time.Time
	balance            float64
	mu                 sync.Mutex
}

// NewRateLimitingSampler creates a new rate limiting sampler
func NewRateLimitingSampler(maxTracesPerSecond float64) *RateLimitingSampler {
	return &RateLimitingSampler{
		maxTracesPerSecond: maxTracesPerSecond,
		lastTick:           time.Now(),
		balance:            maxTracesPerSecond,
	}
}

// ShouldSample determines if a span should be sampled
func (s *RateLimitingSampler) ShouldSample(ctx context.Context, traceID string, spanName string, spanKind SpanKind, attributes []Attribute, links []Link) SamplingResult {
	s.mu.Lock()
	defer s.mu.Unlock()
	
	now := time.Now()
	elapsed := now.Sub(s.lastTick).Seconds()
	s.lastTick = now
	
	// Add tokens based on elapsed time
	s.balance += elapsed * s.maxTracesPerSecond
	if s.balance > s.maxTracesPerSecond {
		s.balance = s.maxTracesPerSecond
	}
	
	// Check if we have enough tokens
	if s.balance >= 1.0 {
		s.balance -= 1.0
		return SamplingResult{
			Decision: SamplingDecisionRecordAndSample,
			Attributes: []Attribute{
				Float64Attribute("sampling.rate_limit", s.maxTracesPerSecond),
			},
		}
	}
	
	return SamplingResult{
		Decision: SamplingDecisionDrop,
	}
}

// Description returns a description of the sampler
func (s *RateLimitingSampler) Description() string {
	return fmt.Sprintf("RateLimitingSampler{maxTracesPerSecond=%.2f}", s.maxTracesPerSecond)
}

// Helper functions for creating Jaeger tracer

// NewJaegerTracer creates a new Jaeger tracer with default configuration
func NewJaegerTracer(serviceName string) (Tracer, io.Closer, error) {
	config := DefaultJaegerConfig()
	config.ServiceName = serviceName
	
	provider, err := NewJaegerTracerProvider(config)
	if err != nil {
		return nil, nil, err
	}
	
	tracer := provider.Tracer(serviceName)
	
	return tracer, io.Closer(provider), nil
}

// NewJaegerTracerWithConfig creates a new Jaeger tracer with custom configuration
func NewJaegerTracerWithConfig(config *JaegerConfig) (Tracer, io.Closer, error) {
	provider, err := NewJaegerTracerProvider(config)
	if err != nil {
		return nil, nil, err
	}
	
	tracer := provider.Tracer(config.ServiceName)
	
	return tracer, io.Closer(provider), nil
}

// InitJaegerTracing initializes Jaeger tracing and sets it as global tracer
func InitJaegerTracing(config *JaegerConfig) error {
	provider, err := NewJaegerTracerProvider(config)
	if err != nil {
		return fmt.Errorf("failed to create Jaeger tracer provider: %w", err)
	}
	
	SetGlobalTracerProvider(provider)
	return nil
}