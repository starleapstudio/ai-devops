package application

import (
	"context"
	"strings"

	"github.com/starleapstudio/ai-devops/internal/api/shared/domain"
	domainprojects "github.com/starleapstudio/ai-devops/internal/api/projects/domain"
	interfaces "github.com/starleapstudio/ai-devops/internal/api/shared/ports"
)

type ProjectsService struct {
	Projects interfaces.ProjectRepository
}

func NewProjectsService(repo interfaces.ProjectRepository) *ProjectsService {
	return &ProjectsService{Projects: repo}
}

func (s *ProjectsService) List(ctx context.Context, userID int64) ([]domainprojects.Project, error) {
	return s.Projects.ListForUser(ctx, userID)
}

func (s *ProjectsService) Create(ctx context.Context, userID int64, key, name, description string) (domainprojects.Project, error) {
	if err := domainprojects.ValidateProjectCreate(key, name); err != nil {
		return domainprojects.Project{}, err
	}
	return s.Projects.Create(ctx, userID, strings.TrimSpace(key), strings.TrimSpace(name), strings.TrimSpace(description))
}

func (s *ProjectsService) GetForUser(ctx context.Context, key string, userID int64) (domainprojects.Project, error) {
	return s.Projects.GetByKeyForUser(ctx, key, userID)
}

func (s *ProjectsService) RequireRole(ctx context.Context, key string, userID int64, minWrite bool) (domainprojects.Project, error) {
	p, err := s.Projects.GetByKeyForUser(ctx, key, userID)
	if err != nil {
		return domainprojects.Project{}, err
	}
	if minWrite && !domainprojects.CanWrite(p.MyRole) {
		return domainprojects.Project{}, domain.ErrForbidden
	}
	if !domainprojects.CanRead(p.MyRole) {
		return domainprojects.Project{}, domain.ErrForbidden
	}
	return p, nil
}

func (s *ProjectsService) RequireAdmin(ctx context.Context, key string, userID int64) (domainprojects.Project, error) {
	p, err := s.Projects.GetByKeyForUser(ctx, key, userID)
	if err != nil {
		return domainprojects.Project{}, err
	}
	if p.MyRole != domainprojects.RoleAdmin {
		return domainprojects.Project{}, domain.ErrForbidden
	}
	return p, nil
}

func (s *ProjectsService) AddMember(ctx context.Context, projectKey string, adminUserID int64, username, role string) error {
	p, err := s.RequireAdmin(ctx, projectKey, adminUserID)
	if err != nil {
		return err
	}
	if !domainprojects.ValidRole(role) {
		return domain.ErrInvalidInput
	}
	uid, err := s.Projects.FindUserIDByUsername(ctx, username)
	if err != nil {
		return err
	}
	return s.Projects.AddMember(ctx, p.ID, uid, domainprojects.Role(role))
}

func (s *ProjectsService) ListMembers(ctx context.Context, projectKey string, userID int64) ([]domainprojects.Member, error) {
	p, err := s.GetForUser(ctx, projectKey, userID)
	if err != nil {
		return nil, err
	}
	return s.Projects.ListMembers(ctx, p.ID)
}
