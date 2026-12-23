package application

import (
	"context"
	"time"

	"github.com/starleapstudio/ai-devops/internal/api/shared/domain"
	domainboards "github.com/starleapstudio/ai-devops/internal/api/boards/domain"
	interfaces "github.com/starleapstudio/ai-devops/internal/api/shared/ports"
)

type fakeBoards struct {
	items map[int64]domainboards.WorkItem
	next  int64
	links map[int64][]int64
}

func newFakeBoards() *fakeBoards {
	return &fakeBoards{items: map[int64]domainboards.WorkItem{}, links: map[int64][]int64{}}
}

func (f *fakeBoards) ListWorkItems(_ context.Context, projectID int64, _ interfaces.BoardListFilter) ([]domainboards.WorkItem, error) {
	var out []domainboards.WorkItem
	for _, wi := range f.items {
		if wi.ProjectID == projectID {
			out = append(out, wi)
		}
	}
	return out, nil
}

func (f *fakeBoards) CreateWorkItem(_ context.Context, projectID, createdBy int64, typ domainboards.WorkItemType, title, description string, state domainboards.WorkItemState, assigneeID, iterationID, versionID *int64, priority int) (domainboards.WorkItem, error) {
	f.next++
	wi := domainboards.WorkItem{ID: f.next, ProjectID: projectID, Type: typ, Title: title, Description: description, State: state, AssigneeID: assigneeID, IterationID: iterationID, VersionID: versionID, Priority: priority, CreatedBy: createdBy, CreatedAt: time.Now(), UpdatedAt: time.Now()}
	f.items[wi.ID] = wi
	return wi, nil
}

func (f *fakeBoards) GetWorkItem(_ context.Context, projectID, id int64) (domainboards.WorkItem, error) {
	wi, ok := f.items[id]
	if !ok || wi.ProjectID != projectID {
		return domainboards.WorkItem{}, domain.ErrNotFound
	}
	return wi, nil
}

func (f *fakeBoards) PatchWorkItem(_ context.Context, projectID, id int64, patch interfaces.BoardPatch) (domainboards.WorkItem, error) {
	wi, err := f.GetWorkItem(context.Background(), projectID, id)
	if err != nil {
		return domainboards.WorkItem{}, err
	}
	if patch.Title != nil {
		wi.Title = *patch.Title
	}
	if patch.Description != nil {
		wi.Description = *patch.Description
	}
	if patch.State != nil {
		wi.State = domainboards.WorkItemState(*patch.State)
	}
	f.items[id] = wi
	return wi, nil
}

func (f *fakeBoards) ListLinks(_ context.Context, workItemID int64) ([]interfaces.WorkItemLink, error) {
	return nil, nil
}

func (f *fakeBoards) SyncHashLinks(_ context.Context, workItemID int64, ids []int64) error {
	f.links[workItemID] = ids
	return nil
}

func (f *fakeBoards) ListIterations(_ context.Context, projectID int64) ([]interfaces.Iteration, error) {
	return []interfaces.Iteration{}, nil
}
func (f *fakeBoards) CreateIteration(_ context.Context, projectID int64, name string) (interfaces.Iteration, error) {
	return interfaces.Iteration{ID: 1, Name: name}, nil
}
func (f *fakeBoards) UpdateIteration(_ context.Context, projectID, id int64, name *string, start, end *string) (interfaces.Iteration, error) {
	it := interfaces.Iteration{ID: id, Name: "Sprint", StartDate: start, EndDate: end}
	if name != nil {
		it.Name = *name
	}
	return it, nil
}
func (f *fakeBoards) ListVersions(_ context.Context, projectID int64) ([]interfaces.Version, error) {
	return []interfaces.Version{}, nil
}
func (f *fakeBoards) CreateVersion(_ context.Context, projectID int64, name string) (interfaces.Version, error) {
	return interfaces.Version{ID: 1, Name: name}, nil
}
func (f *fakeBoards) UpdateVersion(_ context.Context, projectID, id int64, name string) (interfaces.Version, error) {
	return interfaces.Version{ID: id, Name: name}, nil
}
