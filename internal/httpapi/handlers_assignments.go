package httpapi

import (
	"net/http"
	"strconv"
	"time"

	"github.com/11DingKing/linguaflow/internal/domain"
	"github.com/11DingKing/linguaflow/internal/repository"
	"github.com/11DingKing/linguaflow/internal/service"
)

// assignRequest is the body of POST /api/v1/assignments.
type assignRequest struct {
	DocumentID int64  `json:"document_id"`
	LinguistID int64  `json:"linguist_id"`
	ReviewerID int64  `json:"reviewer_id"`
	DueAt      string `json:"due_at"`
}

func (a *API) handleAssign(w http.ResponseWriter, r *http.Request) {
	var req assignRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	dueAt, err := time.Parse(time.RFC3339, req.DueAt)
	if err != nil {
		badRequest(w, "due_at must be an RFC3339 timestamp")
		return
	}
	actor, err := service.RequireActor(r.Context())
	if err != nil {
		writeError(w, err)
		return
	}
	assignment, err := a.svc.AssignDocument(r.Context(), actor, service.AssignInput{
		DocumentID: req.DocumentID,
		LinguistID: req.LinguistID,
		ReviewerID: req.ReviewerID,
		DueAt:      dueAt,
	})
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, newAssignmentResponse(assignment))
}

func (a *API) handleListAssignments(w http.ResponseWriter, r *http.Request) {
	actor, err := service.RequireActor(r.Context())
	if err != nil {
		writeError(w, err)
		return
	}
	filter := repository.AssignmentFilter{
		LinguistID: queryInt64(r, "linguist_id"),
		ReviewerID: queryInt64(r, "reviewer_id"),
		ProjectID:  queryInt64(r, "project_id"),
		Status:     domain.AssignmentStatus(r.URL.Query().Get("status")),
		Limit:      queryInt(r, "limit", 50),
		Offset:     queryInt(r, "offset", 0),
	}
	assignments, err := a.svc.ListAssignments(r.Context(), actor, filter)
	if err != nil {
		writeError(w, err)
		return
	}
	items := make([]assignmentResponse, 0, len(assignments))
	for i := range assignments {
		items = append(items, newAssignmentResponse(&assignments[i]))
	}
	writeJSON(w, http.StatusOK, listResponse[assignmentResponse]{
		Items: items, Total: int64(len(items)), Limit: filter.Limit, Offset: filter.Offset,
	})
}

func (a *API) handleClaim(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		badRequest(w, "invalid assignment id")
		return
	}
	actor, err := service.RequireActor(r.Context())
	if err != nil {
		writeError(w, err)
		return
	}
	assignment, err := a.svc.ClaimAssignment(r.Context(), actor, id)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, newAssignmentResponse(assignment))
}

// translateRequest is the body of POST /api/v1/assignments/{id}/translate.
type translateRequest struct {
	Content string `json:"content"`
}

func (a *API) handleTranslate(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		badRequest(w, "invalid assignment id")
		return
	}
	var req translateRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	actor, err := service.RequireActor(r.Context())
	if err != nil {
		writeError(w, err)
		return
	}
	translation, err := a.svc.SubmitTranslation(r.Context(), actor, id, req.Content)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"id":            translation.ID,
		"assignment_id": translation.AssignmentID,
		"status":        string(translation.Status),
		"submitted_at":  translation.SubmittedAt,
	})
}

// queryInt64 parses an int64 query parameter (0 when absent or invalid).
func queryInt64(r *http.Request, name string) int64 {
	raw := r.URL.Query().Get(name)
	if raw == "" {
		return 0
	}
	value, err := strconv.ParseInt(raw, 10, 64)
	if err != nil {
		return 0
	}
	return value
}
