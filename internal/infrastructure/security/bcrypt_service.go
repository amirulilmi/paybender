package security

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"

	"github.com/golang-devlab-boilerplate/internal/domain/errors"
	"github.com/golang-devlab-boilerplate/internal/domain/valueobject"
	"github.com/golang-devlab-boilerplate/internal/infrastructure/config"
	"github.com/golang-devlab-boilerplate/pkg/logger"
)

// BcryptServiceInterface defines the contract for bcrypt password hashing service
type BcryptServiceInterface interface {
	// Password hashing operations
	HashPassword(ctx context.Context, password string) (string, error)
	HashPasswordWithCost(ctx context.Context, password string, cost int) (string, error)
	HashPasswordWithSalt(ctx context.Context, password, salt string) (string, error)
	HashPasswordWithConfig(ctx context.Context, password string, config *valueobject.PasswordHashConfig) (string, error)

	// Password verification operations
	VerifyPassword(ctx context.Context, password, hash string) (bool, error)
	VerifyPasswordWithSalt(ctx context.Context, password, salt, hash string) (bool, error)
	ComparePasswords(ctx context.Context, plaintext, hashed string) error

	// Salt generation and management
	GenerateSalt(ctx context.Context, length int) (string, error)
	GenerateSecureSalt(ctx context.Context) (string, error)

	// Password strength and validation
	ValidatePasswordStrength(ctx context.Context, password string) (*PasswordStrengthResult, error)
	CheckPasswordComplexity(ctx context.Context, password string, policy *valueobject.PasswordPolicy) error
	EstimateHashingTime(ctx context.Context, cost int) (time.Duration, error)

	// Configuration and utilities
	GetOptimalCost(ctx context.Context, targetDuration time.Duration) (int, error)
	GetDefaultCost() int
	GetMaxCost() int
	GetMinCost() int

	// Batch operations
	HashMultiplePasswords(ctx context.Context, passwords []string) ([]string, error)
	VerifyMultiplePasswords(ctx context.Context, requests []PasswordVerificationRequest) ([]PasswordVerificationResult, error)

	// Security utilities
	IsHashValid(ctx context.Context, hash string) bool
	GetHashInfo(ctx context.Context, hash string) (*HashInfo, error)
	UpgradeHash(ctx context.Context, password, oldHash string, newCost int) (string, error)
}

// PasswordStrengthResult represents password strength analysis result
type PasswordStrengthResult struct {
	Score         int                          `json:"score"`
	Strength      valueobject.PasswordStrength `json:"strength"`
	Feedback      []string                     `json:"feedback"`
	IsValid       bool                         `json:"is_valid"`
	Complexity    *PasswordComplexity          `json:"complexity"`
	EstimatedTime time.Duration                `json:"estimated_crack_time"`
}

// PasswordComplexity represents password complexity metrics
type PasswordComplexity struct {
	Length          int  `json:"length"`
	HasUppercase    bool `json:"has_uppercase"`
	HasLowercase    bool `json:"has_lowercase"`
	HasNumbers      bool `json:"has_numbers"`
	HasSpecialChars bool `json:"has_special_chars"`
	UniqueChars     int  `json:"unique_chars"`
	RepeatingChars  int  `json:"repeating_chars"`
	SequentialChars int  `json:"sequential_chars"`
}

// PasswordVerificationRequest represents a password verification request
type PasswordVerificationRequest struct {
	Password string `json:"password"`
	Hash     string `json:"hash"`
	Salt     string `json:"salt,omitempty"`
}

// PasswordVerificationResult represents a password verification result
type PasswordVerificationResult struct {
	Valid    bool          `json:"valid"`
	Error    error         `json:"error,omitempty"`
	Duration time.Duration `json:"duration"`
}

// HashInfo represents information about a bcrypt hash
type HashInfo struct {
	Cost      int    `json:"cost"`
	Salt      string `json:"salt"`
	Version   string `json:"version"`
	Algorithm string `json:"algorithm"`
	Valid     bool   `json:"valid"`
}

// BcryptService implements bcrypt password hashing functionality
type BcryptService struct {
	config *config.PasswordConfig
	logger logger.Logger

	// Configuration
	defaultCost int
	minCost     int
	maxCost     int
	saltLength  int
	pepper      string

	// Performance tracking
	lastBenchmark time.Time
	benchmarkCost int
}

// NewBcryptService creates a new bcrypt service instance
func NewBcryptService(cfg *config.PasswordConfig, log logger.Logger) BcryptServiceInterface {
	service := &BcryptService{
		config:      cfg,
		logger:      log,
		defaultCost: bcrypt.DefaultCost,
		minCost:     bcrypt.MinCost,
		maxCost:     bcrypt.MaxCost,
		saltLength:  32,
	}

	// Apply configuration overrides
	if cfg != nil {
		if cfg.BcryptCost > 0 {
			service.defaultCost = cfg.BcryptCost
		}
		if cfg.Pepper != "" {
			service.pepper = cfg.Pepper
		}
	}

	// Validate cost range
	if service.defaultCost < service.minCost {
		service.defaultCost = service.minCost
	}
	if service.defaultCost > service.maxCost {
		service.defaultCost = service.maxCost
	}

	return service
}

// HashPassword hashes a password using the default cost
func (s *BcryptService) HashPassword(ctx context.Context, password string) (string, error) {
	return s.HashPasswordWithCost(ctx, password, s.defaultCost)
}

// HashPasswordWithCost hashes a password with a specific cost
func (s *BcryptService) HashPasswordWithCost(ctx context.Context, password string, cost int) (string, error) {
	if err := s.validatePassword(password); err != nil {
		return "", err
	}

	if err := s.validateCost(cost); err != nil {
		return "", err
	}

	// Add pepper if configured
	processedPassword := s.addPepper(password)

	start := time.Now()
	hash, err := bcrypt.GenerateFromPassword([]byte(processedPassword), cost)
	if err != nil {
		s.logger.Error("Failed to hash password", logger.Fields{
			"error":    err.Error(),
			"cost":     cost,
			"duration": time.Since(start),
		})
		return "", errors.NewSecurityError(
			"PASSWORD_HASH_FAILED",
			"Failed to hash password",
		)
	}

	s.logger.Debug("Password hashed successfully", logger.Fields{
		"cost":     cost,
		"duration": time.Since(start),
	})

	return string(hash), nil
}

// HashPasswordWithSalt hashes a password with a provided salt
func (s *BcryptService) HashPasswordWithSalt(ctx context.Context, password, salt string) (string, error) {
	if err := s.validatePassword(password); err != nil {
		return "", err
	}

	if salt == "" {
		return "", errors.NewValidationError(
			"INVALID_SALT",
			"Salt cannot be empty",
		)
	}

	// Combine password with salt and pepper
	saltedPassword := password + salt
	processedPassword := s.addPepper(saltedPassword)

	return s.HashPasswordWithCost(ctx, processedPassword, s.defaultCost)
}

// HashPasswordWithConfig hashes a password using provided configuration
func (s *BcryptService) HashPasswordWithConfig(ctx context.Context, password string, config *valueobject.PasswordHashConfig) (string, error) {
	if config == nil {
		return s.HashPassword(ctx, password)
	}

	if config.Algorithm != valueobject.PasswordHashBcrypt {
		return "", errors.NewValidationError(
			"UNSUPPORTED_ALGORITHM",
			fmt.Sprintf("Unsupported algorithm: %s", config.Algorithm),
		)
	}

	cost := s.defaultCost
	if config.BcryptCost > 0 {
		cost = config.BcryptCost
	}

	return s.HashPasswordWithCost(ctx, password, cost)
}

// VerifyPassword verifies a password against a hash
func (s *BcryptService) VerifyPassword(ctx context.Context, password, hash string) (bool, error) {
	if err := s.validatePassword(password); err != nil {
		return false, err
	}

	if hash == "" {
		return false, errors.NewValidationError(
			"INVALID_HASH",
			"Hash cannot be empty",
		)
	}

	// Add pepper if configured
	processedPassword := s.addPepper(password)

	start := time.Now()
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(processedPassword))
	duration := time.Since(start)

	if err != nil {
		if err == bcrypt.ErrMismatchedHashAndPassword {
			s.logger.Debug("Password verification failed", logger.Fields{
				"duration": duration,
			})
			return false, nil
		}

		s.logger.Error("Password verification error", logger.Fields{
			"error":    err.Error(),
			"duration": duration,
		})
		return false, errors.NewSecurityError(
			"PASSWORD_VERIFICATION_FAILED",
			"Failed to verify password",
		)
	}

	s.logger.Debug("Password verified successfully", logger.Fields{
		"duration": duration,
	})

	return true, nil
}

// VerifyPasswordWithSalt verifies a password with salt against a hash
func (s *BcryptService) VerifyPasswordWithSalt(ctx context.Context, password, salt, hash string) (bool, error) {
	if salt == "" {
		return s.VerifyPassword(ctx, password, hash)
	}

	saltedPassword := password + salt
	return s.VerifyPassword(ctx, saltedPassword, hash)
}

// ComparePasswords compares a plaintext password with a hashed password
func (s *BcryptService) ComparePasswords(ctx context.Context, plaintext, hashed string) error {
	valid, err := s.VerifyPassword(ctx, plaintext, hashed)
	if err != nil {
		return err
	}

	if !valid {
		return errors.NewSecurityError(
			"PASSWORD_MISMATCH",
			"Password does not match",
		)
	}

	return nil
}

// GenerateSalt generates a random salt of specified length
func (s *BcryptService) GenerateSalt(ctx context.Context, length int) (string, error) {
	if length <= 0 {
		length = s.saltLength
	}

	salt := make([]byte, length)
	_, err := rand.Read(salt)
	if err != nil {
		s.logger.Error("Failed to generate salt", logger.Fields{
			"error":  err.Error(),
			"length": length,
		})
		return "", errors.NewSecurityError(
			"SALT_GENERATION_FAILED",
			"Failed to generate salt",
		)
	}

	return base64.URLEncoding.EncodeToString(salt), nil
}

// GenerateSecureSalt generates a cryptographically secure salt
func (s *BcryptService) GenerateSecureSalt(ctx context.Context) (string, error) {
	return s.GenerateSalt(ctx, s.saltLength)
}

// ValidatePasswordStrength validates password strength
func (s *BcryptService) ValidatePasswordStrength(ctx context.Context, password string) (*PasswordStrengthResult, error) {
	complexity := s.analyzePasswordComplexity(password)
	score := s.calculatePasswordScore(complexity, password)
	strength := s.determinePasswordStrength(score)
	feedback := s.generatePasswordFeedback(complexity, password)

	result := &PasswordStrengthResult{
		Score:         score,
		Strength:      strength,
		Feedback:      feedback,
		IsValid:       score >= 60, // Minimum acceptable score
		Complexity:    complexity,
		EstimatedTime: s.estimateCrackTime(score),
	}

	return result, nil
}

// CheckPasswordComplexity checks password against policy
func (s *BcryptService) CheckPasswordComplexity(ctx context.Context, password string, policy *valueobject.PasswordPolicy) error {
	if policy == nil {
		return nil
	}

	complexity := s.analyzePasswordComplexity(password)

	// Check length requirements
	if len(password) < policy.MinLength {
		return errors.NewValidationError(
			"PASSWORD_TOO_SHORT",
			fmt.Sprintf("Password must be at least %d characters long", policy.MinLength),
		)
	}

	if policy.MaxLength > 0 && len(password) > policy.MaxLength {
		return errors.NewValidationError(
			"PASSWORD_TOO_LONG",
			fmt.Sprintf("Password must be at most %d characters long", policy.MaxLength),
		)
	}

	// Check character requirements
	if policy.RequireUppercase && !complexity.HasUppercase {
		return errors.NewValidationError(
			"PASSWORD_MISSING_UPPERCASE",
			"Password must contain at least one uppercase letter",
		)
	}

	if policy.RequireLowercase && !complexity.HasLowercase {
		return errors.NewValidationError(
			"PASSWORD_MISSING_LOWERCASE",
			"Password must contain at least one lowercase letter",
		)
	}

	if policy.RequireNumbers && !complexity.HasNumbers {
		return errors.NewValidationError(
			"PASSWORD_MISSING_NUMBERS",
			"Password must contain at least one number",
		)
	}

	if policy.RequireSpecialChars && !complexity.HasSpecialChars {
		return errors.NewValidationError(
			"PASSWORD_MISSING_SPECIAL_CHARS",
			"Password must contain at least one special character",
		)
	}

	// Check forbidden patterns and words
	for _, pattern := range policy.ForbiddenPatterns {
		if strings.Contains(strings.ToLower(password), strings.ToLower(pattern)) {
			return errors.NewValidationError(
				"PASSWORD_FORBIDDEN_PATTERN",
				"Password contains forbidden pattern",
			)
		}
	}

	for _, word := range policy.ForbiddenWords {
		if strings.Contains(strings.ToLower(password), strings.ToLower(word)) {
			return errors.NewValidationError(
				"PASSWORD_FORBIDDEN_WORD",
				"Password contains forbidden word",
			)
		}
	}

	return nil
}

// EstimateHashingTime estimates the time required for hashing with given cost
func (s *BcryptService) EstimateHashingTime(ctx context.Context, cost int) (time.Duration, error) {
	if err := s.validateCost(cost); err != nil {
		return 0, err
	}

	// Use cached benchmark if available and recent
	if time.Since(s.lastBenchmark) < time.Hour && s.benchmarkCost == cost {
		// Estimate based on cost difference
		baseDuration := 100 * time.Millisecond // Base estimation
		costDiff := cost - bcrypt.DefaultCost
		return baseDuration * time.Duration(1<<costDiff), nil
	}

	// Perform actual benchmark
	testPassword := "benchmark_password_123!"
	start := time.Now()
	_, err := bcrypt.GenerateFromPassword([]byte(testPassword), cost)
	if err != nil {
		return 0, err
	}
	duration := time.Since(start)

	// Cache benchmark result
	s.lastBenchmark = time.Now()
	s.benchmarkCost = cost

	return duration, nil
}

// GetOptimalCost determines optimal cost for target duration
func (s *BcryptService) GetOptimalCost(ctx context.Context, targetDuration time.Duration) (int, error) {
	if targetDuration <= 0 {
		return s.defaultCost, nil
	}

	// Start with default cost and adjust
	cost := s.defaultCost
	for cost <= s.maxCost {
		duration, err := s.EstimateHashingTime(ctx, cost)
		if err != nil {
			return s.defaultCost, err
		}

		if duration >= targetDuration {
			return cost, nil
		}

		cost++
	}

	return s.maxCost, nil
}

// GetDefaultCost returns the default bcrypt cost
func (s *BcryptService) GetDefaultCost() int {
	return s.defaultCost
}

// GetMaxCost returns the maximum bcrypt cost
func (s *BcryptService) GetMaxCost() int {
	return s.maxCost
}

// GetMinCost returns the minimum bcrypt cost
func (s *BcryptService) GetMinCost() int {
	return s.minCost
}

// HashMultiplePasswords hashes multiple passwords in batch
func (s *BcryptService) HashMultiplePasswords(ctx context.Context, passwords []string) ([]string, error) {
	if len(passwords) == 0 {
		return []string{}, nil
	}

	hashes := make([]string, len(passwords))
	for i, password := range passwords {
		hash, err := s.HashPassword(ctx, password)
		if err != nil {
			return nil, fmt.Errorf("failed to hash password at index %d: %w", i, err)
		}
		hashes[i] = hash
	}

	return hashes, nil
}

// VerifyMultiplePasswords verifies multiple passwords in batch
func (s *BcryptService) VerifyMultiplePasswords(ctx context.Context, requests []PasswordVerificationRequest) ([]PasswordVerificationResult, error) {
	if len(requests) == 0 {
		return []PasswordVerificationResult{}, nil
	}

	results := make([]PasswordVerificationResult, len(requests))
	for i, req := range requests {
		start := time.Now()
		var valid bool
		var err error

		if req.Salt != "" {
			valid, err = s.VerifyPasswordWithSalt(ctx, req.Password, req.Salt, req.Hash)
		} else {
			valid, err = s.VerifyPassword(ctx, req.Password, req.Hash)
		}

		results[i] = PasswordVerificationResult{
			Valid:    valid,
			Error:    err,
			Duration: time.Since(start),
		}
	}

	return results, nil
}

// IsHashValid checks if a hash is a valid bcrypt hash
func (s *BcryptService) IsHashValid(ctx context.Context, hash string) bool {
	if hash == "" {
		return false
	}

	// Bcrypt hashes start with $2a$, $2b$, $2x$, or $2y$
	if !strings.HasPrefix(hash, "$2") {
		return false
	}

	// Try to extract cost to validate format
	_, err := bcrypt.Cost([]byte(hash))
	return err == nil
}

// GetHashInfo extracts information from a bcrypt hash
func (s *BcryptService) GetHashInfo(ctx context.Context, hash string) (*HashInfo, error) {
	if !s.IsHashValid(ctx, hash) {
		return nil, errors.NewValidationError(
			"INVALID_HASH_FORMAT",
			"Invalid bcrypt hash format",
		)
	}

	cost, err := bcrypt.Cost([]byte(hash))
	if err != nil {
		return nil, errors.NewValidationError(
			"HASH_PARSE_ERROR",
			"Failed to parse hash",
		)
	}

	// Extract version and salt from hash
	parts := strings.Split(hash, "$")
	version := ""
	salt := ""
	if len(parts) >= 4 {
		version = parts[1]
		salt = parts[3][:22] // Bcrypt salt is 22 characters
	}

	return &HashInfo{
		Cost:      cost,
		Salt:      salt,
		Version:   version,
		Algorithm: "bcrypt",
		Valid:     true,
	}, nil
}

// UpgradeHash upgrades an old hash to a new cost
func (s *BcryptService) UpgradeHash(ctx context.Context, password, oldHash string, newCost int) (string, error) {
	// Verify the old password first
	valid, err := s.VerifyPassword(ctx, password, oldHash)
	if err != nil {
		return "", err
	}

	if !valid {
		return "", errors.NewSecurityError(
			"PASSWORD_MISMATCH",
			"Password does not match old hash",
		)
	}

	// Generate new hash with new cost
	return s.HashPasswordWithCost(ctx, password, newCost)
}

// Private helper methods

// validatePassword validates password input
func (s *BcryptService) validatePassword(password string) error {
	if password == "" {
		return errors.NewValidationError(
			"EMPTY_PASSWORD",
			"Password cannot be empty",
		)
	}

	if len(password) > 72 {
		return errors.NewValidationError(
			"PASSWORD_TOO_LONG",
			"Password cannot exceed 72 bytes for bcrypt",
		)
	}

	return nil
}

// validateCost validates bcrypt cost parameter
func (s *BcryptService) validateCost(cost int) error {
	if cost < s.minCost || cost > s.maxCost {
		return errors.NewValidationError(
			"INVALID_COST",
			fmt.Sprintf("Cost must be between %d and %d", s.minCost, s.maxCost),
		)
	}
	return nil
}

// addPepper adds pepper to password if configured
func (s *BcryptService) addPepper(password string) string {
	if s.pepper == "" {
		return password
	}
	return password + s.pepper
}

// analyzePasswordComplexity analyzes password complexity
func (s *BcryptService) analyzePasswordComplexity(password string) *PasswordComplexity {
	complexity := &PasswordComplexity{
		Length: len(password),
	}

	charCount := make(map[rune]int)
	for _, char := range password {
		charCount[char]++
		switch {
		case char >= 'A' && char <= 'Z':
			complexity.HasUppercase = true
		case char >= 'a' && char <= 'z':
			complexity.HasLowercase = true
		case char >= '0' && char <= '9':
			complexity.HasNumbers = true
		default:
			complexity.HasSpecialChars = true
		}
	}

	complexity.UniqueChars = len(charCount)

	// Count repeating characters
	maxRepeating := 0
	for _, count := range charCount {
		if count > maxRepeating {
			maxRepeating = count
		}
	}
	complexity.RepeatingChars = maxRepeating

	// Count sequential characters (simplified)
	complexity.SequentialChars = s.countSequentialChars(password)

	return complexity
}

// calculatePasswordScore calculates password strength score
func (s *BcryptService) calculatePasswordScore(complexity *PasswordComplexity, password string) int {
	score := 0

	// Length score
	score += complexity.Length * 2

	// Character type bonuses
	if complexity.HasUppercase {
		score += 10
	}
	if complexity.HasLowercase {
		score += 10
	}
	if complexity.HasNumbers {
		score += 10
	}
	if complexity.HasSpecialChars {
		score += 15
	}

	// Unique characters bonus
	score += complexity.UniqueChars * 2

	// Penalties
	score -= complexity.RepeatingChars * 2
	score -= complexity.SequentialChars * 3

	// Check against common passwords
	if s.isCommonPassword(password) {
		score -= 50
	}

	if score < 0 {
		score = 0
	}
	if score > 100 {
		score = 100
	}

	return score
}

// determinePasswordStrength determines strength level from score
func (s *BcryptService) determinePasswordStrength(score int) valueobject.PasswordStrength {
	switch {
	case score >= 80:
		return valueobject.PasswordStrengthVeryStrong
	case score >= 60:
		return valueobject.PasswordStrengthStrong
	case score >= 40:
		return valueobject.PasswordStrengthFair
	case score >= 20:
		return valueobject.PasswordStrengthWeak
	default:
		return valueobject.PasswordStrengthVeryWeak
	}
}

// generatePasswordFeedback generates feedback for password improvement
func (s *BcryptService) generatePasswordFeedback(complexity *PasswordComplexity, password string) []string {
	var feedback []string

	if complexity.Length < 8 {
		feedback = append(feedback, "Password should be at least 8 characters long")
	}

	if !complexity.HasUppercase {
		feedback = append(feedback, "Add uppercase letters")
	}

	if !complexity.HasLowercase {
		feedback = append(feedback, "Add lowercase letters")
	}

	if !complexity.HasNumbers {
		feedback = append(feedback, "Add numbers")
	}

	if !complexity.HasSpecialChars {
		feedback = append(feedback, "Add special characters")
	}

	if complexity.RepeatingChars > 3 {
		feedback = append(feedback, "Avoid repeating characters")
	}

	if complexity.SequentialChars > 3 {
		feedback = append(feedback, "Avoid sequential characters")
	}

	if s.isCommonPassword(password) {
		feedback = append(feedback, "Avoid common passwords")
	}

	return feedback
}

// estimateCrackTime estimates time to crack password
func (s *BcryptService) estimateCrackTime(score int) time.Duration {
	switch {
	case score >= 80:
		return time.Hour * 24 * 365 * 100 // 100 years
	case score >= 60:
		return time.Hour * 24 * 365 // 1 year
	case score >= 40:
		return time.Hour * 24 * 30 // 1 month
	case score >= 20:
		return time.Hour * 24 // 1 day
	default:
		return time.Hour // 1 hour
	}
}

// countSequentialChars counts sequential characters in password
func (s *BcryptService) countSequentialChars(password string) int {
	if len(password) < 3 {
		return 0
	}

	maxSequential := 0
	currentSequential := 1

	for i := 1; i < len(password); i++ {
		if password[i] == password[i-1]+1 || password[i] == password[i-1]-1 {
			currentSequential++
		} else {
			if currentSequential > maxSequential {
				maxSequential = currentSequential
			}
			currentSequential = 1
		}
	}

	if currentSequential > maxSequential {
		maxSequential = currentSequential
	}

	return maxSequential
}

// isCommonPassword checks if password is in common passwords list
func (s *BcryptService) isCommonPassword(password string) bool {
	commonPasswords := []string{
		"123456", "password", "123456789", "12345678", "12345",
		"1234567", "1234567890", "qwerty", "abc123", "111111",
		"123123", "admin", "letmein", "welcome", "monkey",
		"dragon", "pass", "master", "hello", "freedom",
	}

	lowerPassword := strings.ToLower(password)
	for _, common := range commonPasswords {
		if lowerPassword == common {
			return true
		}
	}

	return false
}
