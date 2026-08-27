package domain

import "time"

// JobKind identifies the type of a background job.
type JobKind string

const (
	// JobRevokeExpiredSessions revokes sessions whose expiry has passed.
	JobRevokeExpiredSessions JobKind = "revoke_expired_sessions"
	// JobDeadlineWatch marks overdue assignments and notifies owners.
	JobDeadlineWatch JobKind = "deadline_watch"
	// JobFinalizeProject auto-completes a project when all assignments are
	// approved.
	JobFinalizeProject JobKind = "finalize_project"
)

// WorkerJob is a durable background job with retry and backoff bookkeeping.
// Payload is an opaque JSON document interpreted by the job handler.
type WorkerJob struct {
	ID          int64
	JobKey      string
	Kind        JobKind
	Payload     string
	Status      WorkerJobStatus
	Attempts    int
	MaxAttempts int
	NextRunAt   time.Time
	LastError   string
	CreatedAt   time.Time
	UpdatedAt   time.Time
	Version     int64
}

// Retryable reports whether the job may be retried after a failure.
func (j WorkerJob) Retryable() bool {
	return j.Attempts < j.MaxAttempts
}
