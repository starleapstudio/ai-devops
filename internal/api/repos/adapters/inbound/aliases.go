package repos

import (
	"github.com/starleapstudio/ai-devops/internal/api/repos/adapters/outbound"
)

type (
	Store      = store.Store
	Repository = store.Repository
)

var NewStore = store.NewStore
