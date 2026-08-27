package httpapi

import (
	"net/http"
	"strconv"
	"time"

	"github.com/11DingKing/linguaflow/internal/domain"
	"github.com/11DingKing/linguaflow/internal/repository"
	"github.com/11DingKing/linguaflow/internal/service"
)

// createProjectRequest is the body of POST /api/v1/projects.
type createProjectRequest struct {
	Title      string `json:"title"`
	SourceLang string `json:"source_lang"`
	TargetLang string `json:"target_lang"`
	Priority   string `json:"priority"`
	Deadline   string `json:"deadline"`
	Documents  []struct {
		Filename string `json:"filename"`
		Content  string `json:"content"`
	} `json:"documents"`
}

func (a *API) handleCreateProject(w http.ResponseWriter, r *http.Request) {
	var req createProjectRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	deadline, err := time.Parse(time.RFC3339, req.Deadline)
	if err != nil {
		badRequest(w, "deadline must be an RFC3339 timestamp")
		return
	}
	priority := req.Priority
	if priority == "" {
		priority = domain.PriorityNormal
	}
	docs := make([]domain.DocumentInput, 0, len(req.Documents))
	for _, d := range req.Documents {
		docs = append(docs, domain.DocumentInput{Filename: d.Filename, Content: d.Content})
	}
	actor, err := service.RequireActor(r.Context())
	if err != nil {
		writeError(w, err)
		return
	}
	summary, err := a.svc.CreateProject(r.Context(), actor, domain.ProjectInput{
		Title:      req.Title,
		SourceLang: req.SourceLang,
		TargetLang: req.TargetLang,
		Priority:   priority,
		Deadline:   deadline,
		Documents:  docs,
	})
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, newProjectSummaryResponse(summary))
}

func (a *API) handleListProjects(w http.ResponseWriter, r *http.Request) {
	actor, err := service.RequireActor(r.Context())
	if err != nil {
		writeError(w, err)
		return
	}
	filter := repository.ProjectFilter{
		Status:   domain.ProjectStatus(r.URL.Query().Get("status")),
		Limit:    queryInt(r, "limit", 50),
		Offset:   queryInt(r, "offset", 0),
		SortBy:   r.URL.Query().Get("sort_by"),
		SortDesc: r.URL.Query().Get("sort") == "desc",
	}
	projects, total, err := a.svc.ListProjects(r.Context(), actor, filter)
	if err != nil {
		writeError(w, err)
		return
	}
	items := make([]projectResponse, 0, len(projects))
	for i := range projects {
		items = append(items, newProjectResponse(&projects[i]))
	}
	writeJSON(w, http.StatusOK, listResponse[projectResponse]{
		Items: items, Total: total, Limit: filter.Limit, Offset: filter.Offset,
	})
}

func (a *API) handleGetProject(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		badRequest(w, "invalid project id")
		return
	}
	actor, err := service.RequireActor(r.Context())
	if err != nil {
		writeError(w, err)
		return
	}
	summary, err := a.svc.GetProject(r.Context(), actor, id)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, newProjectSummaryResponse(summary))
}

func (a *API) handleSubmitProject(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		badRequest(w, "invalid project id")
		return
	}
	actor, err := service.RequireActor(r.Context())
	if err != nil {
		writeError(w, err)
		return
	}
	project, err := a.svc.SubmitProject(r.Context(), actor, id)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, newProjectResponse(project))
}

// pathID extracts the numeric {id} path parameter.
func pathID(r *http.Request) (int64, error) {
	return strconv.ParseInt(r.PathValue("id"), 10, 64)
}

// queryInt parses an integer query parameter with a default.
func queryInt(r *http.Request, name string, fallback int) int {
	raw := r.URL.Query().Get(name)
	if raw == "" {
		return fallback
	}
	value, err := strconv.Atoi(raw)
	if err != nil {
		return fallback
	}
	return value
}
