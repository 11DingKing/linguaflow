package service_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/11DingKing/linguaflow/internal/domain"
	"github.com/11DingKing/linguaflow/internal/service"
	"github.com/11DingKing/linguaflow/internal/storage/sqlite"
)

// flow is a fully-provisioned fixture for assignment/review tests.
type flow struct {
	svc      *service.Service
	store    *sqlite.Store
	customer *domain.User
	admin    *domain.User
	linguist *domain.User
	reviewer *domain.User
	project  *domain.Project
	docs     []domain.Document
}

// newFlow provisions a submitted project with two documents and all four roles.
func newFlow(t *testing.T) *flow {
	t.Helper()
	svc, store := newTestService(t)
	customer := registerUser(t, svc, "flow-cust@example.com", domain.RoleCustomer)
	admin := registerUser(t, svc, "flow-admin@example.com", domain.RoleAdmin)
	linguist := registerUser(t, svc, "flow-ling@example.com", domain.RoleLinguist)
	reviewer := registerUser(t, svc, "flow-rev@example.com", domain.RoleReviewer)

	input := domain.ProjectInput{
		Title: "flow project", SourceLang: "en", TargetLang: "zh",
		Priority: domain.PriorityNormal, Deadline: time.Now().Add(72 * time.Hour),
		Documents: []domain.DocumentInput{
			{Filename: "a.txt", Content: "first document content"},
			{Filename: "b.txt", Content: "second document content"},
		},
	}
	summary, err := svc.CreateProject(context.Background(), actor(customer, 0), input)
	if err != nil {
		t.Fatalf("create project: %v", err)
	}
	project, err := svc.SubmitProject(context.Background(), actor(customer, 0), summary.Project.ID)
	if err != nil {
		t.Fatalf("submit project: %v", err)
	}
	return &flow{
		svc: svc, store: store, customer: customer, admin: admin,
		linguist: linguist, reviewer: reviewer, project: project, docs: summary.Documents,
	}
}

func TestAssignDocumentLifecycle(t *testing.T) {
	f := newFlow(t)
	due := time.Now().Add(48 * time.Hour)

	assignment, err := f.svc.AssignDocument(context.Background(), actor(f.admin, 0), service.AssignInput{
		DocumentID: f.docs[0].ID, LinguistID: f.linguist.ID, ReviewerID: f.reviewer.ID, DueAt: due,
	})
	if err != nil {
		t.Fatalf("assign: %v", err)
	}
	if assignment.Status != domain.AssignmentPending {
		t.Fatalf("assignment status=%s want pending", assignment.Status)
	}
	if assignment.LinguistID != f.linguist.ID || assignment.ReviewerID != f.reviewer.ID {
		t.Fatalf("assignment roles wrong: %+v", assignment)
	}

	// Document must now be assigned.
	doc, err := f.store.Documents().GetByID(context.Background(), f.docs[0].ID)
	if err != nil {
		t.Fatalf("get doc: %v", err)
	}
	if doc.Status != domain.DocumentAssigned {
		t.Fatalf("doc status=%s want assigned", doc.Status)
	}

	// Project must have advanced to in_progress.
	project, err := f.store.Projects().GetByID(context.Background(), f.project.ID)
	if err != nil {
		t.Fatalf("get project: %v", err)
	}
	if project.Status != domain.ProjectInProgress {
		t.Fatalf("project status=%s want in_progress", project.Status)
	}
}

func TestAssignRequiresAdmin(t *testing.T) {
	f := newFlow(t)
	_, err := f.svc.AssignDocument(context.Background(), actor(f.customer, 0), service.AssignInput{
		DocumentID: f.docs[0].ID, LinguistID: f.linguist.ID, ReviewerID: f.reviewer.ID,
		DueAt: time.Now().Add(time.Hour),
	})
	if !errors.Is(err, domain.ErrPermission) {
		t.Fatalf("want ErrPermission, got %v", err)
	}
}

func TestAssignRejectsPastDue(t *testing.T) {
	f := newFlow(t)
	_, err := f.svc.AssignDocument(context.Background(), actor(f.admin, 0), service.AssignInput{
		DocumentID: f.docs[0].ID, LinguistID: f.linguist.ID, ReviewerID: f.reviewer.ID,
		DueAt: time.Now().Add(-time.Hour),
	})
	if !errors.Is(err, domain.ErrDeadlinePassed) {
		t.Fatalf("want ErrDeadlinePassed, got %v", err)
	}
}

func TestAssignCapacityExceeded(t *testing.T) {
	f := newFlow(t)
	// Cap the linguist at one concurrent slot.
	profile, err := f.store.LinguistProfiles().GetOrCreate(context.Background(), f.linguist.ID)
	if err != nil {
		t.Fatalf("profile: %v", err)
	}
	profile.MaxConcurrent = 1
	if err := f.store.LinguistProfiles().Update(context.Background(), profile); err != nil {
		t.Fatalf("update profile: %v", err)
	}

	due := time.Now().Add(48 * time.Hour)
	if _, err := f.svc.AssignDocument(context.Background(), actor(f.admin, 0), service.AssignInput{
		DocumentID: f.docs[0].ID, LinguistID: f.linguist.ID, ReviewerID: f.reviewer.ID, DueAt: due,
	}); err != nil {
		t.Fatalf("first assign: %v", err)
	}
	// Second assignment must be rejected for capacity.
	_, err = f.svc.AssignDocument(context.Background(), actor(f.admin, 0), service.AssignInput{
		DocumentID: f.docs[1].ID, LinguistID: f.linguist.ID, ReviewerID: f.reviewer.ID, DueAt: due,
	})
	if !errors.Is(err, domain.ErrCapacityExceeded) {
		t.Fatalf("want ErrCapacityExceeded, got %v", err)
	}
}

func TestClaimAndSubmitTranslation(t *testing.T) {
	f := newFlow(t)
	due := time.Now().Add(48 * time.Hour)
	assignment, err := f.svc.AssignDocument(context.Background(), actor(f.admin, 0), service.AssignInput{
		DocumentID: f.docs[0].ID, LinguistID: f.linguist.ID, ReviewerID: f.reviewer.ID, DueAt: due,
	})
	if err != nil {
		t.Fatalf("assign: %v", err)
	}

	claimed, err := f.svc.ClaimAssignment(context.Background(), actor(f.linguist, 0), assignment.ID)
	if err != nil {
		t.Fatalf("claim: %v", err)
	}
	if claimed.Status != domain.AssignmentClaimed || claimed.ClaimedAt == nil {
		t.Fatalf("claim result wrong: %+v", claimed)
	}

	translation, err := f.svc.SubmitTranslation(context.Background(), actor(f.linguist, 0), assignment.ID, "这是译文内容")
	if err != nil {
		t.Fatalf("submit translation: %v", err)
	}
	if translation.Status != domain.TranslationSubmitted {
		t.Fatalf("translation status=%s", translation.Status)
	}

	got, err := f.store.Assignments().GetByID(context.Background(), assignment.ID)
	if err != nil {
		t.Fatalf("get assignment: %v", err)
	}
	if got.Status != domain.AssignmentSubmitted {
		t.Fatalf("assignment status=%s want submitted", got.Status)
	}

	// Project must be in_review after the first translation is submitted.
	project, _ := f.store.Projects().GetByID(context.Background(), f.project.ID)
	if project.Status != domain.ProjectInReview {
		t.Fatalf("project status=%s want in_review", project.Status)
	}
}

func TestClaimWrongLinguist(t *testing.T) {
	f := newFlow(t)
	due := time.Now().Add(48 * time.Hour)
	assignment, err := f.svc.AssignDocument(context.Background(), actor(f.admin, 0), service.AssignInput{
		DocumentID: f.docs[0].ID, LinguistID: f.linguist.ID, ReviewerID: f.reviewer.ID, DueAt: due,
	})
	if err != nil {
		t.Fatalf("assign: %v", err)
	}
	other := registerUser(t, f.svc, "other-ling@example.com", domain.RoleLinguist)
	if _, err := f.svc.ClaimAssignment(context.Background(), actor(other, 0), assignment.ID); !errors.Is(err, domain.ErrPermission) {
		t.Fatalf("want ErrPermission, got %v", err)
	}
}
