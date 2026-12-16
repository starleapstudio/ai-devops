package application

import (
	"context"
	"strings"

	"github.com/starleapstudio/ai-devops/internal/api/shared/domain"
	domainprojects "github.com/starleapstudio/ai-devops/internal/api/projects/domain"
	interfaces "github.com/starleapstudio/ai-devops/internal/api/shared/ports"
)

// ProjectsService is the inbound application port implementation for projects.
// Handlers depend on it (never on the outbound store), it depends on the
// ProjectRepository outbound port (dependency inversion).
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

// Update patches project name/description after verifying the caller is admin.
func (s *ProjectsService) Update(ctx context.Context, key string, userID int64, name, description *string) (domainprojects.Project, error) {
	p, err := s.RequireAdmin(ctx, key, userID)
	if err != nil {
		return domainprojects.Project{}, err
	}
	if name == nil && description == nil {
		return p, nil
	}
	if name != nil && strings.TrimSpace(*name) == "" {
		return domainprojects.Project{}, domain.ErrInvalidInput
	}
	updated, err := s.Projects.Update(ctx, key, name, description)
	if err != nil {
		return domainprojects.Project{}, err
	}
	updated.MyRole = p.MyRole
	return updated, nil
}

// AddMember adds a member (admin only), accepting username-or-email login.
func (s *ProjectsService) AddMember(ctx context.Context, projectKey string, adminUserID int64, login string, role string) (domainprojects.Member, error) {
	p, err := s.RequireAdmin(ctx, projectKey, adminUserID)
	if err != nil {
		return domainprojects.Member{}, err
	}
	if !domainprojects.ValidRole(role) {
		return domainprojects.Member{}, domain.ErrInvalidInput
	}
	uid, err := s.Projects.FindUserIDByUsernameOrEmail(ctx, login)
	if err != nil {
		return domainprojects.Member{}, err
	}
	if err := s.Projects.AddMember(ctx, p.ID, uid, domainprojects.Role(role)); err != nil {
		return domainprojects.Member{}, err
	}
	return s.findMember(ctx, p.ID, uid, role)
}

// UpdateMemberRole changes a member's role (admin only).
func (s *ProjectsService) UpdateMemberRole(ctx context.Context, projectKey string, adminUserID, memberUserID int64, role string) error {
	p, err := s.RequireAdmin(ctx, projectKey, adminUserID)
	if err != nil {
		return err
	}
	if !domainprojects.ValidRole(role) {
		return domain.ErrInvalidInput
	}
	return s.Projects.UpdateMemberRole(ctx, p.ID, memberUserID, domainprojects.Role(role))
}

func (s *ProjectsService) ListMembers(ctx context.Context, projectKey string, userID int64) ([]domainprojects.Member, error) {
	p, err := s.GetForUser(ctx, projectKey, userID)
	if err != nil {
		return nil, err
	}
	return s.Projects.ListMembers(ctx, p.ID)
}

func (s *ProjectsService) RemoveMember(ctx context.Context, projectKey string, adminUserID, memberUserID int64) error {
	p, err := s.RequireAdmin(ctx, projectKey, adminUserID)
	if err != nil {
		return err
	}
	return s.Projects.RemoveMember(ctx, p.ID, memberUserID)
}

func (s *ProjectsService) findMember(ctx context.Context, projectID, userID int64, role string) (domainprojects.Member, error) {
	members, err := s.Projects.ListMembers(ctx, projectID)
	if err != nil {
		return domainprojects.Member{}, err
	}
	for _, m := range members {
		if m.UserID == userID {
			return m, nil
		}
	}
	return domainprojects.Member{UserID: userID, Role: domainprojects.Role(role)}, nil
}
