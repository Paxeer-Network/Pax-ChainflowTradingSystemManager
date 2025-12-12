package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/chainflow/systemmanager/internal/domain/models"
	"github.com/chainflow/systemmanager/internal/domain/services"
	"github.com/chainflow/systemmanager/pkg/errors"
	"github.com/go-chi/chi/v5"
	"github.com/go-playground/validator/v10"
)

// ConfigHandler handles HTTP requests for system configurations
type ConfigHandler struct {
	service   *services.ConfigService
	validator *validator.Validate
}

// NewConfigHandler creates a new config handler
func NewConfigHandler(service *services.ConfigService) *ConfigHandler {
	return &ConfigHandler{
		service:   service,
		validator: validator.New(),
	}
}

// CreateConfig handles POST /api/v1/configs
func (h *ConfigHandler) CreateConfig(w http.ResponseWriter, r *http.Request) {
	var input models.CreateSystemConfigInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		problem := errors.NewBadRequestError("invalid request body")
		problem.Instance = r.URL.Path
		respondWithProblem(w, problem)
		return
	}

	if err := h.validator.Struct(input); err != nil {
		problem := errors.NewValidationError("validation failed", map[string]interface{}{
			"errors": err.Error(),
		})
		problem.Instance = r.URL.Path
		respondWithProblem(w, problem)
		return
	}

	config, err := h.service.CreateConfig(r.Context(), &input)
	if err != nil {
		problem := toHTTPError(err)
		problem.Instance = r.URL.Path
		respondWithProblem(w, problem)
		return
	}

	respondWithJSON(w, http.StatusCreated, config)
}

// GetConfig handles GET /api/v1/configs/{id}
func (h *ConfigHandler) GetConfig(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if id == "" {
		problem := errors.NewBadRequestError("missing config id")
		problem.Instance = r.URL.Path
		respondWithProblem(w, problem)
		return
	}

	config, err := h.service.GetConfig(r.Context(), id)
	if err != nil {
		problem := toHTTPError(err)
		problem.Instance = r.URL.Path
		respondWithProblem(w, problem)
		return
	}

	respondWithJSON(w, http.StatusOK, config)
}

// GetConfigByKey handles GET /api/v1/configs/by-key
func (h *ConfigHandler) GetConfigByKey(w http.ResponseWriter, r *http.Request) {
	key := r.URL.Query().Get("key")
	scopeStr := r.URL.Query().Get("scope")
	scopeIdentifier := r.URL.Query().Get("scope_identifier")

	if key == "" || scopeStr == "" {
		problem := errors.NewBadRequestError("missing required query parameters: key, scope")
		problem.Instance = r.URL.Path
		respondWithProblem(w, problem)
		return
	}

	scope := models.ConfigScope(scopeStr)
	var scopeIdPtr *string
	if scopeIdentifier != "" {
		scopeIdPtr = &scopeIdentifier
	}

	config, err := h.service.GetConfigByKey(r.Context(), key, scope, scopeIdPtr)
	if err != nil {
		problem := toHTTPError(err)
		problem.Instance = r.URL.Path
		respondWithProblem(w, problem)
		return
	}

	respondWithJSON(w, http.StatusOK, config)
}

// ListConfigs handles GET /api/v1/configs
func (h *ConfigHandler) ListConfigs(w http.ResponseWriter, r *http.Request) {
	query := &models.ListSystemConfigsQuery{
		Limit:  20,
		Offset: 0,
	}

	// Parse query parameters
	if scopeStr := r.URL.Query().Get("scope"); scopeStr != "" {
		scope := models.ConfigScope(scopeStr)
		query.Scope = &scope
	}

	if scopeId := r.URL.Query().Get("scope_identifier"); scopeId != "" {
		query.ScopeIdentifier = &scopeId
	}

	if key := r.URL.Query().Get("key"); key != "" {
		query.ConfigKey = &key
	}

	// Parse pagination
	if limitStr := r.URL.Query().Get("limit"); limitStr != "" {
		var limit int
		if _, err := fmt.Sscanf(limitStr, "%d", &limit); err == nil && limit > 0 && limit <= 100 {
			query.Limit = limit
		}
	}

	if offsetStr := r.URL.Query().Get("offset"); offsetStr != "" {
		var offset int
		if _, err := fmt.Sscanf(offsetStr, "%d", &offset); err == nil && offset >= 0 {
			query.Offset = offset
		}
	}

	configs, total, err := h.service.ListConfigs(r.Context(), query)
	if err != nil {
		problem := toHTTPError(err)
		problem.Instance = r.URL.Path
		respondWithProblem(w, problem)
		return
	}

	response := map[string]interface{}{
		"configs": configs,
		"total":   total,
		"limit":   query.Limit,
		"offset":  query.Offset,
	}

	respondWithJSON(w, http.StatusOK, response)
}

// UpdateConfig handles PUT /api/v1/configs/{id}
func (h *ConfigHandler) UpdateConfig(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if id == "" {
		problem := errors.NewBadRequestError("missing config id")
		problem.Instance = r.URL.Path
		respondWithProblem(w, problem)
		return
	}

	var input models.UpdateSystemConfigInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		problem := errors.NewBadRequestError("invalid request body")
		problem.Instance = r.URL.Path
		respondWithProblem(w, problem)
		return
	}

	config, err := h.service.UpdateConfig(r.Context(), id, &input)
	if err != nil {
		problem := toHTTPError(err)
		problem.Instance = r.URL.Path
		respondWithProblem(w, problem)
		return
	}

	respondWithJSON(w, http.StatusOK, config)
}

// DeleteConfig handles DELETE /api/v1/configs/{id}
func (h *ConfigHandler) DeleteConfig(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if id == "" {
		problem := errors.NewBadRequestError("missing config id")
		problem.Instance = r.URL.Path
		respondWithProblem(w, problem)
		return
	}

	if err := h.service.DeleteConfig(r.Context(), id); err != nil {
		problem := toHTTPError(err)
		problem.Instance = r.URL.Path
		respondWithProblem(w, problem)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// Helper functions
func respondWithProblem(w http.ResponseWriter, problem *errors.ProblemDetails) {
	w.Header().Set("Content-Type", "application/problem+json")
	w.WriteHeader(problem.Status)
	json.NewEncoder(w).Encode(problem)
}

func respondWithJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func toHTTPError(err error) *errors.ProblemDetails {
	// Map domain errors to HTTP errors
	// For now, return internal error
	// TODO: Implement proper error mapping
	return errors.NewInternalError(err.Error())
}
