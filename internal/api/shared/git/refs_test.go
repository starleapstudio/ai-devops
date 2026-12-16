package gitrepo

import (
	"path/filepath"
	"testing"
)

func TestBranchTipsAndDiff(t *testing.T) {
	bare := setupBareWithBranches(t)
	tips, err := BranchTips(bare)
	if err != nil {
		t.Fatal(err)
	}
	if tips["main"] == "" || tips["feature"] == "" {
		t.Fatalf("%#v", tips)
	}
	before := map[string]string{"main": tips["main"]}
	after := map[string]string{"main": tips["feature"], "feature": tips["feature"]}
	changed := DiffBranchTips(before, after)
	if changed["main"] != tips["feature"] || changed["feature"] == "" {
		t.Fatalf("%#v", changed)
	}
	bare2 := filepath.Join(t.TempDir(), "empty.git")
	if err := InitBare(bare2); err != nil {
		t.Fatal(err)
	}
	empty, err := BranchTips(bare2)
	if err != nil {
		t.Fatal(err)
	}
	if len(empty) != 0 {
		t.Fatalf("empty bare tips: %#v", empty)
	}
}
