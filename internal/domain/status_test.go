package domain

import (
	"errors"
	"testing"
)

func TestProjectStatusTransitions(t *testing.T) {
	legal := map[ProjectStatus][]ProjectStatus{
		ProjectDraft:      {ProjectSubmitted, ProjectCancelled},
		ProjectSubmitted:  {ProjectInProgress, ProjectCancelled},
		ProjectInProgress: {ProjectInReview, ProjectCancelled},
		ProjectInReview:   {ProjectCompleted, ProjectInProgress, ProjectCancelled},
		ProjectCompleted:  {},
		ProjectCancelled:  {},
	}
	for from, allowed := range legal {
		for _, to := range allProjectStatuses() {
			expected := containsStatus(allowed, to)
			if got := from.CanTransition(to); got != expected {
				t.Errorf("%s -> %s: CanTransition=%v want %v", from, to, got, expected)
			}
		}
	}
}

func TestProjectIllegalTransition(t *testing.T) {
	err := ProjectCompleted.MustTransition(ProjectInProgress)
	if !errors.Is(err, ErrInvalidState) {
		t.Fatalf("expected ErrInvalidState, got %v", err)
	}
	// Same-status transition is always legal.
	if err := ProjectDraft.MustTransition(ProjectDraft); err != nil {
		t.Fatalf("same-status transition should be legal: %v", err)
	}
}

func TestAssignmentStatusTransitions(t *testing.T) {
	if !AssignmentPending.CanTransition(AssignmentClaimed) {
		t.Fatal("pending -> claimed should be legal")
	}
	if AssignmentPending.CanTransition(AssignmentSubmitted) {
		t.Fatal("pending -> submitted should be illegal")
	}
	if !AssignmentRejected.CanTransition(AssignmentClaimed) {
		t.Fatal("rejected -> claimed (rework) should be legal")
	}
	if AssignmentApproved.Terminal() == false {
		t.Fatal("approved should be terminal")
	}
}

func TestAssignmentIllegalTransition(t *testing.T) {
	err := AssignmentApproved.MustTransition(AssignmentClaimed)
	if !errors.Is(err, ErrInvalidState) {
		t.Fatalf("expected ErrInvalidState, got %v", err)
	}
}

func TestDocumentStatusTransitions(t *testing.T) {
	if !DocumentPending.CanTransition(DocumentAssigned) {
		t.Fatal("pending -> assigned should be legal")
	}
	if !DocumentAssigned.CanTransition(DocumentTranslated) {
		t.Fatal("assigned -> translated should be legal")
	}
	if !DocumentTranslated.CanTransition(DocumentReviewed) {
		t.Fatal("translated -> reviewed should be legal")
	}
	if DocumentReviewed.CanTransition(DocumentTranslated) {
		t.Fatal("reviewed -> translated should be illegal")
	}
}

func TestWorkerJobStatusTransitions(t *testing.T) {
	if !JobPending.CanTransition(JobRunning) {
		t.Fatal("pending -> running should be legal")
	}
	if !JobRunning.CanTransition(JobSucceeded) {
		t.Fatal("running -> succeeded should be legal")
	}
	if !JobRunning.CanTransition(JobFailed) {
		t.Fatal("running -> failed should be legal")
	}
	if !JobFailed.CanTransition(JobPending) {
		t.Fatal("failed -> pending (retry) should be legal")
	}
	if !JobFailed.CanTransition(JobDead) {
		t.Fatal("failed -> dead should be legal")
	}
	if !JobSucceeded.Terminal() || !JobDead.Terminal() {
		t.Fatal("succeeded and dead should be terminal")
	}
}

func allProjectStatuses() []ProjectStatus {
	return []ProjectStatus{
		ProjectDraft, ProjectSubmitted, ProjectInProgress, ProjectInReview,
		ProjectCompleted, ProjectCancelled,
	}
}

func containsStatus(list []ProjectStatus, target ProjectStatus) bool {
	for _, s := range list {
		if s == target {
			return true
		}
	}
	return false
}
