package gitstore

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
)

var repoNamePattern = regexp.MustCompile(`^[a-zA-Z][a-zA-Z0-9._-]{0,127}$`)

// ValidRepoName checks repository name (no path separators).
func ValidRepoName(name string) bool {
	if strings.Contains(name, "/") || strings.Contains(name, "\\") || strings.Contains(name, "..") {
		return false
	}
	return repoNamePattern.MatchString(name)
}

// RelDiskPath returns the relative path stored in DB: {projectKey}/{repo}.git
func RelDiskPath(projectKey, repoName string) string {
	return filepath.ToSlash(filepath.Join(projectKey, repoName+".git"))
}

// AbsPath joins git data root with relative disk path.
func AbsPath(gitDataDir, rel string) string {
	return filepath.Join(gitDataDir, filepath.FromSlash(rel))
}

// InitBare creates a bare repository with HEAD → refs/heads/main and HTTP push enabled.
func InitBare(absPath string) error {
	if err := os.MkdirAll(filepath.Dir(absPath), 0o755); err != nil {
		return err
	}
	if _, err := os.Stat(absPath); err == nil {
		return fmt.Errorf("path already exists: %s", absPath)
	}
	cmd := exec.Command("git", "init", "--bare", absPath)
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("git init --bare: %w (%s)", err, strings.TrimSpace(string(out)))
	}
	cmds := [][]string{
		{"git", "-C", absPath, "symbolic-ref", "HEAD", "refs/heads/main"},
		{"git", "-C", absPath, "config", "http.receivepack", "true"},
		{"git", "-C", absPath, "config", "http.uploadpack", "true"},
		{"git", "-C", absPath, "config", "receive.denyNonFastForwards", "false"},
	}
	for _, c := range cmds {
		out, err := exec.Command(c[0], c[1:]...).CombinedOutput()
		if err != nil {
			_ = os.RemoveAll(absPath)
			return fmt.Errorf("%v: %w (%s)", c, err, strings.TrimSpace(string(out)))
		}
	}
	return nil
}
