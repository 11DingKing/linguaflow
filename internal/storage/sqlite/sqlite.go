// Package sqlite implements the repository contracts declared in
// internal/repository on top of SQLite via the pure-Go modernc.org/sqlite
// driver. It opens a real database file, applies versioned migrations, and
// enforces foreign keys and WAL journaling.
package sqlite

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	_ "modernc.org/sqlite"

	"github.com/11DingKing/linguaflow/internal/repository"
)

// dbtx is the subset of database/sql shared by *sql.DB and *sql.Tx so that
// repository implementations work identically inside and outside transactions.
type dbtx interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

// Store is the SQLite-backed aggregate persistence boundary.
type Store struct {
	db *sql.DB
}

// Open opens (or creates) the SQLite database at path, configures foreign key
// enforcement, WAL journaling and a busy timeout, applies migrations, and
// verifies connectivity.
func Open(path string) (*Store, error) {
	dsn := fmt.Sprintf("file:%s?_pragma=foreign_keys(1)&_pragma=busy_timeout(10000)&_pragma=journal_mode(WAL)&_pragma=synchronous(NORMAL)", path)
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("sqlite: open: %w", err)
	}
	// WAL supports concurrent readers with a single writer; keep a modest pool
	// so reads are not fully serialized while the busy timeout absorbs writer
	// contention.
	db.SetMaxOpenConns(4)
	db.SetMaxIdleConns(4)
	db.SetConnMaxLifetime(0)

	s := &Store{db: db}
	if err := s.migrate(context.Background()); err != nil {
		_ = db.Close()
		return nil, err
	}
	if err := db.PingContext(context.Background()); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("sqlite: ping: %w", err)
	}
	return s, nil
}

// Close closes the underlying database.
func (s *Store) Close() error { return s.db.Close() }

// Ping verifies the database is reachable.
func (s *Store) Ping(ctx context.Context) error { return s.db.PingContext(ctx) }

// WithinTx runs fn inside a single transaction, committing on success and
// rolling back on any error. The repositories returned by tx share the
// transaction's connection.
func (s *Store) WithinTx(ctx context.Context, fn func(tx repository.Tx) error) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("sqlite: begin: %w", err)
	}
	defer func() { _ = tx.Rollback() }()
	if err := fn(&txStore{tx: tx}); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("sqlite: commit: %w", err)
	}
	return nil
}

// txStore binds the repository accessors to an in-flight transaction.
type txStore struct {
	tx *sql.Tx
}

func (t *txStore) Users() repository.UserRepository                  { return &userRepo{db: t.tx} }
func (t *txStore) Sessions() repository.SessionRepository            { return &sessionRepo{db: t.tx} }
func (t *txStore) Projects() repository.ProjectRepository            { return &projectRepo{db: t.tx} }
func (t *txStore) Documents() repository.DocumentRepository          { return &documentRepo{db: t.tx} }
func (t *txStore) Assignments() repository.AssignmentRepository      { return &assignmentRepo{db: t.tx} }
func (t *txStore) Translations() repository.TranslationRepository    { return &translationRepo{db: t.tx} }
func (t *txStore) Reviews() repository.ReviewRepository              { return &reviewRepo{db: t.tx} }
func (t *txStore) LinguistProfiles() repository.LinguistProfileRepository {
	return &profileRepo{db: t.tx}
}
func (t *txStore) Audits() repository.AuditRepository              { return &auditRepo{db: t.tx} }
func (t *txStore) Idempotency() repository.IdempotencyRepository   { return &idempotencyRepo{db: t.tx} }
func (t *txStore) Jobs() repository.JobRepository                  { return &jobRepo{db: t.tx} }

// Users returns the user repository bound to the store connection.
func (s *Store) Users() repository.UserRepository { return &userRepo{db: s.db} }

// Sessions returns the session repository bound to the store connection.
func (s *Store) Sessions() repository.SessionRepository { return &sessionRepo{db: s.db} }

// Projects returns the project repository bound to the store connection.
func (s *Store) Projects() repository.ProjectRepository { return &projectRepo{db: s.db} }

// Documents returns the document repository bound to the store connection.
func (s *Store) Documents() repository.DocumentRepository { return &documentRepo{db: s.db} }

// Assignments returns the assignment repository bound to the store connection.
func (s *Store) Assignments() repository.AssignmentRepository { return &assignmentRepo{db: s.db} }

// Translations returns the translation repository bound to the store connection.
func (s *Store) Translations() repository.TranslationRepository { return &translationRepo{db: s.db} }

// Reviews returns the review repository bound to the store connection.
func (s *Store) Reviews() repository.ReviewRepository { return &reviewRepo{db: s.db} }

// LinguistProfiles returns the profile repository bound to the store connection.
func (s *Store) LinguistProfiles() repository.LinguistProfileRepository { return &profileRepo{db: s.db} }

// Audits returns the audit repository bound to the store connection.
func (s *Store) Audits() repository.AuditRepository { return &auditRepo{db: s.db} }

// Idempotency returns the idempotency repository bound to the store connection.
func (s *Store) Idempotency() repository.IdempotencyRepository { return &idempotencyRepo{db: s.db} }

// Jobs returns the job repository bound to the store connection.
func (s *Store) Jobs() repository.JobRepository { return &jobRepo{db: s.db} }

// formatTime renders a timestamp as UTC RFC3339Nano for storage.
func formatTime(t time.Time) string { return t.UTC().Format(time.RFC3339Nano) }

// parseTime parses a stored UTC RFC3339Nano timestamp.
func parseTime(s string) (time.Time, error) {
	return time.Parse(time.RFC3339Nano, s)
}

// scanTime converts a nullable timestamp column into a *time.Time.
func scanTime(ns sql.NullString) (*time.Time, error) {
	if !ns.Valid {
		return nil, nil
	}
	t, err := parseTime(ns.String)
	if err != nil {
		return nil, err
	}
	return &t, nil
}

// timePtr renders a nullable timestamp for storage (NULL when nil).
func timePtr(t *time.Time) any {
	if t == nil {
		return nil
	}
	return formatTime(*t)
}
