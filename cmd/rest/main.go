package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/chainflow/systemmanager/internal/api/routes"
	"github.com/chainflow/systemmanager/internal/config"
	"github.com/chainflow/systemmanager/internal/domain/services"
	"github.com/chainflow/systemmanager/internal/infrastructure/postgres"
	"github.com/chainflow/systemmanager/internal/infrastructure/redis"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
)

func main() {
	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to load config: %v\n", err)
		os.Exit(1)
	}

	// Setup logging
	setupLogging(cfg)

	log.Info().Msg("Starting SystemManager REST API server...")

	// Initialize database
	ctx := context.Background()
	pgPool, err := postgres.NewPool(ctx, postgres.Config{
		URL:             cfg.Database.URL,
		MaxOpenConns:    cfg.Database.MaxOpenConns,
		MaxIdleConns:    cfg.Database.MaxIdleConns,
		ConnMaxLifetime: cfg.Database.ConnMaxLifetime,
	})
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to connect to database")
	}
	defer postgres.Close(pgPool)

	// Initialize Redis
	redisClient, err := redis.NewClient(redis.Config{
		URL:        cfg.Redis.URL,
		MaxRetries: cfg.Redis.MaxRetries,
		PoolSize:   cfg.Redis.PoolSize,
	})
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to connect to Redis")
	}
	defer redis.Close(redisClient)

	// Initialize repositories
	configRepo := postgres.NewConfigRepository(pgPool)
	flagRepo := postgres.NewFeatureFlagRepository(pgPool)
	serviceRepo := postgres.NewServiceRepository(pgPool)

	// Initialize Redis cache
	flagCache := redis.NewFeatureFlagCache(redisClient, cfg.Features.CacheTTL)

	// Initialize services
	configService := services.NewConfigService(configRepo)
	flagService := services.NewFeatureFlagService(flagRepo, flagCache)
	registryService := services.NewServiceRegistryService(serviceRepo)

	// Setup routes
	handler := routes.SetupRoutes(configService, flagService, registryService)

	// Create HTTP server
	addr := fmt.Sprintf(":%d", cfg.Server.RESTPort)
	server := &http.Server{
		Addr:         addr,
		Handler:      handler,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Start server
	go func() {
		log.Info().
			Str("addr", addr).
			Str("environment", cfg.Server.Environment).
			Msg("REST API server started")

		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal().Err(err).Msg("Failed to start server")
		}
	}()

	// Wait for interrupt signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Info().Msg("Shutting down REST API server...")

	// Graceful shutdown with timeout
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		log.Error().Err(err).Msg("Server forced to shutdown")
	}

	log.Info().Msg("REST API server stopped")
}

func setupLogging(cfg *config.Config) {
	// Set log level
	switch cfg.Logging.Level {
	case "debug":
		zerolog.SetGlobalLevel(zerolog.DebugLevel)
	case "info":
		zerolog.SetGlobalLevel(zerolog.InfoLevel)
	case "warn":
		zerolog.SetGlobalLevel(zerolog.WarnLevel)
	case "error":
		zerolog.SetGlobalLevel(zerolog.ErrorLevel)
	default:
		zerolog.SetGlobalLevel(zerolog.InfoLevel)
	}

	// Set log format
	if cfg.Logging.Format == "pretty" || cfg.IsDev() {
		log.Logger = log.Output(zerolog.ConsoleWriter{Out: os.Stderr, TimeFormat: time.RFC3339})
	}

	log.Info().
		Str("level", cfg.Logging.Level).
		Str("format", cfg.Logging.Format).
		Msg("Logging configured")
}
