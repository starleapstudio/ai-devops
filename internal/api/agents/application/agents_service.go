package application

import (
	"context"
	"strings"
	"time"

	projapp "github.com/starleapstudio/ai-devops/internal/api/projects/application"
	"github.com/starleapstudio/ai-devops/internal/api/shared/domain"
	interfaces "github.com/starleapstudio/ai-devops/internal/api/shared/ports"
	"github.com/starleapstudio/ai-devops/internal/api/shared/redact"
)

// AgentsService is the inbound application port implementation for the agent
// coordinator: registration, heartbeat, job polling, log/step/artifact
// reporting. All orchestration is business logic and lives here.
type AgentsService struct {
	Agents    interfaces.AgentRepository
	Pipelines interfaces.PipelineRepository
	Projects  *projapp.ProjectsService
	Secrets   *projapp.SecretsService // optional; inject + redact
	AppBase   string
	Tokens    interfaces.TokenHasher
	PollWait  time.Duration
}

func NewAgentsService(agents interfaces.AgentRepository, pipelines interfaces.PipelineRepository, projects *projapp.ProjectsService, appBase string, tokens interfaces.TokenHasher) *AgentsService {
	return &AgentsService{
		Agents: agents, Pipelines: pipelines, Projects: projects,
		AppBase: appBase, Tokens: tokens, PollWait: 25 * time.Second,
	}
}

// WithSecrets wires project secret inject/redact.
func (s *AgentsService) WithSecrets(secrets *projapp.SecretsService) *AgentsService {
	s.Secrets = secrets
	return s
}

// RegisterAgent registers a new agent from a registration token.
func (s *AgentsService) RegisterAgent(ctx context.Context, regToken, name string, labels []string) (interfaces.Agent, string, error) {
	a, token, err := s.Agents.Register(ctx, regToken, name, labels)
	if err != nil {
		return interfaces.Agent{}, "", err
	}
	_ = s.Agents.Heartbeat(ctx, a.ID, "online")
	a.Status = "online"
	return a, token, nil
}

// Authenticate resolves an agent by token hash.
func (s *AgentsService) Authenticate(ctx context.Context, tokenHash string) (interfaces.Agent, error) {
	return s.Agents.FindByTokenHash(ctx, tokenHash)
}

// Heartbeat updates an agent's liveness status.
func (s *AgentsService) Heartbeat(ctx context.Context, agentID int64, status string) error {
	if status == "" {
		status = "online"
	}
	return s.Agents.Heartbeat(ctx, agentID, status)
}

// PollJob long-polls for a queued run claimable by the agent.
// Returns nil job (not an error) when nothing was claimed before the deadline.
func (s *AgentsService) PollJob(ctx context.Context, agentID int64) (*interfaces.Job, error) {
	_ = s.Agents.Heartbeat(ctx, agentID, "online")
	wait := s.PollWait
	if wait <= 0 {
		wait = 25 * time.Second
	}
	deadline := time.Now().Add(wait)
	for {
		runID, ok, err := s.Pipelines.ClaimQueuedRun(ctx, agentID, s.agentLabels(ctx, agentID))
		if err != nil {
			return nil, err
		}
		if ok {
			_ = s.Agents.Heartbeat(ctx, agentID, "busy")
			job, err := s.Pipelines.LoadJob(ctx, runID)
			if err != nil {
				_ = s.Pipelines.CompleteRun(ctx, runID, "failed")
				return nil, err
			}
			if job.CloneURL == "" {
				base := strings.TrimRight(s.AppBase, "/")
				job.CloneURL = base + "/git/" + job.ProjectKey + "/" + job.RepoName + ".git"
			}
			s.injectSecrets(ctx, &job)
			return &job, nil
		}
		if time.Now().After(deadline) {
			return nil, nil
		}
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(200 * time.Millisecond):
		}
	}
}

func (s *AgentsService) agentLabels(ctx context.Context, agentID int64) []string {
	a, err := s.Agents.GetAgent(ctx, agentID)
	if err != nil {
		return nil
	}
	return a.Labels
}

// assertAgentOwnsRun verifies the run was claimed by the given agent.
func (s *AgentsService) assertAgentOwnsRun(ctx context.Context, agentID, runID int64) error {
	run, err := s.Pipelines.GetRunUnscoped(ctx, runID)
	if err != nil {
		return err
	}
	if run.AgentID == nil || *run.AgentID != agentID {
		return domain.ErrForbidden
	}
	return nil
}

func (s *AgentsService) injectSecrets(ctx context.Context, job *interfaces.Job) {
	if s.Secrets == nil || job == nil {
		return
	}
	pid, err := s.Secrets.ResolveProjectID(ctx, job.ProjectKey)
	if err != nil {
		return
	}
	m, err := s.Secrets.PlaintextMap(ctx, pid)
	if err != nil || len(m) == 0 {
		return
	}
	if job.Env == nil {
		job.Env = map[string]string{}
	}
	for k, v := range m {
		job.Env[k] = v // secrets override YAML env on name clash
	}
}

func (s *AgentsService) secretValuesForRun(ctx context.Context, runID int64) []string {
	if s.Secrets == nil {
		return nil
	}
	run, err := s.Pipelines.GetRunUnscoped(ctx, runID)
	if err != nil {
		return nil
	}
	pid := run.ProjectID
	if pid == 0 {
		return nil
	}
	vals, err := s.Secrets.PlaintextValues(ctx, pid)
	if err != nil {
		return nil
	}
	return vals
}

// AppendLog appends a step log chunk after verifying agent ownership.
// Secret plaintext substrings are redacted before they hit disk.
func (s *AgentsService) AppendLog(ctx context.Context, agentID, runID int64, step int, chunk string) error {
	if err := s.assertAgentOwnsRun(ctx, agentID, runID); err != nil {
		return err
	}
	chunk = redact.Secrets(chunk, s.secretValuesForRun(ctx, runID))
	return s.Pipelines.AppendStepLog(ctx, runID, step, chunk)
}

// CompleteStep marks a step done after verifying agent ownership.
func (s *AgentsService) CompleteStep(ctx context.Context, agentID, runID int64, step, exitCode int) error {
	if err := s.assertAgentOwnsRun(ctx, agentID, runID); err != nil {
		return err
	}
	return s.Pipelines.CompleteStep(ctx, runID, step, exitCode)
}

// UploadArtifact stores an artifact after verifying agent ownership.
func (s *AgentsService) UploadArtifact(ctx context.Context, agentID, runID int64, name string, data []byte, contentType string) (interfaces.Artifact, error) {
	if err := s.assertAgentOwnsRun(ctx, agentID, runID); err != nil {
		return interfaces.Artifact{}, err
	}
	return s.Pipelines.SaveArtifact(ctx, runID, name, data, contentType)
}

// CompleteJob finalizes a run after verifying agent ownership.
func (s *AgentsService) CompleteJob(ctx context.Context, agentID int64, runID int64, status string) error {
	if err := s.assertAgentOwnsRun(ctx, agentID, runID); err != nil {
		return err
	}
	if err := s.Pipelines.CompleteRun(ctx, runID, status); err != nil {
		return err
	}
	return s.Agents.Heartbeat(ctx, agentID, "online")
}

// --- project-scoped UI operations ---

func (s *AgentsService) ListAgents(ctx context.Context, projectKey string, userID int64) ([]interfaces.Agent, error) {
	if _, err := s.Projects.GetForUser(ctx, projectKey, userID); err != nil {
		return nil, err
	}
	return s.Agents.ListAgents(ctx)
}

func (s *AgentsService) CreateRegToken(ctx context.Context, projectKey string, userID int64) (interfaces.CreatedRegistrationToken, error) {
	if _, err := s.Projects.RequireAdmin(ctx, projectKey, userID); err != nil {
		return interfaces.CreatedRegistrationToken{}, err
	}
	pool, err := s.Agents.EnsureDefaultPool(ctx)
	if err != nil {
		return interfaces.CreatedRegistrationToken{}, err
	}
	return s.Agents.CreateRegistrationToken(ctx, pool.ID, 24*time.Hour)
}

// EnsureDefaultPool bootstraps the default pool at startup.
func (s *AgentsService) EnsureDefaultPool(ctx context.Context) (interfaces.Pool, error) {
	return s.Agents.EnsureDefaultPool(ctx)
}

// ReclaimStale requeues jobs held by agents whose heartbeat timed out, then marks those agents offline.
func (s *AgentsService) ReclaimStale(ctx context.Context, timeoutSec int) (int, error) {
	if timeoutSec <= 0 {
		timeoutSec = 90
	}
	n, err := s.Pipelines.RequeueRunsForStaleAgents(ctx, timeoutSec)
	if err != nil {
		return 0, err
	}
	if err := s.Agents.MarkOfflineStale(ctx, timeoutSec); err != nil {
		return n, err
	}
	return n, nil
}
