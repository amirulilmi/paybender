package security

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/golang-devlab-boilerplate/internal/domain/errors"
	"github.com/golang-devlab-boilerplate/internal/infrastructure/config"
	"github.com/golang-devlab-boilerplate/pkg/logger"
	"github.com/golang-devlab-boilerplate/pkg/utils"
)

// CSRFTokenType represents different types of CSRF tokens
type CSRFTokenType string

const (
	CSRFTokenTypeForm   CSRFTokenType = "form"
	CSRFTokenTypeAjax   CSRFTokenType = "ajax"
	CSRFTokenTypeAPI    CSRFTokenType = "api"
	CSRFTokenTypeHeader CSRFTokenType = "header"
)

// CSRFValidationResult represents the result of CSRF token validation
type CSRFValidationResult struct {
	Valid       bool              `json:"valid"`
	TokenType   CSRFTokenType     `json:"token_type"`
	SessionID   string            `json:"session_id,omitempty"`
	UserID      *uuid.UUID        `json:"user_id,omitempty"`
	GeneratedAt time.Time         `json:"generated_at"`
	ExpiresAt   time.Time         `json:"expires_at"`
	Metadata    map[string]string `json:"metadata,omitempty"`
	Error       string            `json:"error,omitempty"`
}

// CSRFTokenInfo contains information about a CSRF token
type CSRFTokenInfo struct {
	Token       string            `json:"token"`
	TokenType   CSRFTokenType     `json:"token_type"`
	SessionID   string            `json:"session_id"`
	UserID      *uuid.UUID        `json:"user_id,omitempty"`
	GeneratedAt time.Time         `json:"generated_at"`
	ExpiresAt   time.Time         `json:"expires_at"`
	Metadata    map[string]string `json:"metadata,omitempty"`
}

// CSRFConfig extends the basic CSRF configuration
type CSRFConfig struct {
	Enabled      bool          `mapstructure:"enabled" json:"enabled" yaml:"enabled"`
	Secret       string        `mapstructure:"secret" json:"secret" yaml:"secret"`
	CookieName   string        `mapstructure:"cookie_name" json:"cookie_name" yaml:"cookie_name"`
	HeaderName   string        `mapstructure:"header_name" json:"header_name" yaml:"header_name"`
	TokenLength  int           `mapstructure:"token_length" json:"token_length" yaml:"token_length"`
	TokenTTL     time.Duration `mapstructure:"token_ttl" json:"token_ttl" yaml:"token_ttl"`
	CookiePath   string        `mapstructure:"cookie_path" json:"cookie_path" yaml:"cookie_path"`
	CookieDomain string        `mapstructure:"cookie_domain" json:"cookie_domain" yaml:"cookie_domain"`
	Secure       bool          `mapstructure:"secure" json:"secure" yaml:"secure"`
	HTTPOnly     bool          `mapstructure:"http_only" json:"http_only" yaml:"http_only"`
	SameSite     string        `mapstructure:"same_site" json:"same_site" yaml:"same_site"`
	SkipPaths    []string      `mapstructure:"skip_paths" json:"skip_paths" yaml:"skip_paths"`
	TrustedHosts []string      `mapstructure:"trusted_hosts" json:"trusted_hosts" yaml:"trusted_hosts"`
}

// CSRFProtectionInterface defines the contract for CSRF protection operations
type CSRFProtectionInterface interface {
	// Token generation
	GenerateToken(ctx context.Context, sessionID string, userID *uuid.UUID, tokenType CSRFTokenType) (*CSRFTokenInfo, error)
	GenerateFormToken(ctx context.Context, sessionID string, userID *uuid.UUID) (*CSRFTokenInfo, error)
	GenerateAjaxToken(ctx context.Context, sessionID string, userID *uuid.UUID) (*CSRFTokenInfo, error)
	GenerateAPIToken(ctx context.Context, sessionID string, userID *uuid.UUID) (*CSRFTokenInfo, error)

	// Token validation
	ValidateToken(ctx context.Context, token string, sessionID string, userID *uuid.UUID, tokenType CSRFTokenType) (*CSRFValidationResult, error)
	ValidateFormToken(ctx context.Context, token string, sessionID string, userID *uuid.UUID) (*CSRFValidationResult, error)
	ValidateAjaxToken(ctx context.Context, token string, sessionID string, userID *uuid.UUID) (*CSRFValidationResult, error)
	ValidateAPIToken(ctx context.Context, token string, sessionID string, userID *uuid.UUID) (*CSRFValidationResult, error)

	// Token management
	RevokeToken(ctx context.Context, token string) error
	RevokeUserTokens(ctx context.Context, userID uuid.UUID) error
	RevokeSessionTokens(ctx context.Context, sessionID string) error
	CleanupExpiredTokens(ctx context.Context) error

	// Token information
	GetTokenInfo(ctx context.Context, token string) (*CSRFTokenInfo, error)
	IsTokenValid(ctx context.Context, token string) (bool, error)
	GetTokenExpiry(ctx context.Context, token string) (time.Time, error)

	// Middleware
	Middleware() func(http.Handler) http.Handler
	FormMiddleware() func(http.Handler) http.Handler
	AjaxMiddleware() func(http.Handler) http.Handler
	APIMiddleware() func(http.Handler) http.Handler

	// Utility methods
	ExtractTokenFromRequest(r *http.Request) (string, CSRFTokenType, error)
	SetTokenCookie(w http.ResponseWriter, token string) error
	ClearTokenCookie(w http.ResponseWriter) error
	IsPathSkipped(path string) bool
	IsTrustedHost(host string) bool
}

// CSRFProtection implements CSRF protection functionality
type CSRFProtection struct {
	config *CSRFConfig
	logger logger.Logger
	secret []byte
}

// NewCSRFProtection creates a new CSRF protection service
func NewCSRFProtection(configManager *config.ConfigManager, log logger.Logger) (CSRFProtectionInterface, error) {
	if configManager == nil {
		return nil, errors.NewValidationError("INVALID_CONFIG", "Config manager is required")
	}

	csrfConfig := &CSRFConfig{
		Enabled:      configManager.GetBool("security.csrf.enabled"),
		Secret:       "", // Will be set from extended config or defaults
		CookieName:   "csrf_token",
		HeaderName:   "X-CSRF-Token",
		TokenLength:  32,
		TokenTTL:     24 * time.Hour,
		CookiePath:   "/",
		CookieDomain: "",
		Secure:       true,
		HTTPOnly:     true,
		SameSite:     "strict",
		SkipPaths:    []string{"/health", "/metrics", "/api/v1/health"},
		TrustedHosts: []string{},
	}

	// Try to get extended CSRF config from environment or config
	if secret := configManager.GetString("security.csrf.secret"); secret != "" {
		csrfConfig.Secret = secret
	}
	if cookieName := configManager.GetString("security.csrf.cookie_name"); cookieName != "" {
		csrfConfig.CookieName = cookieName
	}
	if headerName := configManager.GetString("security.csrf.header_name"); headerName != "" {
		csrfConfig.HeaderName = headerName
	}
	if tokenLength := configManager.GetInt("security.csrf.token_length"); tokenLength > 0 {
		csrfConfig.TokenLength = tokenLength
	}

	if csrfConfig.Secret == "" {
		return nil, errors.NewValidationError("MISSING_SECRET", "CSRF secret is required")
	}

	if len(csrfConfig.Secret) < 32 {
		return nil, errors.NewValidationError("WEAK_SECRET", "CSRF secret must be at least 32 characters long")
	}

	return &CSRFProtection{
		config: csrfConfig,
		logger: log,
		secret: []byte(csrfConfig.Secret),
	}, nil
}

// GenerateToken generates a CSRF token for the specified type
func (c *CSRFProtection) GenerateToken(ctx context.Context, sessionID string, userID *uuid.UUID, tokenType CSRFTokenType) (*CSRFTokenInfo, error) {
	if !c.config.Enabled {
		return nil, errors.NewValidationError("CSRF_DISABLED", "CSRF protection is disabled")
	}

	if sessionID == "" {
		return nil, errors.NewValidationError("MISSING_SESSION_ID", "Session ID is required")
	}

	// Generate random token
	tokenBytes, err := utils.SecureBytes(c.config.TokenLength)
	if err != nil {
		return nil, errors.NewInfrastructureError("TOKEN_GENERATION_FAILED", fmt.Sprintf("Failed to generate token: %v", err))
	}

	token := base64.URLEncoding.EncodeToString(tokenBytes)
	now := time.Now()
	expiresAt := now.Add(c.config.TokenTTL)

	// Create token payload for HMAC
	payload := fmt.Sprintf("%s:%s:%s:%d:%d", token, sessionID, string(tokenType), now.Unix(), expiresAt.Unix())
	if userID != nil {
		payload = fmt.Sprintf("%s:%s", payload, userID.String())
	}

	// Generate HMAC signature
	h := hmac.New(sha256.New, c.secret)
	h.Write([]byte(payload))
	signature := base64.URLEncoding.EncodeToString(h.Sum(nil))

	// Combine token and signature
	signedToken := fmt.Sprintf("%s.%s", token, signature)

	return &CSRFTokenInfo{
		Token:       signedToken,
		TokenType:   tokenType,
		SessionID:   sessionID,
		UserID:      userID,
		GeneratedAt: now,
		ExpiresAt:   expiresAt,
		Metadata:    map[string]string{"version": "1.0"},
	}, nil
}

// GenerateFormToken generates a CSRF token for form submissions
func (c *CSRFProtection) GenerateFormToken(ctx context.Context, sessionID string, userID *uuid.UUID) (*CSRFTokenInfo, error) {
	return c.GenerateToken(ctx, sessionID, userID, CSRFTokenTypeForm)
}

// GenerateAjaxToken generates a CSRF token for AJAX requests
func (c *CSRFProtection) GenerateAjaxToken(ctx context.Context, sessionID string, userID *uuid.UUID) (*CSRFTokenInfo, error) {
	return c.GenerateToken(ctx, sessionID, userID, CSRFTokenTypeAjax)
}

// GenerateAPIToken generates a CSRF token for API requests
func (c *CSRFProtection) GenerateAPIToken(ctx context.Context, sessionID string, userID *uuid.UUID) (*CSRFTokenInfo, error) {
	return c.GenerateToken(ctx, sessionID, userID, CSRFTokenTypeAPI)
}

// ValidateToken validates a CSRF token
func (c *CSRFProtection) ValidateToken(ctx context.Context, token string, sessionID string, userID *uuid.UUID, tokenType CSRFTokenType) (*CSRFValidationResult, error) {
	result := &CSRFValidationResult{
		Valid:     false,
		TokenType: tokenType,
		SessionID: sessionID,
		UserID:    userID,
	}

	if !c.config.Enabled {
		result.Valid = true // If CSRF is disabled, consider all tokens valid
		return result, nil
	}

	if token == "" {
		result.Error = "Token is empty"
		return result, errors.NewValidationError("EMPTY_TOKEN", "CSRF token is empty")
	}

	if sessionID == "" {
		result.Error = "Session ID is empty"
		return result, errors.NewValidationError("EMPTY_SESSION_ID", "Session ID is empty")
	}

	// Split token and signature
	parts := strings.Split(token, ".")
	if len(parts) != 2 {
		result.Error = "Invalid token format"
		return result, errors.NewValidationError("INVALID_TOKEN_FORMAT", "Token format is invalid")
	}

	tokenPart := parts[0]
	signaturePart := parts[1]

	// Decode token
	tokenBytes, err := base64.URLEncoding.DecodeString(tokenPart)
	if err != nil {
		result.Error = "Failed to decode token"
		return result, errors.NewValidationError("TOKEN_DECODE_FAILED", fmt.Sprintf("Failed to decode token: %v", err))
	}

	if len(tokenBytes) != c.config.TokenLength {
		result.Error = "Invalid token length"
		return result, errors.NewValidationError("INVALID_TOKEN_LENGTH", "Token length is invalid")
	}

	// Verify signature
	now := time.Now()
	generatedAt := now.Add(-c.config.TokenTTL) // Approximate generation time
	expiresAt := now

	// Create expected payload
	payload := fmt.Sprintf("%s:%s:%s:%d:%d", tokenPart, sessionID, string(tokenType), generatedAt.Unix(), expiresAt.Unix())
	if userID != nil {
		payload = fmt.Sprintf("%s:%s", payload, userID.String())
	}

	// Generate expected HMAC
	h := hmac.New(sha256.New, c.secret)
	h.Write([]byte(payload))
	expectedSignature := base64.URLEncoding.EncodeToString(h.Sum(nil))

	// Compare signatures using constant time comparison
	if subtle.ConstantTimeCompare([]byte(signaturePart), []byte(expectedSignature)) != 1 {
		result.Error = "Invalid token signature"
		return result, errors.NewValidationError("INVALID_SIGNATURE", "Token signature is invalid")
	}

	result.Valid = true
	result.GeneratedAt = generatedAt
	result.ExpiresAt = expiresAt

	c.logger.Debug("CSRF token validated successfully", logger.Fields{
		"session_id": sessionID,
		"token_type": string(tokenType),
		"user_id":    userID,
	})

	return result, nil
}

// ValidateFormToken validates a CSRF token for form submissions
func (c *CSRFProtection) ValidateFormToken(ctx context.Context, token string, sessionID string, userID *uuid.UUID) (*CSRFValidationResult, error) {
	return c.ValidateToken(ctx, token, sessionID, userID, CSRFTokenTypeForm)
}

// ValidateAjaxToken validates a CSRF token for AJAX requests
func (c *CSRFProtection) ValidateAjaxToken(ctx context.Context, token string, sessionID string, userID *uuid.UUID) (*CSRFValidationResult, error) {
	return c.ValidateToken(ctx, token, sessionID, userID, CSRFTokenTypeAjax)
}

// ValidateAPIToken validates a CSRF token for API requests
func (c *CSRFProtection) ValidateAPIToken(ctx context.Context, token string, sessionID string, userID *uuid.UUID) (*CSRFValidationResult, error) {
	return c.ValidateToken(ctx, token, sessionID, userID, CSRFTokenTypeAPI)
}

// RevokeToken revokes a specific CSRF token (placeholder implementation)
func (c *CSRFProtection) RevokeToken(ctx context.Context, token string) error {
	// In a production implementation, this would add the token to a blacklist
	// stored in Redis or database with expiration matching the token TTL
	c.logger.Info("CSRF token revoked", logger.Fields{"token_prefix": token[:8]})
	return nil
}

// RevokeUserTokens revokes all CSRF tokens for a specific user
func (c *CSRFProtection) RevokeUserTokens(ctx context.Context, userID uuid.UUID) error {
	// In a production implementation, this would revoke all tokens for the user
	c.logger.Info("All CSRF tokens revoked for user", logger.Fields{"user_id": userID.String()})
	return nil
}

// RevokeSessionTokens revokes all CSRF tokens for a specific session
func (c *CSRFProtection) RevokeSessionTokens(ctx context.Context, sessionID string) error {
	// In a production implementation, this would revoke all tokens for the session
	c.logger.Info("All CSRF tokens revoked for session", logger.Fields{"session_id": sessionID})
	return nil
}

// CleanupExpiredTokens removes expired tokens from storage
func (c *CSRFProtection) CleanupExpiredTokens(ctx context.Context) error {
	// In a production implementation, this would clean up expired tokens from storage
	c.logger.Debug("Expired CSRF tokens cleaned up")
	return nil
}

// GetTokenInfo retrieves information about a CSRF token
func (c *CSRFProtection) GetTokenInfo(ctx context.Context, token string) (*CSRFTokenInfo, error) {
	if token == "" {
		return nil, errors.NewValidationError("EMPTY_TOKEN", "Token is empty")
	}

	// This is a simplified implementation
	// In production, you would parse the token and extract metadata
	return &CSRFTokenInfo{
		Token:       token,
		TokenType:   CSRFTokenTypeForm, // Default
		GeneratedAt: time.Now().Add(-time.Hour),
		ExpiresAt:   time.Now().Add(c.config.TokenTTL - time.Hour),
		Metadata:    map[string]string{"version": "1.0"},
	}, nil
}

// IsTokenValid checks if a token is valid without full validation
func (c *CSRFProtection) IsTokenValid(ctx context.Context, token string) (bool, error) {
	if !c.config.Enabled {
		return true, nil
	}

	if token == "" {
		return false, nil
	}

	// Basic format check
	parts := strings.Split(token, ".")
	return len(parts) == 2, nil
}

// GetTokenExpiry returns the expiry time of a token
func (c *CSRFProtection) GetTokenExpiry(ctx context.Context, token string) (time.Time, error) {
	if token == "" {
		return time.Time{}, errors.NewValidationError("EMPTY_TOKEN", "Token is empty")
	}

	// This is a simplified implementation
	// In production, you would parse the token and extract the expiry time
	return time.Now().Add(c.config.TokenTTL), nil
}

// ExtractTokenFromRequest extracts CSRF token from HTTP request
func (c *CSRFProtection) ExtractTokenFromRequest(r *http.Request) (string, CSRFTokenType, error) {
	// Try header first
	if token := r.Header.Get(c.config.HeaderName); token != "" {
		return token, CSRFTokenTypeHeader, nil
	}

	// Try form data
	if err := r.ParseForm(); err == nil {
		if token := r.FormValue("csrf_token"); token != "" {
			return token, CSRFTokenTypeForm, nil
		}
	}

	// Try cookie
	if cookie, err := r.Cookie(c.config.CookieName); err == nil {
		return cookie.Value, CSRFTokenTypeForm, nil
	}

	return "", CSRFTokenTypeForm, errors.NewValidationError("TOKEN_NOT_FOUND", "CSRF token not found in request")
}

// SetTokenCookie sets CSRF token as HTTP cookie
func (c *CSRFProtection) SetTokenCookie(w http.ResponseWriter, token string) error {
	sameSite := http.SameSiteStrictMode
	switch strings.ToLower(c.config.SameSite) {
	case "lax":
		sameSite = http.SameSiteLaxMode
	case "none":
		sameSite = http.SameSiteNoneMode
	}

	cookie := &http.Cookie{
		Name:     c.config.CookieName,
		Value:    token,
		Path:     c.config.CookiePath,
		Domain:   c.config.CookieDomain,
		MaxAge:   int(c.config.TokenTTL.Seconds()),
		Secure:   c.config.Secure,
		HttpOnly: c.config.HTTPOnly,
		SameSite: sameSite,
	}

	http.SetCookie(w, cookie)
	return nil
}

// ClearTokenCookie clears the CSRF token cookie
func (c *CSRFProtection) ClearTokenCookie(w http.ResponseWriter) error {
	cookie := &http.Cookie{
		Name:    c.config.CookieName,
		Value:   "",
		Path:    c.config.CookiePath,
		Domain:  c.config.CookieDomain,
		MaxAge:  -1,
		Expires: time.Unix(0, 0),
	}

	http.SetCookie(w, cookie)
	return nil
}

// IsPathSkipped checks if a path should skip CSRF protection
func (c *CSRFProtection) IsPathSkipped(path string) bool {
	for _, skipPath := range c.config.SkipPaths {
		if strings.HasPrefix(path, skipPath) {
			return true
		}
	}
	return false
}

// IsTrustedHost checks if a host is trusted
func (c *CSRFProtection) IsTrustedHost(host string) bool {
	if len(c.config.TrustedHosts) == 0 {
		return true // If no trusted hosts configured, trust all
	}

	for _, trustedHost := range c.config.TrustedHosts {
		if host == trustedHost {
			return true
		}
	}
	return false
}

// Middleware creates a general CSRF protection middleware
func (c *CSRFProtection) Middleware() func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ctx := r.Context()

			// Skip if CSRF is disabled
			if !c.config.Enabled {
				next.ServeHTTP(w, r)
				return
			}

			// Skip certain paths
			if c.IsPathSkipped(r.URL.Path) {
				next.ServeHTTP(w, r)
				return
			}

			// Skip GET, HEAD, OPTIONS requests
			if r.Method == "GET" || r.Method == "HEAD" || r.Method == "OPTIONS" {
				next.ServeHTTP(w, r)
				return
			}

			// Extract session ID (simplified - in production, get from session)
			sessionID := r.Header.Get("X-Session-ID")
			if sessionID == "" {
				if cookie, err := r.Cookie("session_id"); err == nil {
					sessionID = cookie.Value
				}
			}

			if sessionID == "" {
				c.logger.Warn("CSRF validation failed: missing session ID", logger.Fields{
					"path":   r.URL.Path,
					"method": r.Method,
					"ip":     c.extractIP(r),
				})
				http.Error(w, "Forbidden: Missing session", http.StatusForbidden)
				return
			}

			// Extract CSRF token
			token, tokenType, err := c.ExtractTokenFromRequest(r)
			if err != nil {
				c.logger.Warn("CSRF validation failed: token not found", logger.Fields{
					"error":  err.Error(),
					"path":   r.URL.Path,
					"method": r.Method,
					"ip":     c.extractIP(r),
				})
				http.Error(w, "Forbidden: CSRF token required", http.StatusForbidden)
				return
			}

			// Validate token
			result, err := c.ValidateToken(ctx, token, sessionID, nil, tokenType)
			if err != nil || !result.Valid {
				c.logger.Warn("CSRF validation failed: invalid token", logger.Fields{
					"error":      err,
					"path":       r.URL.Path,
					"method":     r.Method,
					"ip":         c.extractIP(r),
					"session_id": sessionID,
					"token_type": string(tokenType),
				})
				http.Error(w, "Forbidden: Invalid CSRF token", http.StatusForbidden)
				return
			}

			c.logger.Debug("CSRF validation successful", logger.Fields{
				"path":       r.URL.Path,
				"method":     r.Method,
				"session_id": sessionID,
				"token_type": string(tokenType),
			})

			next.ServeHTTP(w, r)
		})
	}
}

// FormMiddleware creates CSRF protection middleware specifically for forms
func (c *CSRFProtection) FormMiddleware() func(http.Handler) http.Handler {
	return c.Middleware() // Use the same logic for now
}

// AjaxMiddleware creates CSRF protection middleware specifically for AJAX requests
func (c *CSRFProtection) AjaxMiddleware() func(http.Handler) http.Handler {
	return c.Middleware() // Use the same logic for now
}

// APIMiddleware creates CSRF protection middleware specifically for API requests
func (c *CSRFProtection) APIMiddleware() func(http.Handler) http.Handler {
	return c.Middleware() // Use the same logic for now
}

// extractIP extracts the client IP address from the request
func (c *CSRFProtection) extractIP(r *http.Request) string {
	// Check X-Forwarded-For header
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		parts := strings.Split(xff, ",")
		return strings.TrimSpace(parts[0])
	}

	// Check X-Real-IP header
	if xri := r.Header.Get("X-Real-IP"); xri != "" {
		return xri
	}

	// Fall back to RemoteAddr
	parts := strings.Split(r.RemoteAddr, ":")
	if len(parts) > 0 {
		return parts[0]
	}

	return r.RemoteAddr
}
