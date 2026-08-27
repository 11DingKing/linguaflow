package service_test

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/11DingKing/linguaflow/internal/domain"
	"github.com/11DingKing/linguaflow/internal/service"
	"github.com/11DingKing/linguaflow/internal/storage/sqlite"
)

// newTestService opens a fresh temp-file store and builds a service with a 1h
// token TTL.
func newTestService(t *testing.T) (*service.Service, *sqlite.Store) {
	t.Helper()
	store, err := sqlite.Open(filepath.Join(t.TempDir(), "svc.db"))
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	t.Cleanup(func() { _ = store.Close() })
	return service.New(store, time.Hour), store
}

// registerUser creates a user with a fixed password and returns it.
func registerUser(t *testing.T, svc *service.Service, email string, role domain.Role) *domain.User {
	t.Helper()
	user, err := svc.Register(context.Background(), service.RegisterInput{
		Email:       email,
		Password:    "password123",
		DisplayName: email,
		Role:        role,
		RequestID:   "test",
	})
	if err != nil {
		t.Fatalf("register %s: %v", email, err)
	}
	return user
}

// loginAs logs a user in and returns the raw session token.
func loginAs(t *testing.T, svc *service.Service, email string) string {
	t.Helper()
	_, raw, err := svc.Login(context.Background(), email, "password123", "127.0.0.1", "test-agent", "test")
	if err != nil {
		t.Fatalf("login %s: %v", email, err)
	}
	return raw
}

// actor returns a service.Actor for a user.
func actor(user *domain.User, sessionID int64) service.Actor {
	return service.Actor{UserID: user.ID, Role: user.Role, SessionID: sessionID, RequestID: "test"}
}
