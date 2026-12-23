package boards

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	"github.com/starleapstudio/ai-devops/internal/api/auth/adapters/inbound"
	boardsapp "github.com/starleapstudio/ai-devops/internal/api/boards/application"
	"github.com/starleapstudio/ai-devops/internal/api/shared/domain"
	interfaces "github.com/starleapstudio/ai-devops/internal/api/shared/ports"
	"github.com/starleapstudio/ai-devops/pkg/httpx"
)

// Handlers is the inbound HTTP adapter for boards; it depends only on the
// BoardsService application port implementation.
type Handlers struct {
	Svc *boardsapp.BoardsService
}

func (h *Handlers) userID(r *http.Request) (int64, bool) {
	u, ok := auth.UserFromContext(r.Context())
	return u.ID, ok
}

func (h *Handlers) key(r *http.Request) string { return chi.URLParam(r, "key") }

func (h *Handlers) ListWorkItems(w http.ResponseWriter, r *http.Request) {
	uid, ok := h.userID(r)
	if !ok {
		httpx.WriteErr(w, domain.ErrUnauthorized)
		return
	}
	f := interfaces.BoardListFilter{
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
	items, err := h.Svc.ListWorkItems(r.Context(), h.key(r), uid, f)
	if err != nil {
		httpx.WriteErr(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"items": toWorkItemViews(items)})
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
	uid, ok := h.userID(r)
	if !ok {
		httpx.WriteErr(w, domain.ErrUnauthorized)
		return
	}
	var req createWIReq
	if err := httpx.DecodeJSON(r, &req); err != nil {
		httpx.WriteErr(w, domain.ErrInvalidInput.Wrap(err))
		return
	}
	wi, err := h.Svc.CreateWorkItem(r.Context(), h.key(r), uid, req.Type, req.Title, req.Description,
		req.State, req.AssigneeID, req.IterationID, req.VersionID, req.Priority)
	if err != nil {
		httpx.WriteErr(w, err)
		return
	}
	httpx.JSON(w, http.StatusCreated, toWorkItemView(wi))
}

func (h *Handlers) GetWorkItem(w http.ResponseWriter, r *http.Request) {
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
	wi, err := h.Svc.GetWorkItem(r.Context(), h.key(r), uid, id)
	if err != nil {
		httpx.WriteErr(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, toWorkItemView(wi))
}

func (h *Handlers) PatchWorkItem(w http.ResponseWriter, r *http.Request) {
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

	var raw map[string]json.RawMessage
	if err := httpx.DecodeJSON(r, &raw); err != nil {
		httpx.WriteErr(w, domain.ErrInvalidInput.Wrap(err))
		return
	}
	patch := interfaces.BoardPatch{}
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
		if string(v) != "null" {
			var n int64
			_ = json.Unmarshal(v, &n)
			patch.AssigneeID = &n
		} else {
			patch.ClearAssignee = true
		}
	}
	if v, ok := raw["iterationId"]; ok {
		if string(v) != "null" {
			var n int64
			_ = json.Unmarshal(v, &n)
			patch.IterationID = &n
		} else {
			patch.ClearIteration = true
		}
	}
	if v, ok := raw["versionId"]; ok {
		if string(v) != "null" {
			var n int64
			_ = json.Unmarshal(v, &n)
			patch.VersionID = &n
		} else {
			patch.ClearVersion = true
		}
	}

	wi, err := h.Svc.PatchWorkItem(r.Context(), h.key(r), uid, id, patch)
	if err != nil {
		httpx.WriteErr(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, toWorkItemView(wi))
}

func (h *Handlers) ListLinks(w http.ResponseWriter, r *http.Request) {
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
	items, err := h.Svc.ListLinks(r.Context(), h.key(r), uid, id)
	if err != nil {
		httpx.WriteErr(w, err)
		return
	}
	out := make([]map[string]any, 0, len(items))
	for _, l := range items {
		item := map[string]any{
			"id": l.ID, "workItemId": l.WorkItemID, "linkType": l.LinkType, "targetId": l.TargetID, "title": l.Title,
		}
		if l.RepoID != nil {
			item["repoId"] = *l.RepoID
		}
		if l.RepoName != "" {
			item["repoName"] = l.RepoName
		}
		out = append(out, item)
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"items": out})
}

func (h *Handlers) ParseRefs(w http.ResponseWriter, r *http.Request) {
	uid, ok := h.userID(r)
	if !ok {
		httpx.WriteErr(w, domain.ErrUnauthorized)
		return
	}
	var req struct {
		Text string `json:"text"`
	}
	if err := httpx.DecodeJSON(r, &req); err != nil {
		httpx.WriteErr(w, domain.ErrInvalidInput.Wrap(err))
		return
	}
	ids, err := h.Svc.ParseRefs(r.Context(), h.key(r), uid, req.Text)
	if err != nil {
		httpx.WriteErr(w, err)
		return
	}
	out := make([]int64, 0, len(ids))
	out = append(out, ids...)
	httpx.JSON(w, http.StatusOK, map[string]any{"items": out})
}

func (h *Handlers) ListIterations(w http.ResponseWriter, r *http.Request) {
	uid, ok := h.userID(r)
	if !ok {
		httpx.WriteErr(w, domain.ErrUnauthorized)
		return
	}
	items, err := h.Svc.ListIterations(r.Context(), h.key(r), uid)
	if err != nil {
		httpx.WriteErr(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"items": toIterationViews(items)})
}

func (h *Handlers) CreateIteration(w http.ResponseWriter, r *http.Request) {
	uid, ok := h.userID(r)
	if !ok {
		httpx.WriteErr(w, domain.ErrUnauthorized)
		return
	}
	var req struct {
		Name string `json:"name"`
	}
	if err := httpx.DecodeJSON(r, &req); err != nil {
		httpx.WriteErr(w, domain.ErrInvalidInput.Wrap(err))
		return
	}
	it, err := h.Svc.CreateIteration(r.Context(), h.key(r), uid, req.Name)
	if err != nil {
		httpx.WriteErr(w, err)
		return
	}
	httpx.JSON(w, http.StatusCreated, iterationView{ID: it.ID, Name: it.Name, StartDate: it.StartDate, EndDate: it.EndDate})
}

func (h *Handlers) PatchIteration(w http.ResponseWriter, r *http.Request) {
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
	var req struct {
		Name      *string `json:"name"`
		StartDate *string `json:"startDate"`
		EndDate   *string `json:"endDate"`
	}
	if err := httpx.DecodeJSON(r, &req); err != nil {
		httpx.WriteErr(w, domain.ErrInvalidInput.Wrap(err))
		return
	}
	it, err := h.Svc.UpdateIteration(r.Context(), h.key(r), uid, id, req.Name, req.StartDate, req.EndDate)
	if err != nil {
		httpx.WriteErr(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, iterationView{ID: it.ID, Name: it.Name, StartDate: it.StartDate, EndDate: it.EndDate})
}

func (h *Handlers) ListVersions(w http.ResponseWriter, r *http.Request) {
	uid, ok := h.userID(r)
	if !ok {
		httpx.WriteErr(w, domain.ErrUnauthorized)
		return
	}
	items, err := h.Svc.ListVersions(r.Context(), h.key(r), uid)
	if err != nil {
		httpx.WriteErr(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"items": toVersionViews(items)})
}

func (h *Handlers) CreateVersion(w http.ResponseWriter, r *http.Request) {
	uid, ok := h.userID(r)
	if !ok {
		httpx.WriteErr(w, domain.ErrUnauthorized)
		return
	}
	var req struct {
		Name string `json:"name"`
	}
	if err := httpx.DecodeJSON(r, &req); err != nil {
		httpx.WriteErr(w, domain.ErrInvalidInput.Wrap(err))
		return
	}
	v, err := h.Svc.CreateVersion(r.Context(), h.key(r), uid, req.Name)
	if err != nil {
		httpx.WriteErr(w, err)
		return
	}
	httpx.JSON(w, http.StatusCreated, versionView{ID: v.ID, Name: v.Name})
}

func (h *Handlers) PatchVersion(w http.ResponseWriter, r *http.Request) {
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
	var req struct {
		Name string `json:"name"`
	}
	if err := httpx.DecodeJSON(r, &req); err != nil {
		httpx.WriteErr(w, domain.ErrInvalidInput.Wrap(err))
		return
	}
	v, err := h.Svc.UpdateVersion(r.Context(), h.key(r), uid, id, req.Name)
	if err != nil {
		httpx.WriteErr(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, versionView{ID: v.ID, Name: v.Name})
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
		pr.Patch("/projects/{key}/iterations/{id}", h.PatchIteration)
		pr.Get("/projects/{key}/versions", h.ListVersions)
		pr.Post("/projects/{key}/versions", h.CreateVersion)
		pr.Patch("/projects/{key}/versions/{id}", h.PatchVersion)
	})
}
