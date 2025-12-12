package config

import (
	"fmt"
	"time"

	"github.com/spf13/viper"
)

// Config represents the application configuration
type Config struct {
	Database DatabaseConfig
	Redis    RedisConfig
	Server   ServerConfig
	Logging  LoggingConfig
	Features FeatureConfig
	Metrics  MetricsConfig
}

// DatabaseConfig holds Postgres configuration
type DatabaseConfig struct {
	URL             string
	MaxOpenConns    int
	MaxIdleConns    int
	ConnMaxLifetime time.Duration
}

// RedisConfig holds Redis configuration
type RedisConfig struct {
	URL        string
	MaxRetries int
	PoolSize   int
}

// ServerConfig holds server configuration
type ServerConfig struct {
	GRPCPort    int
	RESTPort    int
	Environment string
}

// LoggingConfig holds logging configuration
type LoggingConfig struct {
	Level  string
	Format string
}

// FeatureConfig holds feature flag configuration
type FeatureConfig struct {
	CacheTTL time.Duration
}

// MetricsConfig holds metrics configuration
type MetricsConfig struct {
	Enabled bool
	Port    int
}

// Load reads configuration from environment variables and config files
func Load() (*Config, error) {
	v := viper.New()

	// Set default values
	setDefaults(v)

	// Read from environment variables
	v.AutomaticEnv()

	// Optionally read from config file
	v.SetConfigName("config")
	v.SetConfigType("yaml")
	v.AddConfigPath("./configs")
	v.AddConfigPath(".")

	// Config file is optional
	if err := v.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			return nil, fmt.Errorf("failed to read config file: %w", err)
		}
		// Config file not found; using defaults and env vars
	}

	config := &Config{
		Database: DatabaseConfig{
			URL:             v.GetString("DATABASE_URL"),
			MaxOpenConns:    v.GetInt("DATABASE_MAX_OPEN_CONNS"),
			MaxIdleConns:    v.GetInt("DATABASE_MAX_IDLE_CONNS"),
			ConnMaxLifetime: v.GetDuration("DATABASE_CONN_MAX_LIFETIME"),
		},
		Redis: RedisConfig{
			URL:        v.GetString("REDIS_URL"),
			MaxRetries: v.GetInt("REDIS_MAX_RETRIES"),
			PoolSize:   v.GetInt("REDIS_POOL_SIZE"),
		},
		Server: ServerConfig{
			GRPCPort:    v.GetInt("GRPC_PORT"),
			RESTPort:    v.GetInt("REST_PORT"),
			Environment: v.GetString("ENVIRONMENT"),
		},
		Logging: LoggingConfig{
			Level:  v.GetString("LOG_LEVEL"),
			Format: v.GetString("LOG_FORMAT"),
		},
		Features: FeatureConfig{
			CacheTTL: v.GetDuration("FEATURE_FLAG_CACHE_TTL"),
		},
		Metrics: MetricsConfig{
			Enabled: v.GetBool("METRICS_ENABLED"),
			Port:    v.GetInt("METRICS_PORT"),
		},
	}

	// Validate configuration
	if err := config.Validate(); err != nil {
		return nil, fmt.Errorf("invalid configuration: %w", err)
	}

	return config, nil
}

// Validate checks if the configuration is valid
func (c *Config) Validate() error {
	if c.Database.URL == "" {
		return fmt.Errorf("DATABASE_URL is required")
	}

	if c.Redis.URL == "" {
		return fmt.Errorf("REDIS_URL is required")
	}

	if c.Server.GRPCPort <= 0 || c.Server.GRPCPort > 65535 {
		return fmt.Errorf("invalid GRPC_PORT: %d", c.Server.GRPCPort)
	}

	if c.Server.RESTPort <= 0 || c.Server.RESTPort > 65535 {
		return fmt.Errorf("invalid REST_PORT: %d", c.Server.RESTPort)
	}

	validEnvs := map[string]bool{
		"development": true,
		"staging":     true,
		"production":  true,
	}
	if !validEnvs[c.Server.Environment] {
		return fmt.Errorf("invalid ENVIRONMENT: %s (must be development, staging, or production)", c.Server.Environment)
	}

	return nil
}

// IsProd returns true if running in production
func (c *Config) IsProd() bool {
	return c.Server.Environment == "production"
}

// IsDev returns true if running in development
func (c *Config) IsDev() bool {
	return c.Server.Environment == "development"
}

func setDefaults(v *viper.Viper) {
	// Database defaults
	v.SetDefault("DATABASE_URL", "postgresql://postgres:postgres@localhost:5432/chainflow_system_manager?sslmode=disable")
	v.SetDefault("DATABASE_MAX_OPEN_CONNS", 25)
	v.SetDefault("DATABASE_MAX_IDLE_CONNS", 25)
	v.SetDefault("DATABASE_CONN_MAX_LIFETIME", "5m")

	// Redis defaults
	v.SetDefault("REDIS_URL", "redis://localhost:6379/0")
	v.SetDefault("REDIS_MAX_RETRIES", 3)
	v.SetDefault("REDIS_POOL_SIZE", 10)

	// Server defaults
	v.SetDefault("GRPC_PORT", 9000)
	v.SetDefault("REST_PORT", 8000)
	v.SetDefault("ENVIRONMENT", "development")

	// Logging defaults
	v.SetDefault("LOG_LEVEL", "info")
	v.SetDefault("LOG_FORMAT", "json")

	// Feature flags defaults
	v.SetDefault("FEATURE_FLAG_CACHE_TTL", "60s")

	// Metrics defaults
	v.SetDefault("METRICS_ENABLED", true)
	v.SetDefault("METRICS_PORT", 9090)
}
