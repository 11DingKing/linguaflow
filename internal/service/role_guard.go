package service

import (
	"fmt"

	"github.com/11DingKing/linguaflow/internal/domain"
)

// enforceMinimumRole returns an error when the user's role rank is below the
// required minimum.
func enforceMinimumRole(user *domain.User, minimum domain.Role) error {
	if domain.RoleRank(user.Role) < domain.RoleRank(minimum) {
		return fmt.Errorf("user %d lacks role %s: %v", user.ID, minimum, domain.ErrInvalidInput)
	}
	return nil
}
