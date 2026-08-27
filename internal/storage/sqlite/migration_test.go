package sqlite

import (
	"path/filepath"
	"testing"
)

func TestMigrationCreatesSchema(t *testing.T) {
	s := openTestDB(t)
	// Every expected table must exist after Open.
	expected := []string{
		"users", "sessions", "projects", "project_documents", "assignments",
		"translations", "reviews", "audit_events", "idempotency_keys",
		"worker_jobs", "linguist_profiles", "schema_migrations",
	}
	for _, table := range expected {
		var count int
		if err := s.db.QueryRow(
			`SELECT COUNT(*) FROM sqlite_master WHERE type='table' AND name=?`, table,
		).Scan(&count); err != nil {
			t.Fatalf("query table %s: %v", table, err)
		}
		if count != 1 {
			t.Errorf("table %s not found", table)
		}
	}
}

func TestMigrationIdempotent(t *testing.T) {
	path := filepath.Join(t.TempDir(), "reopen.db")
	s1, err := Open(path)
	if err != nil {
		t.Fatalf("first open: %v", err)
	}
	_ = s1.Close()

	// Reopening the same file must not re-run migrations or error.
	s2, err := Open(path)
	if err != nil {
		t.Fatalf("second open: %v", err)
	}
	defer s2.Close()

	var version string
	if err := s2.db.QueryRow(`SELECT version FROM schema_migrations WHERE version='0001_init'`).Scan(&version); err != nil {
		t.Fatalf("migration record missing: %v", err)
	}
}

func TestSplitStatements(t *testing.T) {
	statements := splitStatements("CREATE TABLE a (x INTEGER);\n\nCREATE TABLE b (y TEXT);\n")
	if len(statements) != 2 {
		t.Fatalf("expected 2 statements, got %d: %#v", len(statements), statements)
	}
}

func TestRestartRecovery(t *testing.T) {
	path := filepath.Join(t.TempDir(), "recover.db")
	s1, err := Open(path)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	mustExec(t, s1,
		`INSERT INTO users (email, password_hash, display_name, role, status, created_at, updated_at, version)
		 VALUES ('u@example.com', 'h', 'U', 'customer', 'active', '2026-08-27T00:00:00Z', '2026-08-27T00:00:00Z', 1)`)
	_ = s1.Close()

	// Reopen and verify the persisted state survived the restart.
	s2, err := Open(path)
	if err != nil {
		t.Fatalf("reopen: %v", err)
	}
	defer s2.Close()

	var email string
	if err := s2.db.QueryRow(`SELECT email FROM users WHERE email='u@example.com'`).Scan(&email); err != nil {
		t.Fatalf("recovered state missing: %v", err)
	}
}
