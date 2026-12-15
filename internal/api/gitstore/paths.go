package gitstore

import gitrepo "github.com/starleapstudio/ai-devops/internal/api/adapters/outbound/git"

var (
	ValidRepoName = gitrepo.ValidRepoName
	RelDiskPath   = gitrepo.RelDiskPath
	AbsPath       = gitrepo.AbsPath
	InitBare      = gitrepo.InitBare
)

const MaxBlobBytes = gitrepo.MaxBlobBytes
