package repository

import (
	"context"
	"database/sql"
	"time"

	"github.com/google/uuid"
)

// TransactionIsolationLevel represents database transaction isolation levels
type TransactionIsolationLevel int

const (
	// ReadCommitted prevents dirty reads but allows non-repeatable reads and phantom reads
	ReadCommitted TransactionIsolationLevel = iota
	// RepeatableRead prevents dirty reads and non-repeatable reads but allows phantom reads
	RepeatableRead
	// Serializable prevents all phenomena (highest isolation level)
	Serializable
)

// String returns the string representation of the isolation level
func (t TransactionIsolationLevel) String() string {
	switch t {
	case ReadCommitted:
		return "READ_COMMITTED"
	case RepeatableRead:
		return "REPEATABLE_READ"
	case Serializable:
		return "SERIALIZABLE"
	default:
		return "UNKNOWN"
	}
}

// TransactionStatus represents the current status of a transaction
type TransactionStatus int

const (
	// TransactionActive indicates the transaction is currently active
	TransactionActive TransactionStatus = iota
	// TransactionCommitted indicates the transaction has been committed
	TransactionCommitted
	// TransactionRolledBack indicates the transaction has been rolled back
	TransactionRolledBack
)

// String returns the string representation of the transaction status
func (t TransactionStatus) String() string {
	switch t {
	case TransactionActive:
		return "ACTIVE"
	case TransactionCommitted:
		return "COMMITTED"
	case TransactionRolledBack:
		return "ROLLED_BACK"
	default:
		return "UNKNOWN"
	}
}

// TransactionOptions represents basic options for creating a transaction
type TransactionOptions struct {
	// IsolationLevel specifies the transaction isolation level
	IsolationLevel TransactionIsolationLevel `json:"isolation_level"`
	// ReadOnly indicates if the transaction is read-only
	ReadOnly bool `json:"read_only"`
	// Timeout specifies the maximum duration for the transaction
	Timeout time.Duration `json:"timeout"`
}

// DefaultTransactionOptions returns default transaction options
func DefaultTransactionOptions() *TransactionOptions {
	return &TransactionOptions{
		IsolationLevel: ReadCommitted,
		ReadOnly:       false,
		Timeout:        30 * time.Second,
	}
}

// TransactionInfo represents basic information about a transaction
type TransactionInfo struct {
	// ID is the unique identifier for the transaction
	ID uuid.UUID `json:"id"`
	// Status is the current status of the transaction
	Status TransactionStatus `json:"status"`
	// StartTime is when the transaction was started
	StartTime time.Time `json:"start_time"`
	// EndTime is when the transaction was completed
	EndTime *time.Time `json:"end_time,omitempty"`
	// Duration is the total duration of the transaction
	Duration time.Duration `json:"duration"`
}

// Transaction represents a basic database transaction interface
type Transaction interface {
	// Basic Transaction Operations
	Begin(ctx context.Context, options *TransactionOptions) error
	Commit(ctx context.Context) error
	Rollback(ctx context.Context) error
	IsActive() bool
	GetID() uuid.UUID
	GetStatus() TransactionStatus
	GetInfo() *TransactionInfo

	// Repository Access
	GetUserRepository() UserRepository
	GetRoleRepository() RoleRepository
	GetPermissionRepository() PermissionRepository
	GetAuditRepository() AuditRepository

	// Transaction Context
	GetContext() context.Context
	WithContext(ctx context.Context) Transaction
	GetConnection() interface{}

	// Query Execution
	Exec(ctx context.Context, query string, args ...interface{}) (sql.Result, error)
	Query(ctx context.Context, query string, args ...interface{}) (*sql.Rows, error)
	QueryRow(ctx context.Context, query string, args ...interface{}) *sql.Row
	Prepare(ctx context.Context, query string) (*sql.Stmt, error)

	// Basic State Management
	SetTimeout(ctx context.Context, timeout time.Duration) error
	GetTimeout() time.Duration
	SetIsolationLevel(ctx context.Context, level TransactionIsolationLevel) error
	GetIsolationLevel() TransactionIsolationLevel
	SetReadOnly(ctx context.Context, readOnly bool) error
	IsReadOnly() bool

	// Basic Monitoring
	GetDuration() time.Duration
	GetStartTime() time.Time
	GetEndTime() *time.Time
	GetLastError() error
}

// TransactionManager manages database transactions
type TransactionManager interface {
	// Transaction Lifecycle
	BeginTransaction(ctx context.Context, options *TransactionOptions) (Transaction, error)
	GetTransaction(ctx context.Context, id uuid.UUID) (Transaction, error)
	GetActiveTransactions(ctx context.Context) ([]Transaction, error)

	// Transaction Execution Patterns
	ExecuteInTransaction(ctx context.Context, options *TransactionOptions, operation func(ctx context.Context, tx Transaction) error) error
	ExecuteReadOnlyTransaction(ctx context.Context, operation func(ctx context.Context, tx Transaction) error) error

	// Connection Management
	GetConnection(ctx context.Context) (interface{}, error)
	ReleaseConnection(ctx context.Context, conn interface{}) error
	GetConnectionPool() interface{}

	// Global Configuration
	SetGlobalTimeout(timeout time.Duration) error
	GetGlobalTimeout() time.Duration
	SetGlobalIsolationLevel(level TransactionIsolationLevel) error
	GetGlobalIsolationLevel() TransactionIsolationLevel

	// Health Check
	HealthCheck(ctx context.Context) error

	// Shutdown
	Shutdown(ctx context.Context) error
}

// UnitOfWork represents the unit of work pattern for managing repository operations
type UnitOfWork interface {
	// Repository Access
	Users() UserRepository
	Roles() RoleRepository
	Permissions() PermissionRepository
	Audits() AuditRepository

	// Transaction Management
	Begin(ctx context.Context, options *TransactionOptions) error
	Commit(ctx context.Context) error
	Rollback(ctx context.Context) error
	GetTransaction() Transaction
	IsInTransaction() bool

	// Basic Operations
	Execute(ctx context.Context, operation func(ctx context.Context, uow UnitOfWork) error) error
	ExecuteReadOnly(ctx context.Context, operation func(ctx context.Context, uow UnitOfWork) error) error

	// Validation
	Validate(ctx context.Context) error

	// Cleanup
	Dispose(ctx context.Context) error
}

// Interface compliance checks can be added when implementing concrete types
// Example: var _ Transaction = (*ConcreteTransaction)(nil)
