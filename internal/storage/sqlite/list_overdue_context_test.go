package sqlite

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"
)

// TestListOverdueRespectsCancellation verifies that listing overdue assignments
// honours the caller's context and aborts with the cancellation error when the
// context is already cancelled.
func TestListOverdueRespectsCancellation(t *testing.T) {
	store, err := Open(filepath.Join(t.TempDir(), "ctx.db"))
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	defer store.Close()

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err = store.Assignments().ListOverdue(ctx, time.Now().UTC(), 10)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("ListOverdue must propagate context cancellation, got %v", err)
	}
}
