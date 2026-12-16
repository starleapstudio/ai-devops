package agentcoord

import (
	agentsapp "github.com/starleapstudio/ai-devops/internal/api/agents/application"
)

// NewService re-exports the application service constructor for wiring.
// The outbound Store is intentionally NOT exposed.
var NewService = agentsapp.NewAgentsService
