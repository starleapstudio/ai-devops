package boards

import (
	"strings"
	"time"

	"github.com/starleapstudio/ai-devops/internal/api/shared/domain"
)

type WorkItemType string

const (
	TypeFeature   WorkItemType = "Feature"
	TypeUserStory WorkItemType = "UserStory"
	TypeBug       WorkItemType = "Bug"
	TypeSupport   WorkItemType = "Support"
)

type WorkItemState string

const (
	StateNew        WorkItemState = "New"
	StateActive     WorkItemState = "Active"
	StateResolved   WorkItemState = "Resolved"
	StateClosed     WorkItemState = "Closed"
	StateRemoved    WorkItemState = "Removed"
)

type WorkItem struct {
	ID            int64
	ProjectID     int64
	Type          WorkItemType
	Title         string
	Description   string
	State         WorkItemState
	AssigneeID    *int64
	AssigneeName  string
	IterationID   *int64
	IterationName string
	VersionID     *int64
	VersionName   string
	Priority      int
	CreatedBy     int64
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

func ValidType(t string) bool {
	switch WorkItemType(t) {
	case TypeFeature, TypeUserStory, TypeBug, TypeSupport:
		return true
	default:
		return false
	}
}

func ValidState(s string) bool {
	switch WorkItemState(s) {
	case StateNew, StateActive, StateResolved, StateClosed, StateRemoved:
		return true
	default:
		return false
	}
}

func NormalizeNewWorkItem(typ, title, state string, priority int) (WorkItemType, string, WorkItemState, int, error) {
	title = strings.TrimSpace(title)
	if !ValidType(typ) || title == "" {
		return "", "", "", 0, domain.ErrInvalidInput
	}
	if state == "" {
		state = string(StateNew)
	}
	if !ValidState(state) {
		return "", "", "", 0, domain.ErrInvalidInput
	}
	if priority < 0 {
		priority = 0
	}
	return WorkItemType(typ), title, WorkItemState(state), priority, nil
}
