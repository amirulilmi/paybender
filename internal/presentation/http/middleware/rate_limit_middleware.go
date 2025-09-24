package middleware

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-devlab-boilerplate/pkg/logger"
	"github.com/golang-devlab-boilerplate/pkg/metrics"
)

// RateLimitMiddleware provides rate limiting functionality
type RateLimitMiddleware struct {
	config  *RateLimitConfig
	logger  logger.Logger
	metrics metrics.Metrics
	limiters map[string]*TokenBucket
	mu      sync.RWMutex
	cleanup *time.Ticker
}

// RateLimitConfig defines rate limiting configuration
type RateLimitConfig struct {
	// RequestsPerSecond defines the number of requests allowed per second
	RequestsPerSecond float64
	// BurstSize defines the maximum number of requests that can be made in a burst
	BurstSize int
	// KeyGenerator defines how to generate keys for rate limiting
	KeyGenerator KeyGeneratorFunc
	// SkipSuccessfulRequests if true, only failed requests count towards the limit
	SkipSuccessfulRequests bool
	// SkipFailedRequests if true, only successful requests count towards the limit
	SkipFailedRequests bool
	// Headers contains custom headers to include in responses
	Headers map[string]string
	// Message is the error message returned when rate limit is exceeded
	Message string
	// StatusCode is the HTTP status code returned when rate limit is exceeded
	StatusCode int
	// CleanupInterval defines how often to clean up expired limiters
	CleanupInterval time.Duration
	// LimiterTTL defines how long to keep inactive limiters
	LimiterTTL time.Duration
}

// KeyGeneratorFunc defines a function type for generating rate limit keys
type KeyGeneratorFunc func(c *gin.Context) string

// TokenBucket implements a token bucket rate limiter
type TokenBucket struct {
	tokens    float64
	capacity  float64
	refillRate float64
	lastRefill time.Time
	mu        sync.Mutex
	lastUsed  time.Time
}

// RateLimitInfo contains information about rate limiting
type RateLimitInfo struct {
	Limit     int
	Remaining int
	ResetTime time.Time
	RetryAfter time.Duration
}

// DefaultRateLimitConfig returns a default rate limiting configuration
func DefaultRateLimitConfig() *RateLimitConfig {
	return &RateLimitConfig{
		RequestsPerSecond:      10.0,
		BurstSize:             20,
		KeyGenerator:          IPKeyGenerator,
		SkipSuccessfulRequests: false,
		SkipFailedRequests:     false,
		Headers: map[string]string{
			"X-RateLimit-Limit":     "",
			"X-RateLimit-Remaining": "",
			"X-RateLimit-Reset":     "",
			"Retry-After":           "",
		},
		Message:         "Rate limit exceeded",
		StatusCode:      http.StatusTooManyRequests,
		CleanupInterval: 5 * time.Minute,
		LimiterTTL:      10 * time.Minute,
	}
}

// StrictRateLimitConfig returns a strict rate limiting configuration
func StrictRateLimitConfig() *RateLimitConfig {
	return &RateLimitConfig{
		RequestsPerSecond:      2.0,
		BurstSize:             5,
		KeyGenerator:          IPKeyGenerator,
		SkipSuccessfulRequests: false,
		SkipFailedRequests:     false,
		Headers: map[string]string{
			"X-RateLimit-Limit":     "",
			"X-RateLimit-Remaining": "",
			"X-RateLimit-Reset":     "",
			"Retry-After":           "",
		},
		Message:         "Rate limit exceeded. Please slow down.",
		StatusCode:      http.StatusTooManyRequests,
		CleanupInterval: 2 * time.Minute,
		LimiterTTL:      5 * time.Minute,
	}
}

// PermissiveRateLimitConfig returns a permissive rate limiting configuration
func PermissiveRateLimitConfig() *RateLimitConfig {
	return &RateLimitConfig{
		RequestsPerSecond:      100.0,
		BurstSize:             200,
		KeyGenerator:          IPKeyGenerator,
		SkipSuccessfulRequests: false,
		SkipFailedRequests:     false,
		Headers: map[string]string{
			"X-RateLimit-Limit":     "",
			"X-RateLimit-Remaining": "",
			"X-RateLimit-Reset":     "",
			"Retry-After":           "",
		},
		Message:         "Rate limit exceeded",
		StatusCode:      http.StatusTooManyRequests,
		CleanupInterval: 10 * time.Minute,
		LimiterTTL:      20 * time.Minute,
	}
}

// Key generator functions

// IPKeyGenerator generates keys based on client IP address
func IPKeyGenerator(c *gin.Context) string {
	// Try to get real IP from headers first
	if ip := c.GetHeader("X-Forwarded-For"); ip != "" {
		// X-Forwarded-For can contain multiple IPs, take the first one
		if idx := strings.Index(ip, ","); idx != -1 {
			ip = ip[:idx]
		}
		return strings.TrimSpace(ip)
	}
	
	if ip := c.GetHeader("X-Real-IP"); ip != "" {
		return ip
	}
	
	return c.ClientIP()
}

// UserKeyGenerator generates keys based on authenticated user ID
func UserKeyGenerator(c *gin.Context) string {
	if userID, exists := c.Get("user_id"); exists {
		return fmt.Sprintf("user:%v", userID)
	}
	return IPKeyGenerator(c) // Fallback to IP if no user
}

// EndpointKeyGenerator generates keys based on endpoint and IP
func EndpointKeyGenerator(c *gin.Context) string {
	ip := IPKeyGenerator(c)
	endpoint := c.Request.Method + ":" + c.FullPath()
	return fmt.Sprintf("%s:%s", ip, endpoint)
}

// NewTokenBucket creates a new token bucket
func NewTokenBucket(capacity float64, refillRate float64) *TokenBucket {
	now := time.Now()
	return &TokenBucket{
		tokens:     capacity,
		capacity:   capacity,
		refillRate: refillRate,
		lastRefill: now,
		lastUsed:   now,
	}
}

// Allow checks if a request is allowed and consumes a token if so
func (tb *TokenBucket) Allow() bool {
	tb.mu.Lock()
	defer tb.mu.Unlock()
	
	now := time.Now()
	tb.lastUsed = now
	
	// Refill tokens based on elapsed time
	elapsed := now.Sub(tb.lastRefill).Seconds()
	tb.tokens += elapsed * tb.refillRate
	
	// Cap at capacity
	if tb.tokens > tb.capacity {
		tb.tokens = tb.capacity
	}
	
	tb.lastRefill = now
	
	// Check if we have tokens available
	if tb.tokens >= 1.0 {
		tb.tokens -= 1.0
		return true
	}
	
	return false
}

// GetInfo returns information about the current state
func (tb *TokenBucket) GetInfo() RateLimitInfo {
	tb.mu.Lock()
	defer tb.mu.Unlock()
	
	now := time.Now()
	
	// Refill tokens based on elapsed time
	elapsed := now.Sub(tb.lastRefill).Seconds()
	tb.tokens += elapsed * tb.refillRate
	
	// Cap at capacity
	if tb.tokens > tb.capacity {
		tb.tokens = tb.capacity
	}
	
	tb.lastRefill = now
	
	// Calculate when bucket will be full again
	tokensNeeded := tb.capacity - tb.tokens
	resetTime := now.Add(time.Duration(tokensNeeded/tb.refillRate) * time.Second)
	
	// Calculate retry after (when next token will be available)
	retryAfter := time.Duration(0)
	if tb.tokens < 1.0 {
		tokensNeeded = 1.0 - tb.tokens
		retryAfter = time.Duration(tokensNeeded/tb.refillRate) * time.Second
	}
	
	return RateLimitInfo{
		Limit:      int(tb.capacity),
		Remaining:  int(tb.tokens),
		ResetTime:  resetTime,
		RetryAfter: retryAfter,
	}
}

// IsExpired checks if the token bucket has been unused for too long
func (tb *TokenBucket) IsExpired(ttl time.Duration) bool {
	tb.mu.Lock()
	defer tb.mu.Unlock()
	return time.Since(tb.lastUsed) > ttl
}

// NewRateLimitMiddleware creates a new rate limiting middleware
func NewRateLimitMiddleware(config *RateLimitConfig, logger logger.Logger, metrics metrics.Metrics) *RateLimitMiddleware {
	if config == nil {
		config = DefaultRateLimitConfig()
	}
	
	m := &RateLimitMiddleware{
		config:   config,
		logger:   logger,
		metrics:  metrics,
		limiters: make(map[string]*TokenBucket),
	}
	
	// Start cleanup routine
	m.startCleanup()
	
	return m
}

// RateLimit returns the rate limiting middleware handler
func (m *RateLimitMiddleware) RateLimit() gin.HandlerFunc {
	return func(c *gin.Context) {
		key := m.config.KeyGenerator(c)
		
		// Get or create limiter for this key
		limiter := m.getLimiter(key)
		
		// Check if request is allowed
		if !limiter.Allow() {
			m.handleRateLimitExceeded(c, key, limiter)
			return
		}
		
		// Set rate limit headers
		m.setRateLimitHeaders(c, limiter)
		
		// Record successful rate limit check
		m.metrics.RecordHTTPRequest(c.Request.Method, c.Request.URL.Path, "200", 0, 0, 0)
		
		c.Next()
	}
}

// getLimiter gets or creates a limiter for the given key
func (m *RateLimitMiddleware) getLimiter(key string) *TokenBucket {
	m.mu.RLock()
	limiter, exists := m.limiters[key]
	m.mu.RUnlock()
	
	if exists {
		return limiter
	}
	
	// Create new limiter
	m.mu.Lock()
	defer m.mu.Unlock()
	
	// Double-check after acquiring write lock
	if limiter, exists := m.limiters[key]; exists {
		return limiter
	}
	
	limiter = NewTokenBucket(float64(m.config.BurstSize), m.config.RequestsPerSecond)
	m.limiters[key] = limiter
	
	return limiter
}

// handleRateLimitExceeded handles when rate limit is exceeded
func (m *RateLimitMiddleware) handleRateLimitExceeded(c *gin.Context, key string, limiter *TokenBucket) {
	info := limiter.GetInfo()
	
	// Set rate limit headers
	m.setRateLimitHeaders(c, limiter)
	
	// Set retry-after header
	if info.RetryAfter > 0 {
		c.Header("Retry-After", strconv.Itoa(int(info.RetryAfter.Seconds())))
	}
	
	// Log rate limit exceeded
	m.logger.Warn("Rate limit exceeded", map[string]interface{}{
		"key":        key,
		"method":     c.Request.Method,
		"path":       c.Request.URL.Path,
		"ip":         c.ClientIP(),
		"user_agent": c.GetHeader("User-Agent"),
		"limit":      info.Limit,
		"remaining":  info.Remaining,
	})
	
	// Record rate limit exceeded
	m.metrics.RecordHTTPRequest(c.Request.Method, c.Request.URL.Path, strconv.Itoa(m.config.StatusCode), 0, 0, 0)
	
	// Return error response
	c.JSON(m.config.StatusCode, gin.H{
		"error":   "rate_limit_exceeded",
		"message": m.config.Message,
		"limit":   info.Limit,
		"retry_after": int(info.RetryAfter.Seconds()),
	})
	c.Abort()
}

// setRateLimitHeaders sets rate limiting headers
func (m *RateLimitMiddleware) setRateLimitHeaders(c *gin.Context, limiter *TokenBucket) {
	info := limiter.GetInfo()
	
	// Set standard rate limit headers
	c.Header("X-RateLimit-Limit", strconv.Itoa(info.Limit))
	c.Header("X-RateLimit-Remaining", strconv.Itoa(info.Remaining))
	c.Header("X-RateLimit-Reset", strconv.FormatInt(info.ResetTime.Unix(), 10))
	
	// Set custom headers if configured
	for key, value := range m.config.Headers {
		if value != "" {
			c.Header(key, value)
		}
	}
}

// startCleanup starts the cleanup routine for expired limiters
func (m *RateLimitMiddleware) startCleanup() {
	m.cleanup = time.NewTicker(m.config.CleanupInterval)
	
	go func() {
		for range m.cleanup.C {
			m.cleanupExpiredLimiters()
		}
	}()
}

// cleanupExpiredLimiters removes expired limiters
func (m *RateLimitMiddleware) cleanupExpiredLimiters() {
	m.mu.Lock()
	defer m.mu.Unlock()
	
	expiredKeys := make([]string, 0)
	
	for key, limiter := range m.limiters {
		if limiter.IsExpired(m.config.LimiterTTL) {
			expiredKeys = append(expiredKeys, key)
		}
	}
	
	for _, key := range expiredKeys {
		delete(m.limiters, key)
	}
	
	if len(expiredKeys) > 0 {
		m.logger.Debug("Cleaned up expired rate limiters", map[string]interface{}{
			"count": len(expiredKeys),
		})
	}
}

// Stop stops the cleanup routine
func (m *RateLimitMiddleware) Stop() {
	if m.cleanup != nil {
		m.cleanup.Stop()
	}
}

// Helper functions for creating middleware instances

// NewDefaultRateLimit creates a rate limiting middleware with default configuration
func NewDefaultRateLimit(logger logger.Logger, metrics metrics.Metrics) gin.HandlerFunc {
	middleware := NewRateLimitMiddleware(DefaultRateLimitConfig(), logger, metrics)
	return middleware.RateLimit()
}

// NewStrictRateLimit creates a rate limiting middleware with strict configuration
func NewStrictRateLimit(logger logger.Logger, metrics metrics.Metrics) gin.HandlerFunc {
	middleware := NewRateLimitMiddleware(StrictRateLimitConfig(), logger, metrics)
	return middleware.RateLimit()
}

// NewPermissiveRateLimit creates a rate limiting middleware with permissive configuration
func NewPermissiveRateLimit(logger logger.Logger, metrics metrics.Metrics) gin.HandlerFunc {
	middleware := NewRateLimitMiddleware(PermissiveRateLimitConfig(), logger, metrics)
	return middleware.RateLimit()
}

// NewCustomRateLimit creates a rate limiting middleware with custom configuration
func NewCustomRateLimit(config *RateLimitConfig, logger logger.Logger, metrics metrics.Metrics) gin.HandlerFunc {
	middleware := NewRateLimitMiddleware(config, logger, metrics)
	return middleware.RateLimit()
}

// NewIPRateLimit creates a rate limiting middleware based on IP address
func NewIPRateLimit(requestsPerSecond float64, burstSize int, logger logger.Logger, metrics metrics.Metrics) gin.HandlerFunc {
	config := DefaultRateLimitConfig()
	config.RequestsPerSecond = requestsPerSecond
	config.BurstSize = burstSize
	config.KeyGenerator = IPKeyGenerator
	
	middleware := NewRateLimitMiddleware(config, logger, metrics)
	return middleware.RateLimit()
}

// NewUserRateLimit creates a rate limiting middleware based on user ID
func NewUserRateLimit(requestsPerSecond float64, burstSize int, logger logger.Logger, metrics metrics.Metrics) gin.HandlerFunc {
	config := DefaultRateLimitConfig()
	config.RequestsPerSecond = requestsPerSecond
	config.BurstSize = burstSize
	config.KeyGenerator = UserKeyGenerator
	
	middleware := NewRateLimitMiddleware(config, logger, metrics)
	return middleware.RateLimit()
}

// NewEndpointRateLimit creates a rate limiting middleware based on endpoint and IP
func NewEndpointRateLimit(requestsPerSecond float64, burstSize int, logger logger.Logger, metrics metrics.Metrics) gin.HandlerFunc {
	config := DefaultRateLimitConfig()
	config.RequestsPerSecond = requestsPerSecond
	config.BurstSize = burstSize
	config.KeyGenerator = EndpointKeyGenerator
	
	middleware := NewRateLimitMiddleware(config, logger, metrics)
	return middleware.RateLimit()
}