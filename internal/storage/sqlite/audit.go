package sqlite

import (
	"context"
	"fmt"

	"github.com/11DingKing/linguaflow/internal/domain"
)

type auditRepo struct {
	db dbtx
}

const auditColumns = `id, actor_id, action, object_type, object_id, result, request_id, created_at`

func (r *auditRepo) Record(ctx context.Context, e *domain.AuditEvent) error {
	res, err := r.db.ExecContext(ctx, `
		INSERT INTO audit_events (actor_id, action, object_type, object_id, result, request_id, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)`,
		e.ActorID, string(e.Action), e.ObjectType, e.ObjectID, e.Result, e.RequestID,
		formatTime(e.CreatedAt),
	)
	if err != nil {
		return mapSQLError(err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return fmt.Errorf("sqlite: audit last insert id: %w", err)
	}
	e.ID = id
	return nil
}

func (r *auditRepo) List(ctx context.Context, actorID int64, limit int) ([]domain.AuditEvent, error) {
	if limit <= 0 || limit > 500 {
		limit = 50
	}
	query := `SELECT ` + auditColumns + ` FROM audit_events`
	args := []any{}
	if actorID != 0 {
		query += ` WHERE actor_id = ?`
		args = append(args, actorID)
	}
	query += ` ORDER BY id DESC LIMIT ?`
	args = append(args, limit)

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var events []domain.AuditEvent
	for rows.Next() {
		var e domain.AuditEvent
		var createdAt dbTime
		if err := rows.Scan(
			&e.ID, &e.ActorID, &e.Action, &e.ObjectType, &e.ObjectID, &e.Result,
			&e.RequestID, &createdAt,
		); err != nil {
			return nil, err
		}
		e.CreatedAt = createdAt.Time()
		events = append(events, e)
	}
	return events, rows.Err()
}
