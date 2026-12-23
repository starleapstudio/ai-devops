package application

import (
	"context"
	"testing"

	"github.com/starleapstudio/ai-devops/internal/api/shared/domain"
	projapp "github.com/starleapstudio/ai-devops/internal/api/projects/application"
	"github.com/starleapstudio/ai-devops/internal/api/shared/fakes"
	interfaces "github.com/starleapstudio/ai-devops/internal/api/shared/ports"
)

func TestPipelinesService_ManualAndUI(t *testing.T) {
	prepo := fakes.NewFakeProjects()
	ps := projapp.NewProjectsService(prepo)
	p, _ := ps.Create(context.Background(), 1, "demo", "Demo", "")
	_ = p
	pipes := fakes.NewFakePipes()
	svc := NewPipelinesService(pipes, ps, "http://127.0.0.1:8080")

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
	if err != nil && len(runs) != 0 {
		t.Fatal(err)
	}

	run2, arts, err := svc.GetRun(context.Background(), "demo", 1, run.ID)
	if err != nil || run2.ID != run.ID || len(arts) != 0 {
		t.Fatal(err, run2, arts)
	}
	if _, _, err := svc.GetRun(context.Background(), "missing", 1, run.ID); err != domain.ErrNotFound {
		t.Fatal(err)
	}
	if _, err := svc.GetPipeline(context.Background(), "missing", 1, pipe.ID); err != domain.ErrNotFound {
		t.Fatal(err)
	}
	if _, err := svc.CreatePipeline(context.Background(), "missing", 1, 9, "x", "p.yml", "main"); err != domain.ErrNotFound {
		t.Fatal(err)
	}
	if _, err := svc.TriggerManual(context.Background(), "missing", 1, pipe.ID, "main"); err != domain.ErrNotFound {
		t.Fatal(err)
	}
	if _, err := svc.ReadRunLog(context.Background(), "demo", 1, run.ID, 0); err != nil {
		t.Fatal(err)
	}
	if _, _, err := svc.GetArtifact(context.Background(), "demo", 1, 999); err != domain.ErrNotFound {
		t.Fatal(err)
	}

	canceled, err := svc.CancelRun(context.Background(), "demo", 1, run.ID)
	if err != nil || canceled.Status != "canceled" {
		t.Fatal(err, canceled)
	}
	if _, err := svc.CancelRun(context.Background(), "demo", 1, run.ID); err != domain.ErrConflict {
		t.Fatal(err)
	}
	again, err := svc.Rerun(context.Background(), "demo", 1, run.ID)
	if err != nil || again.ID == run.ID || again.Status != "queued" {
		t.Fatal(err, again)
	}
	if _, err := svc.Rerun(context.Background(), "demo", 1, 999); err != domain.ErrNotFound {
		t.Fatal(err)
	}
	if _, err := svc.ExpireArtifacts(context.Background(), 14); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.CancelRun(context.Background(), "missing", 1, run.ID); err != domain.ErrNotFound {
		t.Fatal(err)
	}
}

func TestPipelinesService_HandlePushAndChecks(t *testing.T) {
	prepo := fakes.NewFakeProjects()
	ps := projapp.NewProjectsService(prepo)
	_, _ = ps.Create(context.Background(), 1, "demo", "Demo", "")
	pipes := fakes.NewFakePipes()
	svc := NewPipelinesService(pipes, ps, "http://x")

	pipe, err := svc.CreatePipeline(context.Background(), "demo", 1, 9, "hello", "pipeline.yml", "main")
	if err != nil {
		t.Fatal(err)
	}
	// default fake YAML includes push branches: [main]
	runs, err := svc.HandlePush(context.Background(), 1, 9, "main", "deadbeefdeadbeefdeadbeefdeadbeefdeadbeef")
	if err != nil || len(runs) != 1 || runs[0].Trigger != "push" {
		t.Fatal(err, runs)
	}
	// non-matching branch
	runs2, err := svc.HandlePush(context.Background(), 1, 9, "feature", "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa")
	if err != nil || len(runs2) != 0 {
		t.Fatal(err, runs2)
	}
	checks, err := svc.ChecksForCommit(context.Background(), "demo", 1, 9, runs[0].CommitSHA)
	if err != nil || len(checks) != 1 {
		t.Fatal(err, checks)
	}
	if _, err := svc.ChecksForCommit(context.Background(), "missing", 1, 9, "x"); err != domain.ErrNotFound {
		t.Fatal(err)
	}
	if _, err := svc.ListRuns(context.Background(), "missing", 1, true); err != domain.ErrNotFound {
		t.Fatal(err)
	}
	if _, err := svc.ReadRunLog(context.Background(), "missing", 1, runs[0].ID, 0); err != domain.ErrNotFound {
		t.Fatal(err)
	}

	// push: true → only default branch
	pipes.Pipelines[pipe.ID] = func() interfaces.Pipeline {
		p := pipes.Pipelines[pipe.ID]
		p.YAMLPreview = `name: x
on:
  push: true
agent: {labels: [linux]}
stages: [{name: s, steps: [{name: h, run: echo hi}]}]
`
		return p
	}()
	runs3, err := svc.HandlePush(context.Background(), 1, 9, "main", "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb")
	if err != nil || len(runs3) != 1 {
		t.Fatal(err, runs3)
	}
	runs4, err := svc.HandlePush(context.Background(), 1, 9, "other", "cccccccccccccccccccccccccccccccccccccccc")
	if err != nil || len(runs4) != 0 {
		t.Fatal(err, runs4)
	}
	// disabled push
	pipes.Pipelines[pipe.ID] = func() interfaces.Pipeline {
		p := pipes.Pipelines[pipe.ID]
		p.YAMLPreview = `name: x
on:
  push: false
agent: {labels: [linux]}
stages: [{name: s, steps: [{name: h, run: echo hi}]}]
`
		return p
	}()
	runs5, err := svc.HandlePush(context.Background(), 1, 9, "main", "dddddddddddddddddddddddddddddddddddddddd")
	if err != nil || len(runs5) != 0 {
		t.Fatal(err, runs5)
	}
	// bad yaml skipped
	pipes.Pipelines[pipe.ID] = func() interfaces.Pipeline {
		p := pipes.Pipelines[pipe.ID]
		p.YAMLPreview = "not: yaml: [["
		return p
	}()
	runs6, err := svc.HandlePush(context.Background(), 1, 9, "main", "eeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeee")
	if err != nil || len(runs6) != 0 {
		t.Fatal(err, runs6)
	}
}
