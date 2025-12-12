package routes

import (
	"net/http"

	"github.com/chainflow/systemmanager/internal/api/handlers"
	"github.com/chainflow/systemmanager/internal/api/middleware"
	"github.com/chainflow/systemmanager/internal/domain/services"
	"github.com/go-chi/chi/v5"
	chiMiddleware "github.com/go-chi/chi/v5/middleware"
)

// SetupRoutes configures all HTTP routes
func SetupRoutes(
	configService *services.ConfigService,
	flagService *services.FeatureFlagService,
	registryService *services.ServiceRegistryService,
) http.Handler {
	r := chi.NewRouter()

	// Global middleware
	r.Use(chiMiddleware.RequestID)
	r.Use(chiMiddleware.RealIP)
	r.Use(middleware.Recovery())
	r.Use(middleware.Logging())
	r.Use(middleware.CORS())
	r.Use(chiMiddleware.Compress(5))

	// Health check
	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status":"healthy"}`))
	})

	// API v1 routes
	r.Route("/api/v1", func(r chi.Router) {
		setupConfigRoutes(r, configService)
		// TODO: Add feature flag routes
		// TODO: Add service registry routes
	})

	return r
}

func setupConfigRoutes(r chi.Router, service *services.ConfigService) {
	handler := handlers.NewConfigHandler(service)

	r.Route("/configs", func(r chi.Router) {
		r.Post("/", handler.CreateConfig)
		r.Get("/", handler.ListConfigs)
		r.Get("/by-key", handler.GetConfigByKey)
		
		r.Route("/{id}", func(r chi.Router) {
			r.Get("/", handler.GetConfig)
			r.Put("/", handler.UpdateConfig)
			r.Delete("/", handler.DeleteConfig)
		})
	})
}
