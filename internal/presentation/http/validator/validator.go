package validator

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net"
	"net/mail"
	"reflect"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"

	"github.com/golang-devlab-boilerplate/internal/domain/errors"
	"github.com/golang-devlab-boilerplate/pkg/logger"
)

// HTTPValidator provides HTTP request validation functionality
type HTTPValidator struct {
	validator *validator.Validate
	logger    logger.Logger
}

// ValidationConfig holds validator configuration
type ValidationConfig struct {
	StrictMode      bool     `json:"strict_mode"`
	CustomRules     []string `json:"custom_rules"`
	ErrorFormat     string   `json:"error_format"`
	TranslateErrors bool     `json:"translate_errors"`
	MaxErrors       int      `json:"max_errors"`
}

// ValidationContext provides context for validation operations
type ValidationContext struct {
	Context    context.Context
	GinContext *gin.Context
	UserID     *uuid.UUID
	Roles      []string
	Metadata   map[string]interface{}
}

// ValidationResult represents the result of validation
type ValidationResult struct {
	Valid        bool                          `json:"valid"`
	Errors       []errors.ValidationFieldError `json:"errors,omitempty"`
	Warnings     []errors.ValidationFieldError `json:"warnings,omitempty"`
	FieldCount   int                           `json:"field_count"`
	ErrorCount   int                           `json:"error_count"`
	WarningCount int                           `json:"warning_count"`
	ProcessedAt  time.Time                     `json:"processed_at"`
	Duration     time.Duration                 `json:"duration"`
}

// CustomValidationFunc represents a custom validation function
type CustomValidationFunc = validator.Func

// CustomValidationRule represents a custom validation rule
type CustomValidationRule struct {
	Tag         string
	Func        CustomValidationFunc
	Message     string
	Description string
}

// NewHTTPValidator creates a new HTTP validator instance
func NewHTTPValidator(config *ValidationConfig, logger logger.Logger) *HTTPValidator {
	if config == nil {
		config = &ValidationConfig{
			StrictMode:      true,
			ErrorFormat:     "detailed",
			TranslateErrors: true,
			MaxErrors:       10,
		}
	}

	v := validator.New()

	// Register custom tag name function for better field names
	v.RegisterTagNameFunc(func(fld reflect.StructField) string {
		name := strings.SplitN(fld.Tag.Get("json"), ",", 2)[0]
		if name == "-" {
			return ""
		}
		if name != "" {
			return name
		}
		return fld.Name
	})

	httpValidator := &HTTPValidator{
		validator: v,
		logger:    logger,
	}

	// Register all custom validation rules
	httpValidator.registerCustomRules()

	return httpValidator
}

// ValidateStruct validates a struct and returns detailed validation results
func (hv *HTTPValidator) ValidateStruct(ctx *ValidationContext, s interface{}) *ValidationResult {
	start := time.Now()
	result := &ValidationResult{
		Valid:       true,
		Errors:      make([]errors.ValidationFieldError, 0),
		Warnings:    make([]errors.ValidationFieldError, 0),
		ProcessedAt: start,
	}

	defer func() {
		result.Duration = time.Since(start)
		result.ErrorCount = len(result.Errors)
		result.WarningCount = len(result.Warnings)
		result.Valid = result.ErrorCount == 0
	}()

	// Count fields for statistics
	result.FieldCount = hv.countStructFields(s)

	err := hv.validator.Struct(s)
	if err == nil {
		return result
	}

	// Process validation errors
	if validationErrors, ok := err.(validator.ValidationErrors); ok {
		for _, fieldError := range validationErrors {
			vfe := hv.convertValidationError(fieldError)
			result.Errors = append(result.Errors, vfe)
		}
	} else {
		// Handle non-validation errors
		vfe := errors.ValidationFieldError{
			Field:   "general",
			Message: err.Error(),
			Constraints: []errors.ValidationConstraint{{
				Type:    errors.ValidationTypeCustom,
				Field:   "general",
				Message: err.Error(),
				Code:    "VALIDATION_ERROR",
			}},
		}
		result.Errors = append(result.Errors, vfe)
	}

	return result
}

// ValidateVar validates a single variable
func (hv *HTTPValidator) ValidateVar(value interface{}, tag string) error {
	return hv.validator.Var(value, tag)
}

// ValidateJSON validates JSON request body
func (hv *HTTPValidator) ValidateJSON(c *gin.Context, obj interface{}) *ValidationResult {
	ctx := &ValidationContext{
		Context:    c.Request.Context(),
		GinContext: c,
		Metadata:   make(map[string]interface{}),
	}

	// Bind JSON to struct
	if err := c.ShouldBindJSON(obj); err != nil {
		return &ValidationResult{
			Valid: false,
			Errors: []errors.ValidationFieldError{{
				Field:   "json",
				Message: "Invalid JSON format: " + err.Error(),
				Constraints: []errors.ValidationConstraint{{
					Type:    errors.ValidationTypeFormat,
					Field:   "json",
					Message: "Invalid JSON format",
					Code:    "INVALID_JSON",
				}},
			}},
			ProcessedAt: time.Now(),
		}
	}

	// Validate the bound struct
	return hv.ValidateStruct(ctx, obj)
}

// ValidateQuery validates query parameters
func (hv *HTTPValidator) ValidateQuery(c *gin.Context, obj interface{}) *ValidationResult {
	ctx := &ValidationContext{
		Context:    c.Request.Context(),
		GinContext: c,
		Metadata:   make(map[string]interface{}),
	}

	// Bind query parameters to struct
	if err := c.ShouldBindQuery(obj); err != nil {
		return &ValidationResult{
			Valid: false,
			Errors: []errors.ValidationFieldError{{
				Field:   "query",
				Message: "Invalid query parameters: " + err.Error(),
				Constraints: []errors.ValidationConstraint{{
					Type:    errors.ValidationTypeFormat,
					Field:   "query",
					Message: "Invalid query parameters",
					Code:    "INVALID_QUERY",
				}},
			}},
			ProcessedAt: time.Now(),
		}
	}

	// Validate the bound struct
	return hv.ValidateStruct(ctx, obj)
}

// ValidateURI validates URI parameters
func (hv *HTTPValidator) ValidateURI(c *gin.Context, obj interface{}) *ValidationResult {
	ctx := &ValidationContext{
		Context:    c.Request.Context(),
		GinContext: c,
		Metadata:   make(map[string]interface{}),
	}

	// Bind URI parameters to struct
	if err := c.ShouldBindUri(obj); err != nil {
		return &ValidationResult{
			Valid: false,
			Errors: []errors.ValidationFieldError{{
				Field:   "uri",
				Message: "Invalid URI parameters: " + err.Error(),
				Constraints: []errors.ValidationConstraint{{
					Type:    errors.ValidationTypeFormat,
					Field:   "uri",
					Message: "Invalid URI parameters",
					Code:    "INVALID_URI",
				}},
			}},
			ProcessedAt: time.Now(),
		}
	}

	// Validate the bound struct
	return hv.ValidateStruct(ctx, obj)
}

// RegisterCustomRule registers a custom validation rule
func (hv *HTTPValidator) RegisterCustomRule(rule CustomValidationRule) error {
	return hv.validator.RegisterValidation(rule.Tag, validator.Func(rule.Func))
}

// GetValidationErrors converts ValidationResult to domain validation error
func (hv *HTTPValidator) GetValidationErrors(result *ValidationResult) *errors.ValidationError {
	if result.Valid {
		return nil
	}

	ve := errors.NewValidationErrorWithMessage("Validation failed")
	for _, fieldError := range result.Errors {
		ve.AddFieldError(fieldError)
	}

	return ve
}

// registerCustomRules registers all custom validation rules
func (hv *HTTPValidator) registerCustomRules() {
	// Password strength validation
	hv.validator.RegisterValidation("password", hv.validatePassword)

	// JWT token validation
	hv.validator.RegisterValidation("jwt", hv.validateJWT)

	// Phone number validation (E.164 format)
	hv.validator.RegisterValidation("e164", hv.validateE164Phone)

	// Username validation (alphanumeric with underscores and hyphens)
	hv.validator.RegisterValidation("username", hv.validateUsername)

	// Slug validation (URL-friendly string)
	hv.validator.RegisterValidation("slug", hv.validateSlug)

	// Color hex validation
	hv.validator.RegisterValidation("hexcolor", hv.validateHexColor)

	// Timezone validation
	hv.validator.RegisterValidation("timezone", hv.validateTimezone)

	// Language code validation (ISO 639-1)
	hv.validator.RegisterValidation("langcode", hv.validateLanguageCode)

	// Country code validation (ISO 3166-1 alpha-2)
	hv.validator.RegisterValidation("countrycode", hv.validateCountryCode)

	// Currency code validation (ISO 4217)
	hv.validator.RegisterValidation("currencycode", hv.validateCurrencyCode)

	// Semantic version validation
	hv.validator.RegisterValidation("semver", hv.validateSemVer)

	// Base64 validation
	hv.validator.RegisterValidation("base64", hv.validateBase64)

	// JSON validation
	hv.validator.RegisterValidation("json", hv.validateJSON)

	// UUID v4 validation
	hv.validator.RegisterValidation("uuid4", hv.validateUUIDv4)

	// IP address validation
	hv.validator.RegisterValidation("ipaddr", hv.validateIPAddress)

	// Domain name validation
	hv.validator.RegisterValidation("domain", hv.validateDomain)

	// File extension validation
	hv.validator.RegisterValidation("fileext", hv.validateFileExtension)

	// MIME type validation
	hv.validator.RegisterValidation("mimetype", hv.validateMimeType)

	// Credit card validation
	hv.validator.RegisterValidation("creditcard", hv.validateCreditCard)

	// IBAN validation
	hv.validator.RegisterValidation("iban", hv.validateIBAN)

	// BIC/SWIFT code validation
	hv.validator.RegisterValidation("bic", hv.validateBIC)

	// Locale validation (language-country format like en-US, id-ID)
	hv.validator.RegisterValidation("locale", hv.validateLocale)
}

// Custom validation functions

// validatePassword validates password strength
func (hv *HTTPValidator) validatePassword(fl validator.FieldLevel) bool {
	password := fl.Field().String()
	if len(password) < 8 {
		return false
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

// validateJWT validates JWT token format
func (hv *HTTPValidator) validateJWT(fl validator.FieldLevel) bool {
	tokenString := fl.Field().String()
	if tokenString == "" {
		return false
	}

	// Basic JWT format check (3 parts separated by dots)
	parts := strings.Split(tokenString, ".")
	if len(parts) != 3 {
		return false
	}

	// Try to parse without verification (just format check)
	_, _, err := new(jwt.Parser).ParseUnverified(tokenString, jwt.MapClaims{})
	return err == nil
}

// validateE164Phone validates phone number in E.164 format
func (hv *HTTPValidator) validateE164Phone(fl validator.FieldLevel) bool {
	phone := fl.Field().String()
	if phone == "" {
		return false
	}

	// E.164 format: +[1-9]\d{1,14}
	regex := regexp.MustCompile(`^\+[1-9]\d{1,14}$`)
	return regex.MatchString(phone)
}

// validateUsername validates username format
func (hv *HTTPValidator) validateUsername(fl validator.FieldLevel) bool {
	username := fl.Field().String()
	if len(username) < 3 || len(username) > 50 {
		return false
	}

	// Allow alphanumeric, underscores, and hyphens
	regex := regexp.MustCompile(`^[a-zA-Z0-9_-]+$`)
	return regex.MatchString(username)
}

// validateSlug validates URL slug format
func (hv *HTTPValidator) validateSlug(fl validator.FieldLevel) bool {
	slug := fl.Field().String()
	if slug == "" {
		return false
	}

	// URL-friendly: lowercase letters, numbers, and hyphens
	regex := regexp.MustCompile(`^[a-z0-9-]+$`)
	return regex.MatchString(slug)
}

// validateHexColor validates hex color format
func (hv *HTTPValidator) validateHexColor(fl validator.FieldLevel) bool {
	color := fl.Field().String()
	if color == "" {
		return false
	}

	// Hex color: #RRGGBB or #RGB
	regex := regexp.MustCompile(`^#([A-Fa-f0-9]{6}|[A-Fa-f0-9]{3})$`)
	return regex.MatchString(color)
}

// validateTimezone validates timezone identifier
func (hv *HTTPValidator) validateTimezone(fl validator.FieldLevel) bool {
	tz := fl.Field().String()
	if tz == "" {
		return false
	}

	_, err := time.LoadLocation(tz)
	return err == nil
}

// validateLanguageCode validates ISO 639-1 language code
func (hv *HTTPValidator) validateLanguageCode(fl validator.FieldLevel) bool {
	lang := fl.Field().String()
	if len(lang) != 2 {
		return false
	}

	// Common language codes
	validCodes := map[string]bool{
		"en": true, "es": true, "fr": true, "de": true, "it": true,
		"pt": true, "ru": true, "ja": true, "ko": true, "zh": true,
		"ar": true, "hi": true, "tr": true, "pl": true, "nl": true,
		"sv": true, "da": true, "no": true, "fi": true, "cs": true,
		"hu": true, "ro": true, "bg": true, "hr": true, "sk": true,
		"sl": true, "et": true, "lv": true, "lt": true, "el": true,
		"he": true, "th": true, "vi": true, "id": true, "ms": true,
		"tl": true, "sw": true, "am": true, "bn": true, "gu": true,
		"kn": true, "ml": true, "mr": true, "ne": true, "or": true,
		"pa": true, "si": true, "ta": true, "te": true, "ur": true,
	}

	return validCodes[strings.ToLower(lang)]
}

// validateCountryCode validates ISO 3166-1 alpha-2 country code
func (hv *HTTPValidator) validateCountryCode(fl validator.FieldLevel) bool {
	country := fl.Field().String()
	if len(country) != 2 {
		return false
	}

	// Common country codes (subset for brevity)
	validCodes := map[string]bool{
		"US": true, "CA": true, "MX": true, "BR": true, "AR": true,
		"GB": true, "FR": true, "DE": true, "IT": true, "ES": true,
		"PT": true, "NL": true, "BE": true, "CH": true, "AT": true,
		"SE": true, "NO": true, "DK": true, "FI": true, "IS": true,
		"IE": true, "PL": true, "CZ": true, "SK": true, "HU": true,
		"RO": true, "BG": true, "HR": true, "SI": true, "EE": true,
		"LV": true, "LT": true, "GR": true, "CY": true, "MT": true,
		"RU": true, "UA": true, "BY": true, "MD": true, "GE": true,
		"AM": true, "AZ": true, "KZ": true, "UZ": true, "KG": true,
		"TJ": true, "TM": true, "MN": true, "CN": true, "JP": true,
		"KR": true, "KP": true, "TW": true, "HK": true, "MO": true,
		"IN": true, "PK": true, "BD": true, "LK": true, "NP": true,
		"BT": true, "MV": true, "AF": true, "IR": true, "IQ": true,
		"SY": true, "LB": true, "JO": true, "IL": true, "PS": true,
		"SA": true, "AE": true, "QA": true, "BH": true, "KW": true,
		"OM": true, "YE": true, "EG": true, "LY": true, "TN": true,
		"DZ": true, "MA": true, "SD": true, "ET": true, "KE": true,
		"UG": true, "TZ": true, "RW": true, "BI": true, "DJ": true,
		"SO": true, "ER": true, "SS": true, "CF": true, "TD": true,
		"CM": true, "NG": true, "NE": true, "BF": true, "ML": true,
		"SN": true, "MR": true, "GW": true, "GN": true, "SL": true,
		"LR": true, "CI": true, "GH": true, "TG": true, "BJ": true,
		"GA": true, "GQ": true, "ST": true, "AO": true, "ZM": true,
		"ZW": true, "BW": true, "NA": true, "ZA": true, "LS": true,
		"SZ": true, "MZ": true, "MW": true, "MG": true, "MU": true,
		"SC": true, "KM": true, "AU": true, "NZ": true, "PG": true,
		"FJ": true, "SB": true, "VU": true, "NC": true, "PF": true,
		"WS": true, "TO": true, "TV": true, "NR": true, "KI": true,
		"MH": true, "FM": true, "PW": true, "GU": true, "MP": true,
		"AS": true, "VI": true, "PR": true, "DO": true, "HT": true,
		"JM": true, "CU": true, "BS": true, "BB": true, "TT": true,
		"GY": true, "SR": true, "UY": true, "PY": true, "BO": true,
		"PE": true, "EC": true, "CO": true, "VE": true, "CL": true,
		"FK": true, "GS": true, "SH": true, "AC": true, "TA": true,
	}

	return validCodes[strings.ToUpper(country)]
}

// validateCurrencyCode validates ISO 4217 currency code
func (hv *HTTPValidator) validateCurrencyCode(fl validator.FieldLevel) bool {
	currency := fl.Field().String()
	if len(currency) != 3 {
		return false
	}

	// Common currency codes
	validCodes := map[string]bool{
		"USD": true, "EUR": true, "GBP": true, "JPY": true, "CHF": true,
		"CAD": true, "AUD": true, "NZD": true, "SEK": true, "NOK": true,
		"DKK": true, "PLN": true, "CZK": true, "HUF": true, "RON": true,
		"BGN": true, "HRK": true, "RUB": true, "UAH": true, "TRY": true,
		"CNY": true, "KRW": true, "INR": true, "SGD": true, "HKD": true,
		"THB": true, "MYR": true, "IDR": true, "PHP": true, "VND": true,
		"BRL": true, "ARS": true, "CLP": true, "COP": true, "PEN": true,
		"MXN": true, "ZAR": true, "EGP": true, "NGN": true, "KES": true,
		"GHS": true, "MAD": true, "TND": true, "DZD": true, "LYD": true,
		"SAR": true, "AED": true, "QAR": true, "BHD": true, "KWD": true,
		"OMR": true, "JOD": true, "ILS": true, "LBP": true, "SYP": true,
		"IQD": true, "IRR": true, "AFN": true, "PKR": true, "BDT": true,
		"LKR": true, "NPR": true, "BTN": true, "MVR": true, "MMK": true,
		"LAK": true, "KHR": true, "BND": true, "TWD": true, "MOP": true,
		"KZT": true, "UZS": true, "KGS": true, "TJS": true, "TMT": true,
		"MNT": true, "KPW": true, "GEL": true, "AMD": true, "AZN": true,
		"BYN": true, "MDL": true, "ALL": true, "MKD": true, "RSD": true,
		"BAM": true, "ISK": true, "FJD": true, "TOP": true,
		"WST": true, "VUV": true, "SBD": true, "PGK": true, "XPF": true,
	}

	return validCodes[strings.ToUpper(currency)]
}

// validateSemVer validates semantic version format
func (hv *HTTPValidator) validateSemVer(fl validator.FieldLevel) bool {
	version := fl.Field().String()
	if version == "" {
		return false
	}

	// Semantic version: MAJOR.MINOR.PATCH[-PRERELEASE][+BUILD]
	regex := regexp.MustCompile(`^(0|[1-9]\d*)\.(0|[1-9]\d*)\.(0|[1-9]\d*)(?:-((?:0|[1-9]\d*|\d*[a-zA-Z-][0-9a-zA-Z-]*)(?:\.(?:0|[1-9]\d*|\d*[a-zA-Z-][0-9a-zA-Z-]*))*))?(?:\+([0-9a-zA-Z-]+(?:\.[0-9a-zA-Z-]+)*))?$`)
	return regex.MatchString(version)
}

// validateBase64 validates base64 encoding
func (hv *HTTPValidator) validateBase64(fl validator.FieldLevel) bool {
	data := fl.Field().String()
	if data == "" {
		return false
	}

	return IsValidBase64(data)
}

// validateJSON validates JSON format
func (hv *HTTPValidator) validateJSON(fl validator.FieldLevel) bool {
	jsonStr := fl.Field().String()
	if jsonStr == "" {
		return false
	}

	return IsValidJSON(jsonStr)
}

// validateUUIDv4 validates UUID v4 format
func (hv *HTTPValidator) validateUUIDv4(fl validator.FieldLevel) bool {
	uuidStr := fl.Field().String()
	if uuidStr == "" {
		return false
	}

	parsedUUID, err := uuid.Parse(uuidStr)
	if err != nil {
		return false
	}

	// Check if it's version 4
	return parsedUUID.Version() == 4
}

// validateIPAddress validates IP address (IPv4 or IPv6)
func (hv *HTTPValidator) validateIPAddress(fl validator.FieldLevel) bool {
	ip := fl.Field().String()
	if ip == "" {
		return false
	}

	return IsValidIPAddress(ip)
}

// validateDomain validates domain name format
func (hv *HTTPValidator) validateDomain(fl validator.FieldLevel) bool {
	domain := fl.Field().String()
	if domain == "" {
		return false
	}

	// Basic domain validation
	regex := regexp.MustCompile(`^[a-zA-Z0-9]([a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?(\.([a-zA-Z0-9]([a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?))*$`)
	return regex.MatchString(domain) && len(domain) <= 253
}

// validateFileExtension validates file extension
func (hv *HTTPValidator) validateFileExtension(fl validator.FieldLevel) bool {
	ext := fl.Field().String()
	if ext == "" {
		return false
	}

	// File extension should start with a dot and contain only alphanumeric characters
	regex := regexp.MustCompile(`^\.[a-zA-Z0-9]+$`)
	return regex.MatchString(ext)
}

// validateMimeType validates MIME type format
func (hv *HTTPValidator) validateMimeType(fl validator.FieldLevel) bool {
	mimeType := fl.Field().String()
	if mimeType == "" {
		return false
	}

	// MIME type: type/subtype
	regex := regexp.MustCompile(`^[a-zA-Z][a-zA-Z0-9][a-zA-Z0-9!#$&\-\^]*\/[a-zA-Z0-9][a-zA-Z0-9!#$&\-\^]*$`)
	return regex.MatchString(mimeType)
}

// validateCreditCard validates credit card number using Luhn algorithm
func (hv *HTTPValidator) validateCreditCard(fl validator.FieldLevel) bool {
	cardNumber := fl.Field().String()
	if cardNumber == "" {
		return false
	}

	return IsValidCreditCard(cardNumber)
}

// validateIBAN validates International Bank Account Number
func (hv *HTTPValidator) validateIBAN(fl validator.FieldLevel) bool {
	iban := fl.Field().String()
	if len(iban) < 15 || len(iban) > 34 {
		return false
	}

	// Basic IBAN format check
	regex := regexp.MustCompile(`^[A-Z]{2}[0-9]{2}[A-Z0-9]+$`)
	if !regex.MatchString(strings.ToUpper(iban)) {
		return false
	}

	// IBAN checksum validation would require more complex logic
	// This is a simplified version
	return true
}

// validateBIC validates Bank Identifier Code (SWIFT code)
func (hv *HTTPValidator) validateBIC(fl validator.FieldLevel) bool {
	bic := fl.Field().String()
	if len(bic) != 8 && len(bic) != 11 {
		return false
	}

	// BIC format: 4 letters (bank code) + 2 letters (country code) + 2 alphanumeric (location) + optional 3 alphanumeric (branch)
	regex := regexp.MustCompile(`^[A-Z]{4}[A-Z]{2}[A-Z0-9]{2}([A-Z0-9]{3})?$`)
	return regex.MatchString(strings.ToUpper(bic))
}

// validateLocale validates locale format (language-country like en-US, id-ID)
func (hv *HTTPValidator) validateLocale(fl validator.FieldLevel) bool {
	locale := fl.Field().String()
	if locale == "" {
		return true // Allow empty for optional fields
	}

	// Locale format: 2-letter language code + hyphen + 2-letter country code
	// Examples: en-US, id-ID, fr-FR, de-DE, ja-JP, zh-CN
	regex := regexp.MustCompile(`^[a-z]{2}-[A-Z]{2}$`)
	return regex.MatchString(locale)
}

// Helper functions

// convertValidationError converts go-playground validation error to domain validation error
func (hv *HTTPValidator) convertValidationError(fieldError validator.FieldError) errors.ValidationFieldError {
	field := fieldError.Field()
	value := fieldError.Value()
	tag := fieldError.Tag()
	param := fieldError.Param()

	// Create constraint based on validation tag
	constraint := errors.ValidationConstraint{
		Field:   field,
		Value:   value,
		Message: hv.getErrorMessage(tag, field, param, value),
		Code:    hv.getErrorCode(tag),
	}

	// Set constraint type based on tag
	switch tag {
	case "required":
		constraint.Type = errors.ValidationTypeRequired
	case "email", "url", "uuid", "uuid4", "jwt", "e164", "json":
		constraint.Type = errors.ValidationTypeFormat
	case "min", "max", "len", "gte", "lte", "gt", "lt":
		constraint.Type = errors.ValidationTypeLength
	case "oneof", "eq", "ne":
		constraint.Type = errors.ValidationTypeRange
	case "alphanum", "alpha", "numeric", "username", "slug", "password":
		constraint.Type = errors.ValidationTypePattern
	default:
		constraint.Type = errors.ValidationTypeCustom
	}

	// Set expected value for certain constraints
	if param != "" {
		if tag == "min" || tag == "max" || tag == "len" {
			if val, err := strconv.Atoi(param); err == nil {
				constraint.Expected = val
			}
		} else {
			constraint.Expected = param
		}
	}

	return errors.ValidationFieldError{
		Field:       field,
		Value:       value,
		Constraints: []errors.ValidationConstraint{constraint},
		Message:     constraint.Message,
	}
}

// getErrorMessage returns a user-friendly error message for validation tags
func (hv *HTTPValidator) getErrorMessage(tag, field, param string, value interface{}) string {
	switch tag {
	case "required":
		return fmt.Sprintf("%s is required", field)
	case "email":
		return fmt.Sprintf("%s must be a valid email address", field)
	case "url":
		return fmt.Sprintf("%s must be a valid URL", field)
	case "uuid", "uuid4":
		return fmt.Sprintf("%s must be a valid UUID", field)
	case "jwt":
		return fmt.Sprintf("%s must be a valid JWT token", field)
	case "e164":
		return fmt.Sprintf("%s must be a valid phone number in E.164 format", field)
	case "min":
		return fmt.Sprintf("%s must be at least %s characters long", field, param)
	case "max":
		return fmt.Sprintf("%s must be no more than %s characters long", field, param)
	case "len":
		return fmt.Sprintf("%s must be exactly %s characters long", field, param)
	case "gte":
		return fmt.Sprintf("%s must be greater than or equal to %s", field, param)
	case "lte":
		return fmt.Sprintf("%s must be less than or equal to %s", field, param)
	case "gt":
		return fmt.Sprintf("%s must be greater than %s", field, param)
	case "lt":
		return fmt.Sprintf("%s must be less than %s", field, param)
	case "oneof":
		return fmt.Sprintf("%s must be one of: %s", field, param)
	case "eq":
		return fmt.Sprintf("%s must equal %s", field, param)
	case "ne":
		return fmt.Sprintf("%s must not equal %s", field, param)
	case "eqfield":
		return fmt.Sprintf("%s must match %s", field, param)
	case "nefield":
		return fmt.Sprintf("%s must not match %s", field, param)
	case "alphanum":
		return fmt.Sprintf("%s must contain only alphanumeric characters", field)
	case "alpha":
		return fmt.Sprintf("%s must contain only alphabetic characters", field)
	case "numeric":
		return fmt.Sprintf("%s must contain only numeric characters", field)
	case "username":
		return fmt.Sprintf("%s must be a valid username (3-50 characters, alphanumeric, underscore, hyphen)", field)
	case "slug":
		return fmt.Sprintf("%s must be a valid URL slug (lowercase, alphanumeric, hyphen)", field)
	case "password":
		return fmt.Sprintf("%s must be a strong password (8+ characters, uppercase, lowercase, digit, special character)", field)
	case "hexcolor":
		return fmt.Sprintf("%s must be a valid hex color code", field)
	case "timezone":
		return fmt.Sprintf("%s must be a valid timezone identifier", field)
	case "langcode":
		return fmt.Sprintf("%s must be a valid ISO 639-1 language code", field)
	case "countrycode":
		return fmt.Sprintf("%s must be a valid ISO 3166-1 alpha-2 country code", field)
	case "currencycode":
		return fmt.Sprintf("%s must be a valid ISO 4217 currency code", field)
	case "semver":
		return fmt.Sprintf("%s must be a valid semantic version", field)
	case "base64":
		return fmt.Sprintf("%s must be valid base64 encoded data", field)
	case "json":
		return fmt.Sprintf("%s must be valid JSON", field)
	case "ipaddr":
		return fmt.Sprintf("%s must be a valid IP address", field)
	case "domain":
		return fmt.Sprintf("%s must be a valid domain name", field)
	case "fileext":
		return fmt.Sprintf("%s must be a valid file extension", field)
	case "mimetype":
		return fmt.Sprintf("%s must be a valid MIME type", field)
	case "creditcard":
		return fmt.Sprintf("%s must be a valid credit card number", field)
	case "iban":
		return fmt.Sprintf("%s must be a valid IBAN", field)
	case "bic":
		return fmt.Sprintf("%s must be a valid BIC/SWIFT code", field)
	case "locale":
		return fmt.Sprintf("%s must be a valid locale format (e.g., en-US, id-ID)", field)
	default:
		return fmt.Sprintf("%s is invalid", field)
	}
}

// getErrorCode returns an error code for validation tags
func (hv *HTTPValidator) getErrorCode(tag string) string {
	switch tag {
	case "required":
		return "FIELD_REQUIRED"
	case "email":
		return "FIELD_INVALID_EMAIL"
	case "url":
		return "FIELD_INVALID_URL"
	case "uuid", "uuid4":
		return "FIELD_INVALID_UUID"
	case "jwt":
		return "FIELD_INVALID_JWT"
	case "e164":
		return "FIELD_INVALID_PHONE"
	case "min":
		return "FIELD_TOO_SHORT"
	case "max":
		return "FIELD_TOO_LONG"
	case "len":
		return "FIELD_INVALID_LENGTH"
	case "gte":
		return "FIELD_TOO_SMALL"
	case "lte":
		return "FIELD_TOO_LARGE"
	case "gt":
		return "FIELD_TOO_SMALL"
	case "lt":
		return "FIELD_TOO_LARGE"
	case "oneof":
		return "FIELD_INVALID_CHOICE"
	case "eq":
		return "FIELD_NOT_EQUAL"
	case "ne":
		return "FIELD_EQUAL"
	case "eqfield":
		return "FIELD_NOT_MATCHING"
	case "nefield":
		return "FIELD_MATCHING"
	case "alphanum":
		return "FIELD_NOT_ALPHANUMERIC"
	case "alpha":
		return "FIELD_NOT_ALPHABETIC"
	case "numeric":
		return "FIELD_NOT_NUMERIC"
	case "username":
		return "FIELD_INVALID_USERNAME"
	case "slug":
		return "FIELD_INVALID_SLUG"
	case "password":
		return "FIELD_WEAK_PASSWORD"
	case "hexcolor":
		return "FIELD_INVALID_COLOR"
	case "timezone":
		return "FIELD_INVALID_TIMEZONE"
	case "langcode":
		return "FIELD_INVALID_LANGUAGE"
	case "countrycode":
		return "FIELD_INVALID_COUNTRY"
	case "currencycode":
		return "FIELD_INVALID_CURRENCY"
	case "semver":
		return "FIELD_INVALID_VERSION"
	case "base64":
		return "FIELD_INVALID_BASE64"
	case "json":
		return "FIELD_INVALID_JSON"
	case "ipaddr":
		return "FIELD_INVALID_IP"
	case "domain":
		return "FIELD_INVALID_DOMAIN"
	case "fileext":
		return "FIELD_INVALID_EXTENSION"
	case "mimetype":
		return "FIELD_INVALID_MIMETYPE"
	case "creditcard":
		return "FIELD_INVALID_CREDITCARD"
	case "iban":
		return "FIELD_INVALID_IBAN"
	case "bic":
		return "FIELD_INVALID_BIC"
	case "locale":
		return "FIELD_INVALID_LOCALE"
	default:
		return "FIELD_INVALID"
	}
}

// countStructFields counts the number of fields in a struct recursively
func (hv *HTTPValidator) countStructFields(s interface{}) int {
	v := reflect.ValueOf(s)
	if v.Kind() == reflect.Ptr {
		v = v.Elem()
	}

	if v.Kind() != reflect.Struct {
		return 0
	}

	count := 0
	for i := 0; i < v.NumField(); i++ {
		field := v.Type().Field(i)
		// Skip unexported fields
		if !field.IsExported() {
			continue
		}

		// Skip fields with json:"-" tag
		if jsonTag := field.Tag.Get("json"); jsonTag == "-" {
			continue
		}

		count++

		// Recursively count nested struct fields
		fieldValue := v.Field(i)
		if fieldValue.Kind() == reflect.Struct {
			count += hv.countStructFields(fieldValue.Interface())
		} else if fieldValue.Kind() == reflect.Ptr && !fieldValue.IsNil() && fieldValue.Elem().Kind() == reflect.Struct {
			count += hv.countStructFields(fieldValue.Elem().Interface())
		}
	}

	return count
}

// GetValidator returns the underlying go-playground validator instance
func (hv *HTTPValidator) GetValidator() *validator.Validate {
	return hv.validator
}

// IsValidEmail validates email using net/mail package
func IsValidEmail(email string) bool {
	_, err := mail.ParseAddress(email)
	return err == nil
}

// IsValidJSON validates JSON format
func IsValidJSON(jsonStr string) bool {
	var js interface{}
	return json.Unmarshal([]byte(jsonStr), &js) == nil
}

// IsValidIPAddress validates IP address (IPv4 or IPv6)
func IsValidIPAddress(ip string) bool {
	return net.ParseIP(ip) != nil
}

// IsValidCreditCard validates credit card number using Luhn algorithm
func IsValidCreditCard(cardNumber string) bool {
	// Remove spaces and hyphens
	cardNumber = strings.ReplaceAll(cardNumber, " ", "")
	cardNumber = strings.ReplaceAll(cardNumber, "-", "")

	// Check if all characters are digits
	for _, char := range cardNumber {
		if !unicode.IsDigit(char) {
			return false
		}
	}

	// Apply Luhn algorithm
	sum := 0
	alternate := false

	for i := len(cardNumber) - 1; i >= 0; i-- {
		digit := int(cardNumber[i] - '0')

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

// IsValidBase64 validates base64 encoding
func IsValidBase64(data string) bool {
	_, err := base64.StdEncoding.DecodeString(data)
	return err == nil
}
