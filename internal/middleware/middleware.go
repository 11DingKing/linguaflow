// Package middleware provides HTTP middleware for request correlation,
// structured logging, panic recovery and bearer authentication with role-based
// authorization.
package middleware

import (
	"context"
	"log/slog"
	"net/http"
	"runtime/debug"
	"time"

	"github.com/11DingKing/linguaflow/internal/apierror"
	"github.com/11DingKing/linguaflow/internal/auth"
	"github.com/11DingKing/linguaflow/internal/domain"
	"github.com/11DingKing/linguaflow/internal/id"
	"github.com/11DingKing/linguaflow/internal/service"
)

type requestIDKey struct{}

// RequestID returns the request correlation ID stored in the context.
func RequestID(ctx context.Context) string {
	if v, ok := ctx.Value(requestIDKey{}).(string); ok {
		return v
	}
	return ""
}

// WithRequestID stores a request correlation ID in the context.
func WithRequestID(ctx context.Context, requestID string) context.Context {
	return context.WithValue(ctx, requestIDKey{}, requestID)
}

// statusRecorder captures the response status code for logging.
type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (w *statusRecorder) WriteHeader(code int) {
	w.status = code
	w.ResponseWriter.WriteHeader(code)
}

// Middleware holds the dependencies shared by all middleware functions.
type Middleware struct {
	svc    *service.Service
	logger *slog.Logger
}

// New builds a Middleware set.
func New(svc *service.Service, logger *slog.Logger) *Middleware {
	return &Middleware{svc: svc, logger: logger}
}

// Recover converts panics into a 500 response and logs the stack trace without
// leaking it to the client.
func (m *Middleware) Recover(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if rec := recover(); rec != nil {
				m.logger.Error("panic recovered", "error", rec, "stack", string(debug.Stack()))
				writeAPIError(w, apierror.New(http.StatusInternalServerError, "internal_error", "internal server error"))
			}
		}()
		next.ServeHTTP(w, r)
	})
}

// RequestID assigns a correlation ID to each request and echoes it back in a
// response header.
func (m *Middleware) RequestID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requestID := r.Header.Get("X-Request-Id")
		if requestID == "" {
			generated, err := id.RequestID()
			if err != nil {
				generated = "unknown"
			}
			requestID = generated
		}
		w.Header().Set("X-Request-Id", requestID)
		ctx := WithRequestID(r.Context(), requestID)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// Log records a structured log line per request.
func (m *Middleware) Log(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(rec, r)
		m.logger.Info("http request",
			"method", r.Method,
			"path", r.URL.Path,
			"status", rec.status,
			"duration", time.Since(start),
			"request_id", RequestID(r.Context()),
		)
	})
}

// Authenticate parses the bearer token, resolves it to a user and session, and
// attaches the actor to the request context. Requests without a valid token are
// rejected with 401.
func (m *Middleware) Authenticate(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, err := auth.ParseBearer(r.Header.Get("Authorization"))
		if err != nil {
			writeAPIError(w, apierror.New(http.StatusUnauthorized, "unauthenticated", "authentication required"))
			return
		}
		user, session, err := m.svc.Authenticate(r.Context(), raw)
		if err != nil {
			writeAPIError(w, apierror.Map(err))
			return
		}
		actor := service.Actor{
			UserID:    user.ID,
			Role:      user.Role,
			SessionID: session.ID,
			RequestID: RequestID(r.Context()),
		}
		ctx := service.WithActor(r.Context(), actor)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// RequireRole guards a handler behind a minimum role.
func (m *Middleware) RequireRole(minimum domain.Role) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			actor, ok := service.ActorFrom(r.Context())
			if !ok {
				writeAPIError(w, apierror.New(http.StatusUnauthorized, "unauthenticated", "authentication required"))
				return
			}
			if domain.RoleRank(actor.Role) < domain.RoleRank(minimum) {
				writeAPIError(w, apierror.New(http.StatusForbidden, "forbidden", "insufficient permission"))
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

// writeAPIError renders a structured JSON error response.
func writeAPIError(w http.ResponseWriter, apiErr *apierror.APIError) {
	apiErr.WriteJSON(w)
}
