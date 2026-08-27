package sqlite

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/11DingKing/linguaflow/internal/domain"
	"github.com/11DingKing/linguaflow/internal/repository"
)

func seedUser(t *testing.T, s *Store, email, role string) *domain.User {
	t.Helper()
	now := time.Now().UTC()
	u := &domain.User{
		Email:        email,
		PasswordHash: "hash",
		DisplayName:  email,
		Role:         domain.Role(role),
		Status:       domain.UserStatusActive,
		CreatedAt:    now,
		UpdatedAt:    now,
		Version:      1,
	}
	if err := s.Users().Create(context.Background(), u); err != nil {
		t.Fatalf("seed user: %v", err)
	}
	return u
}

func TestUserCreateAndUniqueEmail(t *testing.T) {
	s := openTestDB(t)
	u := seedUser(t, s, "alice@example.com", "customer")

	got, err := s.Users().GetByEmail(context.Background(), "alice@example.com")
	if err != nil {
		t.Fatalf("GetByEmail: %v", err)
	}
	if got.ID != u.ID || got.Email != "alice@example.com" {
		t.Fatalf("unexpected user: %+v", got)
	}

	// Duplicate email must map to ErrConflict.
	dup := *u
	dup.ID = 0
	err = s.Users().Create(context.Background(), &dup)
	if !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("duplicate email: want ErrConflict, got %v", err)
	}
}

func TestUserNotFound(t *testing.T) {
	s := openTestDB(t)
	if _, err := s.Users().GetByEmail(context.Background(), "missing@example.com"); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("want ErrNotFound, got %v", err)
	}
	if _, err := s.Users().GetByID(context.Background(), 9999); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("want ErrNotFound, got %v", err)
	}
}

func TestUserOptimisticLock(t *testing.T) {
	s := openTestDB(t)
	u := seedUser(t, s, "lock@example.com", "customer")
	u.DisplayName = "Renamed"
	u.UpdatedAt = time.Now().UTC()
	if err := s.Users().Update(context.Background(), u); err != nil {
		t.Fatalf("first update: %v", err)
	}
	// A second update using the stale version must fail with a version conflict.
	u.Version = 1 // stale
	if err := s.Users().Update(context.Background(), u); !errors.Is(err, domain.ErrVersionConflict) {
		t.Fatalf("stale update: want ErrVersionConflict, got %v", err)
	}
}

func TestProjectTransitionAndList(t *testing.T) {
	s := openTestDB(t)
	customer := seedUser(t, s, "cust1@example.com", "customer")
	now := time.Now().UTC()
	p := &domain.Project{
		CustomerID: customer.ID, Title: "P1", SourceLang: "en", TargetLang: "zh",
		Status: domain.ProjectDraft, Priority: domain.PriorityNormal,
		Deadline: now.Add(24 * time.Hour), TotalWords: 10,
		CreatedAt: now, UpdatedAt: now, Version: 1,
	}
	if err := s.Projects().Create(context.Background(), p); err != nil {
		t.Fatalf("create project: %v", err)
	}
	if err := s.Projects().Transition(context.Background(), p.ID, domain.ProjectDraft, domain.ProjectSubmitted); err != nil {
		t.Fatalf("transition: %v", err)
	}
	got, err := s.Projects().GetByID(context.Background(), p.ID)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if got.Status != domain.ProjectSubmitted {
		t.Fatalf("status=%s want submitted", got.Status)
	}

	// A transition with a stale `from` status must fail (conditional update).
	if err := s.Projects().Transition(context.Background(), p.ID, domain.ProjectDraft, domain.ProjectInProgress); !errors.Is(err, domain.ErrVersionConflict) {
		t.Fatalf("stale transition: want ErrVersionConflict, got %v", err)
	}
}

func TestProjectPagination(t *testing.T) {
	s := openTestDB(t)
	customer := seedUser(t, s, "cust2@example.com", "customer")
	now := time.Now().UTC()
	for i := 0; i < 5; i++ {
		p := &domain.Project{
			CustomerID: customer.ID, Title: "P", SourceLang: "en", TargetLang: "zh",
			Status: domain.ProjectDraft, Priority: domain.PriorityNormal,
			Deadline: now.Add(time.Duration(i+1) * time.Hour), TotalWords: int64(i),
			CreatedAt: now, UpdatedAt: now, Version: 1,
		}
		if err := s.Projects().Create(context.Background(), p); err != nil {
			t.Fatalf("create %d: %v", i, err)
		}
	}
	projects, err := s.Projects().List(context.Background(), repository.ProjectFilter{Limit: 2, Offset: 1})
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(projects) != 2 {
		t.Fatalf("page size=%d want 2", len(projects))
	}
	count, err := s.Projects().Count(context.Background(), repository.ProjectFilter{})
	if err != nil {
		t.Fatalf("count: %v", err)
	}
	if count != 5 {
		t.Fatalf("count=%d want 5", count)
	}
}

func TestLinguistProfileAcquireRelease(t *testing.T) {
	s := openTestDB(t)
	linguist := seedUser(t, s, "ling1@example.com", "linguist")
	profile, err := s.LinguistProfiles().GetOrCreate(context.Background(), linguist.ID)
	if err != nil {
		t.Fatalf("get or create: %v", err)
	}
	if profile.MaxConcurrent != domain.DefaultMaxConcurrent {
		t.Fatalf("max=%d want %d", profile.MaxConcurrent, domain.DefaultMaxConcurrent)
	}
	// Exhaust capacity, then the next acquire must fail.
	for i := 0; i < domain.DefaultMaxConcurrent; i++ {
		if err := s.LinguistProfiles().AcquireSlot(context.Background(), linguist.ID); err != nil {
			t.Fatalf("acquire %d: %v", i, err)
		}
	}
	if err := s.LinguistProfiles().AcquireSlot(context.Background(), linguist.ID); !errors.Is(err, domain.ErrCapacityExceeded) {
		t.Fatalf("over-capacity acquire: want ErrCapacityExceeded, got %v", err)
	}
	if err := s.LinguistProfiles().ReleaseSlot(context.Background(), linguist.ID); err != nil {
		t.Fatalf("release: %v", err)
	}
	// After a release, one more acquire should succeed.
	if err := s.LinguistProfiles().AcquireSlot(context.Background(), linguist.ID); err != nil {
		t.Fatalf("acquire after release: %v", err)
	}
}

func TestSessionRevokeAndExpiry(t *testing.T) {
	s := openTestDB(t)
	user := seedUser(t, s, "sess@example.com", "customer")
	now := time.Now().UTC()
	sess := &domain.Session{
		UserID: user.ID, TokenHash: "tokhash1", ExpiresAt: now.Add(time.Hour),
		LastSeenAt: now, CreatedAt: now,
	}
	if err := s.Sessions().Create(context.Background(), sess); err != nil {
		t.Fatalf("create session: %v", err)
	}
	if err := s.Sessions().Revoke(context.Background(), sess.ID, now); err != nil {
		t.Fatalf("revoke: %v", err)
	}
	got, err := s.Sessions().GetByTokenHash(context.Background(), "tokhash1")
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if !got.Revoked() {
		t.Fatal("session should be revoked")
	}

	// Expired session cleanup.
	exp := &domain.Session{
		UserID: 1, TokenHash: "tokhash2", ExpiresAt: now.Add(-time.Hour),
		LastSeenAt: now, CreatedAt: now,
	}
	if err := s.Sessions().Create(context.Background(), exp); err != nil {
		t.Fatalf("create expired: %v", err)
	}
	n, err := s.Sessions().RevokeExpired(context.Background(), now)
	if err != nil {
		t.Fatalf("revoke expired: %v", err)
	}
	if n < 1 {
		t.Fatalf("revoke expired count=%d want >=1", n)
	}
}

func TestIdempotencyLifecycle(t *testing.T) {
	s := openTestDB(t)
	now := time.Now().UTC()
	rec := domain.IdempotencyRecord{
		Key: "key-1", RequestHash: "h1", CreatedAt: now, ExpiresAt: now.Add(time.Hour),
	}
	if err := s.Idempotency().Insert(context.Background(), rec); err != nil {
		t.Fatalf("insert: %v", err)
	}
	if err := s.Idempotency().Insert(context.Background(), rec); !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("duplicate insert: want ErrConflict, got %v", err)
	}
	got, err := s.Idempotency().Get(context.Background(), "key-1")
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if got.RequestHash != "h1" {
		t.Fatalf("request hash=%q", got.RequestHash)
	}
	if err := s.Idempotency().Finalize(context.Background(), "key-1", `{"ok":true}`, 201); err != nil {
		t.Fatalf("finalize: %v", err)
	}
	got, _ = s.Idempotency().Get(context.Background(), "key-1")
	if got.StatusCode != 201 || got.ResponseBody != `{"ok":true}` {
		t.Fatalf("finalized record: %+v", got)
	}
	if _, err := s.Idempotency().DeleteExpired(context.Background(), now.Add(2*time.Hour)); err != nil {
		t.Fatalf("delete expired: %v", err)
	}
}

func TestJobClaimRetryDead(t *testing.T) {
	s := openTestDB(t)
	now := time.Now().UTC()
	job := &domain.WorkerJob{
		JobKey: "job-1", Kind: domain.JobFinalizeProject, Payload: "1",
		Status: domain.JobPending, MaxAttempts: 2, NextRunAt: now,
		CreatedAt: now, UpdatedAt: now, Version: 1,
	}
	if err := s.Jobs().Enqueue(context.Background(), job); err != nil {
		t.Fatalf("enqueue: %v", err)
	}
	claimed, err := s.Jobs().Claim(context.Background(), now)
	if err != nil {
		t.Fatalf("claim: %v", err)
	}
	if claimed.Status != domain.JobRunning {
		t.Fatalf("claimed status=%s", claimed.Status)
	}
	// A second claim should find nothing.
	if _, err := s.Jobs().Claim(context.Background(), now); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("second claim: want ErrNotFound, got %v", err)
	}
	if err := s.Jobs().Retry(context.Background(), claimed.ID, 1, now.Add(time.Second), "boom"); err != nil {
		t.Fatalf("retry: %v", err)
	}
	if err := s.Jobs().MarkDead(context.Background(), claimed.ID, "fatal"); err != nil {
		t.Fatalf("mark dead: %v", err)
	}
}
