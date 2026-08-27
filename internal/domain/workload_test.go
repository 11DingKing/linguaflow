package domain

import (
	"errors"
	"testing"
	"time"
)

func TestLinguistProfileCapacity(t *testing.T) {
	p := LinguistProfile{MaxConcurrent: 3, ActiveLoad: 2}
	if !p.CapacityAvailable() {
		t.Fatal("2/3 should have capacity")
	}
	p.ActiveLoad = 3
	if p.CapacityAvailable() {
		t.Fatal("3/3 should not have capacity")
	}
}

func TestLinguistProfileValidate(t *testing.T) {
	if err := (LinguistProfile{MaxConcurrent: 3, ActiveLoad: 1}).Validate(); err != nil {
		t.Fatalf("valid profile should pass: %v", err)
	}
	if err := (LinguistProfile{MaxConcurrent: 0}).Validate(); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("zero max should fail: %v", err)
	}
	if err := (LinguistProfile{MaxConcurrent: 2, ActiveLoad: 3}).Validate(); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("over-capacity should fail: %v", err)
	}
}

func TestWorkloadSnapshot(t *testing.T) {
	snap := NewWorkloadSnapshot(LinguistProfile{LinguistID: 7, MaxConcurrent: 5, ActiveLoad: 2}, "Alice")
	if snap.FreeSlots != 3 {
		t.Fatalf("FreeSlots=%d want 3", snap.FreeSlots)
	}
	if snap.DisplayName != "Alice" || snap.LinguistID != 7 {
		t.Fatalf("unexpected snapshot: %+v", snap)
	}
}

func TestSessionValidity(t *testing.T) {
	now := fixedNow()
	s := Session{ExpiresAt: now.Add(time.Hour), RevokedAt: nil}
	if !s.Valid(now) {
		t.Fatal("unexpired session should be valid")
	}
	s.ExpiresAt = now.Add(-time.Hour)
	if s.Valid(now) {
		t.Fatal("expired session should be invalid")
	}
	revoked := now
	s = Session{ExpiresAt: now.Add(time.Hour), RevokedAt: &revoked}
	if s.Valid(now) {
		t.Fatal("revoked session should be invalid")
	}
}

func TestParseRole(t *testing.T) {
	for _, raw := range []string{"customer", "CUSTOMER", " linguist "} {
		if _, err := ParseRole(raw); err != nil {
			t.Errorf("ParseRole(%q) should succeed: %v", raw, err)
		}
	}
	if _, err := ParseRole("hacker"); !errors.Is(err, ErrInvalidRole) {
		t.Errorf("ParseRole(hacker) should be ErrInvalidRole, got %v", err)
	}
}
