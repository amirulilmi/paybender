package security

import (
	"context"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/golang-devlab-boilerplate/internal/domain/errors"
	"github.com/golang-devlab-boilerplate/internal/infrastructure/config"
	"github.com/golang-devlab-boilerplate/internal/infrastructure/persistence/redis"
	"github.com/golang-devlab-boilerplate/pkg/logger"
)

// RateLimitType defines different types of rate limiting
type RateLimitType string

const (
	// RateLimitTypeIP limits by IP address
	RateLimitTypeIP RateLimitType = "ip"
	// RateLimitTypeUser limits by authenticated user ID
	RateLimitTypeUser RateLimitType = "user"
	// RateLimitTypeEndpoint limits by API endpoint
	RateLimitTypeEndpoint RateLimitType = "endpoint"
	// RateLimitTypeGlobal applies global rate limiting
	RateLimitTypeGlobal RateLimitType = "global"
	// RateLimitTypeAPIKey limits by API key
	RateLimitTypeAPIKey RateLimitType = "api_key"
)

// RateLimitRule defines a rate limiting rule
type RateLimitRule struct {
	// Type specifies the rate limit type
	Type RateLimitType `json:"type"`
	// Identifier is the key to identify the rate limit (e.g., endpoint path, user ID)
	Identifier string `json:"identifier"`
	// Limit is the maximum number of requests allowed
	Limit int64 `json:"limit"`
	// Window is the time window for the rate limit
	Window time.Duration `json:"window"`
	// BurstSize allows temporary bursts above the limit
	BurstSize int64 `json:"burst_size,omitempty"`
	// Algorithm specifies the rate limiting algorithm
	Algorithm redis.RateLimitAlgorithm `json:"algorithm"`
	// Priority determines rule precedence (higher number = higher priority)
	Priority int `json:"priority"`
	// Enabled indicates if the rule is active
	Enabled bool `json:"enabled"`
}

// RateLimitContext provides context for rate limiting decisions
type RateLimitContext struct {
	// IP address of the request
	IP string `json:"ip"`
	// UserID of the authenticated user (if any)
	UserID string `json:"user_id,omitempty"`
	// APIKey used for the request (if any)
	APIKey string `json:"api_key,omitempty"`
	// Endpoint is the API endpoint being accessed
	Endpoint string `json:"endpoint"`
	// Method is the HTTP method
	Method string `json:"method"`
	// UserAgent from the request
	UserAgent string `json:"user_agent,omitempty"`
	// Headers contains relevant request headers
	Headers map[string]string `json:"headers,omitempty"`
	// Metadata for additional context
	Metadata map[string]interface{} `json:"metadata,omitempty"`
}

// RateLimitDecision represents the result of rate limiting evaluation
type RateLimitDecision struct {
	// Allowed indicates if the request should be allowed
	Allowed bool `json:"allowed"`
	// Rule that was applied (if any)
	Rule *RateLimitRule `json:"rule,omitempty"`
	// Result from the rate limiter
	Result *redis.RateLimitResult `json:"result,omitempty"`
	// Reason for the decision
	Reason string `json:"reason"`
	// Headers to be added to the response
	Headers map[string]string `json:"headers,omitempty"`
}

// SecurityRateLimiterInterface defines the contract for security rate limiting
type SecurityRateLimiterInterface interface {
	// CheckRateLimit evaluates rate limiting for a request
	CheckRateLimit(ctx context.Context, rateLimitCtx *RateLimitContext) (*RateLimitDecision, error)

	// AddRule adds a new rate limiting rule
	AddRule(ctx context.Context, rule *RateLimitRule) error

	// RemoveRule removes a rate limiting rule
	RemoveRule(ctx context.Context, ruleID string) error

	// UpdateRule updates an existing rate limiting rule
	UpdateRule(ctx context.Context, ruleID string, rule *RateLimitRule) error

	// GetRules retrieves all active rate limiting rules
	GetRules(ctx context.Context) ([]*RateLimitRule, error)

	// GetRulesByType retrieves rules by type
	GetRulesByType(ctx context.Context, ruleType RateLimitType) ([]*RateLimitRule, error)

	// ResetLimit resets rate limit counters for a specific key
	ResetLimit(ctx context.Context, key string) error

	// GetLimitStatus gets current status for a specific key
	GetLimitStatus(ctx context.Context, key string) (*redis.RateLimitResult, error)

	// IsWhitelisted checks if an IP or identifier is whitelisted
	IsWhitelisted(ctx context.Context, identifier string) (bool, error)

	// AddToWhitelist adds an identifier to the whitelist
	AddToWhitelist(ctx context.Context, identifier string, expiry *time.Time) error

	// RemoveFromWhitelist removes an identifier from the whitelist
	RemoveFromWhitelist(ctx context.Context, identifier string) error

	// GetStats retrieves rate limiting statistics
	GetStats(ctx context.Context) (*redis.RateLimitStats, error)

	// Close closes the rate limiter and releases resources
	Close() error
}

// SecurityRateLimiter implements security-focused rate limiting
type SecurityRateLimiter struct {
	rateLimiter redis.RateLimiter
	config      *config.APISecurityConfig
	logger      logger.Logger
	rules       map[string]*RateLimitRule
	rulesMu     sync.RWMutex
	whitelist   map[string]time.Time
	whitelistMu sync.RWMutex
	closed      bool
	mu          sync.RWMutex
}

// NewSecurityRateLimiter creates a new security rate limiter
func NewSecurityRateLimiter(
	rateLimiter redis.RateLimiter,
	config *config.APISecurityConfig,
	logger logger.Logger,
) *SecurityRateLimiter {
	rl := &SecurityRateLimiter{
		rateLimiter: rateLimiter,
		config:      config,
		logger:      logger,
		rules:       make(map[string]*RateLimitRule),
		whitelist:   make(map[string]time.Time),
	}

	// Initialize default rules
	rl.initializeDefaultRules()

	return rl
}

// CheckRateLimit evaluates rate limiting for a request
func (srl *SecurityRateLimiter) CheckRateLimit(ctx context.Context, rateLimitCtx *RateLimitContext) (*RateLimitDecision, error) {
	srl.mu.RLock()
	if srl.closed {
		srl.mu.RUnlock()
		return nil, errors.NewInfrastructureError("RATE_LIMITER_CLOSED", "security rate limiter is closed")
	}
	srl.mu.RUnlock()

	if rateLimitCtx == nil {
		return nil, errors.NewValidationError("INVALID_CONTEXT", "rate limit context cannot be nil")
	}

	// Check whitelist first
	if whitelisted, err := srl.IsWhitelisted(ctx, rateLimitCtx.IP); err == nil && whitelisted {
		srl.logger.Debug("Request whitelisted", logger.Fields{
			"ip":       rateLimitCtx.IP,
			"endpoint": rateLimitCtx.Endpoint,
		})
		return &RateLimitDecision{
			Allowed: true,
			Reason:  "whitelisted",
		}, nil
	}

	// Find applicable rules
	applicableRules := srl.findApplicableRules(rateLimitCtx)
	if len(applicableRules) == 0 {
		// No rules apply, allow by default
		return &RateLimitDecision{
			Allowed: true,
			Reason:  "no_rules_apply",
		}, nil
	}

	// Evaluate rules in priority order
	for _, rule := range applicableRules {
		if !rule.Enabled {
			continue
		}

		key := srl.buildRateLimitKey(rule, rateLimitCtx)
		options := &redis.RateLimitOptions{
			Algorithm:   rule.Algorithm,
			Limit:       rule.Limit,
			Window:      rule.Window,
			BurstSize:   rule.BurstSize,
			Distributed: true,
		}

		result, err := srl.rateLimiter.CheckLimit(ctx, key, options)
		if err != nil {
			srl.logger.Error("Rate limit check failed", logger.Fields{
				"error": err.Error(),
				"key":   key,
				"rule":  rule.Identifier,
			})
			return nil, err
		}

		if !result.Allowed {
			srl.logger.Warn("Rate limit exceeded", logger.Fields{
				"ip":        rateLimitCtx.IP,
				"user_id":   rateLimitCtx.UserID,
				"endpoint":  rateLimitCtx.Endpoint,
				"rule":      rule.Identifier,
				"limit":     result.Limit,
				"remaining": result.Remaining,
			})

			headers := srl.buildRateLimitHeaders(result)
			return &RateLimitDecision{
				Allowed: false,
				Rule:    rule,
				Result:  result,
				Reason:  fmt.Sprintf("rate_limit_exceeded_%s", rule.Type),
				Headers: headers,
			}, nil
		}
	}

	// All rules passed
	return &RateLimitDecision{
		Allowed: true,
		Reason:  "rate_limit_passed",
	}, nil
}

// AddRule adds a new rate limiting rule
func (srl *SecurityRateLimiter) AddRule(ctx context.Context, rule *RateLimitRule) error {
	if rule == nil {
		return errors.NewValidationError("INVALID_RULE", "rate limit rule cannot be nil")
	}

	if err := srl.validateRule(rule); err != nil {
		return err
	}

	ruleID := srl.generateRuleID(rule)

	srl.rulesMu.Lock()
	srl.rules[ruleID] = rule
	srl.rulesMu.Unlock()

	srl.logger.Info("Rate limit rule added", logger.Fields{
		"rule_id":    ruleID,
		"type":       string(rule.Type),
		"identifier": rule.Identifier,
		"limit":      rule.Limit,
		"window":     rule.Window.String(),
	})

	return nil
}

// RemoveRule removes a rate limiting rule
func (srl *SecurityRateLimiter) RemoveRule(ctx context.Context, ruleID string) error {
	if ruleID == "" {
		return errors.NewValidationError("INVALID_RULE_ID", "rule ID cannot be empty")
	}

	srl.rulesMu.Lock()
	defer srl.rulesMu.Unlock()

	if _, exists := srl.rules[ruleID]; !exists {
		return errors.NewValidationError("RULE_NOT_FOUND", "rate limit rule not found")
	}

	delete(srl.rules, ruleID)

	srl.logger.Info("Rate limit rule removed", logger.Fields{
		"rule_id": ruleID,
	})

	return nil
}

// UpdateRule updates an existing rate limiting rule
func (srl *SecurityRateLimiter) UpdateRule(ctx context.Context, ruleID string, rule *RateLimitRule) error {
	if ruleID == "" {
		return errors.NewValidationError("INVALID_RULE_ID", "rule ID cannot be empty")
	}

	if rule == nil {
		return errors.NewValidationError("INVALID_RULE", "rate limit rule cannot be nil")
	}

	if err := srl.validateRule(rule); err != nil {
		return err
	}

	srl.rulesMu.Lock()
	defer srl.rulesMu.Unlock()

	if _, exists := srl.rules[ruleID]; !exists {
		return errors.NewValidationError("RULE_NOT_FOUND", "rate limit rule not found")
	}

	srl.rules[ruleID] = rule

	srl.logger.Info("Rate limit rule updated", logger.Fields{
		"rule_id":    ruleID,
		"type":       string(rule.Type),
		"identifier": rule.Identifier,
		"limit":      rule.Limit,
		"window":     rule.Window.String(),
	})

	return nil
}

// GetRules retrieves all active rate limiting rules
func (srl *SecurityRateLimiter) GetRules(ctx context.Context) ([]*RateLimitRule, error) {
	srl.rulesMu.RLock()
	defer srl.rulesMu.RUnlock()

	rules := make([]*RateLimitRule, 0, len(srl.rules))
	for _, rule := range srl.rules {
		rules = append(rules, rule)
	}

	return rules, nil
}

// GetRulesByType retrieves rules by type
func (srl *SecurityRateLimiter) GetRulesByType(ctx context.Context, ruleType RateLimitType) ([]*RateLimitRule, error) {
	srl.rulesMu.RLock()
	defer srl.rulesMu.RUnlock()

	rules := make([]*RateLimitRule, 0)
	for _, rule := range srl.rules {
		if rule.Type == ruleType {
			rules = append(rules, rule)
		}
	}

	return rules, nil
}

// ResetLimit resets rate limit counters for a specific key
func (srl *SecurityRateLimiter) ResetLimit(ctx context.Context, key string) error {
	if key == "" {
		return errors.NewValidationError("INVALID_KEY", "key cannot be empty")
	}

	return srl.rateLimiter.ResetCounter(ctx, key)
}

// GetLimitStatus gets current status for a specific key
func (srl *SecurityRateLimiter) GetLimitStatus(ctx context.Context, key string) (*redis.RateLimitResult, error) {
	if key == "" {
		return nil, errors.NewValidationError("INVALID_KEY", "key cannot be empty")
	}

	// Get current counter value
	counter, err := srl.rateLimiter.GetCounter(ctx, key)
	if err != nil {
		return nil, err
	}

	// Create a basic result with available information
	// Note: This is a simplified implementation as the underlying rate limiter
	// doesn't provide a direct GetLimitStatus method
	return &redis.RateLimitResult{
		Allowed:   counter >= 0, // Simplified check
		Limit:     0,            // Would need to be set based on rule context
		Remaining: counter,
		ResetTime: time.Now().Add(time.Hour), // Default reset time
	}, nil
}

// IsWhitelisted checks if an IP or identifier is whitelisted
func (srl *SecurityRateLimiter) IsWhitelisted(ctx context.Context, identifier string) (bool, error) {
	if identifier == "" {
		return false, nil
	}

	srl.whitelistMu.RLock()
	defer srl.whitelistMu.RUnlock()

	expiry, exists := srl.whitelist[identifier]
	if !exists {
		return false, nil
	}

	// Check if whitelist entry has expired
	if !expiry.IsZero() && time.Now().After(expiry) {
		// Entry expired, remove it
		srl.whitelistMu.RUnlock()
		srl.whitelistMu.Lock()
		delete(srl.whitelist, identifier)
		srl.whitelistMu.Unlock()
		srl.whitelistMu.RLock()
		return false, nil
	}

	return true, nil
}

// AddToWhitelist adds an identifier to the whitelist
func (srl *SecurityRateLimiter) AddToWhitelist(ctx context.Context, identifier string, expiry *time.Time) error {
	if identifier == "" {
		return errors.NewValidationError("INVALID_IDENTIFIER", "identifier cannot be empty")
	}

	srl.whitelistMu.Lock()
	defer srl.whitelistMu.Unlock()

	var expiryTime time.Time
	if expiry != nil {
		expiryTime = *expiry
	}

	srl.whitelist[identifier] = expiryTime

	srl.logger.Info("Identifier added to whitelist", logger.Fields{
		"identifier": identifier,
		"expiry":     expiryTime,
	})

	return nil
}

// RemoveFromWhitelist removes an identifier from the whitelist
func (srl *SecurityRateLimiter) RemoveFromWhitelist(ctx context.Context, identifier string) error {
	if identifier == "" {
		return errors.NewValidationError("INVALID_IDENTIFIER", "identifier cannot be empty")
	}

	srl.whitelistMu.Lock()
	defer srl.whitelistMu.Unlock()

	delete(srl.whitelist, identifier)

	srl.logger.Info("Identifier removed from whitelist", logger.Fields{
		"identifier": identifier,
	})

	return nil
}

// GetStats retrieves rate limiting statistics
func (srl *SecurityRateLimiter) GetStats(ctx context.Context) (*redis.RateLimitStats, error) {
	return srl.rateLimiter.GetStats(ctx)
}

// Close closes the rate limiter and releases resources
func (srl *SecurityRateLimiter) Close() error {
	srl.mu.Lock()
	defer srl.mu.Unlock()

	if srl.closed {
		return nil
	}

	srl.closed = true
	return srl.rateLimiter.Close()
}

// initializeDefaultRules sets up default rate limiting rules
func (srl *SecurityRateLimiter) initializeDefaultRules() {
	// Default IP-based rate limiting
	if srl.config.RateLimitPerIP > 0 {
		ipRule := &RateLimitRule{
			Type:       RateLimitTypeIP,
			Identifier: "*",
			Limit:      int64(srl.config.RateLimitPerIP),
			Window:     time.Hour,
			BurstSize:  int64(srl.config.RateLimitPerIP / 10), // 10% burst
			Algorithm:  redis.AlgorithmSlidingWindow,
			Priority:   1,
			Enabled:    true,
		}
		srl.rules[srl.generateRuleID(ipRule)] = ipRule
	}

	// Default user-based rate limiting
	if srl.config.RateLimitPerUser > 0 {
		userRule := &RateLimitRule{
			Type:       RateLimitTypeUser,
			Identifier: "*",
			Limit:      int64(srl.config.RateLimitPerUser),
			Window:     time.Hour,
			BurstSize:  int64(srl.config.RateLimitPerUser / 10), // 10% burst
			Algorithm:  redis.AlgorithmSlidingWindow,
			Priority:   2,
			Enabled:    true,
		}
		srl.rules[srl.generateRuleID(userRule)] = userRule
	}
}

// findApplicableRules finds rules that apply to the given context
func (srl *SecurityRateLimiter) findApplicableRules(rateLimitCtx *RateLimitContext) []*RateLimitRule {
	srl.rulesMu.RLock()
	defer srl.rulesMu.RUnlock()

	applicableRules := make([]*RateLimitRule, 0)

	for _, rule := range srl.rules {
		if srl.ruleApplies(rule, rateLimitCtx) {
			applicableRules = append(applicableRules, rule)
		}
	}

	// Sort by priority (higher priority first)
	for i := 0; i < len(applicableRules)-1; i++ {
		for j := i + 1; j < len(applicableRules); j++ {
			if applicableRules[i].Priority < applicableRules[j].Priority {
				applicableRules[i], applicableRules[j] = applicableRules[j], applicableRules[i]
			}
		}
	}

	return applicableRules
}

// ruleApplies checks if a rule applies to the given context
func (srl *SecurityRateLimiter) ruleApplies(rule *RateLimitRule, rateLimitCtx *RateLimitContext) bool {
	switch rule.Type {
	case RateLimitTypeIP:
		return rule.Identifier == "*" || rule.Identifier == rateLimitCtx.IP
	case RateLimitTypeUser:
		return rateLimitCtx.UserID != "" && (rule.Identifier == "*" || rule.Identifier == rateLimitCtx.UserID)
	case RateLimitTypeEndpoint:
		return srl.matchesEndpoint(rule.Identifier, rateLimitCtx.Endpoint)
	case RateLimitTypeAPIKey:
		return rateLimitCtx.APIKey != "" && (rule.Identifier == "*" || rule.Identifier == rateLimitCtx.APIKey)
	case RateLimitTypeGlobal:
		return true
	default:
		return false
	}
}

// matchesEndpoint checks if an endpoint pattern matches the actual endpoint
func (srl *SecurityRateLimiter) matchesEndpoint(pattern, endpoint string) bool {
	if pattern == "*" {
		return true
	}

	// Simple wildcard matching
	if strings.Contains(pattern, "*") {
		patternParts := strings.Split(pattern, "*")
		if len(patternParts) == 2 {
			prefix := patternParts[0]
			suffix := patternParts[1]
			return strings.HasPrefix(endpoint, prefix) && strings.HasSuffix(endpoint, suffix)
		}
	}

	return pattern == endpoint
}

// buildRateLimitKey builds a unique key for rate limiting
func (srl *SecurityRateLimiter) buildRateLimitKey(rule *RateLimitRule, rateLimitCtx *RateLimitContext) string {
	var keyParts []string

	switch rule.Type {
	case RateLimitTypeIP:
		keyParts = []string{"security", "rate_limit", "ip", rateLimitCtx.IP}
	case RateLimitTypeUser:
		keyParts = []string{"security", "rate_limit", "user", rateLimitCtx.UserID}
	case RateLimitTypeEndpoint:
		keyParts = []string{"security", "rate_limit", "endpoint", rateLimitCtx.Endpoint}
	case RateLimitTypeAPIKey:
		keyParts = []string{"security", "rate_limit", "api_key", rateLimitCtx.APIKey}
	case RateLimitTypeGlobal:
		keyParts = []string{"security", "rate_limit", "global"}
	default:
		keyParts = []string{"security", "rate_limit", "unknown"}
	}

	return strings.Join(keyParts, ":")
}

// buildRateLimitHeaders builds HTTP headers for rate limit responses
func (srl *SecurityRateLimiter) buildRateLimitHeaders(result *redis.RateLimitResult) map[string]string {
	headers := make(map[string]string)

	headers["X-RateLimit-Limit"] = strconv.FormatInt(result.Limit, 10)
	headers["X-RateLimit-Remaining"] = strconv.FormatInt(result.Remaining, 10)
	headers["X-RateLimit-Reset"] = strconv.FormatInt(result.ResetTime.Unix(), 10)

	if result.RetryAfter != nil {
		headers["Retry-After"] = strconv.FormatInt(int64(result.RetryAfter.Seconds()), 10)
	}

	return headers
}

// validateRule validates a rate limiting rule
func (srl *SecurityRateLimiter) validateRule(rule *RateLimitRule) error {
	if rule.Identifier == "" {
		return errors.NewValidationError("INVALID_IDENTIFIER", "rule identifier cannot be empty")
	}

	if rule.Limit <= 0 {
		return errors.NewValidationError("INVALID_LIMIT", "rule limit must be greater than zero")
	}

	if rule.Window <= 0 {
		return errors.NewValidationError("INVALID_WINDOW", "rule window must be greater than zero")
	}

	if rule.BurstSize < 0 {
		return errors.NewValidationError("INVALID_BURST_SIZE", "rule burst size cannot be negative")
	}

	validAlgorithms := map[redis.RateLimitAlgorithm]bool{
		redis.AlgorithmFixedWindow:   true,
		redis.AlgorithmSlidingWindow: true,
		redis.AlgorithmTokenBucket:   true,
	}

	if !validAlgorithms[rule.Algorithm] {
		return errors.NewValidationError("INVALID_ALGORITHM", "invalid rate limiting algorithm")
	}

	validTypes := map[RateLimitType]bool{
		RateLimitTypeIP:       true,
		RateLimitTypeUser:     true,
		RateLimitTypeEndpoint: true,
		RateLimitTypeAPIKey:   true,
		RateLimitTypeGlobal:   true,
	}

	if !validTypes[rule.Type] {
		return errors.NewValidationError("INVALID_TYPE", "invalid rate limit type")
	}

	return nil
}

// generateRuleID generates a unique ID for a rule
func (srl *SecurityRateLimiter) generateRuleID(rule *RateLimitRule) string {
	return fmt.Sprintf("%s:%s:%d:%s", rule.Type, rule.Identifier, rule.Limit, rule.Window.String())
}

// Middleware creates an HTTP middleware for rate limiting
func (srl *SecurityRateLimiter) Middleware() func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ctx := r.Context()

			// Build rate limit context
			rateLimitCtx := &RateLimitContext{
				IP:        srl.extractIP(r),
				UserID:    srl.extractUserID(r),
				APIKey:    srl.extractAPIKey(r),
				Endpoint:  r.URL.Path,
				Method:    r.Method,
				UserAgent: r.UserAgent(),
				Headers:   srl.extractRelevantHeaders(r),
			}

			// Check rate limit
			decision, err := srl.CheckRateLimit(ctx, rateLimitCtx)
			if err != nil {
				srl.logger.Error("Rate limit check failed", logger.Fields{
					"error": err.Error(),
					"ip":    rateLimitCtx.IP,
					"path":  r.URL.Path,
				})
				http.Error(w, "Internal Server Error", http.StatusInternalServerError)
				return
			}

			// Add rate limit headers
			if decision.Headers != nil {
				for key, value := range decision.Headers {
					w.Header().Set(key, value)
				}
			}

			// Check if request is allowed
			if !decision.Allowed {
				w.WriteHeader(http.StatusTooManyRequests)
				w.Write([]byte("Rate limit exceeded"))
				return
			}

			// Continue to next handler
			next.ServeHTTP(w, r)
		})
	}
}

// extractIP extracts the client IP address from the request
func (srl *SecurityRateLimiter) extractIP(r *http.Request) string {
	// Check X-Forwarded-For header first
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		ips := strings.Split(xff, ",")
		if len(ips) > 0 {
			return strings.TrimSpace(ips[0])
		}
	}

	// Check X-Real-IP header
	if xri := r.Header.Get("X-Real-IP"); xri != "" {
		return xri
	}

	// Fall back to RemoteAddr
	if ip := strings.Split(r.RemoteAddr, ":"); len(ip) > 0 {
		return ip[0]
	}

	return r.RemoteAddr
}

// extractUserID extracts the user ID from the request context or headers
func (srl *SecurityRateLimiter) extractUserID(r *http.Request) string {
	// Try to get from context first (set by auth middleware)
	if userID := r.Context().Value("user_id"); userID != nil {
		if uid, ok := userID.(string); ok {
			return uid
		}
	}

	// Try to get from custom header
	if userID := r.Header.Get("X-User-ID"); userID != "" {
		return userID
	}

	return ""
}

// extractAPIKey extracts the API key from the request
func (srl *SecurityRateLimiter) extractAPIKey(r *http.Request) string {
	// Check X-API-Key header
	if apiKey := r.Header.Get("X-API-Key"); apiKey != "" {
		return apiKey
	}

	// Check Authorization header for API key
	if auth := r.Header.Get("Authorization"); auth != "" {
		if strings.HasPrefix(auth, "ApiKey ") {
			return strings.TrimPrefix(auth, "ApiKey ")
		}
	}

	return ""
}

// extractRelevantHeaders extracts relevant headers for rate limiting
func (srl *SecurityRateLimiter) extractRelevantHeaders(r *http.Request) map[string]string {
	headers := make(map[string]string)

	// Add relevant headers
	relevantHeaders := []string{
		"User-Agent",
		"X-Forwarded-For",
		"X-Real-IP",
		"X-API-Key",
		"Authorization",
	}

	for _, headerName := range relevantHeaders {
		if value := r.Header.Get(headerName); value != "" {
			headers[headerName] = value
		}
	}

	return headers
}
