package store

import (
	"context"

	domainpipe "github.com/starleapstudio/ai-devops/internal/api/pipelines/domain"
	"github.com/starleapstudio/ai-devops/internal/api/shared/domain"
	interfaces "github.com/starleapstudio/ai-devops/internal/api/shared/ports"
)

// Compile-time proof: the outbound Store implements the PipelineRepository port.
var _ interfaces.PipelineRepository = (*Store)(nil)

// ListPipelines implements the port.
func (s *Store) ListPipelines(ctx context.Context, projectID int64) ([]interfaces.Pipeline, error) {
	list, err := s.listPipelines(ctx, projectID)
	if err != nil {
		return nil, err
	}
	out := make([]interfaces.Pipeline, 0, len(list))
	for _, p := range list {
		out = append(out, toPortPipeline(p))
	}
	return out, nil
}

// GetPipeline implements the port.
func (s *Store) GetPipeline(ctx context.Context, projectID, id int64) (interfaces.Pipeline, error) {
	p, err := s.getPipeline(ctx, projectID, id)
	if err != nil {
		return interfaces.Pipeline{}, err
	}
	return toPortPipeline(p), nil
}

// CreatePipeline implements the port.
func (s *Store) CreatePipeline(ctx context.Context, projectID, repoID int64, name, yamlPath, defaultBranch string) (interfaces.Pipeline, error) {
	p, err := s.createPipeline(ctx, projectID, repoID, name, yamlPath, defaultBranch)
	if err != nil {
		return interfaces.Pipeline{}, err
	}
	return toPortPipeline(p), nil
}

// CreateManualRun implements the port: returns the queued run (steps included).
func (s *Store) CreateManualRun(ctx context.Context, projectID, pipelineID int64, branch string) (interfaces.Run, error) {
	res, err := s.createManualRun(ctx, projectID, pipelineID, branch)
	if err != nil {
		return interfaces.Run{}, err
	}
	return toPortRun(res.Run), nil
}

// CancelRun implements the port.
func (s *Store) CancelRun(ctx context.Context, projectID, runID int64) (interfaces.Run, error) {
	r, err := s.cancelRun(ctx, projectID, runID)
	if err != nil {
		return interfaces.Run{}, err
	}
	return toPortRun(r), nil
}

// Rerun implements the port.
func (s *Store) Rerun(ctx context.Context, projectID, runID int64) (interfaces.Run, error) {
	prev, err := s.getRun(ctx, projectID, runID)
	if err != nil {
		return interfaces.Run{}, err
	}
	return s.CreateTriggeredRun(ctx, projectID, prev.PipelineID, "manual", prev.Branch, prev.CommitSHA)
}

// ExpireArtifacts implements the port.
func (s *Store) ExpireArtifacts(ctx context.Context, ttlDays int) (int, error) {
	return s.expireArtifacts(ctx, ttlDays)
}

// RequeueRunsForStaleAgents implements the port.
func (s *Store) RequeueRunsForStaleAgents(ctx context.Context, timeoutSec int) (int, error) {
	return s.requeueRunsForStaleAgents(ctx, timeoutSec)
}

// CreateTriggeredRun implements the port.
func (s *Store) CreateTriggeredRun(ctx context.Context, projectID, pipelineID int64, trigger, branch, commitSHA string) (interfaces.Run, error) {
	res, err := s.createTriggeredRun(ctx, projectID, pipelineID, trigger, branch, commitSHA)
	if err != nil {
		return interfaces.Run{}, err
	}
	return toPortRun(res.Run), nil
}

// ReadPipelineYAML implements the port.
func (s *Store) ReadPipelineYAML(ctx context.Context, projectID, pipelineID int64, branch string) ([]byte, error) {
	p, err := s.getPipeline(ctx, projectID, pipelineID)
	if err != nil {
		return nil, err
	}
	if branch == "" {
		branch = p.DefaultBranch
	}
	_, diskPath, _, err := s.repoDisk(ctx, p.RepoID)
	if err != nil {
		return nil, err
	}
	raw, err := s.readYAML(diskPath, branch, p.YAMLPath)
	if err != nil || len(raw) == 0 {
		return []byte(domainpipe.DefaultPipelineYAML), nil
	}
	return raw, nil
}

// ListPipelinesByRepo implements the port.
func (s *Store) ListPipelinesByRepo(ctx context.Context, projectID, repoID int64) ([]interfaces.Pipeline, error) {
	list, err := s.listPipelinesByRepo(ctx, projectID, repoID)
	if err != nil {
		return nil, err
	}
	out := make([]interfaces.Pipeline, 0, len(list))
	for _, p := range list {
		out = append(out, toPortPipeline(p))
	}
	return out, nil
}

// ListRunsByCommit implements the port.
func (s *Store) ListRunsByCommit(ctx context.Context, projectID, repoID int64, commitSHA string) ([]interfaces.Run, error) {
	list, err := s.listRunsByCommit(ctx, projectID, repoID, commitSHA)
	if err != nil {
		return nil, err
	}
	out := make([]interfaces.Run, 0, len(list))
	for _, r := range list {
		out = append(out, toPortRun(r))
	}
	return out, nil
}

// ListRuns implements the port.
func (s *Store) ListRuns(ctx context.Context, projectID int64, recent bool) ([]interfaces.Run, error) {
	list, err := s.listRuns(ctx, projectID, recent)
	if err != nil {
		return nil, err
	}
	out := make([]interfaces.Run, 0, len(list))
	for _, r := range list {
		out = append(out, toPortRun(r))
	}
	return out, nil
}

// GetRun implements the port.
func (s *Store) GetRun(ctx context.Context, projectID, runID int64) (interfaces.Run, error) {
	r, err := s.getRun(ctx, projectID, runID)
	if err != nil {
		return interfaces.Run{}, err
	}
	return toPortRun(r), nil
}

// GetRunUnscoped implements the port (agent ownership verification).
func (s *Store) GetRunUnscoped(ctx context.Context, runID int64) (interfaces.Run, error) {
	r, projectID, err := s.getRunByID(ctx, runID)
	if err != nil {
		return interfaces.Run{}, err
	}
	steps, err := s.listSteps(ctx, runID)
	if err != nil {
		return interfaces.Run{}, err
	}
	r.Steps = steps
	out := toPortRun(r)
	out.ProjectID = projectID
	return out, nil
}

// ListArtifacts implements the port.
func (s *Store) ListArtifacts(ctx context.Context, runID int64) ([]interfaces.Artifact, error) {
	list, err := s.listArtifacts(ctx, runID)
	if err != nil {
		return nil, err
	}
	out := make([]interfaces.Artifact, 0, len(list))
	for _, a := range list {
		out = append(out, toPortArtifact(a))
	}
	return out, nil
}

// GetArtifact implements the port.
func (s *Store) GetArtifact(ctx context.Context, projectID, artifactID int64) (art interfaces.Artifact, absPath string, err error) {
	a, abs, err := s.getArtifact(ctx, projectID, artifactID)
	if err != nil {
		return interfaces.Artifact{}, "", err
	}
	return toPortArtifact(a), abs, nil
}

// ReadStepLog implements the port.
func (s *Store) ReadStepLog(ctx context.Context, runID int64, stepIndex int) (string, error) {
	return s.readStepLog(ctx, runID, stepIndex)
}

// ClaimQueuedRun implements the port.
func (s *Store) ClaimQueuedRun(ctx context.Context, agentID int64, agentLabels []string) (runID int64, ok bool, err error) {
	return s.claimQueuedRun(ctx, agentID, agentLabels)
}

// AppendStepLog implements the port.
func (s *Store) AppendStepLog(ctx context.Context, runID int64, stepIndex int, chunk string) error {
	return s.appendStepLog(ctx, runID, stepIndex, chunk)
}

// CompleteStep implements the port.
func (s *Store) CompleteStep(ctx context.Context, runID int64, stepIndex int, exitCode int) error {
	return s.completeStep(ctx, runID, stepIndex, exitCode)
}

// CompleteRun implements the port.
func (s *Store) CompleteRun(ctx context.Context, runID int64, status string) error {
	return s.completeRun(ctx, runID, status)
}

// SaveArtifact implements the port.
func (s *Store) SaveArtifact(ctx context.Context, runID int64, name string, data []byte, contentType string) (interfaces.Artifact, error) {
	a, err := s.saveArtifact(ctx, runID, name, data, contentType)
	if err != nil {
		return interfaces.Artifact{}, err
	}
	return toPortArtifact(a), nil
}

// LoadJob implements the port: assembles the agent job payload for a run.
func (s *Store) LoadJob(ctx context.Context, runID int64) (interfaces.Job, error) {
	flat, env, labels, _, repoName, err := s.LoadFlatStepsForRun(ctx, runID)
	if err != nil {
		return interfaces.Job{}, err
	}
	projectKey, repoName2, _, branch, sha, err := s.JobMeta(ctx, runID)
	if err != nil {
		return interfaces.Job{}, err
	}
	if repoName2 != "" {
		repoName = repoName2
	}
	return interfaces.Job{
		JobID: runID, CommitSHA: sha, Branch: branch,
		ProjectKey: projectKey, RepoName: repoName,
		Env: env, Labels: labels, Steps: flat,
	}, nil
}

// --- row model -> port type converters ---

func toPortPipeline(p Pipeline) interfaces.Pipeline {
	return interfaces.Pipeline{
		ID: p.ID, ProjectID: p.ProjectID, RepoID: p.RepoID, RepoName: p.RepoName,
		Name: p.Name, YAMLPath: p.YAMLPath, DefaultBranch: p.DefaultBranch, YAMLPreview: p.YAMLPreview,
	}
}

func toPortRun(r Run) interfaces.Run {
	out := interfaces.Run{
		ID: r.ID, PipelineID: r.PipelineID, PipelineName: r.PipelineName, Status: r.Status,
		Trigger: r.Trigger, CommitSHA: r.CommitSHA, Branch: r.Branch,
		AgentID: r.AgentID, StartedAt: r.StartedAt, FinishedAt: r.FinishedAt, CreatedAt: r.CreatedAt,
	}
	for _, st := range r.Steps {
		out.Steps = append(out.Steps, interfaces.Step{
			ID: st.ID, RunID: st.RunID, StepIndex: st.StepIndex, Name: st.Name,
			Status: st.Status, LogPath: st.LogPath, ExitCode: st.ExitCode,
		})
	}
	return out
}

func toPortArtifact(a Artifact) interfaces.Artifact {
	return interfaces.Artifact{
		ID: a.ID, RunID: a.RunID, Name: a.Name, ObjectKey: a.ObjectKey,
		SizeBytes: a.SizeBytes, ContentType: a.ContentType, CreatedAt: a.CreatedAt,
		DownloadURL: a.DownloadURL,
	}
}

var _ = domain.ErrNotFound
