package gitrepo

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func setupBareBrowse(t *testing.T) (bare, sha1, sha2 string) {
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
	writeFile(t, filepath.Join(work, "README.md"), "hello\n")
	runGit(t, work, "add", ".")
	runGit(t, work, "commit", "-m", "init #12")
	sha1 = strings.TrimSpace(runGit(t, work, "rev-parse", "HEAD"))

	writeFile(t, filepath.Join(work, "src", "app.go"), "package main\n")
	runGit(t, work, "add", ".")
	runGit(t, work, "commit", "-m", "add app")
	sha2 = strings.TrimSpace(runGit(t, work, "rev-parse", "HEAD"))

	if err := InitBare(bare); err != nil {
		t.Fatal(err)
	}
	runGit(t, work, "remote", "add", "origin", bare)
	runGit(t, work, "push", "origin", "main")
	return bare, sha1, sha2
}

func TestGetCommitAndDiff(t *testing.T) {
	bare, sha1, sha2 := setupBareBrowse(t)

	c, err := GetCommit(bare, sha2)
	if err != nil || c.SHA != sha2 || !strings.Contains(c.Message, "add app") {
		t.Fatal(err, c)
	}
	if _, err := GetCommit(bare, "deadbeef"); err == nil {
		t.Fatal("expected missing commit")
	}
	if _, err := GetCommit(bare, ""); err == nil {
		t.Fatal("expected empty sha error")
	}

	diff, err := CommitDiff(bare, sha2)
	if err != nil || !strings.Contains(diff, "src/app.go") {
		t.Fatal(err, diff)
	}
	root, err := CommitDiff(bare, sha1)
	if err != nil || !strings.Contains(root, "README.md") {
		t.Fatal(err, root)
	}
}

func TestListTreeLastCommitAndBlob(t *testing.T) {
	bare, _, sha2 := setupBareBrowse(t)
	entries, err := ListTree(bare, "main", "")
	if err != nil || len(entries) < 2 {
		t.Fatal(err, entries)
	}
	found := false
	for _, e := range entries {
		if e.Name == "src" {
			found = true
			if e.LastCommitSHA == "" || e.LastCommitMessage == "" {
				t.Fatalf("missing last commit: %+v", e)
			}
		}
	}
	if !found {
		t.Fatal(entries)
	}
	blob, err := ReadBlob(bare, sha2, "README.md")
	if err != nil || blob.Content != "hello\n" {
		t.Fatal(err, blob)
	}
	commits, err := ListCommits(bare, "main", 10)
	if err != nil || len(commits) != 2 {
		t.Fatal(err, commits)
	}
}

func TestGCRepoAndAll(t *testing.T) {
	bare, _, _ := setupBareBrowse(t)
	if err := GCRepo(bare); err != nil {
		t.Fatal(err)
	}
	n, err := GCAll(filepath.Dir(bare))
	if err != nil || n < 1 {
		t.Fatal(err, n)
	}
	n, err = GCAll("")
	if err != nil || n != 0 {
		t.Fatal(err, n)
	}
}
