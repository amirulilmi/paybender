package valueobject

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"net/mail"
	"regexp"
	"strings"
	"time"

	"github.com/google/uuid"
)

// EmailValidationLevel represents the level of email validation
type EmailValidationLevel int

const (
	EmailValidationBasic EmailValidationLevel = iota
	EmailValidationStrict
	EmailValidationEnterprise
)

// EmailStatus represents the status of an email address
type EmailStatus string

const (
	EmailStatusUnverified EmailStatus = "unverified"
	EmailStatusVerified   EmailStatus = "verified"
	EmailStatusBounced    EmailStatus = "bounced"
	EmailStatusBlocked    EmailStatus = "blocked"
	EmailStatusSuppressed EmailStatus = "suppressed"
	EmailStatusInvalid    EmailStatus = "invalid"
)

// EmailType represents the type/category of an email address
type EmailType string

const (
	EmailTypePersonal    EmailType = "personal"
	EmailTypeBusiness    EmailType = "business"
	EmailTypeEducational EmailType = "educational"
	EmailTypeGovernment  EmailType = "government"
	EmailTypeDisposable  EmailType = "disposable"
	EmailTypeRole        EmailType = "role"
	EmailTypeUnknown     EmailType = "unknown"
)

// EmailDomainInfo contains information about the email domain
type EmailDomainInfo struct {
	Domain        string    `json:"domain"`
	TLD           string    `json:"tld"`
	IsDisposable  bool      `json:"is_disposable"`
	IsEducational bool      `json:"is_educational"`
	IsGovernment  bool      `json:"is_government"`
	IsBusiness    bool      `json:"is_business"`
	Provider      string    `json:"provider,omitempty"`
	MXRecords     []string  `json:"mx_records,omitempty"`
	LastChecked   time.Time `json:"last_checked,omitempty"`
}

// EmailMetadata contains additional metadata about the email
type EmailMetadata struct {
	Source         string            `json:"source,omitempty"`
	CollectedAt    time.Time         `json:"collected_at,omitempty"`
	VerifiedAt     *time.Time        `json:"verified_at,omitempty"`
	LastBouncedAt  *time.Time        `json:"last_bounced_at,omitempty"`
	BounceCount    int               `json:"bounce_count"`
	ClickCount     int               `json:"click_count"`
	OpenCount      int               `json:"open_count"`
	UnsubscribedAt *time.Time        `json:"unsubscribed_at,omitempty"`
	Tags           []string          `json:"tags,omitempty"`
	CustomFields   map[string]string `json:"custom_fields,omitempty"`
	RiskScore      *float64          `json:"risk_score,omitempty"`
	QualityScore   *float64          `json:"quality_score,omitempty"`
	Deliverability string            `json:"deliverability,omitempty"`
}

// Email represents an email address value object with validation and metadata
type Email struct {
	address    string
	localPart  string
	domain     string
	status     EmailStatus
	emailType  EmailType
	domainInfo *EmailDomainInfo
	metadata   *EmailMetadata
	normalized string
	hash       string
	createdAt  time.Time
	updatedAt  time.Time
}

// Regular expressions for email validation
var (
	// Basic email regex - RFC 5322 compliant but simplified
	basicEmailRegex = regexp.MustCompile(`^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`)

	// Strict email regex - more restrictive
	strictEmailRegex = regexp.MustCompile(`^[a-zA-Z0-9]([a-zA-Z0-9._-]*[a-zA-Z0-9])?@[a-zA-Z0-9]([a-zA-Z0-9.-]*[a-zA-Z0-9])?\.[a-zA-Z]{2,}$`)

	// Enterprise email regex - very restrictive
	enterpriseEmailRegex = regexp.MustCompile(`^[a-zA-Z0-9]([a-zA-Z0-9._-]{0,62}[a-zA-Z0-9])?@[a-zA-Z0-9]([a-zA-Z0-9.-]{0,251}[a-zA-Z0-9])?\.[a-zA-Z]{2,6}$`)

	// Local part validation
	localPartRegex = regexp.MustCompile(`^[a-zA-Z0-9]([a-zA-Z0-9._-]*[a-zA-Z0-9])?$`)

	// Domain validation
	domainRegex = regexp.MustCompile(`^[a-zA-Z0-9]([a-zA-Z0-9.-]*[a-zA-Z0-9])?\.[a-zA-Z]{2,}$`)

	// Disposable email domains (simplified list)
	disposableDomains = map[string]bool{
		"10minutemail.com":  true,
		"guerrillamail.com": true,
		"mailinator.com":    true,
		"tempmail.org":      true,
		"throwaway.email":   true,
		"temp-mail.org":     true,
		"yopmail.com":       true,
	}

	// Educational domains
	educationalDomains = map[string]bool{
		"edu":    true,
		"ac.uk":  true,
		"edu.au": true,
		"edu.ca": true,
	}

	// Government domains
	governmentDomains = map[string]bool{
		"gov":    true,
		"gov.uk": true,
		"gov.au": true,
		"gov.ca": true,
		"mil":    true,
	}

	// Role-based email prefixes
	roleBasedPrefixes = map[string]bool{
		"admin":         true,
		"administrator": true,
		"info":          true,
		"support":       true,
		"help":          true,
		"sales":         true,
		"marketing":     true,
		"noreply":       true,
		"no-reply":      true,
		"contact":       true,
		"webmaster":     true,
		"postmaster":    true,
		"abuse":         true,
		"security":      true,
		"privacy":       true,
		"legal":         true,
		"billing":       true,
		"accounts":      true,
		"hr":            true,
		"careers":       true,
		"jobs":          true,
	}
)

// NewEmail creates a new Email value object with validation
func NewEmail(address string) (*Email, error) {
	return NewEmailWithValidation(address, EmailValidationBasic)
}

// NewEmailWithValidation creates a new Email value object with specified validation level
func NewEmailWithValidation(address string, level EmailValidationLevel) (*Email, error) {
	if address == "" {
		return nil, fmt.Errorf("email address cannot be empty")
	}

	// Normalize the email address
	normalized := normalizeEmail(address)

	// Validate the email address
	if err := validateEmail(normalized, level); err != nil {
		return nil, fmt.Errorf("invalid email address: %w", err)
	}

	// Parse email components
	localPart, domain, err := parseEmailComponents(normalized)
	if err != nil {
		return nil, fmt.Errorf("failed to parse email components: %w", err)
	}

	// Create domain info
	domainInfo := createDomainInfo(domain)

	// Determine email type
	emailType := determineEmailType(localPart, domain, domainInfo)

	// Generate hash
	hash := generateEmailHash(normalized)

	now := time.Now()

	email := &Email{
		address:    normalized,
		localPart:  localPart,
		domain:     domain,
		status:     EmailStatusUnverified,
		emailType:  emailType,
		domainInfo: domainInfo,
		metadata: &EmailMetadata{
			CollectedAt:  now,
			BounceCount:  0,
			ClickCount:   0,
			OpenCount:    0,
			Tags:         make([]string, 0),
			CustomFields: make(map[string]string),
		},
		normalized: normalized,
		hash:       hash,
		createdAt:  now,
		updatedAt:  now,
	}

	return email, nil
}

// NewEmailFromString creates a new Email from a string (alias for NewEmail)
func NewEmailFromString(address string) (*Email, error) {
	return NewEmail(address)
}

// MustNewEmail creates a new Email value object and panics on error
func MustNewEmail(address string) *Email {
	email, err := NewEmail(address)
	if err != nil {
		panic(fmt.Sprintf("failed to create email: %v", err))
	}
	return email
}

// normalizeEmail normalizes an email address
func normalizeEmail(address string) string {
	// Convert to lowercase
	address = strings.ToLower(strings.TrimSpace(address))

	// Remove dots from Gmail addresses (gmail.com and googlemail.com)
	parts := strings.Split(address, "@")
	if len(parts) == 2 {
		localPart := parts[0]
		domain := parts[1]

		if domain == "gmail.com" || domain == "googlemail.com" {
			// Remove dots and plus addressing
			localPart = strings.ReplaceAll(localPart, ".", "")
			if plusIndex := strings.Index(localPart, "+"); plusIndex != -1 {
				localPart = localPart[:plusIndex]
			}
			// Normalize googlemail.com to gmail.com
			if domain == "googlemail.com" {
				domain = "gmail.com"
			}
			address = localPart + "@" + domain
		}
	}

	return address
}

// validateEmail validates an email address based on the specified level
func validateEmail(address string, level EmailValidationLevel) error {
	if len(address) > 254 {
		return fmt.Errorf("email address too long (max 254 characters)")
	}

	// Use Go's built-in email parser for basic validation
	if _, err := mail.ParseAddress(address); err != nil {
		return fmt.Errorf("invalid email format: %w", err)
	}

	// Apply regex validation based on level
	switch level {
	case EmailValidationBasic:
		if !basicEmailRegex.MatchString(address) {
			return fmt.Errorf("email does not match basic validation pattern")
		}
	case EmailValidationStrict:
		if !strictEmailRegex.MatchString(address) {
			return fmt.Errorf("email does not match strict validation pattern")
		}
	case EmailValidationEnterprise:
		if !enterpriseEmailRegex.MatchString(address) {
			return fmt.Errorf("email does not match enterprise validation pattern")
		}
	}

	// Additional validations
	parts := strings.Split(address, "@")
	if len(parts) != 2 {
		return fmt.Errorf("email must contain exactly one @ symbol")
	}

	localPart := parts[0]
	domain := parts[1]

	// Validate local part
	if len(localPart) == 0 || len(localPart) > 64 {
		return fmt.Errorf("local part must be between 1 and 64 characters")
	}

	// Validate domain
	if len(domain) == 0 || len(domain) > 253 {
		return fmt.Errorf("domain must be between 1 and 253 characters")
	}

	if !domainRegex.MatchString(domain) {
		return fmt.Errorf("invalid domain format")
	}

	// Check for consecutive dots
	if strings.Contains(address, "..") {
		return fmt.Errorf("email cannot contain consecutive dots")
	}

	// Check for leading/trailing dots in local part
	if strings.HasPrefix(localPart, ".") || strings.HasSuffix(localPart, ".") {
		return fmt.Errorf("local part cannot start or end with a dot")
	}

	return nil
}

// parseEmailComponents parses an email address into local part and domain
func parseEmailComponents(address string) (string, string, error) {
	parts := strings.Split(address, "@")
	if len(parts) != 2 {
		return "", "", fmt.Errorf("invalid email format")
	}
	return parts[0], parts[1], nil
}

// createDomainInfo creates domain information for an email domain
func createDomainInfo(domain string) *EmailDomainInfo {
	domainParts := strings.Split(domain, ".")
	tld := ""
	if len(domainParts) > 0 {
		tld = domainParts[len(domainParts)-1]
	}

	return &EmailDomainInfo{
		Domain:        domain,
		TLD:           tld,
		IsDisposable:  isDisposableDomain(domain),
		IsEducational: isEducationalDomain(domain),
		IsGovernment:  isGovernmentDomain(domain),
		IsBusiness:    isBusinessDomain(domain),
		Provider:      getEmailProvider(domain),
		LastChecked:   time.Now(),
	}
}

// determineEmailType determines the type of email address
func determineEmailType(localPart, domain string, domainInfo *EmailDomainInfo) EmailType {
	if domainInfo.IsDisposable {
		return EmailTypeDisposable
	}
	if domainInfo.IsEducational {
		return EmailTypeEducational
	}
	if domainInfo.IsGovernment {
		return EmailTypeGovernment
	}
	if isRoleBasedEmail(localPart) {
		return EmailTypeRole
	}
	if domainInfo.IsBusiness {
		return EmailTypeBusiness
	}
	return EmailTypePersonal
}

// generateEmailHash generates a hash for the email address
func generateEmailHash(address string) string {
	// For simplicity, we'll use a UUID as a hash
	// In production, you might want to use a proper hash function
	return uuid.New().String()
}

// Helper functions for domain classification

func isDisposableDomain(domain string) bool {
	return disposableDomains[domain]
}

func isEducationalDomain(domain string) bool {
	if educationalDomains[domain] {
		return true
	}
	// Check TLD
	parts := strings.Split(domain, ".")
	if len(parts) >= 2 {
		tld := strings.Join(parts[len(parts)-2:], ".")
		return educationalDomains[tld]
	}
	return false
}

func isGovernmentDomain(domain string) bool {
	if governmentDomains[domain] {
		return true
	}
	// Check TLD
	parts := strings.Split(domain, ".")
	if len(parts) >= 2 {
		tld := strings.Join(parts[len(parts)-2:], ".")
		return governmentDomains[tld]
	}
	return false
}

func isBusinessDomain(domain string) bool {
	// Simple heuristic: if it's not personal, educational, government, or disposable,
	// and it's not a common personal email provider, consider it business
	personalProviders := map[string]bool{
		"gmail.com":      true,
		"yahoo.com":      true,
		"hotmail.com":    true,
		"outlook.com":    true,
		"aol.com":        true,
		"icloud.com":     true,
		"protonmail.com": true,
	}
	return !personalProviders[domain] && !isDisposableDomain(domain) && !isEducationalDomain(domain) && !isGovernmentDomain(domain)
}

func isRoleBasedEmail(localPart string) bool {
	return roleBasedPrefixes[localPart]
}

func getEmailProvider(domain string) string {
	providers := map[string]string{
		"gmail.com":      "Google",
		"googlemail.com": "Google",
		"yahoo.com":      "Yahoo",
		"hotmail.com":    "Microsoft",
		"outlook.com":    "Microsoft",
		"live.com":       "Microsoft",
		"msn.com":        "Microsoft",
		"aol.com":        "AOL",
		"icloud.com":     "Apple",
		"me.com":         "Apple",
		"mac.com":        "Apple",
		"protonmail.com": "ProtonMail",
		"tutanota.com":   "Tutanota",
	}
	return providers[domain]
}

// Getter methods

// String returns the email address as a string
func (e *Email) String() string {
	return e.address
}

// Address returns the email address
func (e *Email) Address() string {
	return e.address
}

// LocalPart returns the local part of the email address
func (e *Email) LocalPart() string {
	return e.localPart
}

// Domain returns the domain part of the email address
func (e *Email) Domain() string {
	return e.domain
}

// Status returns the email status
func (e *Email) Status() EmailStatus {
	return e.status
}

// Type returns the email type
func (e *Email) Type() EmailType {
	return e.emailType
}

// DomainInfo returns the domain information
func (e *Email) DomainInfo() *EmailDomainInfo {
	return e.domainInfo
}

// Metadata returns the email metadata
func (e *Email) Metadata() *EmailMetadata {
	return e.metadata
}

// Normalized returns the normalized email address
func (e *Email) Normalized() string {
	return e.normalized
}

// Hash returns the email hash
func (e *Email) Hash() string {
	return e.hash
}

// CreatedAt returns the creation timestamp
func (e *Email) CreatedAt() time.Time {
	return e.createdAt
}

// UpdatedAt returns the last update timestamp
func (e *Email) UpdatedAt() time.Time {
	return e.updatedAt
}

// Status management methods

// SetStatus sets the email status
func (e *Email) SetStatus(status EmailStatus) {
	e.status = status
	e.updatedAt = time.Now()

	// Update metadata based on status
	switch status {
	case EmailStatusVerified:
		now := time.Now()
		e.metadata.VerifiedAt = &now
	case EmailStatusBounced:
		now := time.Now()
		e.metadata.LastBouncedAt = &now
		e.metadata.BounceCount++
	}
}

// MarkAsVerified marks the email as verified
func (e *Email) MarkAsVerified() {
	e.SetStatus(EmailStatusVerified)
}

// MarkAsBounced marks the email as bounced
func (e *Email) MarkAsBounced() {
	e.SetStatus(EmailStatusBounced)
}

// MarkAsBlocked marks the email as blocked
func (e *Email) MarkAsBlocked() {
	e.SetStatus(EmailStatusBlocked)
}

// MarkAsSuppressed marks the email as suppressed
func (e *Email) MarkAsSuppressed() {
	e.SetStatus(EmailStatusSuppressed)
}

// MarkAsInvalid marks the email as invalid
func (e *Email) MarkAsInvalid() {
	e.SetStatus(EmailStatusInvalid)
}

// Validation methods

// IsValid checks if the email is in a valid state
func (e *Email) IsValid() bool {
	return e.status != EmailStatusInvalid && e.status != EmailStatusBlocked
}

// IsVerified checks if the email is verified
func (e *Email) IsVerified() bool {
	return e.status == EmailStatusVerified
}

// IsDeliverable checks if the email is deliverable
func (e *Email) IsDeliverable() bool {
	return e.status == EmailStatusVerified || e.status == EmailStatusUnverified
}

// IsBounced checks if the email has bounced
func (e *Email) IsBounced() bool {
	return e.status == EmailStatusBounced
}

// IsBlocked checks if the email is blocked
func (e *Email) IsBlocked() bool {
	return e.status == EmailStatusBlocked
}

// IsSuppressed checks if the email is suppressed
func (e *Email) IsSuppressed() bool {
	return e.status == EmailStatusSuppressed
}

// IsDisposable checks if the email is from a disposable domain
func (e *Email) IsDisposable() bool {
	return e.emailType == EmailTypeDisposable || (e.domainInfo != nil && e.domainInfo.IsDisposable)
}

// IsRoleBased checks if the email is role-based
func (e *Email) IsRoleBased() bool {
	return e.emailType == EmailTypeRole
}

// IsPersonal checks if the email is personal
func (e *Email) IsPersonal() bool {
	return e.emailType == EmailTypePersonal
}

// IsBusiness checks if the email is business
func (e *Email) IsBusiness() bool {
	return e.emailType == EmailTypeBusiness
}

// IsEducational checks if the email is educational
func (e *Email) IsEducational() bool {
	return e.emailType == EmailTypeEducational
}

// IsGovernment checks if the email is government
func (e *Email) IsGovernment() bool {
	return e.emailType == EmailTypeGovernment
}

// Metadata management methods

// AddTag adds a tag to the email metadata
func (e *Email) AddTag(tag string) {
	tag = strings.TrimSpace(tag)
	if tag == "" {
		return
	}

	// Check if tag already exists
	for _, existingTag := range e.metadata.Tags {
		if existingTag == tag {
			return
		}
	}

	e.metadata.Tags = append(e.metadata.Tags, tag)
	e.updatedAt = time.Now()
}

// RemoveTag removes a tag from the email metadata
func (e *Email) RemoveTag(tag string) {
	for i, existingTag := range e.metadata.Tags {
		if existingTag == tag {
			e.metadata.Tags = append(e.metadata.Tags[:i], e.metadata.Tags[i+1:]...)
			e.updatedAt = time.Now()
			return
		}
	}
}

// HasTag checks if the email has a specific tag
func (e *Email) HasTag(tag string) bool {
	for _, existingTag := range e.metadata.Tags {
		if existingTag == tag {
			return true
		}
	}
	return false
}

// SetCustomField sets a custom field in the email metadata
func (e *Email) SetCustomField(key, value string) {
	if e.metadata.CustomFields == nil {
		e.metadata.CustomFields = make(map[string]string)
	}
	e.metadata.CustomFields[key] = value
	e.updatedAt = time.Now()
}

// GetCustomField gets a custom field from the email metadata
func (e *Email) GetCustomField(key string) (string, bool) {
	if e.metadata.CustomFields == nil {
		return "", false
	}
	value, exists := e.metadata.CustomFields[key]
	return value, exists
}

// RemoveCustomField removes a custom field from the email metadata
func (e *Email) RemoveCustomField(key string) {
	if e.metadata.CustomFields != nil {
		delete(e.metadata.CustomFields, key)
		e.updatedAt = time.Now()
	}
}

// SetRiskScore sets the risk score for the email
func (e *Email) SetRiskScore(score float64) {
	if score < 0 {
		score = 0
	} else if score > 10 {
		score = 10
	}
	e.metadata.RiskScore = &score
	e.updatedAt = time.Now()
}

// GetRiskScore gets the risk score for the email
func (e *Email) GetRiskScore() *float64 {
	return e.metadata.RiskScore
}

// SetQualityScore sets the quality score for the email
func (e *Email) SetQualityScore(score float64) {
	if score < 0 {
		score = 0
	} else if score > 10 {
		score = 10
	}
	e.metadata.QualityScore = &score
	e.updatedAt = time.Now()
}

// GetQualityScore gets the quality score for the email
func (e *Email) GetQualityScore() *float64 {
	return e.metadata.QualityScore
}

// SetDeliverability sets the deliverability status
func (e *Email) SetDeliverability(deliverability string) {
	e.metadata.Deliverability = deliverability
	e.updatedAt = time.Now()
}

// GetDeliverability gets the deliverability status
func (e *Email) GetDeliverability() string {
	return e.metadata.Deliverability
}

// Engagement tracking methods

// RecordClick records an email click
func (e *Email) RecordClick() {
	e.metadata.ClickCount++
	e.updatedAt = time.Now()
}

// RecordOpen records an email open
func (e *Email) RecordOpen() {
	e.metadata.OpenCount++
	e.updatedAt = time.Now()
}

// GetClickCount returns the click count
func (e *Email) GetClickCount() int {
	return e.metadata.ClickCount
}

// GetOpenCount returns the open count
func (e *Email) GetOpenCount() int {
	return e.metadata.OpenCount
}

// GetBounceCount returns the bounce count
func (e *Email) GetBounceCount() int {
	return e.metadata.BounceCount
}

// Unsubscribe marks the email as unsubscribed
func (e *Email) Unsubscribe() {
	now := time.Now()
	e.metadata.UnsubscribedAt = &now
	e.updatedAt = now
}

// IsUnsubscribed checks if the email is unsubscribed
func (e *Email) IsUnsubscribed() bool {
	return e.metadata.UnsubscribedAt != nil
}

// GetUnsubscribedAt returns the unsubscribe timestamp
func (e *Email) GetUnsubscribedAt() *time.Time {
	return e.metadata.UnsubscribedAt
}

// Comparison methods

// Equals checks if two emails are equal
func (e *Email) Equals(other *Email) bool {
	if other == nil {
		return false
	}
	return e.normalized == other.normalized
}

// SameAs checks if the email address is the same as the given string
func (e *Email) SameAs(address string) bool {
	normalized := normalizeEmail(address)
	return e.normalized == normalized
}

// Utility methods

// ToMap converts the email to a map representation
func (e *Email) ToMap() map[string]interface{} {
	return map[string]interface{}{
		"address":     e.address,
		"local_part":  e.localPart,
		"domain":      e.domain,
		"status":      e.status,
		"type":        e.emailType,
		"domain_info": e.domainInfo,
		"metadata":    e.metadata,
		"normalized":  e.normalized,
		"hash":        e.hash,
		"created_at":  e.createdAt,
		"updated_at":  e.updatedAt,
	}
}

// ToJSON converts the email to JSON
func (e *Email) ToJSON() ([]byte, error) {
	return json.Marshal(e.ToMap())
}

// Clone creates a deep copy of the email
func (e *Email) Clone() *Email {
	// Create a new email with the same address
	cloned, _ := NewEmail(e.address)

	// Copy all fields
	cloned.status = e.status
	cloned.emailType = e.emailType
	cloned.createdAt = e.createdAt
	cloned.updatedAt = e.updatedAt

	// Deep copy domain info
	if e.domainInfo != nil {
		cloned.domainInfo = &EmailDomainInfo{
			Domain:        e.domainInfo.Domain,
			TLD:           e.domainInfo.TLD,
			IsDisposable:  e.domainInfo.IsDisposable,
			IsEducational: e.domainInfo.IsEducational,
			IsGovernment:  e.domainInfo.IsGovernment,
			IsBusiness:    e.domainInfo.IsBusiness,
			Provider:      e.domainInfo.Provider,
			MXRecords:     append([]string(nil), e.domainInfo.MXRecords...),
			LastChecked:   e.domainInfo.LastChecked,
		}
	}

	// Deep copy metadata
	if e.metadata != nil {
		cloned.metadata = &EmailMetadata{
			Source:         e.metadata.Source,
			CollectedAt:    e.metadata.CollectedAt,
			VerifiedAt:     e.metadata.VerifiedAt,
			LastBouncedAt:  e.metadata.LastBouncedAt,
			BounceCount:    e.metadata.BounceCount,
			ClickCount:     e.metadata.ClickCount,
			OpenCount:      e.metadata.OpenCount,
			UnsubscribedAt: e.metadata.UnsubscribedAt,
			Tags:           append([]string(nil), e.metadata.Tags...),
			CustomFields:   make(map[string]string),
			RiskScore:      e.metadata.RiskScore,
			QualityScore:   e.metadata.QualityScore,
			Deliverability: e.metadata.Deliverability,
		}

		// Copy custom fields
		for k, v := range e.metadata.CustomFields {
			cloned.metadata.CustomFields[k] = v
		}
	}

	return cloned
}

// Database serialization methods

// Value implements the driver.Valuer interface for database storage
func (e *Email) Value() (driver.Value, error) {
	if e == nil {
		return nil, nil
	}
	return e.address, nil
}

// Scan implements the sql.Scanner interface for database retrieval
func (e *Email) Scan(value interface{}) error {
	if value == nil {
		return nil
	}

	switch v := value.(type) {
	case string:
		email, err := NewEmail(v)
		if err != nil {
			return err
		}
		*e = *email
		return nil
	case []byte:
		email, err := NewEmail(string(v))
		if err != nil {
			return err
		}
		*e = *email
		return nil
	default:
		return fmt.Errorf("cannot scan %T into Email", value)
	}
}

// JSON serialization methods

// MarshalJSON implements the json.Marshaler interface
func (e *Email) MarshalJSON() ([]byte, error) {
	if e == nil {
		return json.Marshal(nil)
	}
	return json.Marshal(e.address)
}

// UnmarshalJSON implements the json.Unmarshaler interface
func (e *Email) UnmarshalJSON(data []byte) error {
	var address string
	if err := json.Unmarshal(data, &address); err != nil {
		return err
	}

	email, err := NewEmail(address)
	if err != nil {
		return err
	}

	*e = *email
	return nil
}

// Validation function for external use

// ValidateEmailAddress validates an email address string
func ValidateEmailAddress(address string) error {
	_, err := NewEmail(address)
	return err
}

// ValidateEmailAddressWithLevel validates an email address with a specific validation level
func ValidateEmailAddressWithLevel(address string, level EmailValidationLevel) error {
	_, err := NewEmailWithValidation(address, level)
	return err
}

// NormalizeEmailAddress normalizes an email address string
func NormalizeEmailAddress(address string) string {
	return normalizeEmail(address)
}

// ParseEmailComponents parses an email address into components
func ParseEmailComponents(address string) (localPart, domain string, err error) {
	normalized := normalizeEmail(address)
	return parseEmailComponents(normalized)
}

// Interface for contract adherence

// EmailInterface defines the contract for email value objects
type EmailInterface interface {
	// Basic getters
	String() string
	Address() string
	LocalPart() string
	Domain() string
	Status() EmailStatus
	Type() EmailType
	DomainInfo() *EmailDomainInfo
	Metadata() *EmailMetadata
	Normalized() string
	Hash() string
	CreatedAt() time.Time
	UpdatedAt() time.Time

	// Status management
	SetStatus(status EmailStatus)
	MarkAsVerified()
	MarkAsBounced()
	MarkAsBlocked()
	MarkAsSuppressed()
	MarkAsInvalid()

	// Validation methods
	IsValid() bool
	IsVerified() bool
	IsDeliverable() bool
	IsBounced() bool
	IsBlocked() bool
	IsSuppressed() bool
	IsDisposable() bool
	IsRoleBased() bool
	IsPersonal() bool
	IsBusiness() bool
	IsEducational() bool
	IsGovernment() bool

	// Metadata management
	AddTag(tag string)
	RemoveTag(tag string)
	HasTag(tag string) bool
	SetCustomField(key, value string)
	GetCustomField(key string) (string, bool)
	RemoveCustomField(key string)
	SetRiskScore(score float64)
	GetRiskScore() *float64
	SetQualityScore(score float64)
	GetQualityScore() *float64
	SetDeliverability(deliverability string)
	GetDeliverability() string

	// Engagement tracking
	RecordClick()
	RecordOpen()
	GetClickCount() int
	GetOpenCount() int
	GetBounceCount() int
	Unsubscribe()
	IsUnsubscribed() bool
	GetUnsubscribedAt() *time.Time

	// Comparison methods
	Equals(other *Email) bool
	SameAs(address string) bool

	// Utility methods
	ToMap() map[string]interface{}
	ToJSON() ([]byte, error)
	Clone() *Email

	// Database serialization
	Value() (driver.Value, error)
	Scan(value interface{}) error

	// JSON serialization
	MarshalJSON() ([]byte, error)
	UnmarshalJSON(data []byte) error
}

// Ensure interface is implemented
var _ EmailInterface = (*Email)(nil)
