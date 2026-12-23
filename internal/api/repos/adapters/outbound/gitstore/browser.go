package gitstore

import (
	"errors"

	gitrepo "github.com/starleapstudio/ai-devops/internal/api/shared/git"
	interfaces "github.com/starleapstudio/ai-devops/internal/api/shared/ports"
)

// Compile-time proof: gitstore implements the GitBrowser outbound port.
var _ interfaces.GitBrowser = (*Browser)(nil)

// Browser adapts shared/git functions to the GitBrowser port.
type Browser struct{}

func NewBrowser() *Browser { return &Browser{} }

func (Browser) ListTree(absPath, ref, dirPath string) ([]interfaces.TreeEntry, error) {
	return gitrepo.ListTree(absPath, ref, dirPath)
}

func (Browser) ReadBlob(absPath, ref, filePath string) (interfaces.BlobResult, error) {
	return gitrepo.ReadBlob(absPath, ref, filePath)
}

func (Browser) ListCommits(absPath, ref string, limit int) ([]interfaces.CommitInfo, error) {
	return gitrepo.ListCommits(absPath, ref, limit)
}

func (Browser) ListBranches(absPath string) ([]interfaces.BranchInfo, error) {
	return gitrepo.ListBranches(absPath)
}

func (Browser) GetCommit(absPath, sha string) (interfaces.CommitInfo, error) {
	return gitrepo.GetCommit(absPath, sha)
}

func (Browser) CommitDiff(absPath, sha string) (string, error) {
	return gitrepo.CommitDiff(absPath, sha)
}

// NotFound reports whether err maps to a 404 for browsing responses.
func (Browser) NotFound(err error) bool {
	return errors.Is(err, gitrepo.ErrNotFound)
}
