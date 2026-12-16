package repos

import (
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	"github.com/starleapstudio/ai-devops/internal/api/shared/domain"
	"github.com/starleapstudio/ai-devops/pkg/httpx"
)

type setPermReq struct {
	Level    string `json:"level"`
	Username string `json:"username"`
	UserID   int64  `json:"userId"`
}

type permView struct {
	RepoID      int64  `json:"repoId"`
	RepoName    string `json:"repoName,omitempty"`
	UserID      int64  `json:"userId"`
	Username    string `json:"username"`
	DisplayName string `json:"displayName"`
	Level       string `json:"level"`
}

func (h *Handlers) ListRepoPermissions(w http.ResponseWriter, r *http.Request) {
	uid, ok := h.userID(r)
	if !ok {
		httpx.WriteErr(w, domain.ErrUnauthorized)
		return
	}
	items, err := h.Svc.ListPermissions(r.Context(), h.key(r), chi.URLParam(r, "repo"), uid)
	if err != nil {
		httpx.WriteErr(w, err)
		return
	}
	out := make([]permView, 0, len(items))
	for _, p := range items {
		out = append(out, permView{
			RepoID: p.RepoID, UserID: p.UserID, Username: p.Username,
			DisplayName: p.DisplayName, Level: p.Level,
		})
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"items": out})
}

func (h *Handlers) ListAllRepoPermissions(w http.ResponseWriter, r *http.Request) {
	uid, ok := h.userID(r)
	if !ok {
		httpx.WriteErr(w, domain.ErrUnauthorized)
		return
	}
	items, err := h.Svc.ListAllPermissions(r.Context(), h.key(r), uid)
	if err != nil {
		httpx.WriteErr(w, err)
		return
	}
	out := make([]permView, 0, len(items))
	for _, p := range items {
		out = append(out, permView{
			RepoID: p.RepoID, RepoName: p.RepoName, UserID: p.UserID,
			Username: p.Username, DisplayName: p.DisplayName, Level: p.Level,
		})
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"items": out})
}

func (h *Handlers) SetRepoPermission(w http.ResponseWriter, r *http.Request) {
	uid, ok := h.userID(r)
	if !ok {
		httpx.WriteErr(w, domain.ErrUnauthorized)
		return
	}
	var req setPermReq
	if err := httpx.DecodeJSON(r, &req); err != nil {
		httpx.WriteErr(w, domain.ErrInvalidInput.Wrap(err))
		return
	}
	repo := chi.URLParam(r, "repo")
	userIDParam := chi.URLParam(r, "userId")
	if userIDParam != "" {
		targetID, err := strconv.ParseInt(userIDParam, 10, 64)
		if err != nil {
			httpx.WriteErr(w, domain.ErrInvalidInput.Wrap(err))
			return
		}
		if err := h.Svc.SetPermission(r.Context(), h.key(r), repo, uid, targetID, req.Level); err != nil {
			httpx.WriteErr(w, err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
		return
	}
	targetID := req.UserID
	if targetID == 0 && req.Username != "" {
		if err := h.Svc.SetPermissionByUsername(r.Context(), h.key(r), repo, uid, req.Username, req.Level); err != nil {
			httpx.WriteErr(w, err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
		return
	}
	if targetID == 0 {
		httpx.WriteErr(w, domain.ErrInvalidInput)
		return
	}
	if err := h.Svc.SetPermission(r.Context(), h.key(r), repo, uid, targetID, req.Level); err != nil {
		httpx.WriteErr(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handlers) DeleteRepoPermission(w http.ResponseWriter, r *http.Request) {
	uid, ok := h.userID(r)
	if !ok {
		httpx.WriteErr(w, domain.ErrUnauthorized)
		return
	}
	targetID, err := strconv.ParseInt(chi.URLParam(r, "userId"), 10, 64)
	if err != nil {
		httpx.WriteErr(w, domain.ErrInvalidInput.Wrap(err))
		return
	}
	if err := h.Svc.DeletePermission(r.Context(), h.key(r), chi.URLParam(r, "repo"), uid, targetID); err != nil {
		httpx.WriteErr(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
