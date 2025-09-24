package postgres

import (
	"context"
	"database/sql"
	"fmt"
	"sync"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/golang-devlab-boilerplate/internal/domain/repository"
)

// TransactionContext represents a single transaction context that implements Transaction interface
type TransactionContext struct {
	id             uuid.UUID
	tx             *gorm.DB
	ctx            context.Context
	cancel         context.CancelFunc
	startTime      time.Time
	endTime        *time.Time
	status         repository.TransactionStatus
	isolationLevel repository.TransactionIsolationLevel
	readOnly       bool
	timeout        time.Duration
	lastError      error
	mu             sync.RWMutex

	// Repository instances
	userRepo       repository.UserRepository
	roleRepo       repository.RoleRepository
	permissionRepo repository.PermissionRepository
	auditRepo      repository.AuditRepository
}

// TransactionManager manages database transactions
type TransactionManager struct {
	db                   *gorm.DB
	mu                   sync.RWMutex
	active               map[uuid.UUID]*TransactionContext
	globalTimeout        time.Duration
	globalIsolationLevel repository.TransactionIsolationLevel

	// Repository factories
	userRepoFactory       func(*gorm.DB) repository.UserRepository
	roleRepoFactory       func(*gorm.DB) repository.RoleRepository
	permissionRepoFactory func(*gorm.DB) repository.PermissionRepository
	auditRepoFactory      func(*gorm.DB) repository.AuditRepository
}

// NewTransactionManager creates a new transaction manager
func NewTransactionManager(
	db *gorm.DB,
	userRepoFactory func(*gorm.DB) repository.UserRepository,
	roleRepoFactory func(*gorm.DB) repository.RoleRepository,
	permissionRepoFactory func(*gorm.DB) repository.PermissionRepository,
	auditRepoFactory func(*gorm.DB) repository.AuditRepository,
) *TransactionManager {
	return &TransactionManager{
		db:                    db,
		active:                make(map[uuid.UUID]*TransactionContext),
		globalTimeout:         30 * time.Second,
		globalIsolationLevel:  repository.ReadCommitted,
		userRepoFactory:       userRepoFactory,
		roleRepoFactory:       roleRepoFactory,
		permissionRepoFactory: permissionRepoFactory,
		auditRepoFactory:      auditRepoFactory,
	}
}

// Transaction Interface Implementation

// Begin starts a new transaction
func (tc *TransactionContext) Begin(ctx context.Context, options *repository.TransactionOptions) error {
	tc.mu.Lock()
	defer tc.mu.Unlock()

	if tc.status != repository.TransactionActive {
		return fmt.Errorf("transaction %s is not in active state", tc.id)
	}

	if options != nil {
		tc.isolationLevel = options.IsolationLevel
		tc.readOnly = options.ReadOnly
		tc.timeout = options.Timeout
	}

	return nil
}

// Commit commits the transaction
func (tc *TransactionContext) Commit(ctx context.Context) error {
	tc.mu.Lock()
	defer tc.mu.Unlock()

	if tc.status != repository.TransactionActive {
		return fmt.Errorf("transaction %s is not active", tc.id)
	}

	if err := tc.tx.Commit().Error; err != nil {
		tc.lastError = err
		return fmt.Errorf("failed to commit transaction %s: %w", tc.id, err)
	}

	now := time.Now()
	tc.endTime = &now
	tc.status = repository.TransactionCommitted
	tc.cancel()

	return nil
}

// Rollback rolls back the transaction
func (tc *TransactionContext) Rollback(ctx context.Context) error {
	tc.mu.Lock()
	defer tc.mu.Unlock()

	if tc.status != repository.TransactionActive {
		return nil // Already completed
	}

	if err := tc.tx.Rollback().Error; err != nil {
		tc.lastError = err
		return fmt.Errorf("failed to rollback transaction %s: %w", tc.id, err)
	}

	now := time.Now()
	tc.endTime = &now
	tc.status = repository.TransactionRolledBack
	tc.cancel()

	return nil
}

// IsActive returns whether the transaction is still active
func (tc *TransactionContext) IsActive() bool {
	tc.mu.RLock()
	defer tc.mu.RUnlock()
	return tc.status == repository.TransactionActive
}

// GetID returns the transaction ID
func (tc *TransactionContext) GetID() uuid.UUID {
	return tc.id
}

// GetStatus returns the transaction status
func (tc *TransactionContext) GetStatus() repository.TransactionStatus {
	tc.mu.RLock()
	defer tc.mu.RUnlock()
	return tc.status
}

// GetInfo returns transaction information
func (tc *TransactionContext) GetInfo() *repository.TransactionInfo {
	tc.mu.RLock()
	defer tc.mu.RUnlock()

	return &repository.TransactionInfo{
		ID:        tc.id,
		Status:    tc.status,
		StartTime: tc.startTime,
		EndTime:   tc.endTime,
		Duration:  tc.GetDuration(),
	}
}

// Repository Access Methods

// GetUserRepository returns the user repository
func (tc *TransactionContext) GetUserRepository() repository.UserRepository {
	return tc.userRepo
}

// GetRoleRepository returns the role repository
func (tc *TransactionContext) GetRoleRepository() repository.RoleRepository {
	return tc.roleRepo
}

// GetPermissionRepository returns the permission repository
func (tc *TransactionContext) GetPermissionRepository() repository.PermissionRepository {
	return tc.permissionRepo
}

// GetAuditRepository returns the audit repository
func (tc *TransactionContext) GetAuditRepository() repository.AuditRepository {
	return tc.auditRepo
}

// Transaction Context Methods

// GetContext returns the transaction context
func (tc *TransactionContext) GetContext() context.Context {
	return tc.ctx
}

// WithContext returns a new transaction with the given context
func (tc *TransactionContext) WithContext(ctx context.Context) repository.Transaction {
	tc.mu.Lock()
	defer tc.mu.Unlock()

	tc.ctx = ctx
	return tc
}

// GetConnection returns the underlying database connection
func (tc *TransactionContext) GetConnection() interface{} {
	return tc.tx
}

// Query Execution Methods

// Exec executes a query without returning rows
func (tc *TransactionContext) Exec(ctx context.Context, query string, args ...interface{}) (sql.Result, error) {
	if !tc.IsActive() {
		return nil, fmt.Errorf("transaction %s is not active", tc.id)
	}

	result := tc.tx.WithContext(ctx).Exec(query, args...)
	if result.Error != nil {
		tc.lastError = result.Error
		return nil, result.Error
	}

	return &gormResult{rowsAffected: result.RowsAffected}, nil
}

// Query executes a query that returns rows
func (tc *TransactionContext) Query(ctx context.Context, query string, args ...interface{}) (*sql.Rows, error) {
	if !tc.IsActive() {
		return nil, fmt.Errorf("transaction %s is not active", tc.id)
	}

	rows, err := tc.tx.WithContext(ctx).Raw(query, args...).Rows()
	if err != nil {
		tc.lastError = err
		return nil, err
	}

	return rows, nil
}

// QueryRow executes a query that returns at most one row
func (tc *TransactionContext) QueryRow(ctx context.Context, query string, args ...interface{}) *sql.Row {
	return tc.tx.WithContext(ctx).Raw(query, args...).Row()
}

// Prepare creates a prepared statement
func (tc *TransactionContext) Prepare(ctx context.Context, query string) (*sql.Stmt, error) {
	if !tc.IsActive() {
		return nil, fmt.Errorf("transaction %s is not active", tc.id)
	}

	sqlDB, err := tc.tx.DB()
	if err != nil {
		tc.lastError = err
		return nil, err
	}

	stmt, err := sqlDB.PrepareContext(ctx, query)
	if err != nil {
		tc.lastError = err
		return nil, err
	}

	return stmt, nil
}

// State Management Methods

// SetTimeout sets the transaction timeout
func (tc *TransactionContext) SetTimeout(ctx context.Context, timeout time.Duration) error {
	tc.mu.Lock()
	defer tc.mu.Unlock()

	tc.timeout = timeout
	return nil
}

// GetTimeout returns the transaction timeout
func (tc *TransactionContext) GetTimeout() time.Duration {
	tc.mu.RLock()
	defer tc.mu.RUnlock()
	return tc.timeout
}

// SetIsolationLevel sets the transaction isolation level
func (tc *TransactionContext) SetIsolationLevel(ctx context.Context, level repository.TransactionIsolationLevel) error {
	tc.mu.Lock()
	defer tc.mu.Unlock()

	tc.isolationLevel = level
	return nil
}

// GetIsolationLevel returns the transaction isolation level
func (tc *TransactionContext) GetIsolationLevel() repository.TransactionIsolationLevel {
	tc.mu.RLock()
	defer tc.mu.RUnlock()
	return tc.isolationLevel
}

// SetReadOnly sets the transaction read-only mode
func (tc *TransactionContext) SetReadOnly(ctx context.Context, readOnly bool) error {
	tc.mu.Lock()
	defer tc.mu.Unlock()

	tc.readOnly = readOnly
	return nil
}

// IsReadOnly returns whether the transaction is read-only
func (tc *TransactionContext) IsReadOnly() bool {
	tc.mu.RLock()
	defer tc.mu.RUnlock()
	return tc.readOnly
}

// Monitoring Methods

// GetDuration returns the transaction duration
func (tc *TransactionContext) GetDuration() time.Duration {
	tc.mu.RLock()
	defer tc.mu.RUnlock()

	if tc.endTime != nil {
		return tc.endTime.Sub(tc.startTime)
	}
	return time.Since(tc.startTime)
}

// GetStartTime returns the transaction start time
func (tc *TransactionContext) GetStartTime() time.Time {
	return tc.startTime
}

// GetEndTime returns the transaction end time
func (tc *TransactionContext) GetEndTime() *time.Time {
	tc.mu.RLock()
	defer tc.mu.RUnlock()
	return tc.endTime
}

// GetLastError returns the last error that occurred
func (tc *TransactionContext) GetLastError() error {
	tc.mu.RLock()
	defer tc.mu.RUnlock()
	return tc.lastError
}

// gormResult implements sql.Result interface
type gormResult struct {
	rowsAffected int64
}

func (r *gormResult) LastInsertId() (int64, error) {
	return 0, fmt.Errorf("LastInsertId not supported")
}

func (r *gormResult) RowsAffected() (int64, error) {
	return r.rowsAffected, nil
}

// TransactionManager Interface Implementation

// BeginTransaction starts a new transaction
func (tm *TransactionManager) BeginTransaction(ctx context.Context, options *repository.TransactionOptions) (repository.Transaction, error) {
	if options == nil {
		options = repository.DefaultTransactionOptions()
	}

	// Create transaction context with timeout
	txCtx, cancel := context.WithTimeout(ctx, options.Timeout)

	// Generate unique transaction ID
	txID := uuid.New()

	// Begin database transaction
	tx := tm.db.WithContext(txCtx).Begin(&sql.TxOptions{
		Isolation: convertIsolationLevel(options.IsolationLevel),
		ReadOnly:  options.ReadOnly,
	})

	if tx.Error != nil {
		cancel()
		return nil, fmt.Errorf("failed to begin transaction: %w", tx.Error)
	}

	// Create transaction context
	transactionCtx := &TransactionContext{
		id:             txID,
		tx:             tx,
		ctx:            txCtx,
		cancel:         cancel,
		startTime:      time.Now(),
		status:         repository.TransactionActive,
		isolationLevel: options.IsolationLevel,
		readOnly:       options.ReadOnly,
		timeout:        options.Timeout,
		userRepo:       tm.userRepoFactory(tx),
		roleRepo:       tm.roleRepoFactory(tx),
		permissionRepo: tm.permissionRepoFactory(tx),
		auditRepo:      tm.auditRepoFactory(tx),
	}

	// Store active transaction
	tm.mu.Lock()
	tm.active[txID] = transactionCtx
	tm.mu.Unlock()

	return transactionCtx, nil
}

// GetTransaction retrieves an active transaction by ID
func (tm *TransactionManager) GetTransaction(ctx context.Context, id uuid.UUID) (repository.Transaction, error) {
	tm.mu.RLock()
	defer tm.mu.RUnlock()

	txCtx, exists := tm.active[id]
	if !exists {
		return nil, fmt.Errorf("transaction %s not found", id)
	}

	return txCtx, nil
}

// GetActiveTransactions returns all active transactions
func (tm *TransactionManager) GetActiveTransactions(ctx context.Context) ([]repository.Transaction, error) {
	tm.mu.RLock()
	defer tm.mu.RUnlock()

	active := make([]repository.Transaction, 0, len(tm.active))
	for _, txCtx := range tm.active {
		active = append(active, txCtx)
	}

	return active, nil
}

// ExecuteInTransaction executes a function within a transaction
func (tm *TransactionManager) ExecuteInTransaction(ctx context.Context, options *repository.TransactionOptions, operation func(ctx context.Context, tx repository.Transaction) error) error {
	tx, err := tm.BeginTransaction(ctx, options)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}

	defer func() {
		if tx.IsActive() {
			tx.Rollback(ctx)
		}
		// Remove from active transactions
		tm.mu.Lock()
		delete(tm.active, tx.GetID())
		tm.mu.Unlock()
	}()

	// Execute operation
	if err := operation(ctx, tx); err != nil {
		if rollbackErr := tx.Rollback(ctx); rollbackErr != nil {
			return fmt.Errorf("operation error: %w, rollback error: %v", err, rollbackErr)
		}
		return err
	}

	// Commit transaction
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	return nil
}

// ExecuteReadOnlyTransaction executes a read-only transaction
func (tm *TransactionManager) ExecuteReadOnlyTransaction(ctx context.Context, operation func(ctx context.Context, tx repository.Transaction) error) error {
	options := &repository.TransactionOptions{
		IsolationLevel: repository.ReadCommitted,
		ReadOnly:       true,
		Timeout:        15 * time.Second,
	}

	return tm.ExecuteInTransaction(ctx, options, operation)
}

// GetConnection returns the underlying database connection
func (tm *TransactionManager) GetConnection(ctx context.Context) (interface{}, error) {
	return tm.db, nil
}

// ReleaseConnection releases a database connection (no-op for GORM)
func (tm *TransactionManager) ReleaseConnection(ctx context.Context, conn interface{}) error {
	return nil // GORM handles connection pooling automatically
}

// GetConnectionPool returns the connection pool
func (tm *TransactionManager) GetConnectionPool() interface{} {
	return tm.db
}

// SetGlobalTimeout sets the global transaction timeout
func (tm *TransactionManager) SetGlobalTimeout(timeout time.Duration) error {
	tm.mu.Lock()
	defer tm.mu.Unlock()

	tm.globalTimeout = timeout
	return nil
}

// GetGlobalTimeout returns the global transaction timeout
func (tm *TransactionManager) GetGlobalTimeout() time.Duration {
	tm.mu.RLock()
	defer tm.mu.RUnlock()
	return tm.globalTimeout
}

// SetGlobalIsolationLevel sets the global isolation level
func (tm *TransactionManager) SetGlobalIsolationLevel(level repository.TransactionIsolationLevel) error {
	tm.mu.Lock()
	defer tm.mu.Unlock()

	tm.globalIsolationLevel = level
	return nil
}

// GetGlobalIsolationLevel returns the global isolation level
func (tm *TransactionManager) GetGlobalIsolationLevel() repository.TransactionIsolationLevel {
	tm.mu.RLock()
	defer tm.mu.RUnlock()
	return tm.globalIsolationLevel
}

// HealthCheck performs a health check on the database
func (tm *TransactionManager) HealthCheck(ctx context.Context) error {
	sqlDB, err := tm.db.DB()
	if err != nil {
		return fmt.Errorf("failed to get underlying sql.DB: %w", err)
	}

	if err := sqlDB.PingContext(ctx); err != nil {
		return fmt.Errorf("database ping failed: %w", err)
	}

	return nil
}

// Shutdown gracefully shuts down the transaction manager
func (tm *TransactionManager) Shutdown(ctx context.Context) error {
	tm.mu.Lock()
	defer tm.mu.Unlock()

	// Rollback all active transactions
	for id, txCtx := range tm.active {
		if txCtx.IsActive() {
			txCtx.Rollback(ctx)
		}
		delete(tm.active, id)
	}

	// Close database connection
	sqlDB, err := tm.db.DB()
	if err != nil {
		return fmt.Errorf("failed to get underlying sql.DB: %w", err)
	}

	return sqlDB.Close()
}

// UnitOfWork Interface Implementation

// NewUnitOfWork creates a new unit of work
func (tm *TransactionManager) NewUnitOfWork(ctx context.Context, options *repository.TransactionOptions) (repository.UnitOfWork, error) {
	tx, err := tm.BeginTransaction(ctx, options)
	if err != nil {
		return nil, fmt.Errorf("failed to create unit of work: %w", err)
	}

	return &UnitOfWorkImpl{
		tx: tx,
		tm: tm,
	}, nil
}

// UnitOfWorkImpl implements the UnitOfWork interface
type UnitOfWorkImpl struct {
	tx repository.Transaction
	tm *TransactionManager
}

// Repository Access Methods

// Users returns the user repository within this unit of work
func (uow *UnitOfWorkImpl) Users() repository.UserRepository {
	return uow.tx.GetUserRepository()
}

// Roles returns the role repository within this unit of work
func (uow *UnitOfWorkImpl) Roles() repository.RoleRepository {
	return uow.tx.GetRoleRepository()
}

// Permissions returns the permission repository within this unit of work
func (uow *UnitOfWorkImpl) Permissions() repository.PermissionRepository {
	return uow.tx.GetPermissionRepository()
}

// Audits returns the audit repository within this unit of work
func (uow *UnitOfWorkImpl) Audits() repository.AuditRepository {
	return uow.tx.GetAuditRepository()
}

// Transaction Management Methods

// Begin starts a new transaction (no-op if already in transaction)
func (uow *UnitOfWorkImpl) Begin(ctx context.Context, options *repository.TransactionOptions) error {
	if uow.tx.IsActive() {
		return nil // Already in transaction
	}
	return uow.tx.Begin(ctx, options)
}

// Commit commits the unit of work
func (uow *UnitOfWorkImpl) Commit(ctx context.Context) error {
	defer func() {
		// Remove from active transactions
		uow.tm.mu.Lock()
		delete(uow.tm.active, uow.tx.GetID())
		uow.tm.mu.Unlock()
	}()

	return uow.tx.Commit(ctx)
}

// Rollback rolls back the unit of work
func (uow *UnitOfWorkImpl) Rollback(ctx context.Context) error {
	defer func() {
		// Remove from active transactions
		uow.tm.mu.Lock()
		delete(uow.tm.active, uow.tx.GetID())
		uow.tm.mu.Unlock()
	}()

	return uow.tx.Rollback(ctx)
}

// GetTransaction returns the underlying transaction
func (uow *UnitOfWorkImpl) GetTransaction() repository.Transaction {
	return uow.tx
}

// IsInTransaction returns whether the unit of work is in a transaction
func (uow *UnitOfWorkImpl) IsInTransaction() bool {
	return uow.tx.IsActive()
}

// Basic Operations

// Execute executes an operation within the unit of work
func (uow *UnitOfWorkImpl) Execute(ctx context.Context, operation func(ctx context.Context, uow repository.UnitOfWork) error) error {
	return operation(ctx, uow)
}

// ExecuteReadOnly executes a read-only operation within the unit of work
func (uow *UnitOfWorkImpl) ExecuteReadOnly(ctx context.Context, operation func(ctx context.Context, uow repository.UnitOfWork) error) error {
	if !uow.tx.IsReadOnly() {
		return fmt.Errorf("transaction is not read-only")
	}
	return operation(ctx, uow)
}

// Validation

// Validate validates the unit of work state
func (uow *UnitOfWorkImpl) Validate(ctx context.Context) error {
	if !uow.tx.IsActive() {
		return fmt.Errorf("transaction is not active")
	}
	return nil
}

// Cleanup

// Dispose disposes of the unit of work
func (uow *UnitOfWorkImpl) Dispose(ctx context.Context) error {
	if uow.tx.IsActive() {
		return uow.Rollback(ctx)
	}
	return nil
}

// Helper function to convert domain isolation level to sql.IsolationLevel
func convertIsolationLevel(level repository.TransactionIsolationLevel) sql.IsolationLevel {
	switch level {
	case repository.ReadCommitted:
		return sql.LevelReadCommitted
	case repository.RepeatableRead:
		return sql.LevelRepeatableRead
	case repository.Serializable:
		return sql.LevelSerializable
	default:
		return sql.LevelReadCommitted
	}
}
