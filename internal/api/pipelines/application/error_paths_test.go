package application

import (
	"context"
	"testing"

	"github.com/starleapstudio/ai-devops/internal/api/shared/domain"
	projapp "github.com/starleapstudio/ai-devops/internal/api/projects/application"
)

func TestPipelineAuthErrors(t *testing.T) {
	prepo := newFakeProjects()
	ps := projapp.NewProjectsService(prepo)
	_, _ = ps.Create(context.Background(), 1, "demo", "Demo", "")
	agents := newFakeAgents()
	tokens := &fakeTokens{}
	svc := NewPipelinesService(newFakePipes(), agents, ps, "http://x", tokens)
	if _, err := svc.ListPipelines(context.Background(), "demo", 99); err != domain.ErrNotFound {
		t.Fatal(err)
	}
	if err := svc.AgentHeartbeat(context.Background(), "bad", ""); err != domain.ErrUnauthorized {
		t.Fatal(err)
	}
	if _, err := svc.PollJob(context.Background(), "bad"); err != domain.ErrUnauthorized {
		t.Fatal(err)
	}
	if err := svc.AppendLog(context.Background(), "bad", 1, 0, "x"); err != domain.ErrUnauthorized {
		t.Fatal(err)
	}
	if err := svc.CompleteStep(context.Background(), "bad", 1, 0, 1); err != domain.ErrUnauthorized {
		t.Fatal(err)
	}
	if err := svc.CompleteJob(context.Background(), "bad", 1, "succeeded"); err != domain.ErrUnauthorized {
		t.Fatal(err)
	}
	if _, err := svc.UploadArtifact(context.Background(), "bad", 1, "a", nil, ""); err != domain.ErrUnauthorized {
		t.Fatal(err)
	}
	a, tok, err := svc.RegisterAgent(context.Background(), "reg_ok", "b", []string{"linux"})
	if err != nil {
		t.Fatal(err)
	}
	hash := tokens.Hash(tok)
	agents.tokens[hash] = a.ID
	if _, err := svc.UploadArtifact(context.Background(), hash, 1, "  ", nil, ""); err != domain.ErrInvalidInput {
		t.Fatal(err)
	}
}
