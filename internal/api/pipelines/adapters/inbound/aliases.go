package pipelines

import (
	pipeapp "github.com/starleapstudio/ai-devops/internal/api/pipelines/application"
)

// NewService re-exports the application service constructor for wiring.
// The outbound Store is intentionally NOT exposed.
var NewService = pipeapp.NewPipelinesService
