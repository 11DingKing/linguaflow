package sqlite

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"github.com/11DingKing/linguaflow/internal/domain"
)

// TestForeignKeyViolationMapsToConflict verifies that a foreign-key violation
// surfaced from the database is classified as a conflict sentinel.
func TestForeignKeyViolationMapsToConflict(t *testing.T) {
	store, err := Open(filepath.Join(t.TempDir(), "fk.db"))
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	defer store.Close()

	now := time.Now().UTC()
	session := &domain.Session{
		UserID:     999999,
		TokenHash:  "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef",
		ExpiresAt:  now.Add(time.Hour),
		LastSeenAt: now,
		CreatedAt:  now,
	}
	err = store.Sessions().Create(context.Background(), session)
	if !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("foreign key violation should map to ErrConflict, got %v", err)
	}
}
