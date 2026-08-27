package service_test

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"github.com/11DingKing/linguaflow/internal/domain"
	"github.com/11DingKing/linguaflow/internal/service"
	"github.com/11DingKing/linguaflow/internal/storage/sqlite"
)

// TestAssignRejectsWrongLinguistRole verifies that assigning a document to a
// user without the linguist role is rejected with the invalid-input sentinel.
func TestAssignRejectsWrongLinguistRole(t *testing.T) {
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

	_, err = svc.AssignDocument(ctx, adminActor, service.AssignInput{
		DocumentID: summary.Documents[0].ID,
		LinguistID: customer.ID,
		ReviewerID: reviewer.ID,
		DueAt:      time.Now().Add(24 * time.Hour),
	})
	if !errors.Is(err, domain.ErrInvalidInput) {
		t.Fatalf("assign to a non-linguist should return ErrInvalidInput, got %v", err)
	}
}
