package postgres

import (
	"context"
	"fmt"

	"github.com/chainflow/systemmanager/internal/domain/models"
	"github.com/chainflow/systemmanager/internal/domain/repositories"
	"github.com/chainflow/systemmanager/pkg/errors"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// serviceRepository implements repositories.ServiceRepository
type serviceRepository struct {
	pool *pgxpool.Pool
}

// NewServiceRepository creates a new service repository
func NewServiceRepository(pool *pgxpool.Pool) repositories.ServiceRepository {
	return &serviceRepository{
		pool: pool,
	}
}

// RegisterService registers a new service
func (r *serviceRepository) RegisterService(ctx context.Context, input *models.RegisterServiceInput) (*models.Service, error) {
	query := `
		INSERT INTO services (
			service_name, display_name, description, version, environment,
			base_url, health_check_url, is_critical
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8
		)
		RETURNING id, service_name, display_name, description, version, environment,
		          base_url, health_check_url, is_critical, created_at, updated_at
	`

	var service models.Service
	err := r.pool.QueryRow(ctx, query,
		input.ServiceName,
		input.DisplayName,
		input.Description,
		input.Version,
		input.Environment,
		input.BaseURL,
		input.HealthCheckURL,
		input.IsCritical,
	).Scan(
		&service.ID,
		&service.ServiceName,
		&service.DisplayName,
		&service.Description,
		&service.Version,
		&service.Environment,
		&service.BaseURL,
		&service.HealthCheckURL,
		&service.IsCritical,
		&service.CreatedAt,
		&service.UpdatedAt,
	)

	if err != nil {
		if isUniqueViolation(err) {
			return nil, errors.NewConflictError(
				fmt.Sprintf("service '%s' already registered", input.ServiceName),
				map[string]interface{}{"service_name": input.ServiceName},
			)
		}
		return nil, fmt.Errorf("failed to register service: %w", err)
	}

	return &service, nil
}

// GetServiceByID retrieves a service by ID
func (r *serviceRepository) GetServiceByID(ctx context.Context, id string) (*models.Service, error) {
	query := `
		SELECT id, service_name, display_name, description, version, environment,
		       base_url, health_check_url, is_critical, created_at, updated_at
		FROM services
		WHERE id = $1
	`

	var service models.Service
	err := r.pool.QueryRow(ctx, query, id).Scan(
		&service.ID,
		&service.ServiceName,
		&service.DisplayName,
		&service.Description,
		&service.Version,
		&service.Environment,
		&service.BaseURL,
		&service.HealthCheckURL,
		&service.IsCritical,
		&service.CreatedAt,
		&service.UpdatedAt,
	)

	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, errors.NewNotFoundError("service", id)
		}
		return nil, fmt.Errorf("failed to get service: %w", err)
	}

	return &service, nil
}

// GetServiceByName retrieves a service by name and environment
func (r *serviceRepository) GetServiceByName(ctx context.Context, name, environment string) (*models.Service, error) {
	query := `
		SELECT id, service_name, display_name, description, version, environment,
		       base_url, health_check_url, is_critical, created_at, updated_at
		FROM services
		WHERE service_name = $1 AND environment = $2
	`

	var service models.Service
	err := r.pool.QueryRow(ctx, query, name, environment).Scan(
		&service.ID,
		&service.ServiceName,
		&service.DisplayName,
		&service.Description,
		&service.Version,
		&service.Environment,
		&service.BaseURL,
		&service.HealthCheckURL,
		&service.IsCritical,
		&service.CreatedAt,
		&service.UpdatedAt,
	)

	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, errors.NewNotFoundError("service", fmt.Sprintf("%s:%s", name, environment))
		}
		return nil, fmt.Errorf("failed to get service by name: %w", err)
	}

	return &service, nil
}

// ListServices retrieves services based on query parameters
func (r *serviceRepository) ListServices(ctx context.Context, query *models.ListServicesQuery) ([]*models.ServiceWithLatestHealth, int, error) {
	// Build WHERE clause
	whereClauses := []string{}
	args := []interface{}{}
	argPos := 1

	if query.Environment != nil {
		whereClauses = append(whereClauses, fmt.Sprintf("s.environment = $%d", argPos))
		args = append(args, *query.Environment)
		argPos++
	}

	if query.IsCritical != nil {
		whereClauses = append(whereClauses, fmt.Sprintf("s.is_critical = $%d", argPos))
		args = append(args, *query.IsCritical)
		argPos++
	}

	// Join condition for health status filter
	statusJoin := ""
	if query.Status != nil {
		statusJoin = fmt.Sprintf(`
			INNER JOIN LATERAL (
				SELECT status
				FROM service_health_checks
				WHERE service_id = s.id
				ORDER BY checked_at DESC
				LIMIT 1
			) latest_status ON latest_status.status = $%d
		`, argPos)
		args = append(args, *query.Status)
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
	countQuery := fmt.Sprintf(`
		SELECT COUNT(*)
		FROM services s
		%s
		%s
	`, statusJoin, whereClause)

	var total int
	err := r.pool.QueryRow(ctx, countQuery, args...).Scan(&total)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to count services: %w", err)
	}

	// Get page with latest health check
	listQuery := fmt.Sprintf(`
		SELECT 
			s.id, s.service_name, s.display_name, s.description, s.version, s.environment,
			s.base_url, s.health_check_url, s.is_critical, s.created_at, s.updated_at,
			h.id, h.service_id, h.status, h.response_time, h.status_code, h.error_message, h.checked_at, h.additional_info
		FROM services s
		%s
		LEFT JOIN LATERAL (
			SELECT id, service_id, status, response_time, status_code, error_message, checked_at, additional_info
			FROM service_health_checks
			WHERE service_id = s.id
			ORDER BY checked_at DESC
			LIMIT 1
		) h ON true
		%s
		ORDER BY s.created_at DESC
		LIMIT $%d OFFSET $%d
	`, statusJoin, whereClause, argPos, argPos+1)

	args = append(args, query.Limit, query.Offset)

	rows, err := r.pool.Query(ctx, listQuery, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to list services: %w", err)
	}
	defer rows.Close()

	services := []*models.ServiceWithLatestHealth{}
	for rows.Next() {
		var result models.ServiceWithLatestHealth
		var healthCheck models.ServiceHealthCheck
		var healthID *string
		
		err := rows.Scan(
			// Service fields
			&result.Service.ID,
			&result.Service.ServiceName,
			&result.Service.DisplayName,
			&result.Service.Description,
			&result.Service.Version,
			&result.Service.Environment,
			&result.Service.BaseURL,
			&result.Service.HealthCheckURL,
			&result.Service.IsCritical,
			&result.Service.CreatedAt,
			&result.Service.UpdatedAt,
			// Health check fields (nullable)
			&healthID,
			&healthCheck.ServiceID,
			&healthCheck.Status,
			&healthCheck.ResponseTime,
			&healthCheck.StatusCode,
			&healthCheck.ErrorMessage,
			&healthCheck.CheckedAt,
			&healthCheck.AdditionalInfo,
		)
		if err != nil {
			return nil, 0, fmt.Errorf("failed to scan service: %w", err)
		}

		// Only include health check if it exists
		if healthID != nil {
			healthCheck.ID = *healthID
			result.HealthCheck = &healthCheck
		}

		services = append(services, &result)
	}

	if err = rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("rows error: %w", err)
	}

	return services, total, nil
}

// UpdateService updates an existing service
func (r *serviceRepository) UpdateService(ctx context.Context, id string, input *models.UpdateServiceInput) (*models.Service, error) {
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

	if input.Version != nil {
		setClauses = append(setClauses, fmt.Sprintf("version = $%d", argPos))
		args = append(args, *input.Version)
		argPos++
	}

	if input.BaseURL != nil {
		setClauses = append(setClauses, fmt.Sprintf("base_url = $%d", argPos))
		args = append(args, *input.BaseURL)
		argPos++
	}

	if input.HealthCheckURL != nil {
		setClauses = append(setClauses, fmt.Sprintf("health_check_url = $%d", argPos))
		args = append(args, *input.HealthCheckURL)
		argPos++
	}

	if input.IsCritical != nil {
		setClauses = append(setClauses, fmt.Sprintf("is_critical = $%d", argPos))
		args = append(args, *input.IsCritical)
		argPos++
	}

	if len(setClauses) == 0 {
		return r.GetServiceByID(ctx, id)
	}

	setClauses = append(setClauses, "updated_at = NOW()")

	setClause := setClauses[0]
	for i := 1; i < len(setClauses); i++ {
		setClause += ", " + setClauses[i]
	}

	args = append(args, id)
	query := fmt.Sprintf(`
		UPDATE services
		SET %s
		WHERE id = $%d
		RETURNING id, service_name, display_name, description, version, environment,
		          base_url, health_check_url, is_critical, created_at, updated_at
	`, setClause, argPos)

	var service models.Service
	err := r.pool.QueryRow(ctx, query, args...).Scan(
		&service.ID,
		&service.ServiceName,
		&service.DisplayName,
		&service.Description,
		&service.Version,
		&service.Environment,
		&service.BaseURL,
		&service.HealthCheckURL,
		&service.IsCritical,
		&service.CreatedAt,
		&service.UpdatedAt,
	)

	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, errors.NewNotFoundError("service", id)
		}
		return nil, fmt.Errorf("failed to update service: %w", err)
	}

	return &service, nil
}

// DeleteService deletes a service by ID
func (r *serviceRepository) DeleteService(ctx context.Context, id string) error {
	query := `DELETE FROM services WHERE id = $1`

	result, err := r.pool.Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to delete service: %w", err)
	}

	if result.RowsAffected() == 0 {
		return errors.NewNotFoundError("service", id)
	}

	return nil
}

// RecordHealthCheck records a health check result
func (r *serviceRepository) RecordHealthCheck(ctx context.Context, input *models.RecordHealthCheckInput) (*models.ServiceHealthCheck, error) {
	query := `
		INSERT INTO service_health_checks (
			service_id, status, response_time, status_code, error_message, additional_info
		) VALUES (
			$1, $2, $3, $4, $5, $6
		)
		RETURNING id, service_id, status, response_time, status_code, error_message, checked_at, additional_info
	`

	var healthCheck models.ServiceHealthCheck
	err := r.pool.QueryRow(ctx, query,
		input.ServiceID,
		input.Status,
		input.ResponseTime,
		input.StatusCode,
		input.ErrorMessage,
		input.AdditionalInfo,
	).Scan(
		&healthCheck.ID,
		&healthCheck.ServiceID,
		&healthCheck.Status,
		&healthCheck.ResponseTime,
		&healthCheck.StatusCode,
		&healthCheck.ErrorMessage,
		&healthCheck.CheckedAt,
		&healthCheck.AdditionalInfo,
	)

	if err != nil {
		return nil, fmt.Errorf("failed to record health check: %w", err)
	}

	return &healthCheck, nil
}

// GetLatestHealthCheck retrieves the latest health check for a service
func (r *serviceRepository) GetLatestHealthCheck(ctx context.Context, serviceID string) (*models.ServiceHealthCheck, error) {
	query := `
		SELECT id, service_id, status, response_time, status_code, error_message, checked_at, additional_info
		FROM service_health_checks
		WHERE service_id = $1
		ORDER BY checked_at DESC
		LIMIT 1
	`

	var healthCheck models.ServiceHealthCheck
	err := r.pool.QueryRow(ctx, query, serviceID).Scan(
		&healthCheck.ID,
		&healthCheck.ServiceID,
		&healthCheck.Status,
		&healthCheck.ResponseTime,
		&healthCheck.StatusCode,
		&healthCheck.ErrorMessage,
		&healthCheck.CheckedAt,
		&healthCheck.AdditionalInfo,
	)

	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil // No health check yet is not an error
		}
		return nil, fmt.Errorf("failed to get latest health check: %w", err)
	}

	return &healthCheck, nil
}

// GetHealthCheckHistory retrieves health check history for a service
func (r *serviceRepository) GetHealthCheckHistory(ctx context.Context, serviceID string, limit int) ([]*models.ServiceHealthCheck, error) {
	query := `
		SELECT id, service_id, status, response_time, status_code, error_message, checked_at, additional_info
		FROM service_health_checks
		WHERE service_id = $1
		ORDER BY checked_at DESC
		LIMIT $2
	`

	rows, err := r.pool.Query(ctx, query, serviceID, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to get health check history: %w", err)
	}
	defer rows.Close()

	healthChecks := []*models.ServiceHealthCheck{}
	for rows.Next() {
		var healthCheck models.ServiceHealthCheck
		err := rows.Scan(
			&healthCheck.ID,
			&healthCheck.ServiceID,
			&healthCheck.Status,
			&healthCheck.ResponseTime,
			&healthCheck.StatusCode,
			&healthCheck.ErrorMessage,
			&healthCheck.CheckedAt,
			&healthCheck.AdditionalInfo,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan health check: %w", err)
		}
		healthChecks = append(healthChecks, &healthCheck)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("rows error: %w", err)
	}

	return healthChecks, nil
}
