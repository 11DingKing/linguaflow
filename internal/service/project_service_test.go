package service_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/11DingKing/linguaflow/internal/domain"
	"github.com/11DingKing/linguaflow/internal/repository"
)

func validInput() domain.ProjectInput {
	return domain.ProjectInput{
		Title:      "Annual report",
		SourceLang: "en",
		TargetLang: "zh",
		Priority:   domain.PriorityNormal,
		Deadline:   time.Now().Add(72 * time.Hour),
		Documents: []domain.DocumentInput{
			{Filename: "report.txt", Content: "hello world this is the source"},
		},
	}
}

func TestCreateProjectPersistsDocumentsAtomically(t *testing.T) {
	svc, store := newTestService(t)
	customer := registerUser(t, svc, "cust@example.com", domain.RoleCustomer)

	summary, err := svc.CreateProject(context.Background(), actor(customer, 0), validInput())
	if err != nil {
		t.Fatalf("create project: %v", err)
	}
	if summary.Project.Status != domain.ProjectDraft {
		t.Fatalf("status=%s want draft", summary.Project.Status)
	}
	if summary.Project.TotalWords == 0 {
		t.Fatal("total words should be computed")
	}
	if len(summary.Documents) != 1 {
		t.Fatalf("documents=%d want 1", len(summary.Documents))
	}

	// Both project and document must exist (transaction committed together).
	if _, err := store.Projects().GetByID(context.Background(), summary.Project.ID); err != nil {
		t.Fatalf("project not found after create: %v", err)
	}
	if _, err := store.Documents().GetByID(context.Background(), summary.Documents[0].ID); err != nil {
		t.Fatalf("document not found after create: %v", err)
	}
}

func TestCreateProjectRejectsInvalid(t *testing.T) {
	svc, _ := newTestService(t)
	customer := registerUser(t, svc, "cust2@example.com", domain.RoleCustomer)

	in := validInput()
	in.SourceLang = "en"
	in.TargetLang = "en"
	if _, err := svc.CreateProject(context.Background(), actor(customer, 0), in); !errors.Is(err, domain.ErrInvalidInput) {
		t.Fatalf("want ErrInvalidInput, got %v", err)
	}
}

func TestCreateProjectRequiresCustomerRole(t *testing.T) {
	svc, _ := newTestService(t)
	linguist := registerUser(t, svc, "ling@example.com", domain.RoleLinguist)
	if _, err := svc.CreateProject(context.Background(), actor(linguist, 0), validInput()); !errors.Is(err, domain.ErrPermission) {
		t.Fatalf("want ErrPermission, got %v", err)
	}
}

func TestSubmitProjectLifecycle(t *testing.T) {
	svc, _ := newTestService(t)
	customer := registerUser(t, svc, "cust3@example.com", domain.RoleCustomer)
	summary, err := svc.CreateProject(context.Background(), actor(customer, 0), validInput())
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	project, err := svc.SubmitProject(context.Background(), actor(customer, 0), summary.Project.ID)
	if err != nil {
		t.Fatalf("submit: %v", err)
	}
	if project.Status != domain.ProjectSubmitted {
		t.Fatalf("status=%s want submitted", project.Status)
	}
	// Submitting again is an illegal transition.
	if _, err := svc.SubmitProject(context.Background(), actor(customer, 0), summary.Project.ID); !errors.Is(err, domain.ErrInvalidState) {
		t.Fatalf("want ErrInvalidState, got %v", err)
	}
}

func TestGetProjectOwnership(t *testing.T) {
	svc, _ := newTestService(t)
	owner := registerUser(t, svc, "owner@example.com", domain.RoleCustomer)
	other := registerUser(t, svc, "other@example.com", domain.RoleCustomer)

	summary, err := svc.CreateProject(context.Background(), actor(owner, 0), validInput())
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if _, err := svc.GetProject(context.Background(), actor(other, 0), summary.Project.ID); !errors.Is(err, domain.ErrPermission) {
		t.Fatalf("other customer should be denied, got %v", err)
	}
	if _, err := svc.GetProject(context.Background(), actor(owner, 0), summary.Project.ID); err != nil {
		t.Fatalf("owner should read own project: %v", err)
	}
}

func TestListProjectsScopesCustomer(t *testing.T) {
	svc, _ := newTestService(t)
	owner := registerUser(t, svc, "scope@example.com", domain.RoleCustomer)
	other := registerUser(t, svc, "scope2@example.com", domain.RoleCustomer)

	if _, err := svc.CreateProject(context.Background(), actor(owner, 0), validInput()); err != nil {
		t.Fatalf("create: %v", err)
	}
	if _, err := svc.CreateProject(context.Background(), actor(other, 0), validInput()); err != nil {
		t.Fatalf("create: %v", err)
	}

	projects, total, err := svc.ListProjects(context.Background(), actor(owner, 0), repository.ProjectFilter{})
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if total != 1 || len(projects) != 1 {
		t.Fatalf("customer should see only own project: total=%d len=%d", total, len(projects))
	}
}
