package events

import (
	"context"
	"fmt"
	"reflect"
	"sync"
	"time"
)

// Event represents a domain event
type Event interface {
	// EventType returns the type of the event
	EventType() string
	// EventID returns the unique identifier of the event
	EventID() string
	// EventTime returns the time when the event occurred
	EventTime() time.Time
	// EventVersion returns the version of the event schema
	EventVersion() string
	// EventSource returns the source that generated the event
	EventSource() string
	// EventData returns the event payload
	EventData() interface{}
	// EventMetadata returns additional metadata
	EventMetadata() map[string]interface{}
}

// BaseEvent provides a basic implementation of Event interface
type BaseEvent struct {
	ID       string                 `json:"id"`
	Type     string                 `json:"type"`
	Time     time.Time              `json:"time"`
	Version  string                 `json:"version"`
	Source   string                 `json:"source"`
	Data     interface{}            `json:"data"`
	Metadata map[string]interface{} `json:"metadata"`
}

// EventType returns the type of the event
func (e *BaseEvent) EventType() string {
	return e.Type
}

// EventID returns the unique identifier of the event
func (e *BaseEvent) EventID() string {
	return e.ID
}

// EventTime returns the time when the event occurred
func (e *BaseEvent) EventTime() time.Time {
	return e.Time
}

// EventVersion returns the version of the event schema
func (e *BaseEvent) EventVersion() string {
	return e.Version
}

// EventSource returns the source that generated the event
func (e *BaseEvent) EventSource() string {
	return e.Source
}

// EventData returns the event payload
func (e *BaseEvent) EventData() interface{} {
	return e.Data
}

// EventMetadata returns additional metadata
func (e *BaseEvent) EventMetadata() map[string]interface{} {
	return e.Metadata
}

// EventHandler represents a handler for events
type EventHandler interface {
	// Handle processes the event
	Handle(ctx context.Context, event Event) error
	// CanHandle returns true if the handler can process the event
	CanHandle(event Event) bool
	// HandlerName returns the name of the handler
	HandlerName() string
}

// EventHandlerFunc is a function type that implements EventHandler
type EventHandlerFunc struct {
	name    string
	handler func(ctx context.Context, event Event) error
	filter  func(event Event) bool
}

// NewEventHandlerFunc creates a new EventHandlerFunc
func NewEventHandlerFunc(name string, handler func(ctx context.Context, event Event) error, filter func(event Event) bool) *EventHandlerFunc {
	return &EventHandlerFunc{
		name:    name,
		handler: handler,
		filter:  filter,
	}
}

// Handle processes the event
func (h *EventHandlerFunc) Handle(ctx context.Context, event Event) error {
	return h.handler(ctx, event)
}

// CanHandle returns true if the handler can process the event
func (h *EventHandlerFunc) CanHandle(event Event) bool {
	if h.filter != nil {
		return h.filter(event)
	}
	return true
}

// HandlerName returns the name of the handler
func (h *EventHandlerFunc) HandlerName() string {
	return h.name
}

// EventMiddleware represents middleware for event processing
type EventMiddleware interface {
	// Process processes the event with the next handler in the chain
	Process(ctx context.Context, event Event, next EventHandler) error
	// MiddlewareName returns the name of the middleware
	MiddlewareName() string
}

// EventMiddlewareFunc is a function type that implements EventMiddleware
type EventMiddlewareFunc struct {
	name       string
	middleware func(ctx context.Context, event Event, next EventHandler) error
}

// NewEventMiddlewareFunc creates a new EventMiddlewareFunc
func NewEventMiddlewareFunc(name string, middleware func(ctx context.Context, event Event, next EventHandler) error) *EventMiddlewareFunc {
	return &EventMiddlewareFunc{
		name:       name,
		middleware: middleware,
	}
}

// Process processes the event with the next handler in the chain
func (m *EventMiddlewareFunc) Process(ctx context.Context, event Event, next EventHandler) error {
	return m.middleware(ctx, event, next)
}

// MiddlewareName returns the name of the middleware
func (m *EventMiddlewareFunc) MiddlewareName() string {
	return m.name
}

// EventFilter represents a filter for events
type EventFilter interface {
	// ShouldProcess returns true if the event should be processed
	ShouldProcess(event Event) bool
	// FilterName returns the name of the filter
	FilterName() string
}

// EventFilterFunc is a function type that implements EventFilter
type EventFilterFunc struct {
	name   string
	filter func(event Event) bool
}

// NewEventFilterFunc creates a new EventFilterFunc
func NewEventFilterFunc(name string, filter func(event Event) bool) *EventFilterFunc {
	return &EventFilterFunc{
		name:   name,
		filter: filter,
	}
}

// ShouldProcess returns true if the event should be processed
func (f *EventFilterFunc) ShouldProcess(event Event) bool {
	return f.filter(event)
}

// FilterName returns the name of the filter
func (f *EventFilterFunc) FilterName() string {
	return f.name
}

// EventBusConfig represents the configuration for the event bus
type EventBusConfig struct {
	// MaxWorkers is the maximum number of worker goroutines for async processing
	MaxWorkers int
	// BufferSize is the size of the event buffer for async processing
	BufferSize int
	// HandlerTimeout is the timeout for event handlers
	HandlerTimeout time.Duration
	// RetryAttempts is the number of retry attempts for failed handlers
	RetryAttempts int
	// RetryDelay is the delay between retry attempts
	RetryDelay time.Duration
	// EnableMetrics enables metrics collection
	EnableMetrics bool
	// EnableTracing enables distributed tracing
	EnableTracing bool
	// ErrorHandler handles errors that occur during event processing
	ErrorHandler func(ctx context.Context, event Event, handler EventHandler, err error)
}

// DefaultEventBusConfig returns a default event bus configuration
func DefaultEventBusConfig() *EventBusConfig {
	return &EventBusConfig{
		MaxWorkers:     10,
		BufferSize:     1000,
		HandlerTimeout: 30 * time.Second,
		RetryAttempts:  3,
		RetryDelay:     1 * time.Second,
		EnableMetrics:  true,
		EnableTracing:  true,
		ErrorHandler: func(ctx context.Context, event Event, handler EventHandler, err error) {
			// Default error handler - log the error
			fmt.Printf("Event processing error: event=%s, handler=%s, error=%v\n",
				event.EventType(), handler.HandlerName(), err)
		},
	}
}

// EventBus represents an event bus for domain events
type EventBus interface {
	// Publish publishes an event synchronously
	Publish(ctx context.Context, event Event) error
	// PublishAsync publishes an event asynchronously
	PublishAsync(ctx context.Context, event Event) error
	// Subscribe subscribes a handler to events
	Subscribe(handler EventHandler) error
	// Unsubscribe unsubscribes a handler from events
	Unsubscribe(handlerName string) error
	// AddMiddleware adds middleware to the event processing chain
	AddMiddleware(middleware EventMiddleware)
	// AddFilter adds a filter to the event processing chain
	AddFilter(filter EventFilter)
	// Start starts the event bus
	Start(ctx context.Context) error
	// Stop stops the event bus
	Stop(ctx context.Context) error
	// Health returns the health status of the event bus
	Health() map[string]interface{}
	// Metrics returns metrics about the event bus
	Metrics() map[string]interface{}
}

// InMemoryEventBus represents an in-memory implementation of EventBus
type InMemoryEventBus struct {
	config      *EventBusConfig
	handlers    map[string]EventHandler
	middlewares []EventMiddleware
	filters     []EventFilter
	eventQueue  chan Event
	workerPool  chan struct{}
	mu          sync.RWMutex
	running     bool
	cancel      context.CancelFunc
	wg          sync.WaitGroup
	metrics     *EventBusMetrics
}

// EventBusMetrics represents metrics for the event bus
type EventBusMetrics struct {
	mu                    sync.RWMutex
	EventsPublished       int64
	EventsProcessed       int64
	EventsFailed          int64
	HandlersRegistered    int64
	MiddlewaresRegistered int64
	FiltersRegistered     int64
	AverageProcessingTime time.Duration
	LastEventTime         time.Time
	LastErrorTime         time.Time
	LastError             string
}

// NewInMemoryEventBus creates a new in-memory event bus
func NewInMemoryEventBus(config *EventBusConfig) *InMemoryEventBus {
	if config == nil {
		config = DefaultEventBusConfig()
	}
	
	return &InMemoryEventBus{
		config:      config,
		handlers:    make(map[string]EventHandler),
		middlewares: make([]EventMiddleware, 0),
		filters:     make([]EventFilter, 0),
		eventQueue:  make(chan Event, config.BufferSize),
		workerPool:  make(chan struct{}, config.MaxWorkers),
		metrics:     &EventBusMetrics{},
	}
}

// Publish publishes an event synchronously
func (bus *InMemoryEventBus) Publish(ctx context.Context, event Event) error {
	if !bus.isRunning() {
		return fmt.Errorf("event bus is not running")
	}
	
	bus.updateMetrics(func(m *EventBusMetrics) {
		m.EventsPublished++
		m.LastEventTime = time.Now()
	})
	
	return bus.processEventSync(ctx, event)
}

// PublishAsync publishes an event asynchronously
func (bus *InMemoryEventBus) PublishAsync(ctx context.Context, event Event) error {
	if !bus.isRunning() {
		return fmt.Errorf("event bus is not running")
	}
	
	bus.updateMetrics(func(m *EventBusMetrics) {
		m.EventsPublished++
		m.LastEventTime = time.Now()
	})
	
	select {
	case bus.eventQueue <- event:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	default:
		return fmt.Errorf("event queue is full")
	}
}

// Subscribe subscribes a handler to events
func (bus *InMemoryEventBus) Subscribe(handler EventHandler) error {
	bus.mu.Lock()
	defer bus.mu.Unlock()
	
	handlerName := handler.HandlerName()
	if _, exists := bus.handlers[handlerName]; exists {
		return fmt.Errorf("handler with name '%s' already exists", handlerName)
	}
	
	bus.handlers[handlerName] = handler
	bus.updateMetrics(func(m *EventBusMetrics) {
		m.HandlersRegistered++
	})
	
	return nil
}

// Unsubscribe unsubscribes a handler from events
func (bus *InMemoryEventBus) Unsubscribe(handlerName string) error {
	bus.mu.Lock()
	defer bus.mu.Unlock()
	
	if _, exists := bus.handlers[handlerName]; !exists {
		return fmt.Errorf("handler with name '%s' not found", handlerName)
	}
	
	delete(bus.handlers, handlerName)
	bus.updateMetrics(func(m *EventBusMetrics) {
		m.HandlersRegistered--
	})
	
	return nil
}

// AddMiddleware adds middleware to the event processing chain
func (bus *InMemoryEventBus) AddMiddleware(middleware EventMiddleware) {
	bus.mu.Lock()
	defer bus.mu.Unlock()
	
	bus.middlewares = append(bus.middlewares, middleware)
	bus.updateMetrics(func(m *EventBusMetrics) {
		m.MiddlewaresRegistered++
	})
}

// AddFilter adds a filter to the event processing chain
func (bus *InMemoryEventBus) AddFilter(filter EventFilter) {
	bus.mu.Lock()
	defer bus.mu.Unlock()
	
	bus.filters = append(bus.filters, filter)
	bus.updateMetrics(func(m *EventBusMetrics) {
		m.FiltersRegistered++
	})
}

// Start starts the event bus
func (bus *InMemoryEventBus) Start(ctx context.Context) error {
	bus.mu.Lock()
	defer bus.mu.Unlock()
	
	if bus.running {
		return fmt.Errorf("event bus is already running")
	}
	
	ctx, cancel := context.WithCancel(ctx)
	bus.cancel = cancel
	bus.running = true
	
	// Start worker goroutines
	for i := 0; i < bus.config.MaxWorkers; i++ {
		bus.wg.Add(1)
		go bus.worker(ctx)
	}
	
	return nil
}

// Stop stops the event bus
func (bus *InMemoryEventBus) Stop(ctx context.Context) error {
	bus.mu.Lock()
	defer bus.mu.Unlock()
	
	if !bus.running {
		return nil
	}
	
	bus.running = false
	if bus.cancel != nil {
		bus.cancel()
	}
	
	// Wait for workers to finish with timeout
	done := make(chan struct{})
	go func() {
		bus.wg.Wait()
		close(done)
	}()
	
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// Health returns the health status of the event bus
func (bus *InMemoryEventBus) Health() map[string]interface{} {
	bus.mu.RLock()
	defer bus.mu.RUnlock()
	
	bus.metrics.mu.RLock()
	defer bus.metrics.mu.RUnlock()
	
	return map[string]interface{}{
		"running":              bus.running,
		"handlers_registered":  len(bus.handlers),
		"middlewares_registered": len(bus.middlewares),
		"filters_registered":   len(bus.filters),
		"queue_size":           len(bus.eventQueue),
		"queue_capacity":       cap(bus.eventQueue),
		"worker_pool_size":     cap(bus.workerPool),
		"last_event_time":      bus.metrics.LastEventTime,
		"last_error_time":      bus.metrics.LastErrorTime,
		"last_error":           bus.metrics.LastError,
	}
}

// Metrics returns metrics about the event bus
func (bus *InMemoryEventBus) Metrics() map[string]interface{} {
	bus.metrics.mu.RLock()
	defer bus.metrics.mu.RUnlock()
	
	return map[string]interface{}{
		"events_published":        bus.metrics.EventsPublished,
		"events_processed":        bus.metrics.EventsProcessed,
		"events_failed":           bus.metrics.EventsFailed,
		"handlers_registered":     bus.metrics.HandlersRegistered,
		"middlewares_registered":  bus.metrics.MiddlewaresRegistered,
		"filters_registered":      bus.metrics.FiltersRegistered,
		"average_processing_time": bus.metrics.AverageProcessingTime,
		"last_event_time":         bus.metrics.LastEventTime,
		"last_error_time":         bus.metrics.LastErrorTime,
		"last_error":              bus.metrics.LastError,
	}
}

// isRunning returns true if the event bus is running
func (bus *InMemoryEventBus) isRunning() bool {
	bus.mu.RLock()
	defer bus.mu.RUnlock()
	return bus.running
}

// updateMetrics updates the metrics with the given function
func (bus *InMemoryEventBus) updateMetrics(fn func(*EventBusMetrics)) {
	bus.metrics.mu.Lock()
	defer bus.metrics.mu.Unlock()
	fn(bus.metrics)
}

// worker processes events from the queue
func (bus *InMemoryEventBus) worker(ctx context.Context) {
	defer bus.wg.Done()
	
	for {
		select {
		case event := <-bus.eventQueue:
			bus.processEventAsync(ctx, event)
		case <-ctx.Done():
			return
		}
	}
}

// processEventSync processes an event synchronously
func (bus *InMemoryEventBus) processEventSync(ctx context.Context, event Event) error {
	start := time.Now()
	defer func() {
		duration := time.Since(start)
		bus.updateMetrics(func(m *EventBusMetrics) {
			m.AverageProcessingTime = (m.AverageProcessingTime + duration) / 2
		})
	}()
	
	// Apply filters
	if !bus.shouldProcessEvent(event) {
		return nil
	}
	
	// Get applicable handlers
	handlers := bus.getApplicableHandlers(event)
	if len(handlers) == 0 {
		return nil
	}
	
	// Process event with each handler
	var lastError error
	for _, handler := range handlers {
		if err := bus.processWithHandler(ctx, event, handler); err != nil {
			lastError = err
			bus.updateMetrics(func(m *EventBusMetrics) {
				m.EventsFailed++
				m.LastErrorTime = time.Now()
				m.LastError = err.Error()
			})
			
			if bus.config.ErrorHandler != nil {
				bus.config.ErrorHandler(ctx, event, handler, err)
			}
		} else {
			bus.updateMetrics(func(m *EventBusMetrics) {
				m.EventsProcessed++
			})
		}
	}
	
	return lastError
}

// processEventAsync processes an event asynchronously
func (bus *InMemoryEventBus) processEventAsync(ctx context.Context, event Event) {
	// Acquire worker from pool
	select {
	case bus.workerPool <- struct{}{}:
		defer func() { <-bus.workerPool }()
	case <-ctx.Done():
		return
	}
	
	// Process the event
	_ = bus.processEventSync(ctx, event)
}

// shouldProcessEvent checks if the event should be processed based on filters
func (bus *InMemoryEventBus) shouldProcessEvent(event Event) bool {
	bus.mu.RLock()
	defer bus.mu.RUnlock()
	
	for _, filter := range bus.filters {
		if !filter.ShouldProcess(event) {
			return false
		}
	}
	
	return true
}

// getApplicableHandlers returns handlers that can process the event
func (bus *InMemoryEventBus) getApplicableHandlers(event Event) []EventHandler {
	bus.mu.RLock()
	defer bus.mu.RUnlock()
	
	var handlers []EventHandler
	for _, handler := range bus.handlers {
		if handler.CanHandle(event) {
			handlers = append(handlers, handler)
		}
	}
	
	return handlers
}

// processWithHandler processes an event with a specific handler through middleware chain
func (bus *InMemoryEventBus) processWithHandler(ctx context.Context, event Event, handler EventHandler) error {
	// Create context with timeout
	ctx, cancel := context.WithTimeout(ctx, bus.config.HandlerTimeout)
	defer cancel()
	
	// Build middleware chain
	finalHandler := handler
	for i := len(bus.middlewares) - 1; i >= 0; i-- {
		middleware := bus.middlewares[i]
		nextHandler := finalHandler
		finalHandler = &middlewareHandler{
			middleware: middleware,
			next:       nextHandler,
		}
	}
	
	// Execute with retries
	return bus.executeWithRetry(ctx, event, finalHandler)
}

// executeWithRetry executes a handler with retry logic
func (bus *InMemoryEventBus) executeWithRetry(ctx context.Context, event Event, handler EventHandler) error {
	var lastError error
	
	for attempt := 0; attempt <= bus.config.RetryAttempts; attempt++ {
		if attempt > 0 {
			// Wait before retry
			select {
			case <-time.After(bus.config.RetryDelay):
			case <-ctx.Done():
				return ctx.Err()
			}
		}
		
		err := handler.Handle(ctx, event)
		if err == nil {
			return nil
		}
		
		lastError = err
		
		// Check if error is retryable
		if !bus.isRetryableError(err) {
			break
		}
	}
	
	return lastError
}

// isRetryableError determines if an error is retryable
func (bus *InMemoryEventBus) isRetryableError(err error) bool {
	// Simple implementation - consider all errors retryable except context errors
	if err == context.Canceled || err == context.DeadlineExceeded {
		return false
	}
	return true
}

// middlewareHandler wraps a handler with middleware
type middlewareHandler struct {
	middleware EventMiddleware
	next       EventHandler
}

// Handle processes the event through middleware
func (h *middlewareHandler) Handle(ctx context.Context, event Event) error {
	return h.middleware.Process(ctx, event, h.next)
}

// CanHandle returns true if the next handler can handle the event
func (h *middlewareHandler) CanHandle(event Event) bool {
	return h.next.CanHandle(event)
}

// HandlerName returns the name of the next handler
func (h *middlewareHandler) HandlerName() string {
	return h.next.HandlerName()
}

// Common event types for payment gateway domain

// PaymentEvent represents a payment-related event
type PaymentEvent struct {
	*BaseEvent
	PaymentID     string  `json:"payment_id"`
	Amount        float64 `json:"amount"`
	Currency      string  `json:"currency"`
	MerchantID    string  `json:"merchant_id"`
	CustomerID    string  `json:"customer_id"`
	PaymentMethod string  `json:"payment_method"`
	Status        string  `json:"status"`
}

// UserEvent represents a user-related event
type UserEvent struct {
	*BaseEvent
	UserID   string `json:"user_id"`
	Username string `json:"username"`
	Email    string `json:"email"`
	Action   string `json:"action"`
}

// TransactionEvent represents a transaction-related event
type TransactionEvent struct {
	*BaseEvent
	TransactionID string  `json:"transaction_id"`
	PaymentID     string  `json:"payment_id"`
	Amount        float64 `json:"amount"`
	Currency      string  `json:"currency"`
	Status        string  `json:"status"`
	Gateway       string  `json:"gateway"`
}

// AuditEvent represents an audit-related event
type AuditEvent struct {
	*BaseEvent
	UserID    string `json:"user_id"`
	Action    string `json:"action"`
	Resource  string `json:"resource"`
	IPAddress string `json:"ip_address"`
	UserAgent string `json:"user_agent"`
}

// Helper functions for creating events

// NewPaymentEvent creates a new payment event
func NewPaymentEvent(eventType, paymentID string, amount float64, currency, merchantID, customerID, paymentMethod, status string) *PaymentEvent {
	return &PaymentEvent{
		BaseEvent: &BaseEvent{
			ID:       generateEventID(),
			Type:     eventType,
			Time:     time.Now(),
			Version:  "1.0",
			Source:   "payment-service",
			Metadata: make(map[string]interface{}),
		},
		PaymentID:     paymentID,
		Amount:        amount,
		Currency:      currency,
		MerchantID:    merchantID,
		CustomerID:    customerID,
		PaymentMethod: paymentMethod,
		Status:        status,
	}
}

// NewUserEvent creates a new user event
func NewUserEvent(eventType, userID, username, email, action string) *UserEvent {
	return &UserEvent{
		BaseEvent: &BaseEvent{
			ID:       generateEventID(),
			Type:     eventType,
			Time:     time.Now(),
			Version:  "1.0",
			Source:   "user-service",
			Metadata: make(map[string]interface{}),
		},
		UserID:   userID,
		Username: username,
		Email:    email,
		Action:   action,
	}
}

// NewTransactionEvent creates a new transaction event
func NewTransactionEvent(eventType, transactionID, paymentID string, amount float64, currency, status, gateway string) *TransactionEvent {
	return &TransactionEvent{
		BaseEvent: &BaseEvent{
			ID:       generateEventID(),
			Type:     eventType,
			Time:     time.Now(),
			Version:  "1.0",
			Source:   "transaction-service",
			Metadata: make(map[string]interface{}),
		},
		TransactionID: transactionID,
		PaymentID:     paymentID,
		Amount:        amount,
		Currency:      currency,
		Status:        status,
		Gateway:       gateway,
	}
}

// NewAuditEvent creates a new audit event
func NewAuditEvent(eventType, userID, action, resource, ipAddress, userAgent string) *AuditEvent {
	return &AuditEvent{
		BaseEvent: &BaseEvent{
			ID:       generateEventID(),
			Type:     eventType,
			Time:     time.Now(),
			Version:  "1.0",
			Source:   "audit-service",
			Metadata: make(map[string]interface{}),
		},
		UserID:    userID,
		Action:    action,
		Resource:  resource,
		IPAddress: ipAddress,
		UserAgent: userAgent,
	}
}

// Helper functions for event filtering

// EventTypeFilter creates a filter for specific event types
func EventTypeFilter(eventTypes ...string) EventFilter {
	typeMap := make(map[string]bool)
	for _, eventType := range eventTypes {
		typeMap[eventType] = true
	}
	
	return NewEventFilterFunc("event-type-filter", func(event Event) bool {
		return typeMap[event.EventType()]
	})
}

// EventSourceFilter creates a filter for specific event sources
func EventSourceFilter(sources ...string) EventFilter {
	sourceMap := make(map[string]bool)
	for _, source := range sources {
		sourceMap[source] = true
	}
	
	return NewEventFilterFunc("event-source-filter", func(event Event) bool {
		return sourceMap[event.EventSource()]
	})
}

// EventTimeFilter creates a filter for events within a time range
func EventTimeFilter(start, end time.Time) EventFilter {
	return NewEventFilterFunc("event-time-filter", func(event Event) bool {
		eventTime := event.EventTime()
		return eventTime.After(start) && eventTime.Before(end)
	})
}

// Helper functions for event handlers

// TypedEventHandler creates a handler for specific event types
func TypedEventHandler(name string, eventTypes []string, handler func(ctx context.Context, event Event) error) EventHandler {
	typeMap := make(map[string]bool)
	for _, eventType := range eventTypes {
		typeMap[eventType] = true
	}
	
	return NewEventHandlerFunc(name, handler, func(event Event) bool {
		return typeMap[event.EventType()]
	})
}

// ReflectEventHandler creates a handler based on event type using reflection
func ReflectEventHandler(name string, eventType reflect.Type, handler func(ctx context.Context, event Event) error) EventHandler {
	return NewEventHandlerFunc(name, handler, func(event Event) bool {
		return reflect.TypeOf(event) == eventType
	})
}

// Helper functions for middleware

// LoggingMiddleware creates middleware that logs event processing
func LoggingMiddleware(logger func(string, ...interface{})) EventMiddleware {
	return NewEventMiddlewareFunc("logging-middleware", func(ctx context.Context, event Event, next EventHandler) error {
		start := time.Now()
		logger("Processing event: type=%s, id=%s, handler=%s", event.EventType(), event.EventID(), next.HandlerName())
		
		err := next.Handle(ctx, event)
		
		duration := time.Since(start)
		if err != nil {
			logger("Event processing failed: type=%s, id=%s, handler=%s, duration=%v, error=%v",
				event.EventType(), event.EventID(), next.HandlerName(), duration, err)
		} else {
			logger("Event processing completed: type=%s, id=%s, handler=%s, duration=%v",
				event.EventType(), event.EventID(), next.HandlerName(), duration)
		}
		
		return err
	})
}

// MetricsMiddleware creates middleware that collects metrics
func MetricsMiddleware(metricsCollector func(eventType, handlerName string, duration time.Duration, success bool)) EventMiddleware {
	return NewEventMiddlewareFunc("metrics-middleware", func(ctx context.Context, event Event, next EventHandler) error {
		start := time.Now()
		err := next.Handle(ctx, event)
		duration := time.Since(start)
		
		metricsCollector(event.EventType(), next.HandlerName(), duration, err == nil)
		
		return err
	})
}

// TracingMiddleware creates middleware that adds distributed tracing
func TracingMiddleware(tracer interface{}) EventMiddleware {
	return NewEventMiddlewareFunc("tracing-middleware", func(ctx context.Context, event Event, next EventHandler) error {
		// This is a placeholder for tracing implementation
		// In a real implementation, you would integrate with your tracing system
		return next.Handle(ctx, event)
	})
}

// Utility functions

// generateEventID generates a unique event ID
func generateEventID() string {
	return fmt.Sprintf("evt_%d_%d", time.Now().UnixNano(), time.Now().Nanosecond())
}

// Global event bus instance
var globalEventBus EventBus
var globalEventBusMu sync.RWMutex

// SetGlobalEventBus sets the global event bus instance
func SetGlobalEventBus(bus EventBus) {
	globalEventBusMu.Lock()
	defer globalEventBusMu.Unlock()
	globalEventBus = bus
}

// GetGlobalEventBus returns the global event bus instance
func GetGlobalEventBus() EventBus {
	globalEventBusMu.RLock()
	defer globalEventBusMu.RUnlock()
	return globalEventBus
}

// PublishGlobal publishes an event using the global event bus
func PublishGlobal(ctx context.Context, event Event) error {
	bus := GetGlobalEventBus()
	if bus == nil {
		return fmt.Errorf("global event bus not initialized")
	}
	return bus.Publish(ctx, event)
}

// PublishGlobalAsync publishes an event asynchronously using the global event bus
func PublishGlobalAsync(ctx context.Context, event Event) error {
	bus := GetGlobalEventBus()
	if bus == nil {
		return fmt.Errorf("global event bus not initialized")
	}
	return bus.PublishAsync(ctx, event)
}