package store

import (
	"time"

	domainboards "github.com/starleapstudio/ai-devops/internal/api/boards/domain"
)

// Domain type re-exports: outbound returns domain types, never redefines them.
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
)

// PatchWorkItem is the historical wire format kept for compatibility:
// **int64 distinguishes omit / clear / set. The port-level BoardPatch carries
// the same semantics with *int64 + ClearX bools; toStorePatch converts.
type PatchWorkItem struct {
	Type        *string
	Title       *string
	Description *string
	State       *string
	AssigneeID  **int64 // nil=omit, &nil=clear, &id=set
	IterationID **int64
	VersionID   **int64
	Priority    *int
}

type Iteration struct {
	ID        int64   `json:"id"`
	ProjectID int64   `json:"projectId"`
	Name      string  `json:"name"`
	StartDate *string `json:"startDate,omitempty"` // YYYY-MM-DD
	EndDate   *string `json:"endDate,omitempty"`
}

type Version struct {
	ID        int64  `json:"id"`
	ProjectID int64  `json:"projectId"`
	Name      string `json:"name"`
}

type WorkItemLink struct {
	ID         int64     `json:"id"`
	WorkItemID int64     `json:"workItemId"`
	LinkType   string    `json:"linkType"`
	TargetID   string    `json:"targetId"`
	RepoID     *int64    `json:"repoId,omitempty"`
	RepoName   string    `json:"repoName,omitempty"`
	CreatedAt  time.Time `json:"createdAt"`
	// Convenience for work_item refs
	Title string `json:"title,omitempty"`
}

type ParsedRef struct {
	ID    int64  `json:"id"`
	Title string `json:"title"`
	Type  string `json:"type"`
	State string `json:"state"`
}
