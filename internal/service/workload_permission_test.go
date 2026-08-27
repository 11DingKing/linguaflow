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

// TestListWorkloadsRequiresAdminPermission verifies that a non-admin actor
// listing the workload roster receives the documented permission sentinel.
func TestListWorkloadsRequiresAdminPermission(t *testing.T) {
	store, err := sqlite.Open(filepath.Join(t.TempDir(), "svc.db"))
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	defer store.Close()
	svc := service.New(store, time.Hour)
	ctx := context.Background()

	linguist, err := svc.Register(ctx, service.RegisterInput{
		Email: "ling@example.com", Password: "password123", DisplayName: "Ling", Role: domain.RoleLinguist,
	})
	if err != nil {
		t.Fatalf("register linguist: %v", err)
	}
	linguistActor := service.Actor{UserID: linguist.ID, Role: linguist.Role, RequestID: "test"}

	_, err = svc.ListWorkloads(ctx, linguistActor)
	if !errors.Is(err, domain.ErrPermission) {
		t.Fatalf("ListWorkloads for a non-admin should return ErrPermission, got %v", err)
	}
}
