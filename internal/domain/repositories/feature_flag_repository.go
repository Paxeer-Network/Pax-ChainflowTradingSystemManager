package repositories

import (
	"context"

	"github.com/chainflow/systemmanager/internal/domain/models"
)

// FeatureFlagRepository defines the interface for feature flag storage
type FeatureFlagRepository interface {
	// CreateFlag creates a new feature flag
	CreateFlag(ctx context.Context, input *models.CreateFeatureFlagInput) (*models.FeatureFlag, error)

	// GetFlagByID retrieves a feature flag by ID
	GetFlagByID(ctx context.Context, id string) (*models.FeatureFlag, error)

	// GetFlagByKey retrieves a feature flag by key
	GetFlagByKey(ctx context.Context, key string) (*models.FeatureFlag, error)

	// ListFlags retrieves all feature flags with optional status filter
	ListFlags(ctx context.Context, status *models.FlagStatus, limit, offset int) ([]*models.FeatureFlag, int, error)

	// UpdateFlag updates an existing feature flag
	UpdateFlag(ctx context.Context, id string, input *models.UpdateFeatureFlagInput) (*models.FeatureFlag, error)

	// DeleteFlag deletes a feature flag by ID
	DeleteFlag(ctx context.Context, id string) error

	// CreateOverride creates a new feature flag override
	CreateOverride(ctx context.Context, input *models.CreateFeatureFlagOverrideInput) (*models.FeatureFlagOverride, error)

	// GetOverride retrieves an override by flag ID, target type, and target ID
	GetOverride(ctx context.Context, flagID, targetType, targetID string) (*models.FeatureFlagOverride, error)

	// ListOverrides retrieves all overrides for a feature flag
	ListOverrides(ctx context.Context, flagID string) ([]*models.FeatureFlagOverride, error)

	// DeleteOverride deletes an override
	DeleteOverride(ctx context.Context, id string) error
}
