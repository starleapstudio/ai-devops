package gitrepo

import (
	"path/filepath"
	"testing"
)

func TestValidRepoNameAndPaths(t *testing.T) {
	if !ValidRepoName("demo") || ValidRepoName("../x") || ValidRepoName("a/b") {
		t.Fatal("ValidRepoName")
	}
	rel := RelDiskPath("proj", "demo")
	if rel != "proj/demo.git" {
		t.Fatal(rel)
	}
	abs := AbsPath("/data/git", rel)
	if abs != filepath.Join("/data/git", "proj", "demo.git") {
		t.Fatal(abs)
	}
}
