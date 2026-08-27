// Package httpapi implements the HTTP transport for LinguaFlow: routing, JSON
// (de)serialization, and the mapping between service calls and HTTP responses.
package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/11DingKing/linguaflow/internal/apierror"
	"github.com/11DingKing/linguaflow/internal/domain"
)

// writeJSON writes v as a JSON response with the given status code.
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if v == nil {
		return
	}
	if err := json.NewEncoder(w).Encode(v); err != nil {
		// The header was already written; nothing else we can do.
		return
	}
}

// writeError maps err to an APIError and writes it.
func writeError(w http.ResponseWriter, err error) {
	apierror.Map(err).WriteJSON(w)
}

// decodeJSON decodes the request body into dst, rejecting unknown fields and
// limiting the body size to guard against oversized payloads.
func decodeJSON(w http.ResponseWriter, r *http.Request, dst any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		writeError(w, domain.ErrInvalidInput)
		return false
	}
	return true
}

// badRequest writes a 400 with a stable code.
func badRequest(w http.ResponseWriter, msg string) {
	apierror.New(http.StatusBadRequest, "invalid_input", msg).WriteJSON(w)
}

// notFound writes a 404 with a stable code.
func notFound(w http.ResponseWriter) {
	apierror.New(http.StatusNotFound, "not_found", "resource not found").WriteJSON(w)
}

// isNotFound reports whether err wraps domain.ErrNotFound.
func isNotFound(err error) bool {
	return errors.Is(err, domain.ErrNotFound)
}
