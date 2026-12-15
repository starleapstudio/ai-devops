package application

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/starleapstudio/ai-devops/internal/api/shared/domain"
	domainpipe "github.com/starleapstudio/ai-devops/internal/api/pipelines/domain"
	projapp "github.com/starleapstudio/ai-devops/internal/api/projects/application"
	interfaces "github.com/starleapstudio/ai-devops/internal/api/shared/ports"
)

type PipelinesService struct {
	Pipelines interfaces.PipelineRepository
	Agents    interfaces.AgentRepository
	Projects  *projapp.ProjectsService
	AppBase   string
	Tokens    interfaces.TokenHasher
	PollWait  time.Duration
}

func NewPipelinesService(pipes interfaces.PipelineRepository, agents interfaces.AgentRepository, projects *projapp.ProjectsService, appBase string, tokens interfaces.TokenHasher) *PipelinesService {
	return &PipelinesService{
		Pipelines: pipes, Agents: agents, Projects: projects, AppBase: appBase, Tokens: tokens,
		PollWait: 25 * time.Second,
	}
}

func (s *PipelinesService) ListPipelines(ctx context.Context, projectKey string, userID int64) ([]interfaces.Pipeline, error) {
	p, err := s.Projects.GetForUser(ctx, projectKey, userID)
	if err != nil {
		return nil, err
	}
	return s.Pipelines.ListPipelines(ctx, p.ID)
}

func (s *PipelinesService) CreatePipeline(ctx context.Context, projectKey string, userID, repoID int64, name, yamlPath, defaultBranch string) (interfaces.Pipeline, error) {
	p, err := s.Projects.RequireRole(ctx, projectKey, userID, true)
	if err != nil {
		return interfaces.Pipeline{}, err
	}
	return s.Pipelines.CreatePipeline(ctx, p.ID, repoID, name, yamlPath, defaultBranch)
}

func (s *PipelinesService) GetPipeline(ctx context.Context, projectKey string, userID, id int64) (interfaces.Pipeline, error) {
	p, err := s.Projects.GetForUser(ctx, projectKey, userID)
	if err != nil {
		return interfaces.Pipeline{}, err
	}
	return s.Pipelines.GetPipeline(ctx, p.ID, id)
}

func (s *PipelinesService) TriggerManual(ctx context.Context, projectKey string, userID, pipelineID int64, branch string) (interfaces.Run, error) {
	p, err := s.Projects.RequireRole(ctx, projectKey, userID, true)
	if err != nil {
		return interfaces.Run{}, err
	}
	return s.Pipelines.CreateManualRun(ctx, p.ID, pipelineID, branch)
}

func (s *PipelinesService) ListRuns(ctx context.Context, projectKey string, userID int64, recent bool) ([]interfaces.Run, error) {
	p, err := s.Projects.GetForUser(ctx, projectKey, userID)
	if err != nil {
		return nil, err
	}
	return s.Pipelines.ListRuns(ctx, p.ID, recent)
}

func (s *PipelinesService) GetRun(ctx context.Context, projectKey string, userID, runID int64) (interfaces.Run, []interfaces.Artifact, error) {
	p, err := s.Projects.GetForUser(ctx, projectKey, userID)
	if err != nil {
		return interfaces.Run{}, nil, err
	}
	run, err := s.Pipelines.GetRun(ctx, p.ID, runID)
	if err != nil {
		return interfaces.Run{}, nil, err
	}
	arts, err := s.Pipelines.ListArtifacts(ctx, runID)
	if err != nil {
		return interfaces.Run{}, nil, err
	}
	for i := range arts {
		arts[i].DownloadURL = "/api/v1/projects/" + p.Key + "/artifacts/" + fmt.Sprintf("%d", arts[i].ID) + "/download"
	}
	return run, arts, nil
}

func (s *PipelinesService) CreateRegToken(ctx context.Context, projectKey string, userID int64) (interfaces.CreatedRegistrationToken, error) {
	if _, err := s.Projects.RequireAdmin(ctx, projectKey, userID); err != nil {
		return interfaces.CreatedRegistrationToken{}, err
	}
	pool, err := s.Agents.EnsureDefaultPool(ctx)
	if err != nil {
		return interfaces.CreatedRegistrationToken{}, err
	}
	return s.Agents.CreateRegistrationToken(ctx, pool.ID, 24*time.Hour)
}

func (s *PipelinesService) ListAgents(ctx context.Context, projectKey string, userID int64) ([]interfaces.Agent, error) {
	if _, err := s.Projects.GetForUser(ctx, projectKey, userID); err != nil {
		return nil, err
	}
	return s.Agents.ListAgents(ctx)
}

func (s *PipelinesService) RegisterAgent(ctx context.Context, regToken, name string, labels []string) (interfaces.Agent, string, error) {
	a, token, err := s.Agents.Register(ctx, regToken, name, labels)
	if err != nil {
		return interfaces.Agent{}, "", err
	}
	_ = s.Agents.Heartbeat(ctx, a.ID, "online")
	a.Status = "online"
	return a, token, nil
}

func (s *PipelinesService) AgentHeartbeat(ctx context.Context, tokenHash, status string) error {
	a, err := s.Agents.FindByTokenHash(ctx, tokenHash)
	if err != nil {
		return domain.ErrUnauthorized
	}
	if status == "" {
		status = "online"
	}
	return s.Agents.Heartbeat(ctx, a.ID, status)
}

func (s *PipelinesService) PollJob(ctx context.Context, tokenHash string) (*interfaces.Job, error) {
	a, err := s.Agents.FindByTokenHash(ctx, tokenHash)
	if err != nil {
		return nil, domain.ErrUnauthorized
	}
	_ = s.Agents.Heartbeat(ctx, a.ID, "online")
	wait := s.PollWait
	if wait <= 0 {
		wait = 25 * time.Second
	}
	deadline := time.Now().Add(wait)
	for {
		runID, ok, err := s.Pipelines.ClaimQueuedRun(ctx, a.ID, a.Labels)
		if err != nil {
			return nil, err
		}
		if ok {
			_ = s.Agents.Heartbeat(ctx, a.ID, "busy")
			job, err := s.Pipelines.LoadJob(ctx, runID)
			if err != nil {
				_ = s.Pipelines.CompleteRun(ctx, runID, "failed")
				return nil, err
			}
			if job.CloneURL == "" {
				base := strings.TrimRight(s.AppBase, "/")
				job.CloneURL = base + "/git/" + job.ProjectKey + "/" + job.RepoName + ".git"
			}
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

func (s *PipelinesService) AppendLog(ctx context.Context, tokenHash string, runID int64, step int, chunk string) error {
	if _, err := s.Agents.FindByTokenHash(ctx, tokenHash); err != nil {
		return domain.ErrUnauthorized
	}
	return s.Pipelines.AppendStepLog(ctx, runID, step, chunk)
}

func (s *PipelinesService) CompleteStep(ctx context.Context, tokenHash string, runID int64, step, exitCode int) error {
	if _, err := s.Agents.FindByTokenHash(ctx, tokenHash); err != nil {
		return domain.ErrUnauthorized
	}
	_ = domainpipe.StepStatusFromExit(exitCode)
	return s.Pipelines.CompleteStep(ctx, runID, step, exitCode)
}

func (s *PipelinesService) CompleteJob(ctx context.Context, tokenHash string, runID int64, status string) error {
	a, err := s.Agents.FindByTokenHash(ctx, tokenHash)
	if err != nil {
		return domain.ErrUnauthorized
	}
	status = domainpipe.NormalizeRunStatus(status)
	if err := s.Pipelines.CompleteRun(ctx, runID, status); err != nil {
		return err
	}
	return s.Agents.Heartbeat(ctx, a.ID, "online")
}

func (s *PipelinesService) UploadArtifact(ctx context.Context, tokenHash string, runID int64, name string, data []byte, contentType string) (interfaces.Artifact, error) {
	if _, err := s.Agents.FindByTokenHash(ctx, tokenHash); err != nil {
		return interfaces.Artifact{}, domain.ErrUnauthorized
	}
	if err := domainpipe.ValidateArtifactName(name); err != nil {
		return interfaces.Artifact{}, err
	}
	return s.Pipelines.SaveArtifact(ctx, runID, name, data, contentType)
}
