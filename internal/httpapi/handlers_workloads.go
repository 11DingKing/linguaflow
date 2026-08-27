package httpapi

import (
	"net/http"
	"strconv"

	"github.com/11DingKing/linguaflow/internal/service"
)

// pathLinguistID extracts the {linguist_id} path parameter.
func pathLinguistID(r *http.Request) (int64, error) {
	return strconv.ParseInt(r.PathValue("linguist_id"), 10, 64)
}

func (a *API) handleListWorkloads(w http.ResponseWriter, r *http.Request) {
	actor, err := service.RequireActor(r.Context())
	if err != nil {
		writeError(w, err)
		return
	}
	workloads, err := a.svc.ListWorkloads(r.Context(), actor)
	if err != nil {
		writeError(w, err)
		return
	}
	items := make([]workloadResponse, 0, len(workloads))
	for _, wl := range workloads {
		items = append(items, newWorkloadResponse(wl))
	}
	writeJSON(w, http.StatusOK, listResponse[workloadResponse]{
		Items: items, Total: int64(len(items)),
	})
}

// setMaxConcurrentRequest is the body of PUT /api/v1/workloads/{linguist_id}.
type setMaxConcurrentRequest struct {
	MaxConcurrent int `json:"max_concurrent"`
}

func (a *API) handleSetMaxConcurrent(w http.ResponseWriter, r *http.Request) {
	linguistID, err := pathLinguistID(r)
	if err != nil {
		badRequest(w, "invalid linguist id")
		return
	}
	var req setMaxConcurrentRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	actor, err := service.RequireActor(r.Context())
	if err != nil {
		writeError(w, err)
		return
	}
	profile, err := a.svc.SetMaxConcurrent(r.Context(), actor, linguistID, req.MaxConcurrent)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"linguist_id":    profile.LinguistID,
		"max_concurrent": profile.MaxConcurrent,
		"active_load":    profile.ActiveLoad,
		"completed_count": profile.CompletedCount,
	})
}
