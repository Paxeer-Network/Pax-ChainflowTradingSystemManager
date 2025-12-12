package models

import (
	"encoding/json"
	"time"
)

// FlagType represents the type of feature flag
type FlagType string

const (
	FlagTypeBoolean      FlagType = "BOOLEAN"
	FlagTypePercentage   FlagType = "PERCENTAGE"
	FlagTypeWhitelist    FlagType = "WHITELIST"
	FlagTypeMultivariate FlagType = "MULTIVARIATE"
)

// FlagStatus represents the status of a feature flag
type FlagStatus string

const (
	FlagStatusActive   FlagStatus = "ACTIVE"
	FlagStatusPaused   FlagStatus = "PAUSED"
	FlagStatusArchived FlagStatus = "ARCHIVED"
)

// FeatureFlag represents a feature flag
type FeatureFlag struct {
	ID                 UUID            `json:"id"`
	FlagKey            string          `json:"flag_key"`
	DisplayName        string          `json:"display_name"`
	Description        *string         `json:"description,omitempty"`
	FlagType           FlagType        `json:"flag_type"`
	Status             FlagStatus      `json:"status"`
	DefaultValue       json.RawMessage `json:"default_value"`
	RolloutPercentage  *int            `json:"rollout_percentage,omitempty"`
	CreatedAt          time.Time       `json:"created_at"`
	UpdatedAt          time.Time       `json:"updated_at"`
	CreatedBy          *string         `json:"created_by,omitempty"`
	UpdatedBy          *string         `json:"updated_by,omitempty"`
}

// FeatureFlagOverride represents an override for a specific target
type FeatureFlagOverride struct {
	ID             UUID            `json:"id"`
	FeatureFlagID  UUID            `json:"feature_flag_id"`
	TargetType     string          `json:"target_type"`
	TargetID       string          `json:"target_id"`
	OverrideValue  json.RawMessage `json:"override_value"`
	Reason         *string         `json:"reason,omitempty"`
	EffectiveFrom  time.Time       `json:"effective_from"`
	EffectiveTo    *time.Time      `json:"effective_to,omitempty"`
	CreatedAt      time.Time       `json:"created_at"`
}

// CreateFeatureFlagInput represents input for creating a feature flag
type CreateFeatureFlagInput struct {
	FlagKey           string          `json:"flag_key" validate:"required,max=100"`
	DisplayName       string          `json:"display_name" validate:"required,max=200"`
	Description       *string         `json:"description,omitempty"`
	FlagType          FlagType        `json:"flag_type" validate:"required,oneof=BOOLEAN PERCENTAGE WHITELIST MULTIVARIATE"`
	Status            FlagStatus      `json:"status" validate:"required,oneof=ACTIVE PAUSED ARCHIVED"`
	DefaultValue      json.RawMessage `json:"default_value" validate:"required"`
	RolloutPercentage *int            `json:"rollout_percentage,omitempty" validate:"omitempty,min=0,max=100"`
	CreatedBy         *string         `json:"created_by,omitempty" validate:"omitempty,max=100"`
}

// UpdateFeatureFlagInput represents input for updating a feature flag
type UpdateFeatureFlagInput struct {
	DisplayName       *string         `json:"display_name,omitempty" validate:"omitempty,max=200"`
	Description       *string         `json:"description,omitempty"`
	Status            *FlagStatus     `json:"status,omitempty" validate:"omitempty,oneof=ACTIVE PAUSED ARCHIVED"`
	DefaultValue      json.RawMessage `json:"default_value,omitempty"`
	RolloutPercentage *int            `json:"rollout_percentage,omitempty" validate:"omitempty,min=0,max=100"`
	UpdatedBy         *string         `json:"updated_by,omitempty" validate:"omitempty,max=100"`
}

// CreateFeatureFlagOverrideInput represents input for creating an override
type CreateFeatureFlagOverrideInput struct {
	FeatureFlagID UUID            `json:"feature_flag_id" validate:"required"`
	TargetType    string          `json:"target_type" validate:"required,max=50"`
	TargetID      string          `json:"target_id" validate:"required,max=100"`
	OverrideValue json.RawMessage `json:"override_value" validate:"required"`
	Reason        *string         `json:"reason,omitempty"`
	EffectiveTo   *time.Time      `json:"effective_to,omitempty"`
}

// EvaluateFlagInput represents input for evaluating a feature flag
type EvaluateFlagInput struct {
	FlagKey    string  `json:"flag_key" validate:"required"`
	TargetType *string `json:"target_type,omitempty"`
	TargetID   *string `json:"target_id,omitempty"`
	UserID     *string `json:"user_id,omitempty"` // For percentage rollouts
}

// FlagEvaluationResult represents the result of a flag evaluation
type FlagEvaluationResult struct {
	FlagKey      string          `json:"flag_key"`
	Value        json.RawMessage `json:"value"`
	IsOverride   bool            `json:"is_override"`
	Reason       string          `json:"reason"`
}
