package valueobject

import (
	"crypto/rand"
	"crypto/subtle"
	"database/sql/driver"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"time"
	"unicode"

	"golang.org/x/crypto/argon2"
	"golang.org/x/crypto/bcrypt"
	"golang.org/x/crypto/scrypt"
)

// PasswordStrength represents the strength level of a password
type PasswordStrength int

const (
	PasswordStrengthVeryWeak PasswordStrength = iota
	PasswordStrengthWeak
	PasswordStrengthFair
	PasswordStrengthGood
	PasswordStrengthStrong
	PasswordStrengthVeryStrong
)

// String returns the string representation of password strength
func (ps PasswordStrength) String() string {
	switch ps {
	case PasswordStrengthVeryWeak:
		return "very_weak"
	case PasswordStrengthWeak:
		return "weak"
	case PasswordStrengthFair:
		return "fair"
	case PasswordStrengthGood:
		return "good"
	case PasswordStrengthStrong:
		return "strong"
	case PasswordStrengthVeryStrong:
		return "very_strong"
	default:
		return "unknown"
	}
}

// PasswordHashAlgorithm represents the hashing algorithm used
type PasswordHashAlgorithm string

const (
	PasswordHashBcrypt PasswordHashAlgorithm = "bcrypt"
	PasswordHashArgon2 PasswordHashAlgorithm = "argon2"
	PasswordHashScrypt PasswordHashAlgorithm = "scrypt"
)

// PasswordPolicy defines password requirements
type PasswordPolicy struct {
	MinLength             int              `json:"min_length"`
	MaxLength             int              `json:"max_length"`
	RequireUppercase      bool             `json:"require_uppercase"`
	RequireLowercase      bool             `json:"require_lowercase"`
	RequireNumbers        bool             `json:"require_numbers"`
	RequireSpecialChars   bool             `json:"require_special_chars"`
	MinUppercase          int              `json:"min_uppercase"`
	MinLowercase          int              `json:"min_lowercase"`
	MinNumbers            int              `json:"min_numbers"`
	MinSpecialChars       int              `json:"min_special_chars"`
	ForbiddenPatterns     []string         `json:"forbidden_patterns"`
	ForbiddenWords        []string         `json:"forbidden_words"`
	RequireUniqueChars    int              `json:"require_unique_chars"`
	MaxRepeatingChars     int              `json:"max_repeating_chars"`
	MaxSequentialChars    int              `json:"max_sequential_chars"`
	ForbidCommonPasswords bool             `json:"forbid_common_passwords"`
	ForbidPersonalInfo    bool             `json:"forbid_personal_info"`
	MinStrengthLevel      PasswordStrength `json:"min_strength_level"`
}

// DefaultPasswordPolicy returns a secure default password policy
func DefaultPasswordPolicy() *PasswordPolicy {
	return &PasswordPolicy{
		MinLength:             8,
		MaxLength:             128,
		RequireUppercase:      true,
		RequireLowercase:      true,
		RequireNumbers:        true,
		RequireSpecialChars:   true,
		MinUppercase:          1,
		MinLowercase:          1,
		MinNumbers:            1,
		MinSpecialChars:       1,
		RequireUniqueChars:    4,
		MaxRepeatingChars:     2,
		MaxSequentialChars:    3,
		ForbidCommonPasswords: true,
		ForbidPersonalInfo:    true,
		MinStrengthLevel:      PasswordStrengthGood,
		ForbiddenPatterns: []string{
			`(.)\1{2,}`, // 3+ repeating characters
			`123456`,
			`abcdef`,
			`qwerty`,
			`password`,
			`admin`,
			`login`,
		},
		ForbiddenWords: []string{
			"password",
			"admin",
			"login",
			"user",
			"root",
			"guest",
			"test",
			"demo",
			"default",
			"welcome",
			"secret",
			"master",
			"system",
			"service",
		},
	}
}

// EnterprisePasswordPolicy returns a strict enterprise password policy
func EnterprisePasswordPolicy() *PasswordPolicy {
	return &PasswordPolicy{
		MinLength:             12,
		MaxLength:             256,
		RequireUppercase:      true,
		RequireLowercase:      true,
		RequireNumbers:        true,
		RequireSpecialChars:   true,
		MinUppercase:          2,
		MinLowercase:          2,
		MinNumbers:            2,
		MinSpecialChars:       2,
		RequireUniqueChars:    8,
		MaxRepeatingChars:     1,
		MaxSequentialChars:    2,
		ForbidCommonPasswords: true,
		ForbidPersonalInfo:    true,
		MinStrengthLevel:      PasswordStrengthStrong,
		ForbiddenPatterns: []string{
			`(.)\1{1,}`, // 2+ repeating characters
			`123`,
			`abc`,
			`qwe`,
			`password`,
			`admin`,
			`login`,
			`company`,
			`organization`,
		},
		ForbiddenWords: []string{
			"password", "admin", "login", "user", "root", "guest",
			"test", "demo", "default", "welcome", "secret", "master",
			"system", "service", "company", "organization", "enterprise",
			"business", "corporate", "office", "department", "team",
		},
	}
}

// PasswordHashConfig contains configuration for password hashing
type PasswordHashConfig struct {
	Algorithm PasswordHashAlgorithm `json:"algorithm"`
	// Bcrypt specific
	BcryptCost int `json:"bcrypt_cost,omitempty"`
	// Argon2 specific
	Argon2Time    uint32 `json:"argon2_time,omitempty"`
	Argon2Memory  uint32 `json:"argon2_memory,omitempty"`
	Argon2Threads uint8  `json:"argon2_threads,omitempty"`
	Argon2KeyLen  uint32 `json:"argon2_keylen,omitempty"`
	// Scrypt specific
	ScryptN      int `json:"scrypt_n,omitempty"`
	ScryptR      int `json:"scrypt_r,omitempty"`
	ScryptP      int `json:"scrypt_p,omitempty"`
	ScryptKeyLen int `json:"scrypt_keylen,omitempty"`
	// Common
	SaltLength int `json:"salt_length"`
}

// DefaultPasswordHashConfig returns a secure default hash configuration
func DefaultPasswordHashConfig() *PasswordHashConfig {
	return &PasswordHashConfig{
		Algorithm:     PasswordHashArgon2,
		Argon2Time:    3,
		Argon2Memory:  64 * 1024, // 64 MB
		Argon2Threads: 4,
		Argon2KeyLen:  32,
		SaltLength:    32,
	}
}

// PasswordMetadata contains metadata about the password
type PasswordMetadata struct {
	Strength        PasswordStrength      `json:"strength"`
	Score           int                   `json:"score"`
	HashAlgorithm   PasswordHashAlgorithm `json:"hash_algorithm"`
	HashConfig      *PasswordHashConfig   `json:"hash_config,omitempty"`
	CreatedAt       time.Time             `json:"created_at"`
	LastChangedAt   time.Time             `json:"last_changed_at"`
	ExpiresAt       *time.Time            `json:"expires_at,omitempty"`
	ChangeCount     int                   `json:"change_count"`
	FailedAttempts  int                   `json:"failed_attempts"`
	LastFailedAt    *time.Time            `json:"last_failed_at,omitempty"`
	IsCompromised   bool                  `json:"is_compromised"`
	CompromisedAt   *time.Time            `json:"compromised_at,omitempty"`
	MustChange      bool                  `json:"must_change"`
	NeverExpires    bool                  `json:"never_expires"`
	ValidationRules []string              `json:"validation_rules,omitempty"`
	Tags            []string              `json:"tags,omitempty"`
	CustomFields    map[string]string     `json:"custom_fields,omitempty"`
}

// Password represents a password value object with validation and secure hashing
type Password struct {
	hash      string
	salt      string
	metadata  *PasswordMetadata
	policy    *PasswordPolicy
	createdAt time.Time
	updatedAt time.Time
}

// Common passwords list (simplified)
var commonPasswords = map[string]bool{
	"123456": true, "password": true, "123456789": true, "12345678": true,
	"12345": true, "1234567": true, "1234567890": true, "qwerty": true,
	"abc123": true, "111111": true, "123123": true, "admin": true,
	"letmein": true, "welcome": true, "monkey": true, "dragon": true,
	"pass": true, "master": true, "hello": true, "freedom": true,
	"whatever": true, "qazwsx": true, "trustno1": true, "jordan": true,
	"harley": true, "1234": true, "robert": true, "matthew": true,
	"jordan23": true, "daniel": true, "andrew": true, "martin": true,
	"1q2w3e4r": true, "zxcvbnm": true, "asdfgh": true, "qwertyuiop": true,
}

// Special characters for password validation
const specialChars = "!@#$%^&*()_+-=[]{}|;':,.<>?"

// NewPassword creates a new Password value object from a plain text password
func NewPassword(plaintext string) (*Password, error) {
	return NewPasswordWithPolicy(plaintext, DefaultPasswordPolicy())
}

// NewPasswordWithPolicy creates a new Password with a specific policy
func NewPasswordWithPolicy(plaintext string, policy *PasswordPolicy) (*Password, error) {
	return NewPasswordWithPolicyAndConfig(plaintext, policy, DefaultPasswordHashConfig())
}

// NewPasswordWithPolicyAndConfig creates a new Password with policy and hash config
func NewPasswordWithPolicyAndConfig(plaintext string, policy *PasswordPolicy, config *PasswordHashConfig) (*Password, error) {
	if plaintext == "" {
		return nil, fmt.Errorf("password cannot be empty")
	}

	// Validate password against policy
	if err := validatePasswordPolicy(plaintext, policy); err != nil {
		return nil, fmt.Errorf("password policy validation failed: %w", err)
	}

	// Calculate password strength
	strength, score := calculatePasswordStrength(plaintext)

	// Check minimum strength requirement
	if strength < policy.MinStrengthLevel {
		return nil, fmt.Errorf("password strength %s is below minimum required %s", strength.String(), policy.MinStrengthLevel.String())
	}

	// Generate salt
	salt, err := generateSalt(config.SaltLength)
	if err != nil {
		return nil, fmt.Errorf("failed to generate salt: %w", err)
	}

	// Hash the password
	hash, err := hashPassword(plaintext, salt, config)
	if err != nil {
		return nil, fmt.Errorf("failed to hash password: %w", err)
	}

	now := time.Now()

	password := &Password{
		hash:   hash,
		salt:   salt,
		policy: policy,
		metadata: &PasswordMetadata{
			Strength:       strength,
			Score:          score,
			HashAlgorithm:  config.Algorithm,
			HashConfig:     config,
			CreatedAt:      now,
			LastChangedAt:  now,
			ChangeCount:    1,
			FailedAttempts: 0,
			IsCompromised:  false,
			MustChange:     false,
			NeverExpires:   false,
			Tags:           make([]string, 0),
			CustomFields:   make(map[string]string),
		},
		createdAt: now,
		updatedAt: now,
	}

	return password, nil
}

// NewPasswordFromHash creates a Password from an existing hash (for loading from database)
func NewPasswordFromHash(hash, salt string, metadata *PasswordMetadata, policy *PasswordPolicy) *Password {
	now := time.Now()

	if metadata == nil {
		metadata = &PasswordMetadata{
			Strength:      PasswordStrengthUnknown,
			Score:         0,
			HashAlgorithm: PasswordHashBcrypt, // Default assumption
			CreatedAt:     now,
			LastChangedAt: now,
			ChangeCount:   1,
			Tags:          make([]string, 0),
			CustomFields:  make(map[string]string),
		}
	}

	if policy == nil {
		policy = DefaultPasswordPolicy()
	}

	return &Password{
		hash:      hash,
		salt:      salt,
		metadata:  metadata,
		policy:    policy,
		createdAt: metadata.CreatedAt,
		updatedAt: now,
	}
}

// MustNewPassword creates a new Password and panics on error
func MustNewPassword(plaintext string) *Password {
	password, err := NewPassword(plaintext)
	if err != nil {
		panic(fmt.Sprintf("failed to create password: %v", err))
	}
	return password
}

// validatePasswordPolicy validates a password against a policy
func validatePasswordPolicy(password string, policy *PasswordPolicy) error {
	if policy == nil {
		return nil
	}

	// Length validation
	if len(password) < policy.MinLength {
		return fmt.Errorf("password must be at least %d characters long", policy.MinLength)
	}
	if len(password) > policy.MaxLength {
		return fmt.Errorf("password must be at most %d characters long", policy.MaxLength)
	}

	// Character type validation
	var (
		upperCount   = 0
		lowerCount   = 0
		numberCount  = 0
		specialCount = 0
		uniqueChars  = make(map[rune]bool)
	)

	for _, char := range password {
		uniqueChars[char] = true
		switch {
		case unicode.IsUpper(char):
			upperCount++
		case unicode.IsLower(char):
			lowerCount++
		case unicode.IsDigit(char):
			numberCount++
		case strings.ContainsRune(specialChars, char):
			specialCount++
		}
	}

	// Check character requirements
	if policy.RequireUppercase && upperCount < policy.MinUppercase {
		return fmt.Errorf("password must contain at least %d uppercase letter(s)", policy.MinUppercase)
	}
	if policy.RequireLowercase && lowerCount < policy.MinLowercase {
		return fmt.Errorf("password must contain at least %d lowercase letter(s)", policy.MinLowercase)
	}
	if policy.RequireNumbers && numberCount < policy.MinNumbers {
		return fmt.Errorf("password must contain at least %d number(s)", policy.MinNumbers)
	}
	if policy.RequireSpecialChars && specialCount < policy.MinSpecialChars {
		return fmt.Errorf("password must contain at least %d special character(s)", policy.MinSpecialChars)
	}

	// Unique characters validation
	if len(uniqueChars) < policy.RequireUniqueChars {
		return fmt.Errorf("password must contain at least %d unique characters", policy.RequireUniqueChars)
	}

	// Repeating characters validation
	if policy.MaxRepeatingChars > 0 {
		if hasRepeatingChars(password, policy.MaxRepeatingChars+1) {
			return fmt.Errorf("password cannot contain more than %d repeating characters", policy.MaxRepeatingChars)
		}
	}

	// Sequential characters validation
	if policy.MaxSequentialChars > 0 {
		if hasSequentialChars(password, policy.MaxSequentialChars+1) {
			return fmt.Errorf("password cannot contain more than %d sequential characters", policy.MaxSequentialChars)
		}
	}

	// Forbidden patterns validation
	for _, pattern := range policy.ForbiddenPatterns {
		if matched, _ := regexp.MatchString(pattern, strings.ToLower(password)); matched {
			return fmt.Errorf("password contains forbidden pattern")
		}
	}

	// Forbidden words validation
	lowerPassword := strings.ToLower(password)
	for _, word := range policy.ForbiddenWords {
		if strings.Contains(lowerPassword, strings.ToLower(word)) {
			return fmt.Errorf("password contains forbidden word: %s", word)
		}
	}

	// Common passwords validation
	if policy.ForbidCommonPasswords {
		if commonPasswords[strings.ToLower(password)] {
			return fmt.Errorf("password is too common")
		}
	}

	return nil
}

// hasRepeatingChars checks if password has repeating characters
func hasRepeatingChars(password string, maxRepeating int) bool {
	if len(password) < maxRepeating {
		return false
	}

	for i := 0; i <= len(password)-maxRepeating; i++ {
		char := password[i]
		count := 1
		for j := i + 1; j < len(password) && password[j] == char; j++ {
			count++
			if count >= maxRepeating {
				return true
			}
		}
	}
	return false
}

// hasSequentialChars checks if password has sequential characters
func hasSequentialChars(password string, maxSequential int) bool {
	if len(password) < maxSequential {
		return false
	}

	for i := 0; i <= len(password)-maxSequential; i++ {
		ascending := true
		descending := true

		for j := 1; j < maxSequential; j++ {
			if i+j >= len(password) {
				break
			}

			current := int(password[i+j-1])
			next := int(password[i+j])

			if next != current+1 {
				ascending = false
			}
			if next != current-1 {
				descending = false
			}

			if !ascending && !descending {
				break
			}
		}

		if ascending || descending {
			return true
		}
	}
	return false
}

// calculatePasswordStrength calculates password strength and score
func calculatePasswordStrength(password string) (PasswordStrength, int) {
	score := 0
	length := len(password)

	// Length scoring
	if length >= 8 {
		score += 10
	}
	if length >= 12 {
		score += 10
	}
	if length >= 16 {
		score += 10
	}
	if length >= 20 {
		score += 10
	}

	// Character variety scoring
	var (
		hasUpper    = false
		hasLower    = false
		hasNumber   = false
		hasSpecial  = false
		uniqueChars = make(map[rune]bool)
	)

	for _, char := range password {
		uniqueChars[char] = true
		switch {
		case unicode.IsUpper(char):
			hasUpper = true
		case unicode.IsLower(char):
			hasLower = true
		case unicode.IsDigit(char):
			hasNumber = true
		case strings.ContainsRune(specialChars, char):
			hasSpecial = true
		}
	}

	if hasUpper {
		score += 10
	}
	if hasLower {
		score += 10
	}
	if hasNumber {
		score += 10
	}
	if hasSpecial {
		score += 15
	}

	// Unique characters bonus
	uniqueRatio := float64(len(uniqueChars)) / float64(length)
	if uniqueRatio > 0.8 {
		score += 10
	} else if uniqueRatio > 0.6 {
		score += 5
	}

	// Penalties
	if commonPasswords[strings.ToLower(password)] {
		score -= 30
	}
	if hasRepeatingChars(password, 3) {
		score -= 10
	}
	if hasSequentialChars(password, 4) {
		score -= 10
	}

	// Ensure score is not negative
	if score < 0 {
		score = 0
	}

	// Determine strength level
	var strength PasswordStrength
	switch {
	case score >= 80:
		strength = PasswordStrengthVeryStrong
	case score >= 60:
		strength = PasswordStrengthStrong
	case score >= 40:
		strength = PasswordStrengthGood
	case score >= 25:
		strength = PasswordStrengthFair
	case score >= 10:
		strength = PasswordStrengthWeak
	default:
		strength = PasswordStrengthVeryWeak
	}

	return strength, score
}

// generateSalt generates a cryptographically secure random salt
func generateSalt(length int) (string, error) {
	if length <= 0 {
		length = 32
	}

	salt := make([]byte, length)
	if _, err := rand.Read(salt); err != nil {
		return "", err
	}

	return base64.URLEncoding.EncodeToString(salt), nil
}

// hashPassword hashes a password using the specified algorithm and configuration
func hashPassword(password, salt string, config *PasswordHashConfig) (string, error) {
	switch config.Algorithm {
	case PasswordHashBcrypt:
		return hashPasswordBcrypt(password, config.BcryptCost)
	case PasswordHashArgon2:
		return hashPasswordArgon2(password, salt, config)
	case PasswordHashScrypt:
		return hashPasswordScrypt(password, salt, config)
	default:
		return "", fmt.Errorf("unsupported hash algorithm: %s", config.Algorithm)
	}
}

// hashPasswordBcrypt hashes password using bcrypt
func hashPasswordBcrypt(password string, cost int) (string, error) {
	if cost <= 0 {
		cost = bcrypt.DefaultCost
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), cost)
	if err != nil {
		return "", err
	}

	return string(hash), nil
}

// hashPasswordArgon2 hashes password using Argon2
func hashPasswordArgon2(password, salt string, config *PasswordHashConfig) (string, error) {
	saltBytes, err := base64.URLEncoding.DecodeString(salt)
	if err != nil {
		return "", fmt.Errorf("invalid salt: %w", err)
	}

	hash := argon2.IDKey(
		[]byte(password),
		saltBytes,
		config.Argon2Time,
		config.Argon2Memory,
		config.Argon2Threads,
		config.Argon2KeyLen,
	)

	return base64.URLEncoding.EncodeToString(hash), nil
}

// hashPasswordScrypt hashes password using scrypt
func hashPasswordScrypt(password, salt string, config *PasswordHashConfig) (string, error) {
	saltBytes, err := base64.URLEncoding.DecodeString(salt)
	if err != nil {
		return "", fmt.Errorf("invalid salt: %w", err)
	}

	hash, err := scrypt.Key(
		[]byte(password),
		saltBytes,
		config.ScryptN,
		config.ScryptR,
		config.ScryptP,
		config.ScryptKeyLen,
	)
	if err != nil {
		return "", err
	}

	return base64.URLEncoding.EncodeToString(hash), nil
}

// Getter methods

// Hash returns the password hash
func (p *Password) Hash() string {
	return p.hash
}

// Salt returns the password salt
func (p *Password) Salt() string {
	return p.salt
}

// Metadata returns the password metadata
func (p *Password) Metadata() *PasswordMetadata {
	return p.metadata
}

// Policy returns the password policy
func (p *Password) Policy() *PasswordPolicy {
	return p.policy
}

// CreatedAt returns the creation timestamp
func (p *Password) CreatedAt() time.Time {
	return p.createdAt
}

// UpdatedAt returns the last update timestamp
func (p *Password) UpdatedAt() time.Time {
	return p.updatedAt
}

// Strength returns the password strength
func (p *Password) Strength() PasswordStrength {
	return p.metadata.Strength
}

// Score returns the password strength score
func (p *Password) Score() int {
	return p.metadata.Score
}

// HashAlgorithm returns the hash algorithm used
func (p *Password) HashAlgorithm() PasswordHashAlgorithm {
	return p.metadata.HashAlgorithm
}

// Verification methods

// Verify verifies a plaintext password against the stored hash
func (p *Password) Verify(plaintext string) bool {
	if plaintext == "" {
		return false
	}

	var err error
	switch p.metadata.HashAlgorithm {
	case PasswordHashBcrypt:
		err = bcrypt.CompareHashAndPassword([]byte(p.hash), []byte(plaintext))
	case PasswordHashArgon2:
		err = p.verifyArgon2(plaintext)
	case PasswordHashScrypt:
		err = p.verifyScrypt(plaintext)
	default:
		return false
	}

	if err != nil {
		p.recordFailedAttempt()
		return false
	}

	p.recordSuccessfulVerification()
	return true
}

// verifyArgon2 verifies password using Argon2
func (p *Password) verifyArgon2(plaintext string) error {
	if p.metadata.HashConfig == nil {
		return fmt.Errorf("missing hash configuration")
	}

	expectedHash, err := hashPasswordArgon2(plaintext, p.salt, p.metadata.HashConfig)
	if err != nil {
		return err
	}

	if subtle.ConstantTimeCompare([]byte(p.hash), []byte(expectedHash)) == 1 {
		return nil
	}
	return fmt.Errorf("password mismatch")
}

// verifyScrypt verifies password using scrypt
func (p *Password) verifyScrypt(plaintext string) error {
	if p.metadata.HashConfig == nil {
		return fmt.Errorf("missing hash configuration")
	}

	expectedHash, err := hashPasswordScrypt(plaintext, p.salt, p.metadata.HashConfig)
	if err != nil {
		return err
	}

	if subtle.ConstantTimeCompare([]byte(p.hash), []byte(expectedHash)) == 1 {
		return nil
	}
	return fmt.Errorf("password mismatch")
}

// recordFailedAttempt records a failed verification attempt
func (p *Password) recordFailedAttempt() {
	p.metadata.FailedAttempts++
	now := time.Now()
	p.metadata.LastFailedAt = &now
	p.updatedAt = now
}

// recordSuccessfulVerification records a successful verification
func (p *Password) recordSuccessfulVerification() {
	p.metadata.FailedAttempts = 0
	p.metadata.LastFailedAt = nil
	p.updatedAt = time.Now()
}

// Status and validation methods

// IsExpired checks if the password has expired
func (p *Password) IsExpired() bool {
	if p.metadata.NeverExpires || p.metadata.ExpiresAt == nil {
		return false
	}
	return time.Now().After(*p.metadata.ExpiresAt)
}

// IsCompromised checks if the password is marked as compromised
func (p *Password) IsCompromised() bool {
	return p.metadata.IsCompromised
}

// MustChange checks if the password must be changed
func (p *Password) MustChange() bool {
	return p.metadata.MustChange
}

// IsValid checks if the password is in a valid state
func (p *Password) IsValid() bool {
	return !p.IsExpired() && !p.IsCompromised()
}

// CanBeUsed checks if the password can be used for authentication
func (p *Password) CanBeUsed() bool {
	return p.IsValid() && !p.MustChange()
}

// GetFailedAttempts returns the number of failed verification attempts
func (p *Password) GetFailedAttempts() int {
	return p.metadata.FailedAttempts
}

// GetLastFailedAt returns the timestamp of the last failed attempt
func (p *Password) GetLastFailedAt() *time.Time {
	return p.metadata.LastFailedAt
}

// Management methods

// SetExpiration sets the password expiration date
func (p *Password) SetExpiration(expiresAt time.Time) {
	p.metadata.ExpiresAt = &expiresAt
	p.metadata.NeverExpires = false
	p.updatedAt = time.Now()
}

// SetNeverExpires marks the password as never expiring
func (p *Password) SetNeverExpires() {
	p.metadata.NeverExpires = true
	p.metadata.ExpiresAt = nil
	p.updatedAt = time.Now()
}

// MarkAsCompromised marks the password as compromised
func (p *Password) MarkAsCompromised() {
	p.metadata.IsCompromised = true
	now := time.Now()
	p.metadata.CompromisedAt = &now
	p.metadata.MustChange = true
	p.updatedAt = now
}

// ClearCompromised clears the compromised status
func (p *Password) ClearCompromised() {
	p.metadata.IsCompromised = false
	p.metadata.CompromisedAt = nil
	p.updatedAt = time.Now()
}

// SetMustChange sets the must change flag
func (p *Password) SetMustChange(mustChange bool) {
	p.metadata.MustChange = mustChange
	p.updatedAt = time.Now()
}

// ResetFailedAttempts resets the failed attempts counter
func (p *Password) ResetFailedAttempts() {
	p.metadata.FailedAttempts = 0
	p.metadata.LastFailedAt = nil
	p.updatedAt = time.Now()
}

// Change changes the password to a new value
func (p *Password) Change(newPlaintext string) error {
	return p.ChangeWithPolicy(newPlaintext, p.policy)
}

// ChangeWithPolicy changes the password with a specific policy
func (p *Password) ChangeWithPolicy(newPlaintext string, policy *PasswordPolicy) error {
	return p.ChangeWithPolicyAndConfig(newPlaintext, policy, p.metadata.HashConfig)
}

// ChangeWithPolicyAndConfig changes the password with policy and config
func (p *Password) ChangeWithPolicyAndConfig(newPlaintext string, policy *PasswordPolicy, config *PasswordHashConfig) error {
	if newPlaintext == "" {
		return fmt.Errorf("new password cannot be empty")
	}

	// Use current config if none provided
	if config == nil {
		config = p.metadata.HashConfig
		if config == nil {
			config = DefaultPasswordHashConfig()
		}
	}

	// Use current policy if none provided
	if policy == nil {
		policy = p.policy
		if policy == nil {
			policy = DefaultPasswordPolicy()
		}
	}

	// Validate new password
	if err := validatePasswordPolicy(newPlaintext, policy); err != nil {
		return fmt.Errorf("new password policy validation failed: %w", err)
	}

	// Calculate new password strength
	strength, score := calculatePasswordStrength(newPlaintext)

	// Check minimum strength requirement
	if strength < policy.MinStrengthLevel {
		return fmt.Errorf("new password strength %s is below minimum required %s", strength.String(), policy.MinStrengthLevel.String())
	}

	// Generate new salt
	newSalt, err := generateSalt(config.SaltLength)
	if err != nil {
		return fmt.Errorf("failed to generate new salt: %w", err)
	}

	// Hash new password
	newHash, err := hashPassword(newPlaintext, newSalt, config)
	if err != nil {
		return fmt.Errorf("failed to hash new password: %w", err)
	}

	// Update password
	p.hash = newHash
	p.salt = newSalt
	p.policy = policy

	// Update metadata
	now := time.Now()
	p.metadata.Strength = strength
	p.metadata.Score = score
	p.metadata.HashAlgorithm = config.Algorithm
	p.metadata.HashConfig = config
	p.metadata.LastChangedAt = now
	p.metadata.ChangeCount++
	p.metadata.IsCompromised = false
	p.metadata.CompromisedAt = nil
	p.metadata.MustChange = false
	p.metadata.FailedAttempts = 0
	p.metadata.LastFailedAt = nil
	p.updatedAt = now

	return nil
}

// Metadata management methods

// AddTag adds a tag to the password metadata
func (p *Password) AddTag(tag string) {
	tag = strings.TrimSpace(tag)
	if tag == "" {
		return
	}

	// Check if tag already exists
	for _, existingTag := range p.metadata.Tags {
		if existingTag == tag {
			return
		}
	}

	p.metadata.Tags = append(p.metadata.Tags, tag)
	p.updatedAt = time.Now()
}

// RemoveTag removes a tag from the password metadata
func (p *Password) RemoveTag(tag string) {
	for i, existingTag := range p.metadata.Tags {
		if existingTag == tag {
			p.metadata.Tags = append(p.metadata.Tags[:i], p.metadata.Tags[i+1:]...)
			p.updatedAt = time.Now()
			return
		}
	}
}

// HasTag checks if the password has a specific tag
func (p *Password) HasTag(tag string) bool {
	for _, existingTag := range p.metadata.Tags {
		if existingTag == tag {
			return true
		}
	}
	return false
}

// SetCustomField sets a custom field in the password metadata
func (p *Password) SetCustomField(key, value string) {
	if p.metadata.CustomFields == nil {
		p.metadata.CustomFields = make(map[string]string)
	}
	p.metadata.CustomFields[key] = value
	p.updatedAt = time.Now()
}

// GetCustomField gets a custom field from the password metadata
func (p *Password) GetCustomField(key string) (string, bool) {
	if p.metadata.CustomFields == nil {
		return "", false
	}
	value, exists := p.metadata.CustomFields[key]
	return value, exists
}

// RemoveCustomField removes a custom field from the password metadata
func (p *Password) RemoveCustomField(key string) {
	if p.metadata.CustomFields != nil {
		delete(p.metadata.CustomFields, key)
		p.updatedAt = time.Now()
	}
}

// Utility methods

// ToMap converts the password to a map representation (excluding sensitive data)
func (p *Password) ToMap() map[string]interface{} {
	return map[string]interface{}{
		"metadata":   p.metadata,
		"created_at": p.createdAt,
		"updated_at": p.updatedAt,
		"has_hash":   p.hash != "",
		"has_salt":   p.salt != "",
	}
}

// ToSecureMap converts to map with hash and salt for storage
func (p *Password) ToSecureMap() map[string]interface{} {
	return map[string]interface{}{
		"hash":       p.hash,
		"salt":       p.salt,
		"metadata":   p.metadata,
		"created_at": p.createdAt,
		"updated_at": p.updatedAt,
	}
}

// ToJSON converts the password to JSON (excluding sensitive data)
func (p *Password) ToJSON() ([]byte, error) {
	return json.Marshal(p.ToMap())
}

// ToSecureJSON converts to JSON with hash and salt for storage
func (p *Password) ToSecureJSON() ([]byte, error) {
	return json.Marshal(p.ToSecureMap())
}

// Clone creates a deep copy of the password
func (p *Password) Clone() *Password {
	// Create metadata copy
	metadataCopy := &PasswordMetadata{
		Strength:        p.metadata.Strength,
		Score:           p.metadata.Score,
		HashAlgorithm:   p.metadata.HashAlgorithm,
		CreatedAt:       p.metadata.CreatedAt,
		LastChangedAt:   p.metadata.LastChangedAt,
		ExpiresAt:       p.metadata.ExpiresAt,
		ChangeCount:     p.metadata.ChangeCount,
		FailedAttempts:  p.metadata.FailedAttempts,
		LastFailedAt:    p.metadata.LastFailedAt,
		IsCompromised:   p.metadata.IsCompromised,
		CompromisedAt:   p.metadata.CompromisedAt,
		MustChange:      p.metadata.MustChange,
		NeverExpires:    p.metadata.NeverExpires,
		ValidationRules: append([]string(nil), p.metadata.ValidationRules...),
		Tags:            append([]string(nil), p.metadata.Tags...),
		CustomFields:    make(map[string]string),
	}

	// Copy custom fields
	for k, v := range p.metadata.CustomFields {
		metadataCopy.CustomFields[k] = v
	}

	// Copy hash config if present
	if p.metadata.HashConfig != nil {
		metadataCopy.HashConfig = &PasswordHashConfig{
			Algorithm:     p.metadata.HashConfig.Algorithm,
			BcryptCost:    p.metadata.HashConfig.BcryptCost,
			Argon2Time:    p.metadata.HashConfig.Argon2Time,
			Argon2Memory:  p.metadata.HashConfig.Argon2Memory,
			Argon2Threads: p.metadata.HashConfig.Argon2Threads,
			Argon2KeyLen:  p.metadata.HashConfig.Argon2KeyLen,
			ScryptN:       p.metadata.HashConfig.ScryptN,
			ScryptR:       p.metadata.HashConfig.ScryptR,
			ScryptP:       p.metadata.HashConfig.ScryptP,
			ScryptKeyLen:  p.metadata.HashConfig.ScryptKeyLen,
			SaltLength:    p.metadata.HashConfig.SaltLength,
		}
	}

	// Copy policy if present
	var policyCopy *PasswordPolicy
	if p.policy != nil {
		policyCopy = &PasswordPolicy{
			MinLength:             p.policy.MinLength,
			MaxLength:             p.policy.MaxLength,
			RequireUppercase:      p.policy.RequireUppercase,
			RequireLowercase:      p.policy.RequireLowercase,
			RequireNumbers:        p.policy.RequireNumbers,
			RequireSpecialChars:   p.policy.RequireSpecialChars,
			MinUppercase:          p.policy.MinUppercase,
			MinLowercase:          p.policy.MinLowercase,
			MinNumbers:            p.policy.MinNumbers,
			MinSpecialChars:       p.policy.MinSpecialChars,
			ForbiddenPatterns:     append([]string(nil), p.policy.ForbiddenPatterns...),
			ForbiddenWords:        append([]string(nil), p.policy.ForbiddenWords...),
			RequireUniqueChars:    p.policy.RequireUniqueChars,
			MaxRepeatingChars:     p.policy.MaxRepeatingChars,
			MaxSequentialChars:    p.policy.MaxSequentialChars,
			ForbidCommonPasswords: p.policy.ForbidCommonPasswords,
			ForbidPersonalInfo:    p.policy.ForbidPersonalInfo,
			MinStrengthLevel:      p.policy.MinStrengthLevel,
		}
	}

	return &Password{
		hash:      p.hash,
		salt:      p.salt,
		metadata:  metadataCopy,
		policy:    policyCopy,
		createdAt: p.createdAt,
		updatedAt: p.updatedAt,
	}
}

// Database serialization methods

// Value implements the driver.Valuer interface for database storage
func (p *Password) Value() (driver.Value, error) {
	if p == nil {
		return nil, nil
	}
	return p.ToSecureJSON()
}

// Scan implements the sql.Scanner interface for database retrieval
func (p *Password) Scan(value interface{}) error {
	if value == nil {
		return nil
	}

	var data []byte
	switch v := value.(type) {
	case string:
		data = []byte(v)
	case []byte:
		data = v
	default:
		return fmt.Errorf("cannot scan %T into Password", value)
	}

	var secureMap map[string]interface{}
	if err := json.Unmarshal(data, &secureMap); err != nil {
		return err
	}

	// Extract basic fields
	if hash, ok := secureMap["hash"].(string); ok {
		p.hash = hash
	}
	if salt, ok := secureMap["salt"].(string); ok {
		p.salt = salt
	}

	// Parse timestamps
	if createdAtStr, ok := secureMap["created_at"].(string); ok {
		if createdAt, err := time.Parse(time.RFC3339, createdAtStr); err == nil {
			p.createdAt = createdAt
		}
	}
	if updatedAtStr, ok := secureMap["updated_at"].(string); ok {
		if updatedAt, err := time.Parse(time.RFC3339, updatedAtStr); err == nil {
			p.updatedAt = updatedAt
		}
	}

	// Parse metadata
	if metadataMap, ok := secureMap["metadata"].(map[string]interface{}); ok {
		metadataBytes, _ := json.Marshal(metadataMap)
		var metadata PasswordMetadata
		if err := json.Unmarshal(metadataBytes, &metadata); err == nil {
			p.metadata = &metadata
		}
	}

	// Set default policy if none exists
	if p.policy == nil {
		p.policy = DefaultPasswordPolicy()
	}

	return nil
}

// JSON serialization methods

// MarshalJSON implements the json.Marshaler interface (excludes sensitive data)
func (p *Password) MarshalJSON() ([]byte, error) {
	if p == nil {
		return json.Marshal(nil)
	}
	return json.Marshal(p.ToMap())
}

// UnmarshalJSON implements the json.Unmarshaler interface
func (p *Password) UnmarshalJSON(data []byte) error {
	var passwordMap map[string]interface{}
	if err := json.Unmarshal(data, &passwordMap); err != nil {
		return err
	}

	// This method is primarily for non-sensitive data
	// For full password reconstruction, use Scan method

	// Parse timestamps
	if createdAtStr, ok := passwordMap["created_at"].(string); ok {
		if createdAt, err := time.Parse(time.RFC3339, createdAtStr); err == nil {
			p.createdAt = createdAt
		}
	}
	if updatedAtStr, ok := passwordMap["updated_at"].(string); ok {
		if updatedAt, err := time.Parse(time.RFC3339, updatedAtStr); err == nil {
			p.updatedAt = updatedAt
		}
	}

	// Parse metadata
	if metadataMap, ok := passwordMap["metadata"].(map[string]interface{}); ok {
		metadataBytes, _ := json.Marshal(metadataMap)
		var metadata PasswordMetadata
		if err := json.Unmarshal(metadataBytes, &metadata); err == nil {
			p.metadata = &metadata
		}
	}

	// Set default policy
	if p.policy == nil {
		p.policy = DefaultPasswordPolicy()
	}

	return nil
}

// Validation functions for external use

// ValidatePassword validates a password against a policy
func ValidatePassword(password string, policy *PasswordPolicy) error {
	if policy == nil {
		policy = DefaultPasswordPolicy()
	}
	return validatePasswordPolicy(password, policy)
}

// CalculatePasswordStrength calculates password strength
func CalculatePasswordStrength(password string) (PasswordStrength, int) {
	return calculatePasswordStrength(password)
}

// GenerateSecureSalt generates a cryptographically secure salt
func GenerateSecureSalt(length int) (string, error) {
	return generateSalt(length)
}

// HashPasswordWithConfig hashes a password with specific configuration
func HashPasswordWithConfig(password, salt string, config *PasswordHashConfig) (string, error) {
	if config == nil {
		config = DefaultPasswordHashConfig()
	}
	return hashPassword(password, salt, config)
}

// Interface for contract adherence

// PasswordInterface defines the contract for password value objects
type PasswordInterface interface {
	// Basic getters
	Hash() string
	Salt() string
	Metadata() *PasswordMetadata
	Policy() *PasswordPolicy
	CreatedAt() time.Time
	UpdatedAt() time.Time
	Strength() PasswordStrength
	Score() int
	HashAlgorithm() PasswordHashAlgorithm

	// Verification
	Verify(plaintext string) bool

	// Status and validation
	IsExpired() bool
	IsCompromised() bool
	MustChange() bool
	IsValid() bool
	CanBeUsed() bool
	GetFailedAttempts() int
	GetLastFailedAt() *time.Time

	// Management
	SetExpiration(expiresAt time.Time)
	SetNeverExpires()
	MarkAsCompromised()
	ClearCompromised()
	SetMustChange(mustChange bool)
	ResetFailedAttempts()
	Change(newPlaintext string) error
	ChangeWithPolicy(newPlaintext string, policy *PasswordPolicy) error
	ChangeWithPolicyAndConfig(newPlaintext string, policy *PasswordPolicy, config *PasswordHashConfig) error

	// Metadata management
	AddTag(tag string)
	RemoveTag(tag string)
	HasTag(tag string) bool
	SetCustomField(key, value string)
	GetCustomField(key string) (string, bool)
	RemoveCustomField(key string)

	// Utility methods
	ToMap() map[string]interface{}
	ToSecureMap() map[string]interface{}
	ToJSON() ([]byte, error)
	ToSecureJSON() ([]byte, error)
	Clone() *Password

	// Database serialization
	Value() (driver.Value, error)
	Scan(value interface{}) error

	// JSON serialization
	MarshalJSON() ([]byte, error)
	UnmarshalJSON(data []byte) error
}

// Ensure Password implements PasswordInterface
var _ PasswordInterface = (*Password)(nil)

// Additional password strength constant for unknown strength
const PasswordStrengthUnknown PasswordStrength = -1
