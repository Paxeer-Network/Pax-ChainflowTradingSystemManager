package postgres

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/chainflow/systemmanager/internal/domain/models"
	"github.com/chainflow/systemmanager/internal/domain/repositories"
	"github.com/chainflow/systemmanager/pkg/errors"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// featureFlagRepository implements repositories.FeatureFlagRepository
type featureFlagRepository struct {
	pool *pgxpool.Pool
}

// NewFeatureFlagRepository creates a new feature flag repository
func NewFeatureFlagRepository(pool *pgxpool.Pool) repositories.FeatureFlagRepository {
	return &featureFlagRepository{
		pool: pool,
	}
}

// CreateFlag creates a new feature flag
func (r *featureFlagRepository) CreateFlag(ctx context.Context, input *models.CreateFeatureFlagInput) (*models.FeatureFlag, error) {
	query := `
		INSERT INTO feature_flags (
			flag_key, display_name, description, flag_type, status,
			default_value, rollout_percentage, created_by, updated_by
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9
		)
		RETURNING id, flag_key, display_name, description, flag_type, status,
		          default_value, rollout_percentage, created_at, updated_at, created_by, updated_by
	`

	var flag models.FeatureFlag
	err := r.pool.QueryRow(ctx, query,
		input.FlagKey,
		input.DisplayName,
		input.Description,
		input.FlagType,
		input.Status,
		input.DefaultValue,
		input.RolloutPercentage,
		input.CreatedBy,
		input.CreatedBy, // Also set updated_by initially
	).Scan(
		&flag.ID,
		&flag.FlagKey,
		&flag.DisplayName,
		&flag.Description,
		&flag.FlagType,
		&flag.Status,
		&flag.DefaultValue,
		&flag.RolloutPercentage,
		&flag.CreatedAt,
		&flag.UpdatedAt,
		&flag.CreatedBy,
		&flag.UpdatedBy,
	)

	if err != nil {
		if isUniqueViolation(err) {
			return nil, errors.NewConflictError(
				fmt.Sprintf("feature flag with key '%s' already exists", input.FlagKey),
				map[string]interface{}{"flag_key": input.FlagKey},
			)
		}
		return nil, fmt.Errorf("failed to create feature flag: %w", err)
	}

	return &flag, nil
}

// GetFlagByID retrieves a feature flag by ID
func (r *featureFlagRepository) GetFlagByID(ctx context.Context, id string) (*models.FeatureFlag, error) {
	query := `
		SELECT id, flag_key, display_name, description, flag_type, status,
		       default_value, rollout_percentage, created_at, updated_at, created_by, updated_by
		FROM feature_flags
		WHERE id = $1
	`

	var flag models.FeatureFlag
	err := r.pool.QueryRow(ctx, query, id).Scan(
		&flag.ID,
		&flag.FlagKey,
		&flag.DisplayName,
		&flag.Description,
		&flag.FlagType,
		&flag.Status,
		&flag.DefaultValue,
		&flag.RolloutPercentage,
		&flag.CreatedAt,
		&flag.UpdatedAt,
		&flag.CreatedBy,
		&flag.UpdatedBy,
	)

	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, errors.NewNotFoundError("feature_flag", id)
		}
		return nil, fmt.Errorf("failed to get feature flag: %w", err)
	}

	return &flag, nil
}

// GetFlagByKey retrieves a feature flag by key
func (r *featureFlagRepository) GetFlagByKey(ctx context.Context, key string) (*models.FeatureFlag, error) {
	query := `
		SELECT id, flag_key, display_name, description, flag_type, status,
		       default_value, rollout_percentage, created_at, updated_at, created_by, updated_by
		FROM feature_flags
		WHERE flag_key = $1
	`

	var flag models.FeatureFlag
	err := r.pool.QueryRow(ctx, query, key).Scan(
		&flag.ID,
		&flag.FlagKey,
		&flag.DisplayName,
		&flag.Description,
		&flag.FlagType,
		&flag.Status,
		&flag.DefaultValue,
		&flag.RolloutPercentage,
		&flag.CreatedAt,
		&flag.UpdatedAt,
		&flag.CreatedBy,
		&flag.UpdatedBy,
	)

	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, errors.NewNotFoundError("feature_flag", key)
		}
		return nil, fmt.Errorf("failed to get feature flag by key: %w", err)
	}

	return &flag, nil
}

// ListFlags retrieves all feature flags with optional status filter
func (r *featureFlagRepository) ListFlags(ctx context.Context, status *models.FlagStatus, limit, offset int) ([]*models.FeatureFlag, int, error) {
	// Build WHERE clause
	whereClause := ""
	args := []interface{}{}
	argPos := 1

	if status != nil {
		whereClause = fmt.Sprintf("WHERE status = $%d", argPos)
		args = append(args, *status)
		argPos++
	}

	// Count total
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM feature_flags %s", whereClause)
	var total int
	err := r.pool.QueryRow(ctx, countQuery, args...).Scan(&total)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to count feature flags: %w", err)
	}

	// Get page
	listQuery := fmt.Sprintf(`
		SELECT id, flag_key, display_name, description, flag_type, status,
		       default_value, rollout_percentage, created_at, updated_at, created_by, updated_by
		FROM feature_flags
		%s
		ORDER BY created_at DESC
		LIMIT $%d OFFSET $%d
	`, whereClause, argPos, argPos+1)

	args = append(args, limit, offset)

	rows, err := r.pool.Query(ctx, listQuery, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to list feature flags: %w", err)
	}
	defer rows.Close()

	flags := []*models.FeatureFlag{}
	for rows.Next() {
		var flag models.FeatureFlag
		err := rows.Scan(
			&flag.ID,
			&flag.FlagKey,
			&flag.DisplayName,
			&flag.Description,
			&flag.FlagType,
			&flag.Status,
			&flag.DefaultValue,
			&flag.RolloutPercentage,
			&flag.CreatedAt,
			&flag.UpdatedAt,
			&flag.CreatedBy,
			&flag.UpdatedBy,
		)
		if err != nil {
			return nil, 0, fmt.Errorf("failed to scan feature flag: %w", err)
		}
		flags = append(flags, &flag)
	}

	if err = rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("rows error: %w", err)
	}

	return flags, total, nil
}

// UpdateFlag updates an existing feature flag
func (r *featureFlagRepository) UpdateFlag(ctx context.Context, id string, input *models.UpdateFeatureFlagInput) (*models.FeatureFlag, error) {
	// Build dynamic UPDATE query
	setClauses := []string{}
	args := []interface{}{}
	argPos := 1

	if input.DisplayName != nil {
		setClauses = append(setClauses, fmt.Sprintf("display_name = $%d", argPos))
		args = append(args, *input.DisplayName)
		argPos++
	}

	if input.Description != nil {
		setClauses = append(setClauses, fmt.Sprintf("description = $%d", argPos))
		args = append(args, *input.Description)
		argPos++
	}

	if input.Status != nil {
		setClauses = append(setClauses, fmt.Sprintf("status = $%d", argPos))
		args = append(args, *input.Status)
		argPos++
	}

	if input.DefaultValue != nil {
		setClauses = append(setClauses, fmt.Sprintf("default_value = $%d", argPos))
		args = append(args, input.DefaultValue)
		argPos++
	}

	if input.RolloutPercentage != nil {
		setClauses = append(setClauses, fmt.Sprintf("rollout_percentage = $%d", argPos))
		args = append(args, *input.RolloutPercentage)
		argPos++
	}

	if input.UpdatedBy != nil {
		setClauses = append(setClauses, fmt.Sprintf("updated_by = $%d", argPos))
		args = append(args, *input.UpdatedBy)
		argPos++
	}

	if len(setClauses) == 0 {
		return r.GetFlagByID(ctx, id)
	}

	setClauses = append(setClauses, "updated_at = NOW()")

	setClause := setClauses[0]
	for i := 1; i < len(setClauses); i++ {
		setClause += ", " + setClauses[i]
	}

	args = append(args, id)
	query := fmt.Sprintf(`
		UPDATE feature_flags
		SET %s
		WHERE id = $%d
		RETURNING id, flag_key, display_name, description, flag_type, status,
		          default_value, rollout_percentage, created_at, updated_at, created_by, updated_by
	`, setClause, argPos)

	var flag models.FeatureFlag
	err := r.pool.QueryRow(ctx, query, args...).Scan(
		&flag.ID,
		&flag.FlagKey,
		&flag.DisplayName,
		&flag.Description,
		&flag.FlagType,
		&flag.Status,
		&flag.DefaultValue,
		&flag.RolloutPercentage,
		&flag.CreatedAt,
		&flag.UpdatedAt,
		&flag.CreatedBy,
		&flag.UpdatedBy,
	)

	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, errors.NewNotFoundError("feature_flag", id)
		}
		return nil, fmt.Errorf("failed to update feature flag: %w", err)
	}

	return &flag, nil
}

// DeleteFlag deletes a feature flag by ID
func (r *featureFlagRepository) DeleteFlag(ctx context.Context, id string) error {
	query := `DELETE FROM feature_flags WHERE id = $1`

	result, err := r.pool.Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to delete feature flag: %w", err)
	}

	if result.RowsAffected() == 0 {
		return errors.NewNotFoundError("feature_flag", id)
	}

	return nil
}

// CreateOverride creates a new feature flag override
func (r *featureFlagRepository) CreateOverride(ctx context.Context, input *models.CreateFeatureFlagOverrideInput) (*models.FeatureFlagOverride, error) {
	query := `
		INSERT INTO feature_flag_overrides (
			feature_flag_id, target_type, target_id, override_value, reason, effective_to
		) VALUES (
			$1, $2, $3, $4, $5, $6
		)
		RETURNING id, feature_flag_id, target_type, target_id, override_value, reason,
		          effective_from, effective_to, created_at
	`

	var override models.FeatureFlagOverride
	err := r.pool.QueryRow(ctx, query,
		input.FeatureFlagID,
		input.TargetType,
		input.TargetID,
		input.OverrideValue,
		input.Reason,
		input.EffectiveTo,
	).Scan(
		&override.ID,
		&override.FeatureFlagID,
		&override.TargetType,
		&override.TargetID,
		&override.OverrideValue,
		&override.Reason,
		&override.EffectiveFrom,
		&override.EffectiveTo,
		&override.CreatedAt,
	)

	if err != nil {
		if isUniqueViolation(err) {
			return nil, errors.NewConflictError(
				fmt.Sprintf("override already exists for flag %s, target %s:%s", input.FeatureFlagID, input.TargetType, input.TargetID),
				map[string]interface{}{
					"feature_flag_id": input.FeatureFlagID,
					"target_type":     input.TargetType,
					"target_id":       input.TargetID,
				},
			)
		}
		return nil, fmt.Errorf("failed to create override: %w", err)
	}

	return &override, nil
}

// GetOverride retrieves an override by flag ID, target type, and target ID
func (r *featureFlagRepository) GetOverride(ctx context.Context, flagID, targetType, targetID string) (*models.FeatureFlagOverride, error) {
	query := `
		SELECT id, feature_flag_id, target_type, target_id, override_value, reason,
		       effective_from, effective_to, created_at
		FROM feature_flag_overrides
		WHERE feature_flag_id = $1 AND target_type = $2 AND target_id = $3
		AND (effective_to IS NULL OR effective_to > NOW())
	`

	var override models.FeatureFlagOverride
	err := r.pool.QueryRow(ctx, query, flagID, targetType, targetID).Scan(
		&override.ID,
		&override.FeatureFlagID,
		&override.TargetType,
		&override.TargetID,
		&override.OverrideValue,
		&override.Reason,
		&override.EffectiveFrom,
		&override.EffectiveTo,
		&override.CreatedAt,
	)

	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil // No override found is not an error
		}
		return nil, fmt.Errorf("failed to get override: %w", err)
	}

	return &override, nil
}

// ListOverrides retrieves all overrides for a feature flag
func (r *featureFlagRepository) ListOverrides(ctx context.Context, flagID string) ([]*models.FeatureFlagOverride, error) {
	query := `
		SELECT id, feature_flag_id, target_type, target_id, override_value, reason,
		       effective_from, effective_to, created_at
		FROM feature_flag_overrides
		WHERE feature_flag_id = $1
		ORDER BY created_at DESC
	`

	rows, err := r.pool.Query(ctx, query, flagID)
	if err != nil {
		return nil, fmt.Errorf("failed to list overrides: %w", err)
	}
	defer rows.Close()

	overrides := []*models.FeatureFlagOverride{}
	for rows.Next() {
		var override models.FeatureFlagOverride
		err := rows.Scan(
			&override.ID,
			&override.FeatureFlagID,
			&override.TargetType,
			&override.TargetID,
			&override.OverrideValue,
			&override.Reason,
			&override.EffectiveFrom,
			&override.EffectiveTo,
			&override.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan override: %w", err)
		}
		overrides = append(overrides, &override)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("rows error: %w", err)
	}

	return overrides, nil
}

// DeleteOverride deletes an override
func (r *featureFlagRepository) DeleteOverride(ctx context.Context, id string) error {
	query := `DELETE FROM feature_flag_overrides WHERE id = $1`

	result, err := r.pool.Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to delete override: %w", err)
	}

	if result.RowsAffected() == 0 {
		return errors.NewNotFoundError("feature_flag_override", id)
	}

	return nil
}

// Helper to unmarshal JSON value
func unmarshalJSONValue(data json.RawMessage, v interface{}) error {
	return json.Unmarshal(data, v)
}
