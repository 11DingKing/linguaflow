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

type assignmentRepo struct {
	db dbtx
}

const assignmentColumns = `id, project_id, document_id, linguist_id, reviewer_id, status, assigned_at, due_at, claimed_at, submitted_at, completed_at, created_at, updated_at, version`

func scanAssignment(scan func(dest ...any) error) (*domain.Assignment, error) {
	var a domain.Assignment
	var assignedAt, dueAt, createdAt, updatedAt dbTime
	var claimedAt, submittedAt, completedAt dbNullTime
	if err := scan(
		&a.ID, &a.ProjectID, &a.DocumentID, &a.LinguistID, &a.ReviewerID, &a.Status,
		&assignedAt, &dueAt, &claimedAt, &submittedAt, &completedAt,
		&createdAt, &updatedAt, &a.Version,
	); err != nil {
		return nil, err
	}
	a.AssignedAt = assignedAt.Time()
	a.DueAt = dueAt.Time()
	a.ClaimedAt = claimedAt.Time()
	a.SubmittedAt = submittedAt.Time()
	a.CompletedAt = completedAt.Time()
	a.CreatedAt = createdAt.Time()
	a.UpdatedAt = updatedAt.Time()
	return &a, nil
}

func (r *assignmentRepo) Create(ctx context.Context, a *domain.Assignment) error {
	res, err := r.db.ExecContext(ctx, `
		INSERT INTO assignments (project_id, document_id, linguist_id, reviewer_id, status, assigned_at, due_at, claimed_at, submitted_at, completed_at, created_at, updated_at, version)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		a.ProjectID, a.DocumentID, a.LinguistID, a.ReviewerID, string(a.Status),
		formatTime(a.AssignedAt), formatTime(a.DueAt), timePtr(a.ClaimedAt),
		timePtr(a.SubmittedAt), timePtr(a.CompletedAt),
		formatTime(a.CreatedAt), formatTime(a.UpdatedAt), a.Version,
	)
	if err != nil {
		return mapSQLError(err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return fmt.Errorf("sqlite: assignment last insert id: %w", err)
	}
	a.ID = id
	return nil
}

func (r *assignmentRepo) GetByID(ctx context.Context, id int64) (*domain.Assignment, error) {
	a, err := scanAssignment(r.db.QueryRowContext(ctx,
		`SELECT `+assignmentColumns+` FROM assignments WHERE id = ?`, id).Scan)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.ErrNotFound
	}
	return a, err
}

func (r *assignmentRepo) Update(ctx context.Context, a *domain.Assignment) error {
	res, err := r.db.ExecContext(ctx, `
		UPDATE assignments
		SET linguist_id = ?, reviewer_id = ?, due_at = ?, claimed_at = ?,
		    submitted_at = ?, completed_at = ?, updated_at = ?, version = version + 1
		WHERE id = ? AND version = ?`,
		a.LinguistID, a.ReviewerID, formatTime(a.DueAt), timePtr(a.ClaimedAt),
		timePtr(a.SubmittedAt), timePtr(a.CompletedAt),
		formatTime(a.UpdatedAt), a.ID, a.Version,
	)
	if err != nil {
		return mapSQLError(err)
	}
	return requireOneRow(res, "update assignment")
}

func (r *assignmentRepo) Transition(ctx context.Context, id int64, from, to domain.AssignmentStatus) error {
	res, err := r.db.ExecContext(ctx, `
		UPDATE assignments SET status = ?, updated_at = ?, version = version + 1
		WHERE id = ? AND status = ?`,
		string(to), formatTime(time.Now()), id, string(from),
	)
	if err != nil {
		return mapSQLError(err)
	}
	return requireOneRow(res, "transition assignment")
}

func (r *assignmentRepo) SetReviewer(ctx context.Context, id int64, reviewerID int64) error {
	res, err := r.db.ExecContext(ctx, `
		UPDATE assignments SET reviewer_id = ?, updated_at = ?, version = version + 1
		WHERE id = ?`,
		reviewerID, formatTime(time.Now()), id,
	)
	if err != nil {
		return mapSQLError(err)
	}
	return requireOneRow(res, "set reviewer")
}

func (r *assignmentRepo) List(ctx context.Context, filter repository.AssignmentFilter) ([]domain.Assignment, error) {
	var conditions []string
	var args []any
	if filter.LinguistID != 0 {
		conditions = append(conditions, "linguist_id = ?")
		args = append(args, filter.LinguistID)
	}
	if filter.ReviewerID != 0 {
		conditions = append(conditions, "reviewer_id = ?")
		args = append(args, filter.ReviewerID)
	}
	if filter.ProjectID != 0 {
		conditions = append(conditions, "project_id = ?")
		args = append(args, filter.ProjectID)
	}
	if filter.Status != "" {
		conditions = append(conditions, "status = ?")
		args = append(args, string(filter.Status))
	}
	where := ""
	if len(conditions) > 0 {
		where = " WHERE " + strings.Join(conditions, " AND ")
	}
	limit, offset := normalizePage(filter.Limit, filter.Offset)
	query := `SELECT ` + assignmentColumns + ` FROM assignments` + where +
		` ORDER BY id LIMIT ? OFFSET ?`
	args = append(args, limit, offset)

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var assignments []domain.Assignment
	for rows.Next() {
		a, err := scanAssignment(rows.Scan)
		if err != nil {
			return nil, err
		}
		assignments = append(assignments, *a)
	}
	return assignments, rows.Err()
}

func (r *assignmentRepo) ListByProject(ctx context.Context, projectID int64) ([]domain.Assignment, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT `+assignmentColumns+` FROM assignments WHERE project_id = ? ORDER BY id`,
		projectID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var assignments []domain.Assignment
	for rows.Next() {
		a, err := scanAssignment(rows.Scan)
		if err != nil {
			return nil, err
		}
		assignments = append(assignments, *a)
	}
	return assignments, rows.Err()
}

func (r *assignmentRepo) CountActiveByLinguist(ctx context.Context, linguistID int64) (int, error) {
	var count int
	if err := r.db.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM assignments
		WHERE linguist_id = ? AND status NOT IN ('approved', 'rejected')`,
		linguistID).Scan(&count); err != nil {
		return 0, err
	}
	return count, nil
}

// ListOverdue returns non-terminal assignments whose due instant has passed,
// ordered by due time, capped at limit.
func (r *assignmentRepo) ListOverdue(ctx context.Context, now time.Time, limit int) ([]domain.Assignment, error) {
	if limit <= 0 || limit > 500 {
		limit = 100
	}
	rows, err := r.db.QueryContext(queryContext(ctx), `
		SELECT `+assignmentColumns+` FROM assignments
		WHERE due_at <= ? AND status IN ('pending', 'claimed', 'submitted', 'in_review')
		ORDER BY due_at ASC LIMIT ?`, formatTime(now), limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var assignments []domain.Assignment
	for rows.Next() {
		a, err := scanAssignment(rows.Scan)
		if err != nil {
			return nil, err
		}
		assignments = append(assignments, *a)
	}
	return assignments, rows.Err()
}

func (r *assignmentRepo) CountByProjectStatus(ctx context.Context, projectID int64, status domain.AssignmentStatus) (int, error) {
	var count int
	if err := r.db.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM assignments WHERE project_id = ? AND status = ?`,
		projectID, string(status)).Scan(&count); err != nil {
		return 0, err
	}
	return count, nil
}
