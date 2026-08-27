package service

import (
	"context"
	"fmt"
	"strconv"

	"github.com/11DingKing/linguaflow/internal/domain"
	"github.com/11DingKing/linguaflow/internal/repository"
)

// ReviewInput captures a reviewer's verdict on a submitted translation.
type ReviewInput struct {
	Verdict domain.ReviewVerdict
	Score   int
	Comment string
}

// ReviewAssignment records a quality decision on a submitted translation. It
// advances the assignment through in_review to its final verdict, persists the
// review, releases or retains capacity, and — on approval — enqueues project
// finalization when every assignment has been approved. The whole operation is
// atomic; an audit failure rolls back the verdict and its side effects.
func (s *Service) ReviewAssignment(ctx context.Context, actor Actor, assignmentID int64, in ReviewInput) (*domain.Review, error) {
	if actor.Role != domain.RoleReviewer && actor.Role != domain.RoleAdmin {
		return nil, domain.ErrPermission
	}
	if !in.Verdict.Valid() {
		return nil, domain.ErrInvalidInput
	}
	if !domain.ValidScore(in.Score) {
		return nil, domain.ErrInvalidInput
	}

	assignment, err := s.store.Assignments().GetByID(ctx, assignmentID)
	if err != nil {
		return nil, err
	}
	if actor.Role == domain.RoleReviewer && assignment.ReviewerID != actor.UserID {
		return nil, domain.ErrPermission
	}
	if assignment.Status != domain.AssignmentSubmitted {
		return nil, domain.ErrInvalidState
	}

	now := s.Now().UTC()
	review := &domain.Review{
		AssignmentID: assignmentID,
		ReviewerID:   actor.UserID,
		Verdict:      in.Verdict,
		Score:        in.Score,
		Comment:      in.Comment,
		CreatedAt:    now,
		UpdatedAt:    now,
		Version:      1,
	}

	var finalize bool
	err = s.store.WithinTx(ctx, func(tx repository.Tx) error {
		if err := tx.Assignments().Transition(ctx, assignmentID, domain.AssignmentSubmitted, domain.AssignmentInReview); err != nil {
			return err
		}
		if err := tx.Reviews().Create(ctx, review); err != nil {
			return err
		}
		if in.Verdict == domain.ReviewApprove {
			if err := tx.Assignments().Transition(ctx, assignmentID, domain.AssignmentInReview, domain.AssignmentApproved); err != nil {
				return err
			}
			if err := tx.Documents().Transition(ctx, assignment.DocumentID, domain.DocumentTranslated, domain.DocumentReviewed); err != nil {
				return err
			}
			if err := tx.LinguistProfiles().ReleaseSlot(ctx, assignment.LinguistID); err != nil {
				return err
			}
			if err := tx.LinguistProfiles().IncrementCompleted(ctx, assignment.LinguistID); err != nil {
				return err
			}
			finalize, err = s.allApproved(ctx, tx, assignment.ProjectID)
			if err != nil {
				return err
			}
		} else {
			if err := tx.Assignments().Transition(ctx, assignmentID, domain.AssignmentInReview, domain.AssignmentRejected); err != nil {
				return err
			}
			// A rejection sends the project back for rework.
			if err := tx.Projects().Transition(ctx, assignment.ProjectID, domain.ProjectInReview, domain.ProjectInProgress); err != nil {
				return err
			}
		}
		return s.recordAudit(ctx, tx.Audits(), actor.UserID, domain.AuditReviewSubmitted,
			"assignment", assignmentID, string(in.Verdict), actor.RequestID)
	})
	if err != nil {
		return nil, err
	}

	if finalize {
		if err := s.enqueueFinalizeProject(ctx, assignment.ProjectID); err != nil {
			return nil, err
		}
	}
	return s.store.Reviews().GetByAssignment(ctx, assignmentID)
}

// allApproved reports whether every assignment in the project is approved.
func (s *Service) allApproved(ctx context.Context, tx repository.Tx, projectID int64) (bool, error) {
	assignments, err := tx.Assignments().ListByProject(ctx, projectID)
	if err != nil {
		return false, err
	}
	approved, err := tx.Assignments().CountByProjectStatus(ctx, projectID, domain.AssignmentApproved)
	if err != nil {
		return false, err
	}
	return len(assignments) > 0 && approved == len(assignments), nil
}

// enqueueFinalizeProject schedules a background finalize for a project whose
// assignments are all approved. The job key makes the enqueue idempotent.
func (s *Service) enqueueFinalizeProject(ctx context.Context, projectID int64) error {
	now := s.Now().UTC()
	job := &domain.WorkerJob{
		JobKey:      fmt.Sprintf("finalize_project:%d", projectID),
		Kind:        domain.JobFinalizeProject,
		Payload:     strconv.FormatInt(projectID, 10),
		Status:      domain.JobPending,
		MaxAttempts: 3,
		NextRunAt:   now,
		CreatedAt:   now,
		UpdatedAt:   now,
		Version:     1,
	}
	if err := s.store.Jobs().Enqueue(ctx, job); err != nil {
		// A duplicate job key means finalize is already scheduled; that is fine.
		if err == domain.ErrConflict {
			return nil
		}
		return err
	}
	return nil
}
