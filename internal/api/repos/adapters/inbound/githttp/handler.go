package githttp

import (
	"context"
	"encoding/base64"
	"errors"
	"io"
	"log"
	"net/http"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"strconv"
	"strings"

	domainauth "github.com/starleapstudio/ai-devops/internal/api/auth/domain"
	domainprojects "github.com/starleapstudio/ai-devops/internal/api/projects/domain"
	domainrepos "github.com/starleapstudio/ai-devops/internal/api/repos/domain"
	"github.com/starleapstudio/ai-devops/internal/api/shared/domain"
)

// GitAuth authenticates Basic credentials for git smart HTTP: PAT users (with
// scopes) plus a fallback hook for agent read-only tokens. Interfaces are
// defined here (the consumer side) per dependency-inversion rules.
type GitAuth interface {
	// AuthenticateGitToken returns the user + PAT scopes for a plaintext token.
	AuthenticateGitToken(ctx context.Context, plaintext string) (domainauth.User, domainauth.PAT, error)
}

// ProjectAccess resolves the caller's role in a project for git authorization.
type ProjectAccess interface {
	// RoleInProject returns ErrNotFound when the project is missing and
	// ErrForbidden when the user is not a member.
	RoleInProject(ctx context.Context, projectKey string, userID int64) (domainprojects.Role, error)
}

// RepoLookup resolves repository on-disk location for git operations.
type RepoLookup interface {
	RepoAbsPath(ctx context.Context, projectKey, repoName string) (absPath string, err error)
	// RepoID returns the repository id for ACL lookups (optional; 0 if unknown).
	RepoID(ctx context.Context, projectKey, repoName string) (int64, error)
}

// RepoACL looks up per-user permission overrides.
type RepoACL interface {
	GetRepoPermission(ctx context.Context, repoID, userID int64) (level string, ok bool, err error)
}

// AgentTokenChecker validates Agent tokens for read-only clone during jobs.
type AgentTokenChecker interface {
	ValidAgentToken(ctx context.Context, plaintext string) bool
}

// PushNotifier is invoked after a successful git-receive-pack with changed branch tips.
type PushNotifier interface {
	OnGitPush(ctx context.Context, projectKey, repoName string, branchTips map[string]string)
}

// TipReader snapshots branch tips for push detection (implemented by shared/git).
type TipReader interface {
	BranchTips(absPath string) (map[string]string, error)
}

// Role permissions are pure domain rules.
var (
	canRead  = domainprojects.CanRead
	canWrite = domainprojects.CanWrite
)

// scope helpers live in the auth domain.
func scopeAllowsRead(scopes []string) bool  { return domainauth.ScopeAllowsRead(scopes) }
func scopeAllowsWrite(scopes []string) bool { return domainauth.ScopeAllowsWrite(scopes) }

// Handler serves Git Smart HTTP at /git/{projectKey}/{repo}.git/*
type Handler struct {
	Auth     GitAuth
	Projects ProjectAccess
	Repos    RepoLookup
	ACL      RepoACL // optional; when set, applies repo_permissions overrides
	Agents   AgentTokenChecker
	Push     PushNotifier // optional; nil disables push triggers
	Tips     TipReader    // optional; required when Push is set
}

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	projectKey, repoName, pathInfo, ok := parseGitPath(r.URL.Path)
	if !ok {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}

	needWrite := isWriteService(r)
	role, err := h.authenticate(r, projectKey, repoName, needWrite)
	if err != nil {
		w.Header().Set("WWW-Authenticate", `Basic realm="AI DevOps Git"`)
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	abs, err := h.Repos.RepoAbsPath(r.Context(), projectKey, repoName)
	if err != nil {
		http.Error(w, "repository not found", http.StatusNotFound)
		return
	}
	if needWrite && !canWrite(role) {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}
	if !needWrite && !canRead(role) {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}

	projectRoot := filepath.Dir(abs)

	var before map[string]string
	if needWrite && h.Push != nil && h.Tips != nil {
		before, _ = h.Tips.BranchTips(abs)
	}

	if err := runHTTPBackend(w, r, projectRoot, pathInfo); err != nil {
		log.Printf("githttp %s/%s: %v", projectKey, repoName, err)
		return
	}

	if needWrite && h.Push != nil && h.Tips != nil {
		after, err := h.Tips.BranchTips(abs)
		if err != nil {
			log.Printf("githttp tips after push %s/%s: %v", projectKey, repoName, err)
			return
		}
		changed := diffTips(before, after)
		if len(changed) > 0 {
			h.Push.OnGitPush(r.Context(), projectKey, repoName, changed)
		}
	}
}

func diffTips(before, after map[string]string) map[string]string {
	if after == nil {
		return nil
	}
	if before == nil {
		before = map[string]string{}
	}
	changed := map[string]string{}
	for name, sha := range after {
		prev, ok := before[name]
		if !ok || prev != sha {
			changed[name] = sha
		}
	}
	return changed
}

func (h *Handler) authenticate(r *http.Request, projectKey, repoName string, needWrite bool) (domainprojects.Role, error) {
	_, pass, ok := parseBasic(r)
	if !ok || pass == "" {
		return "", domain.ErrUnauthorized
	}
	u, pat, err := h.Auth.AuthenticateGitToken(r.Context(), pass)
	if err != nil {
		// Agent token: read-only clone for pipeline jobs.
		if !needWrite && h.Agents != nil && h.Agents.ValidAgentToken(r.Context(), pass) {
			return domainprojects.RoleReader, nil
		}
		return "", domain.ErrUnauthorized
	}
	if needWrite {
		if !scopeAllowsWrite(pat.Scopes) {
			return "", domain.ErrForbidden
		}
	} else if !scopeAllowsRead(pat.Scopes) {
		return "", domain.ErrForbidden
	}

	role, err := h.Projects.RoleInProject(r.Context(), projectKey, u.ID)
	if err != nil {
		return "", domain.ErrForbidden
	}
	role = h.applyRepoOverride(r.Context(), projectKey, repoName, u.ID, role)
	return role, nil
}

func (h *Handler) applyRepoOverride(ctx context.Context, projectKey, repoName string, userID int64, role domainprojects.Role) domainprojects.Role {
	if h.ACL == nil || h.Repos == nil {
		return role
	}
	repoID, err := h.Repos.RepoID(ctx, projectKey, repoName)
	if err != nil || repoID == 0 {
		return role
	}
	lvl, ok, err := h.ACL.GetRepoPermission(ctx, repoID, userID)
	if err != nil || !ok {
		return role
	}
	level := domainrepos.Level(lvl)
	if !domainrepos.ValidLevel(string(level)) {
		return role
	}
	return domainrepos.RoleFromLevel(domainrepos.EffectiveLevel(role, &level))
}

func parseBasic(r *http.Request) (username, password string, ok bool) {
	h := r.Header.Get("Authorization")
	if !strings.HasPrefix(strings.ToLower(h), "basic ") {
		return "", "", false
	}
	raw, err := base64.StdEncoding.DecodeString(strings.TrimSpace(h[6:]))
	if err != nil {
		return "", "", false
	}
	parts := strings.SplitN(string(raw), ":", 2)
	if len(parts) != 2 {
		return "", "", false
	}
	return parts[0], parts[1], true
}

// /git/{projectKey}/{repo}.git[/...]
func parseGitPath(urlPath string) (projectKey, repoName, pathInfo string, ok bool) {
	urlPath = path.Clean("/" + urlPath)
	const prefix = "/git/"
	if !strings.HasPrefix(urlPath, prefix) {
		return "", "", "", false
	}
	rest := strings.TrimPrefix(urlPath, prefix)
	slash := strings.IndexByte(rest, '/')
	if slash <= 0 {
		return "", "", "", false
	}
	projectKey = rest[:slash]
	remainder := rest[slash+1:]
	idx := strings.Index(remainder, ".git")
	if idx <= 0 {
		return "", "", "", false
	}
	repoName = remainder[:idx]
	after := remainder[idx+len(".git"):]
	pathInfo = "/" + repoName + ".git" + after
	return projectKey, repoName, pathInfo, true
}

func isWriteService(r *http.Request) bool {
	if r.URL.Query().Get("service") == "git-receive-pack" {
		return true
	}
	return strings.Contains(r.URL.Path, "/git-receive-pack")
}

func runHTTPBackend(w http.ResponseWriter, r *http.Request, projectRoot, pathInfo string) error {
	cmd := exec.CommandContext(r.Context(), "git", "http-backend")
	env := append(os.Environ(),
		"GIT_PROJECT_ROOT="+projectRoot,
		"GIT_HTTP_EXPORT_ALL=1",
		"PATH_INFO="+pathInfo,
		"REQUEST_METHOD="+r.Method,
		"QUERY_STRING="+r.URL.RawQuery,
		"CONTENT_TYPE="+nullHeader(r.Header.Get("Content-Type")),
		"REMOTE_USER=git",
		"REMOTE_ADDR="+r.RemoteAddr,
	)
	if cl := r.Header.Get("Content-Length"); cl != "" {
		env = append(env, "CONTENT_LENGTH="+cl)
	}
	cmd.Env = env
	cmd.Stdin = r.Body

	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	stderr, err := cmd.StderrPipe()
	if err != nil {
		return err
	}
	if err := cmd.Start(); err != nil {
		return err
	}

	go func() {
		b, _ := io.ReadAll(stderr)
		if len(b) > 0 {
			log.Printf("git-http-backend stderr: %s", strings.TrimSpace(string(b)))
		}
	}()

	if err := writeCGIResponse(w, stdout); err != nil {
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
		return err
	}
	return cmd.Wait()
}

func nullHeader(v string) string {
	if v == "" {
		return "application/octet-stream"
	}
	return v
}

func writeCGIResponse(w http.ResponseWriter, r io.Reader) error {
	br := newLineReader(r)
	status := http.StatusOK
	for {
		line, err := br.ReadLine()
		if err != nil {
			return err
		}
		if line == "" {
			break
		}
		if strings.HasPrefix(strings.ToLower(line), "status:") {
			parts := strings.Fields(strings.TrimSpace(line[7:]))
			if len(parts) > 0 {
				if n, e := strconv.Atoi(parts[0]); e == nil {
					status = n
				}
			}
			continue
		}
		name, val, cutOK := strings.Cut(line, ":")
		if !cutOK {
			continue
		}
		w.Header().Add(strings.TrimSpace(name), strings.TrimSpace(val))
	}
	w.WriteHeader(status)
	_, err := io.Copy(w, br.Rest())
	return err
}

type lineReader struct {
	r   io.Reader
	buf []byte
}

func newLineReader(r io.Reader) *lineReader {
	return &lineReader{r: r}
}

func (l *lineReader) ReadLine() (string, error) {
	for {
		if i := indexByte(l.buf, '\n'); i >= 0 {
			line := string(l.buf[:i])
			l.buf = l.buf[i+1:]
			return strings.TrimRight(line, "\r"), nil
		}
		tmp := make([]byte, 4096)
		n, err := l.r.Read(tmp)
		if n > 0 {
			l.buf = append(l.buf, tmp[:n]...)
		}
		if err != nil {
			if len(l.buf) == 0 {
				return "", err
			}
			line := string(l.buf)
			l.buf = nil
			return strings.TrimRight(line, "\r"), nil
		}
	}
}

func (l *lineReader) Rest() io.Reader {
	if len(l.buf) == 0 {
		return l.r
	}
	rest := append([]byte(nil), l.buf...)
	l.buf = nil
	return io.MultiReader(strings.NewReader(string(rest)), l.r)
}

func indexByte(b []byte, c byte) int {
	for i, v := range b {
		if v == c {
			return i
		}
	}
	return -1
}

// silence unused import when legacy build tags are used
var _ = errors.New
