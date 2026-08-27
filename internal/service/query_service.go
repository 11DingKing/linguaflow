package service

import (
	"context"

	"github.com/11DingKing/linguaflow/internal/domain"
)

// Ready reports whether the service's dependencies (the database) are reachable.
// It backs the HTTP readiness probe.
func (s *Service) Ready(ctx context.Context) error {
	return s.store.Ping(ctx)
}

// GetUser returns a user by id, used by the HTTP layer to render account data
// after login and for the current-user endpoint.
func (s *Service) GetUser(ctx context.Context, id int64) (*domain.User, error) {
	return s.store.Users().GetByID(ctx, id)
}
