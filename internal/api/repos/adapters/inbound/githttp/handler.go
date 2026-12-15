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

	"github.com/starleapstudio/ai-devops/internal/api/auth/adapters/inbound"
	"github.com/starleapstudio/ai-devops/internal/api/projects/adapters/inbound"
	"github.com/starleapstudio/ai-devops/internal/api/repos/adapters/inbound"
)

// AgentTokenChecker validates Agent tokens for read-only clone during jobs.
type AgentTokenChecker interface {
	ValidAgentToken(ctx context.Context, plaintext string) bool
}

// Handler serves Git Smart HTTP at /git/{projectKey}/{repo}.git/*
type Handler struct {
	Auth     *auth.Store
	Projects *projects.Store
	Repos     *repos.Store
	Agents   AgentTokenChecker
}

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	projectKey, repoName, pathInfo, ok := parseGitPath(r.URL.Path)
	if !ok {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}

	needWrite := isWriteService(r)
	_, _, role, err := h.authenticate(r, projectKey, needWrite)
	if err != nil {
		w.Header().Set("WWW-Authenticate", `Basic realm="AI DevOps Git"`)
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	repo, err := h.Repos.GetByProjectKeyAndName(r.Context(), projectKey, repoName)
	if err != nil {
		http.Error(w, "repository not found", http.StatusNotFound)
		return
	}
	if needWrite && !repos.CanWrite(role) {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}
	if !needWrite && !repos.CanRead(role) {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}

	abs := h.Repos.AbsPath(repo.DiskPath)
	projectRoot := filepath.Dir(abs)
	if err := runHTTPBackend(w, r, projectRoot, pathInfo); err != nil {
		log.Printf("githttp %s/%s: %v", projectKey, repoName, err)
	}
}

func (h *Handler) authenticate(r *http.Request, projectKey string, needWrite bool) (auth.User, auth.PAT, projects.Role, error) {
	_, pass, ok := parseBasic(r)
	if !ok || pass == "" {
		return auth.User{}, auth.PAT{}, "", auth.ErrUnauthorized
	}
	u, pat, err := h.Auth.FindUserByPAT(r.Context(), auth.HashPAT(pass))
	if err != nil {
		// Agent token: read-only clone for pipeline jobs.
		if !needWrite && h.Agents != nil && h.Agents.ValidAgentToken(r.Context(), pass) {
			return auth.User{Username: "agent"}, auth.PAT{}, projects.RoleReader, nil
		}
		return auth.User{}, auth.PAT{}, "", auth.ErrUnauthorized
	}
	if needWrite {
		if !repos.ScopeAllowsWrite(pat.Scopes) {
			return auth.User{}, auth.PAT{}, "", auth.ErrForbidden
		}
	} else if !repos.ScopeAllowsRead(pat.Scopes) {
		return auth.User{}, auth.PAT{}, "", auth.ErrForbidden
	}

	p, err := h.Projects.GetByKey(r.Context(), projectKey)
	if err != nil {
		return auth.User{}, auth.PAT{}, "", err
	}
	role, err := h.Projects.RoleOf(r.Context(), p.ID, u.ID)
	if err != nil {
		return auth.User{}, auth.PAT{}, "", auth.ErrForbidden
	}
	return u, pat, role, nil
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

// silence unused errors import when building older go - keep for clarity
var _ = errors.New
