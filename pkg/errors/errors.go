package errors

import (
	"fmt"
	"net/http"
)

// ProblemDetails represents an RFC 7807 Problem Details error
type ProblemDetails struct {
	Type      string                 `json:"type"`
	Title     string                 `json:"title"`
	Status    int                    `json:"status"`
	Detail    string                 `json:"detail"`
	Instance  string                 `json:"instance"`
	ErrorCode string                 `json:"error_code"`
	TraceID   string                 `json:"trace_id"`
	Timestamp string                 `json:"timestamp"`
	Metadata  map[string]interface{} `json:"metadata,omitempty"`
}

// Error implements the error interface
func (p *ProblemDetails) Error() string {
	return fmt.Sprintf("[%s] %s: %s", p.ErrorCode, p.Title, p.Detail)
}

// Common error codes
const (
	ErrCodeValidation        = "ERR_VALIDATION"
	ErrCodeNotFound          = "ERR_NOT_FOUND"
	ErrCodeConflict          = "ERR_CONFLICT"
	ErrCodeUnauthorized      = "ERR_UNAUTHORIZED"
	ErrCodeForbidden         = "ERR_FORBIDDEN"
	ErrCodeInternal          = "ERR_INTERNAL"
	ErrCodeBadRequest        = "ERR_BAD_REQUEST"
	ErrCodeServiceUnavailable = "ERR_SERVICE_UNAVAILABLE"
	ErrCodeIdempotency       = "ERR_IDEMPOTENCY"
	ErrCodeRateLimit         = "ERR_RATE_LIMIT"
)

// NewValidationError creates a validation error
func NewValidationError(detail string, metadata map[string]interface{}) *ProblemDetails {
	return &ProblemDetails{
		Type:      "https://docs.chainflowtrading.com/errors/validation",
		Title:     "Validation Error",
		Status:    http.StatusBadRequest,
		Detail:    detail,
		ErrorCode: ErrCodeValidation,
		Metadata:  metadata,
	}
}

// NewNotFoundError creates a not found error
func NewNotFoundError(resource, id string) *ProblemDetails {
	return &ProblemDetails{
		Type:      "https://docs.chainflowtrading.com/errors/not-found",
		Title:     "Resource Not Found",
		Status:    http.StatusNotFound,
		Detail:    fmt.Sprintf("%s with id '%s' not found", resource, id),
		ErrorCode: ErrCodeNotFound,
		Metadata: map[string]interface{}{
			"resource": resource,
			"id":       id,
		},
	}
}

// NewConflictError creates a conflict error
func NewConflictError(detail string, metadata map[string]interface{}) *ProblemDetails {
	return &ProblemDetails{
		Type:      "https://docs.chainflowtrading.com/errors/conflict",
		Title:     "Resource Conflict",
		Status:    http.StatusConflict,
		Detail:    detail,
		ErrorCode: ErrCodeConflict,
		Metadata:  metadata,
	}
}

// NewUnauthorizedError creates an unauthorized error
func NewUnauthorizedError(detail string) *ProblemDetails {
	return &ProblemDetails{
		Type:      "https://docs.chainflowtrading.com/errors/unauthorized",
		Title:     "Unauthorized",
		Status:    http.StatusUnauthorized,
		Detail:    detail,
		ErrorCode: ErrCodeUnauthorized,
	}
}

// NewForbiddenError creates a forbidden error
func NewForbiddenError(detail string) *ProblemDetails {
	return &ProblemDetails{
		Type:      "https://docs.chainflowtrading.com/errors/forbidden",
		Title:     "Forbidden",
		Status:    http.StatusForbidden,
		Detail:    detail,
		ErrorCode: ErrCodeForbidden,
	}
}

// NewInternalError creates an internal server error
func NewInternalError(detail string) *ProblemDetails {
	return &ProblemDetails{
		Type:      "https://docs.chainflowtrading.com/errors/internal",
		Title:     "Internal Server Error",
		Status:    http.StatusInternalServerError,
		Detail:    detail,
		ErrorCode: ErrCodeInternal,
	}
}

// NewBadRequestError creates a bad request error
func NewBadRequestError(detail string) *ProblemDetails {
	return &ProblemDetails{
		Type:      "https://docs.chainflowtrading.com/errors/bad-request",
		Title:     "Bad Request",
		Status:    http.StatusBadRequest,
		Detail:    detail,
		ErrorCode: ErrCodeBadRequest,
	}
}

// NewServiceUnavailableError creates a service unavailable error
func NewServiceUnavailableError(detail string) *ProblemDetails {
	return &ProblemDetails{
		Type:      "https://docs.chainflowtrading.com/errors/service-unavailable",
		Title:     "Service Unavailable",
		Status:    http.StatusServiceUnavailable,
		Detail:    detail,
		ErrorCode: ErrCodeServiceUnavailable,
	}
}

// NewIdempotencyError creates an idempotency conflict error
func NewIdempotencyError(detail string) *ProblemDetails {
	return &ProblemDetails{
		Type:      "https://docs.chainflowtrading.com/errors/idempotency",
		Title:     "Idempotency Conflict",
		Status:    http.StatusConflict,
		Detail:    detail,
		ErrorCode: ErrCodeIdempotency,
	}
}

// NewRateLimitError creates a rate limit error
func NewRateLimitError(detail string, metadata map[string]interface{}) *ProblemDetails {
	return &ProblemDetails{
		Type:      "https://docs.chainflowtrading.com/errors/rate-limit",
		Title:     "Rate Limit Exceeded",
		Status:    http.StatusTooManyRequests,
		Detail:    detail,
		ErrorCode: ErrCodeRateLimit,
		Metadata:  metadata,
	}
}
