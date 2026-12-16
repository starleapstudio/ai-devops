package application

import (
	"context"
	"testing"

	"github.com/starleapstudio/ai-devops/internal/api/shared/domain"
	domainprojects "github.com/starleapstudio/ai-devops/internal/api/projects/domain"
	projapp "github.com/starleapstudio/ai-devops/internal/api/projects/application"
	interfaces "github.com/starleapstudio/ai-devops/internal/api/shared/ports"
)

func TestProjectsAndBoardsServices(t *testing.T) {
	prepo := newFakeProjects()
	ps := projapp.NewProjectsService(prepo)
	bs := NewBoardsService(newFakeBoards(), ps)

	_, err := ps.Create(context.Background(), 9, "1x", "n", "")
	if err != domain.ErrInvalidInput {
		t.Fatal(err)
	}
	p, err := ps.Create(context.Background(), 9, "demo", "Demo", "")
	if err != nil || p.MyRole != domainprojects.RoleAdmin {
		t.Fatal(err)
	}
	list, err := ps.List(context.Background(), 9)
	if err != nil || len(list) != 1 {
		t.Fatal(err)
	}

	prepo.members[p.ID][2] = domainprojects.RoleReader
	if _, err := ps.RequireRole(context.Background(), "demo", 2, true); err != domain.ErrForbidden {
		t.Fatal(err)
	}
	if _, err := ps.RequireAdmin(context.Background(), "demo", 2); err != domain.ErrForbidden {
		t.Fatal(err)
	}
	if _, err := ps.AddMember(context.Background(), "demo", 9, "alice", "developer"); err != nil {
		t.Fatal(err)
	}
	mems, err := ps.ListMembers(context.Background(), "demo", 9)
	if err != nil || len(mems) == 0 {
		t.Fatal(err)
	}

	wi, err := bs.CreateWorkItem(context.Background(), "demo", 9, "Bug", "broken #1", "see #1", "", nil, nil, nil, 1)
	if err != nil || wi.Title != "broken #1" {
		t.Fatal(err)
	}
	ids, err := bs.ParseRefs(context.Background(), "demo", 9, "fix #2")
	if err != nil || len(ids) != 1 || ids[0] != 2 {
		t.Fatal(ids, err)
	}
	st := "Active"
	wi2, err := bs.PatchWorkItem(context.Background(), "demo", 9, wi.ID, interfaces.BoardPatch{State: &st})
	if err != nil || wi2.State != "Active" {
		t.Fatal(err)
	}
	got, err := bs.GetWorkItem(context.Background(), "demo", 9, wi.ID)
	if err != nil || got.ID != wi.ID {
		t.Fatal(err)
	}
	items, err := bs.ListWorkItems(context.Background(), "demo", 9, interfaces.BoardListFilter{})
	if err != nil || len(items) != 1 {
		t.Fatal(err)
	}
	if _, err := bs.CreateIteration(context.Background(), "demo", 9, "Sprint 1"); err != nil {
		t.Fatal(err)
	}
}
