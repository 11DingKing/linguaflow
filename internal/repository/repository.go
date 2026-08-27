// Package repository declares the persistence contracts used by the service
// layer. Implementations live in internal/storage/sqlite. The service layer
// depends only on these interfaces, keeping the concrete database behind a
// seam that can be swapped and tested in isolation.
package repository

import (
	"context"
	"time"

	"github.com/11DingKing/linguaflow/internal/domain"
)

// Accessors exposes the per-aggregate repositories. It is implemented both by
// the top-level Store and by the transaction-scoped Tx.
type Accessors interface {
	Users() UserRepository
	Sessions() SessionRepository
	Projects() ProjectRepository
	Documents() DocumentRepository
	Assignments() AssignmentRepository
	Translations() TranslationRepository
	Reviews() ReviewRepository
	LinguistProfiles() LinguistProfileRepository
	Audits() AuditRepository
	Idempotency() IdempotencyRepository
	Jobs() JobRepository
}

// Store is the aggregate persistence boundary. WithinTx runs fn in a single
// transaction; callers must use the repositories obtained from the provided Tx
// inside fn so that all writes share the same transaction.
type Store interface {
	Accessors
	WithinTx(ctx context.Context, fn func(tx Tx) error) error
	Ping(ctx context.Context) error
	Close() error
}

// Tx is a transaction-scoped view of the repositories. It is only valid inside
// the WithinTx closure that produced it.
type Tx interface {
	Accessors
}

// UserRepository persists accounts.
type UserRepository interface {
	Create(ctx context.Context, u *domain.User) error
	GetByID(ctx context.Context, id int64) (*domain.User, error)
	GetByEmail(ctx context.Context, email string) (*domain.User, error)
	Update(ctx context.Context, u *domain.User) error
}

// SessionRepository persists revocable bearer sessions.
type SessionRepository interface {
	Create(ctx context.Context, s *domain.Session) error
	GetByTokenHash(ctx context.Context, tokenHash string) (*domain.Session, error)
	Revoke(ctx context.Context, id int64, at time.Time) error
	RevokeExpired(ctx context.Context, now time.Time) (int64, error)
	TouchLastSeen(ctx context.Context, id int64, at time.Time) error
}

// ProjectFilter carries the optional list/filter/sort parameters for projects.
type ProjectFilter struct {
	CustomerID int64
	Status     domain.ProjectStatus
	Limit      int
	Offset     int
	SortBy     string
	SortDesc   bool
}

// ProjectRepository persists projects and their derived lifecycle.
type ProjectRepository interface {
	Create(ctx context.Context, p *domain.Project) error
	GetByID(ctx context.Context, id int64) (*domain.Project, error)
	Update(ctx context.Context, p *domain.Project) error
	Transition(ctx context.Context, id int64, from, to domain.ProjectStatus) error
	List(ctx context.Context, filter ProjectFilter) ([]domain.Project, error)
	Count(ctx context.Context, filter ProjectFilter) (int64, error)
}

// DocumentRepository persists source documents.
type DocumentRepository interface {
	Create(ctx context.Context, d *domain.Document) error
	GetByID(ctx context.Context, id int64) (*domain.Document, error)
	ListByProject(ctx context.Context, projectID int64) ([]domain.Document, error)
	Update(ctx context.Context, d *domain.Document) error
	Transition(ctx context.Context, id int64, from, to domain.DocumentStatus) error
}

// AssignmentFilter carries optional list/filter parameters for assignments.
type AssignmentFilter struct {
	LinguistID int64
	ReviewerID int64
	ProjectID  int64
	Status     domain.AssignmentStatus
	Limit      int
	Offset     int
}

// AssignmentRepository persists document-to-linguist assignments.
type AssignmentRepository interface {
	Create(ctx context.Context, a *domain.Assignment) error
	GetByID(ctx context.Context, id int64) (*domain.Assignment, error)
	Update(ctx context.Context, a *domain.Assignment) error
	Transition(ctx context.Context, id int64, from, to domain.AssignmentStatus) error
	SetReviewer(ctx context.Context, id int64, reviewerID int64) error
	List(ctx context.Context, filter AssignmentFilter) ([]domain.Assignment, error)
	ListByProject(ctx context.Context, projectID int64) ([]domain.Assignment, error)
	ListOverdue(ctx context.Context, now time.Time, limit int) ([]domain.Assignment, error)
	CountActiveByLinguist(ctx context.Context, linguistID int64) (int, error)
	CountByProjectStatus(ctx context.Context, projectID int64, status domain.AssignmentStatus) (int, error)
}

// TranslationRepository persists submitted translations.
type TranslationRepository interface {
	Create(ctx context.Context, t *domain.Translation) error
	GetByAssignment(ctx context.Context, assignmentID int64) (*domain.Translation, error)
	Update(ctx context.Context, t *domain.Translation) error
}

// ReviewRepository persists quality reviews.
type ReviewRepository interface {
	Create(ctx context.Context, r *domain.Review) error
	GetByAssignment(ctx context.Context, assignmentID int64) (*domain.Review, error)
	Update(ctx context.Context, r *domain.Review) error
}

// LinguistProfileRepository persists and mutates concurrency capacity. The
// Acquire/Release methods use conditional updates so capacity cannot be
// oversold under concurrent assignment.
type LinguistProfileRepository interface {
	GetOrCreate(ctx context.Context, linguistID int64) (*domain.LinguistProfile, error)
	List(ctx context.Context) ([]domain.LinguistProfile, error)
	AcquireSlot(ctx context.Context, linguistID int64) error
	ReleaseSlot(ctx context.Context, linguistID int64) error
	IncrementCompleted(ctx context.Context, linguistID int64) error
	Update(ctx context.Context, p *domain.LinguistProfile) error
}

// AuditRepository persists append-only audit events.
type AuditRepository interface {
	Record(ctx context.Context, e *domain.AuditEvent) error
	List(ctx context.Context, actorID int64, limit int) ([]domain.AuditEvent, error)
}

// IdempotencyRepository persists idempotency keys and their outcomes.
type IdempotencyRepository interface {
	Get(ctx context.Context, key string) (*domain.IdempotencyRecord, error)
	Insert(ctx context.Context, rec domain.IdempotencyRecord) error
	Finalize(ctx context.Context, key, responseBody string, statusCode int) error
	DeleteExpired(ctx context.Context, now time.Time) (int64, error)
}

// JobFilter carries optional list parameters for worker jobs.
type JobFilter struct {
	Kind   domain.JobKind
	Status domain.WorkerJobStatus
	Limit  int
}

// JobRepository persists durable background jobs.
type JobRepository interface {
	Enqueue(ctx context.Context, j *domain.WorkerJob) error
	GetByJobKey(ctx context.Context, jobKey string) (*domain.WorkerJob, error)
	Claim(ctx context.Context, now time.Time) (*domain.WorkerJob, error)
	Succeed(ctx context.Context, id int64) error
	Retry(ctx context.Context, id int64, attempts int, nextRunAt time.Time, lastErr string) error
	MarkDead(ctx context.Context, id int64, lastErr string) error
	List(ctx context.Context, filter JobFilter) ([]domain.WorkerJob, error)
}
