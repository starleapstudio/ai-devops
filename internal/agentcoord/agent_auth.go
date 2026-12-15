package agentcoord

import "context"

// ValidAgentToken implements githttp.AgentTokenChecker.
func (h *Handlers) ValidAgentToken(ctx context.Context, plaintext string) bool {
	_, err := h.FindAgentByToken(ctx, plaintext)
	return err == nil
}
