package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/11DingKing/linguaflow/internal/domain"
)

type profileRepo struct {
	db dbtx
}

const profileColumns = `id, linguist_id, max_concurrent, active_load, completed_count, created_at, updated_at, version`

func scanProfile(scan func(dest ...any) error) (*domain.LinguistProfile, error) {
	var p domain.LinguistProfile
	var createdAt, updatedAt dbTime
	if err := scan(
		&p.ID, &p.LinguistID, &p.MaxConcurrent, &p.ActiveLoad, &p.CompletedCount,
		&createdAt, &updatedAt, &p.Version,
	); err != nil {
		return nil, err
	}
	p.CreatedAt = createdAt.Time()
	p.UpdatedAt = updatedAt.Time()
	return &p, nil
}

// GetOrCreate returns the linguist's profile, creating a default one if absent.
// The insert is tolerant of a concurrent create: a uniqueness conflict maps back
// to a re-read rather than surfacing an error.
func (r *profileRepo) GetOrCreate(ctx context.Context, linguistID int64) (*domain.LinguistProfile, error) {
	p, err := scanProfile(r.db.QueryRowContext(ctx,
		`SELECT `+profileColumns+` FROM linguist_profiles WHERE linguist_id = ?`, linguistID).Scan)
	if err == nil {
		return p, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}
	now := time.Now()
	if _, err := r.db.ExecContext(ctx, `
		INSERT INTO linguist_profiles (linguist_id, max_concurrent, active_load, completed_count, created_at, updated_at, version)
		VALUES (?, ?, 0, 0, ?, ?, 1)`,
		linguistID, domain.DefaultMaxConcurrent, formatTime(now), formatTime(now),
	); err != nil {
		if errors.Is(mapSQLError(err), domain.ErrConflict) {
			return scanProfile(r.db.QueryRowContext(ctx,
				`SELECT `+profileColumns+` FROM linguist_profiles WHERE linguist_id = ?`, linguistID).Scan)
		}
		return nil, mapSQLError(err)
	}
	return scanProfile(r.db.QueryRowContext(ctx,
		`SELECT `+profileColumns+` FROM linguist_profiles WHERE linguist_id = ?`, linguistID).Scan)
}

// AcquireSlot atomically increments the linguist's active load only while
// capacity remains. The WHERE clause is the concurrency control: two concurrent
// acquisitions cannot both succeed when only one slot is free.
func (r *profileRepo) AcquireSlot(ctx context.Context, linguistID int64) error {
	res, err := r.db.ExecContext(ctx, `
		UPDATE linguist_profiles
		SET active_load = active_load + 1, updated_at = ?, version = version + 1
		WHERE linguist_id = ? AND active_load < max_concurrent`,
		formatTime(time.Now()), linguistID,
	)
	if err != nil {
		return mapSQLError(err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return domain.ErrCapacityExceeded
	}
	return nil
}

// ReleaseSlot decrements active load, never dropping below zero.
func (r *profileRepo) ReleaseSlot(ctx context.Context, linguistID int64) error {
	res, err := r.db.ExecContext(ctx, `
		UPDATE linguist_profiles
		SET active_load = CASE WHEN active_load > 0 THEN active_load - 1 ELSE 0 END,
		    updated_at = ?, version = version + 1
		WHERE linguist_id = ?`,
		formatTime(time.Now()), linguistID,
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

// IncrementCompleted bumps the completed-work counter.
func (r *profileRepo) IncrementCompleted(ctx context.Context, linguistID int64) error {
	res, err := r.db.ExecContext(ctx, `
		UPDATE linguist_profiles
		SET completed_count = completed_count + 1, updated_at = ?, version = version + 1
		WHERE linguist_id = ?`,
		formatTime(time.Now()), linguistID,
	)
	if err != nil {
		return mapSQLError(err)
	}
	return requireOneRow(res, "increment completed")
}

func (r *profileRepo) Update(ctx context.Context, p *domain.LinguistProfile) error {
	res, err := r.db.ExecContext(ctx, `
		UPDATE linguist_profiles
		SET max_concurrent = ?, active_load = ?, completed_count = ?,
		    updated_at = ?, version = version + 1
		WHERE id = ? AND version = ?`,
		p.MaxConcurrent, p.ActiveLoad, p.CompletedCount,
		formatTime(time.Now()), p.ID, p.Version,
	)
	if err != nil {
		return mapSQLError(err)
	}
	return requireOneRow(res, "update profile")
}

// GetProfile is a read-only accessor used by the service layer for snapshots.
func (r *profileRepo) GetProfile(ctx context.Context, linguistID int64) (*domain.LinguistProfile, error) {
	p, err := scanProfile(r.db.QueryRowContext(ctx,
		`SELECT `+profileColumns+` FROM linguist_profiles WHERE linguist_id = ?`, linguistID).Scan)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.ErrNotFound
	}
	return p, err
}

// List returns every linguist profile ordered by linguist id.
func (r *profileRepo) List(ctx context.Context) ([]domain.LinguistProfile, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT `+profileColumns+` FROM linguist_profiles ORDER BY linguist_id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var profiles []domain.LinguistProfile
	for rows.Next() {
		p, err := scanProfile(rows.Scan)
		if err != nil {
			return nil, err
		}
		profiles = append(profiles, *p)
	}
	return profiles, rows.Err()
}
