package gitrepo

import (
	"bufio"
	"fmt"
	"os/exec"
	"strings"
)

// BranchTips returns map[branchName]sha for all refs/heads/* in a repo.
func BranchTips(absPath string) (map[string]string, error) {
	out, err := exec.Command("git", "-C", absPath, "for-each-ref", "--format=%(refname:short) %(objectname)", "refs/heads").CombinedOutput()
	if err != nil {
		// empty bare may have no refs yet
		if len(strings.TrimSpace(string(out))) == 0 {
			return map[string]string{}, nil
		}
		return nil, fmt.Errorf("for-each-ref: %w (%s)", err, strings.TrimSpace(string(out)))
	}
	tips := map[string]string{}
	sc := bufio.NewScanner(strings.NewReader(string(out)))
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" {
			continue
		}
		parts := strings.Fields(line)
		if len(parts) < 2 {
			continue
		}
		tips[parts[0]] = parts[1]
	}
	return tips, sc.Err()
}

// DiffBranchTips returns branches whose tip SHA changed (or were created) after a push.
// Deleted branches are ignored for pipeline triggers.
func DiffBranchTips(before, after map[string]string) map[string]string {
	changed := map[string]string{}
	for name, sha := range after {
		prev, ok := before[name]
		if !ok || prev != sha {
			changed[name] = sha
		}
	}
	return changed
}
