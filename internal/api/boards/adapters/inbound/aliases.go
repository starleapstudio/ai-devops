package boards

import (
	"github.com/starleapstudio/ai-devops/internal/api/boards/adapters/outbound"
)

type (
	Store         = store.Store
	ListFilter    = store.ListFilter
	WorkItem      = store.WorkItem
	WorkItemType  = store.WorkItemType
	WorkItemState = store.WorkItemState
	WorkItemLink  = store.WorkItemLink
	Iteration     = store.Iteration
	Version       = store.Version
	ParsedRef     = store.ParsedRef
	PatchWorkItem = store.PatchWorkItem
)

var (
	NewStore   = store.NewStore
	ValidType  = store.ValidType
	ValidState = store.ValidState
)

const (
	TypeFeature   = store.TypeFeature
	TypeUserStory = store.TypeUserStory
	TypeBug       = store.TypeBug
	TypeSupport   = store.TypeSupport
	StateNew      = store.StateNew
	StateActive   = store.StateActive
	StateResolved = store.StateResolved
	StateClosed   = store.StateClosed
)
