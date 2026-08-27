package service_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/11DingKing/linguaflow/internal/domain"
	"github.com/11DingKing/linguaflow/internal/repository"
	"github.com/11DingKing/linguaflow/internal/service"
)

// assignClaimSubmit runs assign → claim → translate for one document and returns
// the assignment id.
func assignClaimSubmit(t *testing.T, f *flow, docIndex int) int64 {
	t.Helper()
	due := time.Now().Add(48 * time.Hour)
	assignment, err := f.svc.AssignDocument(context.Background(), actor(f.admin, 0), service.AssignInput{
		DocumentID: f.docs[docIndex].ID, LinguistID: f.linguist.ID, ReviewerID: f.reviewer.ID, DueAt: due,
	})
	if err != nil {
		t.Fatalf("assign: %v", err)
	}
	if _, err := f.svc.ClaimAssignment(context.Background(), actor(f.linguist, 0), assignment.ID); err != nil {
		t.Fatalf("claim: %v", err)
	}
	if _, err := f.svc.SubmitTranslation(context.Background(), actor(f.linguist, 0), assignment.ID, "translated text"); err != nil {
		t.Fatalf("submit: %v", err)
	}
	return assignment.ID
}

func TestReviewApprove(t *testing.T) {
	f := newFlow(t)
	assignmentID := assignClaimSubmit(t, f, 0)

	review, err := f.svc.ReviewAssignment(context.Background(), actor(f.reviewer, 0), assignmentID, service.ReviewInput{
		Verdict: domain.ReviewApprove, Score: 5, Comment: "good",
	})
	if err != nil {
		t.Fatalf("review: %v", err)
	}
	if review.Verdict != domain.ReviewApprove || review.Score != 5 {
		t.Fatalf("review wrong: %+v", review)
	}

	assignment, _ := f.store.Assignments().GetByID(context.Background(), assignmentID)
	if assignment.Status != domain.AssignmentApproved {
		t.Fatalf("assignment status=%s want approved", assignment.Status)
	}

	// A finalize job must be enqueued for the single-document project.
	jobs, err := f.store.Jobs().List(context.Background(), repository.JobFilter{Kind: domain.JobFinalizeProject})
	if err != nil {
		t.Fatalf("list jobs: %v", err)
	}
	if len(jobs) != 1 || jobs[0].Kind != domain.JobFinalizeProject {
		t.Fatalf("expected one finalize job, got %+v", jobs)
	}
}

func TestReviewReject(t *testing.T) {
	f := newFlow(t)
	assignmentID := assignClaimSubmit(t, f, 0)

	if _, err := f.svc.ReviewAssignment(context.Background(), actor(f.reviewer, 0), assignmentID, service.ReviewInput{
		Verdict: domain.ReviewReject, Score: 1, Comment: "needs rework",
	}); err != nil {
		t.Fatalf("review: %v", err)
	}

	assignment, _ := f.store.Assignments().GetByID(context.Background(), assignmentID)
	if assignment.Status != domain.AssignmentRejected {
		t.Fatalf("assignment status=%s want rejected", assignment.Status)
	}
	project, _ := f.store.Projects().GetByID(context.Background(), f.project.ID)
	if project.Status != domain.ProjectInProgress {
		t.Fatalf("project status=%s want in_progress (rework)", project.Status)
	}
}

func TestReviewRequiresReviewerRole(t *testing.T) {
	f := newFlow(t)
	assignmentID := assignClaimSubmit(t, f, 0)
	_, err := f.svc.ReviewAssignment(context.Background(), actor(f.customer, 0), assignmentID, service.ReviewInput{
		Verdict: domain.ReviewApprove, Score: 5,
	})
	if !errors.Is(err, domain.ErrPermission) {
		t.Fatalf("want ErrPermission, got %v", err)
	}
}

func TestReviewRejectsInvalidScore(t *testing.T) {
	f := newFlow(t)
	assignmentID := assignClaimSubmit(t, f, 0)
	_, err := f.svc.ReviewAssignment(context.Background(), actor(f.reviewer, 0), assignmentID, service.ReviewInput{
		Verdict: domain.ReviewApprove, Score: 99,
	})
	if !errors.Is(err, domain.ErrInvalidInput) {
		t.Fatalf("want ErrInvalidInput, got %v", err)
	}
}

func TestReviewOnlyAfterSubmit(t *testing.T) {
	f := newFlow(t)
	due := time.Now().Add(48 * time.Hour)
	assignment, err := f.svc.AssignDocument(context.Background(), actor(f.admin, 0), service.AssignInput{
		DocumentID: f.docs[0].ID, LinguistID: f.linguist.ID, ReviewerID: f.reviewer.ID, DueAt: due,
	})
	if err != nil {
		t.Fatalf("assign: %v", err)
	}
	// Reviewing a not-yet-submitted assignment must fail.
	_, err = f.svc.ReviewAssignment(context.Background(), actor(f.reviewer, 0), assignment.ID, service.ReviewInput{
		Verdict: domain.ReviewApprove, Score: 5,
	})
	if !errors.Is(err, domain.ErrInvalidState) {
		t.Fatalf("want ErrInvalidState, got %v", err)
	}
}
