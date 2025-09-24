package redis

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"

	"github.com/golang-devlab-boilerplate/internal/domain/errors"
	"github.com/golang-devlab-boilerplate/internal/infrastructure/config"
	"github.com/golang-devlab-boilerplate/pkg/logger"
)

// RateLimitAlgorithm defines the rate limiting algorithm type
type RateLimitAlgorithm string

const (
	// AlgorithmFixedWindow uses fixed time windows for rate limiting
	AlgorithmFixedWindow RateLimitAlgorithm = "fixed_window"
	// AlgorithmSlidingWindow uses sliding time windows for rate limiting
	AlgorithmSlidingWindow RateLimitAlgorithm = "sliding_window"
	// AlgorithmTokenBucket uses token bucket algorithm for rate limiting
	AlgorithmTokenBucket RateLimitAlgorithm = "token_bucket"
)

// RateLimitResult represents the result of a rate limit check
type RateLimitResult struct {
	// Allowed indicates if the request is allowed
	Allowed bool `json:"allowed"`
	// Limit is the configured rate limit
	Limit int64 `json:"limit"`
	// Remaining is the number of requests remaining in the current window
	Remaining int64 `json:"remaining"`
	// ResetTime is when the rate limit window resets
	ResetTime time.Time `json:"reset_time"`
	// RetryAfter suggests when to retry if rate limited
	RetryAfter *time.Duration `json:"retry_after,omitempty"`
}

// RateLimitOptions defines options for rate limiting
type RateLimitOptions struct {
	// Algorithm specifies the rate limiting algorithm
	Algorithm RateLimitAlgorithm `json:"algorithm"`
	// Limit is the maximum number of requests allowed
	Limit int64 `json:"limit"`
	// Window is the time window for the rate limit
	Window time.Duration `json:"window"`
	// BurstSize allows temporary bursts above the limit
	BurstSize int64 `json:"burst_size,omitempty"`
	// Distributed enables distributed rate limiting across multiple instances
	Distributed bool `json:"distributed"`
}

// RateLimitStats provides statistics about rate limiting
type RateLimitStats struct {
	// TotalRequests is the total number of requests processed
	TotalRequests int64 `json:"total_requests"`
	// AllowedRequests is the number of allowed requests
	AllowedRequests int64 `json:"allowed_requests"`
	// BlockedRequests is the number of blocked requests
	BlockedRequests int64 `json:"blocked_requests"`
	// AverageRequestsPerSecond is the average requests per second
	AverageRequestsPerSecond float64 `json:"average_requests_per_second"`
	// PeakRequestsPerSecond is the peak requests per second
	PeakRequestsPerSecond float64 `json:"peak_requests_per_second"`
	// LastRequestTime is the timestamp of the last request
	LastRequestTime time.Time `json:"last_request_time"`
}

// RateLimitFilter defines criteria for filtering rate limit entries
type RateLimitFilter struct {
	// KeyPattern filters by key pattern (supports wildcards)
	KeyPattern string `json:"key_pattern,omitempty"`
	// Algorithm filters by rate limiting algorithm
	Algorithm *RateLimitAlgorithm `json:"algorithm,omitempty"`
	// MinLimit filters by minimum limit value
	MinLimit *int64 `json:"min_limit,omitempty"`
	// MaxLimit filters by maximum limit value
	MaxLimit *int64 `json:"max_limit,omitempty"`
	// ActiveOnly filters only active rate limits
	ActiveOnly bool `json:"active_only"`
}

// RateLimiter provides Redis-based rate limiting functionality
type RateLimiter struct {
	connectionManager ConnectionManagerInterface
	config            *config.RedisRateLimitConfig
	logger            logger.Logger
	mu                sync.RWMutex
	closed            bool
	stats             *RateLimitStats
	statsMu           sync.RWMutex
}

// NewRateLimiter creates a new Redis rate limiter
func NewRateLimiter(connectionManager ConnectionManagerInterface, config *config.RedisRateLimitConfig, logger logger.Logger) *RateLimiter {
	return &RateLimiter{
		connectionManager: connectionManager,
		config:            config,
		logger:            logger,
		stats: &RateLimitStats{
			LastRequestTime: time.Now(),
		},
	}
}

// CheckLimit checks if a request is allowed under the rate limit
func (rl *RateLimiter) CheckLimit(ctx context.Context, key string, options *RateLimitOptions) (*RateLimitResult, error) {
	rl.mu.RLock()
	if rl.closed {
		rl.mu.RUnlock()
		return nil, errors.NewInfrastructureError("RATE_LIMITER_CLOSED", "rate limiter is closed")
	}
	rl.mu.RUnlock()

	if key == "" {
		return nil, errors.NewValidationError("INVALID_KEY", "rate limit key cannot be empty")
	}

	if options == nil {
		return nil, errors.NewValidationError("INVALID_OPTIONS", "rate limit options cannot be nil")
	}

	if options.Limit <= 0 {
		return nil, errors.NewValidationError("INVALID_LIMIT", "rate limit must be greater than zero")
	}

	if options.Window <= 0 {
		return nil, errors.NewValidationError("INVALID_WINDOW", "rate limit window must be greater than zero")
	}

	// Update statistics
	rl.updateStats(true, false)

	// Build the full key
	fullKey := rl.buildKey(key)

	// Apply rate limiting based on algorithm
	switch options.Algorithm {
	case AlgorithmFixedWindow:
		return rl.checkFixedWindow(ctx, fullKey, options)
	case AlgorithmSlidingWindow:
		return rl.checkSlidingWindow(ctx, fullKey, options)
	case AlgorithmTokenBucket:
		return rl.checkTokenBucket(ctx, fullKey, options)
	default:
		return nil, errors.NewValidationError("INVALID_ALGORITHM", fmt.Sprintf("unsupported rate limiting algorithm: %s", options.Algorithm))
	}
}

// IncrementCounter increments the counter for a key without checking limits
func (rl *RateLimiter) IncrementCounter(ctx context.Context, key string, increment int64) error {
	rl.mu.RLock()
	if rl.closed {
		rl.mu.RUnlock()
		return errors.NewInfrastructureError("RATE_LIMITER_CLOSED", "rate limiter is closed")
	}
	rl.mu.RUnlock()

	if key == "" {
		return errors.NewValidationError("INVALID_KEY", "rate limit key cannot be empty")
	}

	if increment <= 0 {
		return errors.NewValidationError("INVALID_INCREMENT", "increment must be greater than zero")
	}

	fullKey := rl.buildKey(key)
	client := rl.connectionManager.GetClient()

	_, err := client.IncrBy(ctx, fullKey, increment).Result()
	if err != nil {
		return errors.NewInfrastructureError("REDIS_OPERATION_FAILED", fmt.Sprintf("failed to increment counter: %v", err))
	}

	return nil
}

// GetCounter retrieves the current counter value for a key
func (rl *RateLimiter) GetCounter(ctx context.Context, key string) (int64, error) {
	rl.mu.RLock()
	if rl.closed {
		rl.mu.RUnlock()
		return 0, errors.NewInfrastructureError("RATE_LIMITER_CLOSED", "rate limiter is closed")
	}
	rl.mu.RUnlock()

	if key == "" {
		return 0, errors.NewValidationError("INVALID_KEY", "rate limit key cannot be empty")
	}

	fullKey := rl.buildKey(key)
	client := rl.connectionManager.GetClient()

	val, err := client.Get(ctx, fullKey).Result()
	if err != nil {
		if err == redis.Nil {
			return 0, nil
		}
		return 0, errors.NewInfrastructureError("REDIS_OPERATION_FAILED", fmt.Sprintf("failed to get counter: %v", err))
	}

	count, err := strconv.ParseInt(val, 10, 64)
	if err != nil {
		return 0, errors.NewInfrastructureError("INVALID_COUNTER_VALUE", fmt.Sprintf("invalid counter value: %v", err))
	}

	return count, nil
}

// ResetCounter resets the counter for a key
func (rl *RateLimiter) ResetCounter(ctx context.Context, key string) error {
	rl.mu.RLock()
	if rl.closed {
		rl.mu.RUnlock()
		return errors.NewInfrastructureError("RATE_LIMITER_CLOSED", "rate limiter is closed")
	}
	rl.mu.RUnlock()

	if key == "" {
		return errors.NewValidationError("INVALID_KEY", "rate limit key cannot be empty")
	}

	fullKey := rl.buildKey(key)
	client := rl.connectionManager.GetClient()

	err := client.Del(ctx, fullKey).Err()
	if err != nil {
		return errors.NewInfrastructureError("REDIS_OPERATION_FAILED", fmt.Sprintf("failed to reset counter: %v", err))
	}

	return nil
}

// GetActiveKeys retrieves all active rate limit keys
func (rl *RateLimiter) GetActiveKeys(ctx context.Context, filter *RateLimitFilter) ([]string, error) {
	rl.mu.RLock()
	if rl.closed {
		rl.mu.RUnlock()
		return nil, errors.NewInfrastructureError("RATE_LIMITER_CLOSED", "rate limiter is closed")
	}
	rl.mu.RUnlock()

	client := rl.connectionManager.GetClient()
	pattern := rl.config.KeyPrefix + "*"

	if filter != nil && filter.KeyPattern != "" {
		pattern = rl.config.KeyPrefix + filter.KeyPattern
	}

	keys, err := client.Keys(ctx, pattern).Result()
	if err != nil {
		return nil, errors.NewInfrastructureError("REDIS_OPERATION_FAILED", fmt.Sprintf("failed to get active keys: %v", err))
	}

	// Remove prefix from keys
	var result []string
	for _, key := range keys {
		if strings.HasPrefix(key, rl.config.KeyPrefix) {
			result = append(result, strings.TrimPrefix(key, rl.config.KeyPrefix))
		}
	}

	return result, nil
}

// CleanupExpired removes expired rate limit entries
func (rl *RateLimiter) CleanupExpired(ctx context.Context) error {
	rl.mu.RLock()
	if rl.closed {
		rl.mu.RUnlock()
		return errors.NewInfrastructureError("RATE_LIMITER_CLOSED", "rate limiter is closed")
	}
	rl.mu.RUnlock()

	client := rl.connectionManager.GetClient()
	pattern := rl.config.KeyPrefix + "*"

	keys, err := client.Keys(ctx, pattern).Result()
	if err != nil {
		return errors.NewInfrastructureError("REDIS_OPERATION_FAILED", fmt.Sprintf("failed to get keys for cleanup: %v", err))
	}

	if len(keys) == 0 {
		return nil
	}

	// Check TTL for each key and remove expired ones
	pipe := client.Pipeline()
	var expiredKeys []string

	for _, key := range keys {
		ttl := pipe.TTL(ctx, key)
		_ = ttl // We'll process this in the pipeline execution
	}

	results, err := pipe.Exec(ctx)
	if err != nil {
		return errors.NewInfrastructureError("REDIS_OPERATION_FAILED", fmt.Sprintf("failed to check TTL: %v", err))
	}

	for i, result := range results {
		if ttlCmd, ok := result.(*redis.DurationCmd); ok {
			ttl, err := ttlCmd.Result()
			if err != nil || ttl < 0 {
				expiredKeys = append(expiredKeys, keys[i])
			}
		}
	}

	if len(expiredKeys) > 0 {
		err = client.Del(ctx, expiredKeys...).Err()
		if err != nil {
			return errors.NewInfrastructureError("REDIS_OPERATION_FAILED", fmt.Sprintf("failed to delete expired keys: %v", err))
		}
	}

	return nil
}

// GetStats returns rate limiting statistics
func (rl *RateLimiter) GetStats(ctx context.Context) (*RateLimitStats, error) {
	rl.statsMu.RLock()
	defer rl.statsMu.RUnlock()

	// Create a copy to avoid race conditions
	stats := &RateLimitStats{
		TotalRequests:            rl.stats.TotalRequests,
		AllowedRequests:          rl.stats.AllowedRequests,
		BlockedRequests:          rl.stats.BlockedRequests,
		AverageRequestsPerSecond: rl.stats.AverageRequestsPerSecond,
		PeakRequestsPerSecond:    rl.stats.PeakRequestsPerSecond,
		LastRequestTime:          rl.stats.LastRequestTime,
	}

	return stats, nil
}

// ResetStats resets rate limiting statistics
func (rl *RateLimiter) ResetStats(ctx context.Context) error {
	rl.statsMu.Lock()
	defer rl.statsMu.Unlock()

	rl.stats = &RateLimitStats{
		LastRequestTime: time.Now(),
	}

	return nil
}

// Close closes the rate limiter and releases resources
func (rl *RateLimiter) Close() error {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	if rl.closed {
		return nil
	}

	rl.closed = true
	return nil
}

// checkFixedWindow implements fixed window rate limiting
func (rl *RateLimiter) checkFixedWindow(ctx context.Context, key string, options *RateLimitOptions) (*RateLimitResult, error) {
	client := rl.connectionManager.GetClient()
	now := time.Now()
	windowStart := now.Truncate(options.Window)
	windowKey := fmt.Sprintf("%s:fw:%d", key, windowStart.Unix())

	// Use Lua script for atomic increment and check
	luaScript := `
		local key = KEYS[1]
		local limit = tonumber(ARGV[1])
		local window = tonumber(ARGV[2])
		
		local current = redis.call('GET', key)
		if current == false then
			current = 0
		else
			current = tonumber(current)
		end
		
		if current < limit then
			redis.call('INCR', key)
			redis.call('EXPIRE', key, window)
			return {1, current + 1, limit - current - 1}
		else
			return {0, current, 0}
		end
	`

	result, err := client.Eval(ctx, luaScript, []string{windowKey}, options.Limit, int64(options.Window.Seconds())).Result()
	if err != nil {
		return nil, errors.NewInfrastructureError("REDIS_OPERATION_FAILED", fmt.Sprintf("failed to execute rate limit script: %v", err))
	}

	results, ok := result.([]interface{})
	if !ok || len(results) != 3 {
		return nil, errors.NewInfrastructureError("INVALID_SCRIPT_RESULT", "invalid rate limit script result")
	}

	allowed := results[0].(int64) == 1
	_ = results[1].(int64) // current count (not used in fixed window)
	remaining := results[2].(int64)

	resetTime := windowStart.Add(options.Window)
	var retryAfter *time.Duration
	if !allowed {
		retryDuration := time.Until(resetTime)
		retryAfter = &retryDuration
		rl.updateStats(false, true)
	} else {
		rl.updateStats(false, false)
	}

	return &RateLimitResult{
		Allowed:    allowed,
		Limit:      options.Limit,
		Remaining:  remaining,
		ResetTime:  resetTime,
		RetryAfter: retryAfter,
	}, nil
}

// checkSlidingWindow implements sliding window rate limiting
func (rl *RateLimiter) checkSlidingWindow(ctx context.Context, key string, options *RateLimitOptions) (*RateLimitResult, error) {
	client := rl.connectionManager.GetClient()
	now := time.Now()
	windowStart := now.Add(-options.Window)
	windowKey := fmt.Sprintf("%s:sw", key)

	// Use Lua script for atomic sliding window check
	luaScript := `
		local key = KEYS[1]
		local limit = tonumber(ARGV[1])
		local window_start = tonumber(ARGV[2])
		local now = tonumber(ARGV[3])
		local request_id = ARGV[4]
		
		-- Remove expired entries
		redis.call('ZREMRANGEBYSCORE', key, '-inf', window_start)
		
		-- Count current entries
		local current = redis.call('ZCARD', key)
		
		if current < limit then
			-- Add new entry
			redis.call('ZADD', key, now, request_id)
			redis.call('EXPIRE', key, math.ceil(tonumber(ARGV[5])))
			return {1, current + 1, limit - current - 1}
		else
			return {0, current, 0}
		end
	`

	requestID := uuid.New().String()
	result, err := client.Eval(ctx, luaScript, []string{windowKey},
		options.Limit,
		windowStart.Unix(),
		now.Unix(),
		requestID,
		int64(options.Window.Seconds()),
	).Result()
	if err != nil {
		return nil, errors.NewInfrastructureError("REDIS_OPERATION_FAILED", fmt.Sprintf("failed to execute sliding window script: %v", err))
	}

	results, ok := result.([]interface{})
	if !ok || len(results) != 3 {
		return nil, errors.NewInfrastructureError("INVALID_SCRIPT_RESULT", "invalid sliding window script result")
	}

	allowed := results[0].(int64) == 1
	_ = results[1].(int64) // current count (not used in sliding window)
	remaining := results[2].(int64)

	resetTime := now.Add(options.Window)
	var retryAfter *time.Duration
	if !allowed {
		// For sliding window, retry after the oldest entry expires
		oldestScore, err := client.ZRangeWithScores(ctx, windowKey, 0, 0).Result()
		if err == nil && len(oldestScore) > 0 {
			oldestTime := time.Unix(int64(oldestScore[0].Score), 0)
			retryDuration := oldestTime.Add(options.Window).Sub(now)
			if retryDuration > 0 {
				retryAfter = &retryDuration
			}
		}
		rl.updateStats(false, true)
	} else {
		rl.updateStats(false, false)
	}

	return &RateLimitResult{
		Allowed:    allowed,
		Limit:      options.Limit,
		Remaining:  remaining,
		ResetTime:  resetTime,
		RetryAfter: retryAfter,
	}, nil
}

// checkTokenBucket implements token bucket rate limiting
func (rl *RateLimiter) checkTokenBucket(ctx context.Context, key string, options *RateLimitOptions) (*RateLimitResult, error) {
	client := rl.connectionManager.GetClient()
	now := time.Now()
	bucketKey := fmt.Sprintf("%s:tb", key)
	lastRefillKey := fmt.Sprintf("%s:tb:last", key)

	// Token bucket parameters
	bucketSize := options.Limit
	if options.BurstSize > 0 {
		bucketSize = options.BurstSize
	}
	refillRate := float64(options.Limit) / options.Window.Seconds() // tokens per second

	// Use Lua script for atomic token bucket check
	luaScript := `
		local bucket_key = KEYS[1]
		local last_refill_key = KEYS[2]
		local bucket_size = tonumber(ARGV[1])
		local refill_rate = tonumber(ARGV[2])
		local now = tonumber(ARGV[3])
		local tokens_requested = tonumber(ARGV[4])
		local ttl = tonumber(ARGV[5])
		
		-- Get current tokens and last refill time
		local current_tokens = redis.call('GET', bucket_key)
		local last_refill = redis.call('GET', last_refill_key)
		
		if current_tokens == false then
			current_tokens = bucket_size
		else
			current_tokens = tonumber(current_tokens)
		end
		
		if last_refill == false then
			last_refill = now
		else
			last_refill = tonumber(last_refill)
		end
		
		-- Calculate tokens to add based on time elapsed
		local time_elapsed = now - last_refill
		local tokens_to_add = time_elapsed * refill_rate
		current_tokens = math.min(bucket_size, current_tokens + tokens_to_add)
		
		if current_tokens >= tokens_requested then
			-- Consume tokens
			current_tokens = current_tokens - tokens_requested
			redis.call('SET', bucket_key, current_tokens, 'EX', ttl)
			redis.call('SET', last_refill_key, now, 'EX', ttl)
			return {1, current_tokens, bucket_size - current_tokens}
		else
			-- Update last refill time even if request is denied
			redis.call('SET', bucket_key, current_tokens, 'EX', ttl)
			redis.call('SET', last_refill_key, now, 'EX', ttl)
			return {0, current_tokens, bucket_size - current_tokens}
		end
	`

	result, err := client.Eval(ctx, luaScript,
		[]string{bucketKey, lastRefillKey},
		bucketSize,
		refillRate,
		now.Unix(),
		1,                                 // tokens requested (always 1 for single request)
		int64(options.Window.Seconds()*2), // TTL (2x window for safety)
	).Result()
	if err != nil {
		return nil, errors.NewInfrastructureError("REDIS_OPERATION_FAILED", fmt.Sprintf("failed to execute token bucket script: %v", err))
	}

	results, ok := result.([]interface{})
	if !ok || len(results) != 3 {
		return nil, errors.NewInfrastructureError("INVALID_SCRIPT_RESULT", "invalid token bucket script result")
	}

	allowed := results[0].(int64) == 1
	currentTokens := results[1].(int64)
	_ = results[2].(int64) // consumed tokens (not used in return)

	// Calculate when tokens will be available
	resetTime := now.Add(time.Duration(float64(time.Second) * (float64(bucketSize-currentTokens) / refillRate)))
	var retryAfter *time.Duration
	if !allowed {
		// Calculate when next token will be available
		retryDuration := time.Duration(float64(time.Second) / refillRate)
		retryAfter = &retryDuration
		rl.updateStats(false, true)
	} else {
		rl.updateStats(false, false)
	}

	return &RateLimitResult{
		Allowed:    allowed,
		Limit:      bucketSize,
		Remaining:  currentTokens,
		ResetTime:  resetTime,
		RetryAfter: retryAfter,
	}, nil
}

// buildKey constructs the full Redis key with prefix
func (rl *RateLimiter) buildKey(key string) string {
	return rl.config.KeyPrefix + key
}

// updateStats updates internal statistics
func (rl *RateLimiter) updateStats(isNewRequest, isBlocked bool) {
	rl.statsMu.Lock()
	defer rl.statsMu.Unlock()

	now := time.Now()

	if isNewRequest {
		rl.stats.TotalRequests++
		rl.stats.LastRequestTime = now

		// Calculate requests per second
		if rl.stats.TotalRequests > 1 {
			duration := now.Sub(rl.stats.LastRequestTime)
			if duration > 0 {
				rps := 1.0 / duration.Seconds()
				if rps > rl.stats.PeakRequestsPerSecond {
					rl.stats.PeakRequestsPerSecond = rps
				}
				// Update average (simple moving average)
				rl.stats.AverageRequestsPerSecond = (rl.stats.AverageRequestsPerSecond + rps) / 2
			}
		}
	}

	if isBlocked {
		rl.stats.BlockedRequests++
	} else if isNewRequest {
		rl.stats.AllowedRequests++
	}
}
