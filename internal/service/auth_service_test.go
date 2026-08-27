package service_test

import (
	"context"
	"errors"
	"testing"

	"github.com/11DingKing/linguaflow/internal/domain"
	"github.com/11DingKing/linguaflow/internal/service"
)

func TestRegisterAndAuthenticate(t *testing.T) {
	svc, _ := newTestService(t)
	user := registerUser(t, svc, "alice@example.com", domain.RoleCustomer)
	raw := loginAs(t, svc, "alice@example.com")

	gotUser, session, err := svc.Authenticate(context.Background(), raw)
	if err != nil {
		t.Fatalf("authenticate: %v", err)
	}
	if gotUser.ID != user.ID || gotUser.Role != domain.RoleCustomer {
		t.Fatalf("unexpected authenticated user: %+v", gotUser)
	}
	if session.UserID != user.ID {
		t.Fatalf("session user mismatch: %d", session.UserID)
	}
}

func TestLoginWrongPassword(t *testing.T) {
	svc, _ := newTestService(t)
	registerUser(t, svc, "bob@example.com", domain.RoleCustomer)
	_, _, err := svc.Login(context.Background(), "bob@example.com", "wrong", "", "", "test")
	if !errors.Is(err, domain.ErrUnauthenticated) {
		t.Fatalf("want ErrUnauthenticated, got %v", err)
	}
}

func TestLoginUnknownEmail(t *testing.T) {
	svc, _ := newTestService(t)
	_, _, err := svc.Login(context.Background(), "nobody@example.com", "password123", "", "", "test")
	if !errors.Is(err, domain.ErrUnauthenticated) {
		t.Fatalf("want ErrUnauthenticated, got %v", err)
	}
}

func TestAuthenticateBadToken(t *testing.T) {
	svc, _ := newTestService(t)
	if _, _, err := svc.Authenticate(context.Background(), "bogus-token"); !errors.Is(err, domain.ErrUnauthenticated) {
		t.Fatalf("want ErrUnauthenticated, got %v", err)
	}
}

func TestLogoutRevokesSession(t *testing.T) {
	svc, _ := newTestService(t)
	user := registerUser(t, svc, "carol@example.com", domain.RoleCustomer)
	raw := loginAs(t, svc, "carol@example.com")

	_, session, err := svc.Authenticate(context.Background(), raw)
	if err != nil {
		t.Fatalf("authenticate before logout: %v", err)
	}
	if err := svc.Logout(context.Background(), actor(user, session.ID)); err != nil {
		t.Fatalf("logout: %v", err)
	}
	if _, _, err := svc.Authenticate(context.Background(), raw); !errors.Is(err, domain.ErrRevoked) {
		t.Fatalf("want ErrRevoked after logout, got %v", err)
	}
}

func TestDuplicateEmailRejected(t *testing.T) {
	svc, _ := newTestService(t)
	registerUser(t, svc, "dup@example.com", domain.RoleCustomer)
	_, err := svc.Register(context.Background(), service.RegisterInput{
		Email: "dup@example.com", Password: "password123", DisplayName: "x", Role: domain.RoleCustomer,
	})
	if !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("want ErrConflict, got %v", err)
	}
}
