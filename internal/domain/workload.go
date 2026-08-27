package domain

import (
	"time"
)

// LinguistProfile tracks a linguist's concurrency capacity. The profile is the
// single source of truth for capacity accounting; assignments must take a
// capacity slot and release it on completion.
type LinguistProfile struct {
	ID              int64
	LinguistID      int64
	MaxConcurrent   int
	ActiveLoad      int
	CompletedCount  int64
	CreatedAt       time.Time
	UpdatedAt       time.Time
	Version         int64
}

// DefaultMaxConcurrent is the fallback capacity when a linguist has no explicit
// profile yet.
const DefaultMaxConcurrent = 3

// CapacityAvailable reports whether one more concurrent assignment fits.
func (p LinguistProfile) CapacityAvailable() bool {
	return p.ActiveLoad+1 <= p.MaxConcurrent
}

// Validate checks the profile invariants.
func (p LinguistProfile) Validate() error {
	if p.MaxConcurrent <= 0 {
		return errInvalid("max concurrent must be positive")
	}
	if p.ActiveLoad < 0 {
		return errInvalid("active load must not be negative")
	}
	if p.ActiveLoad > p.MaxConcurrent {
		return errInvalid("active load exceeds max concurrent")
	}
	return nil
}

// WorkloadSnapshot is a read-only view of a linguist's current capacity state,
// returned to admins when planning assignments.
type WorkloadSnapshot struct {
	LinguistID    int64
	DisplayName   string
	MaxConcurrent int
	ActiveLoad    int
	FreeSlots     int
}

// NewWorkloadSnapshot derives a snapshot from a profile and display name.
func NewWorkloadSnapshot(profile LinguistProfile, displayName string) WorkloadSnapshot {
	return WorkloadSnapshot{
		LinguistID:    profile.LinguistID,
		DisplayName:   displayName,
		MaxConcurrent: profile.MaxConcurrent,
		ActiveLoad:    profile.ActiveLoad,
		FreeSlots:     profile.MaxConcurrent - profile.ActiveLoad,
	}
}
