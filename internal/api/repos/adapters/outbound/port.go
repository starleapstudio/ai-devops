package store

import (
	"context"

	"github.com/starleapstudio/ai-devops/internal/api/shared/domain"
	interfaces "github.com/starleapstudio/ai-devops/internal/api/shared/ports"
)

// Compile-time proof: the outbound Store implements the RepoRepository port.
var _ interfaces.RepoRepository = (*Store)(nil)

// List implements the port, converting the row model to the port type.
func (s *Store) List(ctx context.Context, projectID int64, projectKey string) ([]interfaces.Repository, error) {
	items, err := s.list(ctx, projectID, projectKey)
	if err != nil {
		return nil, err
	}
	out := make([]interfaces.Repository, 0, len(items))
	for _, r := range items {
		out = append(out, toPortRepo(r))
	}
	return out, nil
}

// GetByName implements the port.
func (s *Store) GetByName(ctx context.Context, projectID int64, projectKey, name string) (interfaces.Repository, error) {
	r, err := s.getByName(ctx, projectID, projectKey, name)
	if err != nil {
		return interfaces.Repository{}, err
	}
	return toPortRepo(r), nil
}

// GetByProjectKeyAndName implements the port.
func (s *Store) GetByProjectKeyAndName(ctx context.Context, projectKey, name string) (interfaces.Repository, error) {
	r, err := s.getByProjectKeyAndName(ctx, projectKey, name)
	if err != nil {
		return interfaces.Repository{}, err
	}
	return toPortRepo(r), nil
}

// Create implements the port.
func (s *Store) Create(ctx context.Context, projectID int64, projectKey, name, defaultBranch string) (interfaces.Repository, error) {
	r, err := s.create(ctx, projectID, projectKey, name, defaultBranch)
	if err != nil {
		return interfaces.Repository{}, err
	}
	return toPortRepo(r), nil
}

// AbsPath implements the port.
func (s *Store) AbsPath(diskPath string) string {
	return s.absPath(diskPath)
}

func toPortRepo(r Repository) interfaces.Repository {
	return interfaces.Repository{
		ID: r.ID, ProjectID: r.ProjectID, ProjectKey: r.ProjectKey, Name: r.Name,
		DefaultBranch: r.DefaultBranch, DiskPath: r.DiskPath, CloneURL: r.CloneURL, SSHCloneURL: r.SSHCloneURL, CreatedAt: r.CreatedAt,
	}
}

// ensure the domain mapping stays in use for scan errors
var _ = domain.ErrNotFound
