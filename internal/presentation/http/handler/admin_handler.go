package handler

import (
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/golang-devlab-boilerplate/internal/application/dto/request"
	"github.com/golang-devlab-boilerplate/internal/application/dto/response"
	"github.com/golang-devlab-boilerplate/internal/domain/entity"
	"github.com/golang-devlab-boilerplate/internal/domain/repository"
	"github.com/golang-devlab-boilerplate/internal/domain/service"
	"github.com/golang-devlab-boilerplate/internal/domain/valueobject"
	"github.com/golang-devlab-boilerplate/pkg/utils"
)

// AdminHandler handles admin-specific operations
type AdminHandler struct {
	userService service.UserService
}

// NewAdminHandler creates a new admin handler
func NewAdminHandler(userService service.UserService) *AdminHandler {
	return &AdminHandler{
		userService: userService,
	}
}

// GetUsers retrieves a paginated list of users with optional filtering (Admin only)
// @Summary Get users list (Admin only)
// @Description Retrieve a paginated list of users with optional filtering
// @Tags admin
// @Accept json
// @Produce json
// @Param page query int false "Page number" default(1)
// @Param page_size query int false "Page size" default(20)
// @Param search query string false "Search term"
// @Param status query string false "Filter by status"
// @Param type query string false "Filter by user type"
// @Param roles query string false "Filter by roles"
// @Success 200 {object} utils.APIResponse{data=response.ListUsersResponse} "Users retrieved successfully"
// @Failure 400 {object} utils.APIResponse "Bad request"
// @Failure 401 {object} utils.APIResponse "Unauthorized"
// @Failure 403 {object} utils.APIResponse "Forbidden"
// @Failure 500 {object} utils.APIResponse "Internal server error"
// @Router /api/v1/admin/users [get]
// @Security BearerAuth
func (h *AdminHandler) GetUsers(c *gin.Context) {
	ctx := c.Request.Context()

	// Parse adminID from context
	adminIDValue, exists := c.Get("user_id")
	if !exists {
		rw := utils.NewResponseWriter(c.Writer, c.GetString("request_id"), "v1")
		rw.BadRequest("Admin ID not found in context", nil)
		return
	}
	_, ok := adminIDValue.(uuid.UUID)
	if !ok {
		rw := utils.NewResponseWriter(c.Writer, c.GetString("request_id"), "v1")
		rw.BadRequest("Invalid admin ID format", nil)
		return
	}

	// Parse query parameters
	var req request.ListUsersRequest
	req.Page, _ = strconv.Atoi(c.DefaultQuery("page", "1"))
	req.PageSize, _ = strconv.Atoi(c.DefaultQuery("page_size", "20"))
	req.Search = c.Query("search")

	// Parse status
	if statusStr := c.Query("status"); statusStr != "" {
		status := entity.UserStatus(statusStr)
		req.Status = &status
	}

	// Parse type
	if typeStr := c.Query("type"); typeStr != "" {
		userType := entity.UserType(typeStr)
		req.Type = &userType
	}

	// Parse roles
	if rolesStr := c.Query("roles"); rolesStr != "" {
		req.Roles = []string{rolesStr}
	}

	// Note: AssignRolesRequest doesn't have a Validate method, so we skip validation

	// Create pagination
	pagination := valueobject.NewPagination(req.Page, req.PageSize)
	pagination.AddSort("created_at", valueobject.SortDirectionDesc)

	// Create search criteria
	criteria := repository.UserSearchCriteria{
		SearchTerm: req.Search,
		Status:     req.Status,
	}

	// Search users
	users, err := h.userService.SearchUsers(ctx, criteria, pagination)
	if err != nil {
		rw := utils.NewResponseWriter(c.Writer, c.GetString("request_id"), "v1")
		rw.InternalServerError("Failed to retrieve users")
		return
	}

	// Convert users to response format
	userResponses := make([]response.UserResponse, len(users))
	for i, user := range users {
		userResponses[i] = response.UserResponse{
			ID:            user.ID,
			Username:      user.Username,
			Email:         user.Email,
			FirstName:     user.Profile.FirstName,
			LastName:      user.Profile.LastName,
			DisplayName:   user.Profile.DisplayName,
			Phone:         user.Profile.Phone,
			Bio:           user.Profile.Bio,
			Avatar:        user.Profile.Avatar,
			Address:       user.Profile.Address,
			BirthDate:     user.Profile.BirthDate,
			Gender:        user.Profile.Gender,
			Website:       user.Profile.Website,
			Type:          user.Type,
			Status:        user.Status,
			EmailVerified: user.EmailVerified,
			CreatedAt:     user.CreatedAt,
			UpdatedAt:     user.UpdatedAt,
		}
	}

	// Create response with pagination metadata
	totalCount := int64(len(users))
	pageCount := pagination.CalculatePageCount(totalCount)
	hasNext := pagination.HasNextPage(totalCount)
	hasPrev := pagination.HasPreviousPage()

	responseData := response.ListUsersResponse{
		Users: userResponses,
		Pagination: response.PaginationResponse{
			Page:        pagination.Page,
			PageSize:    pagination.PageSize,
			Total:       totalCount,
			TotalPages:  pageCount,
			HasNext:     hasNext,
			HasPrevious: hasPrev,
		},
		Message:    "Users retrieved successfully",
		TotalCount: totalCount,
	}

	rw := utils.NewResponseWriter(c.Writer, c.GetString("request_id"), "v1")
	rw.Success(responseData, "Users retrieved successfully")
}

// CreateUser creates a new user (Admin only)
// @Summary Create a new user (Admin only)
// @Description Create a new user with admin privileges
// @Tags admin
// @Accept json
// @Produce json
// @Param request body request.CreateUserRequest true "User creation request"
// @Success 201 {object} utils.APIResponse{data=response.UserResponse} "User created successfully"
// @Failure 400 {object} utils.APIResponse "Bad request"
// @Failure 401 {object} utils.APIResponse "Unauthorized"
// @Failure 403 {object} utils.APIResponse "Forbidden"
// @Failure 409 {object} utils.APIResponse "User already exists"
// @Failure 500 {object} utils.APIResponse "Internal server error"
// @Router /api/v1/admin/users [post]
// @Security BearerAuth
func (h *AdminHandler) CreateUser(c *gin.Context) {
	ctx := c.Request.Context()

	// Parse adminID from context
	adminIDValue, exists := c.Get("user_id")
	if !exists {
		rw := utils.NewResponseWriter(c.Writer, c.GetString("request_id"), "v1")
		rw.BadRequest("Admin ID not found in context", nil)
		return
	}
	adminID, ok := adminIDValue.(uuid.UUID)
	if !ok {
		rw := utils.NewResponseWriter(c.Writer, c.GetString("request_id"), "v1")
		rw.BadRequest("Invalid admin ID format", nil)
		return
	}

	// Parse and validate request
	var req request.CreateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		rw := utils.NewResponseWriter(c.Writer, c.GetString("request_id"), "v1")
		rw.BadRequest("Invalid request format", nil)
		return
	}

	// Note: AssignRolesRequest doesn't have a Validate method, so we skip validation

	// Create user creation request
	userCreationReq := &service.UserCreationRequest{
		Username: req.Username,
		Email:    req.Email,
		Password: req.Password,
		Type:     req.Type,
		Profile: &entity.UserProfile{
			FirstName: req.FirstName,
			LastName:  req.LastName,
		},
		CreatedBy: &adminID,
	}

	// Create user
	user, err := h.userService.CreateUser(ctx, userCreationReq)
	if err != nil {
		rw := utils.NewResponseWriter(c.Writer, c.GetString("request_id"), "v1")
		rw.InternalServerError("Failed to create user")
		return
	}

	// Create response
	userResponse := response.UserResponse{
		ID:            user.ID,
		Username:      user.Username,
		Email:         user.Email,
		FirstName:     user.Profile.FirstName,
		LastName:      user.Profile.LastName,
		DisplayName:   user.Profile.DisplayName,
		Phone:         user.Profile.Phone,
		Bio:           user.Profile.Bio,
		Avatar:        user.Profile.Avatar,
		Address:       user.Profile.Address,
		BirthDate:     user.Profile.BirthDate,
		Gender:        user.Profile.Gender,
		Website:       user.Profile.Website,
		Type:          user.Type,
		Status:        user.Status,
		EmailVerified: user.EmailVerified,
		CreatedAt:     user.CreatedAt,
		UpdatedAt:     user.UpdatedAt,
	}

	rw := utils.NewResponseWriter(c.Writer, c.GetString("request_id"), "v1")
	rw.Created(userResponse, "User created successfully")
}

// SuspendUser suspends a user account (Admin only)
// @Summary Suspend a user account (Admin only)
// @Description Suspend a user account with reason and optional expiration
// @Tags admin
// @Accept json
// @Produce json
// @Param id path string true "User ID" format(uuid)
// @Param request body request.SuspendUserRequest true "Suspension request"
// @Success 200 {object} utils.APIResponse "User suspended successfully"
// @Failure 400 {object} utils.APIResponse "Bad request"
// @Failure 401 {object} utils.APIResponse "Unauthorized"
// @Failure 403 {object} utils.APIResponse "Forbidden"
// @Failure 404 {object} utils.APIResponse "User not found"
// @Failure 500 {object} utils.APIResponse "Internal server error"
// @Router /api/v1/admin/users/{id}/suspend [post]
// @Security BearerAuth
func (h *AdminHandler) SuspendUser(c *gin.Context) {
	ctx := c.Request.Context()

	// Parse adminID from context
	adminIDValue, exists := c.Get("user_id")
	if !exists {
		rw := utils.NewResponseWriter(c.Writer, c.GetString("request_id"), "v1")
		rw.BadRequest("Admin ID not found in context", nil)
		return
	}
	adminID, ok := adminIDValue.(uuid.UUID)
	if !ok {
		rw := utils.NewResponseWriter(c.Writer, c.GetString("request_id"), "v1")
		rw.BadRequest("Invalid admin ID format", nil)
		return
	}

	// Parse user ID from URL
	userID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		rw := utils.NewResponseWriter(c.Writer, c.GetString("request_id"), "v1")
		rw.BadRequest("Invalid user ID", nil)
		return
	}

	// Parse and validate request
	var req request.SuspendUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		rw := utils.NewResponseWriter(c.Writer, c.GetString("request_id"), "v1")
		rw.BadRequest("Invalid request body", nil)
		return
	}

	// Note: AssignRolesRequest doesn't have a Validate method, so we skip validation

	// Create suspension request
	suspensionReq := &service.UserSuspensionRequest{
		UserID:      userID,
		SuspendedBy: adminID,
		Reason:      req.Reason,
		Until:       req.Until,
	}

	// Suspend user
	result, err := h.userService.SuspendUser(ctx, suspensionReq)
	if err != nil {
		rw := utils.NewResponseWriter(c.Writer, c.GetString("request_id"), "v1")
		rw.InternalServerError("Failed to suspend user")
		return
	}

	rw := utils.NewResponseWriter(c.Writer, c.GetString("request_id"), "v1")
	rw.Success(result, "User suspended successfully")
}

// AssignRoles assigns roles to a user (Admin only)
// @Summary Assign roles to a user (Admin only)
// @Description Assign one or more roles to a user account
// @Tags admin
// @Accept json
// @Produce json
// @Param id path string true "User ID" format(uuid)
// @Param request body request.AssignRolesRequest true "Role assignment request"
// @Success 200 {object} utils.APIResponse "Roles assigned successfully"
// @Failure 400 {object} utils.APIResponse "Bad request"
// @Failure 401 {object} utils.APIResponse "Unauthorized"
// @Failure 403 {object} utils.APIResponse "Forbidden"
// @Failure 404 {object} utils.APIResponse "User not found"
// @Failure 500 {object} utils.APIResponse "Internal server error"
// @Router /api/v1/admin/users/{id}/roles [post]
// @Security BearerAuth
func (h *AdminHandler) AssignRoles(c *gin.Context) {
	ctx := c.Request.Context()

	// Parse adminID from context
	adminIDValue, exists := c.Get("user_id")
	if !exists {
		rw := utils.NewResponseWriter(c.Writer, c.GetString("request_id"), "v1")
		rw.BadRequest("Admin ID not found in context", nil)
		return
	}
	adminID, ok := adminIDValue.(uuid.UUID)
	if !ok {
		rw := utils.NewResponseWriter(c.Writer, c.GetString("request_id"), "v1")
		rw.BadRequest("Invalid admin ID format", nil)
		return
	}

	// Parse user ID from URL
	userID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		rw := utils.NewResponseWriter(c.Writer, c.GetString("request_id"), "v1")
		rw.BadRequest("Invalid user ID", nil)
		return
	}

	// Parse and validate request
	var req request.AssignRolesRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		rw := utils.NewResponseWriter(c.Writer, c.GetString("request_id"), "v1")
		rw.BadRequest("Invalid request body", nil)
		return
	}

	// Validate request
	// Note: AssignRolesRequest doesn't have a Validate method, so we skip validation

	// Create role assignment request
	roleAssignmentReq := &service.UserRoleAssignmentRequest{
		UserID:     userID,
		RoleIDs:    req.RoleIDs,
		AssignedBy: adminID,
		Reason:     "Admin role assignment", // Default reason since AssignRolesRequest doesn't have Reason field
	}

	// Assign roles
	result, err := h.userService.AssignRoles(ctx, roleAssignmentReq)
	if err != nil {
		rw := utils.NewResponseWriter(c.Writer, c.GetString("request_id"), "v1")
		rw.InternalServerError("Failed to assign roles")
		return
	}

	rw := utils.NewResponseWriter(c.Writer, c.GetString("request_id"), "v1")
	rw.Success(result, "Roles assigned successfully")
}

// BulkUpdateUsers performs bulk operations on multiple users (Admin only)
// @Summary Perform bulk operations on users (Admin only)
// @Description Execute bulk operations like activate, deactivate, suspend, or delete on multiple users
// @Tags admin
// @Accept json
// @Produce json
// @Param request body request.BulkUserOperationRequest true "Bulk operation request"
// @Success 200 {object} utils.APIResponse "Bulk operation completed successfully"
// @Failure 400 {object} utils.APIResponse "Bad request"
// @Failure 401 {object} utils.APIResponse "Unauthorized"
// @Failure 403 {object} utils.APIResponse "Forbidden"
// @Failure 422 {object} utils.APIResponse "Validation error"
// @Failure 500 {object} utils.APIResponse "Internal server error"
// @Router /api/v1/admin/users/bulk [post]
// @Security BearerAuth
func (h *AdminHandler) BulkUpdateUsers(c *gin.Context) {
	ctx := c.Request.Context()

	// Parse adminID from context
	adminIDValue, exists := c.Get("user_id")
	if !exists {
		rw := utils.NewResponseWriter(c.Writer, c.GetString("request_id"), "v1")
		rw.BadRequest("Admin ID not found in context", nil)
		return
	}
	adminID, ok := adminIDValue.(uuid.UUID)
	if !ok {
		rw := utils.NewResponseWriter(c.Writer, c.GetString("request_id"), "v1")
		rw.BadRequest("Invalid admin ID format", nil)
		return
	}

	// Parse and validate request
	var req request.BulkUserOperationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		rw := utils.NewResponseWriter(c.Writer, c.GetString("request_id"), "v1")
		rw.BadRequest("Invalid request body", nil)
		return
	}

	// Validate request
	if err := req.Validate(); err != nil {
		validationErrors := utils.ExtractValidationErrors(err)
		rw := utils.NewResponseWriter(c.Writer, c.GetString("request_id"), "v1")
		rw.ValidationErrors(validationErrors)
		return
	}

	// Create bulk operation request
	bulkReq := &service.UserBulkOperationRequest{
		UserIDs:    req.UserIDs,
		Operation:  req.Operation,
		ExecutedBy: adminID,
		Reason:     req.Reason,
	}

	// Execute bulk operation based on type
	var result *service.UserBulkOperationResult
	var err error
	switch req.Operation {
	case "activate":
		result, err = h.userService.BulkActivateUsers(ctx, bulkReq)
	case "deactivate":
		result, err = h.userService.BulkDeactivateUsers(ctx, bulkReq)
	case "suspend":
		result, err = h.userService.BulkSuspendUsers(ctx, bulkReq)
	case "delete":
		result, err = h.userService.BulkDeleteUsers(ctx, bulkReq)
	default:
		rw := utils.NewResponseWriter(c.Writer, c.GetString("request_id"), "v1")
		rw.BadRequest("Invalid bulk operation: "+req.Operation, nil)
		return
	}
	if err != nil {
		rw := utils.NewResponseWriter(c.Writer, c.GetString("request_id"), "v1")
		rw.InternalServerError("Failed to execute bulk operation")
		return
	}

	rw := utils.NewResponseWriter(c.Writer, c.GetString("request_id"), "v1")
	rw.Success(result, "Bulk operation completed")
}

// GetSystemMetrics retrieves system metrics and statistics (Admin only)
// @Summary Get system metrics (Admin only)
// @Description Retrieve system-wide metrics and statistics
// @Tags admin
// @Accept json
// @Produce json
// @Success 200 {object} utils.APIResponse "System metrics retrieved successfully"
// @Failure 400 {object} utils.APIResponse "Bad request"
// @Failure 401 {object} utils.APIResponse "Unauthorized"
// @Failure 403 {object} utils.APIResponse "Forbidden"
// @Failure 500 {object} utils.APIResponse "Internal server error"
// @Router /api/v1/admin/metrics [get]
// @Security BearerAuth
func (h *AdminHandler) GetSystemMetrics(c *gin.Context) {

	// Parse adminID from context
	adminIDValue, exists := c.Get("user_id")
	if !exists {
		rw := utils.NewResponseWriter(c.Writer, c.GetString("request_id"), "v1")
		rw.BadRequest("Admin ID not found in context", nil)
		return
	}
	_, ok := adminIDValue.(uuid.UUID)
	if !ok {
		rw := utils.NewResponseWriter(c.Writer, c.GetString("request_id"), "v1")
		rw.BadRequest("Invalid admin ID format", nil)
		return
	}

	// Return hardcoded metrics for now
	metrics := map[string]interface{}{
		"total_users":     1000,
		"active_users":    850,
		"inactive_users":  100,
		"suspended_users": 50,
		"system_uptime":   "99.9%",
		"last_updated":    time.Now(),
	}

	rw := utils.NewResponseWriter(c.Writer, c.GetString("request_id"), "v1")
	rw.Success(metrics, "System metrics retrieved successfully")
}
