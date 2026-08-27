package service_test

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/11DingKing/linguaflow/internal/domain"
	"github.com/11DingKing/linguaflow/internal/service"
	"github.com/11DingKing/linguaflow/internal/storage/sqlite"
)

// TestRejectLeavesDocumentForRework verifies that rejecting a translation
// leaves the document in the translated state so it can be reworked.
func TestRejectLeavesDocumentForRework(t *testing.T) {
	store, err := sqlite.Open(filepath.Join(t.TempDir(), "svc.db"))
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	defer store.Close()
	svc := service.New(store, time.Hour)
	ctx := context.Background()

	customer, err := svc.Register(ctx, service.RegisterInput{Email: "cust@example.com", Password: "password123", DisplayName: "Cust", Role: domain.RoleCustomer})
	if err != nil {
		t.Fatalf("register customer: %v", err)
	}
	linguist, err := svc.Register(ctx, service.RegisterInput{Email: "ling@example.com", Password: "password123", DisplayName: "Ling", Role: domain.RoleLinguist})
	if err != nil {
		t.Fatalf("register linguist: %v", err)
	}
	reviewer, err := svc.Register(ctx, service.RegisterInput{Email: "rev@example.com", Password: "password123", DisplayName: "Rev", Role: domain.RoleReviewer})
	if err != nil {
		t.Fatalf("register reviewer: %v", err)
	}
	admin, err := svc.Register(ctx, service.RegisterInput{Email: "admin@example.com", Password: "password123", DisplayName: "Admin", Role: domain.RoleAdmin})
	if err != nil {
		t.Fatalf("register admin: %v", err)
	}

	customerActor := service.Actor{UserID: customer.ID, Role: customer.Role, RequestID: "test"}
	adminActor := service.Actor{UserID: admin.ID, Role: admin.Role, RequestID: "test"}
	linguistActor := service.Actor{UserID: linguist.ID, Role: linguist.Role, RequestID: "test"}
	reviewerActor := service.Actor{UserID: reviewer.ID, Role: reviewer.Role, RequestID: "test"}

	summary, err := svc.CreateProject(ctx, customerActor, domain.ProjectInput{
		Title:      "docs",
		SourceLang: "en",
		TargetLang: "zh",
		Priority:   "normal",
		Deadline:   time.Now().Add(48 * time.Hour),
		Documents:  []domain.DocumentInput{{Filename: "a.txt", Content: "hello world"}},
	})
	if err != nil {
		t.Fatalf("create project: %v", err)
	}
	if _, err := svc.SubmitProject(ctx, customerActor, summary.Project.ID); err != nil {
		t.Fatalf("submit project: %v", err)
	}
	docID := summary.Documents[0].ID

	assignment, err := svc.AssignDocument(ctx, adminActor, service.AssignInput{
		DocumentID: docID,
		LinguistID: linguist.ID,
		ReviewerID: reviewer.ID,
		DueAt:      time.Now().Add(24 * time.Hour),
	})
	if err != nil {
		t.Fatalf("assign document: %v", err)
	}
	if _, err := svc.ClaimAssignment(ctx, linguistActor, assignment.ID); err != nil {
		t.Fatalf("claim assignment: %v", err)
	}
	if _, err := svc.SubmitTranslation(ctx, linguistActor, assignment.ID, "你好，世界"); err != nil {
		t.Fatalf("submit translation: %v", err)
	}
	if _, err := svc.ReviewAssignment(ctx, reviewerActor, assignment.ID, service.ReviewInput{
		Verdict: domain.ReviewReject, Score: 1, Comment: "needs rework",
	}); err != nil {
		t.Fatalf("reject review: %v", err)
	}

	doc, err := store.Documents().GetByID(ctx, docID)
	if err != nil {
		t.Fatalf("get document: %v", err)
	}
	if doc.Status != domain.DocumentTranslated {
		t.Fatalf("rejected document should remain translated for rework, got %s", doc.Status)
	}
}
