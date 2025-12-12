package repositories

import (
	"context"

	"github.com/chainflow/systemmanager/internal/domain/models"
)

// ConfigRepository defines the interface for system configuration storage
type ConfigRepository interface {
	// Create creates a new system configuration
	Create(ctx context.Context, input *models.CreateSystemConfigInput) (*models.SystemConfig, error)

	// GetByID retrieves a configuration by ID
	GetByID(ctx context.Context, id string) (*models.SystemConfig, error)

	// GetByKey retrieves a configuration by key, scope, and scope identifier
	GetByKey(ctx context.Context, key string, scope models.ConfigScope, scopeIdentifier *string) (*models.SystemConfig, error)

	// List retrieves configurations based on query parameters
	List(ctx context.Context, query *models.ListSystemConfigsQuery) ([]*models.SystemConfig, int, error)

	// Update updates an existing configuration
	Update(ctx context.Context, id string, input *models.UpdateSystemConfigInput) (*models.SystemConfig, error)

	// Delete deletes a configuration by ID
	Delete(ctx context.Context, id string) error
}
