package application

import (
	"context"

	"github.com/starleapstudio/ai-devops/internal/api/shared/domain"
	domainboards "github.com/starleapstudio/ai-devops/internal/api/boards/domain"
	projapp "github.com/starleapstudio/ai-devops/internal/api/projects/application"
	interfaces "github.com/starleapstudio/ai-devops/internal/api/shared/ports"
)

// BoardsService is the inbound application port implementation for boards.
// It depends on the BoardRepository outbound port and the ProjectsService —
// never on stores or HTTP types.
type BoardsService struct {
	Boards   interfaces.BoardRepository
	Projects *projapp.ProjectsService
}

func NewBoardsService(boards interfaces.BoardRepository, projects *projapp.ProjectsService) *BoardsService {
	return &BoardsService{Boards: boards, Projects: projects}
}

func (s *BoardsService) CreateWorkItem(ctx context.Context, projectKey string, userID int64, typ, title, description, state string, assigneeID, iterationID, versionID *int64, priority int) (domainboards.WorkItem, error) {
	p, err := s.Projects.RequireRole(ctx, projectKey, userID, true)
	if err != nil {
		return domainboards.WorkItem{}, err
	}
	wt, title, st, pri, err := domainboards.NormalizeNewWorkItem(typ, title, state, priority)
	if err != nil {
		return domainboards.WorkItem{}, err
	}
	wi, err := s.Boards.CreateWorkItem(ctx, p.ID, userID, wt, title, description, st, assigneeID, iterationID, versionID, pri)
	if err != nil {
		return domainboards.WorkItem{}, err
	}
	_ = s.syncLinks(ctx, wi.ID, description)
	return wi, nil
}

func (s *BoardsService) PatchWorkItem(ctx context.Context, projectKey string, userID, id int64, patch interfaces.BoardPatch) (domainboards.WorkItem, error) {
	p, err := s.Projects.RequireRole(ctx, projectKey, userID, true)
	if err != nil {
		return domainboards.WorkItem{}, err
	}
	if patch.State != nil && !domainboards.ValidState(*patch.State) {
		return domainboards.WorkItem{}, domain.ErrInvalidInput
	}
	if patch.Type != nil && !domainboards.ValidType(*patch.Type) {
		return domainboards.WorkItem{}, domain.ErrInvalidInput
	}
	wi, err := s.Boards.PatchWorkItem(ctx, p.ID, id, patch)
	if err != nil {
		return domainboards.WorkItem{}, err
	}
	if patch.Description != nil {
		_ = s.syncLinks(ctx, wi.ID, *patch.Description)
	}
	return wi, nil
}

func (s *BoardsService) GetWorkItem(ctx context.Context, projectKey string, userID, id int64) (domainboards.WorkItem, error) {
	p, err := s.Projects.GetForUser(ctx, projectKey, userID)
	if err != nil {
		return domainboards.WorkItem{}, err
	}
	return s.Boards.GetWorkItem(ctx, p.ID, id)
}

func (s *BoardsService) ListWorkItems(ctx context.Context, projectKey string, userID int64, f interfaces.BoardListFilter) ([]domainboards.WorkItem, error) {
	p, err := s.Projects.GetForUser(ctx, projectKey, userID)
	if err != nil {
		return nil, err
	}
	return s.Boards.ListWorkItems(ctx, p.ID, f)
}

func (s *BoardsService) ParseRefs(ctx context.Context, projectKey string, userID int64, text string) ([]int64, error) {
	if _, err := s.Projects.GetForUser(ctx, projectKey, userID); err != nil {
		return nil, err
	}
	return domainboards.ParseHashIDs(text), nil
}

func (s *BoardsService) syncLinks(ctx context.Context, workItemID int64, text string) error {
	ids := domainboards.ParseHashIDs(text)
	return s.Boards.SyncHashLinks(ctx, workItemID, ids)
}

func (s *BoardsService) CreateIteration(ctx context.Context, projectKey string, userID int64, name string) (interfaces.Iteration, error) {
	p, err := s.Projects.RequireRole(ctx, projectKey, userID, true)
	if err != nil {
		return interfaces.Iteration{}, err
	}
	return s.Boards.CreateIteration(ctx, p.ID, name)
}

func (s *BoardsService) ListIterations(ctx context.Context, projectKey string, userID int64) ([]interfaces.Iteration, error) {
	p, err := s.Projects.GetForUser(ctx, projectKey, userID)
	if err != nil {
		return nil, err
	}
	return s.Boards.ListIterations(ctx, p.ID)
}

func (s *BoardsService) UpdateIteration(ctx context.Context, projectKey string, userID, id int64, name *string, start, end *string) (interfaces.Iteration, error) {
	p, err := s.Projects.RequireRole(ctx, projectKey, userID, true)
	if err != nil {
		return interfaces.Iteration{}, err
	}
	return s.Boards.UpdateIteration(ctx, p.ID, id, name, start, end)
}

func (s *BoardsService) ListVersions(ctx context.Context, projectKey string, userID int64) ([]interfaces.Version, error) {
	p, err := s.Projects.GetForUser(ctx, projectKey, userID)
	if err != nil {
		return nil, err
	}
	return s.Boards.ListVersions(ctx, p.ID)
}

func (s *BoardsService) CreateVersion(ctx context.Context, projectKey string, userID int64, name string) (interfaces.Version, error) {
	p, err := s.Projects.RequireRole(ctx, projectKey, userID, true)
	if err != nil {
		return interfaces.Version{}, err
	}
	return s.Boards.CreateVersion(ctx, p.ID, name)
}

func (s *BoardsService) UpdateVersion(ctx context.Context, projectKey string, userID, id int64, name string) (interfaces.Version, error) {
	p, err := s.Projects.RequireRole(ctx, projectKey, userID, true)
	if err != nil {
		return interfaces.Version{}, err
	}
	return s.Boards.UpdateVersion(ctx, p.ID, id, name)
}

func (s *BoardsService) ListLinks(ctx context.Context, projectKey string, userID, workItemID int64) ([]interfaces.WorkItemLink, error) {
	p, err := s.Projects.GetForUser(ctx, projectKey, userID)
	if err != nil {
		return nil, err
	}
	if _, err := s.Boards.GetWorkItem(ctx, p.ID, workItemID); err != nil {
		return nil, err
	}
	return s.Boards.ListLinks(ctx, workItemID)
}
