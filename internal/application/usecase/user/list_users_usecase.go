package user

import (
	"context"
	"fmt"
	"time"

	"github.com/golang-devlab-boilerplate/internal/application/dto/request"
	"github.com/golang-devlab-boilerplate/internal/application/dto/response"
	"github.com/golang-devlab-boilerplate/internal/application/mapper"
	"github.com/golang-devlab-boilerplate/internal/domain/entity"
	"github.com/golang-devlab-boilerplate/internal/domain/repository"
	"github.com/golang-devlab-boilerplate/internal/domain/service"
	"github.com/golang-devlab-boilerplate/internal/domain/valueobject"
	"github.com/golang-devlab-boilerplate/pkg/errors"
	"github.com/golang-devlab-boilerplate/pkg/logger"
)

// ListUsersUseCase handles listing users with pagination, filtering, and sorting
type ListUsersUseCase struct {
	userRepo     repository.UserRepository
	userService  service.UserService
	cacheService service.CacheService
	mapper       *mapper.UserMapper
	logger       logger.Logger
}

// NewListUsersUseCase creates a new ListUsersUseCase instance
func NewListUsersUseCase(
	userRepo repository.UserRepository,
	userService service.UserService,
	cacheService service.CacheService,
	mapper *mapper.UserMapper,
	logger logger.Logger,
) *ListUsersUseCase {
	return &ListUsersUseCase{
		userRepo:     userRepo,
		userService:  userService,
		cacheService: cacheService,
		mapper:       mapper,
		logger:       logger,
	}
}

// ListUsers retrieves a paginated list of users with filtering and sorting
func (uc *ListUsersUseCase) ListUsers(ctx context.Context, req *request.ListUsersRequest) (*response.ListUsersResponse, error) {
	// Validate request
	if err := uc.validateListRequest(req); err != nil {
		return nil, err
	}

	// Apply defaults
	uc.applyDefaults(req)

	// Check cache first for common queries
	cacheKey := uc.buildCacheKey(req)
	if cachedResponse, err := uc.getCachedResponse(ctx, cacheKey); err == nil && cachedResponse != nil {
		uc.logger.Debug("Users list retrieved from cache", logger.Fields{
			"cache_key": cacheKey,
			"page":      req.Page,
			"page_size": req.PageSize,
		})
		return cachedResponse, nil
	}

	// Convert request to domain query
	query := uc.buildListQuery(req)

	// Get users from repository
	var users []*entity.User
	var err error

	if uc.hasFilters(req) {
		// Use search method for filtered queries
		criteria := uc.buildSearchCriteria(req)
		users, err = uc.userRepo.Search(ctx, criteria, query.Pagination)
	} else {
		// Use list method for simple pagination
		users, err = uc.userRepo.List(ctx, query.Pagination)
	}

	if err != nil {
		uc.logger.Error("Failed to list users", logger.Fields{
			"error":       err.Error(),
			"has_filters": uc.hasFilters(req),
		})
		return nil, errors.NewInternalError("failed to retrieve users: " + err.Error())
	}

	// Get total count
	var totalCount int64
	if uc.hasFilters(req) {
		criteria := uc.buildSearchCriteria(req)
		totalCount, err = uc.userRepo.CountByCriteria(ctx, criteria)
	} else {
		totalCount, err = uc.userRepo.Count(ctx)
	}
	if err != nil {
		uc.logger.Warn("Failed to get total count", logger.Fields{
			"error": err.Error(),
		})
		// Continue with estimated count
		totalCount = int64(len(users))
	}

	// Get filtered count if filters are applied
	filteredCount := totalCount
	if uc.hasFilters(req) {
		// For filtered queries, get the actual filtered count
		filteredCount = int64(len(users))
	}

	// Convert to response DTOs
	userResponses := make([]response.UserResponse, len(users))
	for i, user := range users {
		if userResp := uc.mapper.ToUserResponse(user); userResp != nil {
			userResponses[i] = *userResp
		}
	}

	// Build pagination response
	paginationResp := uc.buildPaginationResponse(req, totalCount)

	// Build applied filters map
	appliedFilters := uc.buildAppliedFilters(req)

	// Create response
	response := &response.ListUsersResponse{
		Users:          userResponses,
		Pagination:     paginationResp,
		Message:        "Users retrieved successfully",
		TotalCount:     totalCount,
		FilteredCount:  filteredCount,
		AppliedFilters: appliedFilters,
	}

	// Cache the response for common queries
	if uc.shouldCacheResponse(req) {
		if err := uc.cacheResponse(ctx, cacheKey, response); err != nil {
			uc.logger.Warn("Failed to cache users list", logger.Fields{
				"error":     err.Error(),
				"cache_key": cacheKey,
			})
		}
	}

	// Log successful retrieval
	uc.logger.Info("Users listed successfully", logger.Fields{
		"total_count":    totalCount,
		"filtered_count": filteredCount,
		"page":           req.Page,
		"page_size":      req.PageSize,
		"has_filters":    uc.hasFilters(req),
	})

	return response, nil
}

// validateListRequest validates the list users request
func (uc *ListUsersUseCase) validateListRequest(req *request.ListUsersRequest) error {
	if req == nil {
		return errors.NewValidationError("request cannot be nil")
	}

	// Validate pagination parameters
	if req.Page < 1 {
		return errors.NewValidationError("page must be greater than 0")
	}

	if req.PageSize < 1 || req.PageSize > 1000 {
		return errors.NewValidationError("page_size must be between 1 and 1000")
	}

	// Validate sort parameters
	if req.SortBy != "" {
		allowedSortFields := []string{"id", "username", "email", "first_name", "last_name", "status", "type", "created_at", "updated_at", "last_login_at"}
		valid := false
		for _, field := range allowedSortFields {
			if req.SortBy == field {
				valid = true
				break
			}
		}
		if !valid {
			return errors.NewValidationError("invalid sort_by field: " + req.SortBy)
		}
	}

	if req.SortDir != "" && req.SortDir != "asc" && req.SortDir != "desc" {
		return errors.NewValidationError("sort_dir must be 'asc' or 'desc'")
	}

	return nil
}

// applyDefaults applies default values to the request
func (uc *ListUsersUseCase) applyDefaults(req *request.ListUsersRequest) {
	if req.Page < 1 {
		req.Page = 1
	}
	if req.PageSize < 1 {
		req.PageSize = 20
	}
	if req.PageSize > 1000 {
		req.PageSize = 1000
	}
	if req.SortBy == "" {
		req.SortBy = "created_at"
	}
	if req.SortDir == "" {
		req.SortDir = "desc"
	}
}

// buildListQuery converts the request to a domain query object
func (uc *ListUsersUseCase) buildListQuery(req *request.ListUsersRequest) *valueobject.ListUsersQuery {
	query := &valueobject.ListUsersQuery{
		Search: &req.Search,
	}

	// Add status filter
	if req.Status != nil {
		status := string(*req.Status)
		query.Status = &status
	}

	// Add type filter
	if req.Type != nil {
		userType := string(*req.Type)
		query.UserType = &userType
	}

	// Add date filters
	if req.CreatedAfter != nil {
		query.CreatedAfter = req.CreatedAfter
	}
	if req.CreatedBefore != nil {
		query.CreatedBefore = req.CreatedBefore
	}
	if req.LastLoginAfter != nil {
		query.LastLoginAfter = req.LastLoginAfter
	}
	if req.LastLoginBefore != nil {
		query.LastLoginBefore = req.LastLoginBefore
	}

	// Build pagination
	query.Pagination = &valueobject.Pagination{
		Page:     req.Page,
		PageSize: req.PageSize,
		Offset:   (req.Page - 1) * req.PageSize,
		Limit:    req.PageSize,
		Type:     valueobject.PaginationTypeOffset,
		Sort: []valueobject.SortField{
			{
				Field:     req.SortBy,
				Direction: valueobject.SortDirection(req.SortDir),
				NullsLast: true,
				Priority:  1,
			},
		},
		Search: req.Search,
	}

	// Add filters
	if req.EmailVerified != nil {
		query.Pagination.Filters = append(query.Pagination.Filters, valueobject.FilterCondition{
			Field:    "email_verified",
			Operator: valueobject.FilterOperatorEqual,
			Value:    *req.EmailVerified,
			Logic:    "AND",
		})
	}

	// Add role filters
	if len(req.Roles) > 0 {
		query.Pagination.Filters = append(query.Pagination.Filters, valueobject.FilterCondition{
			Field:    "roles",
			Operator: valueobject.FilterOperatorIn,
			Values:   uc.stringSliceToInterfaceSlice(req.Roles),
			Logic:    "AND",
		})
	}

	// Add organization filter
	if req.OrganizationID != nil {
		query.Pagination.Filters = append(query.Pagination.Filters, valueobject.FilterCondition{
			Field:    "organization_id",
			Operator: valueobject.FilterOperatorEqual,
			Value:    req.OrganizationID.String(),
			Logic:    "AND",
		})
	}

	return query
}

// buildPaginationResponse creates the pagination response
func (uc *ListUsersUseCase) buildPaginationResponse(req *request.ListUsersRequest, totalCount int64) response.PaginationResponse {
	totalPages := int(totalCount / int64(req.PageSize))
	if totalCount%int64(req.PageSize) > 0 {
		totalPages++
	}

	hasNext := req.Page < totalPages
	hasPrevious := req.Page > 1

	paginationResp := response.PaginationResponse{
		Page:        req.Page,
		PageSize:    req.PageSize,
		Total:       totalCount,
		TotalPages:  totalPages,
		HasNext:     hasNext,
		HasPrevious: hasPrevious,
	}

	if hasNext {
		nextPage := req.Page + 1
		paginationResp.NextPage = &nextPage
	}

	if hasPrevious {
		prevPage := req.Page - 1
		paginationResp.PreviousPage = &prevPage
	}

	return paginationResp
}

// buildAppliedFilters creates a map of applied filters for the response
func (uc *ListUsersUseCase) buildAppliedFilters(req *request.ListUsersRequest) map[string]interface{} {
	filters := make(map[string]interface{})

	if req.Search != "" {
		filters["search"] = req.Search
	}
	if req.Status != nil {
		filters["status"] = string(*req.Status)
	}
	if req.Type != nil {
		filters["type"] = string(*req.Type)
	}
	if req.EmailVerified != nil {
		filters["email_verified"] = *req.EmailVerified
	}
	if len(req.Roles) > 0 {
		filters["roles"] = req.Roles
	}
	if req.OrganizationID != nil {
		filters["organization_id"] = req.OrganizationID.String()
	}
	if req.CreatedAfter != nil {
		filters["created_after"] = req.CreatedAfter.Format(time.RFC3339)
	}
	if req.CreatedBefore != nil {
		filters["created_before"] = req.CreatedBefore.Format(time.RFC3339)
	}
	if req.LastLoginAfter != nil {
		filters["last_login_after"] = req.LastLoginAfter.Format(time.RFC3339)
	}
	if req.LastLoginBefore != nil {
		filters["last_login_before"] = req.LastLoginBefore.Format(time.RFC3339)
	}
	if req.SortBy != "created_at" || req.SortDir != "desc" {
		filters["sort"] = map[string]string{
			"by":  req.SortBy,
			"dir": req.SortDir,
		}
	}

	return filters
}

// hasFilters checks if any filters are applied
// Note: Only checks for filters supported by the minimized UserSearchCriteria
func (uc *ListUsersUseCase) hasFilters(req *request.ListUsersRequest) bool {
	return req.Search != "" || req.Status != nil
}

// shouldCacheResponse determines if the response should be cached
func (uc *ListUsersUseCase) shouldCacheResponse(req *request.ListUsersRequest) bool {
	// Cache simple queries without complex filters
	return !uc.hasFilters(req) && req.Page <= 10 // Only cache first 10 pages of unfiltered results
}

// buildCacheKey creates a cache key for the request
func (uc *ListUsersUseCase) buildCacheKey(req *request.ListUsersRequest) string {
	return fmt.Sprintf("users:list:page:%d:size:%d:sort:%s:%s:search:%s",
		req.Page, req.PageSize, req.SortBy, req.SortDir, req.Search)
}

// getCachedResponse retrieves cached response
func (uc *ListUsersUseCase) getCachedResponse(ctx context.Context, key string) (*response.ListUsersResponse, error) {
	data, err := uc.cacheService.Get(ctx, key)
	if err != nil {
		return nil, err
	}

	// Type assert to ListUsersResponse
	if cachedResponse, ok := data.(*response.ListUsersResponse); ok {
		return cachedResponse, nil
	}

	return nil, errors.NewInternalError("invalid cached data type")
}

// cacheResponse stores response in cache
func (uc *ListUsersUseCase) cacheResponse(ctx context.Context, key string, response *response.ListUsersResponse) error {
	cacheTTL := time.Minute * 5 // 5 minutes cache for list queries
	return uc.cacheService.Set(ctx, key, response, &service.CacheOptions{
		TTL: &cacheTTL,
	})
}

// stringSliceToInterfaceSlice converts []string to []interface{}
func (uc *ListUsersUseCase) stringSliceToInterfaceSlice(slice []string) []interface{} {
	result := make([]interface{}, len(slice))
	for i, v := range slice {
		result[i] = v
	}
	return result
}

// buildSearchCriteria converts request to UserSearchCriteria
func (uc *ListUsersUseCase) buildSearchCriteria(req *request.ListUsersRequest) repository.UserSearchCriteria {
	criteria := repository.UserSearchCriteria{
		SearchTerm: req.Search,
	}

	// Add status filter
	if req.Status != nil {
		criteria.Status = req.Status
	}

	// Note: Other filters like Type, CreatedAfter, CreatedBefore, LastLoginAfter,
	// LastLoginBefore, EmailVerified, and RoleNames are not supported in the
	// minimized UserSearchCriteria interface. These filters should be handled
	// at the application layer or through different query methods.

	return criteria
}
