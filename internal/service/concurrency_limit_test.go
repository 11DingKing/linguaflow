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

// TestSetMaxConcurrentPreservesErrorSentinels verifies that updating a
// linguist's concurrency limit returns the documented domain sentinels so
// callers can distinguish an invalid limit from a capacity conflict.
func TestSetMaxConcurrentPreservesErrorSentinels(t *testing.T) {
	store, err := sqlite.Open(filepath.Join(t.TempDir(), "svc.db"))
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	defer store.Close()
	svc := service.New(store, time.Hour)

	admin, err := svc.Register(context.Background(), service.RegisterInput{
		Email: "admin@example.com", Password: "password123", DisplayName: "Admin", Role: domain.RoleAdmin,
	})
	if err != nil {
		t.Fatalf("register admin: %v", err)
	}
	linguist, err := svc.Register(context.Background(), service.RegisterInput{
		Email: "ling@example.com", Password: "password123", DisplayName: "Ling", Role: domain.RoleLinguist,
	})
	if err != nil {
		t.Fatalf("register linguist: %v", err)
	}
	adminActor := service.Actor{UserID: admin.ID, Role: admin.Role, RequestID: "test"}

	// A non-positive limit must surface the invalid-input sentinel.
	if _, err := svc.SetMaxConcurrent(context.Background(), adminActor, linguist.ID, 0); !errors.Is(err, domain.ErrInvalidInput) {
		t.Fatalf("SetMaxConcurrent(0) should return ErrInvalidInput, got %v", err)
	}

	// Occupy two slots so that requesting a limit below the active load is a
	// capacity conflict rather than an invalid limit.
	if err := store.LinguistProfiles().AcquireSlot(context.Background(), linguist.ID); err != nil {
		t.Fatalf("acquire slot 1: %v", err)
	}
	if err := store.LinguistProfiles().AcquireSlot(context.Background(), linguist.ID); err != nil {
		t.Fatalf("acquire slot 2: %v", err)
	}
	if _, err := svc.SetMaxConcurrent(context.Background(), adminActor, linguist.ID, 1); !errors.Is(err, domain.ErrCapacityExceeded) {
		t.Fatalf("SetMaxConcurrent(1) should return ErrCapacityExceeded when active load is 2, got %v", err)
	}
}
