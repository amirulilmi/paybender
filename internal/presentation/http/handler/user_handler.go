package handler

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"

	"github.com/golang-devlab-boilerplate/internal/application/dto/request"
	"github.com/golang-devlab-boilerplate/internal/application/usecase/user"
	"github.com/golang-devlab-boilerplate/internal/domain/entity"
	"github.com/golang-devlab-boilerplate/internal/domain/errors"
	"github.com/golang-devlab-boilerplate/pkg/logger"
	"github.com/golang-devlab-boilerplate/pkg/metrics"
	"github.com/golang-devlab-boilerplate/pkg/utils"
)

// UserHandler handles HTTP requests for user management
type UserHandler struct {
	createUserUseCase *user.CreateUserUseCase
	updateUserUseCase *user.UpdateUserUseCase
	getUserUseCase    *user.GetUserUseCase
	deleteUserUseCase *user.DeleteUserUseCase
	listUsersUseCase  *user.ListUsersUseCase
	validator         *validator.Validate
	logger            logger.Logger
	metrics           metrics.Metrics
}

// NewUserHandler creates a new UserHandler instance
func NewUserHandler(
	createUserUseCase *user.CreateUserUseCase,
	updateUserUseCase *user.UpdateUserUseCase,
	getUserUseCase *user.GetUserUseCase,
	deleteUserUseCase *user.DeleteUserUseCase,
	listUsersUseCase *user.ListUsersUseCase,
	validator *validator.Validate,
	logger logger.Logger,
	metrics metrics.Metrics,
) *UserHandler {
	return &UserHandler{
		createUserUseCase: createUserUseCase,
		updateUserUseCase: updateUserUseCase,
		getUserUseCase:    getUserUseCase,
		deleteUserUseCase: deleteUserUseCase,
		listUsersUseCase:  listUsersUseCase,
		validator:         validator,
		logger:            logger,
		metrics:           metrics,
	}
}

// CreateUser handles user creation requests
// @Summary Create a new user
// @Description Create a new user account with the provided information
// @Tags users
// @Accept json
// @Produce json
// @Param request body request.CreateUserRequest true "User creation request"
// @Success 201 {object} utils.APIResponse{data=entity.User} "User created successfully"
// @Failure 400 {object} utils.APIResponse "Bad request"
// @Failure 409 {object} utils.APIResponse "User already exists"
// @Failure 422 {object} utils.APIResponse "Validation error"
// @Failure 500 {object} utils.APIResponse "Internal server error"
// @Router /api/v1/users [post]
// @Security BearerAuth
func (h *UserHandler) CreateUser(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 30*time.Second)
	defer cancel()

	start := time.Now()
	defer func() {
		h.metrics.RecordHTTPRequest(c.Request.Method, c.Request.URL.Path, "200", time.Since(start), 0, 0)
	}()

	// Parse request
	req, err := h.parseCreateUserRequest(c)
	if err != nil {
		h.respondWithError(c, err, http.StatusBadRequest)
		return
	}

	// Validate request
	if err := h.validator.Struct(req); err != nil {
		h.respondWithError(c, errors.NewValidationError("VALIDATION_FAILED", "Request validation failed"), http.StatusBadRequest)
		return
	}

	// Execute use case
	resp, err := h.createUserUseCase.Execute(ctx, req)
	if err != nil {
		h.respondWithError(c, err, http.StatusBadRequest)
		return
	}
	h.respondWithSuccess(c, resp, "User created successfully", http.StatusCreated)
}

// UpdateUser handles user update requests
// @Summary Update an existing user
// @Description Update user information by user ID
// @Tags users
// @Accept json
// @Produce json
// @Param id path string true "User ID" format(uuid)
// @Param request body request.UpdateUserRequest true "User update request"
// @Success 200 {object} utils.APIResponse{data=entity.User} "User updated successfully"
// @Failure 400 {object} utils.APIResponse "Bad request"
// @Failure 404 {object} utils.APIResponse "User not found"
// @Failure 422 {object} utils.APIResponse "Validation error"
// @Failure 500 {object} utils.APIResponse "Internal server error"
// @Router /api/v1/users/{id} [put]
// @Security BearerAuth
func (h *UserHandler) UpdateUser(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 30*time.Second)
	defer cancel()

	start := time.Now()
	defer func() {
		h.metrics.RecordHTTPRequest(c.Request.Method, c.Request.URL.Path, "200", time.Since(start), 0, 0)
	}()

	// Parse user ID from path
	userID, err := h.parseUserIDFromPath(c)
	if err != nil {
		h.respondWithError(c, err, http.StatusBadRequest)
		return
	}

	// Parse request
	req, err := h.parseUpdateUserRequest(c)
	if err != nil {
		h.respondWithError(c, err, http.StatusBadRequest)
		return
	}

	// Validate request
	if err := h.validator.Struct(req); err != nil {
		h.respondWithError(c, errors.NewValidationError("VALIDATION_FAILED", "Request validation failed"), http.StatusBadRequest)
		return
	}

	// Execute use case
	resp, err := h.updateUserUseCase.UpdateUser(ctx, userID, req)
	if err != nil {
		h.respondWithError(c, err, h.getErrorStatusCode(err))
		return
	}

	h.respondWithSuccess(c, resp, "User updated successfully", http.StatusOK)
}

// GetUser handles user retrieval requests
// @Summary Get user by ID
// @Description Retrieve user information by user ID
// @Tags users
// @Accept json
// @Produce json
// @Param id path string true "User ID" format(uuid)
// @Param include_roles query bool false "Include user roles"
// @Param include_permissions query bool false "Include user permissions"
// @Param include_audit_log query bool false "Include user audit log"
// @Param include_stats query bool false "Include user statistics"
// @Success 200 {object} utils.APIResponse{data=entity.User} "User retrieved successfully"
// @Failure 400 {object} utils.APIResponse "Bad request"
// @Failure 404 {object} utils.APIResponse "User not found"
// @Failure 500 {object} utils.APIResponse "Internal server error"
// @Router /api/v1/users/{id} [get]
// @Security BearerAuth
func (h *UserHandler) GetUser(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 30*time.Second)
	defer cancel()

	start := time.Now()
	defer func() {
		h.metrics.RecordHTTPRequest(c.Request.Method, c.Request.URL.Path, "200", time.Since(start), 0, 0)
	}()

	// Parse user ID from path
	userID, err := h.parseUserIDFromPath(c)
	if err != nil {
		h.respondWithError(c, err, http.StatusBadRequest)
		return
	}

	// Parse query parameters
	req := &request.GetUserRequest{
		UserID:             userID,
		IncludeRoles:       h.parseBoolQuery(c, "include_roles", false),
		IncludePermissions: h.parseBoolQuery(c, "include_permissions", false),
		IncludeAuditLog:    h.parseBoolQuery(c, "include_audit_log", false),
		IncludeStats:       h.parseBoolQuery(c, "include_stats", false),
	}

	// Validate request
	if err := h.validator.Struct(req); err != nil {
		h.respondWithError(c, errors.NewValidationError("VALIDATION_FAILED", "Request validation failed"), http.StatusBadRequest)
		return
	}

	// Execute use case
	resp, err := h.getUserUseCase.GetUser(ctx, req)
	if err != nil {
		h.respondWithError(c, err, h.getErrorStatusCode(err))
		return
	}

	h.respondWithSuccess(c, resp, "User retrieved successfully", http.StatusOK)
}

// DeleteUser handles user deletion requests
// @Summary Delete user by ID
// @Description Delete user by user ID (soft delete)
// @Tags users
// @Accept json
// @Produce json
// @Param id path string true "User ID" format(uuid)
// @Param soft_delete query bool false "Perform soft delete (default: true)"
// @Param reason query string false "Reason for deletion"
// @Success 200 {object} utils.APIResponse{data=string} "User deleted successfully"
// @Failure 400 {object} utils.APIResponse "Bad request"
// @Failure 404 {object} utils.APIResponse "User not found"
// @Failure 500 {object} utils.APIResponse "Internal server error"
// @Router /api/v1/users/{id} [delete]
// @Security BearerAuth
func (h *UserHandler) DeleteUser(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 30*time.Second)
	defer cancel()

	start := time.Now()
	defer func() {
		h.metrics.RecordHTTPRequest(c.Request.Method, c.Request.URL.Path, "200", time.Since(start), 0, 0)
	}()

	// Parse user ID from path
	userID, err := h.parseUserIDFromPath(c)
	if err != nil {
		h.respondWithError(c, err, http.StatusBadRequest)
		return
	}

	// Parse query parameters
	req := &request.DeleteUserRequest{
		UserID:     userID,
		HardDelete: !h.parseBoolQuery(c, "soft_delete", true),
		Reason:     c.Query("reason"),
	}

	// Validate request
	if err := h.validator.Struct(req); err != nil {
		h.respondWithError(c, errors.NewValidationError("VALIDATION_FAILED", "Request validation failed"), http.StatusBadRequest)
		return
	}

	// Execute use case
	resp, err := h.deleteUserUseCase.DeleteUser(ctx, req)
	if err != nil {
		h.respondWithError(c, err, h.getErrorStatusCode(err))
		return
	}

	h.respondWithSuccess(c, resp, "User deleted successfully", http.StatusOK)
}

// ListUsers handles user listing requests with pagination and filtering
// @Summary List users with pagination and filtering
// @Description Retrieve a paginated list of users with optional filtering and sorting
// @Tags users
// @Accept json
// @Produce json
// @Param page query int false "Page number (1-based)" default(1)
// @Param page_size query int false "Page size (1-1000)" default(20)
// @Param search query string false "Search term for username, email, first name, or last name"
// @Param status query string false "Filter by user status" Enums(active, inactive, suspended, pending, deleted)
// @Param type query string false "Filter by user type" Enums(regular, admin, system, guest)
// @Param email_verified query bool false "Filter by email verification status"
// @Param roles query []string false "Filter by role names"
// @Param organization_id query string false "Filter by organization ID" format(uuid)
// @Param created_after query string false "Filter by creation date (from)" format(date-time)
// @Param created_before query string false "Filter by creation date (to)" format(date-time)
// @Param last_login_after query string false "Filter by last login date (from)" format(date-time)
// @Param last_login_before query string false "Filter by last login date (to)" format(date-time)
// @Param sort_by query string false "Sort field" Enums(id, username, email, first_name, last_name, status, type, created_at, updated_at, last_login_at)
// @Param sort_dir query string false "Sort direction" Enums(asc, desc) default(asc)
// @Success 200 {object} utils.APIResponse{data=[]entity.User} "Users retrieved successfully"
// @Failure 400 {object} utils.APIResponse "Bad request"
// @Failure 422 {object} utils.APIResponse "Validation error"
// @Failure 500 {object} utils.APIResponse "Internal server error"
// @Router /api/v1/users [get]
// @Security BearerAuth
func (h *UserHandler) ListUsers(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 30*time.Second)
	defer cancel()

	start := time.Now()
	defer func() {
		h.metrics.RecordHTTPRequest(c.Request.Method, c.Request.URL.Path, "200", time.Since(start), 0, 0)
	}()

	// Parse request from query parameters
	req, err := h.parseListUsersRequest(c)
	if err != nil {
		h.respondWithError(c, err, http.StatusBadRequest)
		return
	}

	// Validate request
	if err := h.validator.Struct(req); err != nil {
		h.respondWithError(c, errors.NewValidationError("VALIDATION_FAILED", "Request validation failed"), http.StatusBadRequest)
		return
	}

	// Execute use case
	resp, err := h.listUsersUseCase.ListUsers(ctx, req)
	if err != nil {
		h.respondWithError(c, err, h.getErrorStatusCode(err))
		return
	}

	h.respondWithSuccess(c, resp, "Users retrieved successfully", http.StatusOK)
}

// Helper methods for request parsing

// parseCreateUserRequest parses the create user request from the request body
func (h *UserHandler) parseCreateUserRequest(c *gin.Context) (*request.CreateUserRequest, error) {
	var req request.CreateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.logger.Warn("Failed to parse create user request", logger.Fields{
			"error": err.Error(),
		})
		return nil, errors.NewValidationError("INVALID_REQUEST_BODY", "invalid request body: "+err.Error())
	}
	return &req, nil
}

// parseUpdateUserRequest parses the update user request from the request body
func (h *UserHandler) parseUpdateUserRequest(c *gin.Context) (*request.UpdateUserRequest, error) {
	var req request.UpdateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.logger.Warn("Failed to parse update user request", logger.Fields{
			"error": err.Error(),
		})
		return nil, errors.NewValidationError("INVALID_REQUEST_BODY", "invalid request body: "+err.Error())
	}
	return &req, nil
}

// parseListUsersRequest parses the list users request from query parameters
func (h *UserHandler) parseListUsersRequest(c *gin.Context) (*request.ListUsersRequest, error) {
	req := &request.ListUsersRequest{
		Page:     h.parseIntQuery(c, "page", 1),
		PageSize: h.parseIntQuery(c, "page_size", 20),
		Search:   c.Query("search"),
		SortBy:   c.DefaultQuery("sort_by", "created_at"),
		SortDir:  c.DefaultQuery("sort_dir", "desc"),
	}

	// Parse status filter
	if statusStr := c.Query("status"); statusStr != "" {
		status := entity.UserStatus(statusStr)
		req.Status = &status
	}

	// Parse type filter
	if typeStr := c.Query("type"); typeStr != "" {
		userType := entity.UserType(typeStr)
		req.Type = &userType
	}

	// Parse email verified filter
	if emailVerifiedStr := c.Query("email_verified"); emailVerifiedStr != "" {
		emailVerified := h.parseBoolQuery(c, "email_verified", false)
		req.EmailVerified = &emailVerified
	}

	// Parse organization ID filter
	if orgIDStr := c.Query("organization_id"); orgIDStr != "" {
		if orgID, err := uuid.Parse(orgIDStr); err == nil {
			req.OrganizationID = &orgID
		}
	}

	// Parse date filters
	if createdAfterStr := c.Query("created_after"); createdAfterStr != "" {
		if createdAfter, err := time.Parse(time.RFC3339, createdAfterStr); err == nil {
			req.CreatedAfter = &createdAfter
		}
	}

	if createdBeforeStr := c.Query("created_before"); createdBeforeStr != "" {
		if createdBefore, err := time.Parse(time.RFC3339, createdBeforeStr); err == nil {
			req.CreatedBefore = &createdBefore
		}
	}

	if lastLoginAfterStr := c.Query("last_login_after"); lastLoginAfterStr != "" {
		if lastLoginAfter, err := time.Parse(time.RFC3339, lastLoginAfterStr); err == nil {
			req.LastLoginAfter = &lastLoginAfter
		}
	}

	if lastLoginBeforeStr := c.Query("last_login_before"); lastLoginBeforeStr != "" {
		if lastLoginBefore, err := time.Parse(time.RFC3339, lastLoginBeforeStr); err == nil {
			req.LastLoginBefore = &lastLoginBefore
		}
	}

	// Parse roles filter
	if rolesStr := c.Query("roles"); rolesStr != "" {
		var roles []string
		if err := json.Unmarshal([]byte(rolesStr), &roles); err == nil {
			req.Roles = roles
		}
	}

	return req, nil
}

// parseUserIDFromPath parses the user ID from the URL path
func (h *UserHandler) parseUserIDFromPath(c *gin.Context) (uuid.UUID, error) {
	userIDStr := c.Param("id")
	if userIDStr == "" {
		return uuid.Nil, errors.NewValidationError("USER_ID_REQUIRED", "user ID is required")
	}

	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		h.logger.Warn("Invalid user ID format", logger.Fields{
			"user_id": userIDStr,
			"error":   err.Error(),
		})
		return uuid.Nil, errors.NewValidationError("INVALID_USER_ID_FORMAT", "invalid user ID format")
	}

	return userID, nil
}

// parseIntQuery parses an integer query parameter with a default value
func (h *UserHandler) parseIntQuery(c *gin.Context, key string, defaultValue int) int {
	valueStr := c.Query(key)
	if valueStr == "" {
		return defaultValue
	}

	value, err := strconv.Atoi(valueStr)
	if err != nil {
		h.logger.Warn("Invalid integer query parameter", logger.Fields{
			"key":   key,
			"value": valueStr,
			"error": err.Error(),
		})
		return defaultValue
	}

	return value
}

// parseBoolQuery parses a boolean query parameter with a default value
func (h *UserHandler) parseBoolQuery(c *gin.Context, key string, defaultValue bool) bool {
	valueStr := c.Query(key)
	if valueStr == "" {
		return defaultValue
	}

	value, err := strconv.ParseBool(valueStr)
	if err != nil {
		h.logger.Warn("Invalid boolean query parameter", logger.Fields{
			"key":   key,
			"value": valueStr,
			"error": err.Error(),
		})
		return defaultValue
	}

	return value
}

// Helper methods for response handling

// respondWithSuccess sends a successful response
func (h *UserHandler) respondWithSuccess(c *gin.Context, data interface{}, message string, statusCode int) {
	requestID := utils.GetRequestID(c)
	rw := utils.NewResponseWriter(c.Writer, requestID, "v1")
	
	switch statusCode {
	case http.StatusCreated:
		rw.Created(data, message)
	case http.StatusNoContent:
		rw.NoContent()
	default:
		rw.Success(data, message)
	}
}

// respondWithError sends an error response
func (h *UserHandler) respondWithError(c *gin.Context, err error, statusCode int) {
	logFields := logger.Fields{
		"error":  err.Error(),
		"path":   c.Request.URL.Path,
		"method": c.Request.Method,
		"status": statusCode,
	}

	requestID := utils.GetRequestID(c)
	rw := utils.NewResponseWriter(c.Writer, requestID, "v1")

	switch e := err.(type) {
	case *errors.DomainError:
		if e.Category == errors.CategoryValidation {
			h.logger.Warn("Validation error", logFields)
			rw.BadRequest(fmt.Sprintf("Validation failed: %s", e.Message), nil)
		} else if e.Category == errors.CategorySecurity {
			h.logger.Warn("Security error", logFields)
			rw.Unauthorized(fmt.Sprintf("Access denied: %s", e.Message))
		} else if e.Category == errors.CategoryBusiness {
			h.logger.Warn("Business logic error", logFields)
			switch e.Code {
			case "USER_NOT_FOUND":
				rw.NotFound("The requested user could not be found. Please check the user ID and try again.")
			case "USER_ALREADY_EXISTS":
				rw.Conflict("A user with this email address already exists. Please use a different email.", nil)
			case "INVALID_USER_STATUS":
				rw.BadRequest("The user status is invalid for this operation. Please check the user status and try again.", nil)
			case "PERMISSION_DENIED":
				rw.Forbidden("You don't have permission to perform this action.")
			default:
				rw.BadRequest(fmt.Sprintf("Request failed: %s", e.Message), nil)
			}
		} else if e.Category == errors.CategoryInfrastructure {
			h.logger.Error("Infrastructure error", logFields)
			rw.InternalServerError("We're experiencing technical difficulties. Please try again later.")
		} else {
			h.logger.Error("Unknown domain error", logFields)
			rw.InternalServerError("An unexpected error occurred. Please try again later.")
		}
	default:
		// Handle validation errors from gin validator
		if validationErrs, ok := err.(validator.ValidationErrors); ok {
			h.logger.Warn("Request validation failed", logFields)
			validationDetails := make([]utils.ValidationError, 0, len(validationErrs))
			for _, fieldErr := range validationErrs {
				validationDetails = append(validationDetails, utils.ValidationError{
					Field:   fieldErr.Field(),
					Message: h.getValidationErrorMessage(fieldErr),
					Value:   fieldErr.Value(),
				})
			}
			rw.ValidationErrors(validationDetails)
			return
		}
		
		h.logger.Error("Unknown error", logFields)
		rw.InternalServerError("An unexpected error occurred. Please try again later.")
	}
}

// getErrorStatusCode determines the appropriate HTTP status code for an error
func (h *UserHandler) getErrorStatusCode(err error) int {
	switch domainErr := err.(type) {
	case *errors.DomainError:
		switch domainErr.Category {
		case errors.CategoryValidation:
			return http.StatusUnprocessableEntity
		case errors.CategorySecurity:
			return http.StatusUnauthorized
		case errors.CategoryBusiness:
			switch domainErr.Code {
			case "USER_NOT_FOUND":
				return http.StatusNotFound
			case "USER_ALREADY_EXISTS":
				return http.StatusConflict
			default:
				return http.StatusBadRequest
			}
		case errors.CategoryInfrastructure:
			return http.StatusInternalServerError
		default:
			return http.StatusInternalServerError
		}
	default:
		return http.StatusInternalServerError
	}
}

// getValidationErrorMessage returns a user-friendly validation error message
func (h *UserHandler) getValidationErrorMessage(fieldErr validator.FieldError) string {
	switch fieldErr.Tag() {
	case "required":
		return fmt.Sprintf("%s is required", fieldErr.Field())
	case "email":
		return fmt.Sprintf("%s must be a valid email address", fieldErr.Field())
	case "min":
		return fmt.Sprintf("%s must be at least %s characters long", fieldErr.Field(), fieldErr.Param())
	case "max":
		return fmt.Sprintf("%s must be at most %s characters long", fieldErr.Field(), fieldErr.Param())
	case "uuid":
		return fmt.Sprintf("%s must be a valid UUID", fieldErr.Field())
	case "oneof":
		return fmt.Sprintf("%s must be one of: %s", fieldErr.Field(), fieldErr.Param())
	default:
		return fmt.Sprintf("%s is invalid", fieldErr.Field())
	}
}
