package request

import (
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
)

// PaginationRequest represents basic pagination parameters
type PaginationRequest struct {
	// Page number (1-based)
	Page int `json:"page" validate:"min=1" example:"1"`
	// Number of items per page
	PageSize int `json:"page_size" validate:"min=1,max=1000" example:"20"`
	// Sort field
	SortBy string `json:"sort_by,omitempty" validate:"omitempty,max=100" example:"created_at"`
	// Sort direction (asc, desc)
	SortDir string `json:"sort_dir,omitempty" validate:"omitempty,oneof=asc desc" example:"desc"`
}

// FilterRequest represents filtering parameters
type FilterRequest struct {
	// Search query for text fields
	Search string `json:"search,omitempty" validate:"omitempty,max=255" example:"john"`
	// Date range filter - from
	DateFrom *time.Time `json:"date_from,omitempty" example:"2024-01-01T00:00:00Z"`
	// Date range filter - to
	DateTo *time.Time `json:"date_to,omitempty" example:"2024-12-31T23:59:59Z"`
	// Status filter
	Status []string `json:"status,omitempty" validate:"omitempty,dive,min=1" example:"[\"active\", \"inactive\"]"`
	// Type filter
	Type []string `json:"type,omitempty" validate:"omitempty,dive,min=1" example:"[\"regular\", \"admin\"]"`
	// Tags filter
	Tags []string `json:"tags,omitempty" validate:"omitempty,dive,min=1" example:"[\"tag1\", \"tag2\"]"`
	// Custom filters as key-value pairs
	CustomFilters map[string]interface{} `json:"custom_filters,omitempty" example:"{\"department\": \"engineering\", \"level\": \"senior\"}"`
}

// SortField represents a single sort field with direction
type SortField struct {
	// Field name to sort by
	Field string `json:"field" validate:"required,max=100" example:"created_at"`
	// Sort direction (asc, desc)
	Direction string `json:"direction" validate:"required,oneof=asc desc" example:"desc"`
}

// FilterCondition represents a single filter condition
type FilterCondition struct {
	// Field name to filter
	Field string `json:"field" validate:"required,max=100" example:"status"`
	// Operator (eq, ne, gt, gte, lt, lte, in, nin, like, ilike, between, exists)
	Operator string `json:"operator" validate:"required,oneof=eq ne gt gte lt lte in nin like ilike between exists" example:"eq"`
	// Value to compare against
	Value interface{} `json:"value" example:"active"`
	// Additional values for operators like 'between' or 'in'
	Values []interface{} `json:"values,omitempty" example:"[\"active\", \"inactive\"]"`
}

// AdvancedPaginationRequest represents advanced pagination with multiple sorts and filters
type AdvancedPaginationRequest struct {
	// Page number (1-based)
	Page int `json:"page" validate:"min=1" example:"1"`
	// Number of items per page
	PageSize int `json:"page_size" validate:"min=1,max=1000" example:"20"`
	// Multiple sort fields
	Sorts []SortField `json:"sorts,omitempty" validate:"omitempty,dive" example:"[{\"field\": \"created_at\", \"direction\": \"desc\"}]"`
	// Multiple filter conditions
	Filters []FilterCondition `json:"filters,omitempty" validate:"omitempty,dive" example:"[{\"field\": \"status\", \"operator\": \"eq\", \"value\": \"active\"}]"`
	// Global search query
	Search string `json:"search,omitempty" validate:"omitempty,max=255" example:"john"`
	// Fields to include in search
	SearchFields []string `json:"search_fields,omitempty" validate:"omitempty,dive,min=1" example:"[\"username\", \"email\", \"first_name\", \"last_name\"]"`
	// Include soft deleted records
	IncludeDeleted bool `json:"include_deleted" example:"false"`
	// Include only deleted records
	DeletedOnly bool `json:"deleted_only" example:"false"`
}

// DateRangeRequest represents date range filtering
type DateRangeRequest struct {
	// Start date (inclusive)
	StartDate *time.Time `json:"start_date,omitempty" example:"2024-01-01T00:00:00Z"`
	// End date (inclusive)
	EndDate *time.Time `json:"end_date,omitempty" example:"2024-12-31T23:59:59Z"`
	// Timezone for date interpretation
	Timezone string `json:"timezone,omitempty" validate:"omitempty,timezone" example:"America/New_York"`
}

// NumericRangeRequest represents numeric range filtering
type NumericRangeRequest struct {
	// Minimum value (inclusive)
	Min *float64 `json:"min,omitempty" example:"0"`
	// Maximum value (inclusive)
	Max *float64 `json:"max,omitempty" example:"100"`
}

// GeolocationRequest represents geolocation-based filtering
type GeolocationRequest struct {
	// Latitude
	Latitude *float64 `json:"latitude,omitempty" validate:"omitempty,latitude" example:"40.7128"`
	// Longitude
	Longitude *float64 `json:"longitude,omitempty" validate:"omitempty,longitude" example:"-74.0060"`
	// Radius in kilometers
	Radius *float64 `json:"radius,omitempty" validate:"omitempty,min=0" example:"10"`
	// Unit (km, mi)
	Unit string `json:"unit,omitempty" validate:"omitempty,oneof=km mi" example:"km"`
}

// AggregationRequest represents aggregation parameters
type AggregationRequest struct {
	// Group by fields
	GroupBy []string `json:"group_by,omitempty" validate:"omitempty,dive,min=1" example:"[\"status\", \"type\"]"`
	// Aggregation functions (count, sum, avg, min, max)
	Aggregations map[string]string `json:"aggregations,omitempty" example:"{\"total_users\": \"count\", \"avg_age\": \"avg\"}"`
	// Having conditions for aggregated results
	Having []FilterCondition `json:"having,omitempty" validate:"omitempty,dive" example:"[{\"field\": \"count\", \"operator\": \"gt\", \"value\": 10}]"`
}

// ExportRequest represents data export parameters
type ExportRequest struct {
	// Export format (csv, xlsx, json, xml)
	Format string `json:"format" validate:"required,oneof=csv xlsx json xml" example:"csv"`
	// Fields to include in export
	Fields []string `json:"fields,omitempty" validate:"omitempty,dive,min=1" example:"[\"id\", \"username\", \"email\", \"created_at\"]"`
	// Include headers in export
	IncludeHeaders bool `json:"include_headers" example:"true"`
	// Filename for export
	Filename string `json:"filename,omitempty" validate:"omitempty,max=255" example:"users_export_2024"`
	// Compression (none, zip, gzip)
	Compression string `json:"compression,omitempty" validate:"omitempty,oneof=none zip gzip" example:"zip"`
}

// BulkOperationRequest represents bulk operation parameters
type BulkOperationRequest struct {
	// Operation type (update, delete, activate, deactivate)
	Operation string `json:"operation" validate:"required,oneof=update delete activate deactivate suspend unsuspend" example:"update"`
	// Target IDs for bulk operation
	IDs []uuid.UUID `json:"ids" validate:"required,min=1,dive,uuid4" example:"[\"550e8400-e29b-41d4-a716-446655440000\"]"`
	// Data for bulk update operations
	Data map[string]interface{} `json:"data,omitempty" example:"{\"status\": \"active\", \"updated_by\": \"admin\"}"`
	// Reason for bulk operation
	Reason string `json:"reason,omitempty" validate:"omitempty,max=500" example:"Bulk status update for compliance"`
	// Send notifications for bulk operation
	SendNotifications bool `json:"send_notifications" example:"false"`
	// Batch size for processing
	BatchSize int `json:"batch_size,omitempty" validate:"omitempty,min=1,max=1000" example:"100"`
}

// Validation methods

// Validate validates the PaginationRequest
func (r *PaginationRequest) Validate() error {
	if r.Page < 1 {
		return fmt.Errorf("page must be greater than 0")
	}
	if r.PageSize < 1 || r.PageSize > 1000 {
		return fmt.Errorf("page_size must be between 1 and 1000")
	}
	if r.SortDir != "" && r.SortDir != "asc" && r.SortDir != "desc" {
		return fmt.Errorf("sort_dir must be 'asc' or 'desc'")
	}
	return nil
}

// Validate validates the AdvancedPaginationRequest
func (r *AdvancedPaginationRequest) Validate() error {
	if r.Page < 1 {
		return fmt.Errorf("page must be greater than 0")
	}
	if r.PageSize < 1 || r.PageSize > 1000 {
		return fmt.Errorf("page_size must be between 1 and 1000")
	}
	if r.DeletedOnly && r.IncludeDeleted {
		return fmt.Errorf("cannot set both deleted_only and include_deleted")
	}

	// Validate sort fields
	for i, sort := range r.Sorts {
		if sort.Field == "" {
			return fmt.Errorf("sort field %d: field is required", i)
		}
		if sort.Direction != "asc" && sort.Direction != "desc" {
			return fmt.Errorf("sort field %d: direction must be 'asc' or 'desc'", i)
		}
	}

	// Validate filter conditions
	validOperators := []string{"eq", "ne", "gt", "gte", "lt", "lte", "in", "nin", "like", "ilike", "between", "exists"}
	for i, filter := range r.Filters {
		if filter.Field == "" {
			return fmt.Errorf("filter %d: field is required", i)
		}
		if filter.Operator == "" {
			return fmt.Errorf("filter %d: operator is required", i)
		}

		validOperator := false
		for _, op := range validOperators {
			if filter.Operator == op {
				validOperator = true
				break
			}
		}
		if !validOperator {
			return fmt.Errorf("filter %d: invalid operator '%s'", i, filter.Operator)
		}

		// Validate operator-specific requirements
		if (filter.Operator == "in" || filter.Operator == "nin" || filter.Operator == "between") && len(filter.Values) == 0 {
			return fmt.Errorf("filter %d: operator '%s' requires values array", i, filter.Operator)
		}
		if filter.Operator == "between" && len(filter.Values) != 2 {
			return fmt.Errorf("filter %d: operator 'between' requires exactly 2 values", i)
		}
		if filter.Operator != "exists" && filter.Value == nil && len(filter.Values) == 0 {
			return fmt.Errorf("filter %d: value is required for operator '%s'", i, filter.Operator)
		}
	}

	return nil
}

// Validate validates the DateRangeRequest
func (r *DateRangeRequest) Validate() error {
	if r.StartDate != nil && r.EndDate != nil && r.StartDate.After(*r.EndDate) {
		return fmt.Errorf("start_date must be before or equal to end_date")
	}
	return nil
}

// Validate validates the NumericRangeRequest
func (r *NumericRangeRequest) Validate() error {
	if r.Min != nil && r.Max != nil && *r.Min > *r.Max {
		return fmt.Errorf("min must be less than or equal to max")
	}
	return nil
}

// Validate validates the GeolocationRequest
func (r *GeolocationRequest) Validate() error {
	if (r.Latitude != nil) != (r.Longitude != nil) {
		return fmt.Errorf("both latitude and longitude must be provided together")
	}
	if r.Latitude != nil {
		if *r.Latitude < -90 || *r.Latitude > 90 {
			return fmt.Errorf("latitude must be between -90 and 90")
		}
	}
	if r.Longitude != nil {
		if *r.Longitude < -180 || *r.Longitude > 180 {
			return fmt.Errorf("longitude must be between -180 and 180")
		}
	}
	if r.Radius != nil && *r.Radius < 0 {
		return fmt.Errorf("radius must be non-negative")
	}
	if r.Unit != "" && r.Unit != "km" && r.Unit != "mi" {
		return fmt.Errorf("unit must be 'km' or 'mi'")
	}
	return nil
}

// Validate validates the ExportRequest
func (r *ExportRequest) Validate() error {
	validFormats := []string{"csv", "xlsx", "json", "xml"}
	validFormat := false
	for _, format := range validFormats {
		if r.Format == format {
			validFormat = true
			break
		}
	}
	if !validFormat {
		return fmt.Errorf("invalid format '%s'", r.Format)
	}

	if r.Compression != "" {
		validCompressions := []string{"none", "zip", "gzip"}
		validCompression := false
		for _, compression := range validCompressions {
			if r.Compression == compression {
				validCompression = true
				break
			}
		}
		if !validCompression {
			return fmt.Errorf("invalid compression '%s'", r.Compression)
		}
	}

	if r.Filename != "" {
		// Basic filename validation
		invalidChars := []string{"/", "\\", ":", "*", "?", "\"", "<", ">", "|"}
		for _, char := range invalidChars {
			if strings.Contains(r.Filename, char) {
				return fmt.Errorf("filename contains invalid character '%s'", char)
			}
		}
	}

	return nil
}

// Validate validates the BulkOperationRequest
func (r *BulkOperationRequest) Validate() error {
	validOperations := []string{"update", "delete", "activate", "deactivate", "suspend", "unsuspend"}
	validOperation := false
	for _, operation := range validOperations {
		if r.Operation == operation {
			validOperation = true
			break
		}
	}
	if !validOperation {
		return fmt.Errorf("invalid operation '%s'", r.Operation)
	}

	if len(r.IDs) == 0 {
		return fmt.Errorf("at least one ID is required")
	}

	if len(r.IDs) > 1000 {
		return fmt.Errorf("cannot process more than 1000 items at once")
	}

	if r.Operation == "update" && len(r.Data) == 0 {
		return fmt.Errorf("data is required for update operation")
	}

	if r.BatchSize != 0 && (r.BatchSize < 1 || r.BatchSize > 1000) {
		return fmt.Errorf("batch_size must be between 1 and 1000")
	}

	return nil
}

// Helper methods

// GetOffset calculates the offset for pagination
func (r *PaginationRequest) GetOffset() int {
	return (r.Page - 1) * r.PageSize
}

// GetLimit returns the page size
func (r *PaginationRequest) GetLimit() int {
	return r.PageSize
}

// GetOffset calculates the offset for advanced pagination
func (r *AdvancedPaginationRequest) GetOffset() int {
	return (r.Page - 1) * r.PageSize
}

// GetLimit returns the page size for advanced pagination
func (r *AdvancedPaginationRequest) GetLimit() int {
	return r.PageSize
}

// HasSearch returns true if search query is provided
func (r *AdvancedPaginationRequest) HasSearch() bool {
	return strings.TrimSpace(r.Search) != ""
}

// HasFilters returns true if filters are provided
func (r *AdvancedPaginationRequest) HasFilters() bool {
	return len(r.Filters) > 0
}

// HasSorts returns true if sorts are provided
func (r *AdvancedPaginationRequest) HasSorts() bool {
	return len(r.Sorts) > 0
}

// GetDefaultSort returns default sort if no sorts are provided
func (r *AdvancedPaginationRequest) GetDefaultSort() SortField {
	if len(r.Sorts) > 0 {
		return r.Sorts[0]
	}
	return SortField{
		Field:     "created_at",
		Direction: "desc",
	}
}
