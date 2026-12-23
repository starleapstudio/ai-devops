package store

import (
	"context"

	"github.com/starleapstudio/ai-devops/internal/api/shared/domain"
	domainboards "github.com/starleapstudio/ai-devops/internal/api/boards/domain"
	interfaces "github.com/starleapstudio/ai-devops/internal/api/shared/ports"
)

// Compile-time proof: the outbound adapter implements the BoardRepository port.
var _ interfaces.BoardRepository = (*Store)(nil)

// ListWorkItems implements the port (delegates to the historical method).
func (s *Store) ListWorkItems(ctx context.Context, projectID int64, f interfaces.BoardListFilter) ([]domainboards.WorkItem, error) {
	return s.listWorkItems(ctx, projectID, ListFilter{
		Type: f.Type, State: f.State,
		IterationID: f.IterationID, NoIteration: f.NoIteration,
		VersionID: f.VersionID, NoVersion: f.NoVersion,
		AssigneeID: f.AssigneeID, Unassigned: f.Unassigned,
	})
}

// PatchWorkItem implements the port: converts BoardPatch semantics
// (nil=omit, ClearX=clear, val=set) into the historical **int64 form.
func (s *Store) PatchWorkItem(ctx context.Context, projectID, id int64, patch interfaces.BoardPatch) (domainboards.WorkItem, error) {
	return s.updateWorkItem(ctx, projectID, id, toStorePatch(patch))
}

func toStorePatch(p interfaces.BoardPatch) PatchWorkItem {
	out := PatchWorkItem{
		Type: p.Type, Title: p.Title, Description: p.Description, State: p.State, Priority: p.Priority,
	}
	if p.AssigneeID != nil || p.ClearAssignee {
		v := p.AssigneeID // nil when clearing
		out.AssigneeID = &v
	}
	if p.IterationID != nil || p.ClearIteration {
		v := p.IterationID
		out.IterationID = &v
	}
	if p.VersionID != nil || p.ClearVersion {
		v := p.VersionID
		out.VersionID = &v
	}
	return out
}

// ListLinks implements the port; ownership is checked via GetWorkItem.
func (s *Store) ListLinks(ctx context.Context, workItemID int64) ([]interfaces.WorkItemLink, error) {
	// 应用层已按项目校验工作项归属；此处只按 work_item_id 取关联，避免误用 projectID=0 导致 404。
	links, err := s.listLinks(ctx, workItemID)
	if err != nil {
		return nil, err
	}
	out := make([]interfaces.WorkItemLink, 0, len(links))
	for _, l := range links {
		out = append(out, interfaces.WorkItemLink{
			ID: l.ID, WorkItemID: l.WorkItemID, LinkType: l.LinkType, TargetID: l.TargetID,
			TargetWorkItemID: parseID(l.TargetID), Title: l.Title, RepoID: l.RepoID, RepoName: l.RepoName,
		})
	}
	return out, nil
}

func parseID(s string) *int64 {
	var n int64
	for _, c := range s {
		if c < '0' || c > '9' {
			return nil
		}
		n = n*10 + int64(c-'0')
	}
	if s == "" {
		return nil
	}
	return &n
}

// ListIterations implements the port.
func (s *Store) ListIterations(ctx context.Context, projectID int64) ([]interfaces.Iteration, error) {
	list, err := s.listIterations(ctx, projectID)
	if err != nil {
		return nil, err
	}
	out := make([]interfaces.Iteration, 0, len(list))
	for _, it := range list {
		out = append(out, interfaces.Iteration{ID: it.ID, Name: it.Name, StartDate: it.StartDate, EndDate: it.EndDate})
	}
	return out, nil
}

// CreateIteration implements the port (name-only variant).
func (s *Store) CreateIteration(ctx context.Context, projectID int64, name string) (interfaces.Iteration, error) {
	it, err := s.createIteration(ctx, projectID, name, nil, nil)
	if err != nil {
		return interfaces.Iteration{}, err
	}
	return interfaces.Iteration{ID: it.ID, Name: it.Name, StartDate: it.StartDate, EndDate: it.EndDate}, nil
}

// UpdateIteration implements the port.
func (s *Store) UpdateIteration(ctx context.Context, projectID, id int64, name *string, start, end *string) (interfaces.Iteration, error) {
	it, err := s.updateIteration(ctx, projectID, id, name, start, end)
	if err != nil {
		return interfaces.Iteration{}, err
	}
	return interfaces.Iteration{ID: it.ID, Name: it.Name, StartDate: it.StartDate, EndDate: it.EndDate}, nil
}

// UpdateVersion implements the port.
func (s *Store) UpdateVersion(ctx context.Context, projectID, id int64, name string) (interfaces.Version, error) {
	v, err := s.updateVersion(ctx, projectID, id, name)
	if err != nil {
		return interfaces.Version{}, err
	}
	return interfaces.Version{ID: v.ID, Name: v.Name}, nil
}

// ListVersions implements the port.
func (s *Store) ListVersions(ctx context.Context, projectID int64) ([]interfaces.Version, error) {
	list, err := s.listVersions(ctx, projectID)
	if err != nil {
		return nil, err
	}
	out := make([]interfaces.Version, 0, len(list))
	for _, v := range list {
		out = append(out, interfaces.Version{ID: v.ID, Name: v.Name})
	}
	return out, nil
}

// CreateVersion implements the port.
func (s *Store) CreateVersion(ctx context.Context, projectID int64, name string) (interfaces.Version, error) {
	v, err := s.createVersion(ctx, projectID, name)
	if err != nil {
		return interfaces.Version{}, err
	}
	return interfaces.Version{ID: v.ID, Name: v.Name}, nil
}

// CreateWorkItem implements the port with domain types.
func (s *Store) CreateWorkItem(ctx context.Context, projectID, createdBy int64, typ domainboards.WorkItemType, title, description string, state domainboards.WorkItemState, assigneeID, iterationID, versionID *int64, priority int) (domainboards.WorkItem, error) {
	return s.createWorkItem(ctx, projectID, createdBy, typ, title, description, state, assigneeID, iterationID, versionID, priority)
}

// GetWorkItem implements the port with domain types.
func (s *Store) GetWorkItem(ctx context.Context, projectID, id int64) (domainboards.WorkItem, error) {
	return s.getWorkItem(ctx, projectID, id)
}

// ensure domain error mapping stays consistent
var _ = domain.ErrNotFound
