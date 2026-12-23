package gitrepo

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// GCRepo runs `git gc --auto` on a bare (or any) repository.
func GCRepo(absPath string) error {
	out, err := exec.Command("git", "-C", absPath, "gc", "--auto").CombinedOutput()
	if err != nil {
		return fmt.Errorf("git gc %s: %w (%s)", absPath, err, strings.TrimSpace(string(out)))
	}
	return nil
}

// GCAll walks gitDataDir and runs GC on every `*.git` directory.
func GCAll(gitDataDir string) (int, error) {
	if strings.TrimSpace(gitDataDir) == "" {
		return 0, nil
	}
	n := 0
	err := filepath.Walk(gitDataDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil
		}
		if !info.IsDir() {
			return nil
		}
		if !strings.HasSuffix(info.Name(), ".git") {
			return nil
		}
		if gerr := GCRepo(path); gerr != nil {
			return gerr
		}
		n++
		return filepath.SkipDir
	})
	return n, err
}
