package store

import "github.com/starleapstudio/ai-devops/internal/api/shared/crypto"

func NewAgentToken(prefix string) (plaintext, hash, displayPrefix string, err error) {
	return crypto.NewTokenHasher().NewAgentToken(prefix)
}
