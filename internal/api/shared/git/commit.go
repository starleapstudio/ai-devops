package gitrepo

import (
	"fmt"
	"os/exec"
	"strings"
	"time"
)

// CommitDiff returns the unified diff introduced by sha versus its first parent.
// Root commits are shown against the empty tree.
func CommitDiff(absPath, sha string) (string, error) {
	info, err := GetCommit(absPath, sha)
	if err != nil {
		return "", err
	}
	out, err := exec.Command(
		"git", "-C", absPath, "show", "--pretty=format:", "--patch", "--find-renames", "--no-color", info.SHA,
	).CombinedOutput()
	if err != nil {
		if len(out) == 0 {
			return "", fmt.Errorf("git show: %w", err)
		}
	}
	return string(out), nil
}

func lastCommitForPath(absPath, ref, filePath string) (sha, message string, when time.Time, err error) {
	filePath = cleanPath(filePath)
	args := []string{"-C", absPath, "log", "-1", "--format=%H%x1f%s%x1f%cI", ref}
	if filePath != "" {
		args = append(args, "--", filePath)
	}
	out, err := exec.Command("git", args...).CombinedOutput()
	if err != nil {
		return "", "", time.Time{}, err
	}
	line := strings.TrimSpace(string(out))
	if line == "" {
		return "", "", time.Time{}, nil
	}
	parts := strings.SplitN(line, "\x1f", 3)
	if len(parts) < 2 {
		return "", "", time.Time{}, nil
	}
	sha = parts[0]
	message = parts[1]
	if len(parts) == 3 {
		if t, perr := time.Parse(time.RFC3339, parts[2]); perr == nil {
			when = t
		}
	}
	return sha, message, when, nil
}
