package service

import (
	"context"
	"time"

	"github.com/11DingKing/linguaflow/internal/domain"
	"github.com/11DingKing/linguaflow/internal/repository"
)

// AssignInput captures the fields needed to hand a document to a linguist and
// reviewer.
type AssignInput struct {
	DocumentID int64
	LinguistID int64
	ReviewerID int64
	DueAt      time.Time
}

// AssignDocument hands one document to a linguist, reserving a concurrency
// capacity slot atomically. The assignment, document status, project status and
// audit record are written in a single transaction; a capacity conflict or any
// later failure rolls the whole operation back.
func (s *Service) AssignDocument(ctx context.Context, actor Actor, in AssignInput) (*domain.Assignment, error) {
	if err := requireRole(actor, domain.RoleAdmin); err != nil {
		return nil, err
	}
	now := s.Now().UTC()
	if !in.DueAt.After(now) {
		return nil, domain.ErrDeadlinePassed
	}

	doc, err := s.store.Documents().GetByID(ctx, in.DocumentID)
	if err != nil {
		return nil, err
	}
	if doc.Status != domain.DocumentPending {
		return nil, domain.ErrInvalidState
	}
	project, err := s.store.Projects().GetByID(ctx, doc.ProjectID)
	if err != nil {
		return nil, err
	}
	if project.Status != domain.ProjectSubmitted && project.Status != domain.ProjectInProgress {
		return nil, domain.ErrInvalidState
	}
	if err := s.ensureRole(ctx, in.LinguistID, domain.RoleLinguist); err != nil {
		return nil, err
	}
	if err := s.ensureRole(ctx, in.ReviewerID, domain.RoleReviewer); err != nil {
		return nil, err
	}

	assignment := &domain.Assignment{
		ProjectID:  doc.ProjectID,
		DocumentID: doc.ID,
		LinguistID: in.LinguistID,
		ReviewerID: in.ReviewerID,
		Status:     domain.AssignmentPending,
		AssignedAt: now,
		DueAt:      in.DueAt,
		CreatedAt:  now,
		UpdatedAt:  now,
		Version:    1,
	}

	err = s.store.WithinTx(ctx, func(tx repository.Tx) error {
		// Ensure the profile exists before acquiring a capacity slot; a linguist
		// with no profile yet has no row to conditionally update.
		if _, err := tx.LinguistProfiles().GetOrCreate(ctx, in.LinguistID); err != nil {
			return err
		}
		if err := tx.LinguistProfiles().AcquireSlot(ctx, in.LinguistID); err != nil {
			return err
		}
		if err := tx.Assignments().Create(ctx, assignment); err != nil {
			return err
		}
		if err := tx.Documents().Transition(ctx, doc.ID, domain.DocumentPending, domain.DocumentAssigned); err != nil {
			return err
		}
		if project.Status == domain.ProjectSubmitted {
			if err := tx.Projects().Transition(ctx, project.ID, domain.ProjectSubmitted, domain.ProjectInProgress); err != nil {
				return err
			}
		}
		return s.recordAudit(ctx, tx.Audits(), actor.UserID, domain.AuditAssignmentCreated,
			"assignment", assignment.ID, "success", actor.RequestID)
	})
	if err != nil {
		return nil, err
	}
	return s.store.Assignments().GetByID(ctx, assignment.ID)
}

// ClaimAssignment lets a linguist take ownership of a pending (or rejected)
// assignment. The claim is written together with an audit event.
func (s *Service) ClaimAssignment(ctx context.Context, actor Actor, assignmentID int64) (*domain.Assignment, error) {
	if err := requireRole(actor, domain.RoleLinguist); err != nil {
		return nil, err
	}
	assignment, err := s.store.Assignments().GetByID(ctx, assignmentID)
	if err != nil {
		return nil, err
	}
	if assignment.LinguistID != actor.UserID {
		return nil, domain.ErrPermission
	}
	from := assignment.Status
	now := s.Now().UTC()
	switch from {
	case domain.AssignmentPending:
	case domain.AssignmentRejected:
	default:
		return nil, domain.ErrInvalidState
	}
	if err := from.MustTransition(domain.AssignmentClaimed); err != nil {
		return nil, err
	}

	err = s.store.WithinTx(ctx, func(tx repository.Tx) error {
		if from == domain.AssignmentRejected {
			if err := reacquireCapacitySlot(ctx, tx, actor.UserID); err != nil {
				return err
			}
		}
		if err := tx.Assignments().Transition(ctx, assignmentID, from, domain.AssignmentClaimed); err != nil {
			return err
		}
		// Re-read after the transition so the optimistic-lock version is fresh.
		fresh, err := tx.Assignments().GetByID(ctx, assignmentID)
		if err != nil {
			return err
		}
		fresh.ClaimedAt = &now
		fresh.UpdatedAt = now
		if err := tx.Assignments().Update(ctx, fresh); err != nil {
			return err
		}
		return s.recordAudit(ctx, tx.Audits(), actor.UserID, domain.AuditAssignmentClaimed,
			"assignment", assignmentID, "success", actor.RequestID)
	})
	if err != nil {
		return nil, err
	}
	return s.store.Assignments().GetByID(ctx, assignmentID)
}

// SubmitTranslation records a linguist's translation for an assignment and
// advances the assignment to submitted. The translation and status change are
// committed atomically with the audit event.
func (s *Service) SubmitTranslation(ctx context.Context, actor Actor, assignmentID int64, content string) (*domain.Translation, error) {
	if err := requireRole(actor, domain.RoleLinguist); err != nil {
		return nil, err
	}
	if len(content) == 0 {
		return nil, domain.ErrInvalidInput
	}
	assignment, err := s.store.Assignments().GetByID(ctx, assignmentID)
	if err != nil {
		return nil, err
	}
	if assignment.LinguistID != actor.UserID {
		return nil, domain.ErrPermission
	}
	if assignment.Status != domain.AssignmentClaimed {
		return nil, domain.ErrInvalidState
	}
	project, err := s.store.Projects().GetByID(ctx, assignment.ProjectID)
	if err != nil {
		return nil, err
	}

	now := s.Now().UTC()
	translation := &domain.Translation{
		AssignmentID: assignmentID,
		LinguistID:   actor.UserID,
		Content:      content,
		Status:       domain.TranslationSubmitted,
		SubmittedAt:  &now,
		CreatedAt:    now,
		UpdatedAt:    now,
		Version:      1,
	}

	err = s.store.WithinTx(ctx, func(tx repository.Tx) error {
		if err := tx.Translations().Create(ctx, translation); err != nil {
			return err
		}
		if err := tx.Assignments().Transition(ctx, assignmentID, domain.AssignmentClaimed, domain.AssignmentSubmitted); err != nil {
			return err
		}
		fresh, err := tx.Assignments().GetByID(ctx, assignmentID)
		if err != nil {
			return err
		}
		fresh.SubmittedAt = &now
		fresh.UpdatedAt = now
		if err := tx.Assignments().Update(ctx, fresh); err != nil {
			return err
		}
		if err := tx.Documents().Transition(ctx, assignment.DocumentID, domain.DocumentAssigned, domain.DocumentTranslated); err != nil {
			return err
		}
		if project.Status == domain.ProjectInProgress {
			if err := tx.Projects().Transition(ctx, project.ID, domain.ProjectInProgress, domain.ProjectInReview); err != nil {
				return err
			}
		}
		return s.recordAudit(ctx, tx.Audits(), actor.UserID, domain.AuditTranslationSubmitted,
			"assignment", assignmentID, "success", actor.RequestID)
	})
	if err != nil {
		return nil, err
	}
	return s.store.Translations().GetByAssignment(ctx, assignmentID)
}

// ListAssignments returns a filtered page of assignments. Linguists are scoped
// to their own work; reviewers see assignments they are responsible for.
func (s *Service) ListAssignments(ctx context.Context, actor Actor, filter repository.AssignmentFilter) ([]domain.Assignment, error) {
	switch actor.Role {
	case domain.RoleLinguist:
		filter.LinguistID = actor.UserID
	case domain.RoleReviewer:
		filter.ReviewerID = actor.UserID
	}
	return s.store.Assignments().List(ctx, filter)
}

// ensureRole verifies a user exists and has at least the required role.
func (s *Service) ensureRole(ctx context.Context, userID int64, minimum domain.Role) error {
	user, err := s.store.Users().GetByID(ctx, userID)
	if err != nil {
		return err
	}
	if domain.RoleRank(user.Role) < domain.RoleRank(minimum) {
		return domain.ErrInvalidInput
	}
	return nil
}
