package application

import (
	"context"
	"testing"

	"github.com/starleapstudio/ai-devops/internal/api/shared/domain"
	projapp "github.com/starleapstudio/ai-devops/internal/api/projects/application"
	"github.com/starleapstudio/ai-devops/internal/api/shared/fakes"
)

func TestPipelineAuthErrors(t *testing.T) {
	prepo := fakes.NewFakeProjects()
	ps := projapp.NewProjectsService(prepo)
	_, _ = ps.Create(context.Background(), 1, "demo", "Demo", "")
	svc := NewPipelinesService(fakes.NewFakePipes(), ps, "http://x")
	if _, err := svc.ListPipelines(context.Background(), "demo", 99); err != domain.ErrNotFound {
		t.Fatal(err)
	}
	if _, _, err := svc.GetRun(context.Background(), "demo", 99, 1); err != domain.ErrNotFound {
		t.Fatal(err)
	}
}
