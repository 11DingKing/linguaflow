// Package service implements the business use cases for LinguaFlow. It depends
// on the repository interfaces and domain model only, never on HTTP or the
// concrete database implementation.
package service

import (
	"context"
	"time"

	"github.com/11DingKing/linguaflow/internal/domain"
	"github.com/11DingKing/linguaflow/internal/repository"
)

// Service is the application service boundary. It coordinates repositories,
// transactions, domain rules and audit recording.
type Service struct {
	store    repository.Store
	tokenTTL time.Duration
	now      func() time.Time
}

// New builds a Service with the given persistence boundary and session TTL.
func New(store repository.Store, tokenTTL time.Duration) *Service {
	return &Service{
		store:    store,
		tokenTTL: tokenTTL,
		now:      time.Now,
	}
}

// Now returns the service's clock, defaulting to time.Now when unset.
func (s *Service) Now() time.Time {
	if s.now == nil {
		return time.Now()
	}
	return s.now()
}

// recordAudit writes an audit event through the provided repository accessor.
// It is used both at the store level and inside transactions.
func (s *Service) recordAudit(
	ctx context.Context,
	audits repository.AuditRepository,
	actorID int64,
	action domain.AuditAction,
	objectType string,
	objectID int64,
	result string,
	requestID string,
) error {
	return audits.Record(ctx, &domain.AuditEvent{
		ActorID:    actorID,
		Action:     action,
		ObjectType: objectType,
		ObjectID:   objectID,
		Result:     result,
		RequestID:  requestID,
		CreatedAt:  s.Now().UTC(),
	})
}

// requireRole returns ErrPermission when the actor's role rank is below the
// required role. The actor must already be present in the context.
func requireRole(actor Actor, minimum domain.Role) error {
	if domain.RoleRank(actor.Role) < domain.RoleRank(minimum) {
		return domain.ErrPermission
	}
	return nil
}
