package repository

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/golang-devlab-boilerplate/internal/domain/entity"
	"github.com/golang-devlab-boilerplate/internal/domain/valueobject"
)

// BulkError represents an error that occurred during bulk operations
type BulkError struct {
	ID    uuid.UUID `json:"id"`
	Error string    `json:"error"`
	Field string    `json:"field"`
}

// UserSearchCriteria represents simplified search criteria for users
type UserSearchCriteria struct {
	Username   *string            `json:"username,omitempty"`
	Email      *string            `json:"email,omitempty"`
	Status     *entity.UserStatus `json:"status,omitempty"`
	SearchTerm string             `json:"search_term,omitempty"`
	IDs        []uuid.UUID        `json:"ids,omitempty"`
}

// UserUpdateFields represents simplified fields that can be updated
type UserUpdateFields struct {
	Username      *string            `json:"username,omitempty"`
	Email         *string            `json:"email,omitempty"`
	Status        *entity.UserStatus `json:"status,omitempty"`
	PasswordHash  *string            `json:"password_hash,omitempty"`
	EmailVerified *bool              `json:"email_verified,omitempty"`
}

// UserRepository defines the minimized contract for user data access
type UserRepository interface {
	// Basic CRUD Operations
	Create(ctx context.Context, user *entity.User) error
	GetByID(ctx context.Context, id uuid.UUID) (*entity.User, error)
	GetByUsername(ctx context.Context, username string) (*entity.User, error)
	GetByEmail(ctx context.Context, email string) (*entity.User, error)
	Update(ctx context.Context, user *entity.User) error
	UpdateFields(ctx context.Context, id uuid.UUID, fields UserUpdateFields) error
	Delete(ctx context.Context, id uuid.UUID) error
	Exists(ctx context.Context, id uuid.UUID) (bool, error)
	ExistsByUsername(ctx context.Context, username string) (bool, error)
	ExistsByEmail(ctx context.Context, email string) (bool, error)

	// Batch Operations
	GetByIDs(ctx context.Context, ids []uuid.UUID) ([]*entity.User, error)
	CreateBatch(ctx context.Context, users []*entity.User) error

	// Query Operations
	List(ctx context.Context, pagination *valueobject.Pagination) ([]*entity.User, error)
	Search(ctx context.Context, criteria UserSearchCriteria, pagination *valueobject.Pagination) ([]*entity.User, error)
	Count(ctx context.Context) (int64, error)
	CountByCriteria(ctx context.Context, criteria UserSearchCriteria) (int64, error)
	FindActive(ctx context.Context, pagination *valueobject.Pagination) ([]*entity.User, error)
	GetByStatus(ctx context.Context, status entity.UserStatus, pagination *valueobject.Pagination) ([]*entity.User, error)

	// Authentication & Security Operations
	UpdatePassword(ctx context.Context, id uuid.UUID, passwordHash string) error
	UpdateLastLogin(ctx context.Context, id uuid.UUID, loginTime time.Time, ipAddress string) error

	// Email Verification Operations
	MarkEmailAsVerified(ctx context.Context, id uuid.UUID) error
	SetEmailVerificationToken(ctx context.Context, id uuid.UUID, token string, expiry time.Time) error
	ClearEmailVerificationToken(ctx context.Context, id uuid.UUID) error

	// Role Operations
	GetUserRoles(ctx context.Context, userID uuid.UUID) ([]*entity.Role, error)
	AssignRole(ctx context.Context, userID, roleID uuid.UUID) error
	UnassignRole(ctx context.Context, userID, roleID uuid.UUID) error
	HasRole(ctx context.Context, userID, roleID uuid.UUID) (bool, error)

	// Health Check Operations
	HealthCheck(ctx context.Context) error
}

// UserRepositoryInterface ensures interface compliance
type UserRepositoryInterface interface {
	UserRepository
}

// Ensure interface compliance
var _ UserRepositoryInterface = (UserRepository)(nil)
