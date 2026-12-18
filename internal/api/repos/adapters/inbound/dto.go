package repos

import (
	"time"

	interfaces "github.com/starleapstudio/ai-devops/internal/api/shared/ports"
)

// repoView is the HTTP response DTO; json tags live only in this adapter.
type repoView struct {
	ID            int64     `json:"id"`
	ProjectID     int64     `json:"projectId"`
	ProjectKey    string    `json:"projectKey"`
	Name          string    `json:"name"`
	DefaultBranch string    `json:"defaultBranch"`
	DiskPath      string    `json:"diskPath"`
	CloneURL      string    `json:"cloneUrl,omitempty"`
	SSHCloneURL   string    `json:"sshCloneUrl,omitempty"`
	CreatedAt     time.Time `json:"createdAt"`
}

func toRepoView(r interfaces.Repository) repoView {
	return repoView{
		ID: r.ID, ProjectID: r.ProjectID, ProjectKey: r.ProjectKey, Name: r.Name,
		DefaultBranch: r.DefaultBranch, DiskPath: r.DiskPath, CloneURL: r.CloneURL, SSHCloneURL: r.SSHCloneURL, CreatedAt: r.CreatedAt,
	}
}

func toRepoViews(items []interfaces.Repository) []repoView {
	out := make([]repoView, 0, len(items))
	for _, r := range items {
		out = append(out, toRepoView(r))
	}
	return out
}
