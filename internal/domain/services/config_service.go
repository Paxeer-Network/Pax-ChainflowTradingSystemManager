package services

import (
	"context"

	"github.com/chainflow/systemmanager/internal/domain/models"
	"github.com/chainflow/systemmanager/internal/domain/repositories"
	"github.com/go-playground/validator/v10"
)

// ConfigService handles business logic for system configurations
type ConfigService struct {
	repo      repositories.ConfigRepository
	validator *validator.Validate
}

// NewConfigService creates a new config service
func NewConfigService(repo repositories.ConfigRepository) *ConfigService {
	return &ConfigService{
		repo:      repo,
		validator: validator.New(),
	}
}

// CreateConfig creates a new system configuration
func (s *ConfigService) CreateConfig(ctx context.Context, input *models.CreateSystemConfigInput) (*models.SystemConfig, error) {
	// Validate input
	if err := s.validator.Struct(input); err != nil {
		return nil, err
	}

	// Validate scope + scope_identifier combination
	if input.Scope != models.ConfigScopeGlobal && input.ScopeIdentifier == nil {
		return nil, &ValidationError{
			Field:   "scope_identifier",
			Message: "scope_identifier is required when scope is not GLOBAL",
		}
	}

	// Create config
	return s.repo.Create(ctx, input)
}

// GetConfig retrieves a configuration by ID
func (s *ConfigService) GetConfig(ctx context.Context, id string) (*models.SystemConfig, error) {
	return s.repo.GetByID(ctx, id)
}

// GetConfigByKey retrieves a configuration by key and scope
func (s *ConfigService) GetConfigByKey(ctx context.Context, key string, scope models.ConfigScope, scopeIdentifier *string) (*models.SystemConfig, error) {
	return s.repo.GetByKey(ctx, key, scope, scopeIdentifier)
}

// ListConfigs retrieves configurations with filtering and pagination
func (s *ConfigService) ListConfigs(ctx context.Context, query *models.ListSystemConfigsQuery) ([]*models.SystemConfig, int, error) {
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

	return s.repo.List(ctx, query)
}

// UpdateConfig updates an existing configuration
func (s *ConfigService) UpdateConfig(ctx context.Context, id string, input *models.UpdateSystemConfigInput) (*models.SystemConfig, error) {
	// Validate input
	if err := s.validator.Struct(input); err != nil {
		return nil, err
	}

	return s.repo.Update(ctx, id, input)
}

// DeleteConfig deletes a configuration
func (s *ConfigService) DeleteConfig(ctx context.Context, id string) error {
	return s.repo.Delete(ctx, id)
}

// ValidationError represents a validation error
type ValidationError struct {
	Field   string
	Message string
}

func (e *ValidationError) Error() string {
	return e.Field + ": " + e.Message
}
