package httpapi

import (
	"time"

	"github.com/11DingKing/linguaflow/internal/domain"
	"github.com/11DingKing/linguaflow/internal/service"
)

// userResponse is the public view of an account; the password hash is omitted.
type userResponse struct {
	ID          int64     `json:"id"`
	Email       string    `json:"email"`
	DisplayName string    `json:"display_name"`
	Role        string    `json:"role"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func newUserResponse(u *domain.User) userResponse {
	return userResponse{
		ID:          u.ID,
		Email:       u.Email,
		DisplayName: u.DisplayName,
		Role:        string(u.Role),
		Status:      u.Status,
		CreatedAt:   u.CreatedAt,
		UpdatedAt:   u.UpdatedAt,
	}
}

// sessionResponse is the login/me payload with the raw token.
type sessionResponse struct {
	Token     string       `json:"token"`
	ExpiresAt time.Time    `json:"expires_at"`
	User      userResponse `json:"user"`
}

// projectResponse is the public view of a project.
type projectResponse struct {
	ID         int64     `json:"id"`
	CustomerID int64     `json:"customer_id"`
	Title      string    `json:"title"`
	SourceLang string    `json:"source_lang"`
	TargetLang string    `json:"target_lang"`
	Status     string    `json:"status"`
	Priority   string    `json:"priority"`
	Deadline   time.Time `json:"deadline"`
	TotalWords int64     `json:"total_words"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
	Version    int64     `json:"version"`
}

func newProjectResponse(p *domain.Project) projectResponse {
	return projectResponse{
		ID:         p.ID,
		CustomerID: p.CustomerID,
		Title:      p.Title,
		SourceLang: p.SourceLang,
		TargetLang: p.TargetLang,
		Status:     string(p.Status),
		Priority:   p.Priority,
		Deadline:   p.Deadline,
		TotalWords: p.TotalWords,
		CreatedAt:  p.CreatedAt,
		UpdatedAt:  p.UpdatedAt,
		Version:    p.Version,
	}
}

// documentResponse is the public view of a source document; the raw content is
// included so reviewers and linguists can read it.
type documentResponse struct {
	ID          int64     `json:"id"`
	ProjectID   int64     `json:"project_id"`
	Filename    string    `json:"filename"`
	WordCount   int64     `json:"word_count"`
	ContentHash string    `json:"content_hash"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func newDocumentResponse(d *domain.Document) documentResponse {
	return documentResponse{
		ID:          d.ID,
		ProjectID:   d.ProjectID,
		Filename:    d.Filename,
		WordCount:   d.WordCount,
		ContentHash: d.ContentHash,
		Status:      string(d.Status),
		CreatedAt:   d.CreatedAt,
		UpdatedAt:   d.UpdatedAt,
	}
}

// projectSummaryResponse pairs a project with its documents.
type projectSummaryResponse struct {
	Project   projectResponse    `json:"project"`
	Documents []documentResponse `json:"documents"`
}

func newProjectSummaryResponse(summary *service.ProjectSummary) projectSummaryResponse {
	docs := make([]documentResponse, 0, len(summary.Documents))
	for i := range summary.Documents {
		docs = append(docs, newDocumentResponse(&summary.Documents[i]))
	}
	return projectSummaryResponse{
		Project:   newProjectResponse(&summary.Project),
		Documents: docs,
	}
}

// assignmentResponse is the public view of an assignment.
type assignmentResponse struct {
	ID          int64      `json:"id"`
	ProjectID   int64      `json:"project_id"`
	DocumentID  int64      `json:"document_id"`
	LinguistID  int64      `json:"linguist_id"`
	ReviewerID  int64      `json:"reviewer_id"`
	Status      string     `json:"status"`
	AssignedAt  time.Time  `json:"assigned_at"`
	DueAt       time.Time  `json:"due_at"`
	ClaimedAt   *time.Time `json:"claimed_at"`
	SubmittedAt *time.Time `json:"submitted_at"`
	CompletedAt *time.Time `json:"completed_at"`
	Version     int64      `json:"version"`
}

func newAssignmentResponse(a *domain.Assignment) assignmentResponse {
	return assignmentResponse{
		ID:          a.ID,
		ProjectID:   a.ProjectID,
		DocumentID:  a.DocumentID,
		LinguistID:  a.LinguistID,
		ReviewerID:  a.ReviewerID,
		Status:      string(a.Status),
		AssignedAt:  a.AssignedAt,
		DueAt:       a.DueAt,
		ClaimedAt:   a.ClaimedAt,
		SubmittedAt: a.SubmittedAt,
		CompletedAt: a.CompletedAt,
		Version:     a.Version,
	}
}

// reviewResponse is the public view of a review.
type reviewResponse struct {
	ID           int64     `json:"id"`
	AssignmentID int64     `json:"assignment_id"`
	ReviewerID   int64     `json:"reviewer_id"`
	Verdict      string    `json:"verdict"`
	Score        int       `json:"score"`
	Comment      string    `json:"comment"`
	CreatedAt    time.Time `json:"created_at"`
}

func newReviewResponse(r *domain.Review) reviewResponse {
	return reviewResponse{
		ID:           r.ID,
		AssignmentID: r.AssignmentID,
		ReviewerID:   r.ReviewerID,
		Verdict:      string(r.Verdict),
		Score:        r.Score,
		Comment:      r.Comment,
		CreatedAt:    r.CreatedAt,
	}
}

// workloadResponse is the public view of a linguist capacity snapshot.
type workloadResponse struct {
	LinguistID    int64  `json:"linguist_id"`
	DisplayName   string `json:"display_name"`
	MaxConcurrent int    `json:"max_concurrent"`
	ActiveLoad    int    `json:"active_load"`
	FreeSlots     int    `json:"free_slots"`
}

func newWorkloadResponse(w domain.WorkloadSnapshot) workloadResponse {
	return workloadResponse{
		LinguistID:    w.LinguistID,
		DisplayName:   w.DisplayName,
		MaxConcurrent: w.MaxConcurrent,
		ActiveLoad:    w.ActiveLoad,
		FreeSlots:     w.FreeSlots,
	}
}

// listResponse is the generic paginated list envelope.
type listResponse[T any] struct {
	Items  []T   `json:"items"`
	Total  int64 `json:"total"`
	Limit  int   `json:"limit"`
	Offset int   `json:"offset"`
}
