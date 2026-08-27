package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/11DingKing/linguaflow/internal/domain"
)

type sessionRepo struct {
	db dbtx
}

const sessionColumns = `id, user_id, token_hash, expires_at, revoked_at, last_seen_at, created_at, ip_address, user_agent`

func scanSession(scan func(dest ...any) error) (*domain.Session, error) {
	var s domain.Session
	var expiresAt, lastSeenAt, createdAt dbTime
	var revokedAt dbNullTime
	if err := scan(
		&s.ID, &s.UserID, &s.TokenHash, &expiresAt, &revokedAt, &lastSeenAt,
		&createdAt, &s.IPAddress, &s.UserAgent,
	); err != nil {
		return nil, err
	}
	s.ExpiresAt = expiresAt.Time()
	s.RevokedAt = revokedAt.Time()
	s.LastSeenAt = lastSeenAt.Time()
	s.CreatedAt = createdAt.Time()
	return &s, nil
}

func (r *sessionRepo) Create(ctx context.Context, s *domain.Session) error {
	res, err := r.db.ExecContext(ctx, `
		INSERT INTO sessions (user_id, token_hash, expires_at, revoked_at, last_seen_at, created_at, ip_address, user_agent)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		s.UserID, s.TokenHash, formatTime(s.ExpiresAt), timePtr(s.RevokedAt),
		formatTime(s.LastSeenAt), formatTime(s.CreatedAt), s.IPAddress, s.UserAgent,
	)
	if err != nil {
		return mapSQLError(err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return err
	}
	s.ID = id
	return nil
}

func (r *sessionRepo) GetByTokenHash(ctx context.Context, tokenHash string) (*domain.Session, error) {
	s, err := scanSession(r.db.QueryRowContext(ctx,
		`SELECT `+sessionColumns+` FROM sessions WHERE token_hash = ?`, tokenHash).Scan)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.ErrNotFound
	}
	return s, err
}

func (r *sessionRepo) Revoke(ctx context.Context, id int64, at time.Time) error {
	res, err := r.db.ExecContext(ctx,
		`UPDATE sessions SET revoked_at = ? WHERE id = ? AND revoked_at IS NULL`,
		formatTime(at), id,
	)
	if err != nil {
		return mapSQLError(err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (r *sessionRepo) RevokeExpired(ctx context.Context, now time.Time) (int64, error) {
	res, err := r.db.ExecContext(ctx,
		`UPDATE sessions SET revoked_at = ? WHERE revoked_at IS NULL AND expires_at <= ?`,
		formatTime(now), formatTime(now),
	)
	if err != nil {
		return 0, mapSQLError(err)
	}
	return res.RowsAffected()
}

func (r *sessionRepo) TouchLastSeen(ctx context.Context, id int64, at time.Time) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE sessions SET last_seen_at = ? WHERE id = ?`, formatTime(at), id)
	return mapSQLError(err)
}
