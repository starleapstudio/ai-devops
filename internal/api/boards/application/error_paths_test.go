package application

import (
	"context"
	"testing"

	"github.com/starleapstudio/ai-devops/internal/api/shared/domain"
	domainprojects "github.com/starleapstudio/ai-devops/internal/api/projects/domain"
	projapp "github.com/starleapstudio/ai-devops/internal/api/projects/application"
	interfaces "github.com/starleapstudio/ai-devops/internal/api/shared/ports"
)

func TestProjectReaderForbidden(t *testing.T) {
	prepo := newFakeProjects()
	ps := projapp.NewProjectsService(prepo)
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
	if _, err := ps.AddMember(context.Background(), "demo", 1, "missing", "developer"); err != domain.ErrNotFound {
		t.Fatal(err)
	}
	if _, err := ps.AddMember(context.Background(), "demo", 1, "alice", "owner"); err != domain.ErrInvalidInput {
		t.Fatal(err)
	}
	if _, err := bs.GetWorkItem(context.Background(), "missing", 1, 1); err != domain.ErrNotFound {
		t.Fatal(err)
	}
	if _, err := bs.ListWorkItems(context.Background(), "missing", 1, interfaces.BoardListFilter{}); err != domain.ErrNotFound {
		t.Fatal(err)
	}
	if _, err := bs.CreateIteration(context.Background(), "demo", 3, "S"); err != domain.ErrForbidden {
		t.Fatal(err)
	}
	if _, err := bs.CreateWorkItem(context.Background(), "demo", 1, "Nope", "t", "", "", nil, nil, nil, 0); err != domain.ErrInvalidInput {
		t.Fatal(err)
	}
	desc := "see #1"
	if _, err := bs.PatchWorkItem(context.Background(), "demo", 1, wi.ID, interfaces.BoardPatch{Description: &desc}); err != nil {
		t.Fatal(err)
	}
	if _, err := bs.PatchWorkItem(context.Background(), "missing", 1, 1, interfaces.BoardPatch{}); err != domain.ErrNotFound {
		t.Fatal(err)
	}
}
