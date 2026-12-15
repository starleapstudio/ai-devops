package application

import (
	"context"
	"testing"
	"time"

	"github.com/starleapstudio/ai-devops/internal/api/shared/domain"
	domainprojects "github.com/starleapstudio/ai-devops/internal/api/projects/domain"
	projapp "github.com/starleapstudio/ai-devops/internal/api/projects/application"
)

func TestPipelinesService_ManualAndAgent(t *testing.T) {
	prepo := newFakeProjects()
	ps := projapp.NewProjectsService(prepo)
	p, _ := ps.Create(context.Background(), 1, "demo", "Demo", "")
	_ = p
	pipes := newFakePipes()
	agents := newFakeAgents()
	tokens := &fakeTokens{}
	svc := NewPipelinesService(pipes, agents, ps, "http://127.0.0.1:8080", tokens)
	svc.PollWait = 50 * time.Millisecond

	pipe, err := svc.CreatePipeline(context.Background(), "demo", 1, 9, "hello", "pipeline.yml", "main")
	if err != nil {
		t.Fatal(err)
	}
	list, err := svc.ListPipelines(context.Background(), "demo", 1)
	if err != nil || len(list) != 1 {
		t.Fatal(err)
	}
	got, err := svc.GetPipeline(context.Background(), "demo", 1, pipe.ID)
	if err != nil || got.Name != "hello" {
		t.Fatal(err)
	}

	run, err := svc.TriggerManual(context.Background(), "demo", 1, pipe.ID, "main")
	if err != nil || run.Status != "queued" {
		t.Fatal(err)
	}
	runs, err := svc.ListRuns(context.Background(), "demo", 1, true)
	if err != nil || len(runs) != 1 {
		t.Fatal(err)
	}

	tok, err := svc.CreateRegToken(context.Background(), "demo", 1)
	if err != nil || tok.Token == "" {
		t.Fatal(err)
	}
	prepo.members[p.ID][2] = domainprojects.RoleDeveloper
	if _, err := svc.CreateRegToken(context.Background(), "demo", 2); err != domain.ErrForbidden {
		t.Fatal(err)
	}

	a, agentTok, err := svc.RegisterAgent(context.Background(), "reg_ok", "build-1", []string{"linux"})
	if err != nil || a.ID == 0 || agentTok == "" {
		t.Fatal(err)
	}
	hash := tokens.Hash(agentTok)
	agents.tokens[hash] = a.ID

	if err := svc.AgentHeartbeat(context.Background(), hash, "online"); err != nil {
		t.Fatal(err)
	}
	job, err := svc.PollJob(context.Background(), hash)
	if err != nil || job == nil || job.JobID != run.ID {
		t.Fatalf("%v %#v", err, job)
	}
	if err := svc.AppendLog(context.Background(), hash, run.ID, 0, "hello\n"); err != nil {
		t.Fatal(err)
	}
	if err := svc.CompleteStep(context.Background(), hash, run.ID, 0, 0); err != nil {
		t.Fatal(err)
	}
	art, err := svc.UploadArtifact(context.Background(), hash, run.ID, "out", []byte("ok"), "text/plain")
	if err != nil || art.Name != "out" {
		t.Fatal(err)
	}
	if err := svc.CompleteJob(context.Background(), hash, run.ID, "succeeded"); err != nil {
		t.Fatal(err)
	}
	run2, arts, err := svc.GetRun(context.Background(), "demo", 1, run.ID)
	if err != nil || run2.Status != "succeeded" || len(arts) != 1 {
		t.Fatal(err, run2, arts)
	}
	ags, err := svc.ListAgents(context.Background(), "demo", 1)
	if err != nil || len(ags) != 1 {
		t.Fatal(err)
	}

	// empty poll
	job2, err := svc.PollJob(context.Background(), hash)
	if err != nil || job2 != nil {
		t.Fatalf("expected empty poll, got %#v %v", job2, err)
	}
}
