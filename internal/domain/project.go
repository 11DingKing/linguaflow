package domain

import (
	"time"
)

// Project is a translation/localization job submitted by a customer. Its
// lifecycle is governed by the ProjectStatus state machine.
type Project struct {
	ID           int64
	CustomerID   int64
	Title        string
	SourceLang   string
	TargetLang   string
	Status       ProjectStatus
	Priority     string
	Deadline     time.Time
	TotalWords   int64
	CreatedAt    time.Time
	UpdatedAt    time.Time
	Version      int64
}

// ProjectPriority values order the scheduling of work.
const (
	PriorityLow    = "low"
	PriorityNormal = "normal"
	PriorityHigh   = "high"
	PriorityUrgent = "urgent"
)

// ValidPriority reports whether the priority string is known.
func ValidPriority(p string) bool {
	switch p {
	case PriorityLow, PriorityNormal, PriorityHigh, PriorityUrgent:
		return true
	default:
		return false
	}
}

// Document is a single source document attached to a project.
type Document struct {
	ID          int64
	ProjectID   int64
	Filename    string
	Content     string
	WordCount   int64
	ContentHash string
	Status      DocumentStatus
	CreatedAt   time.Time
	UpdatedAt   time.Time
	Version     int64
}

// DocumentInput captures the fields needed to create a document.
type DocumentInput struct {
	Filename string
	Content  string
}

// Validate checks the document input for obvious problems, returning a wrapped
// error on failure. Word count and content hash are derived by the service
// layer so that they remain consistent with the persisted content.
func (d DocumentInput) Validate() error {
	if len(d.Filename) == 0 {
		return errInvalid("document filename is required")
	}
	if len(d.Content) == 0 {
		return errInvalid("document content is empty")
	}
	return nil
}

// ProjectInput captures the fields needed to create a project.
type ProjectInput struct {
	Title      string
	SourceLang string
	TargetLang string
	Priority   string
	Deadline   time.Time
	Documents  []DocumentInput
}

// Validate checks the project input for structural problems.
func (p ProjectInput) Validate(now time.Time) error {
	if len(p.Title) == 0 {
		return errInvalid("project title is required")
	}
	if p.SourceLang == "" || p.TargetLang == "" {
		return errInvalid("source and target languages are required")
	}
	if p.SourceLang == p.TargetLang {
		return errInvalid("source and target languages must differ")
	}
	if !ValidPriority(p.Priority) {
		return errInvalid("unknown priority")
	}
	if !p.Deadline.After(now) {
		return errInvalid("deadline must be in the future")
	}
	if len(p.Documents) == 0 {
		return errInvalid("at least one document is required")
	}
	for _, doc := range p.Documents {
		if err := doc.Validate(); err != nil {
			return err
		}
	}
	return nil
}
