package repos

import (
	"fmt"
	"strings"

	projects "github.com/starleapstudio/ai-devops/internal/api/projects/domain"
	shareddomain "github.com/starleapstudio/ai-devops/internal/api/shared/domain"
)

// GitSSHOp is a Git SSH pack command.
type GitSSHOp string

const (
	GitSSHUpload  GitSSHOp = "git-upload-pack"
	GitSSHReceive GitSSHOp = "git-receive-pack"
)

// GitSSHCommand is a parsed Git-over-SSH exec request.
type GitSSHCommand struct {
	Op         GitSSHOp
	ProjectKey string
	RepoName   string
}

// NeedsWrite is true for receive-pack (push).
func (c GitSSHCommand) NeedsWrite() bool {
	return c.Op == GitSSHReceive
}

// ParseGitSSHCommand parses `git-upload-pack` / `git-receive-pack` exec payloads,
// including the spaced `git upload-pack` form used by some clients.
func ParseGitSSHCommand(raw string) (GitSSHCommand, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return GitSSHCommand{}, shareddomain.ErrInvalidInput
	}
	op, rest, ok := splitGitSSHOp(raw)
	if !ok {
		return GitSSHCommand{}, shareddomain.ErrInvalidInput
	}
	projectKey, repoName, err := ParseGitSSHPath(rest)
	if err != nil {
		return GitSSHCommand{}, err
	}
	return GitSSHCommand{Op: op, ProjectKey: projectKey, RepoName: repoName}, nil
}

func splitGitSSHOp(raw string) (GitSSHOp, string, bool) {
	switch {
	case strings.HasPrefix(raw, "git-upload-pack"):
		return GitSSHUpload, strings.TrimSpace(raw[len("git-upload-pack"):]), true
	case strings.HasPrefix(raw, "git-receive-pack"):
		return GitSSHReceive, strings.TrimSpace(raw[len("git-receive-pack"):]), true
	case strings.HasPrefix(raw, "git upload-pack"):
		return GitSSHUpload, strings.TrimSpace(raw[len("git upload-pack"):]), true
	case strings.HasPrefix(raw, "git receive-pack"):
		return GitSSHReceive, strings.TrimSpace(raw[len("git receive-pack"):]), true
	default:
		return "", "", false
	}
}

// ParseGitSSHPath extracts projectKey and repo name from a Git SSH path.
// Accepted forms: /{project}/{repo}.git, {project}/{repo}.git, /git/{project}/{repo}.git.
func ParseGitSSHPath(raw string) (projectKey, repoName string, err error) {
	p := unquoteGitPath(raw)
	p = strings.TrimSpace(p)
	p = strings.TrimPrefix(p, "/")
	p = strings.TrimPrefix(p, "git/")
	p = strings.Trim(p, "/")
	if p == "" || strings.Contains(p, "..") || strings.Contains(p, "\\") {
		return "", "", shareddomain.ErrInvalidInput
	}
	parts := strings.Split(p, "/")
	if len(parts) != 2 {
		return "", "", shareddomain.ErrInvalidInput
	}
	projectKey = parts[0]
	repo := parts[1]
	if !strings.HasSuffix(repo, ".git") {
		return "", "", shareddomain.ErrInvalidInput
	}
	repoName = strings.TrimSuffix(repo, ".git")
	if err := projects.ValidateProjectKey(projectKey); err != nil {
		return "", "", err
	}
	if !validSSHRepoName(repoName) {
		return "", "", shareddomain.ErrInvalidInput
	}
	return projectKey, repoName, nil
}

func unquoteGitPath(s string) string {
	s = strings.TrimSpace(s)
	if len(s) >= 2 {
		if (s[0] == '\'' && s[len(s)-1] == '\'') || (s[0] == '"' && s[len(s)-1] == '"') {
			return s[1 : len(s)-1]
		}
	}
	return s
}

func validSSHRepoName(name string) bool {
	if name == "" || strings.ContainsAny(name, "/\\") || strings.Contains(name, "..") {
		return false
	}
	if len(name) > 128 {
		return false
	}
	for i, r := range name {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z':
		case r >= '0' && r <= '9', r == '.', r == '_', r == '-':
			if i == 0 && (r < 'A' || (r > 'Z' && r < 'a') || r > 'z') {
				return false
			}
		default:
			return false
		}
	}
	return true
}

// SSHCloneURL builds the public SSH clone URL. Port 22 uses scp-style syntax.
func SSHCloneURL(host string, port int, projectKey, repoName string) string {
	host = strings.TrimSpace(host)
	if host == "" {
		host = "127.0.0.1"
	}
	if port <= 0 {
		port = 2222
	}
	hostPart := host
	if strings.Contains(host, ":") && !strings.HasPrefix(host, "[") {
		hostPart = "[" + host + "]"
	}
	if port == 22 {
		return "git@" + hostPart + ":" + projectKey + "/" + repoName + ".git"
	}
	return fmt.Sprintf("ssh://git@%s:%d/%s/%s.git", hostPart, port, projectKey, repoName)
}
