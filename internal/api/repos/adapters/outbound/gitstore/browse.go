package gitstore

import gitrepo "github.com/starleapstudio/ai-devops/internal/api/shared/git"

type TreeEntry = gitrepo.TreeEntry
type BlobResult = gitrepo.BlobResult
type CommitInfo = gitrepo.CommitInfo
type BranchInfo = gitrepo.BranchInfo

var (
	ErrEmptyRepo = gitrepo.ErrEmptyRepo
	ErrNotFound  = gitrepo.ErrNotFound
	ErrTooLarge  = gitrepo.ErrTooLarge
	ListBranches = gitrepo.ListBranches
	ListCommits  = gitrepo.ListCommits
	ListTree     = gitrepo.ListTree
	ReadBlob     = gitrepo.ReadBlob
	GetCommit    = gitrepo.GetCommit
	CommitDiff   = gitrepo.CommitDiff
	GCAll        = gitrepo.GCAll
)
