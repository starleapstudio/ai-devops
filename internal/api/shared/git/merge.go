package gitrepo

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// ErrRebaseConflict signals that git rebase stopped due to conflicts.
var ErrRebaseConflict = errors.New("rebase conflict")

// ErrNotFastForward signals that target cannot be fast-forwarded to source tip.
var ErrNotFastForward = errors.New("not a fast-forward")

// BranchExists reports whether refs/heads/<branch> exists in the bare (or any) repo.
func BranchExists(absPath, branch string) (bool, error) {
	branch = strings.TrimSpace(branch)
	if branch == "" {
		return false, nil
	}
	cmd := exec.Command("git", "-C", absPath, "rev-parse", "--verify", "refs/heads/"+branch)
	if err := cmd.Run(); err != nil {
		return false, nil
	}
	return true, nil
}

// TipSHA returns the commit SHA of refs/heads/<branch>.
func TipSHA(absPath, branch string) (string, error) {
	out, err := exec.Command("git", "-C", absPath, "rev-parse", "refs/heads/"+branch).CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("rev-parse %s: %w (%s)", branch, err, strings.TrimSpace(string(out)))
	}
	return strings.TrimSpace(string(out)), nil
}

// UnifiedDiff returns `git diff target...source` (three-dot) text for PR files view.
func UnifiedDiff(absPath, source, target string) (string, error) {
	out, err := exec.Command(
		"git", "-C", absPath, "diff", "--find-renames", target+"..."+source,
	).CombinedOutput()
	if err != nil {
		// empty repos / identical tips still return 0; treat other failures as error
		if len(out) == 0 {
			return "", fmt.Errorf("git diff: %w", err)
		}
	}
	return string(out), nil
}

// RebaseAndFastForward rebases source onto target inside a temporary clone of the
// bare repository, then updates both refs in the bare repo:
//   - source → rebased tip (force, since history rewrote)
//   - target → same tip via fast-forward only
//
// On rebase conflict it returns ErrRebaseConflict. On non-FF it returns ErrNotFastForward.
func RebaseAndFastForward(bareAbsPath, source, target string) (mergeTip string, err error) {
	source = strings.TrimSpace(source)
	target = strings.TrimSpace(target)
	if source == "" || target == "" || source == target {
		return "", fmt.Errorf("invalid branches")
	}

	ok, err := BranchExists(bareAbsPath, source)
	if err != nil || !ok {
		return "", fmt.Errorf("%w: source branch %s", ErrNotFound, source)
	}
	ok, err = BranchExists(bareAbsPath, target)
	if err != nil || !ok {
		return "", fmt.Errorf("%w: target branch %s", ErrNotFound, target)
	}

	tmp, err := os.MkdirTemp("", "ai-devops-merge-*")
	if err != nil {
		return "", err
	}
	defer func() { _ = os.RemoveAll(tmp) }()

	cloneDir := filepath.Join(tmp, "work")
	if out, err := exec.Command("git", "clone", "--quiet", bareAbsPath, cloneDir).CombinedOutput(); err != nil {
		return "", fmt.Errorf("git clone: %w (%s)", err, strings.TrimSpace(string(out)))
	}

	run := func(args ...string) (string, error) {
		cmd := exec.Command("git", append([]string{"-C", cloneDir}, args...)...)
		// CI / bare servers often have no global user.*; rebase may rewrite commits.
		cmd.Env = append(os.Environ(),
			"GIT_AUTHOR_NAME=AI DevOps",
			"GIT_AUTHOR_EMAIL=noreply@ai-devops.local",
			"GIT_COMMITTER_NAME=AI DevOps",
			"GIT_COMMITTER_EMAIL=noreply@ai-devops.local",
		)
		out, err := cmd.CombinedOutput()
		return string(out), err
	}
	if _, err := run("config", "user.name", "AI DevOps"); err != nil {
		return "", fmt.Errorf("git config user.name: %w", err)
	}
	if _, err := run("config", "user.email", "noreply@ai-devops.local"); err != nil {
		return "", fmt.Errorf("git config user.email: %w", err)
	}

	if out, err := run("checkout", "-B", source, "origin/"+source); err != nil {
		// bare clone may not set origin/<branch> tracking the same way; fall back
		if _, err2 := run("checkout", "-B", source, source); err2 != nil {
			return "", fmt.Errorf("checkout source: %w (%s)", err, strings.TrimSpace(out))
		}
	}

	if out, err := run("rebase", "origin/"+target); err != nil {
		// try local target ref name
		if out2, err2 := run("rebase", target); err2 != nil {
			_ = exec.Command("git", "-C", cloneDir, "rebase", "--abort").Run()
			combined := strings.TrimSpace(out + "\n" + out2)
			if looksLikeConflict(combined) {
				return "", ErrRebaseConflict
			}
			return "", fmt.Errorf("git rebase: %w (%s)", err2, combined)
		}
	} else if looksLikeConflict(out) {
		_ = exec.Command("git", "-C", cloneDir, "rebase", "--abort").Run()
		return "", ErrRebaseConflict
	}

	tip, err := run("rev-parse", "HEAD")
	if err != nil {
		return "", fmt.Errorf("rev-parse HEAD: %w (%s)", err, strings.TrimSpace(tip))
	}
	mergeTip = strings.TrimSpace(tip)

	// Push rebased source (force-with-lease style via --force for local bare)
	if out, err := run("push", "--force", "origin", "HEAD:refs/heads/"+source); err != nil {
		return "", fmt.Errorf("update source ref: %w (%s)", err, strings.TrimSpace(out))
	}

	// Fast-forward target only
	if out, err := run("push", "origin", "HEAD:refs/heads/"+target); err != nil {
		msg := strings.TrimSpace(out)
		if strings.Contains(msg, "non-fast-forward") || strings.Contains(msg, "rejected") {
			return "", ErrNotFastForward
		}
		return "", fmt.Errorf("fast-forward target: %w (%s)", err, msg)
	}

	return mergeTip, nil
}

func looksLikeConflict(out string) bool {
	lower := strings.ToLower(out)
	return strings.Contains(lower, "conflict") ||
		strings.Contains(lower, "could not apply") ||
		strings.Contains(lower, "fix conflicts") ||
		strings.Contains(lower, "needs merge")
}
