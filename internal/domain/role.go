// Package domain contains the core business model for LinguaFlow:
// entities, value objects, the state machine, and domain-level errors.
// It must not import HTTP or database packages.
package domain

import (
	"fmt"
	"strings"
)

// Role identifies a business role. Roles are ordered by privilege:
// a lower index implies fewer capabilities.
type Role string

const (
	// RoleCustomer submits projects and receives deliverables.
	RoleCustomer Role = "customer"
	// RoleLinguist claims and translates assigned documents.
	RoleLinguist Role = "linguist"
	// RoleReviewer reviews submitted translations and issues a verdict.
	RoleReviewer Role = "reviewer"
	// RoleAdmin is the project manager: assigns work and manages capacity.
	RoleAdmin Role = "admin"
)

// RoleRank returns a stable ordering of roles used for authorization checks.
// Roles are checked as "at least this rank".
func RoleRank(r Role) int {
	switch r {
	case RoleCustomer:
		return 1
	case RoleLinguist:
		return 2
	case RoleReviewer:
		return 3
	case RoleAdmin:
		return 4
	default:
		return 0
	}
}

// ParseRole converts a raw string into a Role, rejecting unknown values.
func ParseRole(raw string) (Role, error) {
	r := Role(strings.ToLower(strings.TrimSpace(raw)))
	switch r {
	case RoleCustomer, RoleLinguist, RoleReviewer, RoleAdmin:
		return r, nil
	default:
		return "", fmt.Errorf("%w: %q", ErrInvalidRole, raw)
	}
}

// Valid reports whether the role is a known role.
func (r Role) Valid() bool {
	switch r {
	case RoleCustomer, RoleLinguist, RoleReviewer, RoleAdmin:
		return true
	default:
		return false
	}
}

// String returns the canonical string form of the role.
func (r Role) String() string { return string(r) }
