package gitssh

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadOrCreateHostKey(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "ssh_host_ed25519_key")
	s1, err := LoadOrCreateHostKey(path)
	if err != nil || s1 == nil {
		t.Fatal(err)
	}
	s2, err := LoadOrCreateHostKey(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(s1.PublicKey().Marshal()) != string(s2.PublicKey().Marshal()) {
		t.Fatal("host key changed")
	}
	if _, err := LoadOrCreateHostKey(""); err == nil {
		t.Fatal("empty path")
	}
	bad := filepath.Join(dir, "bad")
	if err := os.WriteFile(bad, []byte("not-a-key"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadOrCreateHostKey(bad); err == nil {
		t.Fatal("bad key")
	}
}
