package events

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"sync"
	"time"
)

// AsyncEventProcessor represents an async event processor
type AsyncEventProcessor interface {
	// ProcessAsync processes an event asynchronously
	ProcessAsync(ctx context.Context, event Event) error
	// ProcessBatch processes multiple events in a batch
	ProcessBatch(ctx context.Context, events []Event) error
	// Start starts the async processor
	Start(ctx context.Context) error
	// Stop stops the async processor
	Stop(ctx context.Context) error
	// Health returns the health status of the processor
	Health() map[string]interface{}
	// Metrics returns metrics about the processor
	Metrics() map[string]interface{}
}

// DeadLetterQueue represents a dead letter queue for failed events
type DeadLetterQueue interface {
	// Add adds an event to the dead letter queue
	Add(ctx context.Context, event Event, reason string) error
	// Get retrieves events from the dead letter queue
	Get(ctx context.Context, limit int) ([]DeadLetterEvent, error)
	// Remove removes an event from the dead letter queue
	Remove(ctx context.Context, eventID string) error
	// Retry retries an event from the dead letter queue
	Retry(ctx context.Context, eventID string) error
	// Clear clears all events from the dead letter queue
	Clear(ctx context.Context) error
	// Count returns the number of events in the dead letter queue
	Count(ctx context.Context) (int64, error)
}

// DeadLetterEvent represents an event in the dead letter queue
type DeadLetterEvent struct {
	ID        string    `json:"id"`
	Event     Event     `json:"event"`
	Reason    string    `json:"reason"`
	Timestamp time.Time `json:"timestamp"`
	Retries   int       `json:"retries"`
}

// EventHandlerRegistry represents a registry for event handlers
type EventHandlerRegistry interface {
	// RegisterHandler registers an event handler
	RegisterHandler(eventType string, handler EventHandler) error
	// UnregisterHandler unregisters an event handler
	UnregisterHandler(eventType, handlerName string) error
	// GetHandlers returns handlers for a specific event type
	GetHandlers(eventType string) []EventHandler
	// GetAllHandlers returns all registered handlers
	GetAllHandlers() map[string][]EventHandler
	// HandlerCount returns the number of registered handlers
	HandlerCount() int
}

// InMemoryEventHandlerRegistry represents an in-memory event handler registry
type InMemoryEventHandlerRegistry struct {
	handlers map[string][]EventHandler
	mu       sync.RWMutex
}

// NewInMemoryEventHandlerRegistry creates a new in-memory event handler registry
func NewInMemoryEventHandlerRegistry() *InMemoryEventHandlerRegistry {
	return &InMemoryEventHandlerRegistry{
		handlers: make(map[string][]EventHandler),
	}
}

// RegisterHandler registers an event handler
func (r *InMemoryEventHandlerRegistry) RegisterHandler(eventType string, handler EventHandler) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	
	// Check if handler already exists
	for _, h := range r.handlers[eventType] {
		if h.HandlerName() == handler.HandlerName() {
			return fmt.Errorf("handler '%s' already registered for event type '%s'", handler.HandlerName(), eventType)
		}
	}
	
	r.handlers[eventType] = append(r.handlers[eventType], handler)
	return nil
}

// UnregisterHandler unregisters an event handler
func (r *InMemoryEventHandlerRegistry) UnregisterHandler(eventType, handlerName string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	
	handlers := r.handlers[eventType]
	for i, handler := range handlers {
		if handler.HandlerName() == handlerName {
			r.handlers[eventType] = append(handlers[:i], handlers[i+1:]...)
			return nil
		}
	}
	
	return fmt.Errorf("handler '%s' not found for event type '%s'", handlerName, eventType)
}

// GetHandlers returns handlers for a specific event type
func (r *InMemoryEventHandlerRegistry) GetHandlers(eventType string) []EventHandler {
	r.mu.RLock()
	defer r.mu.RUnlock()
	
	handlers := make([]EventHandler, len(r.handlers[eventType]))
	copy(handlers, r.handlers[eventType])
	return handlers
}

// GetAllHandlers returns all registered handlers
func (r *InMemoryEventHandlerRegistry) GetAllHandlers() map[string][]EventHandler {
	r.mu.RLock()
	defer r.mu.RUnlock()
	
	allHandlers := make(map[string][]EventHandler)
	for eventType, handlers := range r.handlers {
		allHandlers[eventType] = make([]EventHandler, len(handlers))
		copy(allHandlers[eventType], handlers)
	}
	return allHandlers
}

// HandlerCount returns the number of registered handlers
func (r *InMemoryEventHandlerRegistry) HandlerCount() int {
	r.mu.RLock()
	defer r.mu.RUnlock()
	
	count := 0
	for _, handlers := range r.handlers {
		count += len(handlers)
	}
	return count
}

// InMemoryDeadLetterQueue represents an in-memory dead letter queue
type InMemoryDeadLetterQueue struct {
	events map[string]*DeadLetterEvent
	mu     sync.RWMutex
}

// NewInMemoryDeadLetterQueue creates a new in-memory dead letter queue
func NewInMemoryDeadLetterQueue() *InMemoryDeadLetterQueue {
	return &InMemoryDeadLetterQueue{
		events: make(map[string]*DeadLetterEvent),
	}
}

// Add adds an event to the dead letter queue
func (dlq *InMemoryDeadLetterQueue) Add(ctx context.Context, event Event, reason string) error {
	dlq.mu.Lock()
	defer dlq.mu.Unlock()
	
	dlEvent := &DeadLetterEvent{
		ID:        generateEventID(),
		Event:     event,
		Reason:    reason,
		Timestamp: time.Now(),
		Retries:   0,
	}
	
	dlq.events[dlEvent.ID] = dlEvent
	return nil
}

// Get retrieves events from the dead letter queue
func (dlq *InMemoryDeadLetterQueue) Get(ctx context.Context, limit int) ([]DeadLetterEvent, error) {
	dlq.mu.RLock()
	defer dlq.mu.RUnlock()
	
	events := make([]DeadLetterEvent, 0, limit)
	count := 0
	
	for _, event := range dlq.events {
		if count >= limit {
			break
		}
		events = append(events, *event)
		count++
	}
	
	return events, nil
}

// Remove removes an event from the dead letter queue
func (dlq *InMemoryDeadLetterQueue) Remove(ctx context.Context, eventID string) error {
	dlq.mu.Lock()
	defer dlq.mu.Unlock()
	
	if _, exists := dlq.events[eventID]; !exists {
		return fmt.Errorf("event with ID '%s' not found in dead letter queue", eventID)
	}
	
	delete(dlq.events, eventID)
	return nil
}

// Retry retries an event from the dead letter queue
func (dlq *InMemoryDeadLetterQueue) Retry(ctx context.Context, eventID string) error {
	dlq.mu.Lock()
	defer dlq.mu.Unlock()
	
	dlEvent, exists := dlq.events[eventID]
	if !exists {
		return fmt.Errorf("event with ID '%s' not found in dead letter queue", eventID)
	}
	
	dlEvent.Retries++
	return nil
}

// Clear clears all events from the dead letter queue
func (dlq *InMemoryDeadLetterQueue) Clear(ctx context.Context) error {
	dlq.mu.Lock()
	defer dlq.mu.Unlock()
	
	dlq.events = make(map[string]*DeadLetterEvent)
	return nil
}

// Count returns the number of events in the dead letter queue
func (dlq *InMemoryDeadLetterQueue) Count(ctx context.Context) (int64, error) {
	dlq.mu.RLock()
	defer dlq.mu.RUnlock()
	
	return int64(len(dlq.events)), nil
}

// AsyncProcessorConfig represents configuration for async event processor
type AsyncProcessorConfig struct {
	// MaxWorkers is the maximum number of worker goroutines
	MaxWorkers int
	// BufferSize is the size of the event buffer
	BufferSize int
	// BatchSize is the size of event batches for batch processing
	BatchSize int
	// BatchTimeout is the timeout for batch processing
	BatchTimeout time.Duration
	// RetryAttempts is the number of retry attempts for failed events
	RetryAttempts int
	// RetryDelay is the delay between retry attempts
	RetryDelay time.Duration
	// EnableDeadLetterQueue enables dead letter queue for failed events
	EnableDeadLetterQueue bool
	// EnableMetrics enables metrics collection
	EnableMetrics bool
	// ErrorHandler handles errors that occur during event processing
	ErrorHandler func(ctx context.Context, event Event, err error)
}

// DefaultAsyncProcessorConfig returns a default async processor configuration
func DefaultAsyncProcessorConfig() *AsyncProcessorConfig {
	return &AsyncProcessorConfig{
		MaxWorkers:            10,
		BufferSize:            1000,
		BatchSize:             100,
		BatchTimeout:          5 * time.Second,
		RetryAttempts:         3,
		RetryDelay:            1 * time.Second,
		EnableDeadLetterQueue: true,
		EnableMetrics:         true,
		ErrorHandler: func(ctx context.Context, event Event, err error) {
			log.Printf("Async event processing error: event=%s, error=%v", event.EventType(), err)
		},
	}
}

// DefaultAsyncEventProcessor represents a default async event processor
type DefaultAsyncEventProcessor struct {
	config           *AsyncProcessorConfig
	registry         EventHandlerRegistry
	deadLetterQueue  DeadLetterQueue
	eventQueue       chan Event
	batchQueue       chan []Event
	workerPool       chan struct{}
	mu               sync.RWMutex
	running          bool
	cancel           context.CancelFunc
	wg               sync.WaitGroup
	metrics          *AsyncProcessorMetrics
}

// AsyncProcessorMetrics represents metrics for async event processor
type AsyncProcessorMetrics struct {
	mu                    sync.RWMutex
	EventsProcessed       int64
	EventsFailed          int64
	BatchesProcessed      int64
	BatchesFailed         int64
	DeadLetterEvents      int64
	AverageProcessingTime time.Duration
	LastEventTime         time.Time
	LastErrorTime         time.Time
	LastError             string
}

// NewDefaultAsyncEventProcessor creates a new default async event processor
func NewDefaultAsyncEventProcessor(config *AsyncProcessorConfig, registry EventHandlerRegistry, deadLetterQueue DeadLetterQueue) *DefaultAsyncEventProcessor {
	if config == nil {
		config = DefaultAsyncProcessorConfig()
	}
	if registry == nil {
		registry = NewInMemoryEventHandlerRegistry()
	}
	if deadLetterQueue == nil {
		deadLetterQueue = NewInMemoryDeadLetterQueue()
	}
	
	return &DefaultAsyncEventProcessor{
		config:          config,
		registry:        registry,
		deadLetterQueue: deadLetterQueue,
		eventQueue:      make(chan Event, config.BufferSize),
		batchQueue:      make(chan []Event, config.BufferSize/config.BatchSize),
		workerPool:      make(chan struct{}, config.MaxWorkers),
		metrics:         &AsyncProcessorMetrics{},
	}
}

// ProcessAsync processes an event asynchronously
func (p *DefaultAsyncEventProcessor) ProcessAsync(ctx context.Context, event Event) error {
	if !p.isRunning() {
		return fmt.Errorf("async event processor is not running")
	}
	
	select {
	case p.eventQueue <- event:
		p.updateMetrics(func(m *AsyncProcessorMetrics) {
			m.LastEventTime = time.Now()
		})
		return nil
	case <-ctx.Done():
		return ctx.Err()
	default:
		return fmt.Errorf("event queue is full")
	}
}

// ProcessBatch processes multiple events in a batch
func (p *DefaultAsyncEventProcessor) ProcessBatch(ctx context.Context, events []Event) error {
	if !p.isRunning() {
		return fmt.Errorf("async event processor is not running")
	}
	
	select {
	case p.batchQueue <- events:
		p.updateMetrics(func(m *AsyncProcessorMetrics) {
			m.LastEventTime = time.Now()
		})
		return nil
	case <-ctx.Done():
		return ctx.Err()
	default:
		return fmt.Errorf("batch queue is full")
	}
}

// Start starts the async processor
func (p *DefaultAsyncEventProcessor) Start(ctx context.Context) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	
	if p.running {
		return fmt.Errorf("async event processor is already running")
	}
	
	ctx, cancel := context.WithCancel(ctx)
	p.cancel = cancel
	p.running = true
	
	// Start event workers
	for i := 0; i < p.config.MaxWorkers; i++ {
		p.wg.Add(1)
		go p.eventWorker(ctx)
	}
	
	// Start batch worker
	p.wg.Add(1)
	go p.batchWorker(ctx)
	
	// Start batch collector
	p.wg.Add(1)
	go p.batchCollector(ctx)
	
	return nil
}

// Stop stops the async processor
func (p *DefaultAsyncEventProcessor) Stop(ctx context.Context) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	
	if !p.running {
		return nil
	}
	
	p.running = false
	if p.cancel != nil {
		p.cancel()
	}
	
	// Wait for workers to finish with timeout
	done := make(chan struct{})
	go func() {
		p.wg.Wait()
		close(done)
	}()
	
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// Health returns the health status of the processor
func (p *DefaultAsyncEventProcessor) Health() map[string]interface{} {
	p.mu.RLock()
	defer p.mu.RUnlock()
	
	p.metrics.mu.RLock()
	defer p.metrics.mu.RUnlock()
	
	dlqCount, _ := p.deadLetterQueue.Count(context.Background())
	
	return map[string]interface{}{
		"running":               p.running,
		"registered_handlers":   p.registry.HandlerCount(),
		"event_queue_size":      len(p.eventQueue),
		"event_queue_capacity":  cap(p.eventQueue),
		"batch_queue_size":      len(p.batchQueue),
		"batch_queue_capacity":  cap(p.batchQueue),
		"worker_pool_size":      cap(p.workerPool),
		"dead_letter_count":     dlqCount,
		"last_event_time":       p.metrics.LastEventTime,
		"last_error_time":       p.metrics.LastErrorTime,
		"last_error":            p.metrics.LastError,
	}
}

// Metrics returns metrics about the processor
func (p *DefaultAsyncEventProcessor) Metrics() map[string]interface{} {
	p.metrics.mu.RLock()
	defer p.metrics.mu.RUnlock()
	
	return map[string]interface{}{
		"events_processed":        p.metrics.EventsProcessed,
		"events_failed":           p.metrics.EventsFailed,
		"batches_processed":       p.metrics.BatchesProcessed,
		"batches_failed":          p.metrics.BatchesFailed,
		"dead_letter_events":      p.metrics.DeadLetterEvents,
		"average_processing_time": p.metrics.AverageProcessingTime,
		"last_event_time":         p.metrics.LastEventTime,
		"last_error_time":         p.metrics.LastErrorTime,
		"last_error":              p.metrics.LastError,
	}
}

// isRunning returns true if the processor is running
func (p *DefaultAsyncEventProcessor) isRunning() bool {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return p.running
}

// updateMetrics updates the metrics with the given function
func (p *DefaultAsyncEventProcessor) updateMetrics(fn func(*AsyncProcessorMetrics)) {
	p.metrics.mu.Lock()
	defer p.metrics.mu.Unlock()
	fn(p.metrics)
}

// eventWorker processes individual events
func (p *DefaultAsyncEventProcessor) eventWorker(ctx context.Context) {
	defer p.wg.Done()
	
	for {
		select {
		case event := <-p.eventQueue:
			p.processEvent(ctx, event)
		case <-ctx.Done():
			return
		}
	}
}

// batchWorker processes event batches
func (p *DefaultAsyncEventProcessor) batchWorker(ctx context.Context) {
	defer p.wg.Done()
	
	for {
		select {
		case batch := <-p.batchQueue:
			p.processBatch(ctx, batch)
		case <-ctx.Done():
			return
		}
	}
}

// batchCollector collects events into batches
func (p *DefaultAsyncEventProcessor) batchCollector(ctx context.Context) {
	defer p.wg.Done()
	
	batch := make([]Event, 0, p.config.BatchSize)
	ticker := time.NewTicker(p.config.BatchTimeout)
	defer ticker.Stop()
	
	for {
		select {
		case event := <-p.eventQueue:
			batch = append(batch, event)
			if len(batch) >= p.config.BatchSize {
				p.sendBatch(ctx, batch)
				batch = make([]Event, 0, p.config.BatchSize)
			}
		case <-ticker.C:
			if len(batch) > 0 {
				p.sendBatch(ctx, batch)
				batch = make([]Event, 0, p.config.BatchSize)
			}
		case <-ctx.Done():
			if len(batch) > 0 {
				p.sendBatch(ctx, batch)
			}
			return
		}
	}
}

// sendBatch sends a batch to the batch queue
func (p *DefaultAsyncEventProcessor) sendBatch(ctx context.Context, batch []Event) {
	batchCopy := make([]Event, len(batch))
	copy(batchCopy, batch)
	
	select {
	case p.batchQueue <- batchCopy:
	case <-ctx.Done():
	}
}

// processEvent processes a single event
func (p *DefaultAsyncEventProcessor) processEvent(ctx context.Context, event Event) {
	start := time.Now()
	defer func() {
		duration := time.Since(start)
		p.updateMetrics(func(m *AsyncProcessorMetrics) {
			m.AverageProcessingTime = (m.AverageProcessingTime + duration) / 2
		})
	}()
	
	// Acquire worker from pool
	select {
	case p.workerPool <- struct{}{}:
		defer func() { <-p.workerPool }()
	case <-ctx.Done():
		return
	}
	
	// Get handlers for the event type
	handlers := p.registry.GetHandlers(event.EventType())
	if len(handlers) == 0 {
		return
	}
	
	// Process event with each handler
	for _, handler := range handlers {
		if err := p.processWithHandler(ctx, event, handler); err != nil {
			p.updateMetrics(func(m *AsyncProcessorMetrics) {
				m.EventsFailed++
				m.LastErrorTime = time.Now()
				m.LastError = err.Error()
			})
			
			if p.config.ErrorHandler != nil {
				p.config.ErrorHandler(ctx, event, err)
			}
			
			// Add to dead letter queue if enabled
			if p.config.EnableDeadLetterQueue {
				if dlqErr := p.deadLetterQueue.Add(ctx, event, err.Error()); dlqErr == nil {
					p.updateMetrics(func(m *AsyncProcessorMetrics) {
						m.DeadLetterEvents++
					})
				}
			}
		} else {
			p.updateMetrics(func(m *AsyncProcessorMetrics) {
				m.EventsProcessed++
			})
		}
	}
}

// processBatch processes a batch of events
func (p *DefaultAsyncEventProcessor) processBatch(ctx context.Context, batch []Event) {
	start := time.Now()
	defer func() {
		duration := time.Since(start)
		p.updateMetrics(func(m *AsyncProcessorMetrics) {
			m.AverageProcessingTime = (m.AverageProcessingTime + duration) / 2
		})
	}()
	
	// Acquire worker from pool
	select {
	case p.workerPool <- struct{}{}:
		defer func() { <-p.workerPool }()
	case <-ctx.Done():
		return
	}
	
	// Group events by type
	eventsByType := make(map[string][]Event)
	for _, event := range batch {
		eventsByType[event.EventType()] = append(eventsByType[event.EventType()], event)
	}
	
	// Process each event type
	var batchError error
	for eventType, events := range eventsByType {
		handlers := p.registry.GetHandlers(eventType)
		for _, handler := range handlers {
			// Check if handler supports batch processing
			if batchHandler, ok := handler.(BatchEventHandler); ok {
				if err := batchHandler.HandleBatch(ctx, events); err != nil {
					batchError = err
					break
				}
			} else {
				// Process events individually
				for _, event := range events {
					if err := p.processWithHandler(ctx, event, handler); err != nil {
						batchError = err
						break
					}
				}
			}
			if batchError != nil {
				break
			}
		}
		if batchError != nil {
			break
		}
	}
	
	if batchError != nil {
		p.updateMetrics(func(m *AsyncProcessorMetrics) {
			m.BatchesFailed++
			m.LastErrorTime = time.Now()
			m.LastError = batchError.Error()
		})
		
		// Add failed events to dead letter queue
		if p.config.EnableDeadLetterQueue {
			for _, event := range batch {
				if dlqErr := p.deadLetterQueue.Add(ctx, event, batchError.Error()); dlqErr == nil {
					p.updateMetrics(func(m *AsyncProcessorMetrics) {
						m.DeadLetterEvents++
					})
				}
			}
		}
	} else {
		p.updateMetrics(func(m *AsyncProcessorMetrics) {
			m.BatchesProcessed++
			m.EventsProcessed += int64(len(batch))
		})
	}
}

// processWithHandler processes an event with a specific handler with retry logic
func (p *DefaultAsyncEventProcessor) processWithHandler(ctx context.Context, event Event, handler EventHandler) error {
	var lastError error
	
	for attempt := 0; attempt <= p.config.RetryAttempts; attempt++ {
		if attempt > 0 {
			// Wait before retry
			select {
			case <-time.After(p.config.RetryDelay):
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
		if !p.isRetryableError(err) {
			break
		}
	}
	
	return lastError
}

// isRetryableError determines if an error is retryable
func (p *DefaultAsyncEventProcessor) isRetryableError(err error) bool {
	// Simple implementation - consider all errors retryable except context errors
	if err == context.Canceled || err == context.DeadlineExceeded {
		return false
	}
	return true
}

// BatchEventHandler represents a handler that can process events in batches
type BatchEventHandler interface {
	EventHandler
	// HandleBatch processes multiple events in a batch
	HandleBatch(ctx context.Context, events []Event) error
}

// Concrete event handlers for payment gateway domain

// PaymentEventHandler handles payment-related events
type PaymentEventHandler struct {
	name string
}

// NewPaymentEventHandler creates a new payment event handler
func NewPaymentEventHandler() *PaymentEventHandler {
	return &PaymentEventHandler{
		name: "payment-event-handler",
	}
}

// Handle processes a payment event
func (h *PaymentEventHandler) Handle(ctx context.Context, event Event) error {
	paymentEvent, ok := event.(*PaymentEvent)
	if !ok {
		return fmt.Errorf("expected PaymentEvent, got %T", event)
	}
	
	// Process payment event based on type
	switch event.EventType() {
	case "payment.created":
		return h.handlePaymentCreated(ctx, paymentEvent)
	case "payment.processed":
		return h.handlePaymentProcessed(ctx, paymentEvent)
	case "payment.failed":
		return h.handlePaymentFailed(ctx, paymentEvent)
	case "payment.refunded":
		return h.handlePaymentRefunded(ctx, paymentEvent)
	default:
		return fmt.Errorf("unknown payment event type: %s", event.EventType())
	}
}

// CanHandle returns true if the handler can process the event
func (h *PaymentEventHandler) CanHandle(event Event) bool {
	_, ok := event.(*PaymentEvent)
	return ok
}

// HandlerName returns the name of the handler
func (h *PaymentEventHandler) HandlerName() string {
	return h.name
}

// handlePaymentCreated handles payment created events
func (h *PaymentEventHandler) handlePaymentCreated(ctx context.Context, event *PaymentEvent) error {
	log.Printf("Processing payment created: ID=%s, Amount=%f, Currency=%s", event.PaymentID, event.Amount, event.Currency)
	// Add your payment created logic here
	return nil
}

// handlePaymentProcessed handles payment processed events
func (h *PaymentEventHandler) handlePaymentProcessed(ctx context.Context, event *PaymentEvent) error {
	log.Printf("Processing payment processed: ID=%s, Status=%s", event.PaymentID, event.Status)
	// Add your payment processed logic here
	return nil
}

// handlePaymentFailed handles payment failed events
func (h *PaymentEventHandler) handlePaymentFailed(ctx context.Context, event *PaymentEvent) error {
	log.Printf("Processing payment failed: ID=%s, Status=%s", event.PaymentID, event.Status)
	// Add your payment failed logic here
	return nil
}

// handlePaymentRefunded handles payment refunded events
func (h *PaymentEventHandler) handlePaymentRefunded(ctx context.Context, event *PaymentEvent) error {
	log.Printf("Processing payment refunded: ID=%s, Amount=%f", event.PaymentID, event.Amount)
	// Add your payment refunded logic here
	return nil
}

// UserEventHandler handles user-related events
type UserEventHandler struct {
	name string
}

// NewUserEventHandler creates a new user event handler
func NewUserEventHandler() *UserEventHandler {
	return &UserEventHandler{
		name: "user-event-handler",
	}
}

// Handle processes a user event
func (h *UserEventHandler) Handle(ctx context.Context, event Event) error {
	userEvent, ok := event.(*UserEvent)
	if !ok {
		return fmt.Errorf("expected UserEvent, got %T", event)
	}
	
	// Process user event based on type
	switch event.EventType() {
	case "user.created":
		return h.handleUserCreated(ctx, userEvent)
	case "user.updated":
		return h.handleUserUpdated(ctx, userEvent)
	case "user.deleted":
		return h.handleUserDeleted(ctx, userEvent)
	case "user.login":
		return h.handleUserLogin(ctx, userEvent)
	case "user.logout":
		return h.handleUserLogout(ctx, userEvent)
	default:
		return fmt.Errorf("unknown user event type: %s", event.EventType())
	}
}

// CanHandle returns true if the handler can process the event
func (h *UserEventHandler) CanHandle(event Event) bool {
	_, ok := event.(*UserEvent)
	return ok
}

// HandlerName returns the name of the handler
func (h *UserEventHandler) HandlerName() string {
	return h.name
}

// handleUserCreated handles user created events
func (h *UserEventHandler) handleUserCreated(ctx context.Context, event *UserEvent) error {
	log.Printf("Processing user created: ID=%s, Username=%s, Email=%s", event.UserID, event.Username, event.Email)
	// Add your user created logic here
	return nil
}

// handleUserUpdated handles user updated events
func (h *UserEventHandler) handleUserUpdated(ctx context.Context, event *UserEvent) error {
	log.Printf("Processing user updated: ID=%s, Action=%s", event.UserID, event.Action)
	// Add your user updated logic here
	return nil
}

// handleUserDeleted handles user deleted events
func (h *UserEventHandler) handleUserDeleted(ctx context.Context, event *UserEvent) error {
	log.Printf("Processing user deleted: ID=%s", event.UserID)
	// Add your user deleted logic here
	return nil
}

// handleUserLogin handles user login events
func (h *UserEventHandler) handleUserLogin(ctx context.Context, event *UserEvent) error {
	log.Printf("Processing user login: ID=%s, Username=%s", event.UserID, event.Username)
	// Add your user login logic here
	return nil
}

// handleUserLogout handles user logout events
func (h *UserEventHandler) handleUserLogout(ctx context.Context, event *UserEvent) error {
	log.Printf("Processing user logout: ID=%s, Username=%s", event.UserID, event.Username)
	// Add your user logout logic here
	return nil
}

// TransactionEventHandler handles transaction-related events
type TransactionEventHandler struct {
	name string
}

// NewTransactionEventHandler creates a new transaction event handler
func NewTransactionEventHandler() *TransactionEventHandler {
	return &TransactionEventHandler{
		name: "transaction-event-handler",
	}
}

// Handle processes a transaction event
func (h *TransactionEventHandler) Handle(ctx context.Context, event Event) error {
	transactionEvent, ok := event.(*TransactionEvent)
	if !ok {
		return fmt.Errorf("expected TransactionEvent, got %T", event)
	}
	
	// Process transaction event based on type
	switch event.EventType() {
	case "transaction.started":
		return h.handleTransactionStarted(ctx, transactionEvent)
	case "transaction.completed":
		return h.handleTransactionCompleted(ctx, transactionEvent)
	case "transaction.failed":
		return h.handleTransactionFailed(ctx, transactionEvent)
	case "transaction.cancelled":
		return h.handleTransactionCancelled(ctx, transactionEvent)
	default:
		return fmt.Errorf("unknown transaction event type: %s", event.EventType())
	}
}

// CanHandle returns true if the handler can process the event
func (h *TransactionEventHandler) CanHandle(event Event) bool {
	_, ok := event.(*TransactionEvent)
	return ok
}

// HandlerName returns the name of the handler
func (h *TransactionEventHandler) HandlerName() string {
	return h.name
}

// handleTransactionStarted handles transaction started events
func (h *TransactionEventHandler) handleTransactionStarted(ctx context.Context, event *TransactionEvent) error {
	log.Printf("Processing transaction started: ID=%s, PaymentID=%s, Amount=%f", event.TransactionID, event.PaymentID, event.Amount)
	// Add your transaction started logic here
	return nil
}

// handleTransactionCompleted handles transaction completed events
func (h *TransactionEventHandler) handleTransactionCompleted(ctx context.Context, event *TransactionEvent) error {
	log.Printf("Processing transaction completed: ID=%s, Status=%s, Gateway=%s", event.TransactionID, event.Status, event.Gateway)
	// Add your transaction completed logic here
	return nil
}

// handleTransactionFailed handles transaction failed events
func (h *TransactionEventHandler) handleTransactionFailed(ctx context.Context, event *TransactionEvent) error {
	log.Printf("Processing transaction failed: ID=%s, Status=%s", event.TransactionID, event.Status)
	// Add your transaction failed logic here
	return nil
}

// handleTransactionCancelled handles transaction cancelled events
func (h *TransactionEventHandler) handleTransactionCancelled(ctx context.Context, event *TransactionEvent) error {
	log.Printf("Processing transaction cancelled: ID=%s", event.TransactionID)
	// Add your transaction cancelled logic here
	return nil
}

// AuditEventHandler handles audit-related events
type AuditEventHandler struct {
	name string
}

// NewAuditEventHandler creates a new audit event handler
func NewAuditEventHandler() *AuditEventHandler {
	return &AuditEventHandler{
		name: "audit-event-handler",
	}
}

// Handle processes an audit event
func (h *AuditEventHandler) Handle(ctx context.Context, event Event) error {
	auditEvent, ok := event.(*AuditEvent)
	if !ok {
		return fmt.Errorf("expected AuditEvent, got %T", event)
	}
	
	// Process audit event based on type
	switch event.EventType() {
	case "audit.login":
		return h.handleAuditLogin(ctx, auditEvent)
	case "audit.logout":
		return h.handleAuditLogout(ctx, auditEvent)
	case "audit.access":
		return h.handleAuditAccess(ctx, auditEvent)
	case "audit.modification":
		return h.handleAuditModification(ctx, auditEvent)
	case "audit.security":
		return h.handleAuditSecurity(ctx, auditEvent)
	default:
		return fmt.Errorf("unknown audit event type: %s", event.EventType())
	}
}

// CanHandle returns true if the handler can process the event
func (h *AuditEventHandler) CanHandle(event Event) bool {
	_, ok := event.(*AuditEvent)
	return ok
}

// HandlerName returns the name of the handler
func (h *AuditEventHandler) HandlerName() string {
	return h.name
}

// handleAuditLogin handles audit login events
func (h *AuditEventHandler) handleAuditLogin(ctx context.Context, event *AuditEvent) error {
	log.Printf("Processing audit login: UserID=%s, Action=%s, IPAddress=%s", event.UserID, event.Action, event.IPAddress)
	// Add your audit login logic here
	return nil
}

// handleAuditLogout handles audit logout events
func (h *AuditEventHandler) handleAuditLogout(ctx context.Context, event *AuditEvent) error {
	log.Printf("Processing audit logout: UserID=%s, Action=%s", event.UserID, event.Action)
	// Add your audit logout logic here
	return nil
}

// handleAuditAccess handles audit access events
func (h *AuditEventHandler) handleAuditAccess(ctx context.Context, event *AuditEvent) error {
	log.Printf("Processing audit access: UserID=%s, Resource=%s, Action=%s", event.UserID, event.Resource, event.Action)
	// Add your audit access logic here
	return nil
}

// handleAuditModification handles audit modification events
func (h *AuditEventHandler) handleAuditModification(ctx context.Context, event *AuditEvent) error {
	log.Printf("Processing audit modification: UserID=%s, Resource=%s, Action=%s", event.UserID, event.Resource, event.Action)
	// Add your audit modification logic here
	return nil
}

// handleAuditSecurity handles audit security events
func (h *AuditEventHandler) handleAuditSecurity(ctx context.Context, event *AuditEvent) error {
	log.Printf("Processing audit security: UserID=%s, Action=%s, IPAddress=%s", event.UserID, event.Action, event.IPAddress)
	// Add your audit security logic here
	return nil
}

// BatchPaymentEventHandler handles payment events in batches
type BatchPaymentEventHandler struct {
	*PaymentEventHandler
}

// NewBatchPaymentEventHandler creates a new batch payment event handler
func NewBatchPaymentEventHandler() *BatchPaymentEventHandler {
	return &BatchPaymentEventHandler{
		PaymentEventHandler: NewPaymentEventHandler(),
	}
}

// HandleBatch processes multiple payment events in a batch
func (h *BatchPaymentEventHandler) HandleBatch(ctx context.Context, events []Event) error {
	log.Printf("Processing batch of %d payment events", len(events))
	
	// Group events by type for efficient batch processing
	eventsByType := make(map[string][]*PaymentEvent)
	for _, event := range events {
		paymentEvent, ok := event.(*PaymentEvent)
		if !ok {
			continue
		}
		eventsByType[event.EventType()] = append(eventsByType[event.EventType()], paymentEvent)
	}
	
	// Process each event type in batch
	for eventType, paymentEvents := range eventsByType {
		switch eventType {
		case "payment.created":
			if err := h.handlePaymentCreatedBatch(ctx, paymentEvents); err != nil {
				return err
			}
		case "payment.processed":
			if err := h.handlePaymentProcessedBatch(ctx, paymentEvents); err != nil {
				return err
			}
		case "payment.failed":
			if err := h.handlePaymentFailedBatch(ctx, paymentEvents); err != nil {
				return err
			}
		case "payment.refunded":
			if err := h.handlePaymentRefundedBatch(ctx, paymentEvents); err != nil {
				return err
			}
		}
	}
	
	return nil
}

// handlePaymentCreatedBatch handles batch of payment created events
func (h *BatchPaymentEventHandler) handlePaymentCreatedBatch(ctx context.Context, events []*PaymentEvent) error {
	log.Printf("Processing batch of %d payment created events", len(events))
	// Add your batch payment created logic here
	return nil
}

// handlePaymentProcessedBatch handles batch of payment processed events
func (h *BatchPaymentEventHandler) handlePaymentProcessedBatch(ctx context.Context, events []*PaymentEvent) error {
	log.Printf("Processing batch of %d payment processed events", len(events))
	// Add your batch payment processed logic here
	return nil
}

// handlePaymentFailedBatch handles batch of payment failed events
func (h *BatchPaymentEventHandler) handlePaymentFailedBatch(ctx context.Context, events []*PaymentEvent) error {
	log.Printf("Processing batch of %d payment failed events", len(events))
	// Add your batch payment failed logic here
	return nil
}

// handlePaymentRefundedBatch handles batch of payment refunded events
func (h *BatchPaymentEventHandler) handlePaymentRefundedBatch(ctx context.Context, events []*PaymentEvent) error {
	log.Printf("Processing batch of %d payment refunded events", len(events))
	// Add your batch payment refunded logic here
	return nil
}

// NotificationEventHandler handles notification events
type NotificationEventHandler struct {
	name string
}

// NewNotificationEventHandler creates a new notification event handler
func NewNotificationEventHandler() *NotificationEventHandler {
	return &NotificationEventHandler{
		name: "notification-event-handler",
	}
}

// Handle processes a notification event
func (h *NotificationEventHandler) Handle(ctx context.Context, event Event) error {
	// Handle any event type for notifications
	switch event.EventType() {
	case "payment.created", "payment.processed", "payment.failed", "payment.refunded":
		return h.handlePaymentNotification(ctx, event)
	case "user.created", "user.updated", "user.deleted":
		return h.handleUserNotification(ctx, event)
	case "transaction.started", "transaction.completed", "transaction.failed":
		return h.handleTransactionNotification(ctx, event)
	default:
		return h.handleGenericNotification(ctx, event)
	}
}

// CanHandle returns true if the handler can process the event
func (h *NotificationEventHandler) CanHandle(event Event) bool {
	// This handler can handle any event for notifications
	return true
}

// HandlerName returns the name of the handler
func (h *NotificationEventHandler) HandlerName() string {
	return h.name
}

// handlePaymentNotification handles payment notification events
func (h *NotificationEventHandler) handlePaymentNotification(ctx context.Context, event Event) error {
	log.Printf("Sending payment notification: EventType=%s, EventID=%s", event.EventType(), event.EventID())
	// Add your payment notification logic here (email, SMS, push notification, etc.)
	return nil
}

// handleUserNotification handles user notification events
func (h *NotificationEventHandler) handleUserNotification(ctx context.Context, event Event) error {
	log.Printf("Sending user notification: EventType=%s, EventID=%s", event.EventType(), event.EventID())
	// Add your user notification logic here
	return nil
}

// handleTransactionNotification handles transaction notification events
func (h *NotificationEventHandler) handleTransactionNotification(ctx context.Context, event Event) error {
	log.Printf("Sending transaction notification: EventType=%s, EventID=%s", event.EventType(), event.EventID())
	// Add your transaction notification logic here
	return nil
}

// handleGenericNotification handles generic notification events
func (h *NotificationEventHandler) handleGenericNotification(ctx context.Context, event Event) error {
	log.Printf("Sending generic notification: EventType=%s, EventID=%s", event.EventType(), event.EventID())
	// Add your generic notification logic here
	return nil
}

// Helper functions for handler registration

// RegisterDefaultHandlers registers default event handlers
func RegisterDefaultHandlers(registry EventHandlerRegistry) error {
	// Register payment event handlers
	if err := registry.RegisterHandler("payment.created", NewPaymentEventHandler()); err != nil {
		return err
	}
	if err := registry.RegisterHandler("payment.processed", NewPaymentEventHandler()); err != nil {
		return err
	}
	if err := registry.RegisterHandler("payment.failed", NewPaymentEventHandler()); err != nil {
		return err
	}
	if err := registry.RegisterHandler("payment.refunded", NewPaymentEventHandler()); err != nil {
		return err
	}
	
	// Register user event handlers
	if err := registry.RegisterHandler("user.created", NewUserEventHandler()); err != nil {
		return err
	}
	if err := registry.RegisterHandler("user.updated", NewUserEventHandler()); err != nil {
		return err
	}
	if err := registry.RegisterHandler("user.deleted", NewUserEventHandler()); err != nil {
		return err
	}
	if err := registry.RegisterHandler("user.login", NewUserEventHandler()); err != nil {
		return err
	}
	if err := registry.RegisterHandler("user.logout", NewUserEventHandler()); err != nil {
		return err
	}
	
	// Register transaction event handlers
	if err := registry.RegisterHandler("transaction.started", NewTransactionEventHandler()); err != nil {
		return err
	}
	if err := registry.RegisterHandler("transaction.completed", NewTransactionEventHandler()); err != nil {
		return err
	}
	if err := registry.RegisterHandler("transaction.failed", NewTransactionEventHandler()); err != nil {
		return err
	}
	if err := registry.RegisterHandler("transaction.cancelled", NewTransactionEventHandler()); err != nil {
		return err
	}
	
	// Register audit event handlers
	if err := registry.RegisterHandler("audit.login", NewAuditEventHandler()); err != nil {
		return err
	}
	if err := registry.RegisterHandler("audit.logout", NewAuditEventHandler()); err != nil {
		return err
	}
	if err := registry.RegisterHandler("audit.access", NewAuditEventHandler()); err != nil {
		return err
	}
	if err := registry.RegisterHandler("audit.modification", NewAuditEventHandler()); err != nil {
		return err
	}
	if err := registry.RegisterHandler("audit.security", NewAuditEventHandler()); err != nil {
		return err
	}
	
	// Register notification handler for all event types
	notificationHandler := NewNotificationEventHandler()
	allEventTypes := []string{
		"payment.created", "payment.processed", "payment.failed", "payment.refunded",
		"user.created", "user.updated", "user.deleted", "user.login", "user.logout",
		"transaction.started", "transaction.completed", "transaction.failed", "transaction.cancelled",
		"audit.login", "audit.logout", "audit.access", "audit.modification", "audit.security",
	}
	
	for _, eventType := range allEventTypes {
		if err := registry.RegisterHandler(eventType, notificationHandler); err != nil {
			return err
		}
	}
	
	return nil
}

// Utility functions for event serialization

// SerializeEvent serializes an event to JSON
func SerializeEvent(event Event) ([]byte, error) {
	return json.Marshal(event)
}

// DeserializeEvent deserializes an event from JSON
func DeserializeEvent(data []byte, eventType string) (Event, error) {
	switch eventType {
	case "payment":
		var event PaymentEvent
		err := json.Unmarshal(data, &event)
		return &event, err
	case "user":
		var event UserEvent
		err := json.Unmarshal(data, &event)
		return &event, err
	case "transaction":
		var event TransactionEvent
		err := json.Unmarshal(data, &event)
		return &event, err
	case "audit":
		var event AuditEvent
		err := json.Unmarshal(data, &event)
		return &event, err
	default:
		var event BaseEvent
		err := json.Unmarshal(data, &event)
		return &event, err
	}
}

// Global async processor instance
var globalAsyncProcessor AsyncEventProcessor
var globalAsyncProcessorMu sync.RWMutex

// SetGlobalAsyncProcessor sets the global async processor instance
func SetGlobalAsyncProcessor(processor AsyncEventProcessor) {
	globalAsyncProcessorMu.Lock()
	defer globalAsyncProcessorMu.Unlock()
	globalAsyncProcessor = processor
}

// GetGlobalAsyncProcessor returns the global async processor instance
func GetGlobalAsyncProcessor() AsyncEventProcessor {
	globalAsyncProcessorMu.RLock()
	defer globalAsyncProcessorMu.RUnlock()
	return globalAsyncProcessor
}

// ProcessAsyncGlobal processes an event asynchronously using the global processor
func ProcessAsyncGlobal(ctx context.Context, event Event) error {
	processor := GetGlobalAsyncProcessor()
	if processor == nil {
		return fmt.Errorf("global async processor not initialized")
	}
	return processor.ProcessAsync(ctx, event)
}

// ProcessBatchGlobal processes multiple events in a batch using the global processor
func ProcessBatchGlobal(ctx context.Context, events []Event) error {
	processor := GetGlobalAsyncProcessor()
	if processor == nil {
		return fmt.Errorf("global async processor not initialized")
	}
	return processor.ProcessBatch(ctx, events)
}