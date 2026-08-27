package service

import (
	"fmt"

	"github.com/11DingKing/linguaflow/internal/domain"
)

// requireAdmin ensures the actor is an administrator before exposing the full
// workload roster.
func requireAdmin(actor Actor) error {
	if domain.RoleRank(actor.Role) < domain.RoleRank(domain.RoleAdmin) {
		return fmt.Errorf("workload roster requires admin role: %v", domain.ErrPermission)
	}
	return nil
}
