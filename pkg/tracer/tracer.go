package tracer

import (
	"context"
	"fmt"
	"net/http"
	"time"
)

// SpanKind represents the kind of span
type SpanKind int

const (
	// SpanKindUnspecified represents an unspecified span kind
	SpanKindUnspecified SpanKind = iota
	// SpanKindInternal represents an internal span
	SpanKindInternal
	// SpanKindServer represents a server span
	SpanKindServer
	// SpanKindClient represents a client span
	SpanKindClient
	// SpanKindProducer represents a producer span
	SpanKindProducer
	// SpanKindConsumer represents a consumer span
	SpanKindConsumer
)

// String returns the string representation of SpanKind
func (sk SpanKind) String() string {
	switch sk {
	case SpanKindInternal:
		return "internal"
	case SpanKindServer:
		return "server"
	case SpanKindClient:
		return "client"
	case SpanKindProducer:
		return "producer"
	case SpanKindConsumer:
		return "consumer"
	default:
		return "unspecified"
	}
}

// SpanStatus represents the status of a span
type SpanStatus int

const (
	// SpanStatusUnset represents an unset span status
	SpanStatusUnset SpanStatus = iota
	// SpanStatusOK represents a successful span
	SpanStatusOK
	// SpanStatusError represents an error span
	SpanStatusError
)

// String returns the string representation of SpanStatus
func (ss SpanStatus) String() string {
	switch ss {
	case SpanStatusOK:
		return "ok"
	case SpanStatusError:
		return "error"
	default:
		return "unset"
	}
}

// Attribute represents a key-value pair for span attributes
type Attribute struct {
	Key   string
	Value interface{}
}

// NewAttribute creates a new attribute
func NewAttribute(key string, value interface{}) Attribute {
	return Attribute{Key: key, Value: value}
}

// StringAttribute creates a string attribute
func StringAttribute(key, value string) Attribute {
	return Attribute{Key: key, Value: value}
}

// IntAttribute creates an int attribute
func IntAttribute(key string, value int) Attribute {
	return Attribute{Key: key, Value: value}
}

// Int64Attribute creates an int64 attribute
func Int64Attribute(key string, value int64) Attribute {
	return Attribute{Key: key, Value: value}
}

// Float64Attribute creates a float64 attribute
func Float64Attribute(key string, value float64) Attribute {
	return Attribute{Key: key, Value: value}
}

// BoolAttribute creates a bool attribute
func BoolAttribute(key string, value bool) Attribute {
	return Attribute{Key: key, Value: value}
}

// Event represents a span event
type Event struct {
	Name       string
	Timestamp  time.Time
	Attributes []Attribute
}

// NewEvent creates a new event
func NewEvent(name string, attributes ...Attribute) Event {
	return Event{
		Name:       name,
		Timestamp:  time.Now(),
		Attributes: attributes,
	}
}

// Link represents a link to another span
type Link struct {
	SpanContext SpanContext
	Attributes  []Attribute
}

// NewLink creates a new link
func NewLink(spanContext SpanContext, attributes ...Attribute) Link {
	return Link{
		SpanContext: spanContext,
		Attributes:  attributes,
	}
}

// SpanContext represents the context of a span
type SpanContext interface {
	// TraceID returns the trace ID
	TraceID() string
	// SpanID returns the span ID
	SpanID() string
	// TraceFlags returns the trace flags
	TraceFlags() byte
	// TraceState returns the trace state
	TraceState() string
	// IsValid returns true if the span context is valid
	IsValid() bool
	// IsSampled returns true if the span is sampled
	IsSampled() bool
	// IsRemote returns true if the span context is remote
	IsRemote() bool
	// WithTraceState returns a copy with the given trace state
	WithTraceState(traceState string) SpanContext
}

// Span represents a single span in a trace
type Span interface {
	// End ends the span
	End()
	// EndWithOptions ends the span with options
	EndWithOptions(options ...SpanEndOption)
	// AddEvent adds an event to the span
	AddEvent(name string, attributes ...Attribute)
	// AddEventWithTimestamp adds an event with timestamp to the span
	AddEventWithTimestamp(name string, timestamp time.Time, attributes ...Attribute)
	// SetAttributes sets attributes on the span
	SetAttributes(attributes ...Attribute)
	// SetAttribute sets a single attribute on the span
	SetAttribute(key string, value interface{})
	// SetName sets the name of the span
	SetName(name string)
	// SetStatus sets the status of the span
	SetStatus(status SpanStatus, description string)
	// RecordError records an error on the span
	RecordError(err error, attributes ...Attribute)
	// IsRecording returns true if the span is recording
	IsRecording() bool
	// SpanContext returns the span context
	SpanContext() SpanContext
	// AddLink adds a link to another span
	AddLink(link Link)
	// SetTag sets a tag on the span (for compatibility)
	SetTag(key string, value interface{})
	// GetBaggageItem gets a baggage item (for compatibility)
	GetBaggageItem(key string) string
	// SetBaggageItem sets a baggage item (for compatibility)
	SetBaggageItem(key, value string)
}

// SpanStartOption represents options for starting a span
type SpanStartOption interface {
	apply(*SpanStartConfig)
}

// SpanStartConfig represents the configuration for starting a span
type SpanStartConfig struct {
	Attributes []Attribute
	Links      []Link
	StartTime  time.Time
	SpanKind   SpanKind
}

// SpanEndOption represents options for ending a span
type SpanEndOption interface {
	apply(*SpanEndConfig)
}

// SpanEndConfig represents the configuration for ending a span
type SpanEndConfig struct {
	EndTime time.Time
}

// WithAttributes returns a SpanStartOption that sets attributes
func WithAttributes(attributes ...Attribute) SpanStartOption {
	return attributesOption{attributes: attributes}
}

type attributesOption struct {
	attributes []Attribute
}

func (o attributesOption) apply(config *SpanStartConfig) {
	config.Attributes = append(config.Attributes, o.attributes...)
}

// WithLinks returns a SpanStartOption that sets links
func WithLinks(links ...Link) SpanStartOption {
	return linksOption{links: links}
}

type linksOption struct {
	links []Link
}

func (o linksOption) apply(config *SpanStartConfig) {
	config.Links = append(config.Links, o.links...)
}

// WithTimestamp returns a SpanStartOption that sets the start time
func WithTimestamp(timestamp time.Time) SpanStartOption {
	return timestampOption{timestamp: timestamp}
}

type timestampOption struct {
	timestamp time.Time
}

func (o timestampOption) apply(config *SpanStartConfig) {
	config.StartTime = o.timestamp
}

// WithSpanKind returns a SpanStartOption that sets the span kind
func WithSpanKind(spanKind SpanKind) SpanStartOption {
	return spanKindOption{spanKind: spanKind}
}

type spanKindOption struct {
	spanKind SpanKind
}

func (o spanKindOption) apply(config *SpanStartConfig) {
	config.SpanKind = o.spanKind
}

// WithEndTime returns a SpanEndOption that sets the end time
func WithEndTime(endTime time.Time) SpanEndOption {
	return endTimeOption{endTime: endTime}
}

type endTimeOption struct {
	endTime time.Time
}

func (o endTimeOption) apply(config *SpanEndConfig) {
	config.EndTime = o.endTime
}

// Tracer represents a tracer that can create spans
type Tracer interface {
	// Start starts a new span
	Start(ctx context.Context, operationName string, options ...SpanStartOption) (context.Context, Span)
	// StartSpan starts a new span (for compatibility)
	StartSpan(operationName string, options ...SpanStartOption) Span
	// StartSpanFromContext starts a new span from context (for compatibility)
	StartSpanFromContext(ctx context.Context, operationName string, options ...SpanStartOption) (Span, context.Context)
	// Extract extracts span context from carrier
	Extract(format interface{}, carrier interface{}) (SpanContext, error)
	// Inject injects span context into carrier
	Inject(spanContext SpanContext, format interface{}, carrier interface{}) error
	// Close closes the tracer
	Close() error
}

// TracerProvider represents a tracer provider
type TracerProvider interface {
	// Tracer returns a tracer with the given name and options
	Tracer(name string, options ...TracerOption) Tracer
	// Shutdown shuts down the tracer provider
	Shutdown(ctx context.Context) error
	// ForceFlush forces a flush of all pending spans
	ForceFlush(ctx context.Context) error
}

// TracerOption represents options for creating a tracer
type TracerOption interface {
	apply(*TracerConfig)
}

// TracerConfig represents the configuration for a tracer
type TracerConfig struct {
	InstrumentationVersion string
	SchemaURL              string
	Attributes             []Attribute
}

// WithInstrumentationVersion returns a TracerOption that sets the instrumentation version
func WithInstrumentationVersion(version string) TracerOption {
	return instrumentationVersionOption{version: version}
}

type instrumentationVersionOption struct {
	version string
}

func (o instrumentationVersionOption) apply(config *TracerConfig) {
	config.InstrumentationVersion = o.version
}

// WithSchemaURL returns a TracerOption that sets the schema URL
func WithSchemaURL(schemaURL string) TracerOption {
	return schemaURLOption{schemaURL: schemaURL}
}

type schemaURLOption struct {
	schemaURL string
}

func (o schemaURLOption) apply(config *TracerConfig) {
	config.SchemaURL = o.schemaURL
}

// WithTracerAttributes returns a TracerOption that sets attributes
func WithTracerAttributes(attributes ...Attribute) TracerOption {
	return tracerAttributesOption{attributes: attributes}
}

type tracerAttributesOption struct {
	attributes []Attribute
}

func (o tracerAttributesOption) apply(config *TracerConfig) {
	config.Attributes = append(config.Attributes, o.attributes...)
}

// Sampler represents a trace sampler
type Sampler interface {
	// ShouldSample determines if a span should be sampled
	ShouldSample(ctx context.Context, traceID string, spanName string, spanKind SpanKind, attributes []Attribute, links []Link) SamplingResult
	// Description returns a description of the sampler
	Description() string
}

// SamplingResult represents the result of sampling
type SamplingResult struct {
	Decision   SamplingDecision
	Attributes []Attribute
	TraceState string
}

// SamplingDecision represents a sampling decision
type SamplingDecision int

const (
	// SamplingDecisionDrop drops the span
	SamplingDecisionDrop SamplingDecision = iota
	// SamplingDecisionRecordOnly records the span but doesn't sample it
	SamplingDecisionRecordOnly
	// SamplingDecisionRecordAndSample records and samples the span
	SamplingDecisionRecordAndSample
)

// String returns the string representation of SamplingDecision
func (sd SamplingDecision) String() string {
	switch sd {
	case SamplingDecisionDrop:
		return "drop"
	case SamplingDecisionRecordOnly:
		return "record_only"
	case SamplingDecisionRecordAndSample:
		return "record_and_sample"
	default:
		return "unknown"
	}
}

// SpanProcessor represents a span processor
type SpanProcessor interface {
	// OnStart is called when a span starts
	OnStart(parent context.Context, span Span)
	// OnEnd is called when a span ends
	OnEnd(span Span)
	// Shutdown shuts down the processor
	Shutdown(ctx context.Context) error
	// ForceFlush forces a flush of all pending spans
	ForceFlush(ctx context.Context) error
}

// SpanExporter represents a span exporter
type SpanExporter interface {
	// ExportSpans exports a batch of spans
	ExportSpans(ctx context.Context, spans []SpanData) error
	// Shutdown shuts down the exporter
	Shutdown(ctx context.Context) error
}

// SpanData represents the data of a span for export
type SpanData struct {
	SpanContext     SpanContext
	ParentSpanID    string
	SpanKind        SpanKind
	Name            string
	StartTime       time.Time
	EndTime         time.Time
	Attributes      []Attribute
	Events          []Event
	Links           []Link
	Status          SpanStatus
	StatusMessage   string
	Resource        Resource
	InstrumentationLibrary InstrumentationLibrary
	DroppedAttributesCount int
	DroppedEventsCount     int
	DroppedLinksCount      int
	ChildSpanCount         int
}

// Resource represents a resource
type Resource struct {
	Attributes []Attribute
}

// InstrumentationLibrary represents an instrumentation library
type InstrumentationLibrary struct {
	Name    string
	Version string
}

// TracerConfiguration represents the configuration for a tracer
type TracerConfiguration struct {
	ServiceName        string
	ServiceVersion     string
	Environment        string
	Sampler            Sampler
	SpanProcessors     []SpanProcessor
	Resource           Resource
	MaxAttributeLength int
	MaxEventCount      int
	MaxLinkCount       int
	MaxAttributeCount  int
	BatchTimeout       time.Duration
	ExportTimeout      time.Duration
	MaxExportBatchSize int
	MaxQueueSize       int
}

// DefaultTracerConfig returns a default tracer configuration
func DefaultTracerConfig() *TracerConfiguration {
	return &TracerConfiguration{
		ServiceName:        "payment-gateway",
		ServiceVersion:     "1.0.0",
		Environment:        "development",
		MaxAttributeLength: 1024,
		MaxEventCount:      128,
		MaxLinkCount:       128,
		MaxAttributeCount:  128,
		BatchTimeout:       5 * time.Second,
		ExportTimeout:      30 * time.Second,
		MaxExportBatchSize: 512,
		MaxQueueSize:       2048,
	}
}

// HTTPCarrier represents an HTTP carrier for trace context propagation
type HTTPCarrier http.Header

// Get returns the value associated with the passed key
func (c HTTPCarrier) Get(key string) string {
	return http.Header(c).Get(key)
}

// Set stores the key-value pair
func (c HTTPCarrier) Set(key, value string) {
	http.Header(c).Set(key, value)
}

// Keys returns the keys stored in the carrier
func (c HTTPCarrier) Keys() []string {
	keys := make([]string, 0, len(c))
	for k := range c {
		keys = append(keys, k)
	}
	return keys
}

// TextMapCarrier represents a text map carrier for trace context propagation
type TextMapCarrier map[string]string

// Get returns the value associated with the passed key
func (c TextMapCarrier) Get(key string) string {
	return c[key]
}

// Set stores the key-value pair
func (c TextMapCarrier) Set(key, value string) {
	c[key] = value
}

// Keys returns the keys stored in the carrier
func (c TextMapCarrier) Keys() []string {
	keys := make([]string, 0, len(c))
	for k := range c {
		keys = append(keys, k)
	}
	return keys
}

// Format constants for trace context propagation
const (
	// HTTPHeadersFormat represents HTTP headers format
	HTTPHeadersFormat = "http_headers"
	// TextMapFormat represents text map format
	TextMapFormat = "text_map"
	// BinaryFormat represents binary format
	BinaryFormat = "binary"
)

// Common attribute keys for payment gateway tracing
const (
	// Service attributes
	ServiceNameKey    = "service.name"
	ServiceVersionKey = "service.version"
	ServiceInstanceKey = "service.instance.id"
	
	// HTTP attributes
	HTTPMethodKey     = "http.method"
	HTTPURLKey        = "http.url"
	HTTPStatusCodeKey = "http.status_code"
	HTTPUserAgentKey  = "http.user_agent"
	HTTPRequestSizeKey = "http.request.size"
	HTTPResponseSizeKey = "http.response.size"
	
	// Database attributes
	DBSystemKey     = "db.system"
	DBNameKey       = "db.name"
	DBStatementKey  = "db.statement"
	DBOperationKey  = "db.operation"
	DBTableKey      = "db.table"
	
	// Payment gateway specific attributes
	PaymentIDKey        = "payment.id"
	PaymentMethodKey    = "payment.method"
	PaymentAmountKey    = "payment.amount"
	PaymentCurrencyKey  = "payment.currency"
	PaymentStatusKey    = "payment.status"
	PaymentProviderKey  = "payment.provider"
	MerchantIDKey       = "merchant.id"
	CustomerIDKey       = "customer.id"
	TransactionIDKey    = "transaction.id"
	
	// Error attributes
	ErrorKey        = "error"
	ErrorTypeKey    = "error.type"
	ErrorMessageKey = "error.message"
	ErrorStackKey   = "error.stack"
	
	// User attributes
	UserIDKey    = "user.id"
	UserEmailKey = "user.email"
	UserRoleKey  = "user.role"
	
	// Request attributes
	RequestIDKey = "request.id"
	CorrelationIDKey = "correlation.id"
	SessionIDKey = "session.id"
)

// Common operation names for payment gateway tracing
const (
	// HTTP operations
	HTTPRequestOperation = "http.request"
	HTTPResponseOperation = "http.response"
	
	// Database operations
	DBQueryOperation = "db.query"
	DBTransactionOperation = "db.transaction"
	
	// Payment operations
	PaymentProcessOperation = "payment.process"
	PaymentValidateOperation = "payment.validate"
	PaymentCaptureOperation = "payment.capture"
	PaymentRefundOperation = "payment.refund"
	PaymentVoidOperation = "payment.void"
	
	// Authentication operations
	AuthLoginOperation = "auth.login"
	AuthLogoutOperation = "auth.logout"
	AuthValidateOperation = "auth.validate"
	
	// External service operations
	ExternalServiceCallOperation = "external.service.call"
	ExternalAPICallOperation = "external.api.call"
	
	// Queue operations
	QueuePublishOperation = "queue.publish"
	QueueConsumeOperation = "queue.consume"
	
	// Cache operations
	CacheGetOperation = "cache.get"
	CacheSetOperation = "cache.set"
	CacheDeleteOperation = "cache.delete"
)

// Helper functions for common tracing patterns

// SpanFromContext returns the span from the context
func SpanFromContext(ctx context.Context) Span {
	if span, ok := ctx.Value(spanContextKey{}).(Span); ok {
		return span
	}
	return nil
}

// ContextWithSpan returns a context with the span
func ContextWithSpan(ctx context.Context, span Span) context.Context {
	return context.WithValue(ctx, spanContextKey{}, span)
}

type spanContextKey struct{}

// TraceHTTPRequest traces an HTTP request
func TraceHTTPRequest(tracer Tracer, req *http.Request) (context.Context, Span) {
	ctx := req.Context()
	operationName := fmt.Sprintf("%s %s", req.Method, req.URL.Path)
	
	ctx, span := tracer.Start(ctx, operationName,
		WithSpanKind(SpanKindServer),
		WithAttributes(
			StringAttribute(HTTPMethodKey, req.Method),
			StringAttribute(HTTPURLKey, req.URL.String()),
			StringAttribute(HTTPUserAgentKey, req.UserAgent()),
			Int64Attribute(HTTPRequestSizeKey, req.ContentLength),
		),
	)
	
	return ctx, span
}

// TraceHTTPResponse traces an HTTP response
func TraceHTTPResponse(span Span, statusCode int, responseSize int64) {
	span.SetAttributes(
		IntAttribute(HTTPStatusCodeKey, statusCode),
		Int64Attribute(HTTPResponseSizeKey, responseSize),
	)
	
	if statusCode >= 400 {
		span.SetStatus(SpanStatusError, fmt.Sprintf("HTTP %d", statusCode))
	} else {
		span.SetStatus(SpanStatusOK, "")
	}
}

// TracePaymentOperation traces a payment operation
func TracePaymentOperation(tracer Tracer, ctx context.Context, operation, paymentID, method string, amount float64, currency string) (context.Context, Span) {
	operationName := fmt.Sprintf("payment.%s", operation)
	
	ctx, span := tracer.Start(ctx, operationName,
		WithSpanKind(SpanKindInternal),
		WithAttributes(
			StringAttribute(PaymentIDKey, paymentID),
			StringAttribute(PaymentMethodKey, method),
			Float64Attribute(PaymentAmountKey, amount),
			StringAttribute(PaymentCurrencyKey, currency),
		),
	)
	
	return ctx, span
}

// TraceDatabaseOperation traces a database operation
func TraceDatabaseOperation(tracer Tracer, ctx context.Context, operation, table, statement string) (context.Context, Span) {
	operationName := fmt.Sprintf("db.%s", operation)
	
	ctx, span := tracer.Start(ctx, operationName,
		WithSpanKind(SpanKindClient),
		WithAttributes(
			StringAttribute(DBSystemKey, "postgresql"),
			StringAttribute(DBOperationKey, operation),
			StringAttribute(DBTableKey, table),
			StringAttribute(DBStatementKey, statement),
		),
	)
	
	return ctx, span
}

// TraceExternalServiceCall traces an external service call
func TraceExternalServiceCall(tracer Tracer, ctx context.Context, serviceName, operation string) (context.Context, Span) {
	operationName := fmt.Sprintf("%s.%s", serviceName, operation)
	
	ctx, span := tracer.Start(ctx, operationName,
		WithSpanKind(SpanKindClient),
		WithAttributes(
			StringAttribute("external.service.name", serviceName),
			StringAttribute("external.service.operation", operation),
		),
	)
	
	return ctx, span
}

// RecordError records an error on the span with proper attributes
func RecordError(span Span, err error) {
	if span == nil || err == nil {
		return
	}
	
	span.RecordError(err,
		BoolAttribute(ErrorKey, true),
		StringAttribute(ErrorTypeKey, fmt.Sprintf("%T", err)),
		StringAttribute(ErrorMessageKey, err.Error()),
	)
	span.SetStatus(SpanStatusError, err.Error())
}

// SetUserContext sets user context attributes on the span
func SetUserContext(span Span, userID, email, role string) {
	if span == nil {
		return
	}
	
	attributes := []Attribute{}
	if userID != "" {
		attributes = append(attributes, StringAttribute(UserIDKey, userID))
	}
	if email != "" {
		attributes = append(attributes, StringAttribute(UserEmailKey, email))
	}
	if role != "" {
		attributes = append(attributes, StringAttribute(UserRoleKey, role))
	}
	
	span.SetAttributes(attributes...)
}

// SetRequestContext sets request context attributes on the span
func SetRequestContext(span Span, requestID, correlationID, sessionID string) {
	if span == nil {
		return
	}
	
	attributes := []Attribute{}
	if requestID != "" {
		attributes = append(attributes, StringAttribute(RequestIDKey, requestID))
	}
	if correlationID != "" {
		attributes = append(attributes, StringAttribute(CorrelationIDKey, correlationID))
	}
	if sessionID != "" {
		attributes = append(attributes, StringAttribute(SessionIDKey, sessionID))
	}
	
	span.SetAttributes(attributes...)
}

// NoOpTracer represents a no-op tracer implementation
type NoOpTracer struct{}

// Start starts a new span (no-op)
func (t *NoOpTracer) Start(ctx context.Context, operationName string, options ...SpanStartOption) (context.Context, Span) {
	return ctx, &NoOpSpan{}
}

// StartSpan starts a new span (no-op)
func (t *NoOpTracer) StartSpan(operationName string, options ...SpanStartOption) Span {
	return &NoOpSpan{}
}

// StartSpanFromContext starts a new span from context (no-op)
func (t *NoOpTracer) StartSpanFromContext(ctx context.Context, operationName string, options ...SpanStartOption) (Span, context.Context) {
	return &NoOpSpan{}, ctx
}

// Extract extracts span context from carrier (no-op)
func (t *NoOpTracer) Extract(format interface{}, carrier interface{}) (SpanContext, error) {
	return &NoOpSpanContext{}, nil
}

// Inject injects span context into carrier (no-op)
func (t *NoOpTracer) Inject(spanContext SpanContext, format interface{}, carrier interface{}) error {
	return nil
}

// Close closes the tracer (no-op)
func (t *NoOpTracer) Close() error {
	return nil
}

// NoOpSpan represents a no-op span implementation
type NoOpSpan struct{}

// End ends the span (no-op)
func (s *NoOpSpan) End() {}

// EndWithOptions ends the span with options (no-op)
func (s *NoOpSpan) EndWithOptions(options ...SpanEndOption) {}

// AddEvent adds an event to the span (no-op)
func (s *NoOpSpan) AddEvent(name string, attributes ...Attribute) {}

// AddEventWithTimestamp adds an event with timestamp to the span (no-op)
func (s *NoOpSpan) AddEventWithTimestamp(name string, timestamp time.Time, attributes ...Attribute) {}

// SetAttributes sets attributes on the span (no-op)
func (s *NoOpSpan) SetAttributes(attributes ...Attribute) {}

// SetAttribute sets a single attribute on the span (no-op)
func (s *NoOpSpan) SetAttribute(key string, value interface{}) {}

// SetName sets the name of the span (no-op)
func (s *NoOpSpan) SetName(name string) {}

// SetStatus sets the status of the span (no-op)
func (s *NoOpSpan) SetStatus(status SpanStatus, description string) {}

// RecordError records an error on the span (no-op)
func (s *NoOpSpan) RecordError(err error, attributes ...Attribute) {}

// IsRecording returns true if the span is recording (no-op)
func (s *NoOpSpan) IsRecording() bool {
	return false
}

// SpanContext returns the span context (no-op)
func (s *NoOpSpan) SpanContext() SpanContext {
	return &NoOpSpanContext{}
}

// AddLink adds a link to another span (no-op)
func (s *NoOpSpan) AddLink(link Link) {}

// SetTag sets a tag on the span (no-op)
func (s *NoOpSpan) SetTag(key string, value interface{}) {}

// GetBaggageItem gets a baggage item (no-op)
func (s *NoOpSpan) GetBaggageItem(key string) string {
	return ""
}

// SetBaggageItem sets a baggage item (no-op)
func (s *NoOpSpan) SetBaggageItem(key, value string) {}

// NoOpSpanContext represents a no-op span context implementation
type NoOpSpanContext struct{}

// TraceID returns the trace ID (no-op)
func (sc *NoOpSpanContext) TraceID() string {
	return ""
}

// SpanID returns the span ID (no-op)
func (sc *NoOpSpanContext) SpanID() string {
	return ""
}

// TraceFlags returns the trace flags (no-op)
func (sc *NoOpSpanContext) TraceFlags() byte {
	return 0
}

// TraceState returns the trace state (no-op)
func (sc *NoOpSpanContext) TraceState() string {
	return ""
}

// IsValid returns true if the span context is valid (no-op)
func (sc *NoOpSpanContext) IsValid() bool {
	return false
}

// IsSampled returns true if the span is sampled (no-op)
func (sc *NoOpSpanContext) IsSampled() bool {
	return false
}

// IsRemote returns true if the span context is remote (no-op)
func (sc *NoOpSpanContext) IsRemote() bool {
	return false
}

// WithTraceState returns a copy with the given trace state (no-op)
func (sc *NoOpSpanContext) WithTraceState(traceState string) SpanContext {
	return sc
}

// NoOpTracerProvider represents a no-op tracer provider implementation
type NoOpTracerProvider struct{}

// Tracer returns a tracer with the given name and options (no-op)
func (tp *NoOpTracerProvider) Tracer(name string, options ...TracerOption) Tracer {
	return &NoOpTracer{}
}

// Shutdown shuts down the tracer provider (no-op)
func (tp *NoOpTracerProvider) Shutdown(ctx context.Context) error {
	return nil
}

// ForceFlush forces a flush of all pending spans (no-op)
func (tp *NoOpTracerProvider) ForceFlush(ctx context.Context) error {
	return nil
}

// Global tracer provider instance
var globalTracerProvider TracerProvider = &NoOpTracerProvider{}

// SetGlobalTracerProvider sets the global tracer provider
func SetGlobalTracerProvider(tp TracerProvider) {
	globalTracerProvider = tp
}

// GetGlobalTracerProvider returns the global tracer provider
func GetGlobalTracerProvider() TracerProvider {
	return globalTracerProvider
}

// GetTracer returns a tracer from the global tracer provider
func GetTracer(name string, options ...TracerOption) Tracer {
	return globalTracerProvider.Tracer(name, options...)
}