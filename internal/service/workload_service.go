package service

import (
	"context"

	"github.com/11DingKing/linguaflow/internal/domain"
)

// WorkloadSnapshot is an alias for the domain snapshot type, re-exported so the
// HTTP layer only depends on the service package for this shape.
type WorkloadSnapshot = domain.WorkloadSnapshot

// ListWorkloads returns a capacity snapshot for every linguist that has a
// profile. Only admins may read the full roster.
func (s *Service) ListWorkloads(ctx context.Context, actor Actor) ([]WorkloadSnapshot, error) {
	if err := requireRole(actor, domain.RoleAdmin); err != nil {
		return nil, err
	}
	profiles, err := s.store.LinguistProfiles().List(ctx)
	if err != nil {
		return nil, err
	}
	snapshots := make([]WorkloadSnapshot, 0, len(profiles))
	for _, profile := range profiles {
		name := ""
		if user, err := s.store.Users().GetByID(ctx, profile.LinguistID); err == nil {
			name = user.DisplayName
		}
		snapshots = append(snapshots, domain.NewWorkloadSnapshot(profile, name))
	}
	return snapshots, nil
}

// SetMaxConcurrent updates a linguist's concurrency limit. Only admins may do
// so, and the new limit must not drop below the linguist's current active load.
func (s *Service) SetMaxConcurrent(ctx context.Context, actor Actor, linguistID int64, max int) (*domain.LinguistProfile, error) {
	if err := requireRole(actor, domain.RoleAdmin); err != nil {
		return nil, err
	}
	profile, err := s.store.LinguistProfiles().GetOrCreate(ctx, linguistID)
	if err != nil {
		return nil, err
	}
	if max <= 0 {
		return nil, domain.ErrInvalidInput
	}
	if profile.ActiveLoad > max {
		return nil, domain.ErrCapacityExceeded
	}
	profile.MaxConcurrent = max
	if err := s.store.LinguistProfiles().Update(ctx, profile); err != nil {
		return nil, err
	}
	return profile, nil
}
