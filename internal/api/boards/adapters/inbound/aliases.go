package boards

import (
	domainboards "github.com/starleapstudio/ai-devops/internal/api/boards/domain"
	boardsapp "github.com/starleapstudio/ai-devops/internal/api/boards/application"
)

// Re-export domain types; the outbound Store is intentionally NOT exposed.
type (
	WorkItemType  = domainboards.WorkItemType
	WorkItemState = domainboards.WorkItemState
	WorkItem      = domainboards.WorkItem
)

const (
	TypeFeature   = domainboards.TypeFeature
	TypeUserStory = domainboards.TypeUserStory
	TypeBug       = domainboards.TypeBug
	TypeSupport   = domainboards.TypeSupport
	StateNew      = domainboards.StateNew
	StateActive   = domainboards.StateActive
	StateResolved = domainboards.StateResolved
	StateClosed   = domainboards.StateClosed
)

var (
	ValidType  = domainboards.ValidType
	ValidState = domainboards.ValidState

	// NewService re-exports the application service constructor for wiring.
	NewService = boardsapp.NewBoardsService
)
