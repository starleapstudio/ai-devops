package agentcoord

import (
	"github.com/starleapstudio/ai-devops/internal/api/agents/adapters/outbound"
)

type (
	Store                    = store.Store
	Pool                     = store.Pool
	Agent                    = store.Agent
	RegistrationToken        = store.RegistrationToken
	CreatedRegistrationToken = store.CreatedRegistrationToken
)

var NewStore = store.NewStore
