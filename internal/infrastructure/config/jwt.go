package config

import (
	"crypto/rand"
	"crypto/rsa"
	"fmt"
	"time"
)

// JWTConfig holds JWT configuration
type JWTConfig struct {
	// Secret configuration
	Secret    string `mapstructure:"secret" validate:"required,min=32"`
	SecretKey []byte `mapstructure:"-"`

	// RSA Keys for asymmetric signing
	PrivateKeyPath string          `mapstructure:"private_key_path"`
	PublicKeyPath  string          `mapstructure:"public_key_path"`
	PrivateKey     *rsa.PrivateKey `mapstructure:"-"`
	PublicKey      *rsa.PublicKey  `mapstructure:"-"`

	// Token configuration
	Issuer          string        `mapstructure:"issuer" validate:"required"`
	Audience        []string      `mapstructure:"audience" validate:"required"`
	AccessTokenTTL  time.Duration `mapstructure:"access_token_ttl" validate:"required"`
	RefreshTokenTTL time.Duration `mapstructure:"refresh_token_ttl" validate:"required"`
	CleanupInterval time.Duration `mapstructure:"cleanup_interval"`

	// Signing configuration
	SigningMethod    string      `mapstructure:"signing_method" validate:"required,oneof=HS256 HS384 HS512 RS256 RS384 RS512 ES256 ES384 ES512"`
	SigningAlgorithm interface{} `mapstructure:"-"`

	// Security configuration
	EnableJTI   bool          `mapstructure:"enable_jti"`
	EnableNBF   bool          `mapstructure:"enable_nbf"`
	ClockSkew   time.Duration `mapstructure:"clock_skew"`
	MaxTokenAge time.Duration `mapstructure:"max_token_age"`

	// Refresh token configuration
	RefreshToken RefreshTokenConfig `mapstructure:"refresh_token"`

	// Blacklist configuration
	Blacklist BlacklistConfig `mapstructure:"blacklist"`

	// Rate limiting
	RateLimit RateLimitConfig `mapstructure:"rate_limit"`

	// Cookie configuration
	Cookie CookieConfig `mapstructure:"cookie"`

	// Header configuration
	Header HeaderConfig `mapstructure:"header"`

	// Validation configuration
	Validation ValidationConfig `mapstructure:"validation"`

	// Logging configuration
	Logging JWTLoggingConfig `mapstructure:"logging"`

	// Metrics configuration
	Metrics JWTMetricsConfig `mapstructure:"metrics"`
}

// RefreshTokenConfig holds refresh token specific configuration
type RefreshTokenConfig struct {
	Enabled         bool          `mapstructure:"enabled"`
	Length          int           `mapstructure:"length" validate:"min=32"`
	Rotate          bool          `mapstructure:"rotate"`
	ReuseInterval   time.Duration `mapstructure:"reuse_interval"`
	MaxReuse        int           `mapstructure:"max_reuse"`
	Family          bool          `mapstructure:"family"`
	Storage         string        `mapstructure:"storage" validate:"oneof=redis memory database"`
	CleanupInterval time.Duration `mapstructure:"cleanup_interval"`
}

// BlacklistConfig holds token blacklist configuration
type BlacklistConfig struct {
	Enabled         bool          `mapstructure:"enabled"`
	Storage         string        `mapstructure:"storage" validate:"oneof=redis memory database"`
	CleanupInterval time.Duration `mapstructure:"cleanup_interval"`
	MaxSize         int           `mapstructure:"max_size"`
	TTL             time.Duration `mapstructure:"ttl"`
}

// RateLimitConfig holds JWT rate limiting configuration
type RateLimitConfig struct {
	Enabled        bool          `mapstructure:"enabled"`
	MaxRequests    int           `mapstructure:"max_requests"`
	Window         time.Duration `mapstructure:"window"`
	BurstSize      int           `mapstructure:"burst_size"`
	Storage        string        `mapstructure:"storage" validate:"oneof=redis memory"`
	SkipSuccessful bool          `mapstructure:"skip_successful"`
}

// CookieConfig holds JWT cookie configuration
type CookieConfig struct {
	Enabled  bool   `mapstructure:"enabled"`
	Name     string `mapstructure:"name"`
	Domain   string `mapstructure:"domain"`
	Path     string `mapstructure:"path"`
	Secure   bool   `mapstructure:"secure"`
	HTTPOnly bool   `mapstructure:"http_only"`
	SameSite string `mapstructure:"same_site" validate:"oneof=strict lax none"`
	MaxAge   int    `mapstructure:"max_age"`
}

// HeaderConfig holds JWT header configuration
type HeaderConfig struct {
	AuthorizationHeader string            `mapstructure:"authorization_header"`
	TokenPrefix         string            `mapstructure:"token_prefix"`
	CustomHeaders       map[string]string `mapstructure:"custom_headers"`
	CORSHeaders         []string          `mapstructure:"cors_headers"`
}

// ValidationConfig holds JWT validation configuration
type ValidationConfig struct {
	ValidateIssuer       bool     `mapstructure:"validate_issuer"`
	ValidateAudience     bool     `mapstructure:"validate_audience"`
	ValidateExpiry       bool     `mapstructure:"validate_expiry"`
	ValidateNotBefore    bool     `mapstructure:"validate_not_before"`
	ValidateIssuedAt     bool     `mapstructure:"validate_issued_at"`
	RequiredClaims       []string `mapstructure:"required_claims"`
	SkipClaimsValidation bool     `mapstructure:"skip_claims_validation"`
}

// JWTLoggingConfig holds JWT logging configuration
type JWTLoggingConfig struct {
	Enabled            bool     `mapstructure:"enabled"`
	Level              string   `mapstructure:"level" validate:"oneof=debug info warn error"`
	LogTokenCreation   bool     `mapstructure:"log_token_creation"`
	LogTokenValidation bool     `mapstructure:"log_token_validation"`
	LogTokenExpiry     bool     `mapstructure:"log_token_expiry"`
	LogFailures        bool     `mapstructure:"log_failures"`
	SensitiveFields    []string `mapstructure:"sensitive_fields"`
}

// JWTMetricsConfig holds JWT metrics configuration
type JWTMetricsConfig struct {
	Enabled              bool   `mapstructure:"enabled"`
	Namespace            string `mapstructure:"namespace"`
	Subsystem            string `mapstructure:"subsystem"`
	CollectTokenMetrics  bool   `mapstructure:"collect_token_metrics"`
	CollectErrorMetrics  bool   `mapstructure:"collect_error_metrics"`
	CollectTimingMetrics bool   `mapstructure:"collect_timing_metrics"`
}

// JWTManager manages JWT operations
type JWTManager struct {
	config *JWTConfig
}

// NewJWTManager creates a new JWT manager
func NewJWTManager(config *JWTConfig) (*JWTManager, error) {
	if err := config.Validate(); err != nil {
		return nil, fmt.Errorf("invalid JWT configuration: %w", err)
	}

	if err := config.Initialize(); err != nil {
		return nil, fmt.Errorf("failed to initialize JWT configuration: %w", err)
	}

	return &JWTManager{
		config: config,
	}, nil
}

// GetConfig returns the JWT configuration
func (m *JWTManager) GetConfig() *JWTConfig {
	return m.config
}

// GenerateToken generates a new JWT token
func (m *JWTManager) GenerateToken(claims map[string]interface{}) (string, error) {
	// Add standard claims
	now := time.Now()
	claims["iat"] = now.Unix()
	claims["exp"] = now.Add(m.config.AccessTokenTTL).Unix()
	claims["iss"] = m.config.Issuer
	claims["aud"] = m.config.Audience

	if m.config.EnableNBF {
		claims["nbf"] = now.Unix()
	}

	if m.config.EnableJTI {
		jti, err := generateJTI()
		if err != nil {
			return "", fmt.Errorf("failed to generate JTI: %w", err)
		}
		claims["jti"] = jti
	}

	// Token generation would be implemented with actual JWT library
	// This is a placeholder for the actual implementation
	return "", fmt.Errorf("token generation not implemented")
}

// ValidateToken validates a JWT token
func (m *JWTManager) ValidateToken(tokenString string) (interface{}, error) {
	// Token validation would be implemented with actual JWT library
	// This is a placeholder for the actual implementation
	return nil, fmt.Errorf("token validation not implemented")
}

// validateClaims validates JWT claims
func (m *JWTManager) validateClaims(claims map[string]interface{}) error {
	// Validate required claims
	for _, claim := range m.config.Validation.RequiredClaims {
		if _, exists := claims[claim]; !exists {
			return fmt.Errorf("missing required claim: %s", claim)
		}
	}

	// Validate issuer
	if m.config.Validation.ValidateIssuer {
		if iss, ok := claims["iss"].(string); !ok || iss != m.config.Issuer {
			return fmt.Errorf("invalid issuer")
		}
	}

	// Validate audience
	if m.config.Validation.ValidateAudience {
		if aud, ok := claims["aud"]; ok {
			switch v := aud.(type) {
			case string:
				if !contains(m.config.Audience, v) {
					return fmt.Errorf("invalid audience")
				}
			case []interface{}:
				valid := false
				for _, a := range v {
					if audStr, ok := a.(string); ok && contains(m.config.Audience, audStr) {
						valid = true
						break
					}
				}
				if !valid {
					return fmt.Errorf("invalid audience")
				}
			}
		}
	}

	return nil
}

// Validate validates the JWT configuration
func (c *JWTConfig) Validate() error {
	if c.Secret == "" && c.PrivateKeyPath == "" {
		return fmt.Errorf("either secret or private key path must be provided")
	}

	if c.AccessTokenTTL <= 0 {
		return fmt.Errorf("access token TTL must be positive")
	}

	if c.RefreshTokenTTL <= 0 {
		return fmt.Errorf("refresh token TTL must be positive")
	}

	if c.RefreshTokenTTL <= c.AccessTokenTTL {
		return fmt.Errorf("refresh token TTL must be greater than access token TTL")
	}

	if c.Issuer == "" {
		return fmt.Errorf("issuer is required")
	}

	if len(c.Audience) == 0 {
		return fmt.Errorf("at least one audience is required")
	}

	validMethods := []string{"HS256", "HS384", "HS512", "RS256", "RS384", "RS512", "ES256", "ES384", "ES512"}
	if !contains(validMethods, c.SigningMethod) {
		return fmt.Errorf("invalid signing method: %s", c.SigningMethod)
	}

	return nil
}

// Initialize initializes the JWT configuration
func (c *JWTConfig) Initialize() error {
	// Initialize secret key
	if c.Secret != "" {
		c.SecretKey = []byte(c.Secret)
	}

	// Initialize RSA keys
	if c.PrivateKeyPath != "" {
		privateKey, err := loadPrivateKey(c.PrivateKeyPath)
		if err != nil {
			return fmt.Errorf("failed to load private key: %w", err)
		}
		c.PrivateKey = privateKey
		c.PublicKey = &privateKey.PublicKey
	} else if c.PublicKeyPath != "" {
		publicKey, err := loadPublicKey(c.PublicKeyPath)
		if err != nil {
			return fmt.Errorf("failed to load public key: %w", err)
		}
		c.PublicKey = publicKey
	}

	// Initialize signing algorithm
	// This would be implemented with actual JWT library
	c.SigningAlgorithm = c.SigningMethod

	// Set defaults
	if c.ClockSkew == 0 {
		c.ClockSkew = 5 * time.Minute
	}

	if c.CleanupInterval == 0 {
		c.CleanupInterval = 1 * time.Hour
	}

	if c.RefreshToken.Length == 0 {
		c.RefreshToken.Length = 64
	}

	if c.RefreshToken.CleanupInterval == 0 {
		c.RefreshToken.CleanupInterval = 1 * time.Hour
	}

	if c.Blacklist.CleanupInterval == 0 {
		c.Blacklist.CleanupInterval = 1 * time.Hour
	}

	if c.Header.AuthorizationHeader == "" {
		c.Header.AuthorizationHeader = "Authorization"
	}

	if c.Header.TokenPrefix == "" {
		c.Header.TokenPrefix = "Bearer "
	}

	if c.Cookie.Name == "" {
		c.Cookie.Name = "jwt_token"
	}

	if c.Cookie.Path == "" {
		c.Cookie.Path = "/"
	}

	return nil
}

// GetAccessTokenTTL returns the access token TTL
func (c *JWTConfig) GetAccessTokenTTL() time.Duration {
	return c.AccessTokenTTL
}

// GetRefreshTokenTTL returns the refresh token TTL
func (c *JWTConfig) GetRefreshTokenTTL() time.Duration {
	return c.RefreshTokenTTL
}

// GetIssuer returns the token issuer
func (c *JWTConfig) GetIssuer() string {
	return c.Issuer
}

// GetAudience returns the token audience
func (c *JWTConfig) GetAudience() []string {
	return c.Audience
}

// GetSigningMethod returns the signing method
func (c *JWTConfig) GetSigningMethod() string {
	return c.SigningMethod
}

// IsRefreshTokenEnabled returns whether refresh tokens are enabled
func (c *JWTConfig) IsRefreshTokenEnabled() bool {
	return c.RefreshToken.Enabled
}

// IsBlacklistEnabled returns whether token blacklisting is enabled
func (c *JWTConfig) IsBlacklistEnabled() bool {
	return c.Blacklist.Enabled
}

// IsRateLimitEnabled returns whether rate limiting is enabled
func (c *JWTConfig) IsRateLimitEnabled() bool {
	return c.RateLimit.Enabled
}

// IsCookieEnabled returns whether cookie support is enabled
func (c *JWTConfig) IsCookieEnabled() bool {
	return c.Cookie.Enabled
}

// IsLoggingEnabled returns whether logging is enabled
func (c *JWTConfig) IsLoggingEnabled() bool {
	return c.Logging.Enabled
}

// IsMetricsEnabled returns whether metrics collection is enabled
func (c *JWTConfig) IsMetricsEnabled() bool {
	return c.Metrics.Enabled
}

// Helper functions

// generateJTI generates a unique JWT ID
func generateJTI() (string, error) {
	bytes := make([]byte, 16)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	return fmt.Sprintf("%x", bytes), nil
}

// loadPrivateKey loads an RSA private key from file
func loadPrivateKey(path string) (*rsa.PrivateKey, error) {
	// Implementation would read from file system
	// This is a placeholder for the actual implementation
	return nil, fmt.Errorf("private key loading not implemented")
}

// loadPublicKey loads an RSA public key from file
func loadPublicKey(path string) (*rsa.PublicKey, error) {
	// Implementation would read from file system
	// This is a placeholder for the actual implementation
	return nil, fmt.Errorf("public key loading not implemented")
}

// contains checks if a slice contains a string
func contains(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}
