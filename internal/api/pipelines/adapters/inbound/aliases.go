package pipelines

import (
	"github.com/starleapstudio/ai-devops/internal/api/pipelines/adapters/outbound"
)

type (
	Store    = store.Store
	Pipeline = store.Pipeline
	Run      = store.Run
	Step     = store.Step
	Artifact = store.Artifact
)

var NewStore = store.NewStore
