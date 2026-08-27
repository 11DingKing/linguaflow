package httpapi

import (
	"net/http"

	"github.com/11DingKing/linguaflow/internal/domain"
	"github.com/11DingKing/linguaflow/internal/service"
)

// reviewRequest is the body of POST /api/v1/assignments/{id}/review.
type reviewRequest struct {
	Verdict string `json:"verdict"`
	Score   int    `json:"score"`
	Comment string `json:"comment"`
}

func (a *API) handleReview(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		badRequest(w, "invalid assignment id")
		return
	}
	var req reviewRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	actor, err := service.RequireActor(r.Context())
	if err != nil {
		writeError(w, err)
		return
	}
	review, err := a.svc.ReviewAssignment(r.Context(), actor, id, service.ReviewInput{
		Verdict: domain.ReviewVerdict(req.Verdict),
		Score:   req.Score,
		Comment: req.Comment,
	})
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, newReviewResponse(review))
}
