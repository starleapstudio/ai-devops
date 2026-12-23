package repos

import (
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	"github.com/starleapstudio/ai-devops/internal/api/auth/adapters/inbound"
	reposapp "github.com/starleapstudio/ai-devops/internal/api/repos/application"
	"github.com/starleapstudio/ai-devops/internal/api/shared/domain"
	"github.com/starleapstudio/ai-devops/pkg/httpx"
)

// Handlers is the inbound HTTP adapter for repos; depends only on the
// ReposService application port implementation.
type Handlers struct {
	Svc *reposapp.ReposService
}

type createRepoReq struct {
	Name          string `json:"name"`
	DefaultBranch string `json:"defaultBranch"`
}

func (h *Handlers) userID(r *http.Request) (int64, bool) {
	u, ok := auth.UserFromContext(r.Context())
	return u.ID, ok
}

func (h *Handlers) key(r *http.Request) string { return chi.URLParam(r, "key") }

func (h *Handlers) List(w http.ResponseWriter, r *http.Request) {
	uid, ok := h.userID(r)
	if !ok {
		httpx.WriteErr(w, domain.ErrUnauthorized)
		return
	}
	items, err := h.Svc.List(r.Context(), h.key(r), uid)
	if err != nil {
		httpx.WriteErr(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"items": toRepoViews(items)})
}

func (h *Handlers) Create(w http.ResponseWriter, r *http.Request) {
	uid, ok := h.userID(r)
	if !ok {
		httpx.WriteErr(w, domain.ErrUnauthorized)
		return
	}
	var req createRepoReq
	if err := httpx.DecodeJSON(r, &req); err != nil {
		httpx.WriteErr(w, domain.ErrInvalidInput.Wrap(err))
		return
	}
	repo, err := h.Svc.Create(r.Context(), h.key(r), uid, req.Name, req.DefaultBranch)
	if err != nil {
		httpx.WriteErr(w, err)
		return
	}
	httpx.JSON(w, http.StatusCreated, toRepoView(repo))
}

func (h *Handlers) Get(w http.ResponseWriter, r *http.Request) {
	uid, ok := h.userID(r)
	if !ok {
		httpx.WriteErr(w, domain.ErrUnauthorized)
		return
	}
	repo, err := h.Svc.GetByName(r.Context(), h.key(r), uid, chi.URLParam(r, "repo"))
	if err != nil {
		httpx.WriteErr(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, toRepoView(repo))
}

func (h *Handlers) Tree(w http.ResponseWriter, r *http.Request) {
	uid, ok := h.userID(r)
	if !ok {
		httpx.WriteErr(w, domain.ErrUnauthorized)
		return
	}
	ref := r.URL.Query().Get("ref")
	path := r.URL.Query().Get("path")
	entries, ref, err := h.Svc.Tree(r.Context(), h.key(r), uid, chi.URLParam(r, "repo"), ref, path)
	if err != nil {
		httpx.WriteErr(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{
		"ref":     ref,
		"path":    path,
		"entries": entries,
	})
}

func (h *Handlers) Blob(w http.ResponseWriter, r *http.Request) {
	uid, ok := h.userID(r)
	if !ok {
		httpx.WriteErr(w, domain.ErrUnauthorized)
		return
	}
	ref := r.URL.Query().Get("ref")
	path := r.URL.Query().Get("path")
	blob, ref, err := h.Svc.Blob(r.Context(), h.key(r), uid, chi.URLParam(r, "repo"), ref, path)
	if err != nil {
		httpx.WriteErr(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, blob)
}

func (h *Handlers) Commits(w http.ResponseWriter, r *http.Request) {
	uid, ok := h.userID(r)
	if !ok {
		httpx.WriteErr(w, domain.ErrUnauthorized)
		return
	}
	ref := r.URL.Query().Get("ref")
	limit := 50
	if v := r.URL.Query().Get("limit"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			limit = n
		}
	}
	items, ref, err := h.Svc.Commits(r.Context(), h.key(r), uid, chi.URLParam(r, "repo"), ref, limit)
	if err != nil {
		httpx.WriteErr(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"ref": ref, "items": items})
}

func (h *Handlers) commitSHA(r *http.Request) string { return chi.URLParam(r, "sha") }

func (h *Handlers) GetCommit(w http.ResponseWriter, r *http.Request) {
	uid, ok := h.userID(r)
	if !ok {
		httpx.WriteErr(w, domain.ErrUnauthorized)
		return
	}
	info, err := h.Svc.GetCommit(r.Context(), h.key(r), uid, chi.URLParam(r, "repo"), h.commitSHA(r))
	if err != nil {
		httpx.WriteErr(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, info)
}

func (h *Handlers) CommitDiff(w http.ResponseWriter, r *http.Request) {
	uid, ok := h.userID(r)
	if !ok {
		httpx.WriteErr(w, domain.ErrUnauthorized)
		return
	}
	diff, info, err := h.Svc.CommitDiff(r.Context(), h.key(r), uid, chi.URLParam(r, "repo"), h.commitSHA(r))
	if err != nil {
		httpx.WriteErr(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"sha": info.SHA, "diff": diff})
}

func (h *Handlers) Branches(w http.ResponseWriter, r *http.Request) {
	uid, ok := h.userID(r)
	if !ok {
		httpx.WriteErr(w, domain.ErrUnauthorized)
		return
	}
	items, err := h.Svc.Branches(r.Context(), h.key(r), uid, chi.URLParam(r, "repo"))
	if err != nil {
		httpx.WriteErr(w, err)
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
		pr.Get("/projects/{key}/repos/{repo}/commits/{sha}", h.GetCommit)
		pr.Get("/projects/{key}/repos/{repo}/commits/{sha}/diff", h.CommitDiff)
		pr.Get("/projects/{key}/repos/{repo}/branches", h.Branches)
		pr.Get("/projects/{key}/repo-permissions", h.ListAllRepoPermissions)
		pr.Get("/projects/{key}/repos/{repo}/permissions", h.ListRepoPermissions)
		pr.Put("/projects/{key}/repos/{repo}/permissions", h.SetRepoPermission)
		pr.Put("/projects/{key}/repos/{repo}/permissions/{userId}", h.SetRepoPermission)
		pr.Delete("/projects/{key}/repos/{repo}/permissions/{userId}", h.DeleteRepoPermission)
		h.RegisterPullRoutes(pr)
	})
}
