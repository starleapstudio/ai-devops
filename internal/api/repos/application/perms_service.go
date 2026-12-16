package application

import (
	"context"
	"strings"

	domainrepos "github.com/starleapstudio/ai-devops/internal/api/repos/domain"
	"github.com/starleapstudio/ai-devops/internal/api/shared/domain"
	interfaces "github.com/starleapstudio/ai-devops/internal/api/shared/ports"
)

// EffectiveRepoAccess resolves project role ∩ optional per-repo override.
func (s *ReposService) EffectiveRepoAccess(ctx context.Context, projectKey, repoName string, userID int64) (domainrepos.Level, interfaces.Repository, error) {
	p, err := s.Projects.GetForUser(ctx, projectKey, userID)
	if err != nil {
		return "", interfaces.Repository{}, err
	}
	repo, err := s.Repos.GetByName(ctx, p.ID, p.Key, repoName)
	if err != nil {
		return "", interfaces.Repository{}, err
	}
	lvl, ok, err := s.Repos.GetRepoPermission(ctx, repo.ID, userID)
	if err != nil {
		return "", interfaces.Repository{}, err
	}
	var override *domainrepos.Level
	if ok {
		l := domainrepos.Level(lvl)
		override = &l
	}
	return domainrepos.EffectiveLevel(p.MyRole, override), repo, nil
}

// RequireRepoAccess ensures the user has at least read (or write when minWrite).
func (s *ReposService) RequireRepoAccess(ctx context.Context, projectKey, repoName string, userID int64, minWrite bool) (interfaces.Repository, error) {
	level, repo, err := s.EffectiveRepoAccess(ctx, projectKey, repoName, userID)
	if err != nil {
		return interfaces.Repository{}, err
	}
	if minWrite && !domainrepos.LevelAllowsWrite(level) {
		return interfaces.Repository{}, domain.ErrForbidden
	}
	if !domainrepos.LevelAllowsRead(level) {
		return interfaces.Repository{}, domain.ErrForbidden
	}
	return repo, nil
}

// ListPermissions returns overrides for a repo (project members can view; admin manages).
func (s *ReposService) ListPermissions(ctx context.Context, projectKey, repoName string, userID int64) ([]interfaces.RepoPermission, error) {
	repo, err := s.GetByName(ctx, projectKey, userID, repoName)
	if err != nil {
		return nil, err
	}
	return s.Repos.ListRepoPermissions(ctx, repo.ID)
}

// ListAllPermissions lists overrides across all repos in the project (settings UI).
func (s *ReposService) ListAllPermissions(ctx context.Context, projectKey string, userID int64) ([]RepoPermRow, error) {
	repos, err := s.List(ctx, projectKey, userID)
	if err != nil {
		return nil, err
	}
	var out []RepoPermRow
	for _, repo := range repos {
		perms, err := s.Repos.ListRepoPermissions(ctx, repo.ID)
		if err != nil {
			return nil, err
		}
		for _, p := range perms {
			out = append(out, RepoPermRow{
				RepoID: repo.ID, RepoName: repo.Name,
				UserID: p.UserID, Username: p.Username, DisplayName: p.DisplayName, Level: p.Level,
			})
		}
	}
	if out == nil {
		out = []RepoPermRow{}
	}
	return out, nil
}

// RepoPermRow is a flattened permission row for the settings UI.
type RepoPermRow struct {
	RepoID      int64
	RepoName    string
	UserID      int64
	Username    string
	DisplayName string
	Level       string
}

// SetPermission upserts a per-user override (admin only).
func (s *ReposService) SetPermission(ctx context.Context, projectKey, repoName string, adminID, targetUserID int64, level string) error {
	if _, err := s.Projects.RequireAdmin(ctx, projectKey, adminID); err != nil {
		return err
	}
	lvl, err := domainrepos.ParseLevel(level)
	if err != nil {
		return err
	}
	repo, err := s.GetByName(ctx, projectKey, adminID, repoName)
	if err != nil {
		return err
	}
	// Target must be a project member.
	members, err := s.Projects.ListMembers(ctx, projectKey, adminID)
	if err != nil {
		return err
	}
	found := false
	for _, m := range members {
		if m.UserID == targetUserID {
			found = true
			break
		}
	}
	if !found {
		return domain.ErrNotFound
	}
	return s.Repos.SetRepoPermission(ctx, repo.ID, targetUserID, string(lvl))
}

// DeletePermission removes a per-user override (admin only).
func (s *ReposService) DeletePermission(ctx context.Context, projectKey, repoName string, adminID, targetUserID int64) error {
	if _, err := s.Projects.RequireAdmin(ctx, projectKey, adminID); err != nil {
		return err
	}
	repo, err := s.GetByName(ctx, projectKey, adminID, repoName)
	if err != nil {
		return err
	}
	return s.Repos.DeleteRepoPermission(ctx, repo.ID, targetUserID)
}

// SetPermissionByUsername resolves username then sets override.
func (s *ReposService) SetPermissionByUsername(ctx context.Context, projectKey, repoName string, adminID int64, username, level string) error {
	username = strings.TrimSpace(username)
	if username == "" {
		return domain.ErrInvalidInput
	}
	members, err := s.Projects.ListMembers(ctx, projectKey, adminID)
	if err != nil {
		return err
	}
	var uid int64
	for _, m := range members {
		if m.Username == username {
			uid = m.UserID
			break
		}
	}
	if uid == 0 {
		return domain.ErrNotFound
	}
	return s.SetPermission(ctx, projectKey, repoName, adminID, uid, level)
}
