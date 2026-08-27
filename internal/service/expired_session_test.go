package service_test

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"github.com/11DingKing/linguaflow/internal/auth"
	"github.com/11DingKing/linguaflow/internal/domain"
	"github.com/11DingKing/linguaflow/internal/service"
	"github.com/11DingKing/linguaflow/internal/storage/sqlite"
)

// TestAuthenticateExpiredSessionReturnsExpiredSentinel verifies that an expired
// session is rejected with the dedicated expired sentinel.
func TestAuthenticateExpiredSessionReturnsExpiredSentinel(t *testing.T) {
	store, err := sqlite.Open(filepath.Join(t.TempDir(), "svc.db"))
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	defer store.Close()
	svc := service.New(store, time.Hour)
	ctx := context.Background()

	user, err := svc.Register(ctx, service.RegisterInput{
		Email: "cust@example.com", Password: "password123", DisplayName: "Cust", Role: domain.RoleCustomer,
	})
	if err != nil {
		t.Fatalf("register user: %v", err)
	}

	raw := "raw-token-value-123"
	now := time.Now().UTC()
	session := &domain.Session{
		UserID:     user.ID,
		TokenHash:  auth.HashToken(raw),
		ExpiresAt:  now.Add(-time.Hour),
		LastSeenAt: now,
		CreatedAt:  now,
	}
	if err := store.Sessions().Create(ctx, session); err != nil {
		t.Fatalf("create session: %v", err)
	}

	_, _, err = svc.Authenticate(ctx, raw)
	if !errors.Is(err, domain.ErrExpired) {
		t.Fatalf("expired session should return ErrExpired, got %v", err)
	}
}
