package repos

import (
	"testing"

	shareddomain "github.com/starleapstudio/ai-devops/internal/api/shared/domain"
)

func TestParseGitSSHCommand(t *testing.T) {
	cmd, err := ParseGitSSHCommand("git-upload-pack '/demo/app.git'")
	if err != nil || cmd.Op != GitSSHUpload || cmd.ProjectKey != "demo" || cmd.RepoName != "app" || cmd.NeedsWrite() {
		t.Fatalf("%+v %v", cmd, err)
	}
	cmd, err = ParseGitSSHCommand(`git-receive-pack "/demo/app.git"`)
	if err != nil || cmd.Op != GitSSHReceive || !cmd.NeedsWrite() {
		t.Fatalf("%+v %v", cmd, err)
	}
	cmd, err = ParseGitSSHCommand("git upload-pack demo/app.git")
	if err != nil || cmd.RepoName != "app" {
		t.Fatal(err, cmd)
	}
	cmd, err = ParseGitSSHCommand("git receive-pack /git/demo/app.git")
	if err != nil || cmd.Op != GitSSHReceive || cmd.ProjectKey != "demo" {
		t.Fatal(err, cmd)
	}
	if _, err := ParseGitSSHCommand(""); err != shareddomain.ErrInvalidInput {
		t.Fatal(err)
	}
	if _, err := ParseGitSSHCommand("git-upload-archive '/demo/app.git'"); err != shareddomain.ErrInvalidInput {
		t.Fatal(err)
	}
	if _, err := ParseGitSSHCommand("git-upload-pack '/demo/../x.git'"); err == nil {
		t.Fatal("traversal")
	}
	if _, err := ParseGitSSHCommand("git-upload-pack '/demo/app'"); err == nil {
		t.Fatal("missing .git")
	}
	if _, err := ParseGitSSHCommand("git-upload-pack '/1bad/app.git'"); err == nil {
		t.Fatal("bad project")
	}
	if _, err := ParseGitSSHCommand("git-upload-pack '/demo/1app.git'"); err == nil {
		t.Fatal("bad repo")
	}
}

func TestParseGitSSHPath(t *testing.T) {
	pk, name, err := ParseGitSSHPath("/demo/app.git")
	if err != nil || pk != "demo" || name != "app" {
		t.Fatal(pk, name, err)
	}
	if _, _, err := ParseGitSSHPath("demo/nested/app.git"); err == nil {
		t.Fatal("nested")
	}
	if _, _, err := ParseGitSSHPath(`demo\app.git`); err == nil {
		t.Fatal("backslash")
	}
}

func TestSSHCloneURL(t *testing.T) {
	if got := SSHCloneURL("localhost", 2222, "demo", "app"); got != "ssh://git@localhost:2222/demo/app.git" {
		t.Fatal(got)
	}
	if got := SSHCloneURL("git.example", 22, "demo", "app"); got != "git@git.example:demo/app.git" {
		t.Fatal(got)
	}
	if got := SSHCloneURL("", 0, "demo", "app"); got != "ssh://git@127.0.0.1:2222/demo/app.git" {
		t.Fatal(got)
	}
	if got := SSHCloneURL("::1", 2222, "demo", "app"); got != "ssh://git@[::1]:2222/demo/app.git" {
		t.Fatal(got)
	}
}
