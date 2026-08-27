package service

import (
	"context"
	"crypto/sha256"
	"encoding/hex"

	"github.com/11DingKing/linguaflow/internal/domain"
	"github.com/11DingKing/linguaflow/internal/repository"
)

// ProjectSummary pairs a project with its documents for API responses.
type ProjectSummary struct {
	Project   domain.Project
	Documents []domain.Document
}

// CreateProject creates a project together with its source documents in a single
// transaction. Word counts and content hashes are derived from the submitted
// content so they stay consistent with what is persisted.
func (s *Service) CreateProject(ctx context.Context, actor Actor, in domain.ProjectInput) (*ProjectSummary, error) {
	if actor.Role != domain.RoleCustomer && actor.Role != domain.RoleAdmin {
		return nil, domain.ErrPermission
	}
	now := s.Now().UTC()
	if err := in.Validate(now); err != nil {
		return nil, err
	}

	project := &domain.Project{
		CustomerID: actor.UserID,
		Title:      in.Title,
		SourceLang: domain.NormalizeLanguage(in.SourceLang),
		TargetLang: domain.NormalizeLanguage(in.TargetLang),
		Status:     domain.ProjectDraft,
		Priority:   in.Priority,
		Deadline:   in.Deadline,
		CreatedAt:  now,
		UpdatedAt:  now,
		Version:    1,
	}

	var documents []domain.Document
	var totalWords int64
	for _, doc := range in.Documents {
		wordCount := domain.CountWordsByLanguage(doc.Content, in.SourceLang)
		d := domain.Document{
			Filename:    doc.Filename,
			Content:     doc.Content,
			WordCount:   wordCount,
			ContentHash: contentHash(doc.Content),
			Status:      domain.DocumentPending,
			CreatedAt:   now,
			UpdatedAt:   now,
			Version:     1,
		}
		documents = append(documents, d)
		totalWords += wordCount
	}
	project.TotalWords = totalWords

	err := s.store.WithinTx(ctx, func(tx repository.Tx) error {
		if err := tx.Projects().Create(ctx, project); err != nil {
			return err
		}
		for i := range documents {
			documents[i].ProjectID = project.ID
			if err := tx.Documents().Create(ctx, &documents[i]); err != nil {
				return err
			}
		}
		return s.recordAudit(ctx, tx.Audits(), actor.UserID, domain.AuditProjectCreated,
			"project", project.ID, "success", actor.RequestID)
	})
	if err != nil {
		return nil, err
	}

	// Project IDs are assigned inside the transaction; re-read to return the
	// fully populated summary.
	created, err := s.store.Projects().GetByID(ctx, project.ID)
	if err != nil {
		return nil, err
	}
	docs, err := s.store.Documents().ListByProject(ctx, project.ID)
	if err != nil {
		return nil, err
	}
	return &ProjectSummary{Project: *created, Documents: docs}, nil
}

// SubmitProject moves a draft project to submitted so it becomes eligible for
// assignment. Only the owning customer may submit.
func (s *Service) SubmitProject(ctx context.Context, actor Actor, projectID int64) (*domain.Project, error) {
	project, err := s.store.Projects().GetByID(ctx, projectID)
	if err != nil {
		return nil, err
	}
	if project.CustomerID != actor.UserID && domain.RoleRank(actor.Role) < domain.RoleRank(domain.RoleAdmin) {
		return nil, domain.ErrPermission
	}
	if project.Status != domain.ProjectDraft {
		return nil, domain.ErrInvalidState
	}
	err = s.store.WithinTx(ctx, func(tx repository.Tx) error {
		if err := tx.Projects().Transition(ctx, projectID, project.Status, domain.ProjectSubmitted); err != nil {
			return err
		}
		return s.recordAudit(ctx, tx.Audits(), actor.UserID, domain.AuditProjectSubmitted,
			"project", projectID, "success", actor.RequestID)
	})
	if err != nil {
		return nil, err
	}
	return s.store.Projects().GetByID(ctx, projectID)
}

// GetProject returns a project and its documents. Customers may only read their
// own projects; linguists, reviewers and admins may read any.
func (s *Service) GetProject(ctx context.Context, actor Actor, projectID int64) (*ProjectSummary, error) {
	project, err := s.store.Projects().GetByID(ctx, projectID)
	if err != nil {
		return nil, err
	}
	if !s.canReadProject(actor, project) {
		return nil, domain.ErrPermission
	}
	docs, err := s.store.Documents().ListByProject(ctx, projectID)
	if err != nil {
		return nil, err
	}
	return &ProjectSummary{Project: *project, Documents: docs}, nil
}

// ListProjects returns a filtered page of projects. Customers are automatically
// scoped to their own projects.
func (s *Service) ListProjects(ctx context.Context, actor Actor, filter repository.ProjectFilter) ([]domain.Project, int64, error) {
	if actor.Role == domain.RoleCustomer {
		filter.CustomerID = actor.UserID
	}
	projects, err := s.store.Projects().List(ctx, filter)
	if err != nil {
		return nil, 0, err
	}
	count, err := s.store.Projects().Count(ctx, filter)
	if err != nil {
		return nil, 0, err
	}
	return projects, count, nil
}

// canReadProject decides whether an actor may read a project.
func (s *Service) canReadProject(actor Actor, project *domain.Project) bool {
	if actor.Role == domain.RoleCustomer {
		return project.CustomerID == actor.UserID
	}
	return domain.RoleRank(actor.Role) >= domain.RoleRank(domain.RoleLinguist)
}

// contentHash derives a deterministic SHA-256 over document content for change
// detection and deduplication.
func contentHash(content string) string {
	sum := sha256.Sum256([]byte(content))
	return hex.EncodeToString(sum[:])
}
