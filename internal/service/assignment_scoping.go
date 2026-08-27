package service

import (
	"github.com/11DingKing/linguaflow/internal/domain"
	"github.com/11DingKing/linguaflow/internal/repository"
)

// scopeAssignmentsFilter narrows an assignment filter to the caller's visible
// scope based on their role. Linguists see their own claims; reviewers see the
// submissions awaiting their verdict.
func scopeAssignmentsFilter(actor Actor, filter repository.AssignmentFilter) repository.AssignmentFilter {
	switch actor.Role {
	case domain.RoleLinguist:
		filter.LinguistID = actor.UserID
	case domain.RoleReviewer:
		filter.LinguistID = actor.UserID
	}
	return filter
}
