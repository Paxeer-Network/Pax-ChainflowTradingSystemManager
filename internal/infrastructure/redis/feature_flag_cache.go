package redis

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/chainflow/systemmanager/internal/domain/models"
	"github.com/redis/go-redis/v9"
)

// FeatureFlagCache handles caching of feature flags
type FeatureFlagCache struct {
	client *redis.Client
	ttl    time.Duration
}

// NewFeatureFlagCache creates a new feature flag cache
func NewFeatureFlagCache(client *redis.Client, ttl time.Duration) *FeatureFlagCache {
	return &FeatureFlagCache{
		client: client,
		ttl:    ttl,
	}
}

// GetFlag retrieves a cached feature flag by key
func (c *FeatureFlagCache) GetFlag(ctx context.Context, key string) (*models.FeatureFlag, error) {
	cacheKey := fmt.Sprintf("feature_flag:%s", key)
	
	data, err := c.client.Get(ctx, cacheKey).Bytes()
	if err != nil {
		if err == redis.Nil {
			return nil, nil // Cache miss, not an error
		}
		return nil, fmt.Errorf("failed to get flag from cache: %w", err)
	}

	var flag models.FeatureFlag
	if err := json.Unmarshal(data, &flag); err != nil {
		return nil, fmt.Errorf("failed to unmarshal flag: %w", err)
	}

	return &flag, nil
}

// SetFlag caches a feature flag
func (c *FeatureFlagCache) SetFlag(ctx context.Context, flag *models.FeatureFlag) error {
	cacheKey := fmt.Sprintf("feature_flag:%s", flag.FlagKey)
	
	data, err := json.Marshal(flag)
	if err != nil {
		return fmt.Errorf("failed to marshal flag: %w", err)
	}

	if err := c.client.Set(ctx, cacheKey, data, c.ttl).Err(); err != nil {
		return fmt.Errorf("failed to set flag in cache: %w", err)
	}

	return nil
}

// DeleteFlag removes a feature flag from cache
func (c *FeatureFlagCache) DeleteFlag(ctx context.Context, key string) error {
	cacheKey := fmt.Sprintf("feature_flag:%s", key)
	
	if err := c.client.Del(ctx, cacheKey).Err(); err != nil {
		return fmt.Errorf("failed to delete flag from cache: %w", err)
	}

	return nil
}

// GetOverride retrieves a cached override
func (c *FeatureFlagCache) GetOverride(ctx context.Context, flagKey, targetType, targetID string) (*models.FeatureFlagOverride, error) {
	cacheKey := fmt.Sprintf("feature_flag_override:%s:%s:%s", flagKey, targetType, targetID)
	
	data, err := c.client.Get(ctx, cacheKey).Bytes()
	if err != nil {
		if err == redis.Nil {
			return nil, nil // Cache miss
		}
		return nil, fmt.Errorf("failed to get override from cache: %w", err)
	}

	var override models.FeatureFlagOverride
	if err := json.Unmarshal(data, &override); err != nil {
		return nil, fmt.Errorf("failed to unmarshal override: %w", err)
	}

	return &override, nil
}

// SetOverride caches an override
func (c *FeatureFlagCache) SetOverride(ctx context.Context, flagKey string, override *models.FeatureFlagOverride) error {
	cacheKey := fmt.Sprintf("feature_flag_override:%s:%s:%s", flagKey, override.TargetType, override.TargetID)
	
	data, err := json.Marshal(override)
	if err != nil {
		return fmt.Errorf("failed to marshal override: %w", err)
	}

	if err := c.client.Set(ctx, cacheKey, data, c.ttl).Err(); err != nil {
		return fmt.Errorf("failed to set override in cache: %w", err)
	}

	return nil
}

// DeleteOverride removes an override from cache
func (c *FeatureFlagCache) DeleteOverride(ctx context.Context, flagKey, targetType, targetID string) error {
	cacheKey := fmt.Sprintf("feature_flag_override:%s:%s:%s", flagKey, targetType, targetID)
	
	if err := c.client.Del(ctx, cacheKey).Err(); err != nil {
		return fmt.Errorf("failed to delete override from cache: %w", err)
	}

	return nil
}

// InvalidateAll clears all feature flag caches (use sparingly)
func (c *FeatureFlagCache) InvalidateAll(ctx context.Context) error {
	// Use SCAN to find all feature flag keys
	iter := c.client.Scan(ctx, 0, "feature_flag:*", 0).Iterator()
	
	keys := []string{}
	for iter.Next(ctx) {
		keys = append(keys, iter.Val())
	}
	
	if err := iter.Err(); err != nil {
		return fmt.Errorf("failed to scan cache keys: %w", err)
	}

	if len(keys) > 0 {
		if err := c.client.Del(ctx, keys...).Err(); err != nil {
			return fmt.Errorf("failed to delete cache keys: %w", err)
		}
	}

	return nil
}
