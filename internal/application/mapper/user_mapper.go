package mapper

import (
	"time"

	"github.com/golang-devlab-boilerplate/internal/application/dto/request"
	"github.com/golang-devlab-boilerplate/internal/application/dto/response"
	"github.com/golang-devlab-boilerplate/internal/domain/entity"
	"github.com/golang-devlab-boilerplate/internal/domain/valueobject"
	"github.com/google/uuid"
)

// UserMapper handles conversions between user domain entities and DTOs
type UserMapper struct{}

// NewUserMapper creates a new UserMapper instance
func NewUserMapper() *UserMapper {
	return &UserMapper{}
}

// ToUserResponse converts a User entity to UserResponse DTO
func (m *UserMapper) ToUserResponse(user *entity.User) *response.UserResponse {
	if user == nil {
		return nil
	}

	userResp := &response.UserResponse{
		ID:                  user.ID,
		Username:            user.Username,
		Email:               user.Email,
		FirstName:           user.Profile.FirstName,
		LastName:            user.Profile.LastName,
		DisplayName:         user.Profile.DisplayName,
		Phone:               user.Profile.Phone,
		Bio:                 user.Profile.Bio,
		Avatar:              user.Profile.Avatar,
		Address:             user.Profile.Address,
		BirthDate:           user.Profile.BirthDate,
		Gender:              user.Profile.Gender,
		Website:             user.Profile.Website,
		Type:                user.Type,
		Status:              user.Status,
		EmailVerified:       user.EmailVerified,
		IsLocked:            user.IsLocked(),
		LockedUntil:         user.LockedUntil,
		FailedLoginAttempts: user.FailedLoginCount,
		LastLoginAt:         user.LastLoginAt,
		LastLoginIP:         user.LastLoginIP,
		PasswordChangedAt:   user.PasswordChangedAt,
		MustChangePassword:  false, // Not available in entity
		TwoFactorEnabled:    user.IsTwoFactorEnabled(),
		TwoFactorSecret:     "",  // Never expose
		BackupCodesCount:    0,   // Not available in entity
		OrganizationID:      nil, // Not available in entity
		CreatedAt:           user.CreatedAt,
		UpdatedAt:           user.UpdatedAt,
		DeletedAt:           nil, // Handle soft delete if needed
		CreatedBy:           user.CreatedBy,
		UpdatedBy:           user.UpdatedBy,
		DeletedBy:           user.DeletedBy,
	}

	// Convert preferences
	userResp.Preferences = &response.UserPreferencesResponse{
		Language:         user.Preferences.Language,
		Timezone:         user.Preferences.Timezone,
		Theme:            user.Preferences.Theme,
		Notifications:    user.Preferences.Notifications,
		TwoFactorEnabled: user.Preferences.TwoFactorEnabled,
		Metadata:         user.Preferences.Metadata,
		UpdatedAt:        user.UpdatedAt,
	}

	// Convert roles
	if len(user.Roles) > 0 {
		userResp.Roles = make([]response.RoleResponse, len(user.Roles))
		for i, role := range user.Roles {
			userResp.Roles[i] = response.RoleResponse{
				ID:          role.ID,
				Name:        role.Name,
				DisplayName: role.DisplayName,
				Description: role.Description,
				Type:        string(role.Type),
				Status:      string(role.Status),
				CreatedAt:   role.CreatedAt,
				UpdatedAt:   role.UpdatedAt,
			}
		}
	}

	// Convert permissions
	if len(user.Permissions) > 0 {
		userResp.Permissions = make([]response.PermissionResponse, len(user.Permissions))
		for i, perm := range user.Permissions {
			userResp.Permissions[i] = response.PermissionResponse{
				ID:          perm.ID,
				Name:        perm.Name,
				DisplayName: perm.DisplayName,
				Description: perm.Description,
				Resource:    string(perm.Resource),
				Action:      string(perm.Action),
				Scope:       string(perm.Scope),
				Status:      string(perm.Status),
				CreatedAt:   perm.CreatedAt,
				UpdatedAt:   perm.UpdatedAt,
			}
		}
	}

	// Set security information
	userResp.EmailVerified = user.EmailVerified
	userResp.LastLoginAt = user.LastLoginAt
	userResp.LastLoginIP = user.LastLoginIP
	userResp.FailedLoginAttempts = user.FailedLoginCount
	userResp.LockedUntil = user.LockedUntil
	userResp.TwoFactorEnabled = user.IsTwoFactorEnabled()

	return userResp
}

// ToCreateUserData converts CreateUserRequest to domain value object
func (m *UserMapper) ToCreateUserData(req *request.CreateUserRequest) *valueobject.CreateUserData {
	if req == nil {
		return nil
	}

	data := &valueobject.CreateUserData{
		Username:  req.Username,
		Email:     req.Email,
		Password:  req.Password,
		FirstName: &req.FirstName,
		LastName:  &req.LastName,
		UserType:  valueobject.UserType(req.Type),
	}

	// Convert role IDs from UUID to string
	if len(req.RoleIDs) > 0 {
		data.RoleIDs = make([]string, len(req.RoleIDs))
		for i, roleID := range req.RoleIDs {
			data.RoleIDs[i] = roleID.String()
		}
	}

	return data
}

// ToUpdateUserData converts UpdateUserRequest to domain value object
func (m *UserMapper) ToUpdateUserData(req *request.UpdateUserRequest) *valueobject.UpdateUserData {
	if req == nil {
		return nil
	}

	data := &valueobject.UpdateUserData{
		FirstName: req.FirstName,
		LastName:  req.LastName,
		Email:     req.Email,
	}

	// Map profile fields
	if req.Phone != nil || req.Bio != nil || req.Avatar != nil || req.Address != nil || req.BirthDate != nil || req.Gender != nil || req.Website != nil {
		data.Profile = &valueobject.UserProfile{
			PhoneNumber: req.Phone,
			DateOfBirth: req.BirthDate,
			Gender:      req.Gender,
			Address:     req.Address,
			AvatarURL:   req.Avatar,
			Bio:         req.Bio,
			Website:     req.Website,
		}
	}

	// Map preferences
	if req.Preferences != nil {
		data.Preferences = &valueobject.UserPreferences{
			Language:         req.Preferences.Language,
			Theme:            req.Preferences.Theme,
			TwoFactorEnabled: req.Preferences.TwoFactorEnabled,
		}
	}

	return data
}

// ToUserChangePasswordData converts UserChangePasswordRequest to domain value object
func (m *UserMapper) ToUserChangePasswordData(req *request.UserChangePasswordRequest) *valueobject.ChangePasswordData {
	if req == nil {
		return nil
	}

	return &valueobject.ChangePasswordData{
		UserID:      req.UserID.String(),
		NewPassword: req.NewPassword,
		OldPassword: req.CurrentPassword,
	}
}

// ToListUsersQuery converts ListUsersRequest to domain query object
func (m *UserMapper) ToListUsersQuery(req *request.ListUsersRequest) *valueobject.ListUsersQuery {
	if req == nil {
		return nil
	}

	var search *string
	if req.Search != "" {
		search = &req.Search
	}

	var status *string
	if req.Status != nil {
		statusStr := string(*req.Status)
		status = &statusStr
	}

	var userType *string
	if req.Type != nil {
		typeStr := string(*req.Type)
		userType = &typeStr
	}

	return &valueobject.ListUsersQuery{
		Search:          search,
		Status:          status,
		UserType:        userType,
		CreatedAfter:    req.CreatedAfter,
		CreatedBefore:   req.CreatedBefore,
		LastLoginAfter:  req.LastLoginAfter,
		LastLoginBefore: req.LastLoginBefore,
	}
}

// ToCreateUserResponse converts domain result to CreateUserResponse
func (m *UserMapper) ToCreateUserResponse(user *entity.User, message string) *response.CreateUserResponse {
	if user == nil {
		return nil
	}

	userResp := m.ToUserResponse(user)
	if userResp == nil {
		return nil
	}

	return &response.CreateUserResponse{
		User:    *userResp,
		Message: message,
	}
} // ToUpdateUserResponse converts domain result to UpdateUserResponse
func (m *UserMapper) ToUpdateUserResponse(user *entity.User, message string) *response.UpdateUserResponse {
	if user == nil {
		return nil
	}

	userResp := m.ToUserResponse(user)
	if userResp == nil {
		return nil
	}

	return &response.UpdateUserResponse{
		User:    *userResp,
		Message: message,
	}
} // ToDeleteUserResponse creates a DeleteUserResponse
func (m *UserMapper) ToDeleteUserResponse(userID string, message string, deletedAt time.Time) *response.DeleteUserResponse {
	return &response.DeleteUserResponse{
		Message:   message,
		DeletedAt: deletedAt,
	}
}

// ToGetUserResponse converts domain result to GetUserResponse
func (m *UserMapper) ToGetUserResponse(user *entity.User, message string) *response.GetUserResponse {
	if user == nil {
		return nil
	}

	userResp := m.ToUserResponse(user)
	if userResp == nil {
		return nil
	}

	return &response.GetUserResponse{
		User:    *userResp,
		Message: message,
	}
}

// ToListUsersResponse converts domain results to ListUsersResponse
func (m *UserMapper) ToListUsersResponse(users []*entity.User, message string, totalCount, filteredCount int64, appliedFilters map[string]interface{}) *response.ListUsersResponse {
	userResponses := make([]response.UserResponse, 0, len(users))
	for _, user := range users {
		if userResp := m.ToUserResponse(user); userResp != nil {
			userResponses = append(userResponses, *userResp)
		}
	}

	return &response.ListUsersResponse{
		Users:          userResponses,
		Message:        message,
		TotalCount:     totalCount,
		FilteredCount:  filteredCount,
		AppliedFilters: appliedFilters,
	}
}

// ToUserChangePasswordResponse creates a UserChangePasswordResponse
func (m *UserMapper) ToUserChangePasswordResponse(message string, sessionsInvalidated int, notificationSent bool, passwordStrength int, nextChangeRequired *time.Time) *response.UserChangePasswordResponse {
	return &response.UserChangePasswordResponse{
		Message:                    message,
		SessionsInvalidated:        sessionsInvalidated,
		NotificationSent:           notificationSent,
		PasswordStrength:           passwordStrength,
		NextPasswordChangeRequired: nextChangeRequired,
	}
}

// ToAssignRolesResponse creates an AssignRolesResponse
func (m *UserMapper) ToAssignRolesResponse(userID string, assignedRoles []string, message string, assignedAt time.Time) *response.AssignRolesResponse {
	roleResponses := make([]response.RoleResponse, 0, len(assignedRoles))
	for _, roleID := range assignedRoles {
		if roleUUID, err := uuid.Parse(roleID); err == nil {
			roleResponses = append(roleResponses, response.RoleResponse{
				ID:   roleUUID,
				Name: roleID, // Simplified mapping
			})
		}
	}

	return &response.AssignRolesResponse{
		AssignedRoles: roleResponses,
		Message:       message,
	}
}

// ToAssignPermissionsResponse creates an AssignPermissionsResponse
func (m *UserMapper) ToAssignPermissionsResponse(userID string, assignedPermissions []string, message string, assignedAt time.Time) *response.AssignPermissionsResponse {
	permissionResponses := make([]response.PermissionResponse, 0, len(assignedPermissions))
	for _, permissionID := range assignedPermissions {
		if permissionUUID, err := uuid.Parse(permissionID); err == nil {
			permissionResponses = append(permissionResponses, response.PermissionResponse{
				ID:   permissionUUID,
				Name: permissionID, // Simplified mapping
			})
		}
	}

	return &response.AssignPermissionsResponse{
		AssignedPermissions: permissionResponses,
		Message:             message,
	}
}
