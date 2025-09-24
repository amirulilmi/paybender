package utils

import (
	"encoding/json"
	"fmt"
	"net/mail"
	"net/url"
	"reflect"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode"
)

// ValidationResult represents the result of validation
type ValidationResult struct {
	Valid  bool              `json:"valid"`
	Errors []ValidationError `json:"errors,omitempty"`
}

// Validator provides validation functions
type Validator struct {
	errors []ValidationError
}

// NewValidator creates a new validator instance
func NewValidator() *Validator {
	return &Validator{
		errors: make([]ValidationError, 0),
	}
}

// AddError adds a validation error
func (v *Validator) AddError(field, message string, value interface{}) {
	v.errors = append(v.errors, ValidationError{
		Field:   field,
		Message: message,
		Value:   value,
	})
}

// HasErrors returns true if there are validation errors
func (v *Validator) HasErrors() bool {
	return len(v.errors) > 0
}

// GetErrors returns all validation errors
func (v *Validator) GetErrors() []ValidationError {
	return v.errors
}

// GetResult returns the validation result
func (v *Validator) GetResult() *ValidationResult {
	return &ValidationResult{
		Valid:  !v.HasErrors(),
		Errors: v.errors,
	}
}

// Clear clears all validation errors
func (v *Validator) Clear() {
	v.errors = make([]ValidationError, 0)
}

// Required validates that a field is not empty
func (v *Validator) Required(field string, value interface{}) *Validator {
	if isEmpty(value) {
		v.AddError(field, "This field is required", value)
	}
	return v
}

// Email validates email format
func (v *Validator) Email(field, email string) *Validator {
	if email == "" {
		return v
	}

	if !IsValidEmail(email) {
		v.AddError(field, "Invalid email format", email)
	}
	return v
}

// MinLength validates minimum string length
func (v *Validator) MinLength(field, value string, min int) *Validator {
	if len(value) < min {
		v.AddError(field, fmt.Sprintf("Must be at least %d characters long", min), value)
	}
	return v
}

// MaxLength validates maximum string length
func (v *Validator) MaxLength(field, value string, max int) *Validator {
	if len(value) > max {
		v.AddError(field, fmt.Sprintf("Must be no more than %d characters long", max), value)
	}
	return v
}

// Length validates exact string length
func (v *Validator) Length(field, value string, length int) *Validator {
	if len(value) != length {
		v.AddError(field, fmt.Sprintf("Must be exactly %d characters long", length), value)
	}
	return v
}

// LengthBetween validates string length within range
func (v *Validator) LengthBetween(field, value string, min, max int) *Validator {
	length := len(value)
	if length < min || length > max {
		v.AddError(field, fmt.Sprintf("Must be between %d and %d characters long", min, max), value)
	}
	return v
}

// Min validates minimum numeric value
func (v *Validator) Min(field string, value, min float64) *Validator {
	if value < min {
		v.AddError(field, fmt.Sprintf("Must be at least %g", min), value)
	}
	return v
}

// Max validates maximum numeric value
func (v *Validator) Max(field string, value, max float64) *Validator {
	if value > max {
		v.AddError(field, fmt.Sprintf("Must be no more than %g", max), value)
	}
	return v
}

// Between validates numeric value within range
func (v *Validator) Between(field string, value, min, max float64) *Validator {
	if value < min || value > max {
		v.AddError(field, fmt.Sprintf("Must be between %g and %g", min, max), value)
	}
	return v
}

// In validates that value is in allowed list
func (v *Validator) In(field string, value interface{}, allowed []interface{}) *Validator {
	for _, item := range allowed {
		if reflect.DeepEqual(value, item) {
			return v
		}
	}
	v.AddError(field, "Invalid value", value)
	return v
}

// NotIn validates that value is not in forbidden list
func (v *Validator) NotIn(field string, value interface{}, forbidden []interface{}) *Validator {
	for _, item := range forbidden {
		if reflect.DeepEqual(value, item) {
			v.AddError(field, "Value is not allowed", value)
			return v
		}
	}
	return v
}

// Regex validates string against regular expression
func (v *Validator) Regex(field, value, pattern, message string) *Validator {
	if value == "" {
		return v
	}

	matched, err := regexp.MatchString(pattern, value)
	if err != nil || !matched {
		if message == "" {
			message = "Invalid format"
		}
		v.AddError(field, message, value)
	}
	return v
}

// Alpha validates that string contains only alphabetic characters
func (v *Validator) Alpha(field, value string) *Validator {
	if value == "" {
		return v
	}

	for _, char := range value {
		if !unicode.IsLetter(char) {
			v.AddError(field, "Must contain only alphabetic characters", value)
			return v
		}
	}
	return v
}

// AlphaNumeric validates that string contains only alphanumeric characters
func (v *Validator) AlphaNumeric(field, value string) *Validator {
	if value == "" {
		return v
	}

	for _, char := range value {
		if !unicode.IsLetter(char) && !unicode.IsDigit(char) {
			v.AddError(field, "Must contain only alphanumeric characters", value)
			return v
		}
	}
	return v
}

// Numeric validates that string contains only numeric characters
func (v *Validator) Numeric(field, value string) *Validator {
	if value == "" {
		return v
	}

	for _, char := range value {
		if !unicode.IsDigit(char) {
			v.AddError(field, "Must contain only numeric characters", value)
			return v
		}
	}
	return v
}

// URL validates URL format
func (v *Validator) URL(field, value string) *Validator {
	if value == "" {
		return v
	}

	if !IsValidURL(value) {
		v.AddError(field, "Invalid URL format", value)
	}
	return v
}

// Phone validates phone number format
func (v *Validator) Phone(field, value string) *Validator {
	if value == "" {
		return v
	}

	if !IsValidPhone(value) {
		v.AddError(field, "Invalid phone number format", value)
	}
	return v
}

// Password validates password strength
func (v *Validator) Password(field, value string, minLength int, requireSpecial bool) *Validator {
	if value == "" {
		return v
	}

	if !IsValidPassword(value, minLength, requireSpecial) {
		message := fmt.Sprintf("Password must be at least %d characters long", minLength)
		if requireSpecial {
			message += " and contain at least one uppercase letter, one lowercase letter, one digit, and one special character"
		}
		v.AddError(field, message, "[REDACTED]")
	}
	return v
}

// Date validates date format
func (v *Validator) Date(field, value, layout string) *Validator {
	if value == "" {
		return v
	}

	if _, err := time.Parse(layout, value); err != nil {
		v.AddError(field, fmt.Sprintf("Invalid date format, expected: %s", layout), value)
	}
	return v
}

// DateAfter validates that date is after specified date
func (v *Validator) DateAfter(field, value, after, layout string) *Validator {
	if value == "" {
		return v
	}

	valueDate, err := time.Parse(layout, value)
	if err != nil {
		v.AddError(field, "Invalid date format", value)
		return v
	}

	afterDate, err := time.Parse(layout, after)
	if err != nil {
		v.AddError(field, "Invalid comparison date", after)
		return v
	}

	if !valueDate.After(afterDate) {
		v.AddError(field, fmt.Sprintf("Date must be after %s", after), value)
	}
	return v
}

// DateBefore validates that date is before specified date
func (v *Validator) DateBefore(field, value, before, layout string) *Validator {
	if value == "" {
		return v
	}

	valueDate, err := time.Parse(layout, value)
	if err != nil {
		v.AddError(field, "Invalid date format", value)
		return v
	}

	beforeDate, err := time.Parse(layout, before)
	if err != nil {
		v.AddError(field, "Invalid comparison date", before)
		return v
	}

	if !valueDate.Before(beforeDate) {
		v.AddError(field, fmt.Sprintf("Date must be before %s", before), value)
	}
	return v
}

// JSON validates JSON format
func (v *Validator) JSON(field, value string) *Validator {
	if value == "" {
		return v
	}

	if !IsValidJSON(value) {
		v.AddError(field, "Invalid JSON format", value)
	}
	return v
}

// UUID validates UUID format
func (v *Validator) UUID(field, value string) *Validator {
	if value == "" {
		return v
	}

	if !IsValidUUID(value) {
		v.AddError(field, "Invalid UUID format", value)
	}
	return v
}

// Custom validates using a custom function
func (v *Validator) Custom(field string, value interface{}, fn func(interface{}) bool, message string) *Validator {
	if !fn(value) {
		if message == "" {
			message = "Invalid value"
		}
		v.AddError(field, message, value)
	}
	return v
}

// Static validation functions

// IsValidEmail validates email format
func IsValidEmail(email string) bool {
	if email == "" {
		return false
	}

	_, err := mail.ParseAddress(email)
	return err == nil
}

// IsValidURL validates URL format
func IsValidURL(urlStr string) bool {
	if urlStr == "" {
		return false
	}

	u, err := url.Parse(urlStr)
	return err == nil && u.Scheme != "" && u.Host != ""
}

// IsValidPhone validates phone number format
func IsValidPhone(phone string) bool {
	if phone == "" {
		return false
	}

	// Remove common phone number separators
	cleanPhone := strings.ReplaceAll(phone, " ", "")
	cleanPhone = strings.ReplaceAll(cleanPhone, "-", "")
	cleanPhone = strings.ReplaceAll(cleanPhone, "(", "")
	cleanPhone = strings.ReplaceAll(cleanPhone, ")", "")
	cleanPhone = strings.ReplaceAll(cleanPhone, "+", "")

	// Check if remaining characters are digits
	if len(cleanPhone) < 10 || len(cleanPhone) > 15 {
		return false
	}

	for _, char := range cleanPhone {
		if !unicode.IsDigit(char) {
			return false
		}
	}

	return true
}

// IsValidPassword validates password strength
func IsValidPassword(password string, minLength int, requireSpecial bool) bool {
	if len(password) < minLength {
		return false
	}

	if !requireSpecial {
		return true
	}

	hasUpper := false
	hasLower := false
	hasDigit := false
	hasSpecial := false

	for _, char := range password {
		switch {
		case unicode.IsUpper(char):
			hasUpper = true
		case unicode.IsLower(char):
			hasLower = true
		case unicode.IsDigit(char):
			hasDigit = true
		case unicode.IsPunct(char) || unicode.IsSymbol(char):
			hasSpecial = true
		}
	}

	return hasUpper && hasLower && hasDigit && hasSpecial
}

// IsValidJSON validates JSON format
func IsValidJSON(jsonStr string) bool {
	if jsonStr == "" {
		return false
	}

	var js interface{}
	return json.Unmarshal([]byte(jsonStr), &js) == nil
}

// IsValidUUID validates UUID format
func IsValidUUID(uuid string) bool {
	if uuid == "" {
		return false
	}

	uuidRegex := regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[1-5][0-9a-fA-F]{3}-[89abAB][0-9a-fA-F]{3}-[0-9a-fA-F]{12}$`)
	return uuidRegex.MatchString(uuid)
}

// IsValidIPAddress validates IP address format
func IsValidIPAddress(ip string) bool {
	if ip == "" {
		return false
	}

	// IPv4 validation
	ipv4Regex := regexp.MustCompile(`^((25[0-5]|2[0-4][0-9]|[01]?[0-9][0-9]?)\.){3}(25[0-5]|2[0-4][0-9]|[01]?[0-9][0-9]?)$`)
	if ipv4Regex.MatchString(ip) {
		return true
	}

	// IPv6 validation (simplified)
	ipv6Regex := regexp.MustCompile(`^([0-9a-fA-F]{1,4}:){7}[0-9a-fA-F]{1,4}$`)
	return ipv6Regex.MatchString(ip)
}

// IsValidCreditCard validates credit card number using Luhn algorithm
func IsValidCreditCard(cardNumber string) bool {
	if cardNumber == "" {
		return false
	}

	// Remove spaces and dashes
	cleanNumber := strings.ReplaceAll(cardNumber, " ", "")
	cleanNumber = strings.ReplaceAll(cleanNumber, "-", "")

	// Check if all characters are digits
	for _, char := range cleanNumber {
		if !unicode.IsDigit(char) {
			return false
		}
	}

	// Check length (13-19 digits for most cards)
	if len(cleanNumber) < 13 || len(cleanNumber) > 19 {
		return false
	}

	// Luhn algorithm
	return luhnCheck(cleanNumber)
}

// IsValidPostalCode validates postal code format
func IsValidPostalCode(postalCode, country string) bool {
	if postalCode == "" {
		return false
	}

	switch strings.ToUpper(country) {
	case "US":
		// US ZIP code: 12345 or 12345-6789
		usZipRegex := regexp.MustCompile(`^\d{5}(-\d{4})?$`)
		return usZipRegex.MatchString(postalCode)
	case "CA":
		// Canadian postal code: A1A 1A1
		caPostalRegex := regexp.MustCompile(`^[A-Za-z]\d[A-Za-z] \d[A-Za-z]\d$`)
		return caPostalRegex.MatchString(postalCode)
	case "UK", "GB":
		// UK postal code: SW1A 1AA
		ukPostalRegex := regexp.MustCompile(`^[A-Za-z]{1,2}\d[A-Za-z\d]? \d[A-Za-z]{2}$`)
		return ukPostalRegex.MatchString(postalCode)
	default:
		// Generic validation: 3-10 alphanumeric characters
		genericRegex := regexp.MustCompile(`^[A-Za-z0-9\s-]{3,10}$`)
		return genericRegex.MatchString(postalCode)
	}
}

// Helper functions

func isEmpty(value interface{}) bool {
	if value == nil {
		return true
	}

	v := reflect.ValueOf(value)
	switch v.Kind() {
	case reflect.String:
		return strings.TrimSpace(v.String()) == ""
	case reflect.Slice, reflect.Map, reflect.Array:
		return v.Len() == 0
	case reflect.Ptr, reflect.Interface:
		return v.IsNil()
	default:
		return false
	}
}

func luhnCheck(cardNumber string) bool {
	sum := 0
	alternate := false

	// Process digits from right to left
	for i := len(cardNumber) - 1; i >= 0; i-- {
		digit, err := strconv.Atoi(string(cardNumber[i]))
		if err != nil {
			return false
		}

		if alternate {
			digit *= 2
			if digit > 9 {
				digit = digit%10 + digit/10
			}
		}

		sum += digit
		alternate = !alternate
	}

	return sum%10 == 0
}

// Validation rule builder

// Rule represents a validation rule
type Rule struct {
	Field    string
	Value    interface{}
	Rules    []string
	Messages map[string]string
}

// ValidateRules validates multiple rules
func ValidateRules(rules []Rule) *ValidationResult {
	validator := NewValidator()

	for _, rule := range rules {
		for _, ruleName := range rule.Rules {
			applyRule(validator, rule.Field, rule.Value, ruleName, rule.Messages)
		}
	}

	return validator.GetResult()
}

func applyRule(validator *Validator, field string, value interface{}, ruleName string, messages map[string]string) {
	parts := strings.Split(ruleName, ":")
	rule := parts[0]
	params := parts[1:]

	switch rule {
	case "required":
		validator.Required(field, value)
	case "email":
		if str, ok := value.(string); ok {
			validator.Email(field, str)
		}
	case "min_length":
		if len(params) > 0 {
			if min, err := strconv.Atoi(params[0]); err == nil {
				if str, ok := value.(string); ok {
					validator.MinLength(field, str, min)
				}
			}
		}
	case "max_length":
		if len(params) > 0 {
			if max, err := strconv.Atoi(params[0]); err == nil {
				if str, ok := value.(string); ok {
					validator.MaxLength(field, str, max)
				}
			}
		}
	case "url":
		if str, ok := value.(string); ok {
			validator.URL(field, str)
		}
	case "phone":
		if str, ok := value.(string); ok {
			validator.Phone(field, str)
		}
	case "uuid":
		if str, ok := value.(string); ok {
			validator.UUID(field, str)
		}
	}
}
