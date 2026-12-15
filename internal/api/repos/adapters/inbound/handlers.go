package repos

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	"github.com/starleapstudio/ai-devops/internal/api/auth/adapters/inbound"
	"github.com/starleapstudio/ai-devops/internal/api/repos/adapters/outbound/gitstore"
	"github.com/starleapstudio/ai-devops/pkg/httpx"
	"github.com/starleapstudio/ai-devops/internal/api/projects/adapters/inbound"
)

type Handlers struct {
	Repos     *Store
	Projects *projects.Store
}

type createRepoReq struct {
	Name          string `json:"name"`
	DefaultBranch string `json:"defaultBranch"`
}

func (h *Handlers) projectForUser(r *http.Request) (projects.Project, auth.User, error) {
	u, ok := auth.UserFromContext(r.Context())
	if !ok {
		return projects.Project{}, auth.User{}, auth.ErrUnauthorized
	}
	key := chi.URLParam(r, "key")
	p, err := h.Projects.GetByKeyForUser(r.Context(), key, u.ID)
	return p, u, err
}

func (h *Handlers) List(w http.ResponseWriter, r *http.Request) {
	p, _, err := h.projectForUser(r)
	if err != nil {
		writeProjectErr(w, err)
		return
	}
	items, err := h.Repos.List(r.Context(), p.ID, p.Key)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "无法列出仓库")
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"items": items})
}

func (h *Handlers) Create(w http.ResponseWriter, r *http.Request) {
	p, _, err := h.projectForUser(r)
	if err != nil {
		writeProjectErr(w, err)
		return
	}
	if !CanWrite(p.MyRole) {
		httpx.Error(w, http.StatusForbidden, "需要 developer 或 admin")
		return
	}
	var req createRepoReq
	if err := httpx.DecodeJSON(r, &req); err != nil {
		httpx.Error(w, http.StatusBadRequest, "无效的请求体")
		return
	}
	repo, err := h.Repos.Create(r.Context(), p.ID, p.Key, req.Name, req.DefaultBranch)
	if err != nil {
		if errors.Is(err, auth.ErrInvalidInput) {
			httpx.Error(w, http.StatusBadRequest, "仓库名不合法")
			return
		}
		if errors.Is(err, auth.ErrConflict) {
			httpx.Error(w, http.StatusConflict, "仓库已存在")
			return
		}
		httpx.Error(w, http.StatusInternalServerError, "创建失败: "+err.Error())
		return
	}
	httpx.JSON(w, http.StatusCreated, repo)
}

func (h *Handlers) Get(w http.ResponseWriter, r *http.Request) {
	p, _, err := h.projectForUser(r)
	if err != nil {
		writeProjectErr(w, err)
		return
	}
	name := chi.URLParam(r, "repo")
	repo, err := h.Repos.GetByName(r.Context(), p.ID, p.Key, name)
	if err != nil {
		if errors.Is(err, auth.ErrNotFound) {
			httpx.Error(w, http.StatusNotFound, "仓库不存在")
			return
		}
		httpx.Error(w, http.StatusInternalServerError, "查询失败")
		return
	}
	httpx.JSON(w, http.StatusOK, repo)
}

func (h *Handlers) Tree(w http.ResponseWriter, r *http.Request) {
	p, _, err := h.projectForUser(r)
	if err != nil {
		writeProjectErr(w, err)
		return
	}
	repo, err := h.Repos.GetByName(r.Context(), p.ID, p.Key, chi.URLParam(r, "repo"))
	if err != nil {
		writeRepoErr(w, err)
		return
	}
	ref := r.URL.Query().Get("ref")
	if ref == "" {
		ref = repo.DefaultBranch
	}
	path := r.URL.Query().Get("path")
	entries, err := gitstore.ListTree(h.Repos.AbsPath(repo.DiskPath), ref, path)
	if err != nil {
		if errors.Is(err, gitstore.ErrNotFound) {
			httpx.Error(w, http.StatusNotFound, err.Error())
			return
		}
		httpx.Error(w, http.StatusInternalServerError, "读取目录失败")
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{
		"ref":     ref,
		"path":    path,
		"entries": entries,
	})
}

func (h *Handlers) Blob(w http.ResponseWriter, r *http.Request) {
	p, _, err := h.projectForUser(r)
	if err != nil {
		writeProjectErr(w, err)
		return
	}
	repo, err := h.Repos.GetByName(r.Context(), p.ID, p.Key, chi.URLParam(r, "repo"))
	if err != nil {
		writeRepoErr(w, err)
		return
	}
	ref := r.URL.Query().Get("ref")
	if ref == "" {
		ref = repo.DefaultBranch
	}
	path := r.URL.Query().Get("path")
	blob, err := gitstore.ReadBlob(h.Repos.AbsPath(repo.DiskPath), ref, path)
	if err != nil {
		if errors.Is(err, gitstore.ErrNotFound) {
			httpx.Error(w, http.StatusNotFound, err.Error())
			return
		}
		httpx.Error(w, http.StatusInternalServerError, "读取文件失败")
		return
	}
	httpx.JSON(w, http.StatusOK, blob)
}

func (h *Handlers) Commits(w http.ResponseWriter, r *http.Request) {
	p, _, err := h.projectForUser(r)
	if err != nil {
		writeProjectErr(w, err)
		return
	}
	repo, err := h.Repos.GetByName(r.Context(), p.ID, p.Key, chi.URLParam(r, "repo"))
	if err != nil {
		writeRepoErr(w, err)
		return
	}
	ref := r.URL.Query().Get("ref")
	if ref == "" {
		ref = repo.DefaultBranch
	}
	limit := 50
	if v := r.URL.Query().Get("limit"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			limit = n
		}
	}
	items, err := gitstore.ListCommits(h.Repos.AbsPath(repo.DiskPath), ref, limit)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "读取提交失败")
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"ref": ref, "items": items})
}

func (h *Handlers) Branches(w http.ResponseWriter, r *http.Request) {
	p, _, err := h.projectForUser(r)
	if err != nil {
		writeProjectErr(w, err)
		return
	}
	repo, err := h.Repos.GetByName(r.Context(), p.ID, p.Key, chi.URLParam(r, "repo"))
	if err != nil {
		writeRepoErr(w, err)
		return
	}
	items, err := gitstore.ListBranches(h.Repos.AbsPath(repo.DiskPath))
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "读取分支失败")
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"items": items})
}

func (h *Handlers) Routes(r chi.Router, mw *auth.Middleware) {
	r.Group(func(pr chi.Router) {
		pr.Use(mw.RequireUser)
		pr.Get("/projects/{key}/repos", h.List)
		pr.Post("/projects/{key}/repos", h.Create)
		pr.Get("/projects/{key}/repos/{repo}", h.Get)
		pr.Get("/projects/{key}/repos/{repo}/tree", h.Tree)
		pr.Get("/projects/{key}/repos/{repo}/blob", h.Blob)
		pr.Get("/projects/{key}/repos/{repo}/commits", h.Commits)
		pr.Get("/projects/{key}/repos/{repo}/branches", h.Branches)
	})
}

func writeProjectErr(w http.ResponseWriter, err error) {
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

func writeRepoErr(w http.ResponseWriter, err error) {
	if errors.Is(err, auth.ErrNotFound) {
		httpx.Error(w, http.StatusNotFound, "仓库不存在")
		return
	}
	httpx.Error(w, http.StatusInternalServerError, "查询失败")
}
