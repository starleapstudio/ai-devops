package agentcoord

import (
	"time"

	interfaces "github.com/starleapstudio/ai-devops/internal/api/shared/ports"
)

// HTTP wire DTOs; json tags live only in this adapter.

type agentView struct {
	ID              int64      `json:"id"`
	PoolID          int64      `json:"poolId"`
	Name            string     `json:"name"`
	Labels          []string   `json:"labels"`
	Status          string     `json:"status"`
	LastHeartbeatAt *time.Time `json:"lastHeartbeatAt,omitempty"`
	CreatedAt       time.Time  `json:"createdAt"`
}

type regTokenView struct {
	ID          int64      `json:"id"`
	PoolID      int64      `json:"poolId"`
	TokenPrefix string     `json:"tokenPrefix"`
	ExpiresAt   *time.Time `json:"expiresAt,omitempty"`
	UsedAt      *time.Time `json:"usedAt,omitempty"`
	CreatedAt   time.Time  `json:"createdAt"`
	Token       string     `json:"token"`
}

type artifactView struct {
	ID          int64     `json:"id"`
	RunID       int64     `json:"runId"`
	Name        string    `json:"name"`
	ObjectKey   string    `json:"objectKey"`
	SizeBytes   int64     `json:"sizeBytes"`
	ContentType string    `json:"contentType"`
	CreatedAt   time.Time `json:"createdAt"`
}

// JobPayload is the agent-protocol job message (wire format with json tags).
type JobPayload struct {
	JobID      int64              `json:"jobId"`
	CommitSHA  string             `json:"commitSha"`
	Branch     string             `json:"branch"`
	CloneURL   string             `json:"cloneUrl"`
	ProjectKey string             `json:"projectKey"`
	RepoName   string             `json:"repoName"`
	Env        map[string]string  `json:"env"`
	Labels     []string           `json:"labels"`
	Steps      []stepPayload      `json:"steps"`
}

type stepPayload struct {
	Index   int                  `json:"index"`
	Name    string               `json:"name"`
	Kind    string               `json:"kind"`
	Script  string               `json:"script,omitempty"`
	Publish []publishPayload     `json:"publish,omitempty"`
}

type publishPayload struct {
	Path string `json:"path"`
	Name string `json:"name"`
}

func toAgentView(a interfaces.Agent) agentView {
	return agentView{
		ID: a.ID, PoolID: a.PoolID, Name: a.Name, Labels: a.Labels,
		Status: a.Status, LastHeartbeatAt: a.LastHeartbeatAt, CreatedAt: a.CreatedAt,
	}
}

func toAgentViews(items []interfaces.Agent) []agentView {
	out := make([]agentView, 0, len(items))
	for _, a := range items {
		out = append(out, toAgentView(a))
	}
	return out
}

func toRegTokenView(t interfaces.CreatedRegistrationToken) regTokenView {
	return regTokenView{
		ID: t.ID, PoolID: t.PoolID, TokenPrefix: t.TokenPrefix,
		ExpiresAt: t.ExpiresAt, UsedAt: t.UsedAt, CreatedAt: t.CreatedAt, Token: t.Token,
	}
}

func toArtifactView(a interfaces.Artifact) artifactView {
	return artifactView{
		ID: a.ID, RunID: a.RunID, Name: a.Name, ObjectKey: a.ObjectKey,
		SizeBytes: a.SizeBytes, ContentType: a.ContentType, CreatedAt: a.CreatedAt,
	}
}

func toJobPayload(job *interfaces.Job) JobPayload {
	p := JobPayload{
		JobID: job.JobID, CommitSHA: job.CommitSHA, Branch: job.Branch,
		CloneURL: job.CloneURL, ProjectKey: job.ProjectKey, RepoName: job.RepoName,
		Env: job.Env, Labels: job.Labels,
	}
	for _, st := range job.Steps {
		sp := stepPayload{Index: st.Index, Name: st.Name, Kind: st.Kind, Script: st.Script}
		for _, pub := range st.Publish {
			sp.Publish = append(sp.Publish, publishPayload{Path: pub.Path, Name: pub.Name})
		}
		p.Steps = append(p.Steps, sp)
	}
	return p
}
