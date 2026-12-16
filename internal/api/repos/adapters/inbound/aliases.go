package repos

import (
	reposapp "github.com/starleapstudio/ai-devops/internal/api/repos/application"
)

// NewService re-exports the application service constructor for wiring.
// The outbound Store is intentionally NOT exposed: inbound adapters depend on
// the application service, not on stores.
var NewService = reposapp.NewReposService
