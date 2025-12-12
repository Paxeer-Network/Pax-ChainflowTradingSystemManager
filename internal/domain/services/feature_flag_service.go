package services

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"time"

	"github.com/chainflow/systemmanager/internal/domain/models"
	"github.com/chainflow/systemmanager/internal/domain/repositories"
	"github.com/chainflow/systemmanager/internal/infrastructure/redis"
	"github.com/go-playground/validator/v10"
)

// FeatureFlagService handles business logic for feature flags
type FeatureFlagService struct {
	repo      repositories.FeatureFlagRepository
	cache     *redis.FeatureFlagCache
	validator *validator.Validate
}

// NewFeatureFlagService creates a new feature flag service
func NewFeatureFlagService(repo repositories.FeatureFlagRepository, cache *redis.FeatureFlagCache) *FeatureFlagService {
	return &FeatureFlagService{
		repo:      repo,
		cache:     cache,
		validator: validator.New(),
	}
}

// CreateFlag creates a new feature flag
func (s *FeatureFlagService) CreateFlag(ctx context.Context, input *models.CreateFeatureFlagInput) (*models.FeatureFlag, error) {
	// Validate input
	if err := s.validator.Struct(input); err != nil {
		return nil, err
	}

	// Validate default value is valid JSON
	if !json.Valid(input.DefaultValue) {
		return nil, &ValidationError{
			Field:   "default_value",
			Message: "must be valid JSON",
		}
	}

	// Create flag
	flag, err := s.repo.CreateFlag(ctx, input)
	if err != nil {
		return nil, err
	}

	// Cache the flag
	if s.cache != nil {
		_ = s.cache.SetFlag(ctx, flag) // Best effort
	}

	return flag, nil
}

// GetFlag retrieves a feature flag by ID
func (s *FeatureFlagService) GetFlag(ctx context.Context, id string) (*models.FeatureFlag, error) {
	return s.repo.GetFlagByID(ctx, id)
}

// GetFlagByKey retrieves a feature flag by key (with caching)
func (s *FeatureFlagService) GetFlagByKey(ctx context.Context, key string) (*models.FeatureFlag, error) {
	// Try cache first
	if s.cache != nil {
		cached, err := s.cache.GetFlag(ctx, key)
		if err == nil && cached != nil {
			return cached, nil
		}
	}

	// Cache miss or error, fetch from DB
	flag, err := s.repo.GetFlagByKey(ctx, key)
	if err != nil {
		return nil, err
	}

	// Update cache
	if s.cache != nil && flag != nil {
		_ = s.cache.SetFlag(ctx, flag) // Best effort
	}

	return flag, nil
}

// ListFlags retrieves all feature flags with optional filtering
func (s *FeatureFlagService) ListFlags(ctx context.Context, status *models.FlagStatus, limit, offset int) ([]*models.FeatureFlag, int, error) {
	// Validate pagination
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	if offset < 0 {
		offset = 0
	}

	return s.repo.ListFlags(ctx, status, limit, offset)
}

// UpdateFlag updates an existing feature flag
func (s *FeatureFlagService) UpdateFlag(ctx context.Context, id string, input *models.UpdateFeatureFlagInput) (*models.FeatureFlag, error) {
	// Validate input
	if err := s.validator.Struct(input); err != nil {
		return nil, err
	}

	// Validate default value if provided
	if input.DefaultValue != nil && !json.Valid(input.DefaultValue) {
		return nil, &ValidationError{
			Field:   "default_value",
			Message: "must be valid JSON",
		}
	}

	// Update flag
	flag, err := s.repo.UpdateFlag(ctx, id, input)
	if err != nil {
		return nil, err
	}

	// Invalidate cache
	if s.cache != nil && flag != nil {
		_ = s.cache.DeleteFlag(ctx, flag.FlagKey) // Best effort
	}

	return flag, nil
}

// DeleteFlag deletes a feature flag
func (s *FeatureFlagService) DeleteFlag(ctx context.Context, id string) error {
	// Get flag to get the key for cache invalidation
	flag, err := s.repo.GetFlagByID(ctx, id)
	if err != nil {
		return err
	}

	// Delete from DB
	if err := s.repo.DeleteFlag(ctx, id); err != nil {
		return err
	}

	// Invalidate cache
	if s.cache != nil && flag != nil {
		_ = s.cache.DeleteFlag(ctx, flag.FlagKey) // Best effort
	}

	return nil
}

// CreateOverride creates a new feature flag override
func (s *FeatureFlagService) CreateOverride(ctx context.Context, input *models.CreateFeatureFlagOverrideInput) (*models.FeatureFlagOverride, error) {
	// Validate input
	if err := s.validator.Struct(input); err != nil {
		return nil, err
	}

	// Validate override value is valid JSON
	if !json.Valid(input.OverrideValue) {
		return nil, &ValidationError{
			Field:   "override_value",
			Message: "must be valid JSON",
		}
	}

	// Verify flag exists
	flag, err := s.repo.GetFlagByID(ctx, input.FeatureFlagID)
	if err != nil {
		return nil, err
	}

	// Create override
	override, err := s.repo.CreateOverride(ctx, input)
	if err != nil {
		return nil, err
	}

	// Cache the override
	if s.cache != nil && flag != nil {
		_ = s.cache.SetOverride(ctx, flag.FlagKey, override) // Best effort
	}

	return override, nil
}

// ListOverrides retrieves all overrides for a feature flag
func (s *FeatureFlagService) ListOverrides(ctx context.Context, flagID string) ([]*models.FeatureFlagOverride, error) {
	return s.repo.ListOverrides(ctx, flagID)
}

// DeleteOverride deletes a feature flag override
func (s *FeatureFlagService) DeleteOverride(ctx context.Context, id string) error {
	// Note: We'd need to get the override first to invalidate cache properly
	// For simplicity, we'll just delete from DB
	return s.repo.DeleteOverride(ctx, id)
}

// EvaluateFlag evaluates a feature flag for a given context
func (s *FeatureFlagService) EvaluateFlag(ctx context.Context, input *models.EvaluateFlagInput) (*models.FlagEvaluationResult, error) {
	// Validate input
	if err := s.validator.Struct(input); err != nil {
		return nil, err
	}

	// Get the flag (with caching)
	flag, err := s.GetFlagByKey(ctx, input.FlagKey)
	if err != nil {
		return nil, err
	}

	result := &models.FlagEvaluationResult{
		FlagKey:    input.FlagKey,
		IsOverride: false,
	}

	// Check if flag is active
	if flag.Status != models.FlagStatusActive {
		result.Value = json.RawMessage("false")
		result.Reason = fmt.Sprintf("flag status is %s", flag.Status)
		return result, nil
	}

	// Check for override if target info provided
	if input.TargetType != nil && input.TargetID != nil {
		override, err := s.repo.GetOverride(ctx, flag.ID, *input.TargetType, *input.TargetID)
		if err == nil && override != nil {
			// Check if override is still effective
			if override.EffectiveTo == nil || override.EffectiveTo.After(time.Now()) {
				result.Value = override.OverrideValue
				result.IsOverride = true
				result.Reason = "target-specific override"
				return result, nil
			}
		}
	}

	// Apply flag type-specific logic
	switch flag.FlagType {
	case models.FlagTypeBoolean:
		result.Value = flag.DefaultValue
		result.Reason = "default boolean value"

	case models.FlagTypePercentage:
		// Use user ID for consistent hashing if provided
		userID := ""
		if input.UserID != nil {
			userID = *input.UserID
		} else if input.TargetID != nil {
			userID = *input.TargetID
		}

		if userID != "" && flag.RolloutPercentage != nil {
			hash := hashString(userID + flag.FlagKey)
			percentage := hash % 100

			if percentage < *flag.RolloutPercentage {
				result.Value = json.RawMessage("true")
				result.Reason = fmt.Sprintf("within rollout percentage (%d%%)", *flag.RolloutPercentage)
			} else {
				result.Value = json.RawMessage("false")
				result.Reason = fmt.Sprintf("outside rollout percentage (%d%%)", *flag.RolloutPercentage)
			}
		} else {
			result.Value = flag.DefaultValue
			result.Reason = "no user ID for percentage rollout, using default"
		}

	default:
		result.Value = flag.DefaultValue
		result.Reason = "default value"
	}

	return result, nil
}

// hashString creates a consistent hash for percentage rollouts
func hashString(s string) int {
	h := sha256.Sum256([]byte(s))
	// Use first 4 bytes as int
	return int(h[0])<<24 | int(h[1])<<16 | int(h[2])<<8 | int(h[3])
}
