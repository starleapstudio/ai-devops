package projects

import (
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/starleapstudio/ai-devops/internal/api/auth/adapters/inbound"
	projapp "github.com/starleapstudio/ai-devops/internal/api/projects/application"
	domainprojects "github.com/starleapstudio/ai-devops/internal/api/projects/domain"
	"github.com/starleapstudio/ai-devops/internal/api/shared/domain"
	"github.com/starleapstudio/ai-devops/pkg/httpx"
)

type secretView struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"createdAt"`
}

type upsertSecretReq struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

func toSecretView(m domainprojects.SecretMeta) secretView {
	return secretView{ID: m.ID, Name: m.Name, CreatedAt: m.CreatedAt}
}

// SecretsHandlers exposes project secret CRUD (admin write; members list metadata).
type SecretsHandlers struct {
	Svc *projapp.SecretsService
}

func (h *SecretsHandlers) userID(w http.ResponseWriter, r *http.Request) (int64, bool) {
	u, ok := auth.UserFromContext(r.Context())
	if !ok {
		httpx.WriteErr(w, domain.ErrUnauthorized)
		return 0, false
	}
	return u.ID, true
}

func (h *SecretsHandlers) List(w http.ResponseWriter, r *http.Request) {
	uid, ok := h.userID(w, r)
	if !ok {
		return
	}
	items, err := h.Svc.List(r.Context(), chi.URLParam(r, "key"), uid)
	if err != nil {
		httpx.WriteErr(w, err)
		return
	}
	out := make([]secretView, 0, len(items))
	for _, m := range items {
		out = append(out, toSecretView(m))
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"items": out})
}

func (h *SecretsHandlers) Upsert(w http.ResponseWriter, r *http.Request) {
	uid, ok := h.userID(w, r)
	if !ok {
		return
	}
	var req upsertSecretReq
	if err := httpx.DecodeJSON(r, &req); err != nil {
		httpx.WriteErr(w, domain.ErrInvalidInput.Wrap(err))
		return
	}
	m, err := h.Svc.Upsert(r.Context(), chi.URLParam(r, "key"), uid, req.Name, req.Value)
	if err != nil {
		httpx.WriteErr(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, toSecretView(m))
}

func (h *SecretsHandlers) Delete(w http.ResponseWriter, r *http.Request) {
	uid, ok := h.userID(w, r)
	if !ok {
		return
	}
	if err := h.Svc.Delete(r.Context(), chi.URLParam(r, "key"), uid, chi.URLParam(r, "name")); err != nil {
		httpx.WriteErr(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *SecretsHandlers) Routes(r chi.Router, mw *auth.Middleware) {
	r.Group(func(pr chi.Router) {
		pr.Use(mw.RequireUser)
		pr.Get("/projects/{key}/secrets", h.List)
		pr.Put("/projects/{key}/secrets", h.Upsert)
		pr.Post("/projects/{key}/secrets", h.Upsert)
		pr.Delete("/projects/{key}/secrets/{name}", h.Delete)
	})
}
