package application

import (
	"context"
	"testing"

	"github.com/starleapstudio/ai-devops/internal/api/domain"
	domainprojects "github.com/starleapstudio/ai-devops/internal/api/domain/projects"
	"github.com/starleapstudio/ai-devops/internal/api/interfaces"
)

func TestAuthErrorPaths(t *testing.T) {
	svc := NewAuthService(newFakeUsers(), fakeHasher{}, &fakeTokens{})
	if _, err := svc.Login(context.Background(), "", ""); err != domain.ErrInvalidCreds {
		t.Fatal(err)
	}
	if _, err := svc.Login(context.Background(), "missing", "x"); err != domain.ErrInvalidCreds {
		t.Fatal(err)
	}
	if _, err := svc.CreatePAT(context.Background(), 1, " ", nil, nil); err != domain.ErrInvalidInput {
		t.Fatal(err)
	}
	if _, _, err := svc.AuthenticatePAT(context.Background(), "nope"); err != domain.ErrUnauthorized {
		t.Fatal(err)
	}
}

func TestProjectReaderForbidden(t *testing.T) {
	prepo := newFakeProjects()
	ps := NewProjectsService(prepo)
	p, _ := ps.Create(context.Background(), 1, "demo", "Demo", "")
	prepo.members[p.ID][3] = domainprojects.RoleReader
	bs := NewBoardsService(newFakeBoards(), ps)
	if _, err := bs.CreateWorkItem(context.Background(), "demo", 3, "Bug", "t", "", "", nil, nil, nil, 0); err != domain.ErrForbidden {
		t.Fatal(err)
	}
	if _, err := bs.ParseRefs(context.Background(), "nope", 1, "#1"); err != domain.ErrNotFound {
		t.Fatal(err)
	}
	bad := "Nope"
	if _, err := bs.PatchWorkItem(context.Background(), "demo", 1, 99, interfaces.BoardPatch{State: &bad}); err == nil {
		// work item missing or invalid state
	}
	wi, _ := bs.CreateWorkItem(context.Background(), "demo", 1, "Bug", "t", "", "", nil, nil, nil, 0)
	if _, err := bs.PatchWorkItem(context.Background(), "demo", 1, wi.ID, interfaces.BoardPatch{State: &bad}); err != domain.ErrInvalidInput {
		t.Fatal(err)
	}
	if err := ps.AddMember(context.Background(), "demo", 1, "missing", "developer"); err != domain.ErrNotFound {
		t.Fatal(err)
	}
	if err := ps.AddMember(context.Background(), "demo", 1, "alice", "owner"); err != domain.ErrInvalidInput {
		t.Fatal(err)
	}
}

func TestPipelineAuthErrors(t *testing.T) {
	prepo := newFakeProjects()
	ps := NewProjectsService(prepo)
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
