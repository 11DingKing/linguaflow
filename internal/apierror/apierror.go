// Package apierror defines HTTP-facing error types with stable machine codes,
// user-readable messages, and a status code mapping. The HTTP layer converts
// domain and service errors into these before writing responses.
package apierror

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	"github.com/11DingKing/linguaflow/internal/domain"
)

// APIError is a structured error with a stable code, HTTP status, and message.
type APIError struct {
	Status  int
	Code    string
	Message string
	Err     error
}

// Error implements the error interface.
func (e *APIError) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("%s: %v", e.Code, e.Err)
	}
	return e.Code
}

// Unwrap exposes the wrapped cause for errors.Is/As.
func (e *APIError) Unwrap() error { return e.Err }

// New constructs an APIError with the given status, code and message.
func New(status int, code, message string) *APIError {
	return &APIError{Status: status, Code: code, Message: message}
}

// Wrap constructs an APIError wrapping a cause.
func Wrap(status int, code, message string, cause error) *APIError {
	return &APIError{Status: status, Code: code, Message: message, Err: cause}
}

// WriteJSON renders the error as a structured JSON response with the stable
// code and message envelope.
func (e *APIError) WriteJSON(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(e.Status)
	_ = json.NewEncoder(w).Encode(map[string]any{
		"error": map[string]any{
			"code":    e.Code,
			"message": e.Message,
		},
	})
}

// Map converts a service/domain error into an APIError using errors.Is to match
// sentinels. Unknown errors fall back to 500 with a generic message so that no
// internal detail leaks to clients.
func Map(err error) *APIError {
	if err == nil {
		return nil
	}
	var api *APIError
	if errors.As(err, &api) {
		return api
	}
	switch {
	case errors.Is(err, domain.ErrNotFound):
		return New(http.StatusNotFound, "not_found", "resource not found")
	case errors.Is(err, domain.ErrUnauthenticated):
		return New(http.StatusUnauthorized, "unauthenticated", "authentication required")
	case errors.Is(err, domain.ErrPermission):
		return New(http.StatusForbidden, "forbidden", "insufficient permission")
	case errors.Is(err, domain.ErrInvalidInput):
		return New(http.StatusBadRequest, "invalid_input", err.Error())
	case errors.Is(err, domain.ErrInvalidState):
		return New(http.StatusConflict, "invalid_state", err.Error())
	case errors.Is(err, domain.ErrConflict):
		return New(http.StatusConflict, "conflict", err.Error())
	case errors.Is(err, domain.ErrVersionConflict):
		return New(http.StatusConflict, "version_conflict", "entity was modified concurrently")
	case errors.Is(err, domain.ErrCapacityExceeded):
		return New(http.StatusConflict, "capacity_exceeded", err.Error())
	case errors.Is(err, domain.ErrExpired):
		return New(http.StatusGone, "expired", err.Error())
	case errors.Is(err, domain.ErrRevoked):
		return New(http.StatusUnauthorized, "revoked", "session has been revoked")
	case errors.Is(err, domain.ErrDeadlinePassed):
		return New(http.StatusConflict, "deadline_passed", err.Error())
	case errors.Is(err, domain.ErrNotReady):
		return New(http.StatusServiceUnavailable, "not_ready", "dependency not ready")
	case errors.Is(err, domain.ErrAlreadyProcessed):
		return New(http.StatusConflict, "already_processed", err.Error())
	default:
		return New(http.StatusInternalServerError, "internal_error", "internal server error")
	}
}
