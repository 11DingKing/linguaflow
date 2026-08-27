package httpapi

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"

	"github.com/11DingKing/linguaflow/internal/service"
	"github.com/11DingKing/linguaflow/internal/storage/sqlite"
)

func newTestAPI(t *testing.T) (*API, *service.Service) {
	t.Helper()
	store, err := sqlite.Open(filepath.Join(t.TempDir(), "api.db"))
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	t.Cleanup(func() { _ = store.Close() })
	logger := slog.New(slog.NewTextHandler(&bytes.Buffer{}, nil))
	svc := service.New(store, time.Hour)
	return New(svc, logger), svc
}

func doJSON(t *testing.T, h http.Handler, method, path, token string, body any) *httptest.ResponseRecorder {
	t.Helper()
	var buf bytes.Buffer
	if body != nil {
		if err := json.NewEncoder(&buf).Encode(body); err != nil {
			t.Fatalf("encode body: %v", err)
		}
	}
	req := httptest.NewRequest(method, path, &buf)
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func decodeBody(t *testing.T, rec *httptest.ResponseRecorder, dst any) {
	t.Helper()
	if err := json.NewDecoder(rec.Body).Decode(dst); err != nil {
		t.Fatalf("decode response: %v", err)
	}
}

// registerHTTP registers a user over HTTP and returns the user id.
func registerHTTP(t *testing.T, h http.Handler, email, role string) int64 {
	t.Helper()
	rec := doJSON(t, h, http.MethodPost, "/api/v1/auth/register", "", map[string]any{
		"email": email, "password": "password123", "display_name": email, "role": role,
	})
	if rec.Code != http.StatusCreated {
		t.Fatalf("register %s: code=%d body=%s", email, rec.Code, rec.Body.String())
	}
	var resp struct {
		ID int64 `json:"id"`
	}
	decodeBody(t, rec, &resp)
	return resp.ID
}

// loginHTTP logs in and returns the bearer token.
func loginHTTP(t *testing.T, h http.Handler, email string) string {
	t.Helper()
	rec := doJSON(t, h, http.MethodPost, "/api/v1/auth/login", "", map[string]any{
		"email": email, "password": "password123",
	})
	if rec.Code != http.StatusOK {
		t.Fatalf("login %s: code=%d body=%s", email, rec.Code, rec.Body.String())
	}
	var resp struct {
		Token string `json:"token"`
	}
	decodeBody(t, rec, &resp)
	return resp.Token
}

func TestHealthAndReady(t *testing.T) {
	api, _ := newTestAPI(t)
	h := api.Router()

	rec := doJSON(t, h, http.MethodGet, "/health", "", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("health: %d", rec.Code)
	}
	rec = doJSON(t, h, http.MethodGet, "/ready", "", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("ready: %d body=%s", rec.Code, rec.Body.String())
	}
}

func TestUnauthenticatedProtectedRoute(t *testing.T) {
	api, _ := newTestAPI(t)
	rec := doJSON(t, api.Router(), http.MethodGet, "/api/v1/auth/me", "", nil)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("want 401, got %d", rec.Code)
	}
	var body struct {
		Error struct {
			Code    string `json:"code"`
			Message string `json:"message"`
		} `json:"error"`
	}
	decodeBody(t, rec, &body)
	if body.Error.Code != "unauthenticated" {
		t.Fatalf("unexpected error code %q", body.Error.Code)
	}
}

func TestRequestIDHeader(t *testing.T) {
	api, _ := newTestAPI(t)
	rec := doJSON(t, api.Router(), http.MethodGet, "/health", "", nil)
	if rec.Header().Get("X-Request-Id") == "" {
		t.Fatal("X-Request-Id header should be present")
	}
}

func TestRoleForbidden(t *testing.T) {
	api, _ := newTestAPI(t)
	h := api.Router()
	registerHTTP(t, h, "cust-forbidden@example.com", "customer")
	token := loginHTTP(t, h, "cust-forbidden@example.com")

	// A customer cannot assign (admin-only).
	rec := doJSON(t, h, http.MethodPost, "/api/v1/assignments", token, map[string]any{
		"document_id": 1, "linguist_id": 1, "reviewer_id": 1, "due_at": "2030-01-01T00:00:00Z",
	})
	if rec.Code != http.StatusForbidden {
		t.Fatalf("want 403, got %d body=%s", rec.Code, rec.Body.String())
	}
}

func TestFullProjectFlowOverHTTP(t *testing.T) {
	api, _ := newTestAPI(t)
	h := api.Router()

	customer := registerHTTP(t, h, "http-cust@example.com", "customer")
	_ = registerHTTP(t, h, "http-admin@example.com", "admin")
	linguist := registerHTTP(t, h, "http-ling@example.com", "linguist")
	reviewer := registerHTTP(t, h, "http-rev@example.com", "reviewer")

	custToken := loginHTTP(t, h, "http-cust@example.com")
	adminToken := loginHTTP(t, h, "http-admin@example.com")
	lingToken := loginHTTP(t, h, "http-ling@example.com")
	revToken := loginHTTP(t, h, "http-rev@example.com")

	_ = customer

	// Create project.
	rec := doJSON(t, h, http.MethodPost, "/api/v1/projects", custToken, map[string]any{
		"title": "HTTP project", "source_lang": "en", "target_lang": "zh",
		"priority": "normal", "deadline": "2030-01-01T00:00:00Z",
		"documents": []map[string]any{{"filename": "a.txt", "content": "hello world"}},
	})
	if rec.Code != http.StatusCreated {
		t.Fatalf("create project: %d body=%s", rec.Code, rec.Body.String())
	}
	var proj struct {
		Project struct {
			ID int64 `json:"id"`
		} `json:"project"`
		Documents []struct {
			ID int64 `json:"id"`
		} `json:"documents"`
	}
	decodeBody(t, rec, &proj)

	// Submit.
	rec = doJSON(t, h, http.MethodPost, "/api/v1/projects/"+itoa(proj.Project.ID)+"/submit", custToken, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("submit: %d body=%s", rec.Code, rec.Body.String())
	}

	// Assign.
	rec = doJSON(t, h, http.MethodPost, "/api/v1/assignments", adminToken, map[string]any{
		"document_id": proj.Documents[0].ID, "linguist_id": linguist, "reviewer_id": reviewer,
		"due_at": "2030-01-02T00:00:00Z",
	})
	if rec.Code != http.StatusCreated {
		t.Fatalf("assign: %d body=%s", rec.Code, rec.Body.String())
	}
	var assignment struct {
		ID int64 `json:"id"`
	}
	decodeBody(t, rec, &assignment)

	// Claim.
	rec = doJSON(t, h, http.MethodPost, "/api/v1/assignments/"+itoa(assignment.ID)+"/claim", lingToken, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("claim: %d body=%s", rec.Code, rec.Body.String())
	}

	// Translate.
	rec = doJSON(t, h, http.MethodPost, "/api/v1/assignments/"+itoa(assignment.ID)+"/translate", lingToken, map[string]any{
		"content": "你好世界",
	})
	if rec.Code != http.StatusOK {
		t.Fatalf("translate: %d body=%s", rec.Code, rec.Body.String())
	}

	// Review (approve).
	rec = doJSON(t, h, http.MethodPost, "/api/v1/assignments/"+itoa(assignment.ID)+"/review", revToken, map[string]any{
		"verdict": "approve", "score": 5, "comment": "ok",
	})
	if rec.Code != http.StatusOK {
		t.Fatalf("review: %d body=%s", rec.Code, rec.Body.String())
	}
}

func TestLoginWrongPasswordHTTP(t *testing.T) {
	api, _ := newTestAPI(t)
	h := api.Router()
	registerHTTP(t, h, "wrong@example.com", "customer")
	rec := doJSON(t, h, http.MethodPost, "/api/v1/auth/login", "", map[string]any{
		"email": "wrong@example.com", "password": "bad",
	})
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("want 401, got %d", rec.Code)
	}
}

func itoa(n int64) string {
	return fmtInt(n)
}
