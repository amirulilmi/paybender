package valueobject

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

// JWTClaimsType represents the type of JWT token
type JWTClaimsType string

const (
	JWTClaimsTypeAccess  JWTClaimsType = "access"
	JWTClaimsTypeRefresh JWTClaimsType = "refresh"
	JWTClaimsTypeReset   JWTClaimsType = "reset"
	JWTClaimsTypeVerify  JWTClaimsType = "verify"
	JWTClaimsTypeInvite  JWTClaimsType = "invite"
)

// JWTClaimsScope represents the scope of the JWT token
type JWTClaimsScope string

const (
	JWTClaimsScopeRead      JWTClaimsScope = "read"
	JWTClaimsScopeWrite     JWTClaimsScope = "write"
	JWTClaimsScopeAdmin     JWTClaimsScope = "admin"
	JWTClaimsScopeSystem    JWTClaimsScope = "system"
	JWTClaimsScopeAPI       JWTClaimsScope = "api"
	JWTClaimsScopeWebhook   JWTClaimsScope = "webhook"
	JWTClaimsScopeInternal  JWTClaimsScope = "internal"
)

// JWTClaimsAudience represents the intended audience for the JWT token
type JWTClaimsAudience string

const (
	JWTClaimsAudienceWeb     JWTClaimsAudience = "web"
	JWTClaimsAudienceMobile  JWTClaimsAudience = "mobile"
	JWTClaimsAudienceAPI     JWTClaimsAudience = "api"
	JWTClaimsAudienceSystem  JWTClaimsAudience = "system"
	JWTClaimsAudienceWebhook JWTClaimsAudience = "webhook"
)

// UserInfo contains basic user information embedded in JWT claims
type UserInfo struct {
	ID          uuid.UUID `json:"id"`
	Email       string    `json:"email"`
	Username    string    `json:"username,omitempty"`
	DisplayName string    `json:"display_name,omitempty"`
	FirstName   string    `json:"first_name,omitempty"`
	LastName    string    `json:"last_name,omitempty"`
	AvatarURL   string    `json:"avatar_url,omitempty"`
	Timezone    string    `json:"timezone,omitempty"`
	Locale      string    `json:"locale,omitempty"`
}

// SessionInfo contains session-related information
type SessionInfo struct {
	SessionID    uuid.UUID `json:"session_id"`
	DeviceID     string    `json:"device_id,omitempty"`
	DeviceType   string    `json:"device_type,omitempty"`
	UserAgent    string    `json:"user_agent,omitempty"`
	IPAddress    string    `json:"ip_address,omitempty"`
	Location     string    `json:"location,omitempty"`
	LastActivity time.Time `json:"last_activity"`
	CreatedAt    time.Time `json:"created_at"`
}

// SecurityContext contains security-related information
type SecurityContext struct {
	MFAVerified      bool      `json:"mfa_verified"`
	MFAMethod        string    `json:"mfa_method,omitempty"`
	PasswordChanged  time.Time `json:"password_changed,omitempty"`
	SecurityLevel    int       `json:"security_level"`
	RiskScore        float64   `json:"risk_score,omitempty"`
	TrustedDevice    bool      `json:"trusted_device"`
	RequireReauth    bool      `json:"require_reauth"`
	AuthMethod       string    `json:"auth_method"`
	AuthProvider     string    `json:"auth_provider,omitempty"`
}

// OrganizationInfo contains organization-related information
type OrganizationInfo struct {
	ID          uuid.UUID `json:"id,omitempty"`
	Name        string    `json:"name,omitempty"`
	Slug        string    `json:"slug,omitempty"`
	Role        string    `json:"role,omitempty"`
	Permissions []string  `json:"permissions,omitempty"`
	Department  string    `json:"department,omitempty"`
	Team        string    `json:"team,omitempty"`
}

// JWTClaims represents the JWT claims with comprehensive user and security information
type JWTClaims struct {
	// Standard JWT claims
	jwt.RegisteredClaims

	// Token metadata
	TokenType    JWTClaimsType     `json:"token_type"`
	TokenVersion int               `json:"token_version"`
	Scopes       []JWTClaimsScope  `json:"scopes,omitempty"`
	Audiences    []JWTClaimsAudience `json:"audiences,omitempty"`

	// User information
	User UserInfo `json:"user"`

	// Session information
	Session SessionInfo `json:"session"`

	// Security context
	Security SecurityContext `json:"security"`

	// Organization information
	Organization *OrganizationInfo `json:"organization,omitempty"`

	// Permissions and roles
	Roles       []string `json:"roles,omitempty"`
	Permissions []string `json:"permissions,omitempty"`

	// Custom claims
	CustomClaims map[string]interface{} `json:"custom_claims,omitempty"`

	// Metadata
	Metadata map[string]string `json:"metadata,omitempty"`

	// Feature flags
	FeatureFlags map[string]bool `json:"feature_flags,omitempty"`

	// Rate limiting
	RateLimit *RateLimitInfo `json:"rate_limit,omitempty"`
}

// RateLimitInfo contains rate limiting information
type RateLimitInfo struct {
	RequestsPerMinute int `json:"requests_per_minute"`
	RequestsPerHour   int `json:"requests_per_hour"`
	RequestsPerDay    int `json:"requests_per_day"`
	BurstLimit        int `json:"burst_limit"`
}

// NewJWTClaims creates a new JWT claims instance
func NewJWTClaims(tokenType JWTClaimsType, userID uuid.UUID, sessionID uuid.UUID) *JWTClaims {
	now := time.Now()
	tokenID := uuid.New()

	return &JWTClaims{
		RegisteredClaims: jwt.RegisteredClaims{
			ID:        tokenID.String(),
			Subject:   userID.String(),
			IssuedAt:  jwt.NewNumericDate(now),
			NotBefore: jwt.NewNumericDate(now),
		},
		TokenType:    tokenType,
		TokenVersion: 1,
		User: UserInfo{
			ID: userID,
		},
		Session: SessionInfo{
			SessionID:    sessionID,
			LastActivity: now,
			CreatedAt:    now,
		},
		Security: SecurityContext{
			SecurityLevel: 1,
			AuthMethod:    "password",
		},
		CustomClaims: make(map[string]interface{}),
		Metadata:     make(map[string]string),
		FeatureFlags: make(map[string]bool),
	}
}

// NewAccessTokenClaims creates JWT claims for access token
func NewAccessTokenClaims(userID uuid.UUID, sessionID uuid.UUID, expiresIn time.Duration) *JWTClaims {
	claims := NewJWTClaims(JWTClaimsTypeAccess, userID, sessionID)
	claims.ExpiresAt = jwt.NewNumericDate(time.Now().Add(expiresIn))
	claims.Scopes = []JWTClaimsScope{JWTClaimsScopeRead, JWTClaimsScopeWrite}
	return claims
}

// NewRefreshTokenClaims creates JWT claims for refresh token
func NewRefreshTokenClaims(userID uuid.UUID, sessionID uuid.UUID, expiresIn time.Duration) *JWTClaims {
	claims := NewJWTClaims(JWTClaimsTypeRefresh, userID, sessionID)
	claims.ExpiresAt = jwt.NewNumericDate(time.Now().Add(expiresIn))
	return claims
}

// NewResetTokenClaims creates JWT claims for password reset token
func NewResetTokenClaims(userID uuid.UUID, expiresIn time.Duration) *JWTClaims {
	claims := NewJWTClaims(JWTClaimsTypeReset, userID, uuid.New())
	claims.ExpiresAt = jwt.NewNumericDate(time.Now().Add(expiresIn))
	return claims
}

// NewVerificationTokenClaims creates JWT claims for email verification token
func NewVerificationTokenClaims(userID uuid.UUID, email string, expiresIn time.Duration) *JWTClaims {
	claims := NewJWTClaims(JWTClaimsTypeVerify, userID, uuid.New())
	claims.ExpiresAt = jwt.NewNumericDate(time.Now().Add(expiresIn))
	claims.User.Email = email
	return claims
}

// Validation methods

// IsValid checks if the JWT claims are valid
func (c *JWTClaims) IsValid() error {
	now := time.Now()

	// Check expiration
	if c.ExpiresAt != nil && c.ExpiresAt.Before(now) {
		return fmt.Errorf("token has expired")
	}

	// Check not before
	if c.NotBefore != nil && c.NotBefore.After(now) {
		return fmt.Errorf("token is not yet valid")
	}

	// Check required fields
	if c.Subject == "" {
		return fmt.Errorf("subject is required")
	}

	if c.User.ID == uuid.Nil {
		return fmt.Errorf("user ID is required")
	}

	if c.Session.SessionID == uuid.Nil {
		return fmt.Errorf("session ID is required")
	}

	// Validate token type
	if !c.IsValidTokenType() {
		return fmt.Errorf("invalid token type: %s", c.TokenType)
	}

	return nil
}

// IsValidTokenType checks if the token type is valid
func (c *JWTClaims) IsValidTokenType() bool {
	validTypes := []JWTClaimsType{
		JWTClaimsTypeAccess,
		JWTClaimsTypeRefresh,
		JWTClaimsTypeReset,
		JWTClaimsTypeVerify,
		JWTClaimsTypeInvite,
	}

	for _, validType := range validTypes {
		if c.TokenType == validType {
			return true
		}
	}
	return false
}

// IsExpired checks if the token is expired
func (c *JWTClaims) IsExpired() bool {
	if c.ExpiresAt == nil {
		return false
	}
	return c.ExpiresAt.Before(time.Now())
}

// IsActive checks if the token is currently active
func (c *JWTClaims) IsActive() bool {
	now := time.Now()

	// Check if expired
	if c.ExpiresAt != nil && c.ExpiresAt.Before(now) {
		return false
	}

	// Check if not yet valid
	if c.NotBefore != nil && c.NotBefore.After(now) {
		return false
	}

	return true
}

// TimeToExpiry returns the time until the token expires
func (c *JWTClaims) TimeToExpiry() time.Duration {
	if c.ExpiresAt == nil {
		return 0
	}
	return time.Until(c.ExpiresAt.Time)
}

// Permission and role methods

// HasRole checks if the user has a specific role
func (c *JWTClaims) HasRole(role string) bool {
	for _, r := range c.Roles {
		if r == role {
			return true
		}
	}
	return false
}

// HasAnyRole checks if the user has any of the specified roles
func (c *JWTClaims) HasAnyRole(roles ...string) bool {
	for _, role := range roles {
		if c.HasRole(role) {
			return true
		}
	}
	return false
}

// HasAllRoles checks if the user has all of the specified roles
func (c *JWTClaims) HasAllRoles(roles ...string) bool {
	for _, role := range roles {
		if !c.HasRole(role) {
			return false
		}
	}
	return true
}

// HasPermission checks if the user has a specific permission
func (c *JWTClaims) HasPermission(permission string) bool {
	for _, p := range c.Permissions {
		if p == permission {
			return true
		}
	}
	return false
}

// HasAnyPermission checks if the user has any of the specified permissions
func (c *JWTClaims) HasAnyPermission(permissions ...string) bool {
	for _, permission := range permissions {
		if c.HasPermission(permission) {
			return true
		}
	}
	return false
}

// HasAllPermissions checks if the user has all of the specified permissions
func (c *JWTClaims) HasAllPermissions(permissions ...string) bool {
	for _, permission := range permissions {
		if !c.HasPermission(permission) {
			return false
		}
	}
	return true
}

// HasScope checks if the token has a specific scope
func (c *JWTClaims) HasScope(scope JWTClaimsScope) bool {
	for _, s := range c.Scopes {
		if s == scope {
			return true
		}
	}
	return false
}

// HasAnyScope checks if the token has any of the specified scopes
func (c *JWTClaims) HasAnyScope(scopes ...JWTClaimsScope) bool {
	for _, scope := range scopes {
		if c.HasScope(scope) {
			return true
		}
	}
	return false
}

// Security methods

// IsMFAVerified checks if MFA is verified
func (c *JWTClaims) IsMFAVerified() bool {
	return c.Security.MFAVerified
}

// IsTrustedDevice checks if the device is trusted
func (c *JWTClaims) IsTrustedDevice() bool {
	return c.Security.TrustedDevice
}

// RequiresReauth checks if reauthentication is required
func (c *JWTClaims) RequiresReauth() bool {
	return c.Security.RequireReauth
}

// IsHighRisk checks if the session is high risk
func (c *JWTClaims) IsHighRisk() bool {
	return c.Security.RiskScore > 0.7
}

// GetSecurityLevel returns the security level
func (c *JWTClaims) GetSecurityLevel() int {
	return c.Security.SecurityLevel
}

// Session methods

// GetSessionID returns the session ID
func (c *JWTClaims) GetSessionID() uuid.UUID {
	return c.Session.SessionID
}

// GetUserID returns the user ID
func (c *JWTClaims) GetUserID() uuid.UUID {
	return c.User.ID
}

// GetUserEmail returns the user email
func (c *JWTClaims) GetUserEmail() string {
	return c.User.Email
}

// GetUsername returns the username
func (c *JWTClaims) GetUsername() string {
	return c.User.Username
}

// GetDisplayName returns the display name
func (c *JWTClaims) GetDisplayName() string {
	if c.User.DisplayName != "" {
		return c.User.DisplayName
	}
	if c.User.FirstName != "" || c.User.LastName != "" {
		return fmt.Sprintf("%s %s", c.User.FirstName, c.User.LastName)
	}
	if c.User.Username != "" {
		return c.User.Username
	}
	return c.User.Email
}

// Organization methods

// HasOrganization checks if the user belongs to an organization
func (c *JWTClaims) HasOrganization() bool {
	return c.Organization != nil && c.Organization.ID != uuid.Nil
}

// GetOrganizationID returns the organization ID
func (c *JWTClaims) GetOrganizationID() uuid.UUID {
	if c.Organization != nil {
		return c.Organization.ID
	}
	return uuid.Nil
}

// GetOrganizationRole returns the user's role in the organization
func (c *JWTClaims) GetOrganizationRole() string {
	if c.Organization != nil {
		return c.Organization.Role
	}
	return ""
}

// Custom claims methods

// SetCustomClaim sets a custom claim
func (c *JWTClaims) SetCustomClaim(key string, value interface{}) {
	if c.CustomClaims == nil {
		c.CustomClaims = make(map[string]interface{})
	}
	c.CustomClaims[key] = value
}

// GetCustomClaim gets a custom claim
func (c *JWTClaims) GetCustomClaim(key string) (interface{}, bool) {
	if c.CustomClaims == nil {
		return nil, false
	}
	value, exists := c.CustomClaims[key]
	return value, exists
}

// RemoveCustomClaim removes a custom claim
func (c *JWTClaims) RemoveCustomClaim(key string) {
	if c.CustomClaims != nil {
		delete(c.CustomClaims, key)
	}
}

// Metadata methods

// SetMetadata sets metadata
func (c *JWTClaims) SetMetadata(key, value string) {
	if c.Metadata == nil {
		c.Metadata = make(map[string]string)
	}
	c.Metadata[key] = value
}

// GetMetadata gets metadata
func (c *JWTClaims) GetMetadata(key string) (string, bool) {
	if c.Metadata == nil {
		return "", false
	}
	value, exists := c.Metadata[key]
	return value, exists
}

// RemoveMetadata removes metadata
func (c *JWTClaims) RemoveMetadata(key string) {
	if c.Metadata != nil {
		delete(c.Metadata, key)
	}
}

// Feature flag methods

// SetFeatureFlag sets a feature flag
func (c *JWTClaims) SetFeatureFlag(key string, enabled bool) {
	if c.FeatureFlags == nil {
		c.FeatureFlags = make(map[string]bool)
	}
	c.FeatureFlags[key] = enabled
}

// IsFeatureEnabled checks if a feature flag is enabled
func (c *JWTClaims) IsFeatureEnabled(key string) bool {
	if c.FeatureFlags == nil {
		return false
	}
	return c.FeatureFlags[key]
}

// RemoveFeatureFlag removes a feature flag
func (c *JWTClaims) RemoveFeatureFlag(key string) {
	if c.FeatureFlags != nil {
		delete(c.FeatureFlags, key)
	}
}

// Update methods

// UpdateLastActivity updates the last activity timestamp
func (c *JWTClaims) UpdateLastActivity() {
	c.Session.LastActivity = time.Now()
}

// UpdateSecurityContext updates the security context
func (c *JWTClaims) UpdateSecurityContext(mfaVerified bool, riskScore float64) {
	c.Security.MFAVerified = mfaVerified
	c.Security.RiskScore = riskScore
	c.UpdateLastActivity()
}

// AddRole adds a role to the user
func (c *JWTClaims) AddRole(role string) {
	if !c.HasRole(role) {
		c.Roles = append(c.Roles, role)
	}
}

// RemoveRole removes a role from the user
func (c *JWTClaims) RemoveRole(role string) {
	for i, r := range c.Roles {
		if r == role {
			c.Roles = append(c.Roles[:i], c.Roles[i+1:]...)
			break
		}
	}
}

// AddPermission adds a permission to the user
func (c *JWTClaims) AddPermission(permission string) {
	if !c.HasPermission(permission) {
		c.Permissions = append(c.Permissions, permission)
	}
}

// RemovePermission removes a permission from the user
func (c *JWTClaims) RemovePermission(permission string) {
	for i, p := range c.Permissions {
		if p == permission {
			c.Permissions = append(c.Permissions[:i], c.Permissions[i+1:]...)
			break
		}
	}
}

// AddScope adds a scope to the token
func (c *JWTClaims) AddScope(scope JWTClaimsScope) {
	if !c.HasScope(scope) {
		c.Scopes = append(c.Scopes, scope)
	}
}

// RemoveScope removes a scope from the token
func (c *JWTClaims) RemoveScope(scope JWTClaimsScope) {
	for i, s := range c.Scopes {
		if s == scope {
			c.Scopes = append(c.Scopes[:i], c.Scopes[i+1:]...)
			break
		}
	}
}

// Utility methods

// Clone creates a deep copy of the JWT claims
func (c *JWTClaims) Clone() *JWTClaims {
	clone := &JWTClaims{
		RegisteredClaims: c.RegisteredClaims,
		TokenType:        c.TokenType,
		TokenVersion:     c.TokenVersion,
		User:             c.User,
		Session:          c.Session,
		Security:         c.Security,
	}

	// Deep copy organization
	if c.Organization != nil {
		orgCopy := *c.Organization
		if c.Organization.Permissions != nil {
			orgCopy.Permissions = make([]string, len(c.Organization.Permissions))
			copy(orgCopy.Permissions, c.Organization.Permissions)
		}
		clone.Organization = &orgCopy
	}

	// Deep copy slices
	if c.Scopes != nil {
		clone.Scopes = make([]JWTClaimsScope, len(c.Scopes))
		copy(clone.Scopes, c.Scopes)
	}

	if c.Audiences != nil {
		clone.Audiences = make([]JWTClaimsAudience, len(c.Audiences))
		copy(clone.Audiences, c.Audiences)
	}

	if c.Roles != nil {
		clone.Roles = make([]string, len(c.Roles))
		copy(clone.Roles, c.Roles)
	}

	if c.Permissions != nil {
		clone.Permissions = make([]string, len(c.Permissions))
		copy(clone.Permissions, c.Permissions)
	}

	// Deep copy maps
	if c.CustomClaims != nil {
		clone.CustomClaims = make(map[string]interface{})
		for k, v := range c.CustomClaims {
			clone.CustomClaims[k] = v
		}
	}

	if c.Metadata != nil {
		clone.Metadata = make(map[string]string)
		for k, v := range c.Metadata {
			clone.Metadata[k] = v
		}
	}

	if c.FeatureFlags != nil {
		clone.FeatureFlags = make(map[string]bool)
		for k, v := range c.FeatureFlags {
			clone.FeatureFlags[k] = v
		}
	}

	// Deep copy rate limit
	if c.RateLimit != nil {
		rateLimitCopy := *c.RateLimit
		clone.RateLimit = &rateLimitCopy
	}

	return clone
}

// ToMap converts the JWT claims to a map
func (c *JWTClaims) ToMap() map[string]interface{} {
	result := make(map[string]interface{})

	// Standard claims
	if c.ID != "" {
		result["jti"] = c.ID
	}
	if c.Subject != "" {
		result["sub"] = c.Subject
	}
	if c.Issuer != "" {
		result["iss"] = c.Issuer
	}
	if len(c.Audience) > 0 {
		result["aud"] = c.Audience
	}
	if c.ExpiresAt != nil {
		result["exp"] = c.ExpiresAt.Unix()
	}
	if c.NotBefore != nil {
		result["nbf"] = c.NotBefore.Unix()
	}
	if c.IssuedAt != nil {
		result["iat"] = c.IssuedAt.Unix()
	}

	// Custom claims
	result["token_type"] = c.TokenType
	result["token_version"] = c.TokenVersion
	result["user"] = c.User
	result["session"] = c.Session
	result["security"] = c.Security

	if c.Organization != nil {
		result["organization"] = c.Organization
	}
	if len(c.Scopes) > 0 {
		result["scopes"] = c.Scopes
	}
	if len(c.Audiences) > 0 {
		result["audiences"] = c.Audiences
	}
	if len(c.Roles) > 0 {
		result["roles"] = c.Roles
	}
	if len(c.Permissions) > 0 {
		result["permissions"] = c.Permissions
	}
	if len(c.CustomClaims) > 0 {
		result["custom_claims"] = c.CustomClaims
	}
	if len(c.Metadata) > 0 {
		result["metadata"] = c.Metadata
	}
	if len(c.FeatureFlags) > 0 {
		result["feature_flags"] = c.FeatureFlags
	}
	if c.RateLimit != nil {
		result["rate_limit"] = c.RateLimit
	}

	return result
}

// ToJSON converts the JWT claims to JSON
func (c *JWTClaims) ToJSON() ([]byte, error) {
	return json.Marshal(c)
}

// FromJSON creates JWT claims from JSON
func FromJSON(data []byte) (*JWTClaims, error) {
	var claims JWTClaims
	err := json.Unmarshal(data, &claims)
	if err != nil {
		return nil, fmt.Errorf("failed to unmarshal JWT claims: %w", err)
	}
	return &claims, nil
}

// String returns a string representation of the JWT claims
func (c *JWTClaims) String() string {
	return fmt.Sprintf("JWTClaims{Type: %s, User: %s, Session: %s, Expires: %v}",
		c.TokenType,
		c.User.Email,
		c.Session.SessionID.String(),
		c.ExpiresAt,
	)
}

// Validate performs comprehensive validation of the JWT claims
func (c *JWTClaims) Validate() error {
	// Basic validation
	if err := c.IsValid(); err != nil {
		return err
	}

	// Validate user information
	if c.User.Email == "" {
		return fmt.Errorf("user email is required")
	}

	// Validate token version
	if c.TokenVersion < 1 {
		return fmt.Errorf("invalid token version: %d", c.TokenVersion)
	}

	// Validate security level
	if c.Security.SecurityLevel < 1 || c.Security.SecurityLevel > 10 {
		return fmt.Errorf("invalid security level: %d", c.Security.SecurityLevel)
	}

	// Validate risk score
	if c.Security.RiskScore < 0 || c.Security.RiskScore > 1 {
		return fmt.Errorf("invalid risk score: %f", c.Security.RiskScore)
	}

	return nil
}

// JWTClaimsInterface defines the contract for JWT claims
type JWTClaimsInterface interface {
	// Validation
	IsValid() error
	IsValidTokenType() bool
	IsExpired() bool
	IsActive() bool
	TimeToExpiry() time.Duration
	Validate() error

	// User information
	GetUserID() uuid.UUID
	GetUserEmail() string
	GetUsername() string
	GetDisplayName() string
	GetSessionID() uuid.UUID

	// Permissions and roles
	HasRole(role string) bool
	HasAnyRole(roles ...string) bool
	HasAllRoles(roles ...string) bool
	HasPermission(permission string) bool
	HasAnyPermission(permissions ...string) bool
	HasAllPermissions(permissions ...string) bool
	HasScope(scope JWTClaimsScope) bool
	HasAnyScope(scopes ...JWTClaimsScope) bool

	// Security
	IsMFAVerified() bool
	IsTrustedDevice() bool
	RequiresReauth() bool
	IsHighRisk() bool
	GetSecurityLevel() int

	// Organization
	HasOrganization() bool
	GetOrganizationID() uuid.UUID
	GetOrganizationRole() string

	// Custom claims and metadata
	SetCustomClaim(key string, value interface{})
	GetCustomClaim(key string) (interface{}, bool)
	RemoveCustomClaim(key string)
	SetMetadata(key, value string)
	GetMetadata(key string) (string, bool)
	RemoveMetadata(key string)
	SetFeatureFlag(key string, enabled bool)
	IsFeatureEnabled(key string) bool
	RemoveFeatureFlag(key string)

	// Updates
	UpdateLastActivity()
	UpdateSecurityContext(mfaVerified bool, riskScore float64)
	AddRole(role string)
	RemoveRole(role string)
	AddPermission(permission string)
	RemovePermission(permission string)
	AddScope(scope JWTClaimsScope)
	RemoveScope(scope JWTClaimsScope)

	// Utility
	Clone() *JWTClaims
	ToMap() map[string]interface{}
	ToJSON() ([]byte, error)
	String() string
}

// Ensure JWTClaims implements JWTClaimsInterface
var _ JWTClaimsInterface = (*JWTClaims)(nil)