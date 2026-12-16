package gitstore

import (
	"errors"

	gitrepo "github.com/starleapstudio/ai-devops/internal/api/shared/git"
	interfaces "github.com/starleapstudio/ai-devops/internal/api/shared/ports"
)

// Compile-time proof: Merger implements GitMerger.
var _ interfaces.GitMerger = (*Merger)(nil)

// Merger adapts shared/git rebase+FF helpers to the GitMerger port.
type Merger struct{}

func NewMerger() *Merger { return &Merger{} }

func (Merger) BranchExists(absPath, branch string) (bool, error) {
	return gitrepo.BranchExists(absPath, branch)
}

func (Merger) TipSHA(absPath, branch string) (string, error) {
	return gitrepo.TipSHA(absPath, branch)
}

func (Merger) UnifiedDiff(absPath, source, target string) (string, error) {
	return gitrepo.UnifiedDiff(absPath, source, target)
}

func (Merger) RebaseAndFastForward(absPath, source, target string) (string, error) {
	return gitrepo.RebaseAndFastForward(absPath, source, target)
}

func (Merger) IsRebaseConflict(err error) bool {
	return errors.Is(err, gitrepo.ErrRebaseConflict) || errors.Is(err, gitrepo.ErrNotFastForward)
}

func (Merger) IsNotFound(err error) bool {
	return errors.Is(err, gitrepo.ErrNotFound)
}
