// Package fakes provides in-memory test doubles for the shared outbound
// ports. They exist purely for application-layer unit tests across modules.
package fakes

import (
	"context"
	"time"

	"github.com/starleapstudio/ai-devops/internal/api/shared/domain"
	domainprojects "github.com/starleapstudio/ai-devops/internal/api/projects/domain"
	interfaces "github.com/starleapstudio/ai-devops/internal/api/shared/ports"
)

// --- pipelines repository fake ---

type FakePipes struct {
	Pipelines map[int64]interfaces.Pipeline
	Runs      map[int64]interfaces.Run
	Arts      map[int64][]interfaces.Artifact
	Logs      map[string]string
	Jobs      map[int64]interfaces.Job
	NextP     int64
	NextR     int64
}

func NewFakePipes() *FakePipes {
	return &FakePipes{
		Pipelines: map[int64]interfaces.Pipeline{},
		Runs:      map[int64]interfaces.Run{},
		Arts:      map[int64][]interfaces.Artifact{},
		Logs:      map[string]string{},
		Jobs:      map[int64]interfaces.Job{},
	}
}

func (f *FakePipes) ListPipelines(_ context.Context, projectID int64) ([]interfaces.Pipeline, error) {
	var out []interfaces.Pipeline
	for _, p := range f.Pipelines {
		if p.ProjectID == projectID {
			out = append(out, p)
		}
	}
	return out, nil
}

func (f *FakePipes) GetPipeline(_ context.Context, projectID, id int64) (interfaces.Pipeline, error) {
	p, ok := f.Pipelines[id]
	if !ok || p.ProjectID != projectID {
		return interfaces.Pipeline{}, domain.ErrNotFound
	}
	return p, nil
}

func (f *FakePipes) CreatePipeline(_ context.Context, projectID, repoID int64, name, yamlPath, defaultBranch string) (interfaces.Pipeline, error) {
	f.NextP++
	p := interfaces.Pipeline{ID: f.NextP, ProjectID: projectID, RepoID: repoID, Name: name, YAMLPath: yamlPath, DefaultBranch: defaultBranch}
	f.Pipelines[p.ID] = p
	return p, nil
}

func (f *FakePipes) CreateManualRun(ctx context.Context, projectID, pipelineID int64, branch string) (interfaces.Run, error) {
	return f.CreateTriggeredRun(ctx, projectID, pipelineID, "manual", branch, "abc1234deadbeef")
}

func (f *FakePipes) CancelRun(_ context.Context, projectID, runID int64) (interfaces.Run, error) {
	r, err := f.GetRun(context.Background(), projectID, runID)
	if err != nil {
		return interfaces.Run{}, err
	}
	if r.Status != "queued" && r.Status != "running" {
		return interfaces.Run{}, domain.ErrConflict
	}
	r.Status = "canceled"
	now := time.Now()
	r.FinishedAt = &now
	f.Runs[runID] = r
	return r, nil
}

func (f *FakePipes) Rerun(ctx context.Context, projectID, runID int64) (interfaces.Run, error) {
	prev, err := f.GetRun(ctx, projectID, runID)
	if err != nil {
		return interfaces.Run{}, err
	}
	return f.CreateTriggeredRun(ctx, projectID, prev.PipelineID, "manual", prev.Branch, prev.CommitSHA)
}

func (f *FakePipes) ExpireArtifacts(_ context.Context, ttlDays int) (int, error) {
	if ttlDays <= 0 {
		return 0, nil
	}
	n := 0
	cutoff := time.Now().Add(-time.Duration(ttlDays) * 24 * time.Hour)
	for runID, arts := range f.Arts {
		kept := arts[:0]
		for _, a := range arts {
			if a.CreatedAt.Before(cutoff) {
				n++
				continue
			}
			kept = append(kept, a)
		}
		f.Arts[runID] = kept
	}
	return n, nil
}

func (f *FakePipes) RequeueRunsForStaleAgents(_ context.Context, _ int) (int, error) {
	n := 0
	for id, r := range f.Runs {
		if r.Status == "running" {
			r.Status = "queued"
			r.AgentID = nil
			r.StartedAt = nil
			f.Runs[id] = r
			n++
		}
	}
	return n, nil
}

func (f *FakePipes) CreateTriggeredRun(_ context.Context, projectID, pipelineID int64, trigger, branch, commitSHA string) (interfaces.Run, error) {
	p, ok := f.Pipelines[pipelineID]
	if !ok || p.ProjectID != projectID {
		return interfaces.Run{}, domain.ErrNotFound
	}
	if branch == "" {
		branch = p.DefaultBranch
	}
	if commitSHA == "" {
		commitSHA = "abc1234deadbeef"
	}
	if trigger == "" {
		trigger = "manual"
	}
	f.NextR++
	run := interfaces.Run{ID: f.NextR, ProjectID: projectID, PipelineID: pipelineID, PipelineName: p.Name, Status: "queued", Trigger: trigger, CommitSHA: commitSHA, Branch: branch, CreatedAt: time.Now(),
		Steps: []interfaces.Step{{ID: 1, RunID: f.NextR, StepIndex: 0, Name: "hello", Status: "pending"}},
	}
	f.Runs[run.ID] = run
	f.Jobs[run.ID] = interfaces.Job{JobID: run.ID, CommitSHA: run.CommitSHA, Branch: branch, ProjectKey: "demo", RepoName: "repo", Env: map[string]string{"DEMO": "1"}, Labels: []string{"linux"},
		Steps: []interfaces.FlatStep{{Index: 0, Name: "hello", Kind: "run", Script: "echo hi"}},
	}
	return run, nil
}

func (f *FakePipes) ReadPipelineYAML(_ context.Context, projectID, pipelineID int64, _ string) ([]byte, error) {
	p, ok := f.Pipelines[pipelineID]
	if !ok || p.ProjectID != projectID {
		return nil, domain.ErrNotFound
	}
	if p.YAMLPreview != "" {
		return []byte(p.YAMLPreview), nil
	}
	return []byte(`name: hello
on:
  manual: true
  push:
    branches: [main]
agent:
  labels: [linux]
stages:
  - name: build
    steps:
      - name: hello
        run: echo hi
`), nil
}

func (f *FakePipes) ListPipelinesByRepo(_ context.Context, projectID, repoID int64) ([]interfaces.Pipeline, error) {
	var out []interfaces.Pipeline
	for _, p := range f.Pipelines {
		if p.ProjectID == projectID && p.RepoID == repoID {
			out = append(out, p)
		}
	}
	return out, nil
}

func (f *FakePipes) ListRunsByCommit(_ context.Context, projectID, repoID int64, commitSHA string) ([]interfaces.Run, error) {
	var out []interfaces.Run
	for _, r := range f.Runs {
		p, ok := f.Pipelines[r.PipelineID]
		if !ok || p.ProjectID != projectID || p.RepoID != repoID {
			continue
		}
		if r.CommitSHA == commitSHA {
			out = append(out, r)
		}
	}
	return out, nil
}

func (f *FakePipes) ListRuns(_ context.Context, projectID int64, _ bool) ([]interfaces.Run, error) {
	var out []interfaces.Run
	for _, r := range f.Runs {
		if p, ok := f.Pipelines[r.PipelineID]; ok && p.ProjectID == projectID {
			out = append(out, r)
		}
	}
	return out, nil
}

func (f *FakePipes) GetRun(_ context.Context, projectID, runID int64) (interfaces.Run, error) {
	r, ok := f.Runs[runID]
	if !ok {
		return interfaces.Run{}, domain.ErrNotFound
	}
	if p, ok := f.Pipelines[r.PipelineID]; !ok || p.ProjectID != projectID {
		return interfaces.Run{}, domain.ErrNotFound
	}
	return r, nil
}

func (f *FakePipes) GetRunUnscoped(_ context.Context, runID int64) (interfaces.Run, error) {
	r, ok := f.Runs[runID]
	if !ok {
		return interfaces.Run{}, domain.ErrNotFound
	}
	return r, nil
}

func (f *FakePipes) ListArtifacts(_ context.Context, runID int64) ([]interfaces.Artifact, error) {
	return f.Arts[runID], nil
}

func (f *FakePipes) GetArtifact(_ context.Context, _, _ int64) (interfaces.Artifact, string, error) {
	return interfaces.Artifact{}, "", domain.ErrNotFound
}

func (f *FakePipes) ReadStepLog(_ context.Context, runID int64, stepIndex int) (string, error) {
	return f.Logs[LogKey(runID, stepIndex)], nil
}

func (f *FakePipes) ClaimQueuedRun(_ context.Context, agentID int64, agentLabels []string) (int64, bool, error) {
	for id, r := range f.Runs {
		if r.Status != "queued" {
			continue
		}
		job := f.Jobs[id]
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
		f.Runs[id] = r
		return id, true, nil
	}
	return 0, false, nil
}

func (f *FakePipes) AppendStepLog(_ context.Context, runID int64, stepIndex int, chunk string) error {
	f.Logs[LogKey(runID, stepIndex)] += chunk
	return nil
}

func (f *FakePipes) CompleteStep(_ context.Context, runID int64, stepIndex int, exitCode int) error {
	r := f.Runs[runID]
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
	f.Runs[runID] = r
	return nil
}

func (f *FakePipes) CompleteRun(_ context.Context, runID int64, status string) error {
	r := f.Runs[runID]
	r.Status = status
	now := time.Now()
	r.FinishedAt = &now
	f.Runs[runID] = r
	return nil
}

func (f *FakePipes) SaveArtifact(_ context.Context, runID int64, name string, data []byte, contentType string) (interfaces.Artifact, error) {
	a := interfaces.Artifact{ID: int64(len(f.Arts[runID]) + 1), RunID: runID, Name: name, SizeBytes: int64(len(data)), ContentType: contentType, CreatedAt: time.Now()}
	f.Arts[runID] = append(f.Arts[runID], a)
	return a, nil
}

func (f *FakePipes) LoadJob(_ context.Context, runID int64) (interfaces.Job, error) {
	j, ok := f.Jobs[runID]
	if !ok {
		return interfaces.Job{}, domain.ErrNotFound
	}
	return j, nil
}

func LogKey(runID int64, step int) string {
	return string(rune(runID)) + ":" + string(rune(step))
}

// --- agents repository fake ---

type FakeAgents struct {
	Agents map[int64]interfaces.Agent
	Tokens map[string]int64
	Regs   map[string]bool
	Next   int64
	Pool   interfaces.Pool
}

func NewFakeAgents() *FakeAgents {
	return &FakeAgents{
		Agents: map[int64]interfaces.Agent{},
		Tokens: map[string]int64{},
		Regs:   map[string]bool{"reg_ok": false},
		Pool:   interfaces.Pool{ID: 1, Name: "default"},
	}
}

func (f *FakeAgents) EnsureDefaultPool(_ context.Context) (interfaces.Pool, error) { return f.Pool, nil }

func (f *FakeAgents) CreateRegistrationToken(_ context.Context, poolID int64, _ time.Duration) (interfaces.CreatedRegistrationToken, error) {
	tok := "reg_newtoken"
	f.Regs[tok] = false
	return interfaces.CreatedRegistrationToken{RegistrationToken: interfaces.RegistrationToken{ID: 1, PoolID: poolID, TokenPrefix: tok[:8]}, Token: tok}, nil
}

func (f *FakeAgents) ListAgents(_ context.Context) ([]interfaces.Agent, error) {
	var out []interfaces.Agent
	for _, a := range f.Agents {
		out = append(out, a)
	}
	return out, nil
}

func (f *FakeAgents) Register(_ context.Context, regToken, name string, labels []string) (interfaces.Agent, string, error) {
	used, ok := f.Regs[regToken]
	if !ok {
		return interfaces.Agent{}, "", domain.ErrUnauthorized
	}
	if used {
		return interfaces.Agent{}, "", domain.ErrConflict
	}
	f.Regs[regToken] = true
	f.Next++
	a := interfaces.Agent{ID: f.Next, PoolID: 1, Name: name, Labels: labels, Status: "offline", CreatedAt: time.Now()}
	f.Agents[a.ID] = a
	token := "agnt_tok"
	f.Tokens["h:"+token] = a.ID
	return a, token, nil
}

func (f *FakeAgents) GetAgent(_ context.Context, id int64) (interfaces.Agent, error) {
	a, ok := f.Agents[id]
	if !ok {
		return interfaces.Agent{}, domain.ErrNotFound
	}
	return a, nil
}

func (f *FakeAgents) FindByTokenHash(_ context.Context, hash string) (interfaces.Agent, error) {
	id, ok := f.Tokens[hash]
	if !ok {
		return interfaces.Agent{}, domain.ErrUnauthorized
	}
	return f.Agents[id], nil
}

func (f *FakeAgents) Heartbeat(_ context.Context, agentID int64, status string) error {
	a := f.Agents[agentID]
	a.Status = status
	now := time.Now()
	a.LastHeartbeatAt = &now
	f.Agents[agentID] = a
	return nil
}

func (f *FakeAgents) MarkOfflineStale(_ context.Context, timeoutSec int) error {
	cutoff := time.Now().Add(-time.Duration(timeoutSec) * time.Second)
	for id, a := range f.Agents {
		if a.Status != "online" && a.Status != "busy" {
			continue
		}
		if a.LastHeartbeatAt == nil || a.LastHeartbeatAt.Before(cutoff) {
			a.Status = "offline"
			f.Agents[id] = a
		}
	}
	return nil
}

// --- projects repository fake ---

type FakeSecret struct {
	ID        int64
	ProjectID int64
	Name      string
	ValueEnc  []byte
	CreatedAt time.Time
}

type FakeProjects struct {
	Projects map[string]domainprojects.Project
	Members  map[int64]map[int64]domainprojects.Role
	Users    map[string]int64
	Secrets  map[string]FakeSecret
	Next     int64
	NextSec  int64
}

func NewFakeProjects() *FakeProjects {
	return &FakeProjects{
		Projects: map[string]domainprojects.Project{},
		Members:  map[int64]map[int64]domainprojects.Role{},
		Users:    map[string]int64{"alice": 1},
		Secrets:  map[string]FakeSecret{},
	}
}

func (f *FakeProjects) ListForUser(_ context.Context, userID int64) ([]domainprojects.Project, error) {
	var out []domainprojects.Project
	for _, p := range f.Projects {
		if role, ok := f.Members[p.ID][userID]; ok {
			p.MyRole = role
			out = append(out, p)
		}
	}
	return out, nil
}

func (f *FakeProjects) Create(_ context.Context, userID int64, key, name, description string) (domainprojects.Project, error) {
	if _, ok := f.Projects[key]; ok {
		return domainprojects.Project{}, domain.ErrConflict
	}
	f.Next++
	p := domainprojects.Project{ID: f.Next, Key: key, Name: name, Description: description, CreatedAt: time.Now(), MyRole: domainprojects.RoleAdmin}
	f.Projects[key] = p
	f.Members[p.ID] = map[int64]domainprojects.Role{userID: domainprojects.RoleAdmin}
	return p, nil
}

func (f *FakeProjects) GetByKeyForUser(_ context.Context, key string, userID int64) (domainprojects.Project, error) {
	p, ok := f.Projects[key]
	if !ok {
		return domainprojects.Project{}, domain.ErrNotFound
	}
	role, ok := f.Members[p.ID][userID]
	if !ok {
		return domainprojects.Project{}, domain.ErrNotFound
	}
	p.MyRole = role
	return p, nil
}

func (f *FakeProjects) GetByKey(_ context.Context, key string) (domainprojects.Project, error) {
	p, ok := f.Projects[key]
	if !ok {
		return domainprojects.Project{}, domain.ErrNotFound
	}
	return p, nil
}

func (f *FakeProjects) Update(ctx context.Context, key string, name, description *string) (domainprojects.Project, error) {
	p, err := f.GetByKey(ctx, key)
	if err != nil {
		return domainprojects.Project{}, err
	}
	if name != nil {
		p.Name = *name
	}
	if description != nil {
		p.Description = *description
	}
	f.Projects[key] = p
	return p, nil
}

func (f *FakeProjects) ListMembers(_ context.Context, projectID int64) ([]domainprojects.Member, error) {
	var out []domainprojects.Member
	for uid, role := range f.Members[projectID] {
		uname := "u"
		for name, id := range f.Users {
			if id == uid {
				uname = name
				break
			}
		}
		out = append(out, domainprojects.Member{UserID: uid, Username: uname, Role: role})
	}
	return out, nil
}

// --- secrets (FakeProjects also implements SecretRepository) ---

func (f *FakeProjects) ListSecrets(_ context.Context, projectID int64) ([]domainprojects.SecretMeta, error) {
	var out []domainprojects.SecretMeta
	for name, row := range f.Secrets {
		if row.ProjectID == projectID {
			out = append(out, domainprojects.SecretMeta{ID: row.ID, ProjectID: projectID, Name: name, CreatedAt: row.CreatedAt})
		}
	}
	return out, nil
}

func (f *FakeProjects) UpsertSecret(_ context.Context, projectID int64, name string, valueEnc []byte) (domainprojects.SecretMeta, error) {
	f.NextSec++
	m := FakeSecret{ID: f.NextSec, ProjectID: projectID, Name: name, ValueEnc: append([]byte(nil), valueEnc...), CreatedAt: time.Now()}
	f.Secrets[name] = m
	return domainprojects.SecretMeta{ID: m.ID, ProjectID: projectID, Name: name, CreatedAt: m.CreatedAt}, nil
}

func (f *FakeProjects) DeleteSecret(_ context.Context, projectID int64, name string) error {
	row, ok := f.Secrets[name]
	if !ok || row.ProjectID != projectID {
		return domain.ErrNotFound
	}
	delete(f.Secrets, name)
	return nil
}

func (f *FakeProjects) ListSecretCiphertexts(_ context.Context, projectID int64) (map[string][]byte, error) {
	out := map[string][]byte{}
	for name, row := range f.Secrets {
		if row.ProjectID == projectID {
			out[name] = append([]byte(nil), row.ValueEnc...)
		}
	}
	return out, nil
}

func (f *FakeProjects) AddMember(_ context.Context, projectID, userID int64, role domainprojects.Role) error {
	if f.Members[projectID] == nil {
		f.Members[projectID] = map[int64]domainprojects.Role{}
	}
	f.Members[projectID][userID] = role
	return nil
}

func (f *FakeProjects) UpdateMemberRole(_ context.Context, projectID, userID int64, role domainprojects.Role) error {
	return f.AddMember(context.Background(), projectID, userID, role)
}

func (f *FakeProjects) RemoveMember(_ context.Context, projectID, userID int64) error {
	delete(f.Members[projectID], userID)
	return nil
}

func (f *FakeProjects) RoleOf(_ context.Context, projectID, userID int64) (domainprojects.Role, error) {
	role, ok := f.Members[projectID][userID]
	if !ok {
		return "", domain.ErrForbidden
	}
	return role, nil
}

func (f *FakeProjects) FindUserIDByUsername(_ context.Context, username string) (int64, error) {
	id, ok := f.Users[username]
	if !ok {
		return 0, domain.ErrNotFound
	}
	return id, nil
}

func (f *FakeProjects) FindUserIDByUsernameOrEmail(ctx context.Context, login string) (int64, error) {
	return f.FindUserIDByUsername(ctx, login)
}

// --- token hasher fake ---

type FakeTokens struct{ N int }

func (t *FakeTokens) Hash(plaintext string) string { return "h:" + plaintext }
func (t *FakeTokens) NewPAT() (string, string, string, error) {
	t.N++
	p := "aidp_testtoken" + string(rune('0'+t.N))
	return p, "h:" + p, p[:12], nil
}
func (t *FakeTokens) NewAgentToken(prefix string) (string, string, string, error) {
	p := prefix + "agenttoken"
	return p, "h:" + p, p[:12], nil
}
