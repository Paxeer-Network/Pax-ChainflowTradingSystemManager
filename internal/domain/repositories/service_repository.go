package repositories

import (
	"context"

	"github.com/chainflow/systemmanager/internal/domain/models"
)

// ServiceRepository defines the interface for service registry storage
type ServiceRepository interface {
	// RegisterService registers a new service
	RegisterService(ctx context.Context, input *models.RegisterServiceInput) (*models.Service, error)

	// GetServiceByID retrieves a service by ID
	GetServiceByID(ctx context.Context, id string) (*models.Service, error)

	// GetServiceByName retrieves a service by name and environment
	GetServiceByName(ctx context.Context, name, environment string) (*models.Service, error)

	// ListServices retrieves services based on query parameters
	ListServices(ctx context.Context, query *models.ListServicesQuery) ([]*models.ServiceWithLatestHealth, int, error)

	// UpdateService updates an existing service
	UpdateService(ctx context.Context, id string, input *models.UpdateServiceInput) (*models.Service, error)

	// DeleteService deletes a service by ID
	DeleteService(ctx context.Context, id string) error

	// RecordHealthCheck records a health check result
	RecordHealthCheck(ctx context.Context, input *models.RecordHealthCheckInput) (*models.ServiceHealthCheck, error)

	// GetLatestHealthCheck retrieves the latest health check for a service
	GetLatestHealthCheck(ctx context.Context, serviceID string) (*models.ServiceHealthCheck, error)

	// GetHealthCheckHistory retrieves health check history for a service
	GetHealthCheckHistory(ctx context.Context, serviceID string, limit int) ([]*models.ServiceHealthCheck, error)
}
