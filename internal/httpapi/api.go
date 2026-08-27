package httpapi

import (
	"log/slog"
	"net/http"

	"github.com/11DingKing/linguaflow/internal/domain"
	"github.com/11DingKing/linguaflow/internal/middleware"
	"github.com/11DingKing/linguaflow/internal/service"
)

// API is the HTTP transport for the LinguaFlow service.
type API struct {
	svc    *service.Service
	logger *slog.Logger
	mw     *middleware.Middleware
}

// New builds the HTTP API surface.
func New(svc *service.Service, logger *slog.Logger) *API {
	return &API{
		svc:    svc,
		logger: logger,
		mw:     middleware.New(svc, logger),
	}
}

// h converts a handler function to an http.Handler.
func h(fn http.HandlerFunc) http.Handler { return fn }

// Router builds the fully-wired HTTP handler with middleware.
func (a *API) Router() http.Handler {
	mux := http.NewServeMux()

	// Liveness and readiness are unauthenticated.
	mux.Handle("GET /health", h(a.handleHealth))
	mux.Handle("GET /ready", h(a.handleReady))

	// Authentication endpoints.
	mux.Handle("POST /api/v1/auth/register", h(a.handleRegister))
	mux.Handle("POST /api/v1/auth/login", h(a.handleLogin))
	mux.Handle("POST /api/v1/auth/logout", a.auth(h(a.handleLogout)))
	mux.Handle("GET /api/v1/auth/me", a.auth(h(a.handleMe)))

	// Project endpoints.
	mux.Handle("POST /api/v1/projects", a.auth(a.requireCustomer(h(a.handleCreateProject))))
	mux.Handle("GET /api/v1/projects", a.auth(h(a.handleListProjects)))
	mux.Handle("GET /api/v1/projects/{id}", a.auth(h(a.handleGetProject)))
	mux.Handle("POST /api/v1/projects/{id}/submit", a.auth(h(a.handleSubmitProject)))

	// Assignment endpoints.
	mux.Handle("POST /api/v1/assignments", a.auth(a.requireAdmin(h(a.handleAssign))))
	mux.Handle("GET /api/v1/assignments", a.auth(h(a.handleListAssignments)))
	mux.Handle("POST /api/v1/assignments/{id}/claim", a.auth(a.requireLinguist(h(a.handleClaim))))
	mux.Handle("POST /api/v1/assignments/{id}/translate", a.auth(a.requireLinguist(h(a.handleTranslate))))

	// Review endpoint (reviewer or admin).
	mux.Handle("POST /api/v1/assignments/{id}/review", a.auth(h(a.handleReview)))

	// Workload endpoints (admin).
	mux.Handle("GET /api/v1/workloads", a.auth(a.requireAdmin(h(a.handleListWorkloads))))
	mux.Handle("PUT /api/v1/workloads/{linguist_id}", a.auth(a.requireAdmin(h(a.handleSetMaxConcurrent))))

	// Global middleware: recover -> request id -> log.
	return a.mw.Recover(a.mw.RequestID(a.mw.Log(mux)))
}

// auth wraps a handler with bearer authentication.
func (a *API) auth(next http.Handler) http.Handler {
	return a.mw.Authenticate(next)
}

func (a *API) requireCustomer(next http.Handler) http.Handler {
	return a.mw.RequireRole(domain.RoleCustomer)(next)
}

func (a *API) requireLinguist(next http.Handler) http.Handler {
	return a.mw.RequireRole(domain.RoleLinguist)(next)
}

func (a *API) requireAdmin(next http.Handler) http.Handler {
	return a.mw.RequireRole(domain.RoleAdmin)(next)
}
