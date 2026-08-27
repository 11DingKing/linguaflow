package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/11DingKing/linguaflow/internal/domain"
)

type userRepo struct {
	db dbtx
}

const userColumns = `id, email, password_hash, display_name, role, status, created_at, updated_at, version`

func scanUser(scan func(dest ...any) error) (*domain.User, error) {
	var u domain.User
	var createdAt, updatedAt dbTime
	if err := scan(
		&u.ID, &u.Email, &u.PasswordHash, &u.DisplayName, &u.Role,
		&u.Status, &createdAt, &updatedAt, &u.Version,
	); err != nil {
		return nil, err
	}
	u.CreatedAt = createdAt.Time()
	u.UpdatedAt = updatedAt.Time()
	return &u, nil
}

func (r *userRepo) Create(ctx context.Context, u *domain.User) error {
	res, err := r.db.ExecContext(ctx, `
		INSERT INTO users (email, password_hash, display_name, role, status, created_at, updated_at, version)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		u.Email, u.PasswordHash, u.DisplayName, string(u.Role), u.Status,
		formatTime(u.CreatedAt), formatTime(u.UpdatedAt), u.Version,
	)
	if err != nil {
		return mapSQLError(err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return fmt.Errorf("sqlite: user last insert id: %w", err)
	}
	u.ID = id
	return nil
}

func (r *userRepo) GetByID(ctx context.Context, id int64) (*domain.User, error) {
	u, err := scanUser(r.db.QueryRowContext(ctx,
		`SELECT `+userColumns+` FROM users WHERE id = ?`, id).Scan)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.ErrNotFound
	}
	return u, err
}

func (r *userRepo) GetByEmail(ctx context.Context, email string) (*domain.User, error) {
	u, err := scanUser(r.db.QueryRowContext(ctx,
		`SELECT `+userColumns+` FROM users WHERE email = ?`, email).Scan)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.ErrNotFound
	}
	return u, err
}

func (r *userRepo) Update(ctx context.Context, u *domain.User) error {
	res, err := r.db.ExecContext(ctx, `
		UPDATE users
		SET email = ?, password_hash = ?, display_name = ?, role = ?, status = ?,
		    updated_at = ?, version = version + 1
		WHERE id = ? AND version = ?`,
		u.Email, u.PasswordHash, u.DisplayName, string(u.Role), u.Status,
		formatTime(u.UpdatedAt), u.ID, u.Version,
	)
	if err != nil {
		return mapSQLError(err)
	}
	return requireOneRow(res, "update user")
}

// requireOneRow ensures exactly one row was affected by an UPDATE/DELETE,
// mapping a zero-row result to a version conflict so optimistic locking works.
func requireOneRow(res sql.Result, op string) error {
	n, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("sqlite: %s rows affected: %w", op, err)
	}
	if n == 0 {
		return domain.ErrVersionConflict
	}
	return nil
}
