// Package worker implements a background job runner for LinguaFlow. It runs a
// periodic sweep and drains a durable job queue with retry, exponential backoff,
// permanent-failure detection and graceful cancellation.
package worker

import (
	"context"
	"errors"
	"log"
	"strconv"
	"time"

	"github.com/11DingKing/linguaflow/internal/domain"
	"github.com/11DingKing/linguaflow/internal/repository"
)

// PermanentError marks a job failure that must not be retried: the job will be
// moved straight to the dead state.
type PermanentError struct {
	Err error
}

func (e *PermanentError) Error() string { return e.Err.Error() }
func (e *PermanentError) Unwrap() error { return e.Err }

// Permanent wraps an error as non-retryable.
func Permanent(err error) error { return &PermanentError{Err: err} }

// HandlerFunc processes a single job given its payload.
type HandlerFunc func(ctx context.Context, payload string) error

// Runner executes background work on a fixed interval. It supports cancellation
// via the context passed to Run and graceful stop via Stop.
type Runner struct {
	store       repository.Store
	handlers    map[domain.JobKind]HandlerFunc
	interval    time.Duration
	baseBackoff time.Duration
	maxBackoff  time.Duration
	logger      *log.Logger
	now         func() time.Time
}

// NewRunner builds a Runner with the built-in job handlers registered.
func NewRunner(store repository.Store, interval time.Duration, logger *log.Logger) *Runner {
	r := &Runner{
		store:       store,
		handlers:    map[domain.JobKind]HandlerFunc{},
		interval:    interval,
		baseBackoff: 500 * time.Millisecond,
		maxBackoff:  30 * time.Second,
		logger:      logger,
		now:         time.Now,
	}
	r.Register(domain.JobRevokeExpiredSessions, r.handleRevokeExpiredSessions)
	r.Register(domain.JobDeadlineWatch, r.handleDeadlineWatch)
	r.Register(domain.JobFinalizeProject, r.handleFinalizeProject)
	return r
}

// Register binds a handler for a job kind. It is also used by tests to inject
// failing handlers that exercise retry and dead-letter behavior.
func (r *Runner) Register(kind domain.JobKind, handler HandlerFunc) {
	r.handlers[kind] = handler
}

// Run blocks until ctx is cancelled, running a cycle on every interval. It is
// the server's background loop and must be launched in its own goroutine.
func (r *Runner) Run(ctx context.Context) {
	ticker := time.NewTicker(r.interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			r.logger.Println("worker: stopped")
			return
		case <-ticker.C:
			if err := r.Cycle(ctx); err != nil && ctx.Err() == nil {
				r.logger.Printf("worker: cycle error: %v", err)
			}
		}
	}
}

// Cycle runs one iteration: the periodic sweeps and then the job queue.
func (r *Runner) Cycle(ctx context.Context) error {
	if err := r.handleRevokeExpiredSessions(ctx, ""); err != nil {
		r.logger.Printf("worker: revoke sweep: %v", err)
	}
	if err := r.handleDeadlineWatch(ctx, ""); err != nil {
		r.logger.Printf("worker: deadline sweep: %v", err)
	}
	return r.processJobs(ctx)
}

// processJobs drains due jobs one at a time until none remain.
func (r *Runner) processJobs(ctx context.Context) error {
	for {
		job, err := r.store.Jobs().Claim(ctx, r.now().UTC())
		if errors.Is(err, domain.ErrNotFound) {
			return nil
		}
		if err != nil {
			return err
		}
		r.executeJob(ctx, job)
	}
}

// executeJob runs one claimed job and records its outcome: success, retry with
// backoff, or dead-letter.
func (r *Runner) executeJob(ctx context.Context, job *domain.WorkerJob) {
	handler := r.handlers[job.Kind]
	if handler == nil {
		_ = r.store.Jobs().MarkDead(ctx, job.ID, "unknown job kind: "+string(job.Kind))
		return
	}
	err := handler(ctx, job.Payload)
	if err == nil {
		if err := r.store.Jobs().Succeed(ctx, job.ID); err != nil {
			r.logger.Printf("worker: succeed job %d: %v", job.ID, err)
		}
		return
	}

	var permanent *PermanentError
	attempts := job.Attempts + 1
	if errors.As(err, &permanent) || attempts >= job.MaxAttempts {
		if err := r.store.Jobs().MarkDead(ctx, job.ID, err.Error()); err != nil {
			r.logger.Printf("worker: dead job %d: %v", job.ID, err)
		}
		return
	}
	next := r.now().UTC().Add(r.backoff(attempts))
	if err := r.store.Jobs().Retry(ctx, job.ID, attempts, next, err.Error()); err != nil {
		r.logger.Printf("worker: retry job %d: %v", job.ID, err)
	}
}

// backoff returns an exponential backoff delay capped at maxBackoff.
func (r *Runner) backoff(attempt int) time.Duration {
	delay := r.baseBackoff
	for i := 1; i < attempt; i++ {
		delay *= 2
		if delay >= r.maxBackoff {
			return r.maxBackoff
		}
	}
	return delay
}

// handleRevokeExpiredSessions revokes sessions whose expiry has passed.
func (r *Runner) handleRevokeExpiredSessions(ctx context.Context, _ string) error {
	_, err := r.store.Sessions().RevokeExpired(ctx, revokeCutoff(r.now().UTC()))
	return err
}

// handleDeadlineWatch records audit events for assignments that are past due
// and not yet terminal, so operations can surface stale work.
func (r *Runner) handleDeadlineWatch(ctx context.Context, _ string) error {
	now := r.now().UTC()
	overdue, err := r.store.Assignments().ListOverdue(ctx, now, 100)
	if err != nil {
		return err
	}
	for _, assignment := range overdue {
		if err := r.store.Audits().Record(ctx, &domain.AuditEvent{
			Action:     domain.AuditAssignmentOverdue,
			ObjectType: "assignment",
			ObjectID:   assignment.ID,
			Result:     "overdue",
			RequestID:  "worker.deadline_watch",
			CreatedAt:  now,
		}); err != nil {
			return err
		}
	}
	return nil
}

// handleFinalizeProject transitions a project to completed when every one of
// its assignments is approved. It is idempotent: a project already completed,
// cancelled, or not yet fully approved is left unchanged.
func (r *Runner) handleFinalizeProject(ctx context.Context, payload string) error {
	projectID, err := strconv.ParseInt(payload, 10, 64)
	if err != nil {
		return Permanent(err)
	}
	project, err := r.store.Projects().GetByID(ctx, projectID)
	if err != nil {
		return err
	}
	if project.Status != domain.ProjectInReview {
		return nil
	}
	assignments, err := r.store.Assignments().ListByProject(ctx, projectID)
	if err != nil {
		return err
	}
	approved, err := r.store.Assignments().CountByProjectStatus(ctx, projectID, domain.AssignmentApproved)
	if err != nil {
		return err
	}
	if len(assignments) == 0 || approved != len(assignments) {
		return nil
	}
	if err := r.store.Projects().Transition(ctx, projectID, domain.ProjectInReview, domain.ProjectCompleted); err != nil {
		return err
	}
	return r.store.Audits().Record(ctx, &domain.AuditEvent{
		Action:     domain.AuditProjectFinalized,
		ObjectType: "project",
		ObjectID:   projectID,
		Result:     "completed",
		RequestID:  "worker.finalize_project",
		CreatedAt:  r.now().UTC(),
	})
}
