package agentcoord

import (
	"context"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"

	agentsapp "github.com/starleapstudio/ai-devops/internal/api/agents/application"
	"github.com/starleapstudio/ai-devops/internal/api/auth/adapters/inbound"
	"github.com/starleapstudio/ai-devops/internal/api/shared/domain"
	interfaces "github.com/starleapstudio/ai-devops/internal/api/shared/ports"
	"github.com/starleapstudio/ai-devops/pkg/httpx"
)

type ctxKey int

const agentCtxKey ctxKey = 1

func agentFromContext(ctx context.Context) (interfaces.Agent, bool) {
	a, ok := ctx.Value(agentCtxKey).(interfaces.Agent)
	return a, ok
}

// AgentFromContext exposes the authenticated agent to other adapters.
func AgentFromContext(ctx context.Context) (interfaces.Agent, bool) {
	return agentFromContext(ctx)
}

// Handlers is the inbound HTTP adapter for the agent protocol; depends only on
// the AgentsService application port implementation.
type Handlers struct {
	Svc        *agentsapp.AgentsService
	TokenHash  func(plaintext string) string
}

func (h *Handlers) RequireAgent(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authz := r.Header.Get("Authorization")
		token := ""
		if strings.HasPrefix(strings.ToLower(authz), "bearer ") {
			token = strings.TrimSpace(authz[7:])
		}
		if token == "" {
			httpx.WriteErr(w, domain.ErrUnauthorized)
			return
		}
		a, err := h.Svc.Authenticate(r.Context(), h.TokenHash(token))
		if err != nil {
			httpx.WriteErr(w, domain.ErrUnauthorized)
			return
		}
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), agentCtxKey, a)))
	})
}

// ValidAgentToken implements githttp.AgentTokenChecker (read-only clone).
func (h *Handlers) ValidAgentToken(ctx context.Context, plaintext string) bool {
	_, err := h.Svc.Authenticate(ctx, h.TokenHash(plaintext))
	return err == nil
}

type registerReq struct {
	Token  string   `json:"token"`
	Name   string   `json:"name"`
	Labels []string `json:"labels"`
	Pool   string   `json:"pool"`
}

func (h *Handlers) Register(w http.ResponseWriter, r *http.Request) {
	var req registerReq
	if err := httpx.DecodeJSON(r, &req); err != nil {
		httpx.WriteErr(w, domain.ErrInvalidInput.Wrap(err))
		return
	}
	a, token, err := h.Svc.RegisterAgent(r.Context(), req.Token, req.Name, req.Labels)
	if err != nil {
		httpx.WriteErr(w, err)
		return
	}
	httpx.JSON(w, http.StatusCreated, map[string]any{
		"agent": toAgentView(a),
		"token": token,
	})
}

type heartbeatReq struct {
	Status string `json:"status"`
}

func (h *Handlers) Heartbeat(w http.ResponseWriter, r *http.Request) {
	a, ok := agentFromContext(r.Context())
	if !ok {
		httpx.WriteErr(w, domain.ErrUnauthorized)
		return
	}
	var req heartbeatReq
	_ = httpx.DecodeJSON(r, &req)
	if err := h.Svc.Heartbeat(r.Context(), a.ID, req.Status); err != nil {
		httpx.WriteErr(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (h *Handlers) Poll(w http.ResponseWriter, r *http.Request) {
	a, ok := agentFromContext(r.Context())
	if !ok {
		httpx.WriteErr(w, domain.ErrUnauthorized)
		return
	}
	job, err := h.Svc.PollJob(r.Context(), a.ID)
	if err != nil {
		httpx.WriteErr(w, err)
		return
	}
	if job == nil {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	httpx.JSON(w, http.StatusOK, toJobPayload(job))
}

type logReq struct {
	Chunk string `json:"chunk"`
}

func (h *Handlers) StepLog(w http.ResponseWriter, r *http.Request) {
	a, ok := agentFromContext(r.Context())
	if !ok {
		httpx.WriteErr(w, domain.ErrUnauthorized)
		return
	}
	jobID, stepIdx, err := parseJobStep(r)
	if err != nil {
		httpx.WriteErr(w, domain.ErrInvalidInput.Wrap(err))
		return
	}
	var req logReq
	if err := httpx.DecodeJSON(r, &req); err != nil {
		httpx.WriteErr(w, domain.ErrInvalidInput.Wrap(err))
		return
	}
	if err := h.Svc.AppendLog(r.Context(), a.ID, jobID, stepIdx, req.Chunk); err != nil {
		httpx.WriteErr(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"ok": true})
}

type completeStepReq struct {
	ExitCode int `json:"exitCode"`
}

func (h *Handlers) StepComplete(w http.ResponseWriter, r *http.Request) {
	a, ok := agentFromContext(r.Context())
	if !ok {
		httpx.WriteErr(w, domain.ErrUnauthorized)
		return
	}
	jobID, stepIdx, err := parseJobStep(r)
	if err != nil {
		httpx.WriteErr(w, domain.ErrInvalidInput.Wrap(err))
		return
	}
	var req completeStepReq
	if err := httpx.DecodeJSON(r, &req); err != nil {
		httpx.WriteErr(w, domain.ErrInvalidInput.Wrap(err))
		return
	}
	if err := h.Svc.CompleteStep(r.Context(), a.ID, jobID, stepIdx, req.ExitCode); err != nil {
		httpx.WriteErr(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (h *Handlers) UploadArtifact(w http.ResponseWriter, r *http.Request) {
	a, ok := agentFromContext(r.Context())
	if !ok {
		httpx.WriteErr(w, domain.ErrUnauthorized)
		return
	}
	jobID, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		httpx.WriteErr(w, domain.ErrInvalidInput.Wrap(err))
		return
	}
	if err := r.ParseMultipartForm(64 << 20); err != nil {
		httpx.WriteErr(w, domain.ErrInvalidInput.Wrap(err))
		return
	}
	name := r.FormValue("name")
	file, hdr, err := r.FormFile("file")
	if err != nil {
		httpx.WriteErr(w, domain.ErrInvalidInput.Wrap(err))
		return
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, 64<<20))
	if err != nil {
		httpx.WriteErr(w, domain.ErrInvalidInput.Wrap(err))
		return
	}
	if name == "" {
		name = hdr.Filename
	}
	ct := hdr.Header.Get("Content-Type")
	art, err := h.Svc.UploadArtifact(r.Context(), a.ID, jobID, name, data, ct)
	if err != nil {
		httpx.WriteErr(w, err)
		return
	}
	httpx.JSON(w, http.StatusCreated, toArtifactView(art))
}

type completeJobReq struct {
	Status string `json:"status"`
}

func (h *Handlers) JobComplete(w http.ResponseWriter, r *http.Request) {
	a, ok := agentFromContext(r.Context())
	if !ok {
		httpx.WriteErr(w, domain.ErrUnauthorized)
		return
	}
	jobID, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		httpx.WriteErr(w, domain.ErrInvalidInput.Wrap(err))
		return
	}
	var req completeJobReq
	if err := httpx.DecodeJSON(r, &req); err != nil {
		httpx.WriteErr(w, domain.ErrInvalidInput.Wrap(err))
		return
	}
	if err := h.Svc.CompleteJob(r.Context(), a.ID, jobID, req.Status); err != nil {
		httpx.WriteErr(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"ok": true})
}

func parseJobStep(r *http.Request) (jobID int64, stepIdx int, err error) {
	jobID, err = strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		return 0, 0, err
	}
	stepIdx, err = strconv.Atoi(chi.URLParam(r, "n"))
	return jobID, stepIdx, err
}

// --- UI / project APIs ---

func (h *Handlers) currentUser(w http.ResponseWriter, r *http.Request) (int64, bool) {
	u, ok := auth.UserFromContext(r.Context())
	if !ok {
		httpx.WriteErr(w, domain.ErrUnauthorized)
	}
	return u.ID, ok
}

func (h *Handlers) ListAgentsUI(w http.ResponseWriter, r *http.Request) {
	uid, ok := h.currentUser(w, r)
	if !ok {
		return
	}
	items, err := h.Svc.ListAgents(r.Context(), chi.URLParam(r, "key"), uid)
	if err != nil {
		httpx.WriteErr(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"items": toAgentViews(items)})
}

func (h *Handlers) CreateRegTokenUI(w http.ResponseWriter, r *http.Request) {
	uid, ok := h.currentUser(w, r)
	if !ok {
		return
	}
	tok, err := h.Svc.CreateRegToken(r.Context(), chi.URLParam(r, "key"), uid)
	if err != nil {
		httpx.WriteErr(w, err)
		return
	}
	httpx.JSON(w, http.StatusCreated, toRegTokenView(tok))
}

func (h *Handlers) AgentRoutes(r chi.Router) {
	r.Post("/register", h.Register)
	r.Group(func(ar chi.Router) {
		ar.Use(h.RequireAgent)
		ar.Post("/heartbeat", h.Heartbeat)
		ar.Post("/jobs/poll", h.Poll)
		ar.Post("/jobs/{id}/steps/{n}/log", h.StepLog)
		ar.Post("/jobs/{id}/steps/{n}/complete", h.StepComplete)
		ar.Post("/jobs/{id}/artifacts", h.UploadArtifact)
		ar.Post("/jobs/{id}/complete", h.JobComplete)
	})
}

func (h *Handlers) UIRoutes(r chi.Router, mw *auth.Middleware) {
	r.Group(func(pr chi.Router) {
		pr.Use(mw.RequireUser)
		pr.Get("/projects/{key}/agents", h.ListAgentsUI)
		pr.Post("/projects/{key}/agent-registration-tokens", h.CreateRegTokenUI)
	})
}

// SetPollWait allows the composition root to tune the poll window.
func (h *Handlers) SetPollWait(d time.Duration) { h.Svc.PollWait = d }
