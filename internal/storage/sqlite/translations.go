package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/11DingKing/linguaflow/internal/domain"
)

type translationRepo struct {
	db dbtx
}

const translationColumns = `id, assignment_id, linguist_id, content, status, submitted_at, created_at, updated_at, version`

func scanTranslation(scan func(dest ...any) error) (*domain.Translation, error) {
	var t domain.Translation
	var submittedAt dbNullTime
	var createdAt, updatedAt dbTime
	if err := scan(
		&t.ID, &t.AssignmentID, &t.LinguistID, &t.Content, &t.Status, &submittedAt,
		&createdAt, &updatedAt, &t.Version,
	); err != nil {
		return nil, err
	}
	t.SubmittedAt = submittedAt.Time()
	t.CreatedAt = createdAt.Time()
	t.UpdatedAt = updatedAt.Time()
	return &t, nil
}

func (r *translationRepo) Create(ctx context.Context, t *domain.Translation) error {
	res, err := r.db.ExecContext(ctx, `
		INSERT INTO translations (assignment_id, linguist_id, content, status, submitted_at, created_at, updated_at, version)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		t.AssignmentID, t.LinguistID, t.Content, string(t.Status), timePtr(t.SubmittedAt),
		formatTime(t.CreatedAt), formatTime(t.UpdatedAt), t.Version,
	)
	if err != nil {
		return mapSQLError(err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return fmt.Errorf("sqlite: translation last insert id: %w", err)
	}
	t.ID = id
	return nil
}

func (r *translationRepo) GetByAssignment(ctx context.Context, assignmentID int64) (*domain.Translation, error) {
	t, err := scanTranslation(r.db.QueryRowContext(ctx, `
		SELECT `+translationColumns+` FROM translations
		WHERE assignment_id = ? ORDER BY id DESC LIMIT 1`, assignmentID).Scan)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.ErrNotFound
	}
	return t, err
}

func (r *translationRepo) Update(ctx context.Context, t *domain.Translation) error {
	res, err := r.db.ExecContext(ctx, `
		UPDATE translations
		SET content = ?, status = ?, submitted_at = ?, updated_at = ?, version = version + 1
		WHERE id = ? AND version = ?`,
		t.Content, string(t.Status), timePtr(t.SubmittedAt),
		formatTime(time.Now()), t.ID, t.Version,
	)
	if err != nil {
		return mapSQLError(err)
	}
	return requireOneRow(res, "update translation")
}

type reviewRepo struct {
	db dbtx
}

const reviewColumns = `id, assignment_id, reviewer_id, verdict, score, comment, created_at, updated_at, version`

func scanReview(scan func(dest ...any) error) (*domain.Review, error) {
	var rv domain.Review
	var createdAt, updatedAt dbTime
	if err := scan(
		&rv.ID, &rv.AssignmentID, &rv.ReviewerID, &rv.Verdict, &rv.Score, &rv.Comment,
		&createdAt, &updatedAt, &rv.Version,
	); err != nil {
		return nil, err
	}
	rv.CreatedAt = createdAt.Time()
	rv.UpdatedAt = updatedAt.Time()
	return &rv, nil
}

func (r *reviewRepo) Create(ctx context.Context, rv *domain.Review) error {
	res, err := r.db.ExecContext(ctx, `
		INSERT INTO reviews (assignment_id, reviewer_id, verdict, score, comment, created_at, updated_at, version)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		rv.AssignmentID, rv.ReviewerID, string(rv.Verdict), rv.Score, rv.Comment,
		formatTime(rv.CreatedAt), formatTime(rv.UpdatedAt), rv.Version,
	)
	if err != nil {
		return mapSQLError(err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return fmt.Errorf("sqlite: review last insert id: %w", err)
	}
	rv.ID = id
	return nil
}

func (r *reviewRepo) GetByAssignment(ctx context.Context, assignmentID int64) (*domain.Review, error) {
	rv, err := scanReview(r.db.QueryRowContext(ctx,
		`SELECT `+reviewColumns+` FROM reviews WHERE assignment_id = ?`, assignmentID).Scan)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.ErrNotFound
	}
	return rv, err
}

func (r *reviewRepo) Update(ctx context.Context, rv *domain.Review) error {
	res, err := r.db.ExecContext(ctx, `
		UPDATE reviews
		SET verdict = ?, score = ?, comment = ?, updated_at = ?, version = version + 1
		WHERE id = ? AND version = ?`,
		string(rv.Verdict), rv.Score, rv.Comment, formatTime(time.Now()), rv.ID, rv.Version,
	)
	if err != nil {
		return mapSQLError(err)
	}
	return requireOneRow(res, "update review")
}
