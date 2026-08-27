package worker

import (
	"context"
	"errors"
	"log"
	"path/filepath"
	"strconv"
	"sync/atomic"
	"testing"
	"time"

	"github.com/11DingKing/linguaflow/internal/domain"
	"github.com/11DingKing/linguaflow/internal/repository"
	"github.com/11DingKing/linguaflow/internal/storage/sqlite"
)

func newTestRunner(t *testing.T) (*Runner, *sqlite.Store) {
	t.Helper()
	store, err := sqlite.Open(filepath.Join(t.TempDir(), "worker.db"))
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	t.Cleanup(func() { _ = store.Close() })
	logger := log.New(logWriter{t: t}, "", 0)
	return NewRunner(store, 10*time.Millisecond, logger), store
}

type logWriter struct{ t *testing.T }

func (w logWriter) Write(p []byte) (int, error) { w.t.Log(string(p)); return len(p), nil }

func enqueueJob(t *testing.T, store *sqlite.Store, kind domain.JobKind, payload string, maxAttempts int) int64 {
	t.Helper()
	now := time.Now().UTC()
	job := &domain.WorkerJob{
		JobKey: "test:" + string(kind) + ":" + payload, Kind: kind, Payload: payload,
		Status: domain.JobPending, MaxAttempts: maxAttempts, NextRunAt: now,
		CreatedAt: now, UpdatedAt: now, Version: 1,
	}
	if err := store.Jobs().Enqueue(context.Background(), job); err != nil {
		t.Fatalf("enqueue: %v", err)
	}
	return job.ID
}

func listJobs(t *testing.T, store *sqlite.Store) []domain.WorkerJob {
	t.Helper()
	jobs, err := store.Jobs().List(context.Background(), repository.JobFilter{})
	if err != nil {
		t.Fatalf("list jobs: %v", err)
	}
	return jobs
}

func TestWorkerSuccess(t *testing.T) {
	runner, store := newTestRunner(t)
	var calls int32
	runner.Register("probe", func(ctx context.Context, payload string) error {
		atomic.AddInt32(&calls, 1)
		return nil
	})
	enqueueJob(t, store, "probe", "1", 3)

	if err := runner.Cycle(context.Background()); err != nil {
		t.Fatalf("cycle: %v", err)
	}
	if atomic.LoadInt32(&calls) != 1 {
		t.Fatalf("handler calls=%d want 1", calls)
	}
	if listJobs(t, store)[0].Status != domain.JobSucceeded {
		t.Fatalf("job status=%s want succeeded", listJobs(t, store)[0].Status)
	}
}

func TestWorkerRetryThenSucceed(t *testing.T) {
	runner, store := newTestRunner(t)
	runner.baseBackoff = time.Millisecond
	runner.maxBackoff = time.Millisecond
	var calls int32
	runner.Register("flaky", func(ctx context.Context, payload string) error {
		if atomic.AddInt32(&calls, 1) < 3 {
			return errors.New("temporary failure")
		}
		return nil
	})
	enqueueJob(t, store, "flaky", "1", 5)

	for i := 0; i < 3; i++ {
		_ = runner.Cycle(context.Background())
		time.Sleep(5 * time.Millisecond)
	}
	if atomic.LoadInt32(&calls) != 3 {
		t.Fatalf("handler calls=%d want 3", calls)
	}
}

func TestWorkerPermanentFailureDead(t *testing.T) {
	runner, store := newTestRunner(t)
	runner.Register("fatal", func(ctx context.Context, payload string) error {
		return Permanent(errors.New("boom"))
	})
	enqueueJob(t, store, "fatal", "1", 3)

	if err := runner.Cycle(context.Background()); err != nil {
		t.Fatalf("cycle: %v", err)
	}
	if listJobs(t, store)[0].Status != domain.JobDead {
		t.Fatalf("job status=%s want dead", listJobs(t, store)[0].Status)
	}
}

func TestWorkerMaxAttemptsDead(t *testing.T) {
	runner, store := newTestRunner(t)
	runner.baseBackoff = time.Millisecond
	runner.maxBackoff = time.Millisecond
	runner.Register("always-fail", func(ctx context.Context, payload string) error {
		return errors.New("always fails")
	})
	enqueueJob(t, store, "always-fail", "1", 2)

	for i := 0; i < 3; i++ {
		_ = runner.Cycle(context.Background())
		time.Sleep(5 * time.Millisecond)
	}
	if listJobs(t, store)[0].Status != domain.JobDead {
		t.Fatalf("job status=%s want dead", listJobs(t, store)[0].Status)
	}
}

func TestWorkerContextCancellation(t *testing.T) {
	runner, store := newTestRunner(t)
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		runner.Run(ctx)
		close(done)
	}()
	time.Sleep(50 * time.Millisecond)
	cancel()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("runner did not stop after cancellation")
	}
	_ = store
}

func TestFinalizeProjectHandler(t *testing.T) {
	runner, store := newTestRunner(t)
	now := time.Now().UTC()

	user := &domain.User{
		Email: "c@e.com", PasswordHash: "h", DisplayName: "C",
		Role: domain.RoleCustomer, Status: domain.UserStatusActive,
		CreatedAt: now, UpdatedAt: now, Version: 1,
	}
	if err := store.Users().Create(context.Background(), user); err != nil {
		t.Fatalf("create user: %v", err)
	}
	project := &domain.Project{
		CustomerID: user.ID, Title: "P", SourceLang: "en", TargetLang: "zh",
		Status: domain.ProjectInReview, Priority: domain.PriorityNormal,
		Deadline: now.Add(72 * time.Hour), TotalWords: 10,
		CreatedAt: now, UpdatedAt: now, Version: 1,
	}
	if err := store.Projects().Create(context.Background(), project); err != nil {
		t.Fatalf("create project: %v", err)
	}
	doc := &domain.Document{
		ProjectID: project.ID, Filename: "a.txt", Content: "hello",
		WordCount: 1, ContentHash: "h", Status: domain.DocumentReviewed,
		CreatedAt: now, UpdatedAt: now, Version: 1,
	}
	if err := store.Documents().Create(context.Background(), doc); err != nil {
		t.Fatalf("create document: %v", err)
	}
	assignment := &domain.Assignment{
		ProjectID: project.ID, DocumentID: doc.ID, LinguistID: user.ID,
		ReviewerID: 0, Status: domain.AssignmentApproved,
		AssignedAt: now, DueAt: now.Add(48 * time.Hour),
		CreatedAt: now, UpdatedAt: now, Version: 1,
	}
	if err := store.Assignments().Create(context.Background(), assignment); err != nil {
		t.Fatalf("create assignment: %v", err)
	}

	if err := runner.handleFinalizeProject(context.Background(), strconv.FormatInt(project.ID, 10)); err != nil {
		t.Fatalf("finalize: %v", err)
	}
	got, err := store.Projects().GetByID(context.Background(), project.ID)
	if err != nil {
		t.Fatalf("get project: %v", err)
	}
	if got.Status != domain.ProjectCompleted {
		t.Fatalf("project status=%s want completed", got.Status)
	}
}

func TestDeadlineWatchRecordsOverdue(t *testing.T) {
	runner, store := newTestRunner(t)
	now := time.Now().UTC()
	user := &domain.User{
		Email: "d@e.com", PasswordHash: "h", DisplayName: "D",
		Role: domain.RoleLinguist, Status: domain.UserStatusActive,
		CreatedAt: now, UpdatedAt: now, Version: 1,
	}
	if err := store.Users().Create(context.Background(), user); err != nil {
		t.Fatalf("create user: %v", err)
	}
	project := &domain.Project{
		CustomerID: user.ID, Title: "P2", SourceLang: "en", TargetLang: "zh",
		Status: domain.ProjectInProgress, Priority: domain.PriorityNormal,
		Deadline: now.Add(72 * time.Hour), TotalWords: 1,
		CreatedAt: now, UpdatedAt: now, Version: 1,
	}
	if err := store.Projects().Create(context.Background(), project); err != nil {
		t.Fatalf("create project: %v", err)
	}
	doc := &domain.Document{
		ProjectID: project.ID, Filename: "x.txt", Content: "hi",
		WordCount: 1, ContentHash: "h", Status: domain.DocumentAssigned,
		CreatedAt: now, UpdatedAt: now, Version: 1,
	}
	if err := store.Documents().Create(context.Background(), doc); err != nil {
		t.Fatalf("create document: %v", err)
	}
	overdue := &domain.Assignment{
		ProjectID: project.ID, DocumentID: doc.ID, LinguistID: user.ID,
		ReviewerID: 0, Status: domain.AssignmentClaimed,
		AssignedAt: now.Add(-48 * time.Hour), DueAt: now.Add(-24 * time.Hour),
		CreatedAt: now, UpdatedAt: now, Version: 1,
	}
	if err := store.Assignments().Create(context.Background(), overdue); err != nil {
		t.Fatalf("create assignment: %v", err)
	}

	if err := runner.handleDeadlineWatch(context.Background(), ""); err != nil {
		t.Fatalf("deadline watch: %v", err)
	}
	events, err := store.Audits().List(context.Background(), 0, 10)
	if err != nil {
		t.Fatalf("list audits: %v", err)
	}
	found := false
	for _, e := range events {
		if e.Action == domain.AuditAssignmentOverdue && e.ObjectID == overdue.ID {
			found = true
		}
	}
	if !found {
		t.Fatal("expected an overdue audit event for the assignment")
	}
}
