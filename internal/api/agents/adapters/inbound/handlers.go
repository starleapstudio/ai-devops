package agentcoord

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/starleapstudio/ai-devops/internal/api/auth/adapters/inbound"
	"github.com/starleapstudio/ai-devops/pkg/httpx"
	"github.com/starleapstudio/ai-devops/internal/api/pipelines/adapters/inbound"
	"github.com/starleapstudio/ai-devops/internal/api/projects/adapters/inbound"
)

type ctxKey int

const agentCtxKey ctxKey = 1

func AgentFromContext(ctx context.Context) (Agent, bool) {
	a, ok := ctx.Value(agentCtxKey).(Agent)
	return a, ok
}

type Handlers struct {
	Store      *Store
	Pipelines  *pipelines.Store
	Projects   *projects.Store
	AppBaseURL string
	PollWait   time.Duration
}

func (h *Handlers) RequireAgent(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authz := r.Header.Get("Authorization")
		token := ""
		if strings.HasPrefix(strings.ToLower(authz), "bearer ") {
			token = strings.TrimSpace(authz[7:])
		}
		if token == "" {
			httpx.Error(w, http.StatusUnauthorized, "需要 Agent Bearer token")
			return
		}
		a, err := h.Store.FindByTokenHash(r.Context(), auth.HashPAT(token))
		if err != nil {
			httpx.Error(w, http.StatusUnauthorized, "无效的 Agent token")
			return
		}
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), agentCtxKey, a)))
	})
}

// FindAgentByToken exposes agent lookup for githttp read-only clone.
func (h *Handlers) FindAgentByToken(ctx context.Context, plaintext string) (Agent, error) {
	return h.Store.FindByTokenHash(ctx, auth.HashPAT(plaintext))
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
		httpx.Error(w, http.StatusBadRequest, "无效的请求体")
		return
	}
	a, token, err := h.Store.Register(r.Context(), req.Token, req.Name, req.Labels)
	if err != nil {
		if errors.Is(err, auth.ErrInvalidInput) {
			httpx.Error(w, http.StatusBadRequest, "名称或令牌无效")
			return
		}
		if errors.Is(err, auth.ErrUnauthorized) {
			httpx.Error(w, http.StatusUnauthorized, "注册令牌无效或已过期")
			return
		}
		if errors.Is(err, auth.ErrConflict) {
			httpx.Error(w, http.StatusConflict, "注册令牌已使用")
			return
		}
		httpx.Error(w, http.StatusInternalServerError, "注册失败")
		return
	}
	_ = h.Store.Heartbeat(r.Context(), a.ID, "online")
	a.Status = "online"
	httpx.JSON(w, http.StatusCreated, map[string]any{
		"agent": a,
		"token": token,
	})
}

type heartbeatReq struct {
	Status string `json:"status"`
}

func (h *Handlers) Heartbeat(w http.ResponseWriter, r *http.Request) {
	a, ok := AgentFromContext(r.Context())
	if !ok {
		httpx.Error(w, http.StatusUnauthorized, "未认证")
		return
	}
	var req heartbeatReq
	_ = httpx.DecodeJSON(r, &req)
	if req.Status == "" {
		req.Status = "online"
	}
	if err := h.Store.Heartbeat(r.Context(), a.ID, req.Status); err != nil {
		httpx.Error(w, http.StatusInternalServerError, "心跳失败")
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"ok": true})
}

type JobPayload struct {
	JobID      int64                 `json:"jobId"`
	CommitSHA  string                `json:"commitSha"`
	Branch     string                `json:"branch"`
	CloneURL   string                `json:"cloneUrl"`
	ProjectKey string                `json:"projectKey"`
	RepoName   string                `json:"repoName"`
	Env        map[string]string     `json:"env"`
	Labels     []string              `json:"labels"`
	Steps      []pipelines.FlatStep  `json:"steps"`
}

func (h *Handlers) Poll(w http.ResponseWriter, r *http.Request) {
	a, ok := AgentFromContext(r.Context())
	if !ok {
		httpx.Error(w, http.StatusUnauthorized, "未认证")
		return
	}
	_ = h.Store.Heartbeat(r.Context(), a.ID, "online")

	wait := h.PollWait
	if wait <= 0 {
		wait = 25 * time.Second
	}
	deadline := time.Now().Add(wait)
	for {
		runID, claimed, err := h.Pipelines.ClaimQueuedRun(r.Context(), a.ID, a.Labels)
		if err != nil {
			httpx.Error(w, http.StatusInternalServerError, "领取任务失败")
			return
		}
		if claimed {
			_ = h.Store.Heartbeat(r.Context(), a.ID, "busy")
			payload, err := h.buildJob(r.Context(), runID)
			if err != nil {
				_ = h.Pipelines.CompleteRun(r.Context(), runID, "failed")
				httpx.Error(w, http.StatusInternalServerError, "构建任务失败")
				return
			}
			httpx.JSON(w, http.StatusOK, payload)
			return
		}
		if time.Now().After(deadline) {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		select {
		case <-r.Context().Done():
			return
		case <-time.After(1 * time.Second):
		}
	}
}

func (h *Handlers) buildJob(ctx context.Context, runID int64) (JobPayload, error) {
	flat, env, labels, _, repoName, err := h.Pipelines.LoadFlatStepsForRun(ctx, runID)
	if err != nil {
		return JobPayload{}, err
	}
	projectKey, repoName2, _, branch, sha, err := h.Pipelines.JobMeta(ctx, runID)
	if err != nil {
		return JobPayload{}, err
	}
	if repoName2 != "" {
		repoName = repoName2
	}
	base := strings.TrimRight(h.AppBaseURL, "/")
	cloneURL := base + "/git/" + projectKey + "/" + repoName + ".git"
	return JobPayload{
		JobID: runID, CommitSHA: sha, Branch: branch, CloneURL: cloneURL,
		ProjectKey: projectKey, RepoName: repoName, Env: env, Labels: labels, Steps: flat,
	}, nil
}

type logReq struct {
	Chunk string `json:"chunk"`
}

func (h *Handlers) StepLog(w http.ResponseWriter, r *http.Request) {
	a, ok := AgentFromContext(r.Context())
	if !ok {
		httpx.Error(w, http.StatusUnauthorized, "未认证")
		return
	}
	jobID, stepIdx, err := parseJobStep(r)
	if err != nil {
		httpx.Error(w, http.StatusBadRequest, "无效的 job/step")
		return
	}
	if err := h.assertAgentOwnsRun(r, a.ID, jobID); err != nil {
		httpx.Error(w, http.StatusForbidden, "无权操作此任务")
		return
	}
	var req logReq
	if err := httpx.DecodeJSON(r, &req); err != nil {
		httpx.Error(w, http.StatusBadRequest, "无效的请求体")
		return
	}
	if err := h.Pipelines.AppendStepLog(r.Context(), jobID, stepIdx, req.Chunk); err != nil {
		httpx.Error(w, http.StatusInternalServerError, "写入日志失败")
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"ok": true})
}

type completeStepReq struct {
	ExitCode int `json:"exitCode"`
}

func (h *Handlers) StepComplete(w http.ResponseWriter, r *http.Request) {
	a, ok := AgentFromContext(r.Context())
	if !ok {
		httpx.Error(w, http.StatusUnauthorized, "未认证")
		return
	}
	jobID, stepIdx, err := parseJobStep(r)
	if err != nil {
		httpx.Error(w, http.StatusBadRequest, "无效的 job/step")
		return
	}
	if err := h.assertAgentOwnsRun(r, a.ID, jobID); err != nil {
		httpx.Error(w, http.StatusForbidden, "无权操作此任务")
		return
	}
	var req completeStepReq
	if err := httpx.DecodeJSON(r, &req); err != nil {
		httpx.Error(w, http.StatusBadRequest, "无效的请求体")
		return
	}
	if err := h.Pipelines.CompleteStep(r.Context(), jobID, stepIdx, req.ExitCode); err != nil {
		if errors.Is(err, auth.ErrNotFound) {
			httpx.Error(w, http.StatusNotFound, "步骤不存在")
			return
		}
		httpx.Error(w, http.StatusInternalServerError, "完成步骤失败")
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (h *Handlers) UploadArtifact(w http.ResponseWriter, r *http.Request) {
	a, ok := AgentFromContext(r.Context())
	if !ok {
		httpx.Error(w, http.StatusUnauthorized, "未认证")
		return
	}
	jobID, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		httpx.Error(w, http.StatusBadRequest, "无效的 job id")
		return
	}
	if err := h.assertAgentOwnsRun(r, a.ID, jobID); err != nil {
		httpx.Error(w, http.StatusForbidden, "无权操作此任务")
		return
	}
	if err := r.ParseMultipartForm(64 << 20); err != nil {
		httpx.Error(w, http.StatusBadRequest, "无效的 multipart")
		return
	}
	name := r.FormValue("name")
	file, hdr, err := r.FormFile("file")
	if err != nil {
		httpx.Error(w, http.StatusBadRequest, "缺少 file")
		return
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, 64<<20))
	if err != nil {
		httpx.Error(w, http.StatusBadRequest, "读取文件失败")
		return
	}
	if name == "" {
		name = hdr.Filename
	}
	ct := hdr.Header.Get("Content-Type")
	art, err := h.Pipelines.SaveArtifact(r.Context(), jobID, name, data, ct)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "保存产物失败")
		return
	}
	httpx.JSON(w, http.StatusCreated, art)
}

type completeJobReq struct {
	Status string `json:"status"`
}

func (h *Handlers) JobComplete(w http.ResponseWriter, r *http.Request) {
	a, ok := AgentFromContext(r.Context())
	if !ok {
		httpx.Error(w, http.StatusUnauthorized, "未认证")
		return
	}
	jobID, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		httpx.Error(w, http.StatusBadRequest, "无效的 job id")
		return
	}
	if err := h.assertAgentOwnsRun(r, a.ID, jobID); err != nil {
		httpx.Error(w, http.StatusForbidden, "无权操作此任务")
		return
	}
	var req completeJobReq
	if err := httpx.DecodeJSON(r, &req); err != nil {
		httpx.Error(w, http.StatusBadRequest, "无效的请求体")
		return
	}
	if err := h.Pipelines.CompleteRun(r.Context(), jobID, req.Status); err != nil {
		httpx.Error(w, http.StatusInternalServerError, "完成任务失败")
		return
	}
	_ = h.Store.Heartbeat(r.Context(), a.ID, "online")
	httpx.JSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (h *Handlers) assertAgentOwnsRun(r *http.Request, agentID, runID int64) error {
	run, _, err := h.Pipelines.GetRunByID(r.Context(), runID)
	if err != nil {
		return err
	}
	if run.AgentID == nil || *run.AgentID != agentID {
		return auth.ErrForbidden
	}
	return nil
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

func (h *Handlers) ListAgentsUI(w http.ResponseWriter, r *http.Request) {
	_, _, err := h.project(r)
	if err != nil {
		writeProjErr(w, err)
		return
	}
	items, err := h.Store.ListAgents(r.Context())
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "无法列出 Agent")
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"items": items})
}

func (h *Handlers) CreateRegTokenUI(w http.ResponseWriter, r *http.Request) {
	p, _, err := h.project(r)
	if err != nil {
		writeProjErr(w, err)
		return
	}
	if p.MyRole != projects.RoleAdmin {
		httpx.Error(w, http.StatusForbidden, "需要 admin")
		return
	}
	pool, err := h.Store.EnsureDefaultPool(r.Context())
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "无法确保 Agent 池")
		return
	}
	tok, err := h.Store.CreateRegistrationToken(r.Context(), pool.ID, 24*time.Hour)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "创建令牌失败")
		return
	}
	httpx.JSON(w, http.StatusCreated, tok)
}

func (h *Handlers) project(r *http.Request) (projects.Project, auth.User, error) {
	u, ok := auth.UserFromContext(r.Context())
	if !ok {
		return projects.Project{}, auth.User{}, auth.ErrUnauthorized
	}
	p, err := h.Projects.GetByKeyForUser(r.Context(), chi.URLParam(r, "key"), u.ID)
	return p, u, err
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
