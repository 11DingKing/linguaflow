package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/11DingKing/linguaflow/internal/domain"
	"github.com/11DingKing/linguaflow/internal/repository"
)

type jobRepo struct {
	db dbtx
}

const jobColumns = `id, job_key, kind, payload, status, attempts, max_attempts, next_run_at, last_error, created_at, updated_at, version`

func scanJob(scan func(dest ...any) error) (*domain.WorkerJob, error) {
	var j domain.WorkerJob
	var nextRunAt, createdAt, updatedAt dbTime
	if err := scan(
		&j.ID, &j.JobKey, &j.Kind, &j.Payload, &j.Status, &j.Attempts, &j.MaxAttempts,
		&nextRunAt, &j.LastError, &createdAt, &updatedAt, &j.Version,
	); err != nil {
		return nil, err
	}
	j.NextRunAt = nextRunAt.Time()
	j.CreatedAt = createdAt.Time()
	j.UpdatedAt = updatedAt.Time()
	return &j, nil
}

func (r *jobRepo) Enqueue(ctx context.Context, j *domain.WorkerJob) error {
	res, err := r.db.ExecContext(ctx, `
		INSERT INTO worker_jobs (job_key, kind, payload, status, attempts, max_attempts, next_run_at, last_error, created_at, updated_at, version)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		j.JobKey, string(j.Kind), j.Payload, string(j.Status), j.Attempts, j.MaxAttempts,
		formatTime(j.NextRunAt), j.LastError, formatTime(j.CreatedAt), formatTime(j.UpdatedAt), j.Version,
	)
	if err != nil {
		return mapSQLError(err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return fmt.Errorf("sqlite: job last insert id: %w", err)
	}
	j.ID = id
	return nil
}

func (r *jobRepo) GetByJobKey(ctx context.Context, jobKey string) (*domain.WorkerJob, error) {
	j, err := scanJob(r.db.QueryRowContext(ctx,
		`SELECT `+jobColumns+` FROM worker_jobs WHERE job_key = ?`, jobKey).Scan)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.ErrNotFound
	}
	return j, err
}

// Claim atomically transitions the oldest due pending job to running. The
// conditional UPDATE ensures only one worker claims a given job.
func (r *jobRepo) Claim(ctx context.Context, now time.Time) (*domain.WorkerJob, error) {
	row := r.db.QueryRowContext(ctx, `
		SELECT id FROM worker_jobs
		WHERE status = 'pending' AND next_run_at <= ?
		ORDER BY next_run_at ASC LIMIT 1`, formatTime(now))
	var id int64
	if err := row.Scan(&id); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	res, err := r.db.ExecContext(ctx, `
		UPDATE worker_jobs SET status = 'running', updated_at = ?, version = version + 1
		WHERE id = ? AND status = 'pending'`,
		formatTime(time.Now()), id,
	)
	if err != nil {
		return nil, mapSQLError(err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return nil, err
	}
	if n == 0 {
		return nil, domain.ErrNotFound
	}
	return r.getByID(ctx, id)
}

func (r *jobRepo) getByID(ctx context.Context, id int64) (*domain.WorkerJob, error) {
	j, err := scanJob(r.db.QueryRowContext(ctx,
		`SELECT `+jobColumns+` FROM worker_jobs WHERE id = ?`, id).Scan)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.ErrNotFound
	}
	return j, err
}

func (r *jobRepo) Succeed(ctx context.Context, id int64) error {
	res, err := r.db.ExecContext(ctx, `
		UPDATE worker_jobs SET status = 'succeeded', updated_at = ?, version = version + 1
		WHERE id = ?`, formatTime(time.Now()), id)
	if err != nil {
		return mapSQLError(err)
	}
	return requireOneRow(res, "succeed job")
}

func (r *jobRepo) Retry(ctx context.Context, id int64, attempts int, nextRunAt time.Time, lastErr string) error {
	res, err := r.db.ExecContext(ctx, `
		UPDATE worker_jobs SET status = 'pending', attempts = ?, next_run_at = ?,
		    last_error = ?, updated_at = ?, version = version + 1
		WHERE id = ?`, attempts, formatTime(nextRunAt), lastErr, formatTime(time.Now()), id)
	if err != nil {
		return mapSQLError(err)
	}
	return requireOneRow(res, "retry job")
}

func (r *jobRepo) MarkDead(ctx context.Context, id int64, lastErr string) error {
	res, err := r.db.ExecContext(ctx, `
		UPDATE worker_jobs SET status = 'dead', last_error = ?, updated_at = ?, version = version + 1
		WHERE id = ?`, lastErr, formatTime(time.Now()), id)
	if err != nil {
		return mapSQLError(err)
	}
	return requireOneRow(res, "mark dead job")
}

func (r *jobRepo) List(ctx context.Context, filter repository.JobFilter) ([]domain.WorkerJob, error) {
	var conditions []string
	var args []any
	if filter.Kind != "" {
		conditions = append(conditions, "kind = ?")
		args = append(args, string(filter.Kind))
	}
	if filter.Status != "" {
		conditions = append(conditions, "status = ?")
		args = append(args, string(filter.Status))
	}
	where := ""
	if len(conditions) > 0 {
		where = " WHERE " + strings.Join(conditions, " AND ")
	}
	limit := filter.Limit
	if limit <= 0 || limit > 500 {
		limit = 50
	}
	query := `SELECT ` + jobColumns + ` FROM worker_jobs` + where + ` ORDER BY id LIMIT ?`
	args = append(args, limit)

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var jobs []domain.WorkerJob
	for rows.Next() {
		j, err := scanJob(rows.Scan)
		if err != nil {
			return nil, err
		}
		jobs = append(jobs, *j)
	}
	return jobs, rows.Err()
}
