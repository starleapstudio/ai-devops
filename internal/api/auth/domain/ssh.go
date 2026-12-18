package auth

import (
	"crypto/sha256"
	"encoding/base64"
	"strings"
	"time"

	"github.com/starleapstudio/ai-devops/internal/api/shared/domain"
)

// SSHKey is a stored public key (transport wiring is separate).
type SSHKey struct {
	ID          int64
	Title       string
	PublicKey   string
	Fingerprint string
	CreatedAt   time.Time
}

// NormalizeSSHPublicKey trims and validates a single-line OpenSSH public key.
func NormalizeSSHPublicKey(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", domain.ErrInvalidInput
	}
	// take first line only
	if i := strings.IndexByte(raw, '\n'); i >= 0 {
		raw = strings.TrimSpace(raw[:i])
	}
	parts := strings.Fields(raw)
	if len(parts) < 2 {
		return "", domain.ErrInvalidInput
	}
	typ := parts[0]
	switch typ {
	case "ssh-rsa", "ssh-ed25519", "ecdsa-sha2-nistp256", "ecdsa-sha2-nistp384", "ecdsa-sha2-nistp521", "sk-ssh-ed25519@openssh.com", "sk-ecdsa-sha2-nistp256@openssh.com":
	default:
		return "", domain.ErrInvalidInput
	}
	if _, err := base64.StdEncoding.DecodeString(parts[1]); err != nil {
		return "", domain.ErrInvalidInput
	}
	return strings.Join(parts, " "), nil
}

// FingerprintSHA256 returns GitHub-style SHA256:base64 fingerprint of the key blob.
func FingerprintSHA256(normalizedPublicKey string) (string, error) {
	parts := strings.Fields(normalizedPublicKey)
	if len(parts) < 2 {
		return "", domain.ErrInvalidInput
	}
	blob, err := base64.StdEncoding.DecodeString(parts[1])
	if err != nil {
		return "", domain.ErrInvalidInput
	}
	sum := sha256.Sum256(blob)
	return "SHA256:" + base64.RawStdEncoding.EncodeToString(sum[:]), nil
}

// AcceptGitSSHUsername allows the conventional "git" login or the key owner's username.
func AcceptGitSSHUsername(sshUser, accountUsername string) bool {
	sshUser = strings.TrimSpace(sshUser)
	accountUsername = strings.TrimSpace(accountUsername)
	if sshUser == "" {
		return false
	}
	if sshUser == "git" {
		return true
	}
	return accountUsername != "" && sshUser == accountUsername
}

// NormalizeSSHTitle trims title; empty becomes "key".
func NormalizeSSHTitle(title string) string {
	title = strings.TrimSpace(title)
	if title == "" {
		return "key"
	}
	if len(title) > 128 {
		return title[:128]
	}
	return title
}
