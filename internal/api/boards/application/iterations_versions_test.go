package application

import (
	"context"
	"testing"

	"github.com/starleapstudio/ai-devops/internal/api/shared/domain"
	projapp "github.com/starleapstudio/ai-devops/internal/api/projects/application"
	"github.com/starleapstudio/ai-devops/internal/api/shared/fakes"
	"github.com/starleapstudio/ai-devops/internal/api/shared/ports"
)

func TestBoardsService_IterationsVersionsLinks(t *testing.T) {
	prepo := fakes.NewFakeProjects()
	ps := projapp.NewProjectsService(prepo)
	_, _ = ps.Create(context.Background(), 1, "demo", "Demo", "")
	bs := NewBoardsService(newFakeBoards(), ps)

	if _, err := bs.CreateIteration(context.Background(), "demo", 1, "Sprint 1"); err != nil {
		t.Fatal(err)
	}
	iters, err := bs.ListIterations(context.Background(), "demo", 1)
	if err != nil {
		t.Fatal(err)
	}
	_ = iters

	if _, err := bs.CreateVersion(context.Background(), "demo", 1, "v1.0"); err != nil {
		t.Fatal(err)
	}
	vers, err := bs.ListVersions(context.Background(), "demo", 1)
	if err != nil {
		t.Fatal(err)
	}
	_ = vers

	wi, err := bs.CreateWorkItem(context.Background(), "demo", 1, "Bug", "t", "", "", nil, nil, nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	links, err := bs.ListLinks(context.Background(), "demo", 1, wi.ID)
	if err != nil {
		t.Fatal(err)
	}
	_ = links

	// reader cannot create versions/iterations
	prepo2 := fakes.NewFakeProjects()
	ps2 := projapp.NewProjectsService(prepo2)
	p2, _ := ps2.Create(context.Background(), 1, "demo", "Demo", "")
	prepo2.Members[p2.ID][2] = "reader"
	bs2 := NewBoardsService(newFakeBoards(), ps2)
	if _, err := bs2.CreateVersion(context.Background(), "demo", 2, "v2"); err != domain.ErrForbidden {
		t.Fatal(err)
	}
	if _, err := bs2.ListIterations(context.Background(), "missing", 1); err != domain.ErrNotFound {
		t.Fatal(err)
	}
	if _, err := bs2.ListVersions(context.Background(), "missing", 1); err != domain.ErrNotFound {
		t.Fatal(err)
	}
	if _, err := bs2.ListLinks(context.Background(), "missing", 1, 1); err != domain.ErrNotFound {
		t.Fatal(err)
	}
	if _, err := bs2.ListLinks(context.Background(), "demo", 1, 999); err != domain.ErrNotFound {
		t.Fatal(err)
	}

	name := "Sprint 1b"
	start, end := "2026-01-01", "2026-01-14"
	if _, err := bs.UpdateIteration(context.Background(), "demo", 1, 1, &name, &start, &end); err != nil {
		t.Fatal(err)
	}
	if _, err := bs.UpdateVersion(context.Background(), "demo", 1, 1, "v1.1"); err != nil {
		t.Fatal(err)
	}
	if _, err := bs2.UpdateIteration(context.Background(), "demo", 2, 1, &name, nil, nil); err != domain.ErrForbidden {
		t.Fatal(err)
	}
	if _, err := bs2.UpdateVersion(context.Background(), "demo", 2, 1, "x"); err != domain.ErrForbidden {
		t.Fatal(err)
	}
}

func TestBoardsService_PatchTypeValidation(t *testing.T) {
	prepo := fakes.NewFakeProjects()
	ps := projapp.NewProjectsService(prepo)
	_, _ = ps.Create(context.Background(), 1, "demo", "Demo", "")
	bs := NewBoardsService(newFakeBoards(), ps)
	wi, _ := bs.CreateWorkItem(context.Background(), "demo", 1, "Bug", "t", "", "", nil, nil, nil, 0)

	badType := "Nope"
	if _, err := bs.PatchWorkItem(context.Background(), "demo", 1, wi.ID, ports.BoardPatch{Type: &badType}); err != domain.ErrInvalidInput {
		t.Fatal(err)
	}
}
