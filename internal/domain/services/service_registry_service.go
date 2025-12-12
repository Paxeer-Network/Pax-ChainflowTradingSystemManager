package services

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/chainflow/systemmanager/internal/domain/models"
	"github.com/chainflow/systemmanager/internal/domain/repositories"
	"github.com/go-playground/validator/v10"
	"github.com/rs/zerolog/log"
)

// ServiceRegistryService handles business logic for service registry
type ServiceRegistryService struct {
	repo       repositories.ServiceRepository
	validator  *validator.Validate
	httpClient *http.Client
}

// NewServiceRegistryService creates a new service registry service
func NewServiceRegistryService(repo repositories.ServiceRepository) *ServiceRegistryService {
	return &ServiceRegistryService{
		repo:      repo,
		validator: validator.New(),
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

// RegisterService registers a new service
func (s *ServiceRegistryService) RegisterService(ctx context.Context, input *models.RegisterServiceInput) (*models.Service, error) {
	// Validate input
	if err := s.validator.Struct(input); err != nil {
		return nil, err
	}

	return s.repo.RegisterService(ctx, input)
}

// GetService retrieves a service by ID
func (s *ServiceRegistryService) GetService(ctx context.Context, id string) (*models.Service, error) {
	return s.repo.GetServiceByID(ctx, id)
}

// GetServiceByName retrieves a service by name and environment
func (s *ServiceRegistryService) GetServiceByName(ctx context.Context, name, environment string) (*models.Service, error) {
	return s.repo.GetServiceByName(ctx, name, environment)
}

// ListServices retrieves services with filtering and pagination
func (s *ServiceRegistryService) ListServices(ctx context.Context, query *models.ListServicesQuery) ([]*models.ServiceWithLatestHealth, int, error) {
	// Validate query
	if err := s.validator.Struct(query); err != nil {
		return nil, 0, err
	}

	// Set defaults
	if query.Limit == 0 {
		query.Limit = 20
	}
	if query.Limit > 100 {
		query.Limit = 100
	}

	return s.repo.ListServices(ctx, query)
}

// UpdateService updates an existing service
func (s *ServiceRegistryService) UpdateService(ctx context.Context, id string, input *models.UpdateServiceInput) (*models.Service, error) {
	// Validate input
	if err := s.validator.Struct(input); err != nil {
		return nil, err
	}

	return s.repo.UpdateService(ctx, id, input)
}

// DeleteService deletes a service
func (s *ServiceRegistryService) DeleteService(ctx context.Context, id string) error {
	return s.repo.DeleteService(ctx, id)
}

// RecordHealthCheck records a health check result
func (s *ServiceRegistryService) RecordHealthCheck(ctx context.Context, input *models.RecordHealthCheckInput) (*models.ServiceHealthCheck, error) {
	// Validate input
	if err := s.validator.Struct(input); err != nil {
		return nil, err
	}

	return s.repo.RecordHealthCheck(ctx, input)
}

// PerformHealthCheck performs a health check for a service
func (s *ServiceRegistryService) PerformHealthCheck(ctx context.Context, serviceID string) (*models.ServiceHealthCheck, error) {
	// Get service
	service, err := s.repo.GetServiceByID(ctx, serviceID)
	if err != nil {
		return nil, err
	}

	// Check if health check URL is configured
	if service.HealthCheckURL == nil || *service.HealthCheckURL == "" {
		return nil, fmt.Errorf("health check URL not configured for service %s", service.ServiceName)
	}

	// Perform HTTP health check
	startTime := time.Now()
	status, statusCode, errorMsg := s.performHTTPHealthCheck(ctx, *service.HealthCheckURL)
	responseTime := int(time.Since(startTime).Milliseconds())

	// Record the result
	input := &models.RecordHealthCheckInput{
		ServiceID:    serviceID,
		Status:       status,
		ResponseTime: &responseTime,
		StatusCode:   statusCode,
		ErrorMessage: errorMsg,
	}

	return s.repo.RecordHealthCheck(ctx, input)
}

// PerformAllHealthChecks performs health checks for all services with configured URLs
func (s *ServiceRegistryService) PerformAllHealthChecks(ctx context.Context, environment string) error {
	// Get all services in the environment
	query := &models.ListServicesQuery{
		Environment: &environment,
		Limit:       100,
		Offset:      0,
	}

	services, _, err := s.repo.ListServices(ctx, query)
	if err != nil {
		return fmt.Errorf("failed to list services: %w", err)
	}

	// Perform health checks concurrently
	for _, serviceWithHealth := range services {
		service := serviceWithHealth.Service
		
		if service.HealthCheckURL != nil && *service.HealthCheckURL != "" {
			go func(svc models.Service) {
				if _, err := s.PerformHealthCheck(ctx, svc.ID); err != nil {
					log.Error().
						Err(err).
						Str("service_id", svc.ID).
						Str("service_name", svc.ServiceName).
						Msg("health check failed")
				}
			}(service)
		}
	}

	return nil
}

// GetHealthCheckHistory retrieves health check history for a service
func (s *ServiceRegistryService) GetHealthCheckHistory(ctx context.Context, serviceID string, limit int) ([]*models.ServiceHealthCheck, error) {
	if limit <= 0 || limit > 100 {
		limit = 20
	}

	return s.repo.GetHealthCheckHistory(ctx, serviceID, limit)
}

// performHTTPHealthCheck performs an HTTP GET request to the health check URL
func (s *ServiceRegistryService) performHTTPHealthCheck(ctx context.Context, url string) (models.ServiceStatus, *int, *string) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		errMsg := err.Error()
		return models.ServiceStatusUnhealthy, nil, &errMsg
	}

	resp, err := s.httpClient.Do(req)
	if err != nil {
		errMsg := err.Error()
		return models.ServiceStatusUnhealthy, nil, &errMsg
	}
	defer resp.Body.Close()

	statusCode := resp.StatusCode

	// Read response body (limited to 1KB for error messages)
	bodyBytes, _ := io.ReadAll(io.LimitReader(resp.Body, 1024))

	// Determine status based on HTTP status code
	var status models.ServiceStatus
	var errorMsg *string

	switch {
	case statusCode >= 200 && statusCode < 300:
		status = models.ServiceStatusHealthy
	case statusCode >= 500:
		status = models.ServiceStatusUnhealthy
		msg := fmt.Sprintf("HTTP %d: %s", statusCode, string(bodyBytes))
		errorMsg = &msg
	case statusCode >= 400:
		status = models.ServiceStatusDegraded
		msg := fmt.Sprintf("HTTP %d: %s", statusCode, string(bodyBytes))
		errorMsg = &msg
	default:
		status = models.ServiceStatusUnknown
		msg := fmt.Sprintf("HTTP %d: %s", statusCode, string(bodyBytes))
		errorMsg = &msg
	}

	return status, &statusCode, errorMsg
}
