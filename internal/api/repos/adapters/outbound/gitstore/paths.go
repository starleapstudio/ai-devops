package gitstore

import gitrepo "github.com/starleapstudio/ai-devops/internal/api/shared/git"

var (
	ValidRepoName = gitrepo.ValidRepoName
	RelDiskPath   = gitrepo.RelDiskPath
	AbsPath       = gitrepo.AbsPath
	InitBare      = gitrepo.InitBare
)

const MaxBlobBytes = gitrepo.MaxBlobBytes
