package pipelines

import (
	"errors"
	"net/http"
	"os"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"

	"github.com/starleapstudio/ai-devops/internal/api/auth/adapters/inbound"
	"github.com/starleapstudio/ai-devops/pkg/httpx"
	"github.com/starleapstudio/ai-devops/internal/api/projects/adapters/inbound"
	"github.com/starleapstudio/ai-devops/internal/api/repos/adapters/inbound"
)

type Handlers struct {
	Store    *Store
	Projects *projects.Store
}

func (h *Handlers) project(r *http.Request) (projects.Project, auth.User, error) {
	u, ok := auth.UserFromContext(r.Context())
	if !ok {
		return projects.Project{}, auth.User{}, auth.ErrUnauthorized
	}
	p, err := h.Projects.GetByKeyForUser(r.Context(), chi.URLParam(r, "key"), u.ID)
	return p, u, err
}

func (h *Handlers) ListPipelines(w http.ResponseWriter, r *http.Request) {
	p, _, err := h.project(r)
	if err != nil {
		writeProjErr(w, err)
		return
	}
	items, err := h.Store.ListPipelines(r.Context(), p.ID)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "无法列出管道")
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"items": items})
}

type createPipelineReq struct {
	RepoID        int64  `json:"repoId"`
	Name          string `json:"name"`
	YAMLPath      string `json:"yamlPath"`
	DefaultBranch string `json:"defaultBranch"`
}

func (h *Handlers) CreatePipeline(w http.ResponseWriter, r *http.Request) {
	p, _, err := h.project(r)
	if err != nil {
		writeProjErr(w, err)
		return
	}
	if !repos.CanWrite(p.MyRole) {
		httpx.Error(w, http.StatusForbidden, "需要 developer 或 admin")
		return
	}
	var req createPipelineReq
	if err := httpx.DecodeJSON(r, &req); err != nil {
		httpx.Error(w, http.StatusBadRequest, "无效的请求体")
		return
	}
	pipe, err := h.Store.CreatePipeline(r.Context(), p.ID, req.RepoID, req.Name, req.YAMLPath, req.DefaultBranch)
	if err != nil {
		if errors.Is(err, auth.ErrInvalidInput) {
			httpx.Error(w, http.StatusBadRequest, "名称不合法")
			return
		}
		if errors.Is(err, auth.ErrNotFound) {
			httpx.Error(w, http.StatusNotFound, "仓库不存在")
			return
		}
		if errors.Is(err, auth.ErrConflict) {
			httpx.Error(w, http.StatusConflict, "管道名称已存在")
			return
		}
		httpx.Error(w, http.StatusInternalServerError, "创建失败")
		return
	}
	httpx.JSON(w, http.StatusCreated, pipe)
}

func (h *Handlers) GetPipeline(w http.ResponseWriter, r *http.Request) {
	p, _, err := h.project(r)
	if err != nil {
		writeProjErr(w, err)
		return
	}
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		httpx.Error(w, http.StatusBadRequest, "无效的 id")
		return
	}
	pipe, err := h.Store.GetPipeline(r.Context(), p.ID, id)
	if err != nil {
		if errors.Is(err, auth.ErrNotFound) {
			httpx.Error(w, http.StatusNotFound, "管道不存在")
			return
		}
		httpx.Error(w, http.StatusInternalServerError, "查询失败")
		return
	}
	httpx.JSON(w, http.StatusOK, pipe)
}

type createRunReq struct {
	Branch string `json:"branch"`
}

func (h *Handlers) CreateRun(w http.ResponseWriter, r *http.Request) {
	p, _, err := h.project(r)
	if err != nil {
		writeProjErr(w, err)
		return
	}
	if !repos.CanWrite(p.MyRole) {
		httpx.Error(w, http.StatusForbidden, "需要 developer 或 admin")
		return
	}
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		httpx.Error(w, http.StatusBadRequest, "无效的 id")
		return
	}
	var req createRunReq
	_ = httpx.DecodeJSON(r, &req)
	result, err := h.Store.CreateManualRun(r.Context(), p.ID, id, req.Branch)
	if err != nil {
		if errors.Is(err, auth.ErrNotFound) {
			httpx.Error(w, http.StatusNotFound, "管道不存在")
			return
		}
		if errors.Is(err, auth.ErrInvalidInput) {
			httpx.Error(w, http.StatusBadRequest, err.Error())
			return
		}
		httpx.Error(w, http.StatusInternalServerError, "触发失败")
		return
	}
	httpx.JSON(w, http.StatusCreated, result.Run)
}

func (h *Handlers) ListRuns(w http.ResponseWriter, r *http.Request) {
	p, _, err := h.project(r)
	if err != nil {
		writeProjErr(w, err)
		return
	}
	recent := strings.EqualFold(r.URL.Query().Get("scope"), "recent") || r.URL.Query().Get("scope") == ""
	if strings.EqualFold(r.URL.Query().Get("scope"), "all") {
		recent = false
	}
	items, err := h.Store.ListRuns(r.Context(), p.ID, recent)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "无法列出运行")
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"items": items})
}

func (h *Handlers) GetRun(w http.ResponseWriter, r *http.Request) {
	p, _, err := h.project(r)
	if err != nil {
		writeProjErr(w, err)
		return
	}
	runID, err := strconv.ParseInt(chi.URLParam(r, "runId"), 10, 64)
	if err != nil {
		httpx.Error(w, http.StatusBadRequest, "无效的 runId")
		return
	}
	run, err := h.Store.GetRun(r.Context(), p.ID, runID)
	if err != nil {
		if errors.Is(err, auth.ErrNotFound) {
			httpx.Error(w, http.StatusNotFound, "运行不存在")
			return
		}
		httpx.Error(w, http.StatusInternalServerError, "查询失败")
		return
	}
	arts, err := h.Store.ListArtifacts(r.Context(), runID)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "查询产物失败")
		return
	}
	for i := range arts {
		arts[i].DownloadURL = "/api/v1/projects/" + p.Key + "/artifacts/" + strconv.FormatInt(arts[i].ID, 10) + "/download"
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"run": run, "artifacts": arts})
}

func (h *Handlers) GetRunLogs(w http.ResponseWriter, r *http.Request) {
	p, _, err := h.project(r)
	if err != nil {
		writeProjErr(w, err)
		return
	}
	runID, err := strconv.ParseInt(chi.URLParam(r, "runId"), 10, 64)
	if err != nil {
		httpx.Error(w, http.StatusBadRequest, "无效的 runId")
		return
	}
	if _, err := h.Store.GetRun(r.Context(), p.ID, runID); err != nil {
		if errors.Is(err, auth.ErrNotFound) {
			httpx.Error(w, http.StatusNotFound, "运行不存在")
			return
		}
		httpx.Error(w, http.StatusInternalServerError, "查询失败")
		return
	}
	step := 0
	if v := r.URL.Query().Get("step"); v != "" {
		step, _ = strconv.Atoi(v)
	}
	text, err := h.Store.ReadStepLog(r.Context(), runID, step)
	if err != nil {
		if errors.Is(err, auth.ErrNotFound) {
			httpx.Error(w, http.StatusNotFound, "步骤不存在")
			return
		}
		httpx.Error(w, http.StatusInternalServerError, "读取日志失败")
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"step": step, "content": text})
}

func (h *Handlers) DownloadArtifact(w http.ResponseWriter, r *http.Request) {
	p, _, err := h.project(r)
	if err != nil {
		writeProjErr(w, err)
		return
	}
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		httpx.Error(w, http.StatusBadRequest, "无效的 id")
		return
	}
	a, abs, err := h.Store.GetArtifact(r.Context(), p.ID, id)
	if err != nil {
		if errors.Is(err, auth.ErrNotFound) {
			httpx.Error(w, http.StatusNotFound, "产物不存在")
			return
		}
		httpx.Error(w, http.StatusInternalServerError, "查询失败")
		return
	}
	f, err := os.Open(abs)
	if err != nil {
		httpx.Error(w, http.StatusNotFound, "产物文件缺失")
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
		pr.Get("/projects/{key}/pipelines/{id}", h.GetPipeline)
		pr.Post("/projects/{key}/pipelines/{id}/runs", h.CreateRun)
		pr.Get("/projects/{key}/artifacts/{id}/download", h.DownloadArtifact)
	})
}

func writeProjErr(w http.ResponseWriter, err error) {
	if errors.Is(err, auth.ErrNotFound) {
		httpx.Error(w, http.StatusNotFound, "项目不存在或无权访问")
		return
	}
	if errors.Is(err, auth.ErrUnauthorized) {
		httpx.Error(w, http.StatusUnauthorized, "未登录")
		return
	}
	httpx.Error(w, http.StatusInternalServerError, "查询失败")
}
