package boards

import "time"

type WorkItemType string

const (
	TypeFeature   WorkItemType = "Feature"
	TypeUserStory WorkItemType = "UserStory"
	TypeBug       WorkItemType = "Bug"
	TypeSupport   WorkItemType = "Support"
)

func ValidType(t string) bool {
	switch WorkItemType(t) {
	case TypeFeature, TypeUserStory, TypeBug, TypeSupport:
		return true
	default:
		return false
	}
}

type WorkItemState string

const (
	StateNew      WorkItemState = "New"
	StateActive   WorkItemState = "Active"
	StateResolved WorkItemState = "Resolved"
	StateClosed   WorkItemState = "Closed"
)

func ValidState(s string) bool {
	switch WorkItemState(s) {
	case StateNew, StateActive, StateResolved, StateClosed:
		return true
	default:
		return false
	}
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

type WorkItem struct {
	ID           int64         `json:"id"`
	ProjectID    int64         `json:"projectId"`
	Type         WorkItemType  `json:"type"`
	Title        string        `json:"title"`
	Description  string        `json:"description"`
	State        WorkItemState `json:"state"`
	AssigneeID   *int64        `json:"assigneeId,omitempty"`
	AssigneeName string        `json:"assigneeName,omitempty"`
	IterationID  *int64        `json:"iterationId,omitempty"`
	IterationName string       `json:"iterationName,omitempty"`
	VersionID    *int64        `json:"versionId,omitempty"`
	VersionName  string        `json:"versionName,omitempty"`
	Priority     int           `json:"priority"`
	CreatedBy    int64         `json:"createdBy"`
	CreatedAt    time.Time     `json:"createdAt"`
	UpdatedAt    time.Time     `json:"updatedAt"`
}

type WorkItemLink struct {
	ID         int64     `json:"id"`
	WorkItemID int64     `json:"workItemId"`
	LinkType   string    `json:"linkType"`
	TargetID   string    `json:"targetId"`
	RepoID     *int64    `json:"repoId,omitempty"`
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
