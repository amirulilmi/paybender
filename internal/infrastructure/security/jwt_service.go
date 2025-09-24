package security

import (
	"context"
	"crypto/rsa"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"

	"github.com/golang-devlab-boilerplate/internal/domain/errors"
	"github.com/golang-devlab-boilerplate/internal/domain/valueobject"
	"github.com/golang-devlab-boilerplate/internal/infrastructure/config"
	"github.com/golang-devlab-boilerplate/pkg/logger"
)

// JWTServiceInterface defines the contract for JWT operations
type JWTServiceInterface interface {
	// Token generation
	GenerateAccessToken(ctx context.Context, claims *valueobject.JWTClaims) (string, error)
	GenerateRefreshToken(ctx context.Context, claims *valueobject.JWTClaims) (string, error)
	GenerateResetToken(ctx context.Context, userID uuid.UUID, email string) (string, error)
	GenerateVerificationToken(ctx context.Context, userID uuid.UUID, email string) (string, error)
	GenerateInviteToken(ctx context.Context, userID uuid.UUID, organizationID uuid.UUID) (string, error)

	// Token validation
	ValidateToken(ctx context.Context, tokenString string) (*valueobject.JWTClaims, error)
	ValidateAccessToken(ctx context.Context, tokenString string) (*valueobject.JWTClaims, error)
	ValidateRefreshToken(ctx context.Context, tokenString string) (*valueobject.JWTClaims, error)
	ValidateResetToken(ctx context.Context, tokenString string) (*valueobject.JWTClaims, error)
	ValidateVerificationToken(ctx context.Context, tokenString string) (*valueobject.JWTClaims, error)

	// Token parsing
	ParseToken(ctx context.Context, tokenString string) (*valueobject.JWTClaims, error)
	ParseTokenWithoutValidation(ctx context.Context, tokenString string) (*valueobject.JWTClaims, error)

	// Token refresh
	RefreshAccessToken(ctx context.Context, refreshToken string) (string, string, error)

	// Token blacklisting
	BlacklistToken(ctx context.Context, tokenString string) error
	IsTokenBlacklisted(ctx context.Context, jti string) (bool, error)

	// Token extraction
	ExtractTokenFromHeader(authHeader string) (string, error)
	ExtractTokenFromRequest(ctx context.Context) (string, error)

	// Token information
	GetTokenClaims(ctx context.Context, tokenString string) (map[string]interface{}, error)
	GetTokenExpiry(ctx context.Context, tokenString string) (time.Time, error)
	GetTokenType(ctx context.Context, tokenString string) (valueobject.JWTClaimsType, error)

	// Utility methods
	IsTokenExpired(ctx context.Context, tokenString string) (bool, error)
	GetRemainingTime(ctx context.Context, tokenString string) (time.Duration, error)

	// Service management
	Close() error
}

// JWTService provides JWT token operations
type JWTService struct {
	config           *config.JWTConfig
	logger           logger.Logger
	blacklistService BlacklistServiceInterface
	mu               sync.RWMutex
	closed           bool
	signingMethod    jwt.SigningMethod
	privateKey       *rsa.PrivateKey
	publicKey        *rsa.PublicKey
}

// BlacklistServiceInterface defines the contract for token blacklisting
type BlacklistServiceInterface interface {
	Add(ctx context.Context, jti string, expiry time.Time) error
	Exists(ctx context.Context, jti string) (bool, error)
	Remove(ctx context.Context, jti string) error
	Cleanup(ctx context.Context) error
}

// NewJWTService creates a new JWT service
func NewJWTService(config *config.JWTConfig, logger logger.Logger, blacklistService BlacklistServiceInterface) (*JWTService, error) {
	if config == nil {
		return nil, errors.NewValidationError("INVALID_CONFIG", "JWT config cannot be nil")
	}

	if logger == nil {
		return nil, errors.NewValidationError("INVALID_LOGGER", "logger cannot be nil")
	}

	// Initialize signing method
	signingMethod := jwt.GetSigningMethod(config.SigningMethod)
	if signingMethod == nil {
		return nil, errors.NewValidationError("INVALID_SIGNING_METHOD", fmt.Sprintf("unsupported signing method: %s", config.SigningMethod))
	}

	service := &JWTService{
		config:           config,
		logger:           logger,
		blacklistService: blacklistService,
		signingMethod:    signingMethod,
	}

	// Load RSA keys if using RSA signing method
	if strings.HasPrefix(config.SigningMethod, "RS") {
		if config.PrivateKey != nil {
			service.privateKey = config.PrivateKey
		}
		if config.PublicKey != nil {
			service.publicKey = config.PublicKey
		}
	}

	return service, nil
}

// GenerateAccessToken generates a new access token
func (s *JWTService) GenerateAccessToken(ctx context.Context, claims *valueobject.JWTClaims) (string, error) {
	s.mu.RLock()
	if s.closed {
		s.mu.RUnlock()
		return "", errors.NewInfrastructureError("JWT_SERVICE_CLOSED", "JWT service is closed")
	}
	s.mu.RUnlock()

	if claims == nil {
		return "", errors.NewValidationError("INVALID_CLAIMS", "claims cannot be nil")
	}

	// Set token type and expiry
	claims.TokenType = valueobject.JWTClaimsTypeAccess
	claims.ExpiresAt = jwt.NewNumericDate(time.Now().Add(s.config.AccessTokenTTL))
	claims.IssuedAt = jwt.NewNumericDate(time.Now())
	claims.Issuer = s.config.Issuer
	claims.Audience = jwt.ClaimStrings(s.config.Audience)

	if s.config.EnableJTI {
		claims.ID = uuid.New().String()
	}

	if s.config.EnableNBF {
		claims.NotBefore = jwt.NewNumericDate(time.Now())
	}

	return s.generateToken(claims)
}

// GenerateRefreshToken generates a new refresh token
func (s *JWTService) GenerateRefreshToken(ctx context.Context, claims *valueobject.JWTClaims) (string, error) {
	s.mu.RLock()
	if s.closed {
		s.mu.RUnlock()
		return "", errors.NewInfrastructureError("JWT_SERVICE_CLOSED", "JWT service is closed")
	}
	s.mu.RUnlock()

	if claims == nil {
		return "", errors.NewValidationError("INVALID_CLAIMS", "claims cannot be nil")
	}

	// Set token type and expiry
	claims.TokenType = valueobject.JWTClaimsTypeRefresh
	claims.ExpiresAt = jwt.NewNumericDate(time.Now().Add(s.config.RefreshTokenTTL))
	claims.IssuedAt = jwt.NewNumericDate(time.Now())
	claims.Issuer = s.config.Issuer
	claims.Audience = jwt.ClaimStrings(s.config.Audience)

	if s.config.EnableJTI {
		claims.ID = uuid.New().String()
	}

	if s.config.EnableNBF {
		claims.NotBefore = jwt.NewNumericDate(time.Now())
	}

	return s.generateToken(claims)
}

// GenerateResetToken generates a password reset token
func (s *JWTService) GenerateResetToken(ctx context.Context, userID uuid.UUID, email string) (string, error) {
	s.mu.RLock()
	if s.closed {
		s.mu.RUnlock()
		return "", errors.NewInfrastructureError("JWT_SERVICE_CLOSED", "JWT service is closed")
	}
	s.mu.RUnlock()

	// Use a default TTL of 1 hour for reset tokens
	resetTTL := time.Hour
	claims := valueobject.NewResetTokenClaims(userID, resetTTL)
	claims.User.Email = email
	claims.Issuer = s.config.Issuer
	claims.Audience = jwt.ClaimStrings(s.config.Audience)

	if s.config.EnableJTI {
		claims.ID = uuid.New().String()
	}

	return s.generateToken(claims)
}

// GenerateVerificationToken generates an email verification token
func (s *JWTService) GenerateVerificationToken(ctx context.Context, userID uuid.UUID, email string) (string, error) {
	s.mu.RLock()
	if s.closed {
		s.mu.RUnlock()
		return "", errors.NewInfrastructureError("JWT_SERVICE_CLOSED", "JWT service is closed")
	}
	s.mu.RUnlock()

	// Use a default TTL of 24 hours for verification tokens
	verificationTTL := 24 * time.Hour
	claims := valueobject.NewVerificationTokenClaims(userID, email, verificationTTL)
	claims.Issuer = s.config.Issuer
	claims.Audience = jwt.ClaimStrings(s.config.Audience)

	if s.config.EnableJTI {
		claims.ID = uuid.New().String()
	}

	return s.generateToken(claims)
}

// GenerateInviteToken generates an organization invite token
func (s *JWTService) GenerateInviteToken(ctx context.Context, userID uuid.UUID, organizationID uuid.UUID) (string, error) {
	s.mu.RLock()
	if s.closed {
		s.mu.RUnlock()
		return "", errors.NewInfrastructureError("JWT_SERVICE_CLOSED", "JWT service is closed")
	}
	s.mu.RUnlock()

	claims := valueobject.NewJWTClaims(valueobject.JWTClaimsTypeInvite, userID, uuid.New())
	// Use a default TTL of 7 days for invite tokens
	inviteTTL := 7 * 24 * time.Hour
	claims.ExpiresAt = jwt.NewNumericDate(time.Now().Add(inviteTTL))
	claims.IssuedAt = jwt.NewNumericDate(time.Now())
	claims.Issuer = s.config.Issuer
	claims.Audience = jwt.ClaimStrings(s.config.Audience)

	if claims.Organization == nil {
		claims.Organization = &valueobject.OrganizationInfo{}
	}
	claims.Organization.ID = organizationID

	if s.config.EnableJTI {
		claims.ID = uuid.New().String()
	}

	return s.generateToken(claims)
}

// ValidateToken validates any JWT token
func (s *JWTService) ValidateToken(ctx context.Context, tokenString string) (*valueobject.JWTClaims, error) {
	s.mu.RLock()
	if s.closed {
		s.mu.RUnlock()
		return nil, errors.NewInfrastructureError("JWT_SERVICE_CLOSED", "JWT service is closed")
	}
	s.mu.RUnlock()

	return s.parseAndValidateToken(tokenString, true)
}

// ValidateAccessToken validates an access token
func (s *JWTService) ValidateAccessToken(ctx context.Context, tokenString string) (*valueobject.JWTClaims, error) {
	claims, err := s.ValidateToken(ctx, tokenString)
	if err != nil {
		return nil, err
	}

	if claims.TokenType != valueobject.JWTClaimsTypeAccess {
		return nil, errors.NewValidationError("INVALID_TOKEN_TYPE", fmt.Sprintf("expected access token, got %s", claims.TokenType))
	}

	return claims, nil
}

// ValidateRefreshToken validates a refresh token
func (s *JWTService) ValidateRefreshToken(ctx context.Context, tokenString string) (*valueobject.JWTClaims, error) {
	claims, err := s.ValidateToken(ctx, tokenString)
	if err != nil {
		return nil, err
	}

	if claims.TokenType != valueobject.JWTClaimsTypeRefresh {
		return nil, errors.NewValidationError("INVALID_TOKEN_TYPE", fmt.Sprintf("expected refresh token, got %s", claims.TokenType))
	}

	return claims, nil
}

// ValidateResetToken validates a password reset token
func (s *JWTService) ValidateResetToken(ctx context.Context, tokenString string) (*valueobject.JWTClaims, error) {
	claims, err := s.ValidateToken(ctx, tokenString)
	if err != nil {
		return nil, err
	}

	if claims.TokenType != valueobject.JWTClaimsTypeReset {
		return nil, errors.NewValidationError("INVALID_TOKEN_TYPE", fmt.Sprintf("expected reset token, got %s", claims.TokenType))
	}

	return claims, nil
}

// ValidateVerificationToken validates an email verification token
func (s *JWTService) ValidateVerificationToken(ctx context.Context, tokenString string) (*valueobject.JWTClaims, error) {
	claims, err := s.ValidateToken(ctx, tokenString)
	if err != nil {
		return nil, err
	}

	if claims.TokenType != valueobject.JWTClaimsTypeVerify {
		return nil, errors.NewValidationError("INVALID_TOKEN_TYPE", fmt.Sprintf("expected verification token, got %s", claims.TokenType))
	}

	return claims, nil
}

// ParseToken parses a JWT token without full validation
func (s *JWTService) ParseToken(ctx context.Context, tokenString string) (*valueobject.JWTClaims, error) {
	s.mu.RLock()
	if s.closed {
		s.mu.RUnlock()
		return nil, errors.NewInfrastructureError("JWT_SERVICE_CLOSED", "JWT service is closed")
	}
	s.mu.RUnlock()

	return s.parseAndValidateToken(tokenString, true)
}

// ParseTokenWithoutValidation parses a JWT token without any validation
func (s *JWTService) ParseTokenWithoutValidation(ctx context.Context, tokenString string) (*valueobject.JWTClaims, error) {
	s.mu.RLock()
	if s.closed {
		s.mu.RUnlock()
		return nil, errors.NewInfrastructureError("JWT_SERVICE_CLOSED", "JWT service is closed")
	}
	s.mu.RUnlock()

	return s.parseAndValidateToken(tokenString, false)
}

// RefreshAccessToken generates a new access token from a refresh token
func (s *JWTService) RefreshAccessToken(ctx context.Context, refreshToken string) (string, string, error) {
	// Validate refresh token
	claims, err := s.ValidateRefreshToken(ctx, refreshToken)
	if err != nil {
		return "", "", err
	}

	// Check if token is blacklisted
	if s.blacklistService != nil && claims.ID != "" {
		blacklisted, err := s.blacklistService.Exists(ctx, claims.ID)
		if err != nil {
			s.logger.Error("Failed to check token blacklist", logger.Fields{"error": err})
		}
		if blacklisted {
			return "", "", errors.NewValidationError("TOKEN_BLACKLISTED", "refresh token has been revoked")
		}
	}

	// Generate new access token
	newAccessClaims := claims.Clone()
	newAccessToken, err := s.GenerateAccessToken(ctx, newAccessClaims)
	if err != nil {
		return "", "", err
	}

	// Generate new refresh token
	newRefreshClaims := claims.Clone()
	newRefreshToken, err := s.GenerateRefreshToken(ctx, newRefreshClaims)
	if err != nil {
		return "", "", err
	}

	// Blacklist old refresh token
	if s.blacklistService != nil && claims.ID != "" {
		err = s.blacklistService.Add(ctx, claims.ID, claims.ExpiresAt.Time)
		if err != nil {
			s.logger.Error("Failed to blacklist old refresh token", logger.Fields{"error": err})
		}
	}

	return newAccessToken, newRefreshToken, nil
}

// BlacklistToken adds a token to the blacklist
func (s *JWTService) BlacklistToken(ctx context.Context, tokenString string) error {
	if s.blacklistService == nil {
		return errors.NewInfrastructureError("BLACKLIST_SERVICE_UNAVAILABLE", "blacklist service is not available")
	}

	claims, err := s.ParseTokenWithoutValidation(ctx, tokenString)
	if err != nil {
		return err
	}

	if claims.ID == "" {
		return errors.NewValidationError("MISSING_JTI", "token does not have a JTI claim")
	}

	return s.blacklistService.Add(ctx, claims.ID, claims.ExpiresAt.Time)
}

// IsTokenBlacklisted checks if a token is blacklisted
func (s *JWTService) IsTokenBlacklisted(ctx context.Context, jti string) (bool, error) {
	if s.blacklistService == nil {
		return false, nil
	}

	return s.blacklistService.Exists(ctx, jti)
}

// ExtractTokenFromHeader extracts JWT token from Authorization header
func (s *JWTService) ExtractTokenFromHeader(authHeader string) (string, error) {
	if authHeader == "" {
		return "", errors.NewValidationError("MISSING_AUTH_HEADER", "authorization header is missing")
	}

	parts := strings.SplitN(authHeader, " ", 2)
	if len(parts) != 2 {
		return "", errors.NewValidationError("INVALID_AUTH_HEADER", "invalid authorization header format")
	}

	scheme := strings.ToLower(parts[0])
	token := parts[1]

	if scheme != "bearer" {
		return "", errors.NewValidationError("INVALID_AUTH_SCHEME", "authorization scheme must be Bearer")
	}

	if token == "" {
		return "", errors.NewValidationError("MISSING_TOKEN", "token is missing")
	}

	return token, nil
}

// ExtractTokenFromRequest extracts JWT token from request context
func (s *JWTService) ExtractTokenFromRequest(ctx context.Context) (string, error) {
	// This would typically extract from HTTP request headers
	// For now, return an error as this requires HTTP context
	return "", errors.NewInfrastructureError("NOT_IMPLEMENTED", "ExtractTokenFromRequest requires HTTP context")
}

// GetTokenClaims returns all claims from a token
func (s *JWTService) GetTokenClaims(ctx context.Context, tokenString string) (map[string]interface{}, error) {
	claims, err := s.ParseTokenWithoutValidation(ctx, tokenString)
	if err != nil {
		return nil, err
	}

	return claims.ToMap(), nil
}

// GetTokenExpiry returns the expiry time of a token
func (s *JWTService) GetTokenExpiry(ctx context.Context, tokenString string) (time.Time, error) {
	claims, err := s.ParseTokenWithoutValidation(ctx, tokenString)
	if err != nil {
		return time.Time{}, err
	}

	if claims.ExpiresAt == nil {
		return time.Time{}, errors.NewValidationError("MISSING_EXPIRY", "token does not have expiry claim")
	}

	return claims.ExpiresAt.Time, nil
}

// GetTokenType returns the type of a token
func (s *JWTService) GetTokenType(ctx context.Context, tokenString string) (valueobject.JWTClaimsType, error) {
	claims, err := s.ParseTokenWithoutValidation(ctx, tokenString)
	if err != nil {
		return "", err
	}

	return claims.TokenType, nil
}

// IsTokenExpired checks if a token is expired
func (s *JWTService) IsTokenExpired(ctx context.Context, tokenString string) (bool, error) {
	claims, err := s.ParseTokenWithoutValidation(ctx, tokenString)
	if err != nil {
		return true, err
	}

	return claims.IsExpired(), nil
}

// GetRemainingTime returns the remaining time until token expiry
func (s *JWTService) GetRemainingTime(ctx context.Context, tokenString string) (time.Duration, error) {
	claims, err := s.ParseTokenWithoutValidation(ctx, tokenString)
	if err != nil {
		return 0, err
	}

	return claims.TimeToExpiry(), nil
}

// Close closes the JWT service and releases resources
func (s *JWTService) Close() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.closed {
		return nil
	}

	s.closed = true
	return nil
}

// generateToken generates a JWT token from claims
func (s *JWTService) generateToken(claims *valueobject.JWTClaims) (string, error) {
	token := jwt.NewWithClaims(s.signingMethod, claims)

	// Key ID would be set here if available in config
	// Currently not implemented in JWTConfig

	// Sign token based on signing method
	var signingKey interface{}
	if strings.HasPrefix(s.config.SigningMethod, "HS") {
		// HMAC signing
		signingKey = s.config.SecretKey
	} else if strings.HasPrefix(s.config.SigningMethod, "RS") {
		// RSA signing
		if s.privateKey == nil {
			return "", errors.NewInfrastructureError("MISSING_PRIVATE_KEY", "RSA private key is required for signing")
		}
		signingKey = s.privateKey
	} else {
		return "", errors.NewValidationError("UNSUPPORTED_SIGNING_METHOD", fmt.Sprintf("signing method %s is not supported", s.config.SigningMethod))
	}

	tokenString, err := token.SignedString(signingKey)
	if err != nil {
		return "", errors.NewInfrastructureError("TOKEN_SIGNING_FAILED", fmt.Sprintf("failed to sign token: %v", err))
	}

	return tokenString, nil
}

// parseAndValidateToken parses and optionally validates a JWT token
func (s *JWTService) parseAndValidateToken(tokenString string, validate bool) (*valueobject.JWTClaims, error) {
	if tokenString == "" {
		return nil, errors.NewValidationError("EMPTY_TOKEN", "token string is empty")
	}

	// Parse token
	var claims valueobject.JWTClaims
	token, err := jwt.ParseWithClaims(tokenString, &claims, func(token *jwt.Token) (interface{}, error) {
		// Verify signing method
		if token.Method.Alg() != s.config.SigningMethod {
			return nil, errors.NewValidationError("INVALID_SIGNING_METHOD", fmt.Sprintf("unexpected signing method: %v", token.Header["alg"]))
		}

		// Return verification key based on signing method
		if strings.HasPrefix(s.config.SigningMethod, "HS") {
			return s.config.SecretKey, nil
		} else if strings.HasPrefix(s.config.SigningMethod, "RS") {
			if s.publicKey == nil {
				return nil, errors.NewInfrastructureError("MISSING_PUBLIC_KEY", "RSA public key is required for verification")
			}
			return s.publicKey, nil
		}

		return nil, errors.NewValidationError("UNSUPPORTED_SIGNING_METHOD", fmt.Sprintf("signing method %s is not supported", s.config.SigningMethod))
	})

	if err != nil {
		return nil, errors.NewValidationError("TOKEN_PARSE_FAILED", fmt.Sprintf("failed to parse token: %v", err))
	}

	if validate && !token.Valid {
		return nil, errors.NewValidationError("INVALID_TOKEN", "token is invalid")
	}

	// Additional validation
	if validate {
		// Check if token is blacklisted
		if s.blacklistService != nil && claims.ID != "" {
			blacklisted, err := s.blacklistService.Exists(context.Background(), claims.ID)
			if err != nil {
				s.logger.Error("Failed to check token blacklist", logger.Fields{"error": err})
			} else if blacklisted {
				return nil, errors.NewValidationError("TOKEN_BLACKLISTED", "token has been revoked")
			}
		}

		// Validate issuer
		if s.config.Validation.ValidateIssuer && claims.Issuer != s.config.Issuer {
			return nil, errors.NewValidationError("INVALID_ISSUER", fmt.Sprintf("invalid issuer: %s", claims.Issuer))
		}

		// Validate audience
		if s.config.Validation.ValidateAudience {
			validAudience := false
			for _, aud := range claims.Audience {
				for _, configAud := range s.config.Audience {
					if aud == configAud {
						validAudience = true
						break
					}
				}
				if validAudience {
					break
				}
			}
			if !validAudience {
				return nil, errors.NewValidationError("INVALID_AUDIENCE", "token audience is not valid")
			}
		}

		// Validate expiry with clock skew
		if s.config.Validation.ValidateExpiry && claims.ExpiresAt != nil {
			now := time.Now()
			expiry := claims.ExpiresAt.Time.Add(s.config.ClockSkew)
			if now.After(expiry) {
				return nil, errors.NewValidationError("TOKEN_EXPIRED", "token has expired")
			}
		}

		// Validate not before with clock skew
		if s.config.Validation.ValidateNotBefore && claims.NotBefore != nil {
			now := time.Now()
			notBefore := claims.NotBefore.Time.Add(-s.config.ClockSkew)
			if now.Before(notBefore) {
				return nil, errors.NewValidationError("TOKEN_NOT_VALID_YET", "token is not valid yet")
			}
		}

		// Validate issued at with clock skew
		if s.config.Validation.ValidateIssuedAt && claims.IssuedAt != nil {
			now := time.Now()
			issuedAt := claims.IssuedAt.Time.Add(-s.config.ClockSkew)
			if now.Before(issuedAt) {
				return nil, errors.NewValidationError("TOKEN_USED_BEFORE_ISSUED", "token used before issued")
			}
		}

		// Validate max token age
		if s.config.MaxTokenAge > 0 && claims.IssuedAt != nil {
			now := time.Now()
			maxAge := claims.IssuedAt.Time.Add(s.config.MaxTokenAge)
			if now.After(maxAge) {
				return nil, errors.NewValidationError("TOKEN_TOO_OLD", "token exceeds maximum age")
			}
		}

		// Custom claims validation
		if err := claims.Validate(); err != nil {
			return nil, errors.NewValidationError("INVALID_CLAIMS", fmt.Sprintf("claims validation failed: %v", err))
		}
	}

	return &claims, nil
}
