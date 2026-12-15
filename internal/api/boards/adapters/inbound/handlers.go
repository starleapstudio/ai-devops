package boards

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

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

func (h *Handlers) ListWorkItems(w http.ResponseWriter, r *http.Request) {
	p, _, err := h.project(r)
	if err != nil {
		writeProjErr(w, err)
		return
	}
	f := ListFilter{
		Type:  r.URL.Query().Get("type"),
		State: r.URL.Query().Get("state"),
	}
	if v := r.URL.Query().Get("iteration"); v == "none" {
		f.NoIteration = true
	} else if v != "" {
		if id, err := strconv.ParseInt(v, 10, 64); err == nil {
			f.IterationID = &id
		}
	}
	if v := r.URL.Query().Get("version"); v == "none" {
		f.NoVersion = true
	} else if v != "" {
		if id, err := strconv.ParseInt(v, 10, 64); err == nil {
			f.VersionID = &id
		}
	}
	if v := r.URL.Query().Get("assignee"); v == "none" {
		f.Unassigned = true
	} else if v != "" {
		if id, err := strconv.ParseInt(v, 10, 64); err == nil {
			f.AssigneeID = &id
		}
	}
	items, err := h.Store.ListWorkItems(r.Context(), p.ID, f)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "无法列出工作项")
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"items": items})
}

type createWIReq struct {
	Type        string `json:"type"`
	Title       string `json:"title"`
	Description string `json:"description"`
	State       string `json:"state"`
	AssigneeID  *int64 `json:"assigneeId"`
	IterationID *int64 `json:"iterationId"`
	VersionID   *int64 `json:"versionId"`
	Priority    int    `json:"priority"`
}

func (h *Handlers) CreateWorkItem(w http.ResponseWriter, r *http.Request) {
	p, u, err := h.project(r)
	if err != nil {
		writeProjErr(w, err)
		return
	}
	if !repos.CanWrite(p.MyRole) {
		httpx.Error(w, http.StatusForbidden, "需要 developer 或 admin")
		return
	}
	var req createWIReq
	if err := httpx.DecodeJSON(r, &req); err != nil {
		httpx.Error(w, http.StatusBadRequest, "无效的请求体")
		return
	}
	wi, err := h.Store.CreateWorkItem(r.Context(), p.ID, u.ID, WorkItemType(req.Type), req.Title, req.Description,
		WorkItemState(req.State), req.AssigneeID, req.IterationID, req.VersionID, req.Priority)
	if err != nil {
		if errors.Is(err, auth.ErrInvalidInput) {
			httpx.Error(w, http.StatusBadRequest, "类型/标题/状态不合法")
			return
		}
		httpx.Error(w, http.StatusInternalServerError, "创建失败")
		return
	}
	httpx.JSON(w, http.StatusCreated, wi)
}

func (h *Handlers) GetWorkItem(w http.ResponseWriter, r *http.Request) {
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
	wi, err := h.Store.GetWorkItem(r.Context(), p.ID, id)
	if err != nil {
		if errors.Is(err, auth.ErrNotFound) {
			httpx.Error(w, http.StatusNotFound, "工作项不存在")
			return
		}
		httpx.Error(w, http.StatusInternalServerError, "查询失败")
		return
	}
	httpx.JSON(w, http.StatusOK, wi)
}

func (h *Handlers) PatchWorkItem(w http.ResponseWriter, r *http.Request) {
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

	var raw map[string]json.RawMessage
	if err := httpx.DecodeJSON(r, &raw); err != nil {
		httpx.Error(w, http.StatusBadRequest, "无效的请求体")
		return
	}
	patch := PatchWorkItem{}
	if v, ok := raw["type"]; ok {
		var s string
		_ = json.Unmarshal(v, &s)
		patch.Type = &s
	}
	if v, ok := raw["title"]; ok {
		var s string
		_ = json.Unmarshal(v, &s)
		patch.Title = &s
	}
	if v, ok := raw["description"]; ok {
		var s string
		_ = json.Unmarshal(v, &s)
		patch.Description = &s
	}
	if v, ok := raw["state"]; ok {
		var s string
		_ = json.Unmarshal(v, &s)
		patch.State = &s
	}
	if v, ok := raw["priority"]; ok {
		var n int
		_ = json.Unmarshal(v, &n)
		patch.Priority = &n
	}
	if v, ok := raw["assigneeId"]; ok {
		var idPtr *int64
		if string(v) != "null" {
			var n int64
			_ = json.Unmarshal(v, &n)
			idPtr = &n
		}
		patch.AssigneeID = &idPtr
	}
	if v, ok := raw["iterationId"]; ok {
		var idPtr *int64
		if string(v) != "null" {
			var n int64
			_ = json.Unmarshal(v, &n)
			idPtr = &n
		}
		patch.IterationID = &idPtr
	}
	if v, ok := raw["versionId"]; ok {
		var idPtr *int64
		if string(v) != "null" {
			var n int64
			_ = json.Unmarshal(v, &n)
			idPtr = &n
		}
		patch.VersionID = &idPtr
	}

	wi, err := h.Store.UpdateWorkItem(r.Context(), p.ID, id, patch)
	if err != nil {
		if errors.Is(err, auth.ErrNotFound) {
			httpx.Error(w, http.StatusNotFound, "工作项不存在")
			return
		}
		if errors.Is(err, auth.ErrInvalidInput) {
			httpx.Error(w, http.StatusBadRequest, "字段不合法")
			return
		}
		httpx.Error(w, http.StatusInternalServerError, "更新失败")
		return
	}
	httpx.JSON(w, http.StatusOK, wi)
}

func (h *Handlers) ListLinks(w http.ResponseWriter, r *http.Request) {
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
	items, err := h.Store.ListLinks(r.Context(), p.ID, id)
	if err != nil {
		if errors.Is(err, auth.ErrNotFound) {
			httpx.Error(w, http.StatusNotFound, "工作项不存在")
			return
		}
		httpx.Error(w, http.StatusInternalServerError, "无法列出关联")
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"items": items})
}

func (h *Handlers) ParseRefs(w http.ResponseWriter, r *http.Request) {
	p, _, err := h.project(r)
	if err != nil {
		writeProjErr(w, err)
		return
	}
	var req struct {
		Text string `json:"text"`
	}
	if err := httpx.DecodeJSON(r, &req); err != nil {
		httpx.Error(w, http.StatusBadRequest, "无效的请求体")
		return
	}
	items, err := h.Store.ParseRefs(r.Context(), p.ID, req.Text)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "解析失败")
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"items": items})
}

func (h *Handlers) ListIterations(w http.ResponseWriter, r *http.Request) {
	p, _, err := h.project(r)
	if err != nil {
		writeProjErr(w, err)
		return
	}
	items, err := h.Store.ListIterations(r.Context(), p.ID)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "无法列出迭代")
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"items": items})
}

func (h *Handlers) CreateIteration(w http.ResponseWriter, r *http.Request) {
	p, _, err := h.project(r)
	if err != nil {
		writeProjErr(w, err)
		return
	}
	if !repos.CanWrite(p.MyRole) {
		httpx.Error(w, http.StatusForbidden, "需要 developer 或 admin")
		return
	}
	var req struct {
		Name      string  `json:"name"`
		StartDate *string `json:"startDate"`
		EndDate   *string `json:"endDate"`
	}
	if err := httpx.DecodeJSON(r, &req); err != nil {
		httpx.Error(w, http.StatusBadRequest, "无效的请求体")
		return
	}
	it, err := h.Store.CreateIteration(r.Context(), p.ID, req.Name, req.StartDate, req.EndDate)
	if err != nil {
		if errors.Is(err, auth.ErrInvalidInput) {
			httpx.Error(w, http.StatusBadRequest, "名称或日期不合法")
			return
		}
		httpx.Error(w, http.StatusInternalServerError, "创建失败")
		return
	}
	httpx.JSON(w, http.StatusCreated, it)
}

func (h *Handlers) ListVersions(w http.ResponseWriter, r *http.Request) {
	p, _, err := h.project(r)
	if err != nil {
		writeProjErr(w, err)
		return
	}
	items, err := h.Store.ListVersions(r.Context(), p.ID)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "无法列出版本")
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"items": items})
}

func (h *Handlers) CreateVersion(w http.ResponseWriter, r *http.Request) {
	p, _, err := h.project(r)
	if err != nil {
		writeProjErr(w, err)
		return
	}
	if !repos.CanWrite(p.MyRole) {
		httpx.Error(w, http.StatusForbidden, "需要 developer 或 admin")
		return
	}
	var req struct {
		Name string `json:"name"`
	}
	if err := httpx.DecodeJSON(r, &req); err != nil {
		httpx.Error(w, http.StatusBadRequest, "无效的请求体")
		return
	}
	v, err := h.Store.CreateVersion(r.Context(), p.ID, req.Name)
	if err != nil {
		if errors.Is(err, auth.ErrConflict) {
			httpx.Error(w, http.StatusConflict, "版本名已存在")
			return
		}
		if errors.Is(err, auth.ErrInvalidInput) {
			httpx.Error(w, http.StatusBadRequest, "名称必填")
			return
		}
		httpx.Error(w, http.StatusInternalServerError, "创建失败")
		return
	}
	httpx.JSON(w, http.StatusCreated, v)
}

func (h *Handlers) Routes(r chi.Router, mw *auth.Middleware) {
	r.Group(func(pr chi.Router) {
		pr.Use(mw.RequireUser)
		pr.Get("/projects/{key}/work-items", h.ListWorkItems)
		pr.Post("/projects/{key}/work-items", h.CreateWorkItem)
		pr.Get("/projects/{key}/work-items/{id}", h.GetWorkItem)
		pr.Patch("/projects/{key}/work-items/{id}", h.PatchWorkItem)
		pr.Get("/projects/{key}/work-items/{id}/links", h.ListLinks)
		pr.Post("/projects/{key}/parse-refs", h.ParseRefs)
		pr.Get("/projects/{key}/iterations", h.ListIterations)
		pr.Post("/projects/{key}/iterations", h.CreateIteration)
		pr.Get("/projects/{key}/versions", h.ListVersions)
		pr.Post("/projects/{key}/versions", h.CreateVersion)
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
