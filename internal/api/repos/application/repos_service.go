package application

import (
	"context"
	"strings"

	"github.com/starleapstudio/ai-devops/internal/api/shared/domain"
	domainboards "github.com/starleapstudio/ai-devops/internal/api/boards/domain"
	projapp "github.com/starleapstudio/ai-devops/internal/api/projects/application"
	interfaces "github.com/starleapstudio/ai-devops/internal/api/shared/ports"
)

// ReposService is the inbound application port implementation for repos.
// Browsing (tree/blob/commits/branches) goes through the GitBrowser outbound
// port; repository CRUD goes through RepoRepository. All role checks are
// business rules that live here, not in the HTTP adapter.
// PR lifecycle uses PullRequestRepository + GitMerger (optional until wired).
type ReposService struct {
	Repos    interfaces.RepoRepository
	PRs      interfaces.PullRequestRepository
	Git      interfaces.GitBrowser
	Merge    interfaces.GitMerger
	Checks   interfaces.PipelineChecks // optional; PR checks tab
	Projects *projapp.ProjectsService
}

func NewReposService(repos interfaces.RepoRepository, git interfaces.GitBrowser, projects *projapp.ProjectsService) *ReposService {
	svc := &ReposService{Repos: repos, Git: git, Projects: projects}
	if pr, ok := repos.(interfaces.PullRequestRepository); ok {
		svc.PRs = pr
	}
	return svc
}

// WithPulls wires PR persistence and merge ports (used by cmd/api and tests).
func (s *ReposService) WithPulls(prs interfaces.PullRequestRepository, merge interfaces.GitMerger) *ReposService {
	s.PRs = prs
	s.Merge = merge
	return s
}

// WithChecks wires pipeline check lookup for PR detail.
func (s *ReposService) WithChecks(c interfaces.PipelineChecks) *ReposService {
	s.Checks = c
	return s
}

func (s *ReposService) List(ctx context.Context, projectKey string, userID int64) ([]interfaces.Repository, error) {
	p, err := s.Projects.GetForUser(ctx, projectKey, userID)
	if err != nil {
		return nil, err
	}
	return s.Repos.List(ctx, p.ID, p.Key)
}

func (s *ReposService) Create(ctx context.Context, projectKey string, userID int64, name, defaultBranch string) (interfaces.Repository, error) {
	p, err := s.Projects.RequireRole(ctx, projectKey, userID, true)
	if err != nil {
		return interfaces.Repository{}, err
	}
	name = strings.TrimSpace(name)
	if name == "" {
		return interfaces.Repository{}, domain.ErrInvalidInput
	}
	return s.Repos.Create(ctx, p.ID, p.Key, name, defaultBranch)
}

func (s *ReposService) GetByName(ctx context.Context, projectKey string, userID int64, name string) (interfaces.Repository, error) {
	return s.RequireRepoAccess(ctx, projectKey, name, userID, false)
}

func (s *ReposService) Tree(ctx context.Context, projectKey string, userID int64, name, ref, path string) ([]interfaces.TreeEntry, string, error) {
	repo, err := s.GetByName(ctx, projectKey, userID, name)
	if err != nil {
		return nil, "", err
	}
	ref = s.resolveRef(repo, ref)
	entries, err := s.Git.ListTree(s.Repos.AbsPath(repo.DiskPath), ref, path)
	if err != nil && s.Git.NotFound(err) {
		return nil, "", domain.ErrNotFound.Wrap(err)
	}
	return entries, ref, err
}

func (s *ReposService) Blob(ctx context.Context, projectKey string, userID int64, name, ref, path string) (interfaces.BlobResult, string, error) {
	repo, err := s.GetByName(ctx, projectKey, userID, name)
	if err != nil {
		return interfaces.BlobResult{}, "", err
	}
	ref = s.resolveRef(repo, ref)
	blob, err := s.Git.ReadBlob(s.Repos.AbsPath(repo.DiskPath), ref, path)
	if err != nil && s.Git.NotFound(err) {
		return interfaces.BlobResult{}, "", domain.ErrNotFound.Wrap(err)
	}
	return blob, ref, err
}

func (s *ReposService) Commits(ctx context.Context, projectKey string, userID int64, name, ref string, limit int) ([]interfaces.CommitInfo, string, error) {
	repo, err := s.GetByName(ctx, projectKey, userID, name)
	if err != nil {
		return nil, "", err
	}
	ref = s.resolveRef(repo, ref)
	items, err := s.Git.ListCommits(s.Repos.AbsPath(repo.DiskPath), ref, limit)
	return items, ref, err
}

func (s *ReposService) GetCommit(ctx context.Context, projectKey string, userID int64, name, sha string) (interfaces.CommitInfo, error) {
	repo, err := s.GetByName(ctx, projectKey, userID, name)
	if err != nil {
		return interfaces.CommitInfo{}, err
	}
	info, err := s.Git.GetCommit(s.Repos.AbsPath(repo.DiskPath), sha)
	if err != nil && s.Git.NotFound(err) {
		return interfaces.CommitInfo{}, domain.ErrNotFound.Wrap(err)
	}
	if err != nil {
		return interfaces.CommitInfo{}, domain.ErrNotFound.Wrap(err)
	}
	return info, nil
}

func (s *ReposService) CommitDiff(ctx context.Context, projectKey string, userID int64, name, sha string) (string, interfaces.CommitInfo, error) {
	info, err := s.GetCommit(ctx, projectKey, userID, name, sha)
	if err != nil {
		return "", interfaces.CommitInfo{}, err
	}
	repo, err := s.GetByName(ctx, projectKey, userID, name)
	if err != nil {
		return "", interfaces.CommitInfo{}, err
	}
	diff, err := s.Git.CommitDiff(s.Repos.AbsPath(repo.DiskPath), info.SHA)
	if err != nil && s.Git.NotFound(err) {
		return "", interfaces.CommitInfo{}, domain.ErrNotFound.Wrap(err)
	}
	return diff, info, err
}

// HandlePushedCommits parses #ids in recent commit messages after a push and writes commit links.
// Linking does not change work-item state.
func (s *ReposService) HandlePushedCommits(ctx context.Context, projectKey, repoName string, branchTips map[string]string) error {
	repo, err := s.Repos.GetByProjectKeyAndName(ctx, projectKey, repoName)
	if err != nil {
		return err
	}
	abs := s.Repos.AbsPath(repo.DiskPath)
	seen := map[string]struct{}{}
	for _, sha := range branchTips {
		commits, err := s.Git.ListCommits(abs, sha, 100)
		if err != nil {
			continue
		}
		for _, c := range commits {
			if _, ok := seen[c.SHA]; ok {
				continue
			}
			seen[c.SHA] = struct{}{}
			ids := domainboards.ParseHashIDs(c.Message)
			if len(ids) == 0 {
				continue
			}
			_ = s.Repos.SyncCommitWorkItemLinks(ctx, repo.ProjectID, repo.ID, c.SHA, ids)
		}
	}
	return nil
}

func (s *ReposService) Branches(ctx context.Context, projectKey string, userID int64, name string) ([]interfaces.BranchInfo, error) {
	repo, err := s.GetByName(ctx, projectKey, userID, name)
	if err != nil {
		return nil, err
	}
	return s.Git.ListBranches(s.Repos.AbsPath(repo.DiskPath))
}

func (s *ReposService) resolveRef(repo interfaces.Repository, ref string) string {
	if ref == "" {
		return repo.DefaultBranch
	}
	return ref
}

// CreateForProject is used by githttp pipeline flows needing an authless repo
// lookup — not exposed over HTTP.
func (s *ReposService) GetByProjectKeyAndName(ctx context.Context, projectKey, name string) (interfaces.Repository, error) {
	return s.Repos.GetByProjectKeyAndName(ctx, projectKey, name)
}
