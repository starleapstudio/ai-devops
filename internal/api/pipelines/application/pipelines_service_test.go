package application

import (
	"context"
	"testing"

	"github.com/starleapstudio/ai-devops/internal/api/shared/domain"
	projapp "github.com/starleapstudio/ai-devops/internal/api/projects/application"
	"github.com/starleapstudio/ai-devops/internal/api/shared/fakes"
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
}
