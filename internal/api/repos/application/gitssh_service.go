package application

import (
	"context"
)

// AuthorizeGitSSH checks repository ACL (project role ∩ optional override) and
// returns the on-disk bare repository path for git-upload-pack / git-receive-pack.
func (s *ReposService) AuthorizeGitSSH(ctx context.Context, userID int64, projectKey, repoName string, write bool) (absPath string, err error) {
	repo, err := s.RequireRepoAccess(ctx, projectKey, repoName, userID, write)
	if err != nil {
		return "", err
	}
	return s.Repos.AbsPath(repo.DiskPath), nil
}
