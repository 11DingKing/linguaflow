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

type projectRepo struct {
	db dbtx
}

const projectColumns = `id, customer_id, title, source_lang, target_lang, status, priority, deadline, total_words, created_at, updated_at, version`

func scanProject(scan func(dest ...any) error) (*domain.Project, error) {
	var p domain.Project
	var deadline, createdAt, updatedAt dbTime
	if err := scan(
		&p.ID, &p.CustomerID, &p.Title, &p.SourceLang, &p.TargetLang, &p.Status,
		&p.Priority, &deadline, &p.TotalWords, &createdAt, &updatedAt, &p.Version,
	); err != nil {
		return nil, err
	}
	p.Deadline = deadline.Time()
	p.CreatedAt = createdAt.Time()
	p.UpdatedAt = updatedAt.Time()
	return &p, nil
}

func (r *projectRepo) Create(ctx context.Context, p *domain.Project) error {
	res, err := r.db.ExecContext(ctx, `
		INSERT INTO projects (customer_id, title, source_lang, target_lang, status, priority, deadline, total_words, created_at, updated_at, version)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		p.CustomerID, p.Title, p.SourceLang, p.TargetLang, string(p.Status),
		p.Priority, formatTime(p.Deadline), p.TotalWords,
		formatTime(p.CreatedAt), formatTime(p.UpdatedAt), p.Version,
	)
	if err != nil {
		return mapSQLError(err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return fmt.Errorf("sqlite: project last insert id: %w", err)
	}
	p.ID = id
	return nil
}

func (r *projectRepo) GetByID(ctx context.Context, id int64) (*domain.Project, error) {
	p, err := scanProject(r.db.QueryRowContext(ctx,
		`SELECT `+projectColumns+` FROM projects WHERE id = ?`, id).Scan)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.ErrNotFound
	}
	return p, err
}

func (r *projectRepo) Update(ctx context.Context, p *domain.Project) error {
	res, err := r.db.ExecContext(ctx, `
		UPDATE projects
		SET title = ?, source_lang = ?, target_lang = ?, priority = ?, deadline = ?,
		    total_words = ?, updated_at = ?, version = version + 1
		WHERE id = ? AND version = ?`,
		p.Title, p.SourceLang, p.TargetLang, p.Priority, formatTime(p.Deadline),
		p.TotalWords, formatTime(p.UpdatedAt), p.ID, p.Version,
	)
	if err != nil {
		return mapSQLError(err)
	}
	return requireOneRow(res, "update project")
}

func (r *projectRepo) Transition(ctx context.Context, id int64, from, to domain.ProjectStatus) error {
	res, err := r.db.ExecContext(ctx, `
		UPDATE projects SET status = ?, updated_at = ?, version = version + 1
		WHERE id = ? AND status = ?`,
		string(to), formatTime(time.Now()), id, string(from),
	)
	if err != nil {
		return mapSQLError(err)
	}
	return requireOneRow(res, "transition project")
}

func (r *projectRepo) List(ctx context.Context, filter repository.ProjectFilter) ([]domain.Project, error) {
	var conditions []string
	var args []any
	if filter.CustomerID != 0 {
		conditions = append(conditions, "customer_id = ?")
		args = append(args, filter.CustomerID)
	}
	if filter.Status != "" {
		conditions = append(conditions, "status = ?")
		args = append(args, string(filter.Status))
	}
	where := ""
	if len(conditions) > 0 {
		where = " WHERE " + strings.Join(conditions, " AND ")
	}
	order := "created_at DESC"
	if filter.SortBy != "" {
		col := "created_at"
		switch filter.SortBy {
		case "deadline":
			col = "deadline"
		case "priority":
			col = "priority"
		case "title":
			col = "title"
		}
		dir := "ASC"
		if filter.SortDesc {
			dir = "DESC"
		}
		order = col + " " + dir
	}
	limit, offset := normalizePage(filter.Limit, filter.Offset)
	query := `SELECT ` + projectColumns + ` FROM projects` + where +
		` ORDER BY ` + order + ` LIMIT ? OFFSET ?`
	args = append(args, limit, offset)

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var projects []domain.Project
	for rows.Next() {
		p, err := scanProject(rows.Scan)
		if err != nil {
			return nil, err
		}
		projects = append(projects, *p)
	}
	return projects, rows.Err()
}

func (r *projectRepo) Count(ctx context.Context, filter repository.ProjectFilter) (int64, error) {
	var conditions []string
	var args []any
	if filter.CustomerID != 0 {
		conditions = append(conditions, "customer_id = ?")
		args = append(args, filter.CustomerID)
	}
	if filter.Status != "" {
		conditions = append(conditions, "status = ?")
		args = append(args, string(filter.Status))
	}
	where := ""
	if len(conditions) > 0 {
		where = " WHERE " + strings.Join(conditions, " AND ")
	}
	var count int64
	if err := r.db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM projects`+where, args...).Scan(&count); err != nil {
		return 0, err
	}
	return count, nil
}

type documentRepo struct {
	db dbtx
}

const documentColumns = `id, project_id, filename, content, word_count, content_hash, status, created_at, updated_at, version`

func scanDocument(scan func(dest ...any) error) (*domain.Document, error) {
	var d domain.Document
	var createdAt, updatedAt dbTime
	if err := scan(
		&d.ID, &d.ProjectID, &d.Filename, &d.Content, &d.WordCount, &d.ContentHash,
		&d.Status, &createdAt, &updatedAt, &d.Version,
	); err != nil {
		return nil, err
	}
	d.CreatedAt = createdAt.Time()
	d.UpdatedAt = updatedAt.Time()
	return &d, nil
}

func (r *documentRepo) Create(ctx context.Context, d *domain.Document) error {
	res, err := r.db.ExecContext(ctx, `
		INSERT INTO project_documents (project_id, filename, content, word_count, content_hash, status, created_at, updated_at, version)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		d.ProjectID, d.Filename, d.Content, d.WordCount, d.ContentHash,
		string(d.Status), formatTime(d.CreatedAt), formatTime(d.UpdatedAt), d.Version,
	)
	if err != nil {
		return mapSQLError(err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return fmt.Errorf("sqlite: document last insert id: %w", err)
	}
	d.ID = id
	return nil
}

func (r *documentRepo) GetByID(ctx context.Context, id int64) (*domain.Document, error) {
	d, err := scanDocument(r.db.QueryRowContext(ctx,
		`SELECT `+documentColumns+` FROM project_documents WHERE id = ?`, id).Scan)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.ErrNotFound
	}
	return d, err
}

func (r *documentRepo) ListByProject(ctx context.Context, projectID int64) ([]domain.Document, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT `+documentColumns+` FROM project_documents WHERE project_id = ? ORDER BY id`,
		projectID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var documents []domain.Document
	for rows.Next() {
		d, err := scanDocument(rows.Scan)
		if err != nil {
			return nil, err
		}
		documents = append(documents, *d)
	}
	return documents, rows.Err()
}

func (r *documentRepo) Update(ctx context.Context, d *domain.Document) error {
	res, err := r.db.ExecContext(ctx, `
		UPDATE project_documents
		SET filename = ?, content = ?, word_count = ?, content_hash = ?, status = ?,
		    updated_at = ?, version = version + 1
		WHERE id = ? AND version = ?`,
		d.Filename, d.Content, d.WordCount, d.ContentHash, string(d.Status),
		formatTime(d.UpdatedAt), d.ID, d.Version,
	)
	if err != nil {
		return mapSQLError(err)
	}
	return requireOneRow(res, "update document")
}

func (r *documentRepo) Transition(ctx context.Context, id int64, from, to domain.DocumentStatus) error {
	res, err := r.db.ExecContext(ctx, `
		UPDATE project_documents SET status = ?, updated_at = ?, version = version + 1
		WHERE id = ? AND status = ?`,
		string(to), formatTime(time.Now()), id, string(from),
	)
	if err != nil {
		return mapSQLError(err)
	}
	return requireOneRow(res, "transition document")
}

// normalizePage bounds pagination parameters to sane defaults.
func normalizePage(limit, offset int) (int, int) {
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	if offset < 0 {
		offset = 0
	}
	return limit, offset
}
