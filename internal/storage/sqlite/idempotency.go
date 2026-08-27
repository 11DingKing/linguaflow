package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/11DingKing/linguaflow/internal/domain"
)

type idempotencyRepo struct {
	db dbtx
}

// Get returns the stored outcome for a key, or ErrNotFound when absent.
func (r *idempotencyRepo) Get(ctx context.Context, key string) (*domain.IdempotencyRecord, error) {
	var rec domain.IdempotencyRecord
	var createdAt, expiresAt dbTime
	err := r.db.QueryRowContext(ctx, `
		SELECT key, request_hash, response_body, status_code, created_at, expires_at
		FROM idempotency_keys WHERE key = ?`, key).
		Scan(&rec.Key, &rec.RequestHash, &rec.ResponseBody, &rec.StatusCode, &createdAt, &expiresAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	rec.CreatedAt = createdAt.Time()
	rec.ExpiresAt = expiresAt.Time()
	return &rec, nil
}

// Insert persists a new idempotency key. A duplicate key surfaces ErrConflict so
// the caller can distinguish "already in flight" from a fresh request.
func (r *idempotencyRepo) Insert(ctx context.Context, rec domain.IdempotencyRecord) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO idempotency_keys (key, request_hash, response_body, status_code, created_at, expires_at)
		VALUES (?, ?, ?, ?, ?, ?)`,
		rec.Key, rec.RequestHash, rec.ResponseBody, rec.StatusCode,
		formatTime(rec.CreatedAt), formatTime(rec.ExpiresAt),
	)
	return mapSQLError(err)
}

// Finalize records the final response for an in-flight key.
func (r *idempotencyRepo) Finalize(ctx context.Context, key, responseBody string, statusCode int) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE idempotency_keys SET response_body = ?, status_code = ? WHERE key = ?`,
		responseBody, statusCode, key,
	)
	return mapSQLError(err)
}

// DeleteExpired removes keys whose expiry has passed, returning how many rows
// were deleted.
func (r *idempotencyRepo) DeleteExpired(ctx context.Context, now time.Time) (int64, error) {
	res, err := r.db.ExecContext(ctx,
		`DELETE FROM idempotency_keys WHERE expires_at <= ?`, formatTime(now))
	if err != nil {
		return 0, mapSQLError(err)
	}
	return res.RowsAffected()
}
