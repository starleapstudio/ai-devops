package agentcoord

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
)

// NewAgentToken returns plaintext, sha256 hex hash, and display prefix.
func NewAgentToken(prefix string) (plaintext, hash, displayPrefix string, err error) {
	var raw [24]byte
	if _, err = rand.Read(raw[:]); err != nil {
		return "", "", "", err
	}
	plaintext = prefix + hex.EncodeToString(raw[:])
	sum := sha256.Sum256([]byte(plaintext))
	hash = hex.EncodeToString(sum[:])
	displayPrefix = plaintext
	if len(displayPrefix) > 12 {
		displayPrefix = displayPrefix[:12]
	}
	return plaintext, hash, displayPrefix, nil
}
