package gitssh

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/pem"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"golang.org/x/crypto/ssh"

	domainauth "github.com/starleapstudio/ai-devops/internal/api/auth/domain"
	"github.com/starleapstudio/ai-devops/internal/api/shared/domain"
	gitrepo "github.com/starleapstudio/ai-devops/internal/api/shared/git"
)

type fakeAuth struct {
	fp   string
	user domainauth.User
}

func (f fakeAuth) AuthenticateSSHFingerprint(_ context.Context, fingerprint string) (domainauth.User, error) {
	if fingerprint != f.fp {
		return domainauth.User{}, domain.ErrUnauthorized
	}
	return f.user, nil
}

type fakeRepos struct {
	abs        string
	allowRead  map[int64]bool
	allowWrite map[int64]bool
}

func (f fakeRepos) AuthorizeGitSSH(_ context.Context, userID int64, projectKey, repoName string, write bool) (string, error) {
	if projectKey != "demo" || repoName != "app" {
		return "", domain.ErrNotFound
	}
	if write {
		if !f.allowWrite[userID] {
			return "", domain.ErrForbidden
		}
		return f.abs, nil
	}
	if !f.allowRead[userID] {
		return "", domain.ErrForbidden
	}
	return f.abs, nil
}

type nopPush struct{ n int }

func (n *nopPush) OnGitPush(context.Context, string, string, map[string]string) { n.n++ }

func TestGitSSHCloneAndPush(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}
	root := t.TempDir()
	bare := filepath.Join(root, "demo", "app.git")
	if err := gitrepo.InitBare(bare); err != nil {
		t.Fatal(err)
	}
	seedBare(t, bare)

	privPath, fp := writeClientKey(t, root)
	host, err := LoadOrCreateHostKey(filepath.Join(root, "host_key"))
	if err != nil {
		t.Fatal(err)
	}

	push := &nopPush{}
	srv := &Server{
		Addr:    "127.0.0.1:0",
		HostKey: host,
		Git: &Handler{
			Auth: fakeAuth{fp: fp, user: domainauth.User{ID: 7, Username: "alice"}},
			Repos: fakeRepos{
				abs:        bare,
				allowRead:  map[int64]bool{7: true},
				allowWrite: map[int64]bool{7: true},
			},
			Push: push,
			Tips: tipAdapter{},
		},
	}
	if err := srv.Listen(); err != nil {
		t.Fatal(err)
	}
	defer srv.Close()
	go func() { _ = srv.Serve() }()

	_, port, err := splitHostPort(srv.AddrString())
	if err != nil {
		t.Fatal(err)
	}
	cloneDir := filepath.Join(root, "clone")
	gitSSH := gitSSHCmd(privPath, port)
	runGit(t, "", gitSSH, "clone", fmt.Sprintf("ssh://git@127.0.0.1:%s/demo/app.git", port), cloneDir)
	if _, err := os.Stat(filepath.Join(cloneDir, "README")); err != nil {
		t.Fatal("clone missing README", err)
	}

	if err := os.WriteFile(filepath.Join(cloneDir, "README"), []byte("hello-ssh\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	runGit(t, cloneDir, gitSSH, "add", "README")
	runGit(t, cloneDir, gitSSH, "-c", "user.email=t@t", "-c", "user.name=t", "commit", "-m", "ssh push")
	runGit(t, cloneDir, gitSSH, "push", "origin", "HEAD:main")
	if push.n == 0 {
		t.Fatal("expected push notifier")
	}
}

func TestGitSSHRejectsUnknownKeyAndReaderPush(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}
	root := t.TempDir()
	bare := filepath.Join(root, "app.git")
	if err := gitrepo.InitBare(bare); err != nil {
		t.Fatal(err)
	}
	seedBare(t, bare)

	privPath, fp := writeClientKey(t, root)
	otherPath, _ := writeClientKey(t, filepath.Join(root, "other"))
	host, err := LoadOrCreateHostKey(filepath.Join(root, "host_key"))
	if err != nil {
		t.Fatal(err)
	}
	srv := &Server{
		Addr:    "127.0.0.1:0",
		HostKey: host,
		Git: &Handler{
			Auth: fakeAuth{fp: fp, user: domainauth.User{ID: 3, Username: "reader"}},
			Repos: fakeRepos{
				abs:        bare,
				allowRead:  map[int64]bool{3: true},
				allowWrite: map[int64]bool{},
			},
		},
	}
	if err := srv.Listen(); err != nil {
		t.Fatal(err)
	}
	defer srv.Close()
	go func() { _ = srv.Serve() }()
	_, port, _ := splitHostPort(srv.AddrString())

	cloneDir := filepath.Join(root, "clone")
	cmd := exec.Command("git", "clone", fmt.Sprintf("ssh://git@127.0.0.1:%s/demo/app.git", port), cloneDir)
	cmd.Env = append(os.Environ(), "GIT_SSH_COMMAND="+gitSSHCmd(otherPath, port), "GIT_TERMINAL_PROMPT=0")
	if out, err := cmd.CombinedOutput(); err == nil {
		t.Fatalf("unknown key should fail: %s", out)
	}

	runGit(t, "", gitSSHCmd(privPath, port), "clone", fmt.Sprintf("ssh://git@127.0.0.1:%s/demo/app.git", port), cloneDir)
	if err := os.WriteFile(filepath.Join(cloneDir, "README"), []byte("nope\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	runGit(t, cloneDir, gitSSHCmd(privPath, port), "add", "README")
	runGit(t, cloneDir, gitSSHCmd(privPath, port), "-c", "user.email=t@t", "-c", "user.name=t", "commit", "-m", "x")
	push := exec.Command("git", "push", "origin", "HEAD:main")
	push.Dir = cloneDir
	push.Env = append(os.Environ(), "GIT_SSH_COMMAND="+gitSSHCmd(privPath, port), "GIT_TERMINAL_PROMPT=0")
	if out, err := push.CombinedOutput(); err == nil {
		t.Fatalf("reader push should fail: %s", out)
	}
}

type tipAdapter struct{}

func (tipAdapter) BranchTips(absPath string) (map[string]string, error) {
	return gitrepo.BranchTips(absPath)
}

func seedBare(t *testing.T, bare string) {
	t.Helper()
	work := t.TempDir()
	runGit(t, "", "", "clone", bare, work)
	if err := os.WriteFile(filepath.Join(work, "README"), []byte("seed\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	runGit(t, work, "", "add", "README")
	runGit(t, work, "", "-c", "user.email=t@t", "-c", "user.name=t", "commit", "-m", "seed")
	runGit(t, work, "", "branch", "-M", "main")
	runGit(t, work, "", "push", "origin", "HEAD:main")
}

func writeClientKey(t *testing.T, dir string) (privPath, fingerprint string) {
	t.Helper()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	_, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	block, err := ssh.MarshalPrivateKey(priv, "")
	if err != nil {
		t.Fatal(err)
	}
	privPath = filepath.Join(dir, "id_ed25519")
	if err := os.WriteFile(privPath, pem.EncodeToMemory(block), 0o600); err != nil {
		t.Fatal(err)
	}
	signer, err := ssh.NewSignerFromKey(priv)
	if err != nil {
		t.Fatal(err)
	}
	return privPath, ssh.FingerprintSHA256(signer.PublicKey())
}

func gitSSHCmd(privPath, port string) string {
	return fmt.Sprintf("ssh -i %s -p %s -o IdentitiesOnly=yes -o StrictHostKeyChecking=no -o UserKnownHostsFile=/dev/null -o BatchMode=yes", privPath, port)
}

func runGit(t *testing.T, dir, gitSSH string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", args...)
	if dir != "" {
		cmd.Dir = dir
	}
	env := append(os.Environ(), "GIT_TERMINAL_PROMPT=0")
	if gitSSH != "" {
		env = append(env, "GIT_SSH_COMMAND="+gitSSH)
	}
	cmd.Env = env
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %s: %v\n%s", strings.Join(args, " "), err, out)
	}
}

func splitHostPort(addr string) (string, string, error) {
	host, port, err := splitAddr(addr)
	return host, port, err
}

func splitAddr(addr string) (string, string, error) {
	i := strings.LastIndex(addr, ":")
	if i < 0 {
		return "", "", fmt.Errorf("bad addr %s", addr)
	}
	return addr[:i], addr[i+1:], nil
}
