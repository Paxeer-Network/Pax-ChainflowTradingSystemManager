package main

import (
	"context"
	"fmt"
	"net"
	"os"
	"os/signal"
	"syscall"
	"time"

	pb "github.com/chainflow/systemmanager/api/proto"
	"github.com/chainflow/systemmanager/internal/config"
	"github.com/chainflow/systemmanager/internal/domain/services"
	"github.com/chainflow/systemmanager/internal/grpc/handlers"
	"github.com/chainflow/systemmanager/internal/grpc/interceptors"
	"github.com/chainflow/systemmanager/internal/infrastructure/postgres"
	"github.com/chainflow/systemmanager/internal/infrastructure/redis"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
	"google.golang.org/grpc"
	"google.golang.org/grpc/health"
	"google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/reflection"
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

	log.Info().Msg("Starting SystemManager gRPC server...")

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

	// Initialize gRPC handler
	handler := handlers.NewSystemManagerHandler(configService, flagService, registryService)

	// Create gRPC server with interceptors
	grpcServer := grpc.NewServer(
		grpc.ChainUnaryInterceptor(
			interceptors.RecoveryInterceptor(),
			interceptors.LoggingInterceptor(),
			interceptors.ValidationInterceptor(),
		),
	)

	// Register services
	pb.RegisterSystemManagerServiceServer(grpcServer, handler)

	// Register health check service
	healthServer := health.NewServer()
	grpc_health_v1.RegisterHealthServer(grpcServer, healthServer)
	healthServer.SetServingStatus("", grpc_health_v1.HealthCheckResponse_SERVING)

	// Enable reflection for development
	if cfg.IsDev() {
		reflection.Register(grpcServer)
		log.Info().Msg("gRPC reflection enabled")
	}

	// Start server
	addr := fmt.Sprintf(":%d", cfg.Server.GRPCPort)
	listener, err := net.Listen("tcp", addr)
	if err != nil {
		log.Fatal().Err(err).Str("addr", addr).Msg("Failed to listen")
	}

	// Graceful shutdown
	go func() {
		log.Info().
			Str("addr", addr).
			Str("environment", cfg.Server.Environment).
			Msg("gRPC server started")

		if err := grpcServer.Serve(listener); err != nil {
			log.Fatal().Err(err).Msg("Failed to serve")
		}
	}()

	// Wait for interrupt signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Info().Msg("Shutting down gRPC server...")

	// Graceful shutdown with timeout
	stopped := make(chan struct{})
	go func() {
		grpcServer.GracefulStop()
		close(stopped)
	}()

	timeout := time.NewTimer(30 * time.Second)
	select {
	case <-timeout.C:
		log.Warn().Msg("Shutdown timeout exceeded, forcing stop")
		grpcServer.Stop()
	case <-stopped:
		log.Info().Msg("gRPC server stopped gracefully")
	}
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
