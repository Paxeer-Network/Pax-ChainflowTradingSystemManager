package postgres

import (
	"context"
	"fmt"

	"github.com/chainflow/systemmanager/internal/domain/models"
	"github.com/chainflow/systemmanager/internal/domain/repositories"
	"github.com/chainflow/systemmanager/pkg/errors"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// configRepository implements repositories.ConfigRepository
type configRepository struct {
	pool *pgxpool.Pool
}

// NewConfigRepository creates a new config repository
func NewConfigRepository(pool *pgxpool.Pool) repositories.ConfigRepository {
	return &configRepository{
		pool: pool,
	}
}

// Create creates a new system configuration
func (r *configRepository) Create(ctx context.Context, input *models.CreateSystemConfigInput) (*models.SystemConfig, error) {
	query := `
		INSERT INTO system_configs (
			config_key, config_value, config_type, scope, scope_identifier,
			description, is_encrypted, is_sensitive, updated_by
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9
		)
		RETURNING id, config_key, config_value, config_type, scope, scope_identifier,
		          description, is_encrypted, is_sensitive, created_at, updated_at, updated_by
	`

	var config models.SystemConfig
	err := r.pool.QueryRow(ctx, query,
		input.ConfigKey,
		input.ConfigValue,
		input.ConfigType,
		input.Scope,
		input.ScopeIdentifier,
		input.Description,
		input.IsEncrypted,
		input.IsSensitive,
		input.UpdatedBy,
	).Scan(
		&config.ID,
		&config.ConfigKey,
		&config.ConfigValue,
		&config.ConfigType,
		&config.Scope,
		&config.ScopeIdentifier,
		&config.Description,
		&config.IsEncrypted,
		&config.IsSensitive,
		&config.CreatedAt,
		&config.UpdatedAt,
		&config.UpdatedBy,
	)

	if err != nil {
		if isUniqueViolation(err) {
			return nil, errors.NewConflictError(
				fmt.Sprintf("configuration with key '%s' already exists for scope '%s'", input.ConfigKey, input.Scope),
				map[string]interface{}{
					"config_key":       input.ConfigKey,
					"scope":            input.Scope,
					"scope_identifier": input.ScopeIdentifier,
				},
			)
		}
		return nil, fmt.Errorf("failed to create config: %w", err)
	}

	return &config, nil
}

// GetByID retrieves a configuration by ID
func (r *configRepository) GetByID(ctx context.Context, id string) (*models.SystemConfig, error) {
	query := `
		SELECT id, config_key, config_value, config_type, scope, scope_identifier,
		       description, is_encrypted, is_sensitive, created_at, updated_at, updated_by
		FROM system_configs
		WHERE id = $1
	`

	var config models.SystemConfig
	err := r.pool.QueryRow(ctx, query, id).Scan(
		&config.ID,
		&config.ConfigKey,
		&config.ConfigValue,
		&config.ConfigType,
		&config.Scope,
		&config.ScopeIdentifier,
		&config.Description,
		&config.IsEncrypted,
		&config.IsSensitive,
		&config.CreatedAt,
		&config.UpdatedAt,
		&config.UpdatedBy,
	)

	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, errors.NewNotFoundError("system_config", id)
		}
		return nil, fmt.Errorf("failed to get config: %w", err)
	}

	return &config, nil
}

// GetByKey retrieves a configuration by key, scope, and scope identifier
func (r *configRepository) GetByKey(ctx context.Context, key string, scope models.ConfigScope, scopeIdentifier *string) (*models.SystemConfig, error) {
	query := `
		SELECT id, config_key, config_value, config_type, scope, scope_identifier,
		       description, is_encrypted, is_sensitive, created_at, updated_at, updated_by
		FROM system_configs
		WHERE config_key = $1 AND scope = $2 
		AND (scope_identifier = $3 OR (scope_identifier IS NULL AND $3 IS NULL))
	`

	var config models.SystemConfig
	err := r.pool.QueryRow(ctx, query, key, scope, scopeIdentifier).Scan(
		&config.ID,
		&config.ConfigKey,
		&config.ConfigValue,
		&config.ConfigType,
		&config.Scope,
		&config.ScopeIdentifier,
		&config.Description,
		&config.IsEncrypted,
		&config.IsSensitive,
		&config.CreatedAt,
		&config.UpdatedAt,
		&config.UpdatedBy,
	)

	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, errors.NewNotFoundError("system_config", fmt.Sprintf("%s:%s:%v", key, scope, scopeIdentifier))
		}
		return nil, fmt.Errorf("failed to get config by key: %w", err)
	}

	return &config, nil
}

// List retrieves configurations based on query parameters
func (r *configRepository) List(ctx context.Context, query *models.ListSystemConfigsQuery) ([]*models.SystemConfig, int, error) {
	// Build WHERE clause dynamically
	whereClauses := []string{}
	args := []interface{}{}
	argPos := 1

	if query.Scope != nil {
		whereClauses = append(whereClauses, fmt.Sprintf("scope = $%d", argPos))
		args = append(args, *query.Scope)
		argPos++
	}

	if query.ScopeIdentifier != nil {
		whereClauses = append(whereClauses, fmt.Sprintf("scope_identifier = $%d", argPos))
		args = append(args, *query.ScopeIdentifier)
		argPos++
	}

	if query.ConfigKey != nil {
		whereClauses = append(whereClauses, fmt.Sprintf("config_key ILIKE $%d", argPos))
		args = append(args, "%"+*query.ConfigKey+"%")
		argPos++
	}

	whereClause := ""
	if len(whereClauses) > 0 {
		whereClause = "WHERE " + whereClauses[0]
		for i := 1; i < len(whereClauses); i++ {
			whereClause += " AND " + whereClauses[i]
		}
	}

	// Count total
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM system_configs %s", whereClause)
	var total int
	err := r.pool.QueryRow(ctx, countQuery, args...).Scan(&total)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to count configs: %w", err)
	}

	// Get page
	listQuery := fmt.Sprintf(`
		SELECT id, config_key, config_value, config_type, scope, scope_identifier,
		       description, is_encrypted, is_sensitive, created_at, updated_at, updated_by
		FROM system_configs
		%s
		ORDER BY created_at DESC
		LIMIT $%d OFFSET $%d
	`, whereClause, argPos, argPos+1)

	args = append(args, query.Limit, query.Offset)

	rows, err := r.pool.Query(ctx, listQuery, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to list configs: %w", err)
	}
	defer rows.Close()

	configs := []*models.SystemConfig{}
	for rows.Next() {
		var config models.SystemConfig
		err := rows.Scan(
			&config.ID,
			&config.ConfigKey,
			&config.ConfigValue,
			&config.ConfigType,
			&config.Scope,
			&config.ScopeIdentifier,
			&config.Description,
			&config.IsEncrypted,
			&config.IsSensitive,
			&config.CreatedAt,
			&config.UpdatedAt,
			&config.UpdatedBy,
		)
		if err != nil {
			return nil, 0, fmt.Errorf("failed to scan config: %w", err)
		}
		configs = append(configs, &config)
	}

	if err = rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("rows error: %w", err)
	}

	return configs, total, nil
}

// Update updates an existing configuration
func (r *configRepository) Update(ctx context.Context, id string, input *models.UpdateSystemConfigInput) (*models.SystemConfig, error) {
	// Build dynamic UPDATE query
	setClauses := []string{}
	args := []interface{}{}
	argPos := 1

	if input.ConfigValue != nil {
		setClauses = append(setClauses, fmt.Sprintf("config_value = $%d", argPos))
		args = append(args, *input.ConfigValue)
		argPos++
	}

	if input.Description != nil {
		setClauses = append(setClauses, fmt.Sprintf("description = $%d", argPos))
		args = append(args, *input.Description)
		argPos++
	}

	if input.IsSensitive != nil {
		setClauses = append(setClauses, fmt.Sprintf("is_sensitive = $%d", argPos))
		args = append(args, *input.IsSensitive)
		argPos++
	}

	if input.UpdatedBy != nil {
		setClauses = append(setClauses, fmt.Sprintf("updated_by = $%d", argPos))
		args = append(args, *input.UpdatedBy)
		argPos++
	}

	if len(setClauses) == 0 {
		// No fields to update, fetch and return current
		return r.GetByID(ctx, id)
	}

	// Always update updated_at
	setClauses = append(setClauses, "updated_at = NOW()")

	setClause := setClauses[0]
	for i := 1; i < len(setClauses); i++ {
		setClause += ", " + setClauses[i]
	}

	args = append(args, id)
	query := fmt.Sprintf(`
		UPDATE system_configs
		SET %s
		WHERE id = $%d
		RETURNING id, config_key, config_value, config_type, scope, scope_identifier,
		          description, is_encrypted, is_sensitive, created_at, updated_at, updated_by
	`, setClause, argPos)

	var config models.SystemConfig
	err := r.pool.QueryRow(ctx, query, args...).Scan(
		&config.ID,
		&config.ConfigKey,
		&config.ConfigValue,
		&config.ConfigType,
		&config.Scope,
		&config.ScopeIdentifier,
		&config.Description,
		&config.IsEncrypted,
		&config.IsSensitive,
		&config.CreatedAt,
		&config.UpdatedAt,
		&config.UpdatedBy,
	)

	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, errors.NewNotFoundError("system_config", id)
		}
		return nil, fmt.Errorf("failed to update config: %w", err)
	}

	return &config, nil
}

// Delete deletes a configuration by ID
func (r *configRepository) Delete(ctx context.Context, id string) error {
	query := `DELETE FROM system_configs WHERE id = $1`

	result, err := r.pool.Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to delete config: %w", err)
	}

	if result.RowsAffected() == 0 {
		return errors.NewNotFoundError("system_config", id)
	}

	return nil
}

// isUniqueViolation checks if error is a unique constraint violation
func isUniqueViolation(err error) bool {
	// pgx error code for unique_violation is "23505"
	// Check if error contains this code
	if err == nil {
		return false
	}
	if pgxError, ok := err.(*pgconn.PgError); ok && pgxError.Code == "23505" {
		return true
	}
	return false
}
