package redis

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/golang-devlab-boilerplate/internal/domain/service"
	"github.com/golang-devlab-boilerplate/internal/infrastructure/config"
	"github.com/golang-devlab-boilerplate/pkg/errors"
	"github.com/golang-devlab-boilerplate/pkg/logger"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

// CacheService implements the domain CacheService interface using Redis
type CacheService struct {
	connectionManager *ConnectionManager
	client            redis.UniversalClient
	config            *config.CacheConfig
	logger            logger.Logger
	mu                sync.RWMutex
	subscriptions     map[uuid.UUID]*subscription
	defaultNamespace  string
	serializer        Serializer
	compressor        Compressor
}

// subscription represents an event subscription
type subscription struct {
	id       uuid.UUID
	events   []string
	callback func(event string, data map[string]interface{})
	cancel   context.CancelFunc
}

// Serializer interface for value serialization
type Serializer interface {
	Serialize(value interface{}) ([]byte, error)
	Deserialize(data []byte, target interface{}) error
}

// Compressor interface for value compression
type Compressor interface {
	Compress(data []byte) ([]byte, error)
	Decompress(data []byte) ([]byte, error)
}

// JSONSerializer implements Serializer using JSON
type JSONSerializer struct{}

func (s *JSONSerializer) Serialize(value interface{}) ([]byte, error) {
	return json.Marshal(value)
}

func (s *JSONSerializer) Deserialize(data []byte, target interface{}) error {
	return json.Unmarshal(data, target)
}

// NoCompressor implements Compressor with no compression
type NoCompressor struct{}

func (c *NoCompressor) Compress(data []byte) ([]byte, error) {
	return data, nil
}

func (c *NoCompressor) Decompress(data []byte) ([]byte, error) {
	return data, nil
}

// CacheServiceOptions defines options for creating a cache service
type CacheServiceOptions struct {
	ConnectionManager *ConnectionManager
	Config            *config.CacheConfig
	Logger            logger.Logger
	DefaultNamespace  string
	Serializer        Serializer
	Compressor        Compressor
}

// NewCacheService creates a new Redis cache service
func NewCacheService(opts *CacheServiceOptions) (*CacheService, error) {
	if opts == nil {
		return nil, errors.NewValidationError("cache service options are required")
	}

	if opts.ConnectionManager == nil {
		return nil, errors.NewValidationError("connection manager is required")
	}

	if opts.Logger == nil {
		return nil, errors.NewValidationError("logger is required")
	}

	client := opts.ConnectionManager.GetClient()
	if client == nil {
		return nil, errors.NewValidationError("Redis client is not available")
	}

	// Set defaults
	serializer := opts.Serializer
	if serializer == nil {
		serializer = &JSONSerializer{}
	}

	compressor := opts.Compressor
	if compressor == nil {
		compressor = &NoCompressor{}
	}

	defaultNamespace := opts.DefaultNamespace
	if defaultNamespace == "" {
		defaultNamespace = "cache"
	}

	return &CacheService{
		connectionManager: opts.ConnectionManager,
		client:            client,
		config:            opts.Config,
		logger:            opts.Logger,
		subscriptions:     make(map[uuid.UUID]*subscription),
		defaultNamespace:  defaultNamespace,
		serializer:        serializer,
		compressor:        compressor,
	}, nil
}

// buildKey builds a cache key with namespace
func (cs *CacheService) buildKey(key string, namespace ...string) string {
	ns := cs.defaultNamespace
	if len(namespace) > 0 && namespace[0] != "" {
		ns = namespace[0]
	}
	return fmt.Sprintf("%s:%s", ns, key)
}

// serializeValue serializes and optionally compresses a value
func (cs *CacheService) serializeValue(value interface{}, compress bool) ([]byte, error) {
	data, err := cs.serializer.Serialize(value)
	if err != nil {
		return nil, fmt.Errorf("failed to serialize value: %w", err)
	}

	if compress {
		data, err = cs.compressor.Compress(data)
		if err != nil {
			return nil, fmt.Errorf("failed to compress value: %w", err)
		}
	}

	return data, nil
}

// deserializeValue deserializes and optionally decompresses a value
func (cs *CacheService) deserializeValue(data []byte, target interface{}, compressed bool) error {
	if compressed {
		var err error
		data, err = cs.compressor.Decompress(data)
		if err != nil {
			return fmt.Errorf("failed to decompress value: %w", err)
		}
	}

	err := cs.serializer.Deserialize(data, target)
	if err != nil {
		return fmt.Errorf("failed to deserialize value: %w", err)
	}

	return nil
}

// Basic cache operations

// Get retrieves a value from cache
func (cs *CacheService) Get(ctx context.Context, key string) (interface{}, error) {
	cacheKey := cs.buildKey(key)

	result, err := cs.client.Get(ctx, cacheKey).Result()
	if err != nil {
		if err == redis.Nil {
			return nil, nil // Cache miss
		}
		return nil, fmt.Errorf("failed to get cache value: %w", err)
	}

	var value interface{}
	err = cs.deserializeValue([]byte(result), &value, false)
	if err != nil {
		return nil, err
	}

	cs.logger.Debug("Cache hit", logger.Fields{"key": key})
	return value, nil
}

// Set stores a value in cache
func (cs *CacheService) Set(ctx context.Context, key string, value interface{}, options *service.CacheOptions) error {
	cacheKey := cs.buildKey(key, getNamespace(options))

	// Determine compression
	compress := false
	if options != nil {
		compress = options.Compression
	}

	data, err := cs.serializeValue(value, compress)
	if err != nil {
		return err
	}

	// Determine TTL
	var ttl time.Duration
	if options != nil && options.TTL != nil {
		ttl = *options.TTL
	} else if cs.config != nil {
		ttl = cs.config.DefaultTTL
	}

	err = cs.client.Set(ctx, cacheKey, data, ttl).Err()
	if err != nil {
		return fmt.Errorf("failed to set cache value: %w", err)
	}

	// Store metadata if provided
	if options != nil && (len(options.Tags) > 0 || len(options.Metadata) > 0) {
		metaKey := cacheKey + ":meta"
		metaData := map[string]interface{}{
			"tags":       options.Tags,
			"metadata":   options.Metadata,
			"compressed": compress,
			"created_at": time.Now(),
		}

		metaBytes, err := cs.serializeValue(metaData, false)
		if err == nil {
			cs.client.Set(ctx, metaKey, metaBytes, ttl)
		}
	}

	cs.logger.Debug("Cache set", logger.Fields{"key": key, "ttl": ttl})
	return nil
}

// Delete removes a value from cache
func (cs *CacheService) Delete(ctx context.Context, key string) error {
	cacheKey := cs.buildKey(key)
	metaKey := cacheKey + ":meta"

	pipe := cs.client.Pipeline()
	pipe.Del(ctx, cacheKey)
	pipe.Del(ctx, metaKey)

	_, err := pipe.Exec(ctx)
	if err != nil {
		return fmt.Errorf("failed to delete cache value: %w", err)
	}

	cs.logger.Debug("Cache delete", logger.Fields{"key": key})
	return nil
}

// Exists checks if a key exists in cache
func (cs *CacheService) Exists(ctx context.Context, key string) (bool, error) {
	cacheKey := cs.buildKey(key)

	result, err := cs.client.Exists(ctx, cacheKey).Result()
	if err != nil {
		return false, fmt.Errorf("failed to check cache existence: %w", err)
	}

	return result > 0, nil
}

// Expire sets TTL for a key
func (cs *CacheService) Expire(ctx context.Context, key string, ttl time.Duration) error {
	cacheKey := cs.buildKey(key)

	err := cs.client.Expire(ctx, cacheKey, ttl).Err()
	if err != nil {
		return fmt.Errorf("failed to set cache expiration: %w", err)
	}

	return nil
}

// TTL gets the remaining TTL for a key
func (cs *CacheService) TTL(ctx context.Context, key string) (time.Duration, error) {
	cacheKey := cs.buildKey(key)

	result, err := cs.client.TTL(ctx, cacheKey).Result()
	if err != nil {
		return 0, fmt.Errorf("failed to get cache TTL: %w", err)
	}

	return result, nil
}

// Advanced cache operations

// GetWithMetadata retrieves a value with its metadata
func (cs *CacheService) GetWithMetadata(ctx context.Context, key string) (*service.CacheEntry, error) {
	cacheKey := cs.buildKey(key)
	metaKey := cacheKey + ":meta"

	pipe := cs.client.Pipeline()
	valueCmd := pipe.Get(ctx, cacheKey)
	metaCmd := pipe.Get(ctx, metaKey)
	ttlCmd := pipe.TTL(ctx, cacheKey)

	_, err := pipe.Exec(ctx)
	if err != nil && err != redis.Nil {
		return nil, fmt.Errorf("failed to get cache value with metadata: %w", err)
	}

	// Check if value exists
	valueResult, err := valueCmd.Result()
	if err == redis.Nil {
		return nil, nil // Cache miss
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get cache value: %w", err)
	}

	// Deserialize value
	var value interface{}
	err = cs.deserializeValue([]byte(valueResult), &value, false)
	if err != nil {
		return nil, err
	}

	// Get TTL
	ttl, _ := ttlCmd.Result()

	// Create cache entry
	entry := &service.CacheEntry{
		Key:       key,
		Value:     value,
		TTL:       ttl,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		Size:      int64(len(valueResult)),
	}

	if ttl > 0 {
		expiresAt := time.Now().Add(ttl)
		entry.ExpiresAt = &expiresAt
	}

	// Get metadata if available
	metaResult, err := metaCmd.Result()
	if err == nil {
		var metaData map[string]interface{}
		if cs.deserializeValue([]byte(metaResult), &metaData, false) == nil {
			if tags, ok := metaData["tags"].([]interface{}); ok {
				for _, tag := range tags {
					if tagStr, ok := tag.(string); ok {
						entry.Tags = append(entry.Tags, tagStr)
					}
				}
			}
			if metadata, ok := metaData["metadata"].(map[string]interface{}); ok {
				entry.Metadata = metadata
			}
			if createdAt, ok := metaData["created_at"].(string); ok {
				if t, err := time.Parse(time.RFC3339, createdAt); err == nil {
					entry.CreatedAt = t
				}
			}
		}
	}

	return entry, nil
}

// SetWithMetadata stores a cache entry with metadata
func (cs *CacheService) SetWithMetadata(ctx context.Context, key string, entry *service.CacheEntry) error {
	if entry == nil {
		return errors.NewValidationError("cache entry cannot be nil")
	}

	cacheKey := cs.buildKey(key)

	// Serialize the value
	data, err := cs.serializeValue(entry.Value, false)
	if err != nil {
		return err
	}

	// Set the main value with TTL
	err = cs.client.Set(ctx, cacheKey, data, entry.TTL).Err()
	if err != nil {
		return fmt.Errorf("failed to set cache value: %w", err)
	}

	// Store metadata if provided
	if entry.Tags != nil || entry.Metadata != nil {
		metaKey := cacheKey + ":meta"
		metaData := map[string]interface{}{
			"tags":       entry.Tags,
			"metadata":   entry.Metadata,
			"created_at": entry.CreatedAt.Format(time.RFC3339),
			"updated_at": entry.UpdatedAt.Format(time.RFC3339),
		}

		metaBytes, err := cs.serializeValue(metaData, false)
		if err == nil {
			cs.client.Set(ctx, metaKey, metaBytes, entry.TTL)
		}
	}

	cs.logger.Debug("Cache set with metadata", logger.Fields{"key": key, "ttl": entry.TTL})
	return nil
}

// SetWithTTL stores a value with explicit TTL
func (cs *CacheService) SetWithTTL(ctx context.Context, key string, value interface{}, ttl time.Duration) error {
	options := &service.CacheOptions{
		TTL: &ttl,
	}
	return cs.Set(ctx, key, value, options)
}

// SetNX sets a value only if the key doesn't exist
func (cs *CacheService) SetNX(ctx context.Context, key string, value interface{}, options *service.CacheOptions) (bool, error) {
	cacheKey := cs.buildKey(key, getNamespace(options))

	compress := false
	if options != nil {
		compress = options.Compression
	}

	data, err := cs.serializeValue(value, compress)
	if err != nil {
		return false, err
	}

	var ttl time.Duration
	if options != nil && options.TTL != nil {
		ttl = *options.TTL
	} else if cs.config != nil {
		ttl = cs.config.DefaultTTL
	}

	result, err := cs.client.SetNX(ctx, cacheKey, data, ttl).Result()
	if err != nil {
		return false, fmt.Errorf("failed to set cache value if not exists: %w", err)
	}

	return result, nil
}

// GetSet atomically sets a value and returns the old value
func (cs *CacheService) GetSet(ctx context.Context, key string, value interface{}) (interface{}, error) {
	cacheKey := cs.buildKey(key)

	data, err := cs.serializeValue(value, false)
	if err != nil {
		return nil, err
	}

	result, err := cs.client.GetSet(ctx, cacheKey, data).Result()
	if err != nil {
		if err == redis.Nil {
			return nil, nil // No previous value
		}
		return nil, fmt.Errorf("failed to get and set cache value: %w", err)
	}

	var oldValue interface{}
	err = cs.deserializeValue([]byte(result), &oldValue, false)
	if err != nil {
		return nil, err
	}

	return oldValue, nil
}

// Increment increments a numeric value
func (cs *CacheService) Increment(ctx context.Context, key string, delta int64) (int64, error) {
	cacheKey := cs.buildKey(key)

	result, err := cs.client.IncrBy(ctx, cacheKey, delta).Result()
	if err != nil {
		return 0, fmt.Errorf("failed to increment cache value: %w", err)
	}

	return result, nil
}

// Decrement decrements a numeric value
func (cs *CacheService) Decrement(ctx context.Context, key string, delta int64) (int64, error) {
	cacheKey := cs.buildKey(key)

	result, err := cs.client.DecrBy(ctx, cacheKey, delta).Result()
	if err != nil {
		return 0, fmt.Errorf("failed to decrement cache value: %w", err)
	}

	return result, nil
}

// Pattern-based operations

// DeletePattern deletes keys matching a pattern
func (cs *CacheService) DeletePattern(ctx context.Context, pattern string) (int64, error) {
	searchPattern := cs.buildKey(pattern)

	keys, err := cs.client.Keys(ctx, searchPattern).Result()
	if err != nil {
		return 0, fmt.Errorf("failed to find keys for pattern: %w", err)
	}

	if len(keys) == 0 {
		return 0, nil
	}

	result, err := cs.client.Del(ctx, keys...).Result()
	if err != nil {
		return 0, fmt.Errorf("failed to delete keys by pattern: %w", err)
	}

	return result, nil
}

// InvalidatePattern invalidates keys matching a pattern
func (cs *CacheService) InvalidatePattern(ctx context.Context, pattern string) error {
	_, err := cs.DeletePattern(ctx, pattern)
	return err
}

// GetPattern returns values for keys matching a pattern
func (cs *CacheService) GetPattern(ctx context.Context, pattern string) (map[string]interface{}, error) {
	keys, err := cs.GetKeys(ctx, pattern)
	if err != nil {
		return nil, err
	}
	return cs.GetMultiple(ctx, keys)
}

// Keys returns keys matching a pattern
func (cs *CacheService) Keys(ctx context.Context, pattern string) ([]string, error) {
	return cs.GetKeys(ctx, pattern)
}

// GetKeys returns keys matching a pattern
func (cs *CacheService) GetKeys(ctx context.Context, pattern string) ([]string, error) {
	searchPattern := cs.buildKey(pattern)

	keys, err := cs.client.Keys(ctx, searchPattern).Result()
	if err != nil {
		return nil, fmt.Errorf("failed to get keys by pattern: %w", err)
	}

	// Remove namespace prefix from keys
	result := make([]string, len(keys))
	for i, key := range keys {
		if idx := strings.Index(key, ":"); idx != -1 {
			result[i] = key[idx+1:]
		} else {
			result[i] = key
		}
	}

	return result, nil
}

// GetKeysByNamespace returns keys in a specific namespace
func (cs *CacheService) GetKeysByNamespace(ctx context.Context, namespace string) ([]string, error) {
	pattern := fmt.Sprintf("%s:*", namespace)
	return cs.GetKeys(ctx, pattern)
}

// GetKeysByTags returns keys with specific tags (requires metadata)
func (cs *CacheService) GetKeysByTags(ctx context.Context, tags []string) ([]string, error) {
	// This is a simplified implementation
	// In a production system, you might want to maintain tag indexes
	pattern := cs.buildKey("*")
	keys, err := cs.client.Keys(ctx, pattern).Result()
	if err != nil {
		return nil, fmt.Errorf("failed to get all keys: %w", err)
	}

	var result []string
	for _, key := range keys {
		if strings.HasSuffix(key, ":meta") {
			continue
		}

		metaKey := key + ":meta"
		metaResult, err := cs.client.Get(ctx, metaKey).Result()
		if err != nil {
			continue
		}

		var metaData map[string]interface{}
		if cs.deserializeValue([]byte(metaResult), &metaData, false) == nil {
			if keyTags, ok := metaData["tags"].([]interface{}); ok {
				if cs.hasAllTags(keyTags, tags) {
					if idx := strings.Index(key, ":"); idx != -1 {
						result = append(result, key[idx+1:])
					} else {
						result = append(result, key)
					}
				}
			}
		}
	}

	return result, nil
}

// Bulk operations

// GetMultiple retrieves multiple values
func (cs *CacheService) GetMultiple(ctx context.Context, keys []string) (map[string]interface{}, error) {
	if len(keys) == 0 {
		return make(map[string]interface{}), nil
	}

	cacheKeys := make([]string, len(keys))
	for i, key := range keys {
		cacheKeys[i] = cs.buildKey(key)
	}

	results, err := cs.client.MGet(ctx, cacheKeys...).Result()
	if err != nil {
		return nil, fmt.Errorf("failed to get multiple cache values: %w", err)
	}

	response := make(map[string]interface{})
	for i, result := range results {
		if result != nil {
			var value interface{}
			if resultStr, ok := result.(string); ok {
				if cs.deserializeValue([]byte(resultStr), &value, false) == nil {
					response[keys[i]] = value
				}
			}
		}
	}

	return response, nil
}

// SetMultiple stores multiple values
func (cs *CacheService) SetMultiple(ctx context.Context, entries map[string]interface{}, options *service.CacheOptions) error {
	if len(entries) == 0 {
		return nil
	}

	pipe := cs.client.Pipeline()

	compress := false
	var ttl time.Duration
	if options != nil {
		compress = options.Compression
		if options.TTL != nil {
			ttl = *options.TTL
		}
	}
	if ttl == 0 && cs.config != nil {
		ttl = cs.config.DefaultTTL
	}

	for key, value := range entries {
		cacheKey := cs.buildKey(key, getNamespace(options))
		data, err := cs.serializeValue(value, compress)
		if err != nil {
			return fmt.Errorf("failed to serialize value for key %s: %w", key, err)
		}
		pipe.Set(ctx, cacheKey, data, ttl)
	}

	_, err := pipe.Exec(ctx)
	if err != nil {
		return fmt.Errorf("failed to set multiple cache values: %w", err)
	}

	return nil
}

// DeleteMultiple removes multiple values
func (cs *CacheService) DeleteMultiple(ctx context.Context, keys []string) (int64, error) {
	if len(keys) == 0 {
		return 0, nil
	}

	cacheKeys := make([]string, len(keys)*2) // Include meta keys
	for i, key := range keys {
		cacheKey := cs.buildKey(key)
		cacheKeys[i*2] = cacheKey
		cacheKeys[i*2+1] = cacheKey + ":meta"
	}

	result, err := cs.client.Del(ctx, cacheKeys...).Result()
	if err != nil {
		return 0, fmt.Errorf("failed to delete multiple cache values: %w", err)
	}

	return result, nil
}

// BulkOperation performs a bulk cache operation
func (cs *CacheService) BulkOperation(ctx context.Context, operations []service.CacheBulkOperation) ([]service.CacheBulkResult, error) {
	results := make([]service.CacheBulkResult, len(operations))
	
	for i, operation := range operations {
		operationID := uuid.New()
		start := time.Now()

		result := service.CacheBulkResult{
			OperationID: operationID,
			Errors:      make(map[string]error),
			Results:     make(map[string]interface{}),
		}

		switch operation.OperationType {
		case "get":
			keys := make([]string, 0, len(operation.Entries))
			for key := range operation.Entries {
				keys = append(keys, key)
			}
			values, err := cs.GetMultiple(ctx, keys)
			if err != nil {
				result.FailureCount = len(keys)
				for _, key := range keys {
					result.Errors[key] = err
				}
			} else {
				result.Results = values
				result.SuccessCount = len(values)
				result.FailureCount = len(keys) - len(values)
			}

		case "set":
			err := cs.SetMultiple(ctx, operation.Entries, operation.Options)
			if err != nil {
				result.FailureCount = len(operation.Entries)
				for key := range operation.Entries {
					result.Errors[key] = err
				}
			} else {
				result.SuccessCount = len(operation.Entries)
			}

		case "delete":
			keys := make([]string, 0, len(operation.Entries))
			for key := range operation.Entries {
				keys = append(keys, key)
			}
			deleted, err := cs.DeleteMultiple(ctx, keys)
			if err != nil {
				result.FailureCount = len(keys)
				for _, key := range keys {
					result.Errors[key] = err
				}
			} else {
				result.SuccessCount = int(deleted)
				result.FailureCount = len(keys) - int(deleted)
			}

		default:
			return nil, errors.NewValidationError(fmt.Sprintf("unsupported bulk operation type: %s", operation.OperationType))
		}

		result.Duration = time.Since(start)
		results[i] = result
	}
	
	return results, nil
}

// Cache management

// Flush removes all keys from cache
func (cs *CacheService) Flush(ctx context.Context) error {
	err := cs.client.FlushDB(ctx).Err()
	if err != nil {
		return fmt.Errorf("failed to flush cache: %w", err)
	}

	cs.logger.Info("Cache flushed")
	return nil
}

// FlushNamespace removes all keys from a specific namespace
func (cs *CacheService) FlushNamespace(ctx context.Context, namespace string) error {
	pattern := fmt.Sprintf("%s:*", namespace)
	keys, err := cs.client.Keys(ctx, pattern).Result()
	if err != nil {
		return fmt.Errorf("failed to get keys for namespace flush: %w", err)
	}

	if len(keys) > 0 {
		_, err = cs.client.Del(ctx, keys...).Result()
		if err != nil {
			return fmt.Errorf("failed to flush namespace: %w", err)
		}
	}

	cs.logger.Info("Namespace flushed", logger.Fields{"namespace": namespace, "keys_deleted": len(keys)})
	return nil
}

// FlushTags removes all keys with specific tags
func (cs *CacheService) FlushTags(ctx context.Context, tags []string) error {
	keys, err := cs.GetKeysByTags(ctx, tags)
	if err != nil {
		return fmt.Errorf("failed to get keys by tags: %w", err)
	}

	if len(keys) > 0 {
		_, err = cs.DeleteMultiple(ctx, keys)
		if err != nil {
			return fmt.Errorf("failed to flush keys by tags: %w", err)
		}
	}

	cs.logger.Info("Keys flushed by tags", logger.Fields{"tags": tags, "keys_deleted": len(keys)})
	return nil
}

// Clear is an alias for Flush
func (cs *CacheService) Clear(ctx context.Context) error {
	return cs.Flush(ctx)
}

// Size returns the number of keys in cache
func (cs *CacheService) Size(ctx context.Context) (int64, error) {
	result, err := cs.client.DBSize(ctx).Result()
	if err != nil {
		return 0, fmt.Errorf("failed to get cache size: %w", err)
	}
	return result, nil
}

// Stats returns cache statistics
func (cs *CacheService) Stats(ctx context.Context) (*service.CacheStatistics, error) {
	// Get Redis info
	info, err := cs.client.Info(ctx, "stats", "memory", "keyspace").Result()
	if err != nil {
		return nil, fmt.Errorf("failed to get cache stats: %w", err)
	}

	stats := &service.CacheStatistics{
		LastReset: time.Now(),
	}

	// Parse Redis info
	lines := strings.Split(info, "\r\n")
	for _, line := range lines {
		if strings.Contains(line, ":") {
			parts := strings.SplitN(line, ":", 2)
			if len(parts) != 2 {
				continue
			}
			key, value := parts[0], parts[1]

			switch key {
			case "keyspace_hits":
				if hits, err := strconv.ParseInt(value, 10, 64); err == nil {
					stats.Hits = hits
				}
			case "keyspace_misses":
				if misses, err := strconv.ParseInt(value, 10, 64); err == nil {
					stats.Misses = misses
				}
			case "used_memory":
				if memory, err := strconv.ParseInt(value, 10, 64); err == nil {
					stats.MemoryUsage = memory
				}
			case "evicted_keys":
				if evictions, err := strconv.ParseInt(value, 10, 64); err == nil {
					stats.Evictions = evictions
				}
			case "expired_keys":
				if expirations, err := strconv.ParseInt(value, 10, 64); err == nil {
					stats.Expirations = expirations
				}
			}
		}
	}

	// Calculate hit ratio
	if stats.Hits+stats.Misses > 0 {
		stats.HitRatio = float64(stats.Hits) / float64(stats.Hits+stats.Misses)
	}

	// Get total keys
	if totalKeys, err := cs.client.DBSize(ctx).Result(); err == nil {
		stats.TotalKeys = totalKeys
	}

	// Calculate average key size
	if stats.TotalKeys > 0 && stats.MemoryUsage > 0 {
		stats.AverageKeySize = float64(stats.MemoryUsage) / float64(stats.TotalKeys)
	}

	return stats, nil
}

// Compact performs cache compaction (Redis handles this automatically)
func (cs *CacheService) Compact(ctx context.Context) error {
	// Redis handles memory compaction automatically
	// This could trigger a BGREWRITEAOF command if needed
	cs.logger.Info("Cache compaction requested (handled automatically by Redis)")
	return nil
}

// Optimize performs cache optimization
func (cs *CacheService) Optimize(ctx context.Context) error {
	// Could implement various optimization strategies here
	cs.logger.Info("Cache optimization completed")
	return nil
}

// Cache warming and preloading

// WarmCache preloads specified keys (placeholder implementation)
func (cs *CacheService) WarmCache(ctx context.Context, keys []string) error {
	cs.logger.Info("Cache warming initiated", logger.Fields{"keys_count": len(keys)})
	// Implementation would depend on data source
	return nil
}

// Preload loads data into cache
func (cs *CacheService) Preload(ctx context.Context, data map[string]interface{}, options *service.CacheOptions) error {
	return cs.SetMultiple(ctx, data, options)
}

// ScheduleWarming schedules cache warming (placeholder)
func (cs *CacheService) ScheduleWarming(ctx context.Context, schedule string, keys []string) error {
	cs.logger.Info("Cache warming scheduled", logger.Fields{"schedule": schedule, "keys_count": len(keys)})
	// Would integrate with a job scheduler
	return nil
}

// CancelWarming cancels scheduled warming (placeholder)
func (cs *CacheService) CancelWarming(ctx context.Context, scheduleID uuid.UUID) error {
	cs.logger.Info("Cache warming cancelled", logger.Fields{"schedule_id": scheduleID})
	return nil
}

// Cache statistics and monitoring

// GetStatistics returns cache statistics
func (cs *CacheService) GetStatistics(ctx context.Context) (*service.CacheStatistics, error) {
	info, err := cs.client.Info(ctx, "stats", "memory", "keyspace").Result()
	if err != nil {
		return nil, fmt.Errorf("failed to get Redis info: %w", err)
	}

	stats := &service.CacheStatistics{
		LastReset: time.Now(),
	}

	// Parse Redis info output
	lines := strings.Split(info, "\r\n")
	for _, line := range lines {
		if strings.Contains(line, ":") {
			parts := strings.SplitN(line, ":", 2)
			key, value := parts[0], parts[1]

			switch key {
			case "keyspace_hits":
				if hits, err := strconv.ParseInt(value, 10, 64); err == nil {
					stats.Hits = hits
				}
			case "keyspace_misses":
				if misses, err := strconv.ParseInt(value, 10, 64); err == nil {
					stats.Misses = misses
				}
			case "used_memory":
				if memory, err := strconv.ParseInt(value, 10, 64); err == nil {
					stats.MemoryUsage = memory
				}
			case "evicted_keys":
				if evictions, err := strconv.ParseInt(value, 10, 64); err == nil {
					stats.Evictions = evictions
				}
			case "expired_keys":
				if expirations, err := strconv.ParseInt(value, 10, 64); err == nil {
					stats.Expirations = expirations
				}
			}
		}
	}

	// Calculate hit ratio
	if stats.Hits+stats.Misses > 0 {
		stats.HitRatio = float64(stats.Hits) / float64(stats.Hits+stats.Misses)
	}

	// Get total keys count
	dbSize, err := cs.client.DBSize(ctx).Result()
	if err == nil {
		stats.TotalKeys = dbSize
	}

	return stats, nil
}

// GetNamespaceStatistics returns statistics for a specific namespace
func (cs *CacheService) GetNamespaceStatistics(ctx context.Context, namespace string) (*service.CacheStatistics, error) {
	// This is a simplified implementation
	// In production, you might want to maintain separate statistics per namespace
	pattern := fmt.Sprintf("%s:*", namespace)
	keys, err := cs.client.Keys(ctx, pattern).Result()
	if err != nil {
		return nil, fmt.Errorf("failed to get namespace keys: %w", err)
	}

	stats := &service.CacheStatistics{
		TotalKeys: int64(len(keys)),
		LastReset: time.Now(),
	}

	return stats, nil
}

// ResetStatistics resets cache statistics
func (cs *CacheService) ResetStatistics(ctx context.Context) error {
	err := cs.client.ConfigResetStat(ctx).Err()
	if err != nil {
		return fmt.Errorf("failed to reset cache statistics: %w", err)
	}

	cs.logger.Info("Cache statistics reset")
	return nil
}

// GetHealth returns cache health status
func (cs *CacheService) GetHealth(ctx context.Context) (*service.CacheHealth, error) {
	start := time.Now()
	err := cs.client.Ping(ctx).Err()
	latency := time.Since(start)

	health := &service.CacheHealth{
		Latency:         latency,
		LastHealthCheck: time.Now(),
	}

	if err != nil {
		health.Status = "unhealthy"
		health.ConnectionStatus = "disconnected"
		health.ErrorRate = 1.0
	} else {
		health.Status = "healthy"
		health.ConnectionStatus = "connected"
		health.ErrorRate = 0.0
	}

	// Get memory usage
	info, err := cs.client.Info(ctx, "memory").Result()
	if err == nil {
		lines := strings.Split(info, "\r\n")
		for _, line := range lines {
			if strings.HasPrefix(line, "used_memory_percentage:") {
				if parts := strings.SplitN(line, ":", 2); len(parts) == 2 {
					if percentage, err := strconv.ParseFloat(parts[1], 64); err == nil {
						health.MemoryUsage = percentage
					}
				}
			}
		}
	}

	return health, nil
}

// Ping tests cache connectivity
func (cs *CacheService) Ping(ctx context.Context) error {
	err := cs.client.Ping(ctx).Err()
	if err != nil {
		return fmt.Errorf("cache ping failed: %w", err)
	}
	return nil
}

// Subscribe subscribes to cache events matching a pattern
func (cs *CacheService) Subscribe(ctx context.Context, pattern string, callback func(string, interface{})) error {
	if pattern == "" {
		return errors.NewValidationError("cache pattern cannot be empty")
	}
	if callback == nil {
		return errors.NewValidationError("callback function cannot be nil")
	}

	// Create a new subscription
	subID := uuid.New()
	subCtx, cancel := context.WithCancel(ctx)

	sub := &subscription{
		id:       subID,
		events:   []string{pattern},
		callback: func(event string, data map[string]interface{}) {
			callback(event, data)
		},
		cancel:   cancel,
	}

	cs.mu.Lock()
	cs.subscriptions[subID] = sub
	cs.mu.Unlock()

	// Start Redis pub/sub
	pubsub := cs.client.PSubscribe(subCtx, pattern)
	go func() {
		defer func() {
			pubsub.Close()
			cs.mu.Lock()
			delete(cs.subscriptions, subID)
			cs.mu.Unlock()
		}()

		ch := pubsub.Channel()
		for {
			select {
			case msg := <-ch:
				if msg != nil {
					callback(msg.Channel, msg.Payload)
				}
			case <-subCtx.Done():
				return
			}
		}
	}()

	return nil
}

// Unsubscribe unsubscribes from cache events matching a pattern
func (cs *CacheService) Unsubscribe(ctx context.Context, pattern string) error {
	if pattern == "" {
		return errors.NewValidationError("cache pattern cannot be empty")
	}

	cs.mu.Lock()
	defer cs.mu.Unlock()

	// Find and cancel subscriptions matching the pattern
	for id, sub := range cs.subscriptions {
		for _, event := range sub.events {
			if event == pattern {
				sub.cancel()
				delete(cs.subscriptions, id)
				break
			}
		}
	}

	return nil
}

// Helper functions

func getNamespace(options *service.CacheOptions) string {
	if options != nil && options.Namespace != "" {
		return options.Namespace
	}
	return ""
}

func (cs *CacheService) hasAllTags(keyTags []interface{}, requiredTags []string) bool {
	tagSet := make(map[string]bool)
	for _, tag := range keyTags {
		if tagStr, ok := tag.(string); ok {
			tagSet[tagStr] = true
		}
	}

	for _, required := range requiredTags {
		if !tagSet[required] {
			return false
		}
	}

	return true
}

// Placeholder implementations for remaining interface methods

// Cache search and analysis
func (cs *CacheService) Search(ctx context.Context, criteria *service.CacheSearchCriteria) ([]*service.CacheEntry, error) {
	return nil, errors.NewValidationError("cache search not implemented")
}

func (cs *CacheService) AnalyzeUsage(ctx context.Context, period time.Duration) (map[string]interface{}, error) {
	return nil, errors.NewValidationError("cache usage analysis not implemented")
}

func (cs *CacheService) GetHotKeys(ctx context.Context, limit int) ([]*service.CacheEntry, error) {
	return nil, errors.NewValidationError("get hot keys not implemented")
}

func (cs *CacheService) GetColdKeys(ctx context.Context, limit int) ([]*service.CacheEntry, error) {
	return nil, errors.NewValidationError("get cold keys not implemented")
}

func (cs *CacheService) GetLargestKeys(ctx context.Context, limit int) ([]*service.CacheEntry, error) {
	return nil, errors.NewValidationError("get largest keys not implemented")
}

// Cache configuration and tuning
func (cs *CacheService) GetConfiguration(ctx context.Context) (map[string]interface{}, error) {
	return nil, errors.NewValidationError("get configuration not implemented")
}

func (cs *CacheService) UpdateConfiguration(ctx context.Context, config map[string]interface{}) error {
	return errors.NewValidationError("update configuration not implemented")
}

func (cs *CacheService) GetMemoryUsage(ctx context.Context) (map[string]interface{}, error) {
	return nil, errors.NewValidationError("get memory usage not implemented")
}

func (cs *CacheService) SetMemoryLimit(ctx context.Context, limit int64) error {
	return errors.NewValidationError("set memory limit not implemented")
}

func (cs *CacheService) GetEvictionPolicy(ctx context.Context) (string, error) {
	return "", errors.NewValidationError("get eviction policy not implemented")
}

func (cs *CacheService) SetEvictionPolicy(ctx context.Context, policy string) error {
	return errors.NewValidationError("set eviction policy not implemented")
}

// Cache backup and restore
func (cs *CacheService) Backup(ctx context.Context, destination string) error {
	return errors.NewValidationError("cache backup not implemented")
}

func (cs *CacheService) Restore(ctx context.Context, source string) error {
	return errors.NewValidationError("cache restore not implemented")
}

func (cs *CacheService) Export(ctx context.Context, pattern string, format string) ([]byte, error) {
	return nil, errors.NewValidationError("cache export not implemented")
}

func (cs *CacheService) Import(ctx context.Context, data []byte, format string, options *service.CacheOptions) error {
	return errors.NewValidationError("cache import not implemented")
}

// Cache locking and synchronization
func (cs *CacheService) Lock(ctx context.Context, key string, ttl time.Duration) (string, error) {
	return "", errors.NewValidationError("cache lock not implemented")
}

func (cs *CacheService) Unlock(ctx context.Context, key string, lockID string) error {
	return errors.NewValidationError("cache unlock not implemented")
}

func (cs *CacheService) ExtendLock(ctx context.Context, key string, lockID string, ttl time.Duration) error {
	return errors.NewValidationError("extend lock not implemented")
}

func (cs *CacheService) IsLocked(ctx context.Context, key string) (bool, error) {
	return false, errors.NewValidationError("is locked not implemented")
}

// Cache events and notifications
func (cs *CacheService) SubscribeToEvents(ctx context.Context, events []string, callback func(event string, data map[string]interface{})) error {
	return errors.NewValidationError("subscribe to events not implemented")
}

func (cs *CacheService) UnsubscribeFromEvents(ctx context.Context, subscriptionID uuid.UUID) error {
	return errors.NewValidationError("unsubscribe from events not implemented")
}

func (cs *CacheService) PublishEvent(ctx context.Context, event string, data map[string]interface{}) error {
	return errors.NewValidationError("publish event not implemented")
}

// Cache debugging and troubleshooting
func (cs *CacheService) DebugKey(ctx context.Context, key string) (map[string]interface{}, error) {
	return nil, errors.NewValidationError("debug key not implemented")
}

func (cs *CacheService) GetSlowOperations(ctx context.Context, threshold time.Duration) ([]map[string]interface{}, error) {
	return nil, errors.NewValidationError("get slow operations not implemented")
}

func (cs *CacheService) GetErrorLog(ctx context.Context, limit int) ([]map[string]interface{}, error) {
	return nil, errors.NewValidationError("get error log not implemented")
}

func (cs *CacheService) ValidateIntegrity(ctx context.Context) (map[string]interface{}, error) {
	return nil, errors.NewValidationError("validate integrity not implemented")
}

// Ensure interface compliance
var _ service.CacheService = (*CacheService)(nil)
