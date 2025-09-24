package utils

import (
	"fmt"
	"math"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

// PaginationRequest represents pagination parameters from request
type PaginationRequest struct {
	Page     int    `json:"page" form:"page" query:"page"`
	Limit    int    `json:"limit" form:"limit" query:"limit"`
	Sort     string `json:"sort" form:"sort" query:"sort"`
	Order    string `json:"order" form:"order" query:"order"`
	Search   string `json:"search" form:"search" query:"search"`
	Filters  map[string]interface{} `json:"filters,omitempty"`
}

// PaginationResponse represents pagination metadata in response
type PaginationResponse struct {
	Page         int   `json:"page"`
	Limit        int   `json:"limit"`
	Total        int64 `json:"total"`
	TotalPages   int   `json:"total_pages"`
	HasNext      bool  `json:"has_next"`
	HasPrevious  bool  `json:"has_previous"`
	NextPage     *int  `json:"next_page,omitempty"`
	PreviousPage *int  `json:"previous_page,omitempty"`
}

// PaginatedResponse represents a paginated API response
type PaginatedResponse struct {
	Data       interface{}          `json:"data"`
	Pagination *PaginationResponse  `json:"pagination"`
	Meta       map[string]interface{} `json:"meta,omitempty"`
}

// Result represents a generic paginated result
type Result[T any] struct {
	Data       []T                 `json:"data"`
	Pagination *PaginationResponse `json:"pagination"`
	Meta       map[string]interface{} `json:"meta,omitempty"`
}

// NewResult creates a new paginated result
func NewResult[T any](data []T, req *PaginationRequest, total int64) *Result[T] {
	return &Result[T]{
		Data:       data,
		Pagination: NewPaginationResponse(req.Page, req.Limit, total),
	}
}

// Constants for pagination defaults and limits
const (
	DefaultPage      = 1
	DefaultLimit     = 20
	MaxLimit         = 100
	MinLimit         = 1
	DefaultSort      = "created_at"
	DefaultOrder     = "desc"
)

// ValidOrders contains allowed sort orders
var ValidOrders = []string{"asc", "desc", "ASC", "DESC"}

// ParsePaginationFromRequest extracts pagination parameters from HTTP request
func ParsePaginationFromRequest(r *http.Request) *PaginationRequest {
	query := r.URL.Query()
	
	pagination := &PaginationRequest{
		Page:    parseIntWithDefault(query.Get("page"), DefaultPage),
		Limit:   parseIntWithDefault(query.Get("limit"), DefaultLimit),
		Sort:    parseStringWithDefault(query.Get("sort"), DefaultSort),
		Order:   parseStringWithDefault(query.Get("order"), DefaultOrder),
		Search:  strings.TrimSpace(query.Get("search")),
		Filters: parseFiltersFromQuery(query),
	}
	
	// Validate and normalize pagination parameters
	pagination.Normalize()
	
	return pagination
}

// Normalize validates and normalizes pagination parameters
func (p *PaginationRequest) Normalize() {
	// Validate page
	if p.Page < 1 {
		p.Page = DefaultPage
	}
	
	// Validate limit
	if p.Limit < MinLimit {
		p.Limit = DefaultLimit
	} else if p.Limit > MaxLimit {
		p.Limit = MaxLimit
	}
	
	// Validate sort field (basic sanitization)
	if p.Sort == "" {
		p.Sort = DefaultSort
	} else {
		// Remove potentially dangerous characters
		p.Sort = sanitizeSortField(p.Sort)
	}
	
	// Validate order
	if !isValidOrder(p.Order) {
		p.Order = DefaultOrder
	}
	
	// Normalize order to lowercase
	p.Order = strings.ToLower(p.Order)
}

// GetOffset calculates the database offset based on page and limit
func (p *PaginationRequest) GetOffset() int {
	return (p.Page - 1) * p.Limit
}

// GetSQLOrderBy returns SQL ORDER BY clause
func (p *PaginationRequest) GetSQLOrderBy() string {
	if p.Sort == "" {
		return fmt.Sprintf("%s %s", DefaultSort, strings.ToUpper(DefaultOrder))
	}
	return fmt.Sprintf("%s %s", p.Sort, strings.ToUpper(p.Order))
}

// NewPaginationResponse creates pagination metadata
func NewPaginationResponse(page, limit int, total int64) *PaginationResponse {
	totalPages := int(math.Ceil(float64(total) / float64(limit)))
	
	response := &PaginationResponse{
		Page:        page,
		Limit:       limit,
		Total:       total,
		TotalPages:  totalPages,
		HasNext:     page < totalPages,
		HasPrevious: page > 1,
	}
	
	// Set next page if available
	if response.HasNext {
		nextPage := page + 1
		response.NextPage = &nextPage
	}
	
	// Set previous page if available
	if response.HasPrevious {
		prevPage := page - 1
		response.PreviousPage = &prevPage
	}
	
	return response
}

// CreatePaginatedResponse is a convenience function to create paginated response
func CreatePaginatedResponse(data interface{}, req *PaginationRequest, total int64, meta map[string]interface{}) *PaginatedResponse {
	pagination := NewPaginationResponse(req.Page, req.Limit, total)
	return &PaginatedResponse{
		Data:       data,
		Pagination: pagination,
		Meta:       meta,
	}
}

// Helper functions

func parseIntWithDefault(value string, defaultValue int) int {
	if value == "" {
		return defaultValue
	}
	
	if parsed, err := strconv.Atoi(value); err == nil {
		return parsed
	}
	
	return defaultValue
}

func parseStringWithDefault(value, defaultValue string) string {
	if strings.TrimSpace(value) == "" {
		return defaultValue
	}
	return strings.TrimSpace(value)
}

func parseFiltersFromQuery(values url.Values) map[string]interface{} {
	filters := make(map[string]interface{})
	
	for key, value := range values {
		// Skip pagination parameters
		if key == "page" || key == "limit" || key == "sort" || key == "order" || key == "search" {
			continue
		}
		
		// Handle filter parameters (prefix with filter_)
		if strings.HasPrefix(key, "filter_") {
			filterKey := strings.TrimPrefix(key, "filter_")
			if len(value) > 0 {
				filters[filterKey] = value[0]
			}
		}
	}
	
	return filters
}

func sanitizeSortField(field string) string {
	// Remove potentially dangerous characters
	field = strings.ReplaceAll(field, ";", "")
	field = strings.ReplaceAll(field, "--", "")
	field = strings.ReplaceAll(field, "/*", "")
	field = strings.ReplaceAll(field, "*/", "")
	field = strings.ReplaceAll(field, "'", "")
	field = strings.ReplaceAll(field, "\"", "")
	
	// Only allow alphanumeric, underscore, and dot
	allowed := ""
	for _, char := range field {
		if (char >= 'a' && char <= 'z') || (char >= 'A' && char <= 'Z') || 
		   (char >= '0' && char <= '9') || char == '_' || char == '.' {
			allowed += string(char)
		}
	}
	
	return allowed
}

func isValidOrder(order string) bool {
	for _, validOrder := range ValidOrders {
		if strings.EqualFold(order, validOrder) {
			return true
		}
	}
	return false
}