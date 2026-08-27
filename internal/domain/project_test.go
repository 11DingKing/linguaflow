package domain

import (
	"errors"
	"testing"
	"time"
)

func fixedNow() time.Time { return time.Date(2026, 8, 27, 12, 0, 0, 0, time.UTC) }

func validProjectInput() ProjectInput {
	return ProjectInput{
		Title:      "Quarterly report localization",
		SourceLang: "en",
		TargetLang: "zh",
		Priority:   PriorityNormal,
		Deadline:   fixedNow().Add(72 * time.Hour),
		Documents: []DocumentInput{
			{Filename: "a.txt", Content: "hello world"},
			{Filename: "b.txt", Content: "goodbye"},
		},
	}
}

func TestProjectInputValidate(t *testing.T) {
	now := fixedNow()
	if err := validProjectInput().Validate(now); err != nil {
		t.Fatalf("valid input should pass: %v", err)
	}
}

func TestProjectInputRejectsMissingTitle(t *testing.T) {
	in := validProjectInput()
	in.Title = ""
	if err := in.Validate(fixedNow()); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("expected ErrInvalidInput, got %v", err)
	}
}

func TestProjectInputRejectsSameLanguage(t *testing.T) {
	in := validProjectInput()
	in.TargetLang = "en"
	if err := in.Validate(fixedNow()); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("expected ErrInvalidInput, got %v", err)
	}
}

func TestProjectInputRejectsPastDeadline(t *testing.T) {
	in := validProjectInput()
	in.Deadline = fixedNow().Add(-time.Hour)
	if err := in.Validate(fixedNow()); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("expected ErrInvalidInput, got %v", err)
	}
}

func TestProjectInputRejectsEmptyDocuments(t *testing.T) {
	in := validProjectInput()
	in.Documents = nil
	if err := in.Validate(fixedNow()); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("expected ErrInvalidInput, got %v", err)
	}
}

func TestProjectInputRejectsBadDocument(t *testing.T) {
	in := validProjectInput()
	in.Documents = []DocumentInput{{Filename: "x.txt", Content: ""}}
	if err := in.Validate(fixedNow()); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("expected ErrInvalidInput, got %v", err)
	}
}

func TestValidPriority(t *testing.T) {
	for _, p := range []string{PriorityLow, PriorityNormal, PriorityHigh, PriorityUrgent} {
		if !ValidPriority(p) {
			t.Errorf("ValidPriority(%q) should be true", p)
		}
	}
	if ValidPriority("extreme") {
		t.Error("ValidPriority(extreme) should be false")
	}
}

func TestEmailValidation(t *testing.T) {
	for _, email := range []string{"a@b.com", "user.name+tag@example.co.uk"} {
		if !ValidEmail(email) {
			t.Errorf("ValidEmail(%q) should be true", email)
		}
	}
	for _, email := range []string{"", "nope", "a@", "@b.com", "a b@c.com", "a@localhost"} {
		if ValidEmail(email) {
			t.Errorf("ValidEmail(%q) should be false", email)
		}
	}
}
