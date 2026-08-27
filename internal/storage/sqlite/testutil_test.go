package sqlite

import (
	"path/filepath"
	"testing"
)

// openTestDB opens a fresh SQLite store backed by a temporary file.
func openTestDB(t *testing.T) *Store {
	t.Helper()
	store, err := Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("open test db: %v", err)
	}
	t.Cleanup(func() { _ = store.Close() })
	return store
}

// mustExec runs a raw statement against the store's connection and fails the
// test on error. It is used to seed and mutate rows directly in white-box tests.
func mustExec(t *testing.T, s *Store, query string, args ...any) {
	t.Helper()
	if _, err := s.db.ExecContext(t.Context(), query, args...); err != nil {
		t.Fatalf("exec %q: %v", query, err)
	}
}
