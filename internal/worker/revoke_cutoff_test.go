package worker

import (
	"context"
	"testing"
	"time"

	"github.com/11DingKing/linguaflow/internal/domain"
)

// TestRevokeExpiredSessionsRevokesRecentlyExpired verifies that the expiry
// sweep revokes a session whose expiry has passed, using the current time as
// the cutoff.
func TestRevokeExpiredSessionsRevokesRecentlyExpired(t *testing.T) {
	runner, store := newTestRunner(t)
	now := time.Date(2026, 8, 27, 12, 0, 0, 0, time.UTC)
	runner.now = func() time.Time { return now }

	user := &domain.User{
		Email: "s@e.com", PasswordHash: "h", DisplayName: "S",
		Role: domain.RoleCustomer, Status: domain.UserStatusActive,
		CreatedAt: now, UpdatedAt: now, Version: 1,
	}
	if err := store.Users().Create(context.Background(), user); err != nil {
		t.Fatalf("create user: %v", err)
	}

	tokenHash := "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"
	session := &domain.Session{
		UserID: user.ID, TokenHash: tokenHash,
		ExpiresAt: now.Add(-10 * time.Minute),
		LastSeenAt: now, CreatedAt: now,
	}
	if err := store.Sessions().Create(context.Background(), session); err != nil {
		t.Fatalf("create session: %v", err)
	}

	if err := runner.handleRevokeExpiredSessions(context.Background(), ""); err != nil {
		t.Fatalf("revoke sweep: %v", err)
	}

	got, err := store.Sessions().GetByTokenHash(context.Background(), tokenHash)
	if err != nil {
		t.Fatalf("get session: %v", err)
	}
	if got.RevokedAt == nil {
		t.Fatalf("session that expired 10 minutes ago must be revoked by the sweep")
	}
}
