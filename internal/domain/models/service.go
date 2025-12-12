package models

import (
	"time"
)

// ServiceStatus represents the health status of a service
type ServiceStatus string

const (
	ServiceStatusHealthy   ServiceStatus = "HEALTHY"
	ServiceStatusDegraded  ServiceStatus = "DEGRADED"
	ServiceStatusUnhealthy ServiceStatus = "UNHEALTHY"
	ServiceStatusUnknown   ServiceStatus = "UNKNOWN"
)

// Service represents a registered microservice
type Service struct {
	ID              UUID      `json:"id"`
	ServiceName     string    `json:"service_name"`
	DisplayName     string    `json:"display_name"`
	Description     *string   `json:"description,omitempty"`
	Version         *string   `json:"version,omitempty"`
	Environment     string    `json:"environment"`
	BaseURL         *string   `json:"base_url,omitempty"`
	HealthCheckURL  *string   `json:"health_check_url,omitempty"`
	IsCritical      bool      `json:"is_critical"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

// ServiceHealthCheck represents a health check result
type ServiceHealthCheck struct {
	ID               UUID          `json:"id"`
	ServiceID        UUID          `json:"service_id"`
	Status           ServiceStatus `json:"status"`
	ResponseTime     *int          `json:"response_time,omitempty"` // milliseconds
	StatusCode       *int          `json:"status_code,omitempty"`
	ErrorMessage     *string       `json:"error_message,omitempty"`
	CheckedAt        time.Time     `json:"checked_at"`
	AdditionalInfo   *string       `json:"additional_info,omitempty"` // JSON
}

// RegisterServiceInput represents input for registering a service
type RegisterServiceInput struct {
	ServiceName    string  `json:"service_name" validate:"required,max=100"`
	DisplayName    string  `json:"display_name" validate:"required,max=200"`
	Description    *string `json:"description,omitempty"`
	Version        *string `json:"version,omitempty" validate:"omitempty,max=50"`
	Environment    string  `json:"environment" validate:"required,oneof=development staging production"`
	BaseURL        *string `json:"base_url,omitempty" validate:"omitempty,url"`
	HealthCheckURL *string `json:"health_check_url,omitempty" validate:"omitempty,url"`
	IsCritical     bool    `json:"is_critical"`
}

// UpdateServiceInput represents input for updating a service
type UpdateServiceInput struct {
	DisplayName    *string `json:"display_name,omitempty" validate:"omitempty,max=200"`
	Description    *string `json:"description,omitempty"`
	Version        *string `json:"version,omitempty" validate:"omitempty,max=50"`
	BaseURL        *string `json:"base_url,omitempty" validate:"omitempty,url"`
	HealthCheckURL *string `json:"health_check_url,omitempty" validate:"omitempty,url"`
	IsCritical     *bool   `json:"is_critical,omitempty"`
}

// RecordHealthCheckInput represents input for recording a health check
type RecordHealthCheckInput struct {
	ServiceID      UUID          `json:"service_id" validate:"required"`
	Status         ServiceStatus `json:"status" validate:"required,oneof=HEALTHY DEGRADED UNHEALTHY UNKNOWN"`
	ResponseTime   *int          `json:"response_time,omitempty"`
	StatusCode     *int          `json:"status_code,omitempty"`
	ErrorMessage   *string       `json:"error_message,omitempty"`
	AdditionalInfo *string       `json:"additional_info,omitempty"`
}

// ServiceWithLatestHealth represents a service with its latest health check
type ServiceWithLatestHealth struct {
	Service     Service             `json:"service"`
	HealthCheck *ServiceHealthCheck `json:"health_check,omitempty"`
}

// ListServicesQuery represents query parameters for listing services
type ListServicesQuery struct {
	Environment *string        `json:"environment,omitempty"`
	Status      *ServiceStatus `json:"status,omitempty"`
	IsCritical  *bool          `json:"is_critical,omitempty"`
	Limit       int            `json:"limit" validate:"min=1,max=100"`
	Offset      int            `json:"offset" validate:"min=0"`
}
