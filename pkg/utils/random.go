package utils

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base32"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"math/big"
	rand2 "math/rand"
	"strings"
	"time"
)

// Character sets for random generation
const (
	AlphaLower   = "abcdefghijklmnopqrstuvwxyz"
	AlphaUpper   = "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	Alpha        = AlphaLower + AlphaUpper
	Numeric      = "0123456789"
	AlphaNumeric = Alpha + Numeric
	Special      = "!@#$%^&*()_+-=[]{}|;:,.<>?"
	All          = AlphaNumeric + Special
	Hex          = "0123456789abcdef"
	Base32Chars  = "ABCDEFGHIJKLMNOPQRSTUVWXYZ234567"
	SafeChars    = "ABCDEFGHJKMNPQRSTUVWXYZabcdefghjkmnpqrstuvwxyz23456789" // Excludes ambiguous chars
)

// RandomGenerator provides random generation functions
type RandomGenerator struct {
	secure bool
	source rand2.Source
}

// NewRandomGenerator creates a new random generator
func NewRandomGenerator(secure bool) *RandomGenerator {
	return &RandomGenerator{
		secure: secure,
		source: rand2.NewSource(time.Now().UnixNano()),
	}
}

// String generates a random string of specified length using given charset
func (r *RandomGenerator) String(length int, charset string) (string, error) {
	if length <= 0 {
		return "", fmt.Errorf("length must be positive")
	}
	if charset == "" {
		return "", fmt.Errorf("charset cannot be empty")
	}
	
	if r.secure {
		return r.secureString(length, charset)
	}
	return r.fastString(length, charset), nil
}

// secureString generates cryptographically secure random string
func (r *RandomGenerator) secureString(length int, charset string) (string, error) {
	result := make([]byte, length)
	charsetLen := big.NewInt(int64(len(charset)))
	
	for i := 0; i < length; i++ {
		num, err := rand.Int(rand.Reader, charsetLen)
		if err != nil {
			return "", fmt.Errorf("failed to generate random number: %w", err)
		}
		result[i] = charset[num.Int64()]
	}
	
	return string(result), nil
}

// fastString generates pseudo-random string (not cryptographically secure)
func (r *RandomGenerator) fastString(length int, charset string) string {
	rng := rand2.New(r.source)
	result := make([]byte, length)
	
	for i := 0; i < length; i++ {
		result[i] = charset[rng.Intn(len(charset))]
	}
	
	return string(result)
}

// Alpha generates random alphabetic string
func (r *RandomGenerator) Alpha(length int) (string, error) {
	return r.String(length, Alpha)
}

// AlphaLowerCase generates random lowercase alphabetic string
func (r *RandomGenerator) AlphaLowerCase(length int) (string, error) {
	return r.String(length, AlphaLower)
}

// AlphaUpperCase generates random uppercase alphabetic string
func (r *RandomGenerator) AlphaUpperCase(length int) (string, error) {
	return r.String(length, AlphaUpper)
}

// Numeric generates random numeric string
func (r *RandomGenerator) Numeric(length int) (string, error) {
	return r.String(length, Numeric)
}

// AlphaNumeric generates random alphanumeric string
func (r *RandomGenerator) AlphaNumeric(length int) (string, error) {
	return r.String(length, AlphaNumeric)
}

// Hex generates random hexadecimal string
func (r *RandomGenerator) Hex(length int) (string, error) {
	return r.String(length, Hex)
}

// Safe generates random string using safe characters (no ambiguous chars)
func (r *RandomGenerator) Safe(length int) (string, error) {
	return r.String(length, SafeChars)
}

// Password generates a secure password with specified requirements
func (r *RandomGenerator) Password(length int, includeUpper, includeLower, includeNumbers, includeSpecial bool) (string, error) {
	if length < 4 {
		return "", fmt.Errorf("password length must be at least 4")
	}
	
	var charset string
	var required []string
	
	if includeUpper {
		charset += AlphaUpper
		required = append(required, AlphaUpper)
	}
	if includeLower {
		charset += AlphaLower
		required = append(required, AlphaLower)
	}
	if includeNumbers {
		charset += Numeric
		required = append(required, Numeric)
	}
	if includeSpecial {
		charset += Special
		required = append(required, Special)
	}
	
	if charset == "" {
		return "", fmt.Errorf("at least one character type must be included")
	}
	
	// Generate password ensuring at least one character from each required set
	password := make([]byte, length)
	
	// First, add one character from each required set
	for i, reqCharset := range required {
		char, err := r.String(1, reqCharset)
		if err != nil {
			return "", err
		}
		password[i] = char[0]
	}
	
	// Fill the rest with random characters from the full charset
	for i := len(required); i < length; i++ {
		char, err := r.String(1, charset)
		if err != nil {
			return "", err
		}
		password[i] = char[0]
	}
	
	// Shuffle the password to avoid predictable patterns
	if err := r.shuffle(password); err != nil {
		return "", err
	}
	
	return string(password), nil
}

// shuffle randomly shuffles a byte slice
func (r *RandomGenerator) shuffle(data []byte) error {
	if !r.secure {
		rng := rand2.New(r.source)
		for i := len(data) - 1; i > 0; i-- {
			j := rng.Intn(i + 1)
			data[i], data[j] = data[j], data[i]
		}
		return nil
	}
	
	// Secure shuffle using crypto/rand
	for i := len(data) - 1; i > 0; i-- {
		bigJ, err := rand.Int(rand.Reader, big.NewInt(int64(i+1)))
		if err != nil {
			return fmt.Errorf("failed to generate random index: %w", err)
		}
		j := int(bigJ.Int64())
		data[i], data[j] = data[j], data[i]
	}
	return nil
}

// Bytes generates random bytes
func (r *RandomGenerator) Bytes(length int) ([]byte, error) {
	if length <= 0 {
		return nil, fmt.Errorf("length must be positive")
	}
	
	bytes := make([]byte, length)
	if r.secure {
		_, err := rand.Read(bytes)
		if err != nil {
			return nil, fmt.Errorf("failed to generate random bytes: %w", err)
		}
	} else {
		rng := rand2.New(r.source)
		for i := range bytes {
			bytes[i] = byte(rng.Intn(256))
		}
	}
	return bytes, nil
}

// Int generates random integer between min and max (inclusive)
func (r *RandomGenerator) Int(min, max int) (int, error) {
	if min > max {
		return 0, fmt.Errorf("min cannot be greater than max")
	}
	
	if r.secure {
		range_ := big.NewInt(int64(max - min + 1))
		num, err := rand.Int(rand.Reader, range_)
		if err != nil {
			return 0, fmt.Errorf("failed to generate random integer: %w", err)
		}
		return int(num.Int64()) + min, nil
	}
	
	rng := rand2.New(r.source)
	return rng.Intn(max-min+1) + min, nil
}

// Token generation functions

// UUID generates a UUID v4
func (r *RandomGenerator) UUID() (string, error) {
	bytes, err := r.Bytes(16)
	if err != nil {
		return "", err
	}
	
	// Set version (4) and variant bits
	bytes[6] = (bytes[6] & 0x0f) | 0x40 // Version 4
	bytes[8] = (bytes[8] & 0x3f) | 0x80 // Variant 10
	
	return fmt.Sprintf("%08x-%04x-%04x-%04x-%012x",
		bytes[0:4], bytes[4:6], bytes[6:8], bytes[8:10], bytes[10:16]), nil
}

// APIKey generates an API key
func (r *RandomGenerator) APIKey(length int) (string, error) {
	if length <= 0 {
		length = 32
	}
	bytes, err := r.Bytes(length)
	if err != nil {
		return "", err
	}
	return hex.EncodeToString(bytes), nil
}

// SessionToken generates a session token
func (r *RandomGenerator) SessionToken(length int) (string, error) {
	if length <= 0 {
		length = 32
	}
	bytes, err := r.Bytes(length)
	if err != nil {
		return "", err
	}
	return base64.URLEncoding.EncodeToString(bytes), nil
}

// RefreshToken generates a refresh token
func (r *RandomGenerator) RefreshToken(length int) (string, error) {
	if length <= 0 {
		length = 64
	}
	bytes, err := r.Bytes(length)
	if err != nil {
		return "", err
	}
	return base64.URLEncoding.EncodeToString(bytes), nil
}

// CSRFToken generates a CSRF token
func (r *RandomGenerator) CSRFToken(length int) (string, error) {
	if length <= 0 {
		length = 32
	}
	bytes, err := r.Bytes(length)
	if err != nil {
		return "", err
	}
	return base64.URLEncoding.EncodeToString(bytes), nil
}

// OTP generates a numeric OTP (One-Time Password)
func (r *RandomGenerator) OTP(length int) (string, error) {
	if length <= 0 {
		length = 6
	}
	return r.Numeric(length)
}

// SecretKey generates a secret key for cryptographic operations
func (r *RandomGenerator) SecretKey(length int) (string, error) {
	if length <= 0 {
		length = 32
	}
	bytes, err := r.Bytes(length)
	if err != nil {
		return "", err
	}
	return hex.EncodeToString(bytes), nil
}

// Salt generates a cryptographic salt
func (r *RandomGenerator) Salt(length int) (string, error) {
	if length <= 0 {
		length = 16
	}
	bytes, err := r.Bytes(length)
	if err != nil {
		return "", err
	}
	return hex.EncodeToString(bytes), nil
}

// Nonce generates a cryptographic nonce
func (r *RandomGenerator) Nonce(length int) (string, error) {
	if length <= 0 {
		length = 16
	}
	bytes, err := r.Bytes(length)
	if err != nil {
		return "", err
	}
	return base64.URLEncoding.EncodeToString(bytes), nil
}

// InviteCode generates an invite code
func (r *RandomGenerator) InviteCode(length int) (string, error) {
	if length <= 0 {
		length = 8
	}
	return r.Safe(length)
}

// ReferralCode generates a referral code
func (r *RandomGenerator) ReferralCode(length int) (string, error) {
	if length <= 0 {
		length = 8
	}
	return r.AlphaUpperCase(length)
}

// VerificationCode generates a verification code
func (r *RandomGenerator) VerificationCode(length int) (string, error) {
	if length <= 0 {
		length = 6
	}
	return r.AlphaNumeric(length)
}

// Hash generates a hash of the input using SHA-256
func (r *RandomGenerator) Hash(input string) string {
	hash := sha256.Sum256([]byte(input))
	return hex.EncodeToString(hash[:])
}

// Static convenience functions using secure random generator

var secureGen = NewRandomGenerator(true)
var fastGen = NewRandomGenerator(false)

// SecureString generates a cryptographically secure random string
func SecureString(length int, charset string) (string, error) {
	return secureGen.String(length, charset)
}

// FastString generates a pseudo-random string (not cryptographically secure)
func FastString(length int, charset string) string {
	result, _ := fastGen.String(length, charset)
	return result
}

// SecureAlphaNumeric generates a secure alphanumeric string
func SecureAlphaNumeric(length int) (string, error) {
	return secureGen.AlphaNumeric(length)
}

// FastAlphaNumeric generates a fast alphanumeric string
func FastAlphaNumeric(length int) string {
	result, _ := fastGen.AlphaNumeric(length)
	return result
}

// SecureNumeric generates a secure numeric string
func SecureNumeric(length int) (string, error) {
	return secureGen.Numeric(length)
}

// FastNumeric generates a fast numeric string
func FastNumeric(length int) string {
	result, _ := fastGen.Numeric(length)
	return result
}

// SecureHex generates a secure hexadecimal string
func SecureHex(length int) (string, error) {
	return secureGen.Hex(length)
}

// FastHex generates a fast hexadecimal string
func FastHex(length int) string {
	result, _ := fastGen.Hex(length)
	return result
}

// GenerateUUID generates a UUID v4
func GenerateUUID() (string, error) {
	return secureGen.UUID()
}

// GenerateAPIKey generates an API key
func GenerateAPIKey(length int) (string, error) {
	return secureGen.APIKey(length)
}

// GenerateSessionToken generates a session token
func GenerateSessionToken(length int) (string, error) {
	return secureGen.SessionToken(length)
}

// GenerateRefreshToken generates a refresh token
func GenerateRefreshToken(length int) (string, error) {
	return secureGen.RefreshToken(length)
}

// GenerateCSRFToken generates a CSRF token
func GenerateCSRFToken(length int) (string, error) {
	return secureGen.CSRFToken(length)
}

// GenerateOTP generates a numeric OTP
func GenerateOTP(length int) (string, error) {
	return secureGen.OTP(length)
}

// GenerateSecretKey generates a secret key
func GenerateSecretKey(length int) (string, error) {
	return secureGen.SecretKey(length)
}

// GenerateSalt generates a cryptographic salt
func GenerateSalt(length int) (string, error) {
	return secureGen.Salt(length)
}

// GenerateNonce generates a cryptographic nonce
func GenerateNonce(length int) (string, error) {
	return secureGen.Nonce(length)
}

// GeneratePassword generates a secure password
func GeneratePassword(length int, includeUpper, includeLower, includeNumbers, includeSpecial bool) (string, error) {
	return secureGen.Password(length, includeUpper, includeLower, includeNumbers, includeSpecial)
}

// GenerateInviteCode generates an invite code
func GenerateInviteCode(length int) (string, error) {
	return secureGen.InviteCode(length)
}

// GenerateReferralCode generates a referral code
func GenerateReferralCode(length int) (string, error) {
	return secureGen.ReferralCode(length)
}

// GenerateVerificationCode generates a verification code
func GenerateVerificationCode(length int) (string, error) {
	return secureGen.VerificationCode(length)
}

// SecureBytes generates cryptographically secure random bytes
func SecureBytes(length int) ([]byte, error) {
	return secureGen.Bytes(length)
}

// SecureInt generates a cryptographically secure random integer
func SecureInt(min, max int) (int, error) {
	return secureGen.Int(min, max)
}

// FastInt generates a pseudo-random integer
func FastInt(min, max int) int {
	result, _ := fastGen.Int(min, max)
	return result
}

// HashString generates a SHA-256 hash of the input
func HashString(input string) string {
	return secureGen.Hash(input)
}

// Utility functions for common use cases

// GenerateRandomFilename generates a random filename with extension
func GenerateRandomFilename(extension string) (string, error) {
	uuid, err := GenerateUUID()
	if err != nil {
		return "", err
	}
	if extension != "" && !strings.HasPrefix(extension, ".") {
		extension = "." + extension
	}
	return uuid + extension, nil
}

// GenerateRandomEmail generates a random email address for testing
func GenerateRandomEmail(domain string) (string, error) {
	if domain == "" {
		domain = "example.com"
	}
	username, err := SecureAlphaNumeric(8)
	if err != nil {
		return "", err
	}
	return strings.ToLower(username) + "@" + domain, nil
}

// GenerateRandomUsername generates a random username
func GenerateRandomUsername(length int) (string, error) {
	if length <= 0 {
		length = 8
	}
	return secureGen.Safe(length)
}

// GenerateRandomPhoneNumber generates a random phone number (US format)
func GenerateRandomPhoneNumber() (string, error) {
	area, err := SecureInt(200, 999)
	if err != nil {
		return "", err
	}
	exchange, err := SecureInt(200, 999)
	if err != nil {
		return "", err
	}
	number, err := SecureInt(1000, 9999)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("+1%03d%03d%04d", area, exchange, number), nil
}

// GenerateBase32Token generates a base32 encoded token
func GenerateBase32Token(length int) (string, error) {
	if length <= 0 {
		length = 20
	}
	bytes, err := SecureBytes(length)
	if err != nil {
		return "", err
	}
	return base32.StdEncoding.EncodeToString(bytes), nil
}

// GenerateBase64Token generates a base64 encoded token
func GenerateBase64Token(length int) (string, error) {
	if length <= 0 {
		length = 20
	}
	bytes, err := SecureBytes(length)
	if err != nil {
		return "", err
	}
	return base64.URLEncoding.EncodeToString(bytes), nil
}