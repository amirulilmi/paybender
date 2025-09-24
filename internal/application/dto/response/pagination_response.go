package response

import (
	"math"
	"time"
)

// ExtendedPaginationResponse represents enhanced pagination metadata
type ExtendedPaginationResponse struct {
	// Current page number (1-based)
	Page int `json:"page" example:"1"`
	// Number of items per page
	PageSize int `json:"page_size" example:"20"`
	// Total number of items
	TotalItems int64 `json:"total_items" example:"150"`
	// Total number of pages
	TotalPages int `json:"total_pages" example:"8"`
	// Whether there is a next page
	HasNext bool `json:"has_next" example:"true"`
	// Whether there is a previous page
	HasPrevious bool `json:"has_previous" example:"false"`
	// Next page number (null if no next page)
	NextPage *int `json:"next_page,omitempty" example:"2"`
	// Previous page number (null if no previous page)
	PreviousPage *int `json:"previous_page,omitempty" example:"null"`
	// First item index on current page (1-based)
	FirstItem int `json:"first_item" example:"1"`
	// Last item index on current page (1-based)
	LastItem int `json:"last_item" example:"20"`
}

// EnhancedPaginatedResponse represents an enhanced paginated response wrapper
type EnhancedPaginatedResponse[T any] struct {
	// The actual data items
	Data []T `json:"data"`
	// Pagination metadata
	Pagination ExtendedPaginationResponse `json:"pagination"`
	// Response metadata
	Metadata ResponseMetadata `json:"metadata"`
}

// ResponseMetadata represents additional response metadata
type ResponseMetadata struct {
	// Request timestamp
	Timestamp time.Time `json:"timestamp" example:"2024-01-15T10:30:00Z"`
	// Request ID for tracking
	RequestID string `json:"request_id,omitempty" example:"req_123456789"`
	// Response time in milliseconds
	ResponseTime int64 `json:"response_time_ms,omitempty" example:"150"`
	// API version
	Version string `json:"version,omitempty" example:"v1"`
	// Cache information
	CacheInfo *CacheInfo `json:"cache_info,omitempty"`
	// Rate limit information
	RateLimit *ExtendedRateLimitInfo `json:"rate_limit,omitempty"`
}

// CacheInfo represents cache-related metadata
type CacheInfo struct {
	// Whether the response was served from cache
	Cached bool `json:"cached" example:"true"`
	// Cache key used
	CacheKey string `json:"cache_key,omitempty" example:"users_page_1_size_20"`
	// Cache TTL in seconds
	TTL int64 `json:"ttl,omitempty" example:"300"`
	// Cache hit/miss status
	Status string `json:"status,omitempty" example:"hit"`
	// Cache timestamp
	CachedAt *time.Time `json:"cached_at,omitempty" example:"2024-01-15T10:25:00Z"`
}

// ExtendedRateLimitInfo represents enhanced rate limiting information
type ExtendedRateLimitInfo struct {
	// Rate limit for the current window
	Limit int `json:"limit" example:"1000"`
	// Remaining requests in the current window
	Remaining int `json:"remaining" example:"950"`
	// Time when the rate limit resets
	ResetAt time.Time `json:"reset_at" example:"2024-01-15T11:00:00Z"`
	// Seconds to wait before retrying
	RetryAfter int `json:"retry_after,omitempty" example:"300"`
	// Rate limit window in seconds
	Window int64 `json:"window" example:"3600"`
}

// SortInfo represents sorting information
type SortInfo struct {
	// Field being sorted by
	Field string `json:"field" example:"created_at"`
	// Sort direction (asc, desc)
	Direction string `json:"direction" example:"desc"`
}

// FilterInfo represents applied filters
type FilterInfo struct {
	// Filter field
	Field string `json:"field" example:"status"`
	// Filter operator
	Operator string `json:"operator" example:"eq"`
	// Filter value
	Value interface{} `json:"value"`
}

// SearchInfo represents search information
type SearchInfo struct {
	// Search query
	Query string `json:"query" example:"john"`
	// Fields searched
	Fields []string `json:"fields,omitempty" example:"[\"username\", \"email\", \"first_name\", \"last_name\"]"`
	// Search results count
	ResultsCount int64 `json:"results_count" example:"25"`
}

// AdvancedPaginatedResponse represents an advanced paginated response with additional metadata
type AdvancedPaginatedResponse[T any] struct {
	// The actual data items
	Data []T `json:"data"`
	// Pagination metadata
	Pagination ExtendedPaginationResponse `json:"pagination"`
	// Response metadata
	Metadata ResponseMetadata `json:"metadata"`
	// Applied sorting
	Sorting []SortInfo `json:"sorting,omitempty"`
	// Applied filters
	Filters []FilterInfo `json:"filters,omitempty"`
	// Search information
	Search *SearchInfo `json:"search,omitempty"`
	// Aggregation results
	Aggregations map[string]interface{} `json:"aggregations,omitempty"`
	// Performance metrics
	Performance *PerformanceInfo `json:"performance,omitempty"`
}

// PerformanceInfo represents performance metrics
type PerformanceInfo struct {
	// Database query time in milliseconds
	QueryTime int64 `json:"query_time_ms,omitempty" example:"45"`
	// Serialization time in milliseconds
	SerializationTime int64 `json:"serialization_time_ms,omitempty" example:"15"`
	// Total processing time in milliseconds
	ProcessingTime int64 `json:"processing_time_ms,omitempty" example:"75"`
	// Memory usage in bytes
	MemoryUsage int64 `json:"memory_usage_bytes,omitempty" example:"1048576"`
	// Number of database queries executed
	QueryCount int `json:"query_count,omitempty" example:"3"`
}

// CursorPaginationResponse represents cursor-based pagination metadata
type CursorPaginationResponse struct {
	// Current cursor
	Cursor string `json:"cursor,omitempty" example:"eyJpZCI6MTIzLCJjcmVhdGVkX2F0IjoiMjAyNC0wMS0xNVQxMDozMDowMFoifQ=="`
	// Next cursor (null if no more items)
	NextCursor *string `json:"next_cursor,omitempty" example:"eyJpZCI6MTQ0LCJjcmVhdGVkX2F0IjoiMjAyNC0wMS0xNVQxMTowMDowMFoifQ=="`
	// Previous cursor (null if at beginning)
	PreviousCursor *string `json:"previous_cursor,omitempty"`
	// Whether there are more items after this page
	HasMore bool `json:"has_more" example:"true"`
	// Number of items in current page
	PageSize int `json:"page_size" example:"20"`
	// Total count (optional, may be expensive to calculate)
	TotalCount *int64 `json:"total_count,omitempty" example:"150"`
}

// CursorPaginatedResponse represents a cursor-based paginated response
type CursorPaginatedResponse[T any] struct {
	// The actual data items
	Data []T `json:"data"`
	// Cursor pagination metadata
	Pagination CursorPaginationResponse `json:"pagination"`
	// Response metadata
	Metadata ResponseMetadata `json:"metadata"`
}

// StreamingResponse represents a streaming response for large datasets
type StreamingResponse[T any] struct {
	// Batch identifier
	BatchID string `json:"batch_id" example:"batch_123456"`
	// Batch sequence number
	Sequence int `json:"sequence" example:"1"`
	// Whether this is the last batch
	IsLast bool `json:"is_last" example:"false"`
	// Data items in this batch
	Data []T `json:"data"`
	// Batch metadata
	BatchInfo BatchInfo `json:"batch_info"`
}

// BatchInfo represents batch processing information
type BatchInfo struct {
	// Total number of batches
	TotalBatches int `json:"total_batches" example:"10"`
	// Current batch size
	BatchSize int `json:"batch_size" example:"100"`
	// Total items across all batches
	TotalItems int64 `json:"total_items" example:"950"`
	// Items processed so far
	ProcessedItems int64 `json:"processed_items" example:"100"`
	// Processing progress (0-100)
	Progress float64 `json:"progress" example:"10.5"`
	// Estimated time remaining in seconds
	EstimatedTimeRemaining *int64 `json:"estimated_time_remaining,omitempty" example:"45"`
}

// Constructor functions

// NewExtendedPaginationResponse creates a new extended pagination response
func NewExtendedPaginationResponse(page, pageSize int, totalItems int64) ExtendedPaginationResponse {
	totalPages := int(math.Ceil(float64(totalItems) / float64(pageSize)))
	hasNext := page < totalPages
	hasPrevious := page > 1
	
	var nextPage *int
	if hasNext {
		next := page + 1
		nextPage = &next
	}
	
	var previousPage *int
	if hasPrevious {
		prev := page - 1
		previousPage = &prev
	}
	
	firstItem := (page-1)*pageSize + 1
	lastItem := firstItem + pageSize - 1
	if int64(lastItem) > totalItems {
		lastItem = int(totalItems)
	}
	if totalItems == 0 {
		firstItem = 0
		lastItem = 0
	}
	
	return ExtendedPaginationResponse{
		Page:         page,
		PageSize:     pageSize,
		TotalItems:   totalItems,
		TotalPages:   totalPages,
		HasNext:      hasNext,
		HasPrevious:  hasPrevious,
		NextPage:     nextPage,
		PreviousPage: previousPage,
		FirstItem:    firstItem,
		LastItem:     lastItem,
	}
}

// NewEnhancedPaginatedResponse creates a new enhanced paginated response
func NewEnhancedPaginatedResponse[T any](data []T, page, pageSize int, totalItems int64, requestID string) *EnhancedPaginatedResponse[T] {
	return &EnhancedPaginatedResponse[T]{
		Data:       data,
		Pagination: NewExtendedPaginationResponse(page, pageSize, totalItems),
		Metadata: ResponseMetadata{
			Timestamp: time.Now().UTC(),
			RequestID: requestID,
			Version:   "v1",
		},
	}
}

// NewAdvancedPaginatedResponse creates a new advanced paginated response
func NewAdvancedPaginatedResponse[T any](data []T, page, pageSize int, totalItems int64, requestID string) *AdvancedPaginatedResponse[T] {
	return &AdvancedPaginatedResponse[T]{
		Data:       data,
		Pagination: NewExtendedPaginationResponse(page, pageSize, totalItems),
		Metadata: ResponseMetadata{
			Timestamp: time.Now().UTC(),
			RequestID: requestID,
			Version:   "v1",
		},
	}
}

// NewCursorPaginationResponse creates a new cursor pagination response
func NewCursorPaginationResponse(cursor string, nextCursor *string, hasMore bool, pageSize int, totalCount *int64) CursorPaginationResponse {
	return CursorPaginationResponse{
		Cursor:     cursor,
		NextCursor: nextCursor,
		HasMore:    hasMore,
		PageSize:   pageSize,
		TotalCount: totalCount,
	}
}

// NewCursorPaginatedResponse creates a new cursor-based paginated response
func NewCursorPaginatedResponse[T any](data []T, cursor string, nextCursor *string, hasMore bool, pageSize int, requestID string) *CursorPaginatedResponse[T] {
	return &CursorPaginatedResponse[T]{
		Data:       data,
		Pagination: NewCursorPaginationResponse(cursor, nextCursor, hasMore, pageSize, nil),
		Metadata: ResponseMetadata{
			Timestamp: time.Now().UTC(),
			RequestID: requestID,
			Version:   "v1",
		},
	}
}

// NewStreamingResponse creates a new streaming response
func NewStreamingResponse[T any](batchID string, sequence int, isLast bool, data []T, totalBatches int, totalItems int64) *StreamingResponse[T] {
	processedItems := int64(sequence * len(data))
	progress := float64(processedItems) / float64(totalItems) * 100
	
	return &StreamingResponse[T]{
		BatchID:  batchID,
		Sequence: sequence,
		IsLast:   isLast,
		Data:     data,
		BatchInfo: BatchInfo{
			TotalBatches:   totalBatches,
			BatchSize:      len(data),
			TotalItems:     totalItems,
			ProcessedItems: processedItems,
			Progress:       progress,
		},
	}
}

// Helper methods

// WithCacheInfo adds cache information to the response metadata
func (r *EnhancedPaginatedResponse[T]) WithCacheInfo(cached bool, cacheKey string, ttl int64) *EnhancedPaginatedResponse[T] {
	r.Metadata.CacheInfo = &CacheInfo{
		Cached:   cached,
		CacheKey: cacheKey,
		TTL:      ttl,
		Status:   "hit",
	}
	if cached {
		now := time.Now().UTC()
		r.Metadata.CacheInfo.CachedAt = &now
	}
	return r
}

// WithRateLimit adds rate limit information to the response metadata
func (r *EnhancedPaginatedResponse[T]) WithRateLimit(limit, remaining int, resetAt time.Time, window int64) *EnhancedPaginatedResponse[T] {
	r.Metadata.RateLimit = &ExtendedRateLimitInfo{
		Limit:     limit,
		Remaining: remaining,
		ResetAt:   resetAt,
		Window:    window,
	}
	return r
}

// WithResponseTime adds response time to the metadata
func (r *EnhancedPaginatedResponse[T]) WithResponseTime(responseTime int64) *EnhancedPaginatedResponse[T] {
	r.Metadata.ResponseTime = responseTime
	return r
}

// WithSorting adds sorting information to advanced paginated response
func (r *AdvancedPaginatedResponse[T]) WithSorting(sorts []SortInfo) *AdvancedPaginatedResponse[T] {
	r.Sorting = sorts
	return r
}

// WithFilters adds filter information to advanced paginated response
func (r *AdvancedPaginatedResponse[T]) WithFilters(filters []FilterInfo) *AdvancedPaginatedResponse[T] {
	r.Filters = filters
	return r
}

// WithSearch adds search information to advanced paginated response
func (r *AdvancedPaginatedResponse[T]) WithSearch(query string, fields []string, resultsCount int64) *AdvancedPaginatedResponse[T] {
	r.Search = &SearchInfo{
		Query:        query,
		Fields:       fields,
		ResultsCount: resultsCount,
	}
	return r
}

// WithAggregations adds aggregation results to advanced paginated response
func (r *AdvancedPaginatedResponse[T]) WithAggregations(aggregations map[string]interface{}) *AdvancedPaginatedResponse[T] {
	r.Aggregations = aggregations
	return r
}

// WithPerformance adds performance metrics to advanced paginated response
func (r *AdvancedPaginatedResponse[T]) WithPerformance(queryTime, serializationTime, processingTime, memoryUsage int64, queryCount int) *AdvancedPaginatedResponse[T] {
	r.Performance = &PerformanceInfo{
		QueryTime:         queryTime,
		SerializationTime: serializationTime,
		ProcessingTime:    processingTime,
		MemoryUsage:       memoryUsage,
		QueryCount:        queryCount,
	}
	return r
}

// IsEmpty returns true if the response contains no data
func (r *EnhancedPaginatedResponse[T]) IsEmpty() bool {
	return len(r.Data) == 0
}

// IsFirstPage returns true if this is the first page
func (r *EnhancedPaginatedResponse[T]) IsFirstPage() bool {
	return r.Pagination.Page == 1
}

// IsLastPage returns true if this is the last page
func (r *EnhancedPaginatedResponse[T]) IsLastPage() bool {
	return !r.Pagination.HasNext
}

// GetItemCount returns the number of items in the current page
func (r *EnhancedPaginatedResponse[T]) GetItemCount() int {
	return len(r.Data)
}

// GetTotalPages returns the total number of pages
func (r *EnhancedPaginatedResponse[T]) GetTotalPages() int {
	return r.Pagination.TotalPages
}

// GetTotalItems returns the total number of items
func (r *EnhancedPaginatedResponse[T]) GetTotalItems() int64 {
	return r.Pagination.TotalItems
}