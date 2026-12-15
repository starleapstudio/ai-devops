package application

import (
	"context"
	"time"

	"github.com/starleapstudio/ai-devops/internal/api/shared/domain"
	interfaces "github.com/starleapstudio/ai-devops/internal/api/shared/ports"
)

type fakePipes struct {
	pipelines map[int64]interfaces.Pipeline
	runs      map[int64]interfaces.Run
	arts      map[int64][]interfaces.Artifact
	logs      map[string]string
	nextP     int64
	nextR     int64
	jobs      map[int64]interfaces.Job
}

func newFakePipes() *fakePipes {
	return &fakePipes{
		pipelines: map[int64]interfaces.Pipeline{},
		runs:      map[int64]interfaces.Run{},
		arts:      map[int64][]interfaces.Artifact{},
		logs:      map[string]string{},
		jobs:      map[int64]interfaces.Job{},
	}
}

func (f *fakePipes) ListPipelines(_ context.Context, projectID int64) ([]interfaces.Pipeline, error) {
	var out []interfaces.Pipeline
	for _, p := range f.pipelines {
		if p.ProjectID == projectID {
			out = append(out, p)
		}
	}
	return out, nil
}

func (f *fakePipes) GetPipeline(_ context.Context, projectID, id int64) (interfaces.Pipeline, error) {
	p, ok := f.pipelines[id]
	if !ok || p.ProjectID != projectID {
		return interfaces.Pipeline{}, domain.ErrNotFound
	}
	return p, nil
}

func (f *fakePipes) CreatePipeline(_ context.Context, projectID, repoID int64, name, yamlPath, defaultBranch string) (interfaces.Pipeline, error) {
	f.nextP++
	p := interfaces.Pipeline{ID: f.nextP, ProjectID: projectID, RepoID: repoID, Name: name, YAMLPath: yamlPath, DefaultBranch: defaultBranch, YAMLPreview: "name: x"}
	f.pipelines[p.ID] = p
	return p, nil
}

func (f *fakePipes) CreateManualRun(_ context.Context, projectID, pipelineID int64, branch string) (interfaces.Run, error) {
	p, ok := f.pipelines[pipelineID]
	if !ok || p.ProjectID != projectID {
		return interfaces.Run{}, domain.ErrNotFound
	}
	if branch == "" {
		branch = p.DefaultBranch
	}
	f.nextR++
	run := interfaces.Run{ID: f.nextR, PipelineID: pipelineID, PipelineName: p.Name, Status: "queued", Trigger: "manual", CommitSHA: "abc1234deadbeef", Branch: branch, CreatedAt: time.Now(),
		Steps: []interfaces.Step{{ID: 1, RunID: f.nextR, StepIndex: 0, Name: "hello", Status: "pending"}},
	}
	f.runs[run.ID] = run
	f.jobs[run.ID] = interfaces.Job{JobID: run.ID, CommitSHA: run.CommitSHA, Branch: branch, ProjectKey: "demo", RepoName: "repo", Env: map[string]string{"DEMO": "1"}, Labels: []string{"linux"},
		Steps: []interfaces.FlatStep{{Index: 0, Name: "hello", Kind: "run", Script: "echo hi"}},
	}
	return run, nil
}

func (f *fakePipes) ListRuns(_ context.Context, projectID int64, _ bool) ([]interfaces.Run, error) {
	var out []interfaces.Run
	for _, r := range f.runs {
		if p, ok := f.pipelines[r.PipelineID]; ok && p.ProjectID == projectID {
			out = append(out, r)
		}
	}
	return out, nil
}

func (f *fakePipes) GetRun(_ context.Context, projectID, runID int64) (interfaces.Run, error) {
	r, ok := f.runs[runID]
	if !ok {
		return interfaces.Run{}, domain.ErrNotFound
	}
	if p, ok := f.pipelines[r.PipelineID]; !ok || p.ProjectID != projectID {
		return interfaces.Run{}, domain.ErrNotFound
	}
	return r, nil
}

func (f *fakePipes) ListArtifacts(_ context.Context, runID int64) ([]interfaces.Artifact, error) {
	return f.arts[runID], nil
}

func (f *fakePipes) GetArtifact(_ context.Context, projectID, artifactID int64) (interfaces.Artifact, string, error) {
	return interfaces.Artifact{}, "", domain.ErrNotFound
}

func (f *fakePipes) ReadStepLog(_ context.Context, runID int64, stepIndex int) (string, error) {
	return f.logs[key(runID, stepIndex)], nil
}

func (f *fakePipes) ClaimQueuedRun(_ context.Context, agentID int64, agentLabels []string) (int64, bool, error) {
	for id, r := range f.runs {
		if r.Status != "queued" {
			continue
		}
		job := f.jobs[id]
		ok := true
		for _, need := range job.Labels {
			found := false
			for _, have := range agentLabels {
				if have == need {
					found = true
					break
				}
			}
			if !found {
				ok = false
				break
			}
		}
		if !ok {
			continue
		}
		now := time.Now()
		r.Status = "running"
		r.AgentID = &agentID
		r.StartedAt = &now
		f.runs[id] = r
		return id, true, nil
	}
	return 0, false, nil
}

func (f *fakePipes) AppendStepLog(_ context.Context, runID int64, stepIndex int, chunk string) error {
	f.logs[key(runID, stepIndex)] += chunk
	return nil
}

func (f *fakePipes) CompleteStep(_ context.Context, runID int64, stepIndex int, exitCode int) error {
	r := f.runs[runID]
	for i := range r.Steps {
		if r.Steps[i].StepIndex == stepIndex {
			if exitCode == 0 {
				r.Steps[i].Status = "succeeded"
			} else {
				r.Steps[i].Status = "failed"
			}
			r.Steps[i].ExitCode = &exitCode
		}
	}
	f.runs[runID] = r
	return nil
}

func (f *fakePipes) CompleteRun(_ context.Context, runID int64, status string) error {
	r := f.runs[runID]
	r.Status = status
	now := time.Now()
	r.FinishedAt = &now
	f.runs[runID] = r
	return nil
}

func (f *fakePipes) SaveArtifact(_ context.Context, runID int64, name string, data []byte, contentType string) (interfaces.Artifact, error) {
	a := interfaces.Artifact{ID: int64(len(f.arts[runID]) + 1), RunID: runID, Name: name, SizeBytes: int64(len(data)), ContentType: contentType, CreatedAt: time.Now()}
	f.arts[runID] = append(f.arts[runID], a)
	return a, nil
}

func (f *fakePipes) LoadJob(_ context.Context, runID int64) (interfaces.Job, error) {
	j, ok := f.jobs[runID]
	if !ok {
		return interfaces.Job{}, domain.ErrNotFound
	}
	return j, nil
}

func key(runID int64, step int) string {
	return string(rune(runID)) + ":" + string(rune(step))
}

type fakeAgents struct {
	agents map[int64]interfaces.Agent
	tokens map[string]int64
	regs   map[string]bool
	next   int64
	pool   interfaces.Pool
}

func newFakeAgents() *fakeAgents {
	return &fakeAgents{
		agents: map[int64]interfaces.Agent{},
		tokens: map[string]int64{},
		regs:   map[string]bool{"reg_ok": false},
		pool:   interfaces.Pool{ID: 1, Name: "default"},
	}
}

func (f *fakeAgents) EnsureDefaultPool(_ context.Context) (interfaces.Pool, error) { return f.pool, nil }

func (f *fakeAgents) CreateRegistrationToken(_ context.Context, poolID int64, ttl time.Duration) (interfaces.CreatedRegistrationToken, error) {
	_ = ttl
	tok := "reg_newtoken"
	f.regs[tok] = false
	return interfaces.CreatedRegistrationToken{RegistrationToken: interfaces.RegistrationToken{ID: 1, PoolID: poolID, TokenPrefix: tok[:8]}, Token: tok}, nil
}

func (f *fakeAgents) ListAgents(_ context.Context) ([]interfaces.Agent, error) {
	var out []interfaces.Agent
	for _, a := range f.agents {
		out = append(out, a)
	}
	return out, nil
}

func (f *fakeAgents) Register(_ context.Context, regToken, name string, labels []string) (interfaces.Agent, string, error) {
	used, ok := f.regs[regToken]
	if !ok {
		return interfaces.Agent{}, "", domain.ErrUnauthorized
	}
	if used {
		return interfaces.Agent{}, "", domain.ErrConflict
	}
	f.regs[regToken] = true
	f.next++
	a := interfaces.Agent{ID: f.next, PoolID: 1, Name: name, Labels: labels, Status: "offline", CreatedAt: time.Now()}
	f.agents[a.ID] = a
	token := "agnt_tok"
	f.tokens["h:"+token] = a.ID
	return a, token, nil
}

func (f *fakeAgents) GetAgent(_ context.Context, id int64) (interfaces.Agent, error) {
	a, ok := f.agents[id]
	if !ok {
		return interfaces.Agent{}, domain.ErrNotFound
	}
	return a, nil
}

func (f *fakeAgents) FindByTokenHash(_ context.Context, hash string) (interfaces.Agent, error) {
	id, ok := f.tokens[hash]
	if !ok {
		return interfaces.Agent{}, domain.ErrUnauthorized
	}
	return f.agents[id], nil
}

func (f *fakeAgents) Heartbeat(_ context.Context, agentID int64, status string) error {
	a := f.agents[agentID]
	a.Status = status
	now := time.Now()
	a.LastHeartbeatAt = &now
	f.agents[agentID] = a
	return nil
}
