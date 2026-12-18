package auth

import (
	"strings"
	"testing"

	"github.com/starleapstudio/ai-devops/internal/api/shared/domain"
)

const sampleEd25519 = "ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAIC4o1fiJ9x2ubtOmFE8vQBYjsEmraehMiYFtcQLk6QdY test@ai-devops"

func TestNormalizeSSHPublicKey(t *testing.T) {
	if _, err := NormalizeSSHPublicKey("ssh-ed25519 not-base64!!!"); err != domain.ErrInvalidInput {
		t.Fatal(err)
	}
	if _, err := NormalizeSSHPublicKey(""); err != domain.ErrInvalidInput {
		t.Fatal(err)
	}
	if _, err := NormalizeSSHPublicKey("pgp-sign-key AAAA"); err != domain.ErrInvalidInput {
		t.Fatal(err)
	}
	got, err := NormalizeSSHPublicKey("  " + sampleEd25519 + "\nextra\n")
	if err != nil || !strings.HasPrefix(got, "ssh-ed25519 ") {
		t.Fatal(err, got)
	}
	if NormalizeSSHTitle("") != "key" || NormalizeSSHTitle("  a  ") != "a" {
		t.Fatal("title")
	}
}

func TestAcceptGitSSHUsername(t *testing.T) {
	if !AcceptGitSSHUsername("git", "alice") {
		t.Fatal("git")
	}
	if !AcceptGitSSHUsername("alice", "alice") {
		t.Fatal("owner")
	}
	if AcceptGitSSHUsername("bob", "alice") || AcceptGitSSHUsername("", "alice") {
		t.Fatal("reject")
	}
}

func TestFingerprintSHA256(t *testing.T) {
	fp, err := FingerprintSHA256(sampleEd25519)
	if err != nil || !strings.HasPrefix(fp, "SHA256:") {
		t.Fatal(err, fp)
	}
	fp2, _ := FingerprintSHA256(sampleEd25519)
	if fp != fp2 {
		t.Fatal("unstable")
	}
}
