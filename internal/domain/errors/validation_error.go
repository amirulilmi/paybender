package errors

import (
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
)

// ValidationErrorType represents different types of validation errors
type ValidationErrorType string

const (
	ValidationTypeRequired     ValidationErrorType = "required"
	ValidationTypeFormat       ValidationErrorType = "format"
	ValidationTypeLength       ValidationErrorType = "length"
	ValidationTypeRange        ValidationErrorType = "range"
	ValidationTypePattern      ValidationErrorType = "pattern"
	ValidationTypeUnique       ValidationErrorType = "unique"
	ValidationTypeReference    ValidationErrorType = "reference"
	ValidationTypeCustom       ValidationErrorType = "custom"
	ValidationTypeConstraint   ValidationErrorType = "constraint"
	ValidationTypeBusinessRule ValidationErrorType = "business_rule"
)

// ValidationConstraint represents a validation constraint that was violated
type ValidationConstraint struct {
	Type     ValidationErrorType    `json:"type"`
	Field    string                 `json:"field"`
	Value    interface{}            `json:"value,omitempty"`
	Expected interface{}            `json:"expected,omitempty"`
	Message  string                 `json:"message"`
	Code     string                 `json:"code"`
	Metadata map[string]interface{} `json:"metadata,omitempty"`
}

// ValidationFieldError represents a validation error for a specific field
type ValidationFieldError struct {
	Field       string                 `json:"field"`
	Value       interface{}            `json:"value,omitempty"`
	Constraints []ValidationConstraint `json:"constraints"`
	Message     string                 `json:"message"`
	Path        string                 `json:"path,omitempty"` // For nested field paths like "user.address.street"
}

// Error implements the error interface
func (vfe *ValidationFieldError) Error() string {
	if vfe.Message != "" {
		return vfe.Message
	}

	if len(vfe.Constraints) == 1 {
		return fmt.Sprintf("validation failed for field '%s': %s", vfe.Field, vfe.Constraints[0].Message)
	}

	messages := make([]string, len(vfe.Constraints))
	for i, constraint := range vfe.Constraints {
		messages[i] = constraint.Message
	}
	return fmt.Sprintf("validation failed for field '%s': %s", vfe.Field, strings.Join(messages, ", "))
}

// AddConstraint adds a validation constraint to the field error
func (vfe *ValidationFieldError) AddConstraint(constraint ValidationConstraint) {
	vfe.Constraints = append(vfe.Constraints, constraint)
}

// HasConstraintType checks if the field error has a specific constraint type
func (vfe *ValidationFieldError) HasConstraintType(constraintType ValidationErrorType) bool {
	for _, constraint := range vfe.Constraints {
		if constraint.Type == constraintType {
			return true
		}
	}
	return false
}

// GetConstraintsByType returns all constraints of a specific type
func (vfe *ValidationFieldError) GetConstraintsByType(constraintType ValidationErrorType) []ValidationConstraint {
	var result []ValidationConstraint
	for _, constraint := range vfe.Constraints {
		if constraint.Type == constraintType {
			result = append(result, constraint)
		}
	}
	return result
}

// ValidationError represents a comprehensive validation error
type ValidationError struct {
	*DomainError
	FieldErrors []ValidationFieldError `json:"field_errors"`
	Entity      string                 `json:"entity,omitempty"`
	Operation   string                 `json:"operation,omitempty"`
	Ruleset     string                 `json:"ruleset,omitempty"`
}

// Error implements the error interface
func (ve *ValidationError) Error() string {
	if ve.DomainError != nil && ve.DomainError.Message != "" {
		return ve.DomainError.Message
	}

	if len(ve.FieldErrors) == 0 {
		return "validation failed"
	}

	if len(ve.FieldErrors) == 1 {
		return ve.FieldErrors[0].Error()
	}

	messages := make([]string, len(ve.FieldErrors))
	for i, fieldError := range ve.FieldErrors {
		messages[i] = fieldError.Error()
	}
	return fmt.Sprintf("validation failed: %s", strings.Join(messages, "; "))
}

// AddFieldError adds a field validation error
func (ve *ValidationError) AddFieldError(fieldError ValidationFieldError) {
	ve.FieldErrors = append(ve.FieldErrors, fieldError)
}

// AddFieldConstraint adds a constraint to a specific field
func (ve *ValidationError) AddFieldConstraint(field string, constraint ValidationConstraint) {
	for i := range ve.FieldErrors {
		if ve.FieldErrors[i].Field == field {
			ve.FieldErrors[i].AddConstraint(constraint)
			return
		}
	}

	// Field not found, create new field error
	fieldError := ValidationFieldError{
		Field:       field,
		Constraints: []ValidationConstraint{constraint},
	}
	ve.AddFieldError(fieldError)
}

// HasFieldErrors checks if there are any field validation errors
func (ve *ValidationError) HasFieldErrors() bool {
	return len(ve.FieldErrors) > 0
}

// GetFieldError returns the validation error for a specific field
func (ve *ValidationError) GetFieldError(field string) *ValidationFieldError {
	for i := range ve.FieldErrors {
		if ve.FieldErrors[i].Field == field {
			return &ve.FieldErrors[i]
		}
	}
	return nil
}

// GetFieldErrors returns all field errors
func (ve *ValidationError) GetFieldErrors() []ValidationFieldError {
	return ve.FieldErrors
}

// GetFieldsByConstraintType returns all fields that have a specific constraint type
func (ve *ValidationError) GetFieldsByConstraintType(constraintType ValidationErrorType) []string {
	var fields []string
	for _, fieldError := range ve.FieldErrors {
		if fieldError.HasConstraintType(constraintType) {
			fields = append(fields, fieldError.Field)
		}
	}
	return fields
}

// Clear removes all field errors
func (ve *ValidationError) Clear() {
	ve.FieldErrors = nil
}

// Merge combines another validation error into this one
func (ve *ValidationError) Merge(other *ValidationError) {
	if other == nil {
		return
	}

	for _, fieldError := range other.FieldErrors {
		ve.AddFieldError(fieldError)
	}
}

// ToMap converts the validation error to a map for JSON serialization
func (ve *ValidationError) ToMap() map[string]interface{} {
	result := map[string]interface{}{
		"type":    "validation_error",
		"message": ve.Error(),
	}

	if ve.DomainError != nil {
		result["id"] = ve.DomainError.ID
		result["code"] = ve.DomainError.Code
		result["timestamp"] = ve.DomainError.Timestamp
		result["source"] = ve.DomainError.Source
		result["user_id"] = ve.DomainError.UserID
		result["request_id"] = ve.DomainError.RequestID
	}

	if ve.Entity != "" {
		result["entity"] = ve.Entity
	}

	if ve.Operation != "" {
		result["operation"] = ve.Operation
	}

	if ve.Ruleset != "" {
		result["ruleset"] = ve.Ruleset
	}

	if len(ve.FieldErrors) > 0 {
		fields := make(map[string]interface{})
		for _, fieldError := range ve.FieldErrors {
			fields[fieldError.Field] = map[string]interface{}{
				"value":       fieldError.Value,
				"constraints": fieldError.Constraints,
				"message":     fieldError.Error(),
				"path":        fieldError.Path,
			}
		}
		result["fields"] = fields
	}

	return result
}

// Constructor functions

// NewValidationErrorWithMessage creates a new validation error
func NewValidationErrorWithMessage(message string) *ValidationError {
	domainErr := &DomainError{
		ID:        uuid.New(),
		Code:      "VALIDATION_ERROR",
		Message:   message,
		Category:  CategoryValidation,
		Severity:  SeverityMedium,
		Timestamp: time.Now(),
		Retryable: false,
	}

	return &ValidationError{
		DomainError: domainErr,
		FieldErrors: make([]ValidationFieldError, 0),
	}
}

// NewValidationErrorWithFields creates a validation error with field errors
func NewValidationErrorWithFields(message string, fieldErrors []ValidationFieldError) *ValidationError {
	ve := NewValidationErrorWithMessage(message)
	ve.FieldErrors = fieldErrors
	return ve
}

// NewEntityValidationError creates a validation error for a specific entity
func NewEntityValidationError(entity, operation, message string) *ValidationError {
	ve := NewValidationErrorWithMessage(message)
	ve.Entity = entity
	ve.Operation = operation
	return ve
}

// NewRulesetValidationError creates a validation error for a specific ruleset
func NewRulesetValidationError(ruleset, message string) *ValidationError {
	ve := NewValidationErrorWithMessage(message)
	ve.Ruleset = ruleset
	return ve
}

// Helper functions for creating field errors

// NewRequiredFieldError creates a required field validation error
func NewRequiredFieldError(field string) ValidationFieldError {
	return ValidationFieldError{
		Field: field,
		Constraints: []ValidationConstraint{{
			Type:    ValidationTypeRequired,
			Field:   field,
			Message: fmt.Sprintf("field '%s' is required", field),
			Code:    "FIELD_REQUIRED",
		}},
	}
}

// NewFormatFieldError creates a format validation error
func NewFormatFieldError(field string, value interface{}, expectedFormat string) ValidationFieldError {
	return ValidationFieldError{
		Field: field,
		Value: value,
		Constraints: []ValidationConstraint{{
			Type:     ValidationTypeFormat,
			Field:    field,
			Value:    value,
			Expected: expectedFormat,
			Message:  fmt.Sprintf("field '%s' has invalid format, expected: %s", field, expectedFormat),
			Code:     "FIELD_INVALID_FORMAT",
		}},
	}
}

// NewLengthFieldError creates a length validation error
func NewLengthFieldError(field string, value interface{}, minLength, maxLength int) ValidationFieldError {
	constraint := ValidationConstraint{
		Type:  ValidationTypeLength,
		Field: field,
		Value: value,
		Code:  "FIELD_INVALID_LENGTH",
		Metadata: map[string]interface{}{
			"min_length": minLength,
			"max_length": maxLength,
		},
	}

	if minLength > 0 && maxLength > 0 {
		constraint.Message = fmt.Sprintf("field '%s' length must be between %d and %d characters", field, minLength, maxLength)
		constraint.Expected = fmt.Sprintf("%d-%d characters", minLength, maxLength)
	} else if minLength > 0 {
		constraint.Message = fmt.Sprintf("field '%s' must be at least %d characters", field, minLength)
		constraint.Expected = fmt.Sprintf("min %d characters", minLength)
	} else if maxLength > 0 {
		constraint.Message = fmt.Sprintf("field '%s' must be at most %d characters", field, maxLength)
		constraint.Expected = fmt.Sprintf("max %d characters", maxLength)
	}

	return ValidationFieldError{
		Field:       field,
		Value:       value,
		Constraints: []ValidationConstraint{constraint},
	}
}

// NewRangeFieldError creates a range validation error
func NewRangeFieldError(field string, value interface{}, min, max interface{}) ValidationFieldError {
	return ValidationFieldError{
		Field: field,
		Value: value,
		Constraints: []ValidationConstraint{{
			Type:     ValidationTypeRange,
			Field:    field,
			Value:    value,
			Expected: fmt.Sprintf("%v-%v", min, max),
			Message:  fmt.Sprintf("field '%s' value must be between %v and %v", field, min, max),
			Code:     "FIELD_OUT_OF_RANGE",
			Metadata: map[string]interface{}{
				"min": min,
				"max": max,
			},
		}},
	}
}

// NewPatternFieldError creates a pattern validation error
func NewPatternFieldError(field string, value interface{}, pattern string) ValidationFieldError {
	return ValidationFieldError{
		Field: field,
		Value: value,
		Constraints: []ValidationConstraint{{
			Type:     ValidationTypePattern,
			Field:    field,
			Value:    value,
			Expected: pattern,
			Message:  fmt.Sprintf("field '%s' does not match required pattern", field),
			Code:     "FIELD_PATTERN_MISMATCH",
			Metadata: map[string]interface{}{
				"pattern": pattern,
			},
		}},
	}
}

// NewUniqueFieldError creates a uniqueness validation error
func NewUniqueFieldError(field string, value interface{}) ValidationFieldError {
	return ValidationFieldError{
		Field: field,
		Value: value,
		Constraints: []ValidationConstraint{{
			Type:    ValidationTypeUnique,
			Field:   field,
			Value:   value,
			Message: fmt.Sprintf("field '%s' value must be unique", field),
			Code:    "FIELD_NOT_UNIQUE",
		}},
	}
}

// NewReferenceFieldError creates a reference validation error
func NewReferenceFieldError(field string, value interface{}, referencedEntity string) ValidationFieldError {
	return ValidationFieldError{
		Field: field,
		Value: value,
		Constraints: []ValidationConstraint{{
			Type:     ValidationTypeReference,
			Field:    field,
			Value:    value,
			Expected: referencedEntity,
			Message:  fmt.Sprintf("field '%s' references non-existent %s", field, referencedEntity),
			Code:     "FIELD_INVALID_REFERENCE",
			Metadata: map[string]interface{}{
				"referenced_entity": referencedEntity,
			},
		}},
	}
}

// NewCustomFieldError creates a custom validation error
func NewCustomFieldError(field string, value interface{}, message, code string, metadata map[string]interface{}) ValidationFieldError {
	return ValidationFieldError{
		Field: field,
		Value: value,
		Constraints: []ValidationConstraint{{
			Type:     ValidationTypeCustom,
			Field:    field,
			Value:    value,
			Message:  message,
			Code:     code,
			Metadata: metadata,
		}},
	}
}

// Interfaces for contract adherence

// ValidationErrorInterface defines the contract for validation errors
type ValidationErrorInterface interface {
	Error() string
	AddFieldError(fieldError ValidationFieldError)
	AddFieldConstraint(field string, constraint ValidationConstraint)
	HasFieldErrors() bool
	GetFieldError(field string) *ValidationFieldError
	GetFieldErrors() []ValidationFieldError
	GetFieldsByConstraintType(constraintType ValidationErrorType) []string
	Clear()
	Merge(other *ValidationError)
	ToMap() map[string]interface{}
}

// ValidationFieldErrorInterface defines the contract for field validation errors
type ValidationFieldErrorInterface interface {
	Error() string
	AddConstraint(constraint ValidationConstraint)
	HasConstraintType(constraintType ValidationErrorType) bool
	GetConstraintsByType(constraintType ValidationErrorType) []ValidationConstraint
}

// Ensure interfaces are implemented
var (
	_ ValidationErrorInterface      = (*ValidationError)(nil)
	_ ValidationFieldErrorInterface = (*ValidationFieldError)(nil)
	_ error                         = (*ValidationError)(nil)
	_ error                         = (*ValidationFieldError)(nil)
)
