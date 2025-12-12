package middleware

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/chainflow/systemmanager/pkg/errors"
	"github.com/google/uuid"
)

// respondWithProblem sends an RFC 7807 Problem Details response
func respondWithProblem(w http.ResponseWriter, problem *errors.ProblemDetails) {
	// Set timestamp if not already set
	if problem.Timestamp == "" {
		problem.Timestamp = time.Now().UTC().Format(time.RFC3339)
	}

	// Set trace ID if not already set
	if problem.TraceID == "" {
		problem.TraceID = uuid.New().String()
	}

	w.Header().Set("Content-Type", "application/problem+json")
	w.WriteHeader(problem.Status)
	json.NewEncoder(w).Encode(problem)
}

// respondWithJSON sends a JSON response
func respondWithJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}
