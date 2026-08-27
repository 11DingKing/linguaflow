package service

import (
	"context"

	"github.com/11DingKing/linguaflow/internal/domain"
	"github.com/11DingKing/linguaflow/internal/repository"
)

// handleRejectRework advances a rejected assignment, its document, and the
// project back to a rework state.
func handleRejectRework(ctx context.Context, tx repository.Tx, assignmentID, documentID, projectID int64) error {
	if err := tx.Assignments().Transition(ctx, assignmentID, domain.AssignmentInReview, domain.AssignmentRejected); err != nil {
		return err
	}
	if err := tx.Documents().Transition(ctx, documentID, domain.DocumentTranslated, domain.DocumentReviewed); err != nil {
		return err
	}
	return tx.Projects().Transition(ctx, projectID, domain.ProjectInReview, domain.ProjectInProgress)
}
