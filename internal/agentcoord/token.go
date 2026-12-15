package agentcoord

import "github.com/starleapstudio/ai-devops/internal/adapters/outbound/crypto"

func NewAgentToken(prefix string) (plaintext, hash, displayPrefix string, err error) {
	return crypto.NewTokenHasher().NewAgentToken(prefix)
}
