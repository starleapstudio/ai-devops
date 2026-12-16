package projects

import (
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	"github.com/starleapstudio/ai-devops/internal/api/auth/adapters/inbound"
	projapp "github.com/starleapstudio/ai-devops/internal/api/projects/application"
	domainprojects "github.com/starleapstudio/ai-devops/internal/api/projects/domain"
	"github.com/starleapstudio/ai-devops/internal/api/shared/domain"
	"github.com/starleapstudio/ai-devops/pkg/httpx"
)

// Handlers is the inbound HTTP adapter for projects. It depends only on the
// application service (inbound port implementation), never on the outbound
// store — business rules (role checks, validation) live in the service.
type Handlers struct {
	Svc *projapp.ProjectsService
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

func (h *Handlers) currentUser(w http.ResponseWriter, r *http.Request) (user, bool) {
	u, ok := auth.UserFromContext(r.Context())
	if !ok {
		httpx.WriteErr(w, domain.ErrUnauthorized)
	}
	return user{u.ID}, ok
}

// user is the minimal user info the handler needs from auth context.
type user struct{ ID int64 }

func (h *Handlers) List(w http.ResponseWriter, r *http.Request) {
	u, ok := h.currentUser(w, r)
	if !ok {
		return
	}
	items, err := h.Svc.List(r.Context(), u.ID)
	if err != nil {
		httpx.WriteErr(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"items": toProjectViews(items)})
}

func (h *Handlers) Create(w http.ResponseWriter, r *http.Request) {
	u, ok := h.currentUser(w, r)
	if !ok {
		return
	}
	var req createProjectReq
	if err := httpx.DecodeJSON(r, &req); err != nil {
		httpx.WriteErr(w, domain.ErrInvalidInput.Wrap(err))
		return
	}
	p, err := h.Svc.Create(r.Context(), u.ID, req.Key, req.Name, req.Description)
	if err != nil {
		httpx.WriteErr(w, err)
		return
	}
	httpx.JSON(w, http.StatusCreated, toProjectView(p, true))
}

func (h *Handlers) Get(w http.ResponseWriter, r *http.Request) {
	u, ok := h.currentUser(w, r)
	if !ok {
		return
	}
	p, err := h.Svc.GetForUser(r.Context(), chi.URLParam(r, "key"), u.ID)
	if err != nil {
		httpx.WriteErr(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, toProjectView(p, true))
}

func (h *Handlers) Patch(w http.ResponseWriter, r *http.Request) {
	u, ok := h.currentUser(w, r)
	if !ok {
		return
	}
	var req patchProjectReq
	if err := httpx.DecodeJSON(r, &req); err != nil {
		httpx.WriteErr(w, domain.ErrInvalidInput.Wrap(err))
		return
	}
	p, err := h.Svc.Update(r.Context(), chi.URLParam(r, "key"), u.ID, req.Name, req.Description)
	if err != nil {
		httpx.WriteErr(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, toProjectView(p, true))
}

func (h *Handlers) ListMembers(w http.ResponseWriter, r *http.Request) {
	u, ok := h.currentUser(w, r)
	if !ok {
		return
	}
	items, err := h.Svc.ListMembers(r.Context(), chi.URLParam(r, "key"), u.ID)
	if err != nil {
		httpx.WriteErr(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"items": toMemberViews(items)})
}

func (h *Handlers) AddMember(w http.ResponseWriter, r *http.Request) {
	u, ok := h.currentUser(w, r)
	if !ok {
		return
	}
	var req addMemberReq
	if err := httpx.DecodeJSON(r, &req); err != nil {
		httpx.WriteErr(w, domain.ErrInvalidInput.Wrap(err))
		return
	}
	role := req.Role
	if role == "" {
		role = string(domainprojects.RoleReader)
	}
	var m domainprojects.Member
	var err error
	if req.UserID != 0 {
		err = h.Svc.UpdateMemberRole(r.Context(), chi.URLParam(r, "key"), u.ID, req.UserID, role)
	} else {
		m, err = h.Svc.AddMember(r.Context(), chi.URLParam(r, "key"), u.ID, req.Username, role)
	}
	if err != nil {
		httpx.WriteErr(w, err)
		return
	}
	if req.UserID != 0 {
		httpx.JSON(w, http.StatusCreated, map[string]any{"userId": req.UserID, "role": role})
		return
	}
	httpx.JSON(w, http.StatusCreated, toMemberView(m))
}

func (h *Handlers) PatchMember(w http.ResponseWriter, r *http.Request) {
	u, ok := h.currentUser(w, r)
	if !ok {
		return
	}
	userID, err := strconv.ParseInt(chi.URLParam(r, "userId"), 10, 64)
	if err != nil {
		httpx.WriteErr(w, domain.ErrInvalidInput.Wrap(err))
		return
	}
	var req patchMemberReq
	if err := httpx.DecodeJSON(r, &req); err != nil {
		httpx.WriteErr(w, domain.ErrInvalidInput.Wrap(err))
		return
	}
	if err := h.Svc.UpdateMemberRole(r.Context(), chi.URLParam(r, "key"), u.ID, userID, req.Role); err != nil {
		httpx.WriteErr(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handlers) RemoveMember(w http.ResponseWriter, r *http.Request) {
	u, ok := h.currentUser(w, r)
	if !ok {
		return
	}
	userID, err := strconv.ParseInt(chi.URLParam(r, "userId"), 10, 64)
	if err != nil {
		httpx.WriteErr(w, domain.ErrInvalidInput.Wrap(err))
		return
	}
	if err := h.Svc.RemoveMember(r.Context(), chi.URLParam(r, "key"), u.ID, userID); err != nil {
		httpx.WriteErr(w, err)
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
