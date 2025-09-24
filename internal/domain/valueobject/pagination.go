package valueobject

import (
	"encoding/json"
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"
)

// PaginationDirection represents the direction of pagination
type PaginationDirection string

const (
	PaginationDirectionNext     PaginationDirection = "next"
	PaginationDirectionPrevious PaginationDirection = "previous"
	PaginationDirectionFirst    PaginationDirection = "first"
	PaginationDirectionLast     PaginationDirection = "last"
)

// SortDirection represents the sorting direction
type SortDirection string

const (
	SortDirectionAsc  SortDirection = "asc"
	SortDirectionDesc SortDirection = "desc"
)

// FilterOperator represents the filter operation type
type FilterOperator string

const (
	FilterOperatorEqual              FilterOperator = "eq"
	FilterOperatorNotEqual           FilterOperator = "ne"
	FilterOperatorGreaterThan        FilterOperator = "gt"
	FilterOperatorGreaterThanOrEqual FilterOperator = "gte"
	FilterOperatorLessThan           FilterOperator = "lt"
	FilterOperatorLessThanOrEqual    FilterOperator = "lte"
	FilterOperatorLike               FilterOperator = "like"
	FilterOperatorNotLike            FilterOperator = "not_like"
	FilterOperatorIn                 FilterOperator = "in"
	FilterOperatorNotIn              FilterOperator = "not_in"
	FilterOperatorIsNull             FilterOperator = "is_null"
	FilterOperatorIsNotNull          FilterOperator = "is_not_null"
	FilterOperatorBetween            FilterOperator = "between"
	FilterOperatorNotBetween         FilterOperator = "not_between"
	FilterOperatorContains           FilterOperator = "contains"
	FilterOperatorNotContains        FilterOperator = "not_contains"
	FilterOperatorStartsWith         FilterOperator = "starts_with"
	FilterOperatorEndsWith           FilterOperator = "ends_with"
)

// PaginationType represents the type of pagination
type PaginationType string

const (
	PaginationTypeOffset PaginationType = "offset"
	PaginationTypeCursor PaginationType = "cursor"
	PaginationTypeKeyset PaginationType = "keyset"
)

// SortField represents a field to sort by
type SortField struct {
	Field     string        `json:"field" validate:"required"`
	Direction SortDirection `json:"direction" validate:"required,oneof=asc desc"`
	NullsLast bool          `json:"nulls_last"`
	Priority  int           `json:"priority"`
}

// FilterCondition represents a filter condition
type FilterCondition struct {
	Field    string         `json:"field" validate:"required"`
	Operator FilterOperator `json:"operator" validate:"required"`
	Value    interface{}    `json:"value"`
	Values   []interface{}  `json:"values,omitempty"`
	Logic    string         `json:"logic,omitempty"` // AND, OR
}

// CursorInfo represents cursor-based pagination information
type CursorInfo struct {
	After  string `json:"after,omitempty"`
	Before string `json:"before,omitempty"`
	First  *int   `json:"first,omitempty"`
	Last   *int   `json:"last,omitempty"`
}

// PaginationMetadata represents metadata about pagination
type PaginationMetadata struct {
	TotalCount    int64                  `json:"total_count"`
	FilteredCount int64                  `json:"filtered_count"`
	PageCount     int                    `json:"page_count"`
	HasNextPage   bool                   `json:"has_next_page"`
	HasPrevPage   bool                   `json:"has_prev_page"`
	StartCursor   string                 `json:"start_cursor,omitempty"`
	EndCursor     string                 `json:"end_cursor,omitempty"`
	ExecutionTime time.Duration          `json:"execution_time"`
	CacheHit      bool                   `json:"cache_hit"`
	CustomFields  map[string]interface{} `json:"custom_fields,omitempty"`
}

// Pagination represents pagination parameters and metadata
type Pagination struct {
	// Basic pagination
	Page     int `json:"page" validate:"min=1"`
	PageSize int `json:"page_size" validate:"min=1,max=1000"`
	Offset   int `json:"offset" validate:"min=0"`
	Limit    int `json:"limit" validate:"min=1,max=1000"`

	// Pagination type and direction
	Type      PaginationType      `json:"type"`
	Direction PaginationDirection `json:"direction,omitempty"`

	// Cursor-based pagination
	Cursor *CursorInfo `json:"cursor,omitempty"`

	// Sorting
	Sort []SortField `json:"sort,omitempty"`

	// Filtering
	Filters []FilterCondition `json:"filters,omitempty"`

	// Search
	Search       string   `json:"search,omitempty"`
	SearchFields []string `json:"search_fields,omitempty"`

	// Metadata
	Metadata *PaginationMetadata `json:"metadata,omitempty"`

	// Configuration
	IncludeTotal bool `json:"include_total"`
	IncludeCount bool `json:"include_count"`

	// Timestamps
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// NewPagination creates a new pagination instance
func NewPagination(page, pageSize int) *Pagination {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 10
	}
	if pageSize > 1000 {
		pageSize = 1000
	}

	now := time.Now()
	return &Pagination{
		Page:         page,
		PageSize:     pageSize,
		Offset:       (page - 1) * pageSize,
		Limit:        pageSize,
		Type:         PaginationTypeOffset,
		IncludeTotal: true,
		IncludeCount: true,
		CreatedAt:    now,
		UpdatedAt:    now,
	}
}

// NewCursorPagination creates a new cursor-based pagination instance
func NewCursorPagination(first *int, after string) *Pagination {
	limit := 10
	if first != nil && *first > 0 {
		limit = *first
		if limit > 1000 {
			limit = 1000
		}
	}

	now := time.Now()
	return &Pagination{
		Limit: limit,
		Type:  PaginationTypeCursor,
		Cursor: &CursorInfo{
			After: after,
			First: &limit,
		},
		IncludeTotal: false,
		IncludeCount: true,
		CreatedAt:    now,
		UpdatedAt:    now,
	}
}

// NewKeysetPagination creates a new keyset-based pagination instance
func NewKeysetPagination(limit int, sortFields []SortField) *Pagination {
	if limit < 1 {
		limit = 10
	}
	if limit > 1000 {
		limit = 1000
	}

	now := time.Now()
	return &Pagination{
		Limit:        limit,
		Type:         PaginationTypeKeyset,
		Sort:         sortFields,
		IncludeTotal: false,
		IncludeCount: true,
		CreatedAt:    now,
		UpdatedAt:    now,
	}
}

// Validation methods

// IsValid checks if the pagination parameters are valid
func (p *Pagination) IsValid() bool {
	if p.Type == PaginationTypeOffset {
		return p.Page >= 1 && p.PageSize >= 1 && p.PageSize <= 1000
	}
	return p.Limit >= 1 && p.Limit <= 1000
}

// ValidateFilters validates all filter conditions
func (p *Pagination) ValidateFilters() error {
	for i, filter := range p.Filters {
		if filter.Field == "" {
			return fmt.Errorf("filter %d: field is required", i)
		}
		if filter.Operator == "" {
			return fmt.Errorf("filter %d: operator is required", i)
		}
		if err := p.validateFilterOperator(filter); err != nil {
			return fmt.Errorf("filter %d: %w", i, err)
		}
	}
	return nil
}

func (p *Pagination) validateFilterOperator(filter FilterCondition) error {
	switch filter.Operator {
	case FilterOperatorIn, FilterOperatorNotIn:
		if len(filter.Values) == 0 {
			return fmt.Errorf("operator %s requires values array", filter.Operator)
		}
	case FilterOperatorBetween, FilterOperatorNotBetween:
		if len(filter.Values) != 2 {
			return fmt.Errorf("operator %s requires exactly 2 values", filter.Operator)
		}
	case FilterOperatorIsNull, FilterOperatorIsNotNull:
		// No value required
	default:
		if filter.Value == nil {
			return fmt.Errorf("operator %s requires a value", filter.Operator)
		}
	}
	return nil
}

// ValidateSort validates all sort fields
func (p *Pagination) ValidateSort() error {
	for i, sort := range p.Sort {
		if sort.Field == "" {
			return fmt.Errorf("sort %d: field is required", i)
		}
		if sort.Direction != SortDirectionAsc && sort.Direction != SortDirectionDesc {
			return fmt.Errorf("sort %d: invalid direction %s", i, sort.Direction)
		}
	}
	return nil
}

// Calculation methods

// CalculateOffset calculates the offset for database queries
func (p *Pagination) CalculateOffset() int {
	if p.Type == PaginationTypeOffset {
		return (p.Page - 1) * p.PageSize
	}
	return p.Offset
}

// CalculateLimit calculates the limit for database queries
func (p *Pagination) CalculateLimit() int {
	if p.Type == PaginationTypeOffset {
		return p.PageSize
	}
	return p.Limit
}

// CalculatePageCount calculates total number of pages
func (p *Pagination) CalculatePageCount(totalCount int64) int {
	if p.PageSize == 0 {
		return 0
	}
	return int(math.Ceil(float64(totalCount) / float64(p.PageSize)))
}

// HasNextPage checks if there's a next page
func (p *Pagination) HasNextPage(totalCount int64) bool {
	if p.Type == PaginationTypeOffset {
		return int64(p.Page*p.PageSize) < totalCount
	}
	return p.Metadata != nil && p.Metadata.HasNextPage
}

// HasPreviousPage checks if there's a previous page
func (p *Pagination) HasPreviousPage() bool {
	if p.Type == PaginationTypeOffset {
		return p.Page > 1
	}
	return p.Metadata != nil && p.Metadata.HasPrevPage
}

// Navigation methods

// NextPage returns pagination for the next page
func (p *Pagination) NextPage() *Pagination {
	next := p.Clone()
	if p.Type == PaginationTypeOffset {
		next.Page++
		next.Offset = (next.Page - 1) * next.PageSize
	}
	next.UpdatedAt = time.Now()
	return next
}

// PreviousPage returns pagination for the previous page
func (p *Pagination) PreviousPage() *Pagination {
	prev := p.Clone()
	if p.Type == PaginationTypeOffset && prev.Page > 1 {
		prev.Page--
		prev.Offset = (prev.Page - 1) * prev.PageSize
	}
	prev.UpdatedAt = time.Now()
	return prev
}

// FirstPage returns pagination for the first page
func (p *Pagination) FirstPage() *Pagination {
	first := p.Clone()
	if p.Type == PaginationTypeOffset {
		first.Page = 1
		first.Offset = 0
	}
	first.UpdatedAt = time.Now()
	return first
}

// LastPage returns pagination for the last page
func (p *Pagination) LastPage(totalCount int64) *Pagination {
	last := p.Clone()
	if p.Type == PaginationTypeOffset {
		last.Page = p.CalculatePageCount(totalCount)
		if last.Page < 1 {
			last.Page = 1
		}
		last.Offset = (last.Page - 1) * last.PageSize
	}
	last.UpdatedAt = time.Now()
	return last
}

// Sorting and filtering methods

// AddSort adds a sort field
func (p *Pagination) AddSort(field string, direction SortDirection) {
	p.Sort = append(p.Sort, SortField{
		Field:     field,
		Direction: direction,
		Priority:  len(p.Sort),
	})
	p.UpdatedAt = time.Now()
}

// RemoveSort removes a sort field by field name
func (p *Pagination) RemoveSort(field string) {
	for i, sort := range p.Sort {
		if sort.Field == field {
			p.Sort = append(p.Sort[:i], p.Sort[i+1:]...)
			break
		}
	}
	p.UpdatedAt = time.Now()
}

// ClearSort removes all sort fields
func (p *Pagination) ClearSort() {
	p.Sort = []SortField{}
	p.UpdatedAt = time.Now()
}

// AddFilter adds a filter condition
func (p *Pagination) AddFilter(field string, operator FilterOperator, value interface{}) {
	p.Filters = append(p.Filters, FilterCondition{
		Field:    field,
		Operator: operator,
		Value:    value,
		Logic:    "AND",
	})
	p.UpdatedAt = time.Now()
}

// AddFilterWithValues adds a filter condition with multiple values
func (p *Pagination) AddFilterWithValues(field string, operator FilterOperator, values []interface{}) {
	p.Filters = append(p.Filters, FilterCondition{
		Field:    field,
		Operator: operator,
		Values:   values,
		Logic:    "AND",
	})
	p.UpdatedAt = time.Now()
}

// RemoveFilter removes a filter by field name
func (p *Pagination) RemoveFilter(field string) {
	for i, filter := range p.Filters {
		if filter.Field == field {
			p.Filters = append(p.Filters[:i], p.Filters[i+1:]...)
			break
		}
	}
	p.UpdatedAt = time.Now()
}

// ClearFilters removes all filters
func (p *Pagination) ClearFilters() {
	p.Filters = []FilterCondition{}
	p.UpdatedAt = time.Now()
}

// SetSearch sets search parameters
func (p *Pagination) SetSearch(query string, fields []string) {
	p.Search = query
	p.SearchFields = fields
	p.UpdatedAt = time.Now()
}

// ClearSearch removes search parameters
func (p *Pagination) ClearSearch() {
	p.Search = ""
	p.SearchFields = []string{}
	p.UpdatedAt = time.Now()
}

// Metadata methods

// SetMetadata sets pagination metadata
func (p *Pagination) SetMetadata(metadata *PaginationMetadata) {
	p.Metadata = metadata
	p.UpdatedAt = time.Now()
}

// UpdateMetadata updates specific metadata fields
func (p *Pagination) UpdateMetadata(totalCount, filteredCount int64, hasNext, hasPrev bool) {
	if p.Metadata == nil {
		p.Metadata = &PaginationMetadata{}
	}
	p.Metadata.TotalCount = totalCount
	p.Metadata.FilteredCount = filteredCount
	p.Metadata.PageCount = p.CalculatePageCount(totalCount)
	p.Metadata.HasNextPage = hasNext
	p.Metadata.HasPrevPage = hasPrev
	p.UpdatedAt = time.Now()
}

// SetExecutionTime sets the query execution time
func (p *Pagination) SetExecutionTime(duration time.Duration) {
	if p.Metadata == nil {
		p.Metadata = &PaginationMetadata{}
	}
	p.Metadata.ExecutionTime = duration
	p.UpdatedAt = time.Now()
}

// SetCacheHit marks whether the result was from cache
func (p *Pagination) SetCacheHit(hit bool) {
	if p.Metadata == nil {
		p.Metadata = &PaginationMetadata{}
	}
	p.Metadata.CacheHit = hit
	p.UpdatedAt = time.Now()
}

// SetCursors sets start and end cursors for cursor-based pagination
func (p *Pagination) SetCursors(start, end string) {
	if p.Metadata == nil {
		p.Metadata = &PaginationMetadata{}
	}
	p.Metadata.StartCursor = start
	p.Metadata.EndCursor = end
	p.UpdatedAt = time.Now()
}

// AddCustomField adds a custom metadata field
func (p *Pagination) AddCustomField(key string, value interface{}) {
	if p.Metadata == nil {
		p.Metadata = &PaginationMetadata{}
	}
	if p.Metadata.CustomFields == nil {
		p.Metadata.CustomFields = make(map[string]interface{})
	}
	p.Metadata.CustomFields[key] = value
	p.UpdatedAt = time.Now()
}

// GetCustomField gets a custom metadata field
func (p *Pagination) GetCustomField(key string) (interface{}, bool) {
	if p.Metadata == nil || p.Metadata.CustomFields == nil {
		return nil, false
	}
	value, exists := p.Metadata.CustomFields[key]
	return value, exists
}

// Query building methods

// BuildSQLOrderBy builds SQL ORDER BY clause
func (p *Pagination) BuildSQLOrderBy() string {
	if len(p.Sort) == 0 {
		return ""
	}

	var parts []string
	for _, sort := range p.Sort {
		part := sort.Field + " " + string(sort.Direction)
		if sort.NullsLast {
			part += " NULLS LAST"
		}
		parts = append(parts, part)
	}

	return "ORDER BY " + strings.Join(parts, ", ")
}

// BuildSQLWhere builds SQL WHERE clause for filters
func (p *Pagination) BuildSQLWhere() (string, []interface{}) {
	if len(p.Filters) == 0 {
		return "", nil
	}

	var conditions []string
	var args []interface{}

	for i, filter := range p.Filters {
		condition, filterArgs := p.buildFilterCondition(filter)
		if condition != "" {
			if i > 0 && filter.Logic != "" {
				conditions = append(conditions, filter.Logic+" "+condition)
			} else {
				conditions = append(conditions, condition)
			}
			args = append(args, filterArgs...)
		}
	}

	if len(conditions) == 0 {
		return "", nil
	}

	return "WHERE " + strings.Join(conditions, " "), args
}

func (p *Pagination) buildFilterCondition(filter FilterCondition) (string, []interface{}) {
	switch filter.Operator {
	case FilterOperatorEqual:
		return filter.Field + " = ?", []interface{}{filter.Value}
	case FilterOperatorNotEqual:
		return filter.Field + " != ?", []interface{}{filter.Value}
	case FilterOperatorGreaterThan:
		return filter.Field + " > ?", []interface{}{filter.Value}
	case FilterOperatorGreaterThanOrEqual:
		return filter.Field + " >= ?", []interface{}{filter.Value}
	case FilterOperatorLessThan:
		return filter.Field + " < ?", []interface{}{filter.Value}
	case FilterOperatorLessThanOrEqual:
		return filter.Field + " <= ?", []interface{}{filter.Value}
	case FilterOperatorLike:
		return filter.Field + " LIKE ?", []interface{}{filter.Value}
	case FilterOperatorNotLike:
		return filter.Field + " NOT LIKE ?", []interface{}{filter.Value}
	case FilterOperatorIn:
		placeholders := strings.Repeat("?,", len(filter.Values))
		placeholders = placeholders[:len(placeholders)-1] // Remove trailing comma
		return filter.Field + " IN (" + placeholders + ")", filter.Values
	case FilterOperatorNotIn:
		placeholders := strings.Repeat("?,", len(filter.Values))
		placeholders = placeholders[:len(placeholders)-1] // Remove trailing comma
		return filter.Field + " NOT IN (" + placeholders + ")", filter.Values
	case FilterOperatorIsNull:
		return filter.Field + " IS NULL", nil
	case FilterOperatorIsNotNull:
		return filter.Field + " IS NOT NULL", nil
	case FilterOperatorBetween:
		if len(filter.Values) == 2 {
			return filter.Field + " BETWEEN ? AND ?", filter.Values
		}
	case FilterOperatorNotBetween:
		if len(filter.Values) == 2 {
			return filter.Field + " NOT BETWEEN ? AND ?", filter.Values
		}
	case FilterOperatorContains:
		return filter.Field + " LIKE ?", []interface{}{fmt.Sprintf("%%%v%%", filter.Value)}
	case FilterOperatorNotContains:
		return filter.Field + " NOT LIKE ?", []interface{}{fmt.Sprintf("%%%v%%", filter.Value)}
	case FilterOperatorStartsWith:
		return filter.Field + " LIKE ?", []interface{}{fmt.Sprintf("%v%%", filter.Value)}
	case FilterOperatorEndsWith:
		return filter.Field + " LIKE ?", []interface{}{fmt.Sprintf("%%%v", filter.Value)}
	}
	return "", nil
}

// Utility methods

// Clone creates a deep copy of the pagination
func (p *Pagination) Clone() *Pagination {
	clone := &Pagination{
		Page:         p.Page,
		PageSize:     p.PageSize,
		Offset:       p.Offset,
		Limit:        p.Limit,
		Type:         p.Type,
		Direction:    p.Direction,
		Search:       p.Search,
		IncludeTotal: p.IncludeTotal,
		IncludeCount: p.IncludeCount,
		CreatedAt:    p.CreatedAt,
		UpdatedAt:    time.Now(),
	}

	// Clone cursor
	if p.Cursor != nil {
		clone.Cursor = &CursorInfo{
			After:  p.Cursor.After,
			Before: p.Cursor.Before,
		}
		if p.Cursor.First != nil {
			first := *p.Cursor.First
			clone.Cursor.First = &first
		}
		if p.Cursor.Last != nil {
			last := *p.Cursor.Last
			clone.Cursor.Last = &last
		}
	}

	// Clone sort fields
	if len(p.Sort) > 0 {
		clone.Sort = make([]SortField, len(p.Sort))
		copy(clone.Sort, p.Sort)
	}

	// Clone search fields
	if len(p.SearchFields) > 0 {
		clone.SearchFields = make([]string, len(p.SearchFields))
		copy(clone.SearchFields, p.SearchFields)
	}

	// Clone filters
	if len(p.Filters) > 0 {
		clone.Filters = make([]FilterCondition, len(p.Filters))
		for i, filter := range p.Filters {
			clone.Filters[i] = FilterCondition{
				Field:    filter.Field,
				Operator: filter.Operator,
				Value:    filter.Value,
				Logic:    filter.Logic,
			}
			if len(filter.Values) > 0 {
				clone.Filters[i].Values = make([]interface{}, len(filter.Values))
				copy(clone.Filters[i].Values, filter.Values)
			}
		}
	}

	// Clone metadata
	if p.Metadata != nil {
		clone.Metadata = &PaginationMetadata{
			TotalCount:    p.Metadata.TotalCount,
			FilteredCount: p.Metadata.FilteredCount,
			PageCount:     p.Metadata.PageCount,
			HasNextPage:   p.Metadata.HasNextPage,
			HasPrevPage:   p.Metadata.HasPrevPage,
			StartCursor:   p.Metadata.StartCursor,
			EndCursor:     p.Metadata.EndCursor,
			ExecutionTime: p.Metadata.ExecutionTime,
			CacheHit:      p.Metadata.CacheHit,
		}
		if p.Metadata.CustomFields != nil {
			clone.Metadata.CustomFields = make(map[string]interface{})
			for k, v := range p.Metadata.CustomFields {
				clone.Metadata.CustomFields[k] = v
			}
		}
	}

	return clone
}

// ToMap converts pagination to map representation
func (p *Pagination) ToMap() map[string]interface{} {
	result := map[string]interface{}{
		"page":          p.Page,
		"page_size":     p.PageSize,
		"offset":        p.Offset,
		"limit":         p.Limit,
		"type":          string(p.Type),
		"include_total": p.IncludeTotal,
		"include_count": p.IncludeCount,
		"created_at":    p.CreatedAt,
		"updated_at":    p.UpdatedAt,
	}

	if p.Direction != "" {
		result["direction"] = string(p.Direction)
	}

	if p.Cursor != nil {
		result["cursor"] = map[string]interface{}{
			"after":  p.Cursor.After,
			"before": p.Cursor.Before,
			"first":  p.Cursor.First,
			"last":   p.Cursor.Last,
		}
	}

	if len(p.Sort) > 0 {
		sortMaps := make([]map[string]interface{}, len(p.Sort))
		for i, sort := range p.Sort {
			sortMaps[i] = map[string]interface{}{
				"field":      sort.Field,
				"direction":  string(sort.Direction),
				"nulls_last": sort.NullsLast,
				"priority":   sort.Priority,
			}
		}
		result["sort"] = sortMaps
	}

	if len(p.Filters) > 0 {
		filterMaps := make([]map[string]interface{}, len(p.Filters))
		for i, filter := range p.Filters {
			filterMaps[i] = map[string]interface{}{
				"field":    filter.Field,
				"operator": string(filter.Operator),
				"value":    filter.Value,
				"values":   filter.Values,
				"logic":    filter.Logic,
			}
		}
		result["filters"] = filterMaps
	}

	if p.Search != "" {
		result["search"] = p.Search
		result["search_fields"] = p.SearchFields
	}

	if p.Metadata != nil {
		metadataMap := map[string]interface{}{
			"total_count":    p.Metadata.TotalCount,
			"filtered_count": p.Metadata.FilteredCount,
			"page_count":     p.Metadata.PageCount,
			"has_next_page":  p.Metadata.HasNextPage,
			"has_prev_page":  p.Metadata.HasPrevPage,
			"start_cursor":   p.Metadata.StartCursor,
			"end_cursor":     p.Metadata.EndCursor,
			"execution_time": p.Metadata.ExecutionTime.String(),
			"cache_hit":      p.Metadata.CacheHit,
		}
		if p.Metadata.CustomFields != nil {
			metadataMap["custom_fields"] = p.Metadata.CustomFields
		}
		result["metadata"] = metadataMap
	}

	return result
}

// ToJSON converts pagination to JSON string
func (p *Pagination) ToJSON() (string, error) {
	data, err := json.Marshal(p)
	if err != nil {
		return "", fmt.Errorf("failed to marshal pagination to JSON: %w", err)
	}
	return string(data), nil
}

// ToQueryString converts pagination to URL query string
func (p *Pagination) ToQueryString() string {
	params := make([]string, 0)

	if p.Type == PaginationTypeOffset {
		params = append(params, "page="+strconv.Itoa(p.Page))
		params = append(params, "page_size="+strconv.Itoa(p.PageSize))
	} else {
		params = append(params, "limit="+strconv.Itoa(p.Limit))
		if p.Cursor != nil {
			if p.Cursor.After != "" {
				params = append(params, "after="+p.Cursor.After)
			}
			if p.Cursor.Before != "" {
				params = append(params, "before="+p.Cursor.Before)
			}
		}
	}

	for _, sort := range p.Sort {
		params = append(params, "sort="+sort.Field+":"+string(sort.Direction))
	}

	for _, filter := range p.Filters {
		filterStr := filter.Field + ":" + string(filter.Operator)
		if filter.Value != nil {
			filterStr += ":" + fmt.Sprintf("%v", filter.Value)
		}
		params = append(params, "filter="+filterStr)
	}

	if p.Search != "" {
		params = append(params, "search="+p.Search)
	}

	return strings.Join(params, "&")
}

// Reset resets pagination to default values
func (p *Pagination) Reset() {
	p.Page = 1
	p.PageSize = 10
	p.Offset = 0
	p.Limit = 10
	p.Type = PaginationTypeOffset
	p.Direction = ""
	p.Cursor = nil
	p.Sort = []SortField{}
	p.Filters = []FilterCondition{}
	p.Search = ""
	p.SearchFields = []string{}
	p.Metadata = nil
	p.IncludeTotal = true
	p.IncludeCount = true
	p.UpdatedAt = time.Now()
}

// Validate performs comprehensive validation
func (p *Pagination) Validate() error {
	if !p.IsValid() {
		return fmt.Errorf("invalid pagination parameters")
	}

	if err := p.ValidateSort(); err != nil {
		return fmt.Errorf("invalid sort parameters: %w", err)
	}

	if err := p.ValidateFilters(); err != nil {
		return fmt.Errorf("invalid filter parameters: %w", err)
	}

	return nil
}

// Helper functions

// ParsePageFromString parses page number from string
func ParsePageFromString(pageStr string) int {
	page, err := strconv.Atoi(pageStr)
	if err != nil || page < 1 {
		return 1
	}
	return page
}

// ParsePageSizeFromString parses page size from string
func ParsePageSizeFromString(pageSizeStr string) int {
	pageSize, err := strconv.Atoi(pageSizeStr)
	if err != nil || pageSize < 1 {
		return 10
	}
	if pageSize > 1000 {
		return 1000
	}
	return pageSize
}

// ParseSortFromString parses sort parameter from string (format: "field:direction")
func ParseSortFromString(sortStr string) []SortField {
	if sortStr == "" {
		return []SortField{}
	}

	parts := strings.Split(sortStr, ",")
	sorts := make([]SortField, 0, len(parts))

	for i, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}

		sortParts := strings.Split(part, ":")
		if len(sortParts) < 1 {
			continue
		}

		field := strings.TrimSpace(sortParts[0])
		if field == "" {
			continue
		}

		direction := SortDirectionAsc
		if len(sortParts) > 1 {
			dirStr := strings.ToLower(strings.TrimSpace(sortParts[1]))
			if dirStr == "desc" || dirStr == "descending" {
				direction = SortDirectionDesc
			}
		}

		sorts = append(sorts, SortField{
			Field:     field,
			Direction: direction,
			Priority:  i,
		})
	}

	return sorts
}

// CreateDefaultPagination creates a pagination with default values
func CreateDefaultPagination() *Pagination {
	return NewPagination(1, 10)
}

// CreateLargePagination creates a pagination with larger page size
func CreateLargePagination() *Pagination {
	return NewPagination(1, 100)
}

// CreateSmallPagination creates a pagination with smaller page size
func CreateSmallPagination() *Pagination {
	return NewPagination(1, 5)
}

// PaginationInterface defines the contract for pagination implementations
type PaginationInterface interface {
	// Validation
	IsValid() bool
	Validate() error
	ValidateFilters() error
	ValidateSort() error

	// Calculation
	CalculateOffset() int
	CalculateLimit() int
	CalculatePageCount(totalCount int64) int
	HasNextPage(totalCount int64) bool
	HasPreviousPage() bool

	// Navigation
	NextPage() *Pagination
	PreviousPage() *Pagination
	FirstPage() *Pagination
	LastPage(totalCount int64) *Pagination

	// Sorting and filtering
	AddSort(field string, direction SortDirection)
	RemoveSort(field string)
	ClearSort()
	AddFilter(field string, operator FilterOperator, value interface{})
	AddFilterWithValues(field string, operator FilterOperator, values []interface{})
	RemoveFilter(field string)
	ClearFilters()
	SetSearch(query string, fields []string)
	ClearSearch()

	// Metadata
	SetMetadata(metadata *PaginationMetadata)
	UpdateMetadata(totalCount, filteredCount int64, hasNext, hasPrev bool)
	SetExecutionTime(duration time.Duration)
	SetCacheHit(hit bool)
	SetCursors(start, end string)
	AddCustomField(key string, value interface{})
	GetCustomField(key string) (interface{}, bool)

	// Query building
	BuildSQLOrderBy() string
	BuildSQLWhere() (string, []interface{})

	// Utility
	Clone() *Pagination
	ToMap() map[string]interface{}
	ToJSON() (string, error)
	ToQueryString() string
	Reset()
}

// Ensure Pagination implements PaginationInterface
var _ PaginationInterface = (*Pagination)(nil)
