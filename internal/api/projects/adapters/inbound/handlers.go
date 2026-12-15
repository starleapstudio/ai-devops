package projects

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"

	"github.com/starleapstudio/ai-devops/internal/api/auth/adapters/inbound"
	"github.com/starleapstudio/ai-devops/pkg/httpx"
)

type Handlers struct {
	Store *Store
}

type createProjectReq struct {
	Key         string `json:"key"`
	Name        string `json:"name"`
	Description string `json:"description"`
}

type patchProjectReq struct {
	Name        *string `json:"name"`
	Description *string `json:"description"`
}

type addMemberReq struct {
	Username string `json:"username"` // username or email
	UserID   int64  `json:"userId"`
	Role     string `json:"role"`
}

type patchMemberReq struct {
	Role string `json:"role"`
}

func (h *Handlers) List(w http.ResponseWriter, r *http.Request) {
	u, _ := auth.UserFromContext(r.Context())
	items, err := h.Store.ListForUser(r.Context(), u.ID)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "无法列出项目")
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"items": items})
}

func (h *Handlers) Create(w http.ResponseWriter, r *http.Request) {
	u, _ := auth.UserFromContext(r.Context())
	var req createProjectReq
	if err := httpx.DecodeJSON(r, &req); err != nil {
		httpx.Error(w, http.StatusBadRequest, "无效的请求体")
		return
	}
	p, err := h.Store.Create(r.Context(), u.ID, req.Key, req.Name, req.Description)
	if err != nil {
		if errors.Is(err, auth.ErrInvalidInput) {
			httpx.Error(w, http.StatusBadRequest, "key 需以字母开头，仅含字母数字_-，长度 2–32；name 必填")
			return
		}
		if errors.Is(err, auth.ErrConflict) {
			httpx.Error(w, http.StatusConflict, "项目 key 已存在")
			return
		}
		httpx.Error(w, http.StatusInternalServerError, "创建失败")
		return
	}
	httpx.JSON(w, http.StatusCreated, p)
}

func (h *Handlers) Get(w http.ResponseWriter, r *http.Request) {
	u, _ := auth.UserFromContext(r.Context())
	key := chi.URLParam(r, "key")
	p, err := h.Store.GetByKeyForUser(r.Context(), key, u.ID)
	if err != nil {
		if errors.Is(err, auth.ErrNotFound) {
			httpx.Error(w, http.StatusNotFound, "项目不存在或无权访问")
			return
		}
		httpx.Error(w, http.StatusInternalServerError, "查询失败")
		return
	}
	httpx.JSON(w, http.StatusOK, p)
}

func (h *Handlers) Patch(w http.ResponseWriter, r *http.Request) {
	u, _ := auth.UserFromContext(r.Context())
	key := chi.URLParam(r, "key")
	p, err := h.Store.GetByKeyForUser(r.Context(), key, u.ID)
	if err != nil {
		if errors.Is(err, auth.ErrNotFound) {
			httpx.Error(w, http.StatusNotFound, "项目不存在或无权访问")
			return
		}
		httpx.Error(w, http.StatusInternalServerError, "查询失败")
		return
	}
	if p.MyRole != RoleAdmin {
		httpx.Error(w, http.StatusForbidden, "需要 admin 角色")
		return
	}
	var req patchProjectReq
	if err := httpx.DecodeJSON(r, &req); err != nil {
		httpx.Error(w, http.StatusBadRequest, "无效的请求体")
		return
	}
	name := p.Name
	desc := p.Description
	if req.Name != nil {
		name = *req.Name
	}
	if req.Description != nil {
		desc = *req.Description
	}
	updated, err := h.Store.Update(r.Context(), key, name, desc)
	if err != nil {
		if errors.Is(err, auth.ErrInvalidInput) {
			httpx.Error(w, http.StatusBadRequest, "name 必填")
			return
		}
		httpx.Error(w, http.StatusInternalServerError, "更新失败")
		return
	}
	updated.MyRole = p.MyRole
	httpx.JSON(w, http.StatusOK, updated)
}

func (h *Handlers) ListMembers(w http.ResponseWriter, r *http.Request) {
	u, _ := auth.UserFromContext(r.Context())
	key := chi.URLParam(r, "key")
	p, err := h.Store.GetByKeyForUser(r.Context(), key, u.ID)
	if err != nil {
		if errors.Is(err, auth.ErrNotFound) {
			httpx.Error(w, http.StatusNotFound, "项目不存在或无权访问")
			return
		}
		httpx.Error(w, http.StatusInternalServerError, "查询失败")
		return
	}
	items, err := h.Store.ListMembers(r.Context(), p.ID)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "无法列出成员")
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"items": items})
}

func (h *Handlers) AddMember(w http.ResponseWriter, r *http.Request) {
	u, _ := auth.UserFromContext(r.Context())
	key := chi.URLParam(r, "key")
	p, err := h.Store.GetByKeyForUser(r.Context(), key, u.ID)
	if err != nil {
		if errors.Is(err, auth.ErrNotFound) {
			httpx.Error(w, http.StatusNotFound, "项目不存在或无权访问")
			return
		}
		httpx.Error(w, http.StatusInternalServerError, "查询失败")
		return
	}
	if p.MyRole != RoleAdmin {
		httpx.Error(w, http.StatusForbidden, "需要 admin 角色")
		return
	}
	var req addMemberReq
	if err := httpx.DecodeJSON(r, &req); err != nil {
		httpx.Error(w, http.StatusBadRequest, "无效的请求体")
		return
	}
	role := Role(strings.TrimSpace(req.Role))
	if !ValidRole(string(role)) {
		httpx.Error(w, http.StatusBadRequest, "角色须为 admin/developer/reader")
		return
	}
	uid := req.UserID
	if uid == 0 {
		uid, err = h.Store.FindUserIDByUsernameOrEmail(r.Context(), req.Username)
		if err != nil {
			httpx.Error(w, http.StatusNotFound, "用户不存在")
			return
		}
	}
	if err := h.Store.AddMember(r.Context(), p.ID, uid, role); err != nil {
		httpx.Error(w, http.StatusInternalServerError, "添加成员失败")
		return
	}
	items, _ := h.Store.ListMembers(r.Context(), p.ID)
	for _, m := range items {
		if m.UserID == uid {
			httpx.JSON(w, http.StatusCreated, m)
			return
		}
	}
	httpx.JSON(w, http.StatusCreated, map[string]any{"userId": uid, "role": role})
}

func (h *Handlers) PatchMember(w http.ResponseWriter, r *http.Request) {
	u, _ := auth.UserFromContext(r.Context())
	key := chi.URLParam(r, "key")
	p, err := h.Store.GetByKeyForUser(r.Context(), key, u.ID)
	if err != nil {
		if errors.Is(err, auth.ErrNotFound) {
			httpx.Error(w, http.StatusNotFound, "项目不存在或无权访问")
			return
		}
		httpx.Error(w, http.StatusInternalServerError, "查询失败")
		return
	}
	if p.MyRole != RoleAdmin {
		httpx.Error(w, http.StatusForbidden, "需要 admin 角色")
		return
	}
	userID, err := strconv.ParseInt(chi.URLParam(r, "userId"), 10, 64)
	if err != nil {
		httpx.Error(w, http.StatusBadRequest, "无效的 userId")
		return
	}
	var req patchMemberReq
	if err := httpx.DecodeJSON(r, &req); err != nil {
		httpx.Error(w, http.StatusBadRequest, "无效的请求体")
		return
	}
	role := Role(req.Role)
	if !ValidRole(string(role)) {
		httpx.Error(w, http.StatusBadRequest, "角色须为 admin/developer/reader")
		return
	}
	if err := h.Store.UpdateMemberRole(r.Context(), p.ID, userID, role); err != nil {
		if errors.Is(err, auth.ErrNotFound) {
			httpx.Error(w, http.StatusNotFound, "成员不存在")
			return
		}
		httpx.Error(w, http.StatusInternalServerError, "更新失败")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handlers) RemoveMember(w http.ResponseWriter, r *http.Request) {
	u, _ := auth.UserFromContext(r.Context())
	key := chi.URLParam(r, "key")
	p, err := h.Store.GetByKeyForUser(r.Context(), key, u.ID)
	if err != nil {
		if errors.Is(err, auth.ErrNotFound) {
			httpx.Error(w, http.StatusNotFound, "项目不存在或无权访问")
			return
		}
		httpx.Error(w, http.StatusInternalServerError, "查询失败")
		return
	}
	if p.MyRole != RoleAdmin {
		httpx.Error(w, http.StatusForbidden, "需要 admin 角色")
		return
	}
	userID, err := strconv.ParseInt(chi.URLParam(r, "userId"), 10, 64)
	if err != nil {
		httpx.Error(w, http.StatusBadRequest, "无效的 userId")
		return
	}
	if err := h.Store.RemoveMember(r.Context(), p.ID, userID); err != nil {
		if errors.Is(err, auth.ErrNotFound) {
			httpx.Error(w, http.StatusNotFound, "成员不存在")
			return
		}
		if errors.Is(err, auth.ErrInvalidInput) {
			httpx.Error(w, http.StatusBadRequest, "不能移除最后一位管理员")
			return
		}
		httpx.Error(w, http.StatusInternalServerError, "移除失败")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handlers) Routes(r chi.Router, mw *auth.Middleware) {
	r.Group(func(pr chi.Router) {
		pr.Use(mw.RequireUser)
		pr.Get("/projects", h.List)
		pr.Post("/projects", h.Create)
		pr.Get("/projects/{key}", h.Get)
		pr.Patch("/projects/{key}", h.Patch)
		pr.Get("/projects/{key}/members", h.ListMembers)
		pr.Post("/projects/{key}/members", h.AddMember)
		pr.Patch("/projects/{key}/members/{userId}", h.PatchMember)
		pr.Delete("/projects/{key}/members/{userId}", h.RemoveMember)
	})
}
