package redis

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"sync"
	"time"

	"github.com/golang-devlab-boilerplate/internal/domain/errors"
	"github.com/golang-devlab-boilerplate/internal/domain/valueobject"
	"github.com/golang-devlab-boilerplate/internal/infrastructure/config"
	"github.com/golang-devlab-boilerplate/pkg/events"
	"github.com/golang-devlab-boilerplate/pkg/logger"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

// SessionStore implements Redis-based session management
type SessionStore struct {
	connectionManager ConnectionManagerInterface
	client            redis.UniversalClient
	config            *config.RedisSessionConfig
	logger            logger.Logger
	eventBus          events.EventBus
	encryptor         *SessionEncryptor
	compressor        *SessionCompressor
	cleanupTicker     *time.Ticker
	cleanupCancel     context.CancelFunc
	mu                sync.RWMutex
	isRunning         bool
	stats             *SessionStats
}

// SessionData represents session data structure
type SessionData struct {
	SessionID    uuid.UUID              `json:"session_id"`
	UserID       uuid.UUID              `json:"user_id"`
	DeviceID     string                 `json:"device_id,omitempty"`
	DeviceType   string                 `json:"device_type,omitempty"`
	UserAgent    string                 `json:"user_agent,omitempty"`
	IPAddress    string                 `json:"ip_address,omitempty"`
	Location     string                 `json:"location,omitempty"`
	Data         map[string]interface{} `json:"data"`
	CreatedAt    time.Time              `json:"created_at"`
	LastActivity time.Time              `json:"last_activity"`
	ExpiresAt    time.Time              `json:"expires_at"`
	IsActive     bool                   `json:"is_active"`
	Metadata     map[string]interface{} `json:"metadata,omitempty"`
}

// SessionOptions represents session creation options
type SessionOptions struct {
	TTL        time.Duration
	DeviceID   string
	DeviceType string
	UserAgent  string
	IPAddress  string
	Location   string
	Metadata   map[string]interface{}
	Encrypt    bool
	Compress   bool
	Persistent bool
}

// SessionStats represents session statistics
type SessionStats struct {
	TotalSessions   int64     `json:"total_sessions"`
	ActiveSessions  int64     `json:"active_sessions"`
	ExpiredSessions int64     `json:"expired_sessions"`
	CreatedSessions int64     `json:"created_sessions"`
	DeletedSessions int64     `json:"deleted_sessions"`
	LastCleanup     time.Time `json:"last_cleanup"`
	CleanupCount    int64     `json:"cleanup_count"`
	EncryptedCount  int64     `json:"encrypted_count"`
	CompressedCount int64     `json:"compressed_count"`
	AverageSize     float64   `json:"average_size"`
	mu              sync.RWMutex
}

// SessionEncryptor handles session data encryption
type SessionEncryptor struct {
	key []byte
	gcm cipher.AEAD
	mu  sync.RWMutex
}

// SessionCompressor handles session data compression
type SessionCompressor struct {
	enabled bool
	mu      sync.RWMutex
}

// SessionFilter represents session filtering criteria
type SessionFilter struct {
	UserID        *uuid.UUID
	DeviceID      *string
	DeviceType    *string
	IPAddress     *string
	Active        *bool
	Expired       *bool
	CreatedAfter  *time.Time
	CreatedBefore *time.Time
	Limit         int
	Offset        int
}

// NewSessionStore creates a new Redis session store
func NewSessionStore(connectionManager ConnectionManagerInterface, config *config.RedisSessionConfig, logger logger.Logger, eventBus events.EventBus) (*SessionStore, error) {
	if connectionManager == nil {
		return nil, errors.NewValidationError("CONNECTION_MANAGER_REQUIRED", "connection manager is required")
	}
	if config == nil {
		return nil, errors.NewValidationError("SESSION_CONFIG_REQUIRED", "session config is required")
	}
	if logger == nil {
		return nil, errors.NewValidationError("LOGGER_REQUIRED", "logger is required")
	}

	client := connectionManager.GetClient()
	if client == nil {
		return nil, errors.NewValidationError("REDIS_CLIENT_UNAVAILABLE", "Redis client is not available")
	}

	// Initialize encryptor if encryption is enabled
	var encryptor *SessionEncryptor
	if config.Encryption && config.EncryptionKey != "" {
		enc, err := NewSessionEncryptor(config.EncryptionKey)
		if err != nil {
			return nil, errors.NewValidationError("ENCRYPTOR_INIT_ERROR", fmt.Sprintf("failed to initialize session encryptor: %v", err))
		}
		encryptor = enc
	}

	// Initialize compressor
	compressor := &SessionCompressor{
		enabled: config.Compression,
	}

	store := &SessionStore{
		connectionManager: connectionManager,
		client:            client,
		config:            config,
		logger:            logger,
		eventBus:          eventBus,
		encryptor:         encryptor,
		compressor:        compressor,
		stats:             &SessionStats{},
	}

	// Start cleanup routine if enabled
	if config.CleanupInterval > 0 {
		store.startCleanupRoutine()
	}

	return store, nil
}

// CreateSession creates a new session
func (s *SessionStore) CreateSession(ctx context.Context, userID uuid.UUID, options *SessionOptions) (*valueobject.SessionInfo, error) {
	if options == nil {
		options = &SessionOptions{}
	}

	// Set default TTL if not provided
	if options.TTL == 0 {
		options.TTL = s.config.DefaultTTL
	}

	// Validate TTL against maximum
	if options.TTL > s.config.MaxTTL {
		options.TTL = s.config.MaxTTL
	}

	sessionID := uuid.New()
	now := time.Now()

	sessionData := &SessionData{
		SessionID:    sessionID,
		UserID:       userID,
		DeviceID:     options.DeviceID,
		DeviceType:   options.DeviceType,
		UserAgent:    options.UserAgent,
		IPAddress:    options.IPAddress,
		Location:     options.Location,
		Data:         make(map[string]interface{}),
		CreatedAt:    now,
		LastActivity: now,
		ExpiresAt:    now.Add(options.TTL),
		IsActive:     true,
		Metadata:     options.Metadata,
	}

	// Store session
	if err := s.storeSession(ctx, sessionData, options.TTL, options.Encrypt, options.Compress); err != nil {
		return nil, err
	}

	// Update statistics
	s.updateStats(func(stats *SessionStats) {
		stats.TotalSessions++
		stats.ActiveSessions++
		stats.CreatedSessions++
	})

	// Emit session created event
	if s.eventBus != nil {
		event := &events.BaseEvent{
			ID:      uuid.New().String(),
			Type:    "session.created",
			Time:    now,
			Version: "1.0",
			Source:  "session_store",
			Data: map[string]interface{}{
				"session_id": sessionID,
				"user_id":    userID,
				"device_id":  options.DeviceID,
				"ip_address": options.IPAddress,
			},
		}
		s.eventBus.Publish(ctx, event)
	}

	s.logger.Info("Session created", map[string]interface{}{
		"session_id": sessionID,
		"user_id":    userID,
		"device_id":  options.DeviceID,
		"ttl":        options.TTL,
	})

	return &valueobject.SessionInfo{
		SessionID:    sessionID,
		DeviceID:     options.DeviceID,
		DeviceType:   options.DeviceType,
		UserAgent:    options.UserAgent,
		IPAddress:    options.IPAddress,
		Location:     options.Location,
		LastActivity: now,
		CreatedAt:    now,
	}, nil
}

// GetSession retrieves a session by ID
func (s *SessionStore) GetSession(ctx context.Context, sessionID uuid.UUID) (*SessionData, error) {
	key := s.buildSessionKey(sessionID)

	data, err := s.client.Get(ctx, key).Result()
	if err != nil {
		if err == redis.Nil {
			return nil, errors.NewValidationError("SESSION_NOT_FOUND", "session not found")
		}
		return nil, errors.NewInfrastructureError("REDIS_GET_ERROR", fmt.Sprintf("failed to get session: %v", err))
	}

	sessionData, err := s.deserializeSession(data)
	if err != nil {
		return nil, err
	}

	// Check if session is expired
	if time.Now().After(sessionData.ExpiresAt) {
		// Clean up expired session
		go s.DeleteSession(context.Background(), sessionID)
		return nil, errors.NewValidationError("SESSION_EXPIRED", "session expired")
	}

	return sessionData, nil
}

// UpdateSession updates session data
func (s *SessionStore) UpdateSession(ctx context.Context, sessionID uuid.UUID, data map[string]interface{}) error {
	sessionData, err := s.GetSession(ctx, sessionID)
	if err != nil {
		return err
	}

	// Update session data
	for key, value := range data {
		sessionData.Data[key] = value
	}
	sessionData.LastActivity = time.Now()

	// Calculate remaining TTL
	ttl := time.Until(sessionData.ExpiresAt)
	if ttl <= 0 {
		return errors.NewValidationError("SESSION_EXPIRED", "session has expired")
	}

	// Store updated session
	return s.storeSession(ctx, sessionData, ttl, s.config.Encryption, s.config.Compression)
}

// ExtendSession extends session expiration
func (s *SessionStore) ExtendSession(ctx context.Context, sessionID uuid.UUID, duration time.Duration) error {
	sessionData, err := s.GetSession(ctx, sessionID)
	if err != nil {
		return err
	}

	// Validate extension duration
	newExpiration := time.Now().Add(duration)
	maxExpiration := sessionData.CreatedAt.Add(s.config.MaxTTL)
	if newExpiration.After(maxExpiration) {
		newExpiration = maxExpiration
	}

	sessionData.ExpiresAt = newExpiration
	sessionData.LastActivity = time.Now()

	// Calculate new TTL
	ttl := time.Until(newExpiration)

	// Store extended session
	return s.storeSession(ctx, sessionData, ttl, s.config.Encryption, s.config.Compression)
}

// DeleteSession deletes a session
func (s *SessionStore) DeleteSession(ctx context.Context, sessionID uuid.UUID) error {
	key := s.buildSessionKey(sessionID)

	// Check if session exists before deletion
	exists, err := s.client.Exists(ctx, key).Result()
	if err != nil {
		return errors.NewInfrastructureError("REDIS_EXISTS_ERROR", fmt.Sprintf("failed to check session existence: %v", err))
	}

	if exists == 0 {
		return errors.NewValidationError("SESSION_NOT_FOUND", "session not found")
	}

	// Delete session
	result, err := s.client.Del(ctx, key).Result()
	if err != nil {
		return errors.NewInfrastructureError("REDIS_DELETE_ERROR", fmt.Sprintf("failed to delete session: %v", err))
	}

	if result == 0 {
		return errors.NewValidationError("SESSION_NOT_FOUND", "session not found")
	}

	// Update statistics
	s.updateStats(func(stats *SessionStats) {
		stats.ActiveSessions--
		stats.DeletedSessions++
	})

	// Emit session deleted event
	if s.eventBus != nil {
		event := &events.BaseEvent{
			ID:      uuid.New().String(),
			Type:    "session.deleted",
			Time:    time.Now(),
			Version: "1.0",
			Source:  "session_store",
			Data: map[string]interface{}{
				"session_id": sessionID,
			},
		}
		s.eventBus.Publish(ctx, event)
	}

	s.logger.Info("Session deleted", map[string]interface{}{
		"session_id": sessionID,
	})

	return nil
}

// GetUserSessions retrieves all sessions for a user
func (s *SessionStore) GetUserSessions(ctx context.Context, userID uuid.UUID, filter *SessionFilter) ([]*SessionData, error) {
	pattern := s.buildUserSessionPattern(userID)

	keys, err := s.client.Keys(ctx, pattern).Result()
	if err != nil {
		return nil, errors.NewInfrastructureError("REDIS_KEYS_ERROR", fmt.Sprintf("failed to get user sessions: %v", err))
	}

	if len(keys) == 0 {
		return []*SessionData{}, nil
	}

	// Get all session data
	values, err := s.client.MGet(ctx, keys...).Result()
	if err != nil {
		return nil, errors.NewInfrastructureError("REDIS_MGET_ERROR", fmt.Sprintf("failed to get session data: %v", err))
	}

	var sessions []*SessionData
	for _, value := range values {
		if value == nil {
			continue
		}

		data, ok := value.(string)
		if !ok {
			continue
		}

		sessionData, err := s.deserializeSession(data)
		if err != nil {
			s.logger.Warn("Failed to deserialize session", map[string]interface{}{
				"error": err.Error(),
			})
			continue
		}

		// Apply filters
		if filter != nil && !s.matchesFilter(sessionData, filter) {
			continue
		}

		// Check if session is expired
		if time.Now().After(sessionData.ExpiresAt) {
			// Clean up expired session
			go s.DeleteSession(context.Background(), sessionData.SessionID)
			continue
		}

		sessions = append(sessions, sessionData)
	}

	// Apply pagination
	if filter != nil {
		if filter.Offset > 0 && filter.Offset < len(sessions) {
			sessions = sessions[filter.Offset:]
		}
		if filter.Limit > 0 && filter.Limit < len(sessions) {
			sessions = sessions[:filter.Limit]
		}
	}

	return sessions, nil
}

// DeleteUserSessions deletes all sessions for a user
func (s *SessionStore) DeleteUserSessions(ctx context.Context, userID uuid.UUID) error {
	pattern := s.buildUserSessionPattern(userID)

	keys, err := s.client.Keys(ctx, pattern).Result()
	if err != nil {
		return errors.NewInfrastructureError("REDIS_KEYS_ERROR", fmt.Sprintf("failed to get user sessions: %v", err))
	}

	if len(keys) == 0 {
		return nil
	}

	// Delete all sessions
	result, err := s.client.Del(ctx, keys...).Result()
	if err != nil {
		return errors.NewInfrastructureError("REDIS_DELETE_ERROR", fmt.Sprintf("failed to delete user sessions: %v", err))
	}

	// Update statistics
	s.updateStats(func(stats *SessionStats) {
		stats.ActiveSessions -= result
		stats.DeletedSessions += result
	})

	// Emit sessions deleted event
	if s.eventBus != nil {
		event := &events.BaseEvent{
			ID:      uuid.New().String(),
			Type:    "sessions.deleted",
			Time:    time.Now(),
			Version: "1.0",
			Source:  "session_store",
			Data: map[string]interface{}{
				"user_id": userID,
				"count":   result,
			},
		}
		s.eventBus.Publish(ctx, event)
	}

	s.logger.Info("User sessions deleted", map[string]interface{}{
		"user_id": userID,
		"count":   result,
	})

	return nil
}

// CleanupExpiredSessions removes expired sessions
func (s *SessionStore) CleanupExpiredSessions(ctx context.Context) (int64, error) {
	pattern := s.buildSessionPattern()

	keys, err := s.client.Keys(ctx, pattern).Result()
	if err != nil {
		return 0, errors.NewInfrastructureError("REDIS_KEYS_ERROR", fmt.Sprintf("failed to get sessions for cleanup: %v", err))
	}

	if len(keys) == 0 {
		return 0, nil
	}

	var expiredKeys []string
	now := time.Now()

	// Check each session for expiration
	for _, key := range keys {
		data, err := s.client.Get(ctx, key).Result()
		if err != nil {
			if err == redis.Nil {
				continue
			}
			s.logger.Warn("Failed to get session for cleanup", map[string]interface{}{
				"key":   key,
				"error": err.Error(),
			})
			continue
		}

		sessionData, err := s.deserializeSession(data)
		if err != nil {
			s.logger.Warn("Failed to deserialize session for cleanup", map[string]interface{}{
				"key":   key,
				"error": err.Error(),
			})
			// Add to expired keys to clean up corrupted data
			expiredKeys = append(expiredKeys, key)
			continue
		}

		if now.After(sessionData.ExpiresAt) {
			expiredKeys = append(expiredKeys, key)
		}
	}

	if len(expiredKeys) == 0 {
		return 0, nil
	}

	// Delete expired sessions
	result, err := s.client.Del(ctx, expiredKeys...).Result()
	if err != nil {
		return 0, errors.NewInfrastructureError("REDIS_DELETE_ERROR", fmt.Sprintf("failed to delete expired sessions: %v", err))
	}

	// Update statistics
	s.updateStats(func(stats *SessionStats) {
		stats.ActiveSessions -= result
		stats.ExpiredSessions += result
		stats.LastCleanup = now
		stats.CleanupCount++
	})

	s.logger.Info("Expired sessions cleaned up", map[string]interface{}{
		"count": result,
	})

	return result, nil
}

// GetStats returns session statistics
func (s *SessionStore) GetStats() *SessionStats {
	s.stats.mu.RLock()
	defer s.stats.mu.RUnlock()

	// Create a copy to avoid race conditions
	return &SessionStats{
		TotalSessions:   s.stats.TotalSessions,
		ActiveSessions:  s.stats.ActiveSessions,
		ExpiredSessions: s.stats.ExpiredSessions,
		CreatedSessions: s.stats.CreatedSessions,
		DeletedSessions: s.stats.DeletedSessions,
		LastCleanup:     s.stats.LastCleanup,
		CleanupCount:    s.stats.CleanupCount,
		EncryptedCount:  s.stats.EncryptedCount,
		CompressedCount: s.stats.CompressedCount,
		AverageSize:     s.stats.AverageSize,
	}
}

// Close closes the session store and cleanup routines
func (s *SessionStore) Close() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if !s.isRunning {
		return nil
	}

	// Stop cleanup routine
	if s.cleanupCancel != nil {
		s.cleanupCancel()
	}
	if s.cleanupTicker != nil {
		s.cleanupTicker.Stop()
	}

	s.isRunning = false
	s.logger.Info("Session store closed")

	return nil
}

// Helper methods

func (s *SessionStore) buildSessionKey(sessionID uuid.UUID) string {
	return fmt.Sprintf("%s:session:%s", s.config.KeyPrefix, sessionID.String())
}

func (s *SessionStore) buildUserSessionPattern(userID uuid.UUID) string {
	return fmt.Sprintf("%s:session:*", s.config.KeyPrefix)
}

func (s *SessionStore) buildSessionPattern() string {
	return fmt.Sprintf("%s:session:*", s.config.KeyPrefix)
}

func (s *SessionStore) storeSession(ctx context.Context, sessionData *SessionData, ttl time.Duration, encrypt, compress bool) error {
	// Serialize session data
	data, err := json.Marshal(sessionData)
	if err != nil {
		return errors.NewInfrastructureError("SERIALIZATION_ERROR", fmt.Sprintf("failed to serialize session: %v", err))
	}

	// Compress if enabled
	if compress && s.compressor.enabled {
		data, err = s.compressor.Compress(data)
		if err != nil {
			return errors.NewInfrastructureError("COMPRESSION_ERROR", fmt.Sprintf("failed to compress session: %v", err))
		}
		s.updateStats(func(stats *SessionStats) {
			stats.CompressedCount++
		})
	}

	// Encrypt if enabled
	if encrypt && s.encryptor != nil {
		data, err = s.encryptor.Encrypt(data)
		if err != nil {
			return errors.NewInfrastructureError("ENCRYPTION_ERROR", fmt.Sprintf("failed to encrypt session: %v", err))
		}
		s.updateStats(func(stats *SessionStats) {
			stats.EncryptedCount++
		})
	}

	key := s.buildSessionKey(sessionData.SessionID)

	// Store in Redis with TTL
	err = s.client.Set(ctx, key, string(data), ttl).Err()
	if err != nil {
		return errors.NewInfrastructureError("REDIS_SET_ERROR", fmt.Sprintf("failed to store session: %v", err))
	}

	// Update average size statistics
	s.updateStats(func(stats *SessionStats) {
		if stats.TotalSessions > 0 {
			stats.AverageSize = (stats.AverageSize*float64(stats.TotalSessions-1) + float64(len(data))) / float64(stats.TotalSessions)
		} else {
			stats.AverageSize = float64(len(data))
		}
	})

	return nil
}

func (s *SessionStore) deserializeSession(data string) (*SessionData, error) {
	dataBytes := []byte(data)

	// Decrypt if encryption is enabled
	if s.encryptor != nil {
		decrypted, err := s.encryptor.Decrypt(dataBytes)
		if err != nil {
			// Try without decryption for backward compatibility
			s.logger.Warn("Failed to decrypt session, trying without decryption", map[string]interface{}{
				"error": err.Error(),
			})
		} else {
			dataBytes = decrypted
		}
	}

	// Decompress if compression is enabled
	if s.compressor.enabled {
		decompressed, err := s.compressor.Decompress(dataBytes)
		if err != nil {
			// Try without decompression for backward compatibility
			s.logger.Warn("Failed to decompress session, trying without decompression", map[string]interface{}{
				"error": err.Error(),
			})
		} else {
			dataBytes = decompressed
		}
	}

	var sessionData SessionData
	err := json.Unmarshal(dataBytes, &sessionData)
	if err != nil {
		return nil, errors.NewInfrastructureError("DESERIALIZATION_ERROR", fmt.Sprintf("failed to deserialize session: %v", err))
	}

	return &sessionData, nil
}

func (s *SessionStore) matchesFilter(session *SessionData, filter *SessionFilter) bool {
	if filter.UserID != nil && session.UserID != *filter.UserID {
		return false
	}
	if filter.DeviceID != nil && session.DeviceID != *filter.DeviceID {
		return false
	}
	if filter.DeviceType != nil && session.DeviceType != *filter.DeviceType {
		return false
	}
	if filter.IPAddress != nil && session.IPAddress != *filter.IPAddress {
		return false
	}
	if filter.Active != nil && session.IsActive != *filter.Active {
		return false
	}
	if filter.Expired != nil {
		isExpired := time.Now().After(session.ExpiresAt)
		if *filter.Expired != isExpired {
			return false
		}
	}
	if filter.CreatedAfter != nil && session.CreatedAt.Before(*filter.CreatedAfter) {
		return false
	}
	if filter.CreatedBefore != nil && session.CreatedAt.After(*filter.CreatedBefore) {
		return false
	}
	return true
}

func (s *SessionStore) updateStats(updater func(*SessionStats)) {
	s.stats.mu.Lock()
	defer s.stats.mu.Unlock()
	updater(s.stats)
}

func (s *SessionStore) startCleanupRoutine() {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.isRunning {
		return
	}

	ctx, cancel := context.WithCancel(context.Background())
	s.cleanupCancel = cancel
	s.cleanupTicker = time.NewTicker(s.config.CleanupInterval)
	s.isRunning = true

	go func() {
		defer s.cleanupTicker.Stop()

		for {
			select {
			case <-ctx.Done():
				return
			case <-s.cleanupTicker.C:
				if _, err := s.CleanupExpiredSessions(ctx); err != nil {
					s.logger.Error("Failed to cleanup expired sessions", map[string]interface{}{
						"error": err.Error(),
					})
				}
			}
		}
	}()

	s.logger.Info("Session cleanup routine started", map[string]interface{}{
		"interval": s.config.CleanupInterval,
	})
}

// NewSessionEncryptor creates a new session encryptor
func NewSessionEncryptor(key string) (*SessionEncryptor, error) {
	keyBytes := []byte(key)
	if len(keyBytes) != 32 {
		return nil, fmt.Errorf("encryption key must be 32 bytes long")
	}

	block, err := aes.NewCipher(keyBytes)
	if err != nil {
		return nil, fmt.Errorf("failed to create cipher: %v", err)
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("failed to create GCM: %v", err)
	}

	return &SessionEncryptor{
		key: keyBytes,
		gcm: gcm,
	}, nil
}

// Encrypt encrypts session data
func (e *SessionEncryptor) Encrypt(data []byte) ([]byte, error) {
	e.mu.RLock()
	defer e.mu.RUnlock()

	nonce := make([]byte, e.gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, fmt.Errorf("failed to generate nonce: %v", err)
	}

	ciphertext := e.gcm.Seal(nonce, nonce, data, nil)
	return []byte(base64.StdEncoding.EncodeToString(ciphertext)), nil
}

// Decrypt decrypts session data
func (e *SessionEncryptor) Decrypt(data []byte) ([]byte, error) {
	e.mu.RLock()
	defer e.mu.RUnlock()

	// Decode base64
	ciphertext, err := base64.StdEncoding.DecodeString(string(data))
	if err != nil {
		return nil, fmt.Errorf("failed to decode base64: %v", err)
	}

	nonceSize := e.gcm.NonceSize()
	if len(ciphertext) < nonceSize {
		return nil, fmt.Errorf("ciphertext too short")
	}

	nonce, ciphertext := ciphertext[:nonceSize], ciphertext[nonceSize:]
	plaintext, err := e.gcm.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to decrypt: %v", err)
	}

	return plaintext, nil
}

// Compress compresses session data (placeholder implementation)
func (c *SessionCompressor) Compress(data []byte) ([]byte, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	if !c.enabled {
		return data, nil
	}

	// Simple compression placeholder - in production, use gzip or similar
	return data, nil
}

// Decompress decompresses session data (placeholder implementation)
func (c *SessionCompressor) Decompress(data []byte) ([]byte, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	if !c.enabled {
		return data, nil
	}

	// Simple decompression placeholder - in production, use gzip or similar
	return data, nil
}

// SessionStoreInterface defines the interface for session store operations
type SessionStoreInterface interface {
	CreateSession(ctx context.Context, userID uuid.UUID, options *SessionOptions) (*valueobject.SessionInfo, error)
	GetSession(ctx context.Context, sessionID uuid.UUID) (*SessionData, error)
	UpdateSession(ctx context.Context, sessionID uuid.UUID, data map[string]interface{}) error
	ExtendSession(ctx context.Context, sessionID uuid.UUID, duration time.Duration) error
	DeleteSession(ctx context.Context, sessionID uuid.UUID) error
	GetUserSessions(ctx context.Context, userID uuid.UUID, filter *SessionFilter) ([]*SessionData, error)
	DeleteUserSessions(ctx context.Context, userID uuid.UUID) error
	CleanupExpiredSessions(ctx context.Context) (int64, error)
	GetStats() *SessionStats
	Close() error
}

// Ensure interface compliance
var _ SessionStoreInterface = (*SessionStore)(nil)
