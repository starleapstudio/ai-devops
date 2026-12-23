package boards

import (
	"time"

	domainboards "github.com/starleapstudio/ai-devops/internal/api/boards/domain"
	interfaces "github.com/starleapstudio/ai-devops/internal/api/shared/ports"
)

// workItemView is the HTTP response DTO; json tags live only in this adapter.
type workItemView struct {
	ID            int64     `json:"id"`
	ProjectID     int64     `json:"projectId"`
	Type          string    `json:"type"`
	Title         string    `json:"title"`
	Description   string    `json:"description"`
	State         string    `json:"state"`
	AssigneeID    *int64    `json:"assigneeId,omitempty"`
	AssigneeName  string    `json:"assigneeName,omitempty"`
	IterationID   *int64    `json:"iterationId,omitempty"`
	IterationName string    `json:"iterationName,omitempty"`
	VersionID     *int64    `json:"versionId,omitempty"`
	VersionName   string    `json:"versionName,omitempty"`
	Priority      int       `json:"priority"`
	CreatedBy     int64     `json:"createdBy"`
	CreatedAt     time.Time `json:"createdAt"`
	UpdatedAt     time.Time `json:"updatedAt"`
}

type iterationView struct {
	ID        int64   `json:"id"`
	Name      string  `json:"name"`
	StartDate *string `json:"startDate,omitempty"`
	EndDate   *string `json:"endDate,omitempty"`
}

type versionView struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

func toWorkItemView(wi domainboards.WorkItem) workItemView {
	return workItemView{
		ID: wi.ID, ProjectID: wi.ProjectID, Type: string(wi.Type), Title: wi.Title,
		Description: wi.Description, State: string(wi.State),
		AssigneeID: wi.AssigneeID, AssigneeName: wi.AssigneeName,
		IterationID: wi.IterationID, IterationName: wi.IterationName,
		VersionID: wi.VersionID, VersionName: wi.VersionName,
		Priority: wi.Priority, CreatedBy: wi.CreatedBy, CreatedAt: wi.CreatedAt, UpdatedAt: wi.UpdatedAt,
	}
}

func toWorkItemViews(items []domainboards.WorkItem) []workItemView {
	out := make([]workItemView, 0, len(items))
	for _, wi := range items {
		out = append(out, toWorkItemView(wi))
	}
	return out
}

func toIterationViews(items []interfaces.Iteration) []iterationView {
	out := make([]iterationView, 0, len(items))
	for _, it := range items {
		out = append(out, iterationView{ID: it.ID, Name: it.Name, StartDate: it.StartDate, EndDate: it.EndDate})
	}
	return out
}

func toVersionViews(items []interfaces.Version) []versionView {
	out := make([]versionView, 0, len(items))
	for _, v := range items {
		out = append(out, versionView{ID: v.ID, Name: v.Name})
	}
	return out
}
