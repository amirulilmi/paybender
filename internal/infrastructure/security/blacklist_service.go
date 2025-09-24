package security

import (
	"context"
	"fmt"
	"time"

	"github.com/golang-devlab-boilerplate/internal/domain/errors"
	"github.com/golang-devlab-boilerplate/internal/domain/service"
	"github.com/golang-devlab-boilerplate/pkg/logger"
)

// BlacklistService implements BlacklistServiceInterface using cache service
type BlacklistService struct {
	cacheService service.CacheService
	logger       logger.Logger
	namespace    string
}

// NewBlacklistService creates a new blacklist service
func NewBlacklistService(cacheService service.CacheService, logger logger.Logger) *BlacklistService {
	return &BlacklistService{
		cacheService: cacheService,
		logger:       logger,
		namespace:    "blacklist",
	}
}

// Add adds a token to the blacklist
func (bs *BlacklistService) Add(ctx context.Context, jti string, expiry time.Time) error {
	if jti == "" {
		return errors.NewValidationError("INVALID_JTI", "JTI cannot be empty")
	}

	key := bs.buildKey(jti)
	ttl := time.Until(expiry)
	if ttl <= 0 {
		// Token already expired, no need to blacklist
		return nil
	}

	options := &service.CacheOptions{
		Namespace: bs.namespace,
		TTL:       &ttl,
	}

	err := bs.cacheService.Set(ctx, key, true, options)
	if err != nil {
		bs.logger.Error("Failed to add token to blacklist", logger.Fields{
			"jti":   jti,
			"error": err,
		})
		return errors.NewInfrastructureError("BLACKLIST_ADD_FAILED", "failed to add token to blacklist")
	}

	bs.logger.Debug("Token added to blacklist", logger.Fields{
		"jti":    jti,
		"expiry": expiry,
	})

	return nil
}

// Exists checks if a token is blacklisted
func (bs *BlacklistService) Exists(ctx context.Context, jti string) (bool, error) {
	if jti == "" {
		return false, nil
	}

	key := bs.buildKey(jti)
	exists, err := bs.cacheService.Exists(ctx, key)
	if err != nil {
		bs.logger.Error("Failed to check token blacklist", logger.Fields{
			"jti":   jti,
			"error": err,
		})
		return false, errors.NewInfrastructureError("BLACKLIST_CHECK_FAILED", "failed to check token blacklist")
	}

	return exists, nil
}

// Remove removes a token from the blacklist
func (bs *BlacklistService) Remove(ctx context.Context, jti string) error {
	if jti == "" {
		return errors.NewValidationError("INVALID_JTI", "JTI cannot be empty")
	}

	key := bs.buildKey(jti)
	err := bs.cacheService.Delete(ctx, key)
	if err != nil {
		bs.logger.Error("Failed to remove token from blacklist", logger.Fields{
			"jti":   jti,
			"error": err,
		})
		return errors.NewInfrastructureError("BLACKLIST_REMOVE_FAILED", "failed to remove token from blacklist")
	}

	bs.logger.Debug("Token removed from blacklist", logger.Fields{
		"jti": jti,
	})

	return nil
}

// Cleanup removes expired tokens from the blacklist
func (bs *BlacklistService) Cleanup(ctx context.Context) error {
	// Redis automatically handles TTL expiration, so this is a no-op
	// We could implement pattern-based cleanup if needed
	bs.logger.Debug("Blacklist cleanup completed (handled automatically by Redis)")
	return nil
}

// buildKey builds the cache key for a JTI
func (bs *BlacklistService) buildKey(jti string) string {
	return fmt.Sprintf("%s:%s", bs.namespace, jti)
}

// Ensure BlacklistService implements BlacklistServiceInterface
var _ BlacklistServiceInterface = (*BlacklistService)(nil)