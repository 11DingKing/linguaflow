package domain

import (
	"time"
)

// Assignment links a single document to a linguist (and later a reviewer) for a
// specific stage of work. It is the unit of concurrent capacity accounting.
type Assignment struct {
	ID         int64
	ProjectID  int64
	DocumentID int64
	LinguistID int64
	ReviewerID int64
	Status     AssignmentStatus
	AssignedAt time.Time
	DueAt      time.Time
	ClaimedAt  *time.Time
	SubmittedAt *time.Time
	CompletedAt *time.Time
	CreatedAt  time.Time
	UpdatedAt  time.Time
	Version    int64
}

// AssignableTo reports whether the assignment can be handed to a linguist at
// the moment captured by its current status.
func (a Assignment) AssignableTo() bool { return a.Status == AssignmentPending }

// Overdue reports whether the assignment has passed its due instant without
// reaching a terminal status.
func (a Assignment) Overdue(now time.Time) bool {
	return !a.Status.Terminal() && now.After(a.DueAt)
}

// Translation is the deliverable text produced for an assignment. Only the most
// recent submitted translation is considered authoritative during review.
type Translation struct {
	ID           int64
	AssignmentID int64
	LinguistID   int64
	Content      string
	Status       TranslationStatus
	SubmittedAt  *time.Time
	CreatedAt    time.Time
	UpdatedAt    time.Time
	Version      int64
}

// Review is the quality decision a reviewer attaches to a submitted translation.
type Review struct {
	ID           int64
	AssignmentID int64
	ReviewerID   int64
	Verdict      ReviewVerdict
	Score        int
	Comment      string
	CreatedAt    time.Time
	UpdatedAt    time.Time
	Version      int64
}

// MinReviewScore and MaxReviewScore bound the quality score a reviewer may assign.
const (
	MinReviewScore = 1
	MaxReviewScore = 5
)

// ValidScore reports whether a score is within the allowed range.
func ValidScore(score int) bool { return score >= MinReviewScore && score <= MaxReviewScore }
