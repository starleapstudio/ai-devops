package application

import (
	"context"
	"fmt"

	projapp "github.com/starleapstudio/ai-devops/internal/api/projects/application"
	interfaces "github.com/starleapstudio/ai-devops/internal/api/shared/ports"
)

// PipelinesService is the inbound application port implementation for the
// project-scoped pipeline UI APIs. Agent-protocol orchestration (poll, logs,
// step/artifact reporting) lives in the agents module's AgentsService.
type PipelinesService struct {
	Pipelines interfaces.PipelineRepository
	Projects  *projapp.ProjectsService
	AppBase   string
}

func NewPipelinesService(pipes interfaces.PipelineRepository, projects *projapp.ProjectsService, appBase string) *PipelinesService {
	return &PipelinesService{Pipelines: pipes, Projects: projects, AppBase: appBase}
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

// ReadRunLog returns a step log for a run readable by the user.
func (s *PipelinesService) ReadRunLog(ctx context.Context, projectKey string, userID, runID int64, step int) (string, error) {
	p, err := s.Projects.GetForUser(ctx, projectKey, userID)
	if err != nil {
		return "", err
	}
	if _, err := s.Pipelines.GetRun(ctx, p.ID, runID); err != nil {
		return "", err
	}
	return s.Pipelines.ReadStepLog(ctx, runID, step)
}

// CancelRun cancels a queued or running pipeline run. Requires developer/admin.
func (s *PipelinesService) CancelRun(ctx context.Context, projectKey string, userID, runID int64) (interfaces.Run, error) {
	p, err := s.Projects.RequireRole(ctx, projectKey, userID, true)
	if err != nil {
		return interfaces.Run{}, err
	}
	return s.Pipelines.CancelRun(ctx, p.ID, runID)
}

// Rerun queues a new run with the same pipeline, branch, and commit SHA.
func (s *PipelinesService) Rerun(ctx context.Context, projectKey string, userID, runID int64) (interfaces.Run, error) {
	p, err := s.Projects.RequireRole(ctx, projectKey, userID, true)
	if err != nil {
		return interfaces.Run{}, err
	}
	if _, err := s.Pipelines.GetRun(ctx, p.ID, runID); err != nil {
		return interfaces.Run{}, err
	}
	return s.Pipelines.Rerun(ctx, p.ID, runID)
}

// ExpireArtifacts removes artifacts older than ttlDays. Used by the maintenance loop.
func (s *PipelinesService) ExpireArtifacts(ctx context.Context, ttlDays int) (int, error) {
	return s.Pipelines.ExpireArtifacts(ctx, ttlDays)
}

// GetArtifact returns artifact metadata + absolute path for download.
func (s *PipelinesService) GetArtifact(ctx context.Context, projectKey string, userID, artifactID int64) (interfaces.Artifact, string, error) {
	p, err := s.Projects.GetForUser(ctx, projectKey, userID)
	if err != nil {
		return interfaces.Artifact{}, "", err
	}
	return s.Pipelines.GetArtifact(ctx, p.ID, artifactID)
}
