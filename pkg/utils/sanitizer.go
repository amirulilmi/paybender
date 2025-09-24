package utils

import (
	"html"
	"net/url"
	"regexp"
	"strings"
	"unicode"
)

// Sanitizer provides input sanitization functions
type Sanitizer struct {
	allowedTags map[string]bool
	allowedAttrs map[string]bool
}

// NewSanitizer creates a new sanitizer instance
func NewSanitizer() *Sanitizer {
	return &Sanitizer{
		allowedTags: map[string]bool{
			"p": true, "br": true, "strong": true, "em": true,
			"u": true, "i": true, "b": true, "span": true,
			"div": true, "h1": true, "h2": true, "h3": true,
			"h4": true, "h5": true, "h6": true, "ul": true,
			"ol": true, "li": true, "a": true, "img": true,
		},
		allowedAttrs: map[string]bool{
			"href": true, "src": true, "alt": true, "title": true,
			"class": true, "id": true, "style": true,
		},
	}
}

// SetAllowedTags sets the allowed HTML tags
func (s *Sanitizer) SetAllowedTags(tags []string) {
	s.allowedTags = make(map[string]bool)
	for _, tag := range tags {
		s.allowedTags[strings.ToLower(tag)] = true
	}
}

// SetAllowedAttributes sets the allowed HTML attributes
func (s *Sanitizer) SetAllowedAttributes(attrs []string) {
	s.allowedAttrs = make(map[string]bool)
	for _, attr := range attrs {
		s.allowedAttrs[strings.ToLower(attr)] = true
	}
}

// HTML sanitizes HTML content by removing dangerous tags and attributes
func (s *Sanitizer) HTML(input string) string {
	if input == "" {
		return ""
	}
	
	// Remove script tags and their content
	scriptRegex := regexp.MustCompile(`(?i)<script[^>]*>.*?</script>`)
	input = scriptRegex.ReplaceAllString(input, "")
	
	// Remove style tags and their content
	styleRegex := regexp.MustCompile(`(?i)<style[^>]*>.*?</style>`)
	input = styleRegex.ReplaceAllString(input, "")
	
	// Remove dangerous event handlers
	eventRegex := regexp.MustCompile(`(?i)\s*on\w+\s*=\s*["'][^"']*["']`)
	input = eventRegex.ReplaceAllString(input, "")
	
	// Remove javascript: URLs
	javascriptRegex := regexp.MustCompile(`(?i)javascript:\s*[^"'\s]*`)
	input = javascriptRegex.ReplaceAllString(input, "")
	
	// Remove data: URLs (except safe image formats)
	dataRegex := regexp.MustCompile(`(?i)data:(?!image/(png|jpg|jpeg|gif|svg\+xml))[^"'\s]*`)
	input = dataRegex.ReplaceAllString(input, "")
	
	return input
}

// XSS sanitizes input to prevent XSS attacks
func (s *Sanitizer) XSS(input string) string {
	if input == "" {
		return ""
	}
	
	// HTML encode dangerous characters
	input = html.EscapeString(input)
	
	// Remove null bytes
	input = strings.ReplaceAll(input, "\x00", "")
	
	// Remove control characters except tab, newline, and carriage return
	var result strings.Builder
	for _, r := range input {
		if r == '\t' || r == '\n' || r == '\r' || !unicode.IsControl(r) {
			result.WriteRune(r)
		}
	}
	
	return result.String()
}

// SQL sanitizes input to prevent SQL injection
func (s *Sanitizer) SQL(input string) string {
	if input == "" {
		return ""
	}
	
	// Remove dangerous SQL keywords and characters
	dangerousPatterns := []string{
		`(?i)\b(union|select|insert|update|delete|drop|create|alter|exec|execute|sp_|xp_)\b`,
		`(?i)\b(or|and)\s+\d+\s*=\s*\d+`,
		`(?i)\b(or|and)\s+["']\w+["']\s*=\s*["']\w+["']`,
		`["'];`,
		`--`,
		`/\*.*?\*/`,
	}
	
	for _, pattern := range dangerousPatterns {
		regex := regexp.MustCompile(pattern)
		input = regex.ReplaceAllString(input, "")
	}
	
	// Escape single quotes
	input = strings.ReplaceAll(input, "'", "''")
	
	return input
}

// Email sanitizes email addresses
func (s *Sanitizer) Email(input string) string {
	if input == "" {
		return ""
	}
	
	// Convert to lowercase
	input = strings.ToLower(input)
	
	// Remove whitespace
	input = strings.TrimSpace(input)
	
	// Remove dangerous characters
	dangerousChars := []string{"<", ">", "'", "\"", "&", "\n", "\r", "\t"}
	for _, char := range dangerousChars {
		input = strings.ReplaceAll(input, char, "")
	}
	
	return input
}

// Phone sanitizes phone numbers
func (s *Sanitizer) Phone(input string) string {
	if input == "" {
		return ""
	}
	
	// Remove all non-digit characters except + at the beginning
	var result strings.Builder
	for i, r := range input {
		if unicode.IsDigit(r) {
			result.WriteRune(r)
		} else if r == '+' && i == 0 {
			result.WriteRune(r)
		}
	}
	
	return result.String()
}

// URL sanitizes URLs
func (s *Sanitizer) URL(input string) string {
	if input == "" {
		return ""
	}
	
	// Parse and validate URL
	u, err := url.Parse(input)
	if err != nil {
		return ""
	}
	
	// Only allow http and https schemes
	if u.Scheme != "http" && u.Scheme != "https" {
		return ""
	}
	
	// Remove dangerous characters from query parameters
	if u.RawQuery != "" {
		values, err := url.ParseQuery(u.RawQuery)
		if err != nil {
			u.RawQuery = ""
		} else {
			for key, vals := range values {
				for i, val := range vals {
					vals[i] = s.XSS(val)
				}
				values[key] = vals
			}
			u.RawQuery = values.Encode()
		}
	}
	
	return u.String()
}

// Filename sanitizes filenames
func (s *Sanitizer) Filename(input string) string {
	if input == "" {
		return ""
	}
	
	// Remove path separators and dangerous characters
	dangerousChars := []string{"/", "\\", ":", "*", "?", "\"", "<", ">", "|", "\n", "\r", "\t"}
	for _, char := range dangerousChars {
		input = strings.ReplaceAll(input, char, "")
	}
	
	// Remove leading/trailing dots and spaces
	input = strings.Trim(input, ". ")
	
	// Limit length
	if len(input) > 255 {
		input = input[:255]
	}
	
	// Ensure it's not empty after sanitization
	if input == "" {
		input = "sanitized_file"
	}
	
	return input
}

// AlphaNumeric keeps only alphanumeric characters
func (s *Sanitizer) AlphaNumeric(input string) string {
	if input == "" {
		return ""
	}
	
	var result strings.Builder
	for _, r := range input {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			result.WriteRune(r)
		}
	}
	
	return result.String()
}

// AlphaNumericSpace keeps only alphanumeric characters and spaces
func (s *Sanitizer) AlphaNumericSpace(input string) string {
	if input == "" {
		return ""
	}
	
	var result strings.Builder
	for _, r := range input {
		if unicode.IsLetter(r) || unicode.IsDigit(r) || unicode.IsSpace(r) {
			result.WriteRune(r)
		}
	}
	
	// Clean up multiple spaces
	spaceRegex := regexp.MustCompile(`\s+`)
	result_str := spaceRegex.ReplaceAllString(result.String(), " ")
	
	return strings.TrimSpace(result_str)
}

// Numeric keeps only numeric characters
func (s *Sanitizer) Numeric(input string) string {
	if input == "" {
		return ""
	}
	
	var result strings.Builder
	for _, r := range input {
		if unicode.IsDigit(r) {
			result.WriteRune(r)
		}
	}
	
	return result.String()
}

// Float keeps only numeric characters and decimal point
func (s *Sanitizer) Float(input string) string {
	if input == "" {
		return ""
	}
	
	var result strings.Builder
	decimalFound := false
	
	for i, r := range input {
		if unicode.IsDigit(r) {
			result.WriteRune(r)
		} else if r == '.' && !decimalFound {
			decimalFound = true
			result.WriteRune(r)
		} else if r == '-' && i == 0 {
			result.WriteRune(r)
		}
	}
	
	return result.String()
}

// StripTags removes all HTML tags
func (s *Sanitizer) StripTags(input string) string {
	if input == "" {
		return ""
	}
	
	// Remove HTML tags
	tagRegex := regexp.MustCompile(`<[^>]*>`)
	input = tagRegex.ReplaceAllString(input, "")
	
	// Decode HTML entities
	input = html.UnescapeString(input)
	
	return input
}

// Whitespace normalizes whitespace characters
func (s *Sanitizer) Whitespace(input string) string {
	if input == "" {
		return ""
	}
	
	// Replace multiple whitespace with single space
	whitespaceRegex := regexp.MustCompile(`\s+`)
	input = whitespaceRegex.ReplaceAllString(input, " ")
	
	// Trim leading and trailing whitespace
	return strings.TrimSpace(input)
}

// RemoveNullBytes removes null bytes from input
func (s *Sanitizer) RemoveNullBytes(input string) string {
	return strings.ReplaceAll(input, "\x00", "")
}

// RemoveControlChars removes control characters except tab, newline, and carriage return
func (s *Sanitizer) RemoveControlChars(input string) string {
	if input == "" {
		return ""
	}
	
	var result strings.Builder
	for _, r := range input {
		if r == '\t' || r == '\n' || r == '\r' || !unicode.IsControl(r) {
			result.WriteRune(r)
		}
	}
	
	return result.String()
}

// Truncate truncates string to specified length
func (s *Sanitizer) Truncate(input string, maxLength int) string {
	if input == "" || maxLength <= 0 {
		return ""
	}
	
	runes := []rune(input)
	if len(runes) <= maxLength {
		return input
	}
	
	return string(runes[:maxLength])
}

// TruncateWords truncates string to specified number of words
func (s *Sanitizer) TruncateWords(input string, maxWords int) string {
	if input == "" || maxWords <= 0 {
		return ""
	}
	
	words := strings.Fields(input)
	if len(words) <= maxWords {
		return input
	}
	
	return strings.Join(words[:maxWords], " ")
}

// Static sanitization functions

// SanitizeHTML sanitizes HTML content using default settings
func SanitizeHTML(input string) string {
	sanitizer := NewSanitizer()
	return sanitizer.HTML(input)
}

// SanitizeXSS sanitizes input to prevent XSS attacks
func SanitizeXSS(input string) string {
	sanitizer := NewSanitizer()
	return sanitizer.XSS(input)
}

// SanitizeSQL sanitizes input to prevent SQL injection
func SanitizeSQL(input string) string {
	sanitizer := NewSanitizer()
	return sanitizer.SQL(input)
}

// SanitizeEmail sanitizes email addresses
func SanitizeEmail(input string) string {
	sanitizer := NewSanitizer()
	return sanitizer.Email(input)
}

// SanitizePhone sanitizes phone numbers
func SanitizePhone(input string) string {
	sanitizer := NewSanitizer()
	return sanitizer.Phone(input)
}

// SanitizeURL sanitizes URLs
func SanitizeURL(input string) string {
	sanitizer := NewSanitizer()
	return sanitizer.URL(input)
}

// SanitizeFilename sanitizes filenames
func SanitizeFilename(input string) string {
	sanitizer := NewSanitizer()
	return sanitizer.Filename(input)
}

// SanitizeAlphaNumeric keeps only alphanumeric characters
func SanitizeAlphaNumeric(input string) string {
	sanitizer := NewSanitizer()
	return sanitizer.AlphaNumeric(input)
}

// SanitizeNumeric keeps only numeric characters
func SanitizeNumeric(input string) string {
	sanitizer := NewSanitizer()
	return sanitizer.Numeric(input)
}

// StripHTMLTags removes all HTML tags
func StripHTMLTags(input string) string {
	sanitizer := NewSanitizer()
	return sanitizer.StripTags(input)
}

// NormalizeWhitespace normalizes whitespace characters
func NormalizeWhitespace(input string) string {
	sanitizer := NewSanitizer()
	return sanitizer.Whitespace(input)
}

// CleanString performs comprehensive string cleaning
func CleanString(input string) string {
	sanitizer := NewSanitizer()
	
	// Remove null bytes and control characters
	input = sanitizer.RemoveNullBytes(input)
	input = sanitizer.RemoveControlChars(input)
	
	// Normalize whitespace
	input = sanitizer.Whitespace(input)
	
	// Basic XSS protection
	input = sanitizer.XSS(input)
	
	return input
}

// SecureInput performs comprehensive input sanitization for user input
func SecureInput(input string, maxLength int) string {
	sanitizer := NewSanitizer()
	
	// Remove dangerous content
	input = sanitizer.RemoveNullBytes(input)
	input = sanitizer.RemoveControlChars(input)
	input = sanitizer.XSS(input)
	
	// Normalize whitespace
	input = sanitizer.Whitespace(input)
	
	// Truncate if necessary
	if maxLength > 0 {
		input = sanitizer.Truncate(input, maxLength)
	}
	
	return input
}