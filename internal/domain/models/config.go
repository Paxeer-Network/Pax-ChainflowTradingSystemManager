package models

import (
	"time"
)

type UUID = string

// ConfigScope represents the scope of a configuration
type ConfigScope string

const (
	ConfigScopeGlobal      ConfigScope = "GLOBAL"
	ConfigScopeService     ConfigScope = "SERVICE"
	ConfigScopeEnvironment ConfigScope = "ENVIRONMENT"
	ConfigScopeTenant      ConfigScope = "TENANT"
)

// ConfigType represents the type of a configuration value
type ConfigType string

const (
	ConfigTypeString  ConfigType = "STRING"
	ConfigTypeInteger ConfigType = "INTEGER"
	ConfigTypeBoolean ConfigType = "BOOLEAN"
	ConfigTypeJSON    ConfigType = "JSON"
	ConfigTypeSecret  ConfigType = "SECRET"
)

// SystemConfig represents a system configuration entry
type SystemConfig struct {
	ID              UUID        `json:"id"`
	ConfigKey       string      `json:"config_key"`
	ConfigValue     string      `json:"config_value"`
	ConfigType      ConfigType  `json:"config_type"`
	Scope           ConfigScope `json:"scope"`
	ScopeIdentifier *string     `json:"scope_identifier,omitempty"`
	Description     *string     `json:"description,omitempty"`
	IsEncrypted     bool        `json:"is_encrypted"`
	IsSensitive     bool        `json:"is_sensitive"`
	CreatedAt       time.Time   `json:"created_at"`
	UpdatedAt       time.Time   `json:"updated_at"`
	UpdatedBy       *string     `json:"updated_by,omitempty"`
}

// CreateSystemConfigInput represents input for creating a config
type CreateSystemConfigInput struct {
	ConfigKey       string      `json:"config_key" validate:"required,max=100"`
	ConfigValue     string      `json:"config_value" validate:"required"`
	ConfigType      ConfigType  `json:"config_type" validate:"required,oneof=STRING INTEGER BOOLEAN JSON SECRET"`
	Scope           ConfigScope `json:"scope" validate:"required,oneof=GLOBAL SERVICE ENVIRONMENT TENANT"`
	ScopeIdentifier *string     `json:"scope_identifier,omitempty" validate:"omitempty,max=100"`
	Description     *string     `json:"description,omitempty"`
	IsEncrypted     bool        `json:"is_encrypted"`
	IsSensitive     bool        `json:"is_sensitive"`
	UpdatedBy       *string     `json:"updated_by,omitempty" validate:"omitempty,max=100"`
}

// UpdateSystemConfigInput represents input for updating a config
type UpdateSystemConfigInput struct {
	ConfigValue *string `json:"config_value,omitempty"`
	Description *string `json:"description,omitempty"`
	IsSensitive *bool   `json:"is_sensitive,omitempty"`
	UpdatedBy   *string `json:"updated_by,omitempty" validate:"omitempty,max=100"`
}

// ListSystemConfigsQuery represents query parameters for listing configs
type ListSystemConfigsQuery struct {
	Scope           *ConfigScope `json:"scope,omitempty"`
	ScopeIdentifier *string      `json:"scope_identifier,omitempty"`
	ConfigKey       *string      `json:"config_key,omitempty"`
	Limit           int          `json:"limit" validate:"min=1,max=100"`
	Offset          int          `json:"offset" validate:"min=0"`
}
