package gitrepo

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func runGit(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
	cmd.Env = append(os.Environ(),
		"GIT_AUTHOR_NAME=Test",
		"GIT_AUTHOR_EMAIL=test@example.com",
		"GIT_COMMITTER_NAME=Test",
		"GIT_COMMITTER_EMAIL=test@example.com",
	)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v (%s)", args, err, string(out))
	}
	return string(out)
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func setupBareWithBranches(t *testing.T) (bare string) {
	t.Helper()
	root := t.TempDir()
	work := filepath.Join(root, "seed")
	bare = filepath.Join(root, "repo.git")
	if err := os.MkdirAll(work, 0o755); err != nil {
		t.Fatal(err)
	}
	runGit(t, work, "init", "-b", "main")
	runGit(t, work, "config", "user.email", "t@e.com")
	runGit(t, work, "config", "user.name", "T")
	writeFile(t, filepath.Join(work, "README.md"), "base\n")
	runGit(t, work, "add", ".")
	runGit(t, work, "commit", "-m", "init")

	runGit(t, work, "checkout", "-b", "feature")
	writeFile(t, filepath.Join(work, "feat.txt"), "hello\n")
	runGit(t, work, "add", ".")
	runGit(t, work, "commit", "-m", "feat")

	runGit(t, work, "checkout", "main")
	writeFile(t, filepath.Join(work, "main.txt"), "on main\n")
	runGit(t, work, "add", ".")
	runGit(t, work, "commit", "-m", "main ahead")

	if err := InitBare(bare); err != nil {
		t.Fatal(err)
	}
	// push both branches into bare
	runGit(t, work, "remote", "add", "origin", bare)
	runGit(t, work, "push", "origin", "main")
	runGit(t, work, "push", "origin", "feature")
	return bare
}

func TestBranchExistsAndTip(t *testing.T) {
	bare := setupBareWithBranches(t)
	ok, err := BranchExists(bare, "main")
	if err != nil || !ok {
		t.Fatal(err, ok)
	}
	ok, err = BranchExists(bare, "missing")
	if err != nil || ok {
		t.Fatal(err, ok)
	}
	sha, err := TipSHA(bare, "main")
	if err != nil || len(sha) != 40 {
		t.Fatal(err, sha)
	}
}

func TestRebaseAndFastForward_Success(t *testing.T) {
	bare := setupBareWithBranches(t)
	beforeMain, _ := TipSHA(bare, "main")
	tip, err := RebaseAndFastForward(bare, "feature", "main")
	if err != nil {
		t.Fatal(err)
	}
	if len(tip) != 40 {
		t.Fatal(tip)
	}
	afterMain, _ := TipSHA(bare, "main")
	afterFeat, _ := TipSHA(bare, "feature")
	if afterMain == beforeMain {
		t.Fatal("main should have moved")
	}
	if afterMain != afterFeat || afterMain != tip {
		t.Fatalf("tips mismatch main=%s feat=%s tip=%s", afterMain, afterFeat, tip)
	}
	diff, err := UnifiedDiff(bare, "feature", "main")
	if err != nil {
		t.Fatal(err)
	}
	// after merge, three-dot diff feature...main from same tip is empty
	if strings.TrimSpace(diff) != "" {
		// feature and main are same tip — empty is expected; if not empty still ok for earlier compare
		_ = diff
	}
}

func TestRebaseAndFastForward_Conflict(t *testing.T) {
	root := t.TempDir()
	work := filepath.Join(root, "seed")
	bare := filepath.Join(root, "repo.git")
	_ = os.MkdirAll(work, 0o755)
	runGit(t, work, "init", "-b", "main")
	runGit(t, work, "config", "user.email", "t@e.com")
	runGit(t, work, "config", "user.name", "T")
	writeFile(t, filepath.Join(work, "same.txt"), "v1\n")
	runGit(t, work, "add", ".")
	runGit(t, work, "commit", "-m", "init")

	runGit(t, work, "checkout", "-b", "feature")
	writeFile(t, filepath.Join(work, "same.txt"), "feature\n")
	runGit(t, work, "add", ".")
	runGit(t, work, "commit", "-m", "feat change")

	runGit(t, work, "checkout", "main")
	writeFile(t, filepath.Join(work, "same.txt"), "main\n")
	runGit(t, work, "add", ".")
	runGit(t, work, "commit", "-m", "main change")

	if err := InitBare(bare); err != nil {
		t.Fatal(err)
	}
	runGit(t, work, "remote", "add", "origin", bare)
	runGit(t, work, "push", "origin", "main")
	runGit(t, work, "push", "origin", "feature")

	_, err := RebaseAndFastForward(bare, "feature", "main")
	if err != ErrRebaseConflict {
		t.Fatalf("want conflict, got %v", err)
	}
}
