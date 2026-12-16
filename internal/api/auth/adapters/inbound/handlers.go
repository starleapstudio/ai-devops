package auth

import (
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"

	application "github.com/starleapstudio/ai-devops/internal/api/auth/application"
	"github.com/starleapstudio/ai-devops/internal/api/shared/domain"
	"github.com/starleapstudio/ai-devops/pkg/httpx"
)

// Handlers is the inbound HTTP adapter for auth; depends only on the
// AuthService application port implementation.
type Handlers struct {
	Auth    *application.AuthService
	Session *SessionManager
}

type registerReq struct {
	Username    string `json:"username"`
	Email       string `json:"email"`
	DisplayName string `json:"displayName"`
	Password    string `json:"password"`
}

type loginReq struct {
	Username string `json:"username"` // username or email
	Password string `json:"password"`
}

type patchMeReq struct {
	DisplayName *string `json:"displayName"`
	Email       *string `json:"email"`
}

type createPATReq struct {
	Name      string   `json:"name"`
	Scopes    []string `json:"scopes"`
	ExpiresAt *string  `json:"expiresAt"` // RFC3339 optional
}

func (h *Handlers) Register(w http.ResponseWriter, r *http.Request) {
	var req registerReq
	if err := httpx.DecodeJSON(r, &req); err != nil {
		httpx.WriteErr(w, domain.ErrInvalidInput.Wrap(err))
		return
	}
	u, err := h.Auth.Register(r.Context(), req.Username, req.Email, req.DisplayName, req.Password)
	if err != nil {
		httpx.WriteErr(w, err)
		return
	}
	if err := h.Session.Issue(w, u.ID); err != nil {
		httpx.WriteErr(w, domain.ErrInternal.Wrap(err))
		return
	}
	httpx.JSON(w, http.StatusCreated, toWireUser(u))
}

func (h *Handlers) Login(w http.ResponseWriter, r *http.Request) {
	var req loginReq
	if err := httpx.DecodeJSON(r, &req); err != nil {
		httpx.WriteErr(w, domain.ErrInvalidInput.Wrap(err))
		return
	}
	u, err := h.Auth.Login(r.Context(), req.Username, req.Password)
	if err != nil {
		httpx.WriteErr(w, err)
		return
	}
	if err := h.Session.Issue(w, u.ID); err != nil {
		httpx.WriteErr(w, domain.ErrInternal.Wrap(err))
		return
	}
	httpx.JSON(w, http.StatusOK, toWireUser(u))
}

func (h *Handlers) Logout(w http.ResponseWriter, r *http.Request) {
	h.Session.Clear(w)
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handlers) Me(w http.ResponseWriter, r *http.Request) {
	u, ok := UserFromContext(r.Context())
	if !ok {
		httpx.WriteErr(w, domain.ErrUnauthorized)
		return
	}
	httpx.JSON(w, http.StatusOK, u)
}

func (h *Handlers) PatchMe(w http.ResponseWriter, r *http.Request) {
	u, ok := UserFromContext(r.Context())
	if !ok {
		httpx.WriteErr(w, domain.ErrUnauthorized)
		return
	}
	var req patchMeReq
	if err := httpx.DecodeJSON(r, &req); err != nil {
		httpx.WriteErr(w, domain.ErrInvalidInput.Wrap(err))
		return
	}
	display := u.DisplayName
	email := u.Email
	if req.DisplayName != nil {
		display = *req.DisplayName
	}
	if req.Email != nil {
		email = *req.Email
	}
	updated, err := h.Auth.UpdateMe(r.Context(), u.ID, display, email)
	if err != nil {
		httpx.WriteErr(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, toWireUser(updated))
}

func (h *Handlers) ListPATs(w http.ResponseWriter, r *http.Request) {
	u, _ := UserFromContext(r.Context())
	list, err := h.Auth.ListPATs(r.Context(), u.ID)
	if err != nil {
		httpx.WriteErr(w, err)
		return
	}
	out := make([]PAT, 0, len(list))
	for _, p := range list {
		out = append(out, toWirePAT(p))
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"items": out})
}

func (h *Handlers) CreatePAT(w http.ResponseWriter, r *http.Request) {
	u, _ := UserFromContext(r.Context())
	var req createPATReq
	if err := httpx.DecodeJSON(r, &req); err != nil {
		httpx.WriteErr(w, domain.ErrInvalidInput.Wrap(err))
		return
	}
	var expires *time.Time
	if req.ExpiresAt != nil && *req.ExpiresAt != "" {
		t, err := time.Parse(time.RFC3339, *req.ExpiresAt)
		if err != nil {
			httpx.WriteErr(w, domain.ErrInvalidInput.Wrap(err))
			return
		}
		expires = &t
	}
	p, err := h.Auth.CreatePAT(r.Context(), u.ID, req.Name, req.Scopes, expires)
	if err != nil {
		httpx.WriteErr(w, err)
		return
	}
	httpx.JSON(w, http.StatusCreated, toWireCreatedPAT(p))
}

func (h *Handlers) DeletePAT(w http.ResponseWriter, r *http.Request) {
	u, _ := UserFromContext(r.Context())
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		httpx.WriteErr(w, domain.ErrInvalidInput.Wrap(err))
		return
	}
	if err := h.Auth.DeletePAT(r.Context(), u.ID, id); err != nil {
		httpx.WriteErr(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

type createSSHReq struct {
	Title     string `json:"title"`
	PublicKey string `json:"publicKey"`
}

func (h *Handlers) ListSSHKeys(w http.ResponseWriter, r *http.Request) {
	u, _ := UserFromContext(r.Context())
	list, err := h.Auth.ListSSHKeys(r.Context(), u.ID)
	if err != nil {
		httpx.WriteErr(w, err)
		return
	}
	out := make([]SSHKey, 0, len(list))
	for _, k := range list {
		out = append(out, toWireSSHKey(k))
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"items": out})
}

func (h *Handlers) CreateSSHKey(w http.ResponseWriter, r *http.Request) {
	u, _ := UserFromContext(r.Context())
	var req createSSHReq
	if err := httpx.DecodeJSON(r, &req); err != nil {
		httpx.WriteErr(w, domain.ErrInvalidInput.Wrap(err))
		return
	}
	k, err := h.Auth.CreateSSHKey(r.Context(), u.ID, req.Title, req.PublicKey)
	if err != nil {
		httpx.WriteErr(w, err)
		return
	}
	httpx.JSON(w, http.StatusCreated, toWireSSHKey(k))
}

func (h *Handlers) DeleteSSHKey(w http.ResponseWriter, r *http.Request) {
	u, _ := UserFromContext(r.Context())
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		httpx.WriteErr(w, domain.ErrInvalidInput.Wrap(err))
		return
	}
	if err := h.Auth.DeleteSSHKey(r.Context(), u.ID, id); err != nil {
		httpx.WriteErr(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handlers) Routes(r chi.Router, mw *Middleware) {
	r.Post("/auth/register", h.Register)
	r.Post("/auth/login", h.Login)
	r.Post("/auth/logout", h.Logout)

	r.Group(func(pr chi.Router) {
		pr.Use(mw.RequireUser)
		pr.Get("/me", h.Me)
		pr.Patch("/me", h.PatchMe)
		pr.Get("/me/pats", h.ListPATs)
		pr.Post("/me/pats", h.CreatePAT)
		pr.Delete("/me/pats/{id}", h.DeletePAT)
		pr.Get("/me/ssh-keys", h.ListSSHKeys)
		pr.Post("/me/ssh-keys", h.CreateSSHKey)
		pr.Delete("/me/ssh-keys/{id}", h.DeleteSSHKey)
	})
}
