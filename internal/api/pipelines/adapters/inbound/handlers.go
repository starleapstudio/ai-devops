package pipelines

import (
	"net/http"
	"os"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"

	"github.com/starleapstudio/ai-devops/internal/api/auth/adapters/inbound"
	pipeapp "github.com/starleapstudio/ai-devops/internal/api/pipelines/application"
	"github.com/starleapstudio/ai-devops/internal/api/shared/domain"
	"github.com/starleapstudio/ai-devops/pkg/httpx"
)

// Handlers is the inbound HTTP adapter for pipelines; depends only on the
// PipelinesService application port implementation.
type Handlers struct {
	Svc *pipeapp.PipelinesService
}

func (h *Handlers) userID(r *http.Request) (int64, bool) {
	u, ok := auth.UserFromContext(r.Context())
	return u.ID, ok
}

func (h *Handlers) key(r *http.Request) string { return chi.URLParam(r, "key") }

func (h *Handlers) ListPipelines(w http.ResponseWriter, r *http.Request) {
	uid, ok := h.userID(r)
	if !ok {
		httpx.WriteErr(w, domain.ErrUnauthorized)
		return
	}
	items, err := h.Svc.ListPipelines(r.Context(), h.key(r), uid)
	if err != nil {
		httpx.WriteErr(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"items": toPipelineViews(items)})
}

type createPipelineReq struct {
	RepoID        int64  `json:"repoId"`
	Name          string `json:"name"`
	YAMLPath      string `json:"yamlPath"`
	DefaultBranch string `json:"defaultBranch"`
}

func (h *Handlers) CreatePipeline(w http.ResponseWriter, r *http.Request) {
	uid, ok := h.userID(r)
	if !ok {
		httpx.WriteErr(w, domain.ErrUnauthorized)
		return
	}
	var req createPipelineReq
	if err := httpx.DecodeJSON(r, &req); err != nil {
		httpx.WriteErr(w, domain.ErrInvalidInput.Wrap(err))
		return
	}
	pipe, err := h.Svc.CreatePipeline(r.Context(), h.key(r), uid, req.RepoID, req.Name, req.YAMLPath, req.DefaultBranch)
	if err != nil {
		httpx.WriteErr(w, err)
		return
	}
	httpx.JSON(w, http.StatusCreated, toPipelineView(pipe))
}

func (h *Handlers) GetPipeline(w http.ResponseWriter, r *http.Request) {
	uid, ok := h.userID(r)
	if !ok {
		httpx.WriteErr(w, domain.ErrUnauthorized)
		return
	}
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		httpx.WriteErr(w, domain.ErrInvalidInput.Wrap(err))
		return
	}
	pipe, err := h.Svc.GetPipeline(r.Context(), h.key(r), uid, id)
	if err != nil {
		httpx.WriteErr(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, toPipelineView(pipe))
}

type createRunReq struct {
	Branch string `json:"branch"`
}

func (h *Handlers) CreateRun(w http.ResponseWriter, r *http.Request) {
	uid, ok := h.userID(r)
	if !ok {
		httpx.WriteErr(w, domain.ErrUnauthorized)
		return
	}
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		httpx.WriteErr(w, domain.ErrInvalidInput.Wrap(err))
		return
	}
	var req createRunReq
	_ = httpx.DecodeJSON(r, &req)
	run, err := h.Svc.TriggerManual(r.Context(), h.key(r), uid, id, req.Branch)
	if err != nil {
		httpx.WriteErr(w, err)
		return
	}
	httpx.JSON(w, http.StatusCreated, toRunView(run))
}

func (h *Handlers) ListRuns(w http.ResponseWriter, r *http.Request) {
	uid, ok := h.userID(r)
	if !ok {
		httpx.WriteErr(w, domain.ErrUnauthorized)
		return
	}
	recent := strings.EqualFold(r.URL.Query().Get("scope"), "recent") || r.URL.Query().Get("scope") == ""
	if strings.EqualFold(r.URL.Query().Get("scope"), "all") {
		recent = false
	}
	items, err := h.Svc.ListRuns(r.Context(), h.key(r), uid, recent)
	if err != nil {
		httpx.WriteErr(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"items": toRunViews(items)})
}

func (h *Handlers) GetRun(w http.ResponseWriter, r *http.Request) {
	uid, ok := h.userID(r)
	if !ok {
		httpx.WriteErr(w, domain.ErrUnauthorized)
		return
	}
	runID, err := strconv.ParseInt(chi.URLParam(r, "runId"), 10, 64)
	if err != nil {
		httpx.WriteErr(w, domain.ErrInvalidInput.Wrap(err))
		return
	}
	run, arts, err := h.Svc.GetRun(r.Context(), h.key(r), uid, runID)
	if err != nil {
		httpx.WriteErr(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"run": toRunView(run), "artifacts": toArtifactViews(arts)})
}

func (h *Handlers) GetRunLogs(w http.ResponseWriter, r *http.Request) {
	uid, ok := h.userID(r)
	if !ok {
		httpx.WriteErr(w, domain.ErrUnauthorized)
		return
	}
	runID, err := strconv.ParseInt(chi.URLParam(r, "runId"), 10, 64)
	if err != nil {
		httpx.WriteErr(w, domain.ErrInvalidInput.Wrap(err))
		return
	}
	step := 0
	if v := r.URL.Query().Get("step"); v != "" {
		step, _ = strconv.Atoi(v)
	}
	text, err := h.Svc.ReadRunLog(r.Context(), h.key(r), uid, runID, step)
	if err != nil {
		httpx.WriteErr(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"step": step, "content": text})
}

func (h *Handlers) CancelRun(w http.ResponseWriter, r *http.Request) {
	uid, ok := h.userID(r)
	if !ok {
		httpx.WriteErr(w, domain.ErrUnauthorized)
		return
	}
	runID, err := strconv.ParseInt(chi.URLParam(r, "runId"), 10, 64)
	if err != nil {
		httpx.WriteErr(w, domain.ErrInvalidInput.Wrap(err))
		return
	}
	run, err := h.Svc.CancelRun(r.Context(), h.key(r), uid, runID)
	if err != nil {
		httpx.WriteErr(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, toRunView(run))
}

func (h *Handlers) Rerun(w http.ResponseWriter, r *http.Request) {
	uid, ok := h.userID(r)
	if !ok {
		httpx.WriteErr(w, domain.ErrUnauthorized)
		return
	}
	runID, err := strconv.ParseInt(chi.URLParam(r, "runId"), 10, 64)
	if err != nil {
		httpx.WriteErr(w, domain.ErrInvalidInput.Wrap(err))
		return
	}
	run, err := h.Svc.Rerun(r.Context(), h.key(r), uid, runID)
	if err != nil {
		httpx.WriteErr(w, err)
		return
	}
	httpx.JSON(w, http.StatusCreated, toRunView(run))
}

func (h *Handlers) DownloadArtifact(w http.ResponseWriter, r *http.Request) {
	uid, ok := h.userID(r)
	if !ok {
		httpx.WriteErr(w, domain.ErrUnauthorized)
		return
	}
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		httpx.WriteErr(w, domain.ErrInvalidInput.Wrap(err))
		return
	}
	a, abs, err := h.Svc.GetArtifact(r.Context(), h.key(r), uid, id)
	if err != nil {
		httpx.WriteErr(w, err)
		return
	}
	f, err := os.Open(abs)
	if err != nil {
		httpx.WriteErr(w, domain.ErrNotFound.Wrap(err))
		return
	}
	defer f.Close()
	w.Header().Set("Content-Type", a.ContentType)
	w.Header().Set("Content-Disposition", `attachment; filename="`+a.Name+`"`)
	http.ServeContent(w, r, a.Name, a.CreatedAt, f)
}

func (h *Handlers) Routes(r chi.Router, mw *auth.Middleware) {
	r.Group(func(pr chi.Router) {
		pr.Use(mw.RequireUser)
		pr.Get("/projects/{key}/pipelines", h.ListPipelines)
		pr.Post("/projects/{key}/pipelines", h.CreatePipeline)
		// static "runs" before {id} so chi does not treat it as an id
		pr.Get("/projects/{key}/pipelines/runs", h.ListRuns)
		pr.Get("/projects/{key}/pipelines/runs/{runId}", h.GetRun)
		pr.Get("/projects/{key}/pipelines/runs/{runId}/logs", h.GetRunLogs)
		pr.Post("/projects/{key}/pipelines/runs/{runId}/cancel", h.CancelRun)
		pr.Post("/projects/{key}/pipelines/runs/{runId}/rerun", h.Rerun)
		pr.Get("/projects/{key}/pipelines/{id}", h.GetPipeline)
		pr.Post("/projects/{key}/pipelines/{id}/runs", h.CreateRun)
		pr.Get("/projects/{key}/artifacts/{id}/download", h.DownloadArtifact)
	})
}
