package pipelines

import (
	"time"

	interfaces "github.com/starleapstudio/ai-devops/internal/api/shared/ports"
)

// HTTP response DTOs; json tags live only in this adapter.

type pipelineView struct {
	ID            int64  `json:"id"`
	ProjectID     int64  `json:"projectId"`
	RepoID        int64  `json:"repoId"`
	RepoName      string `json:"repoName,omitempty"`
	Name          string `json:"name"`
	YAMLPath      string `json:"yamlPath"`
	DefaultBranch string `json:"defaultBranch"`
	YAMLPreview   string `json:"yamlPreview,omitempty"`
}

type runView struct {
	ID           int64      `json:"id"`
	PipelineID   int64      `json:"pipelineId"`
	PipelineName string     `json:"pipelineName,omitempty"`
	Status       string     `json:"status"`
	Trigger      string     `json:"trigger"`
	CommitSHA    string     `json:"commitSha"`
	Branch       string     `json:"branch"`
	AgentID      *int64     `json:"agentId,omitempty"`
	StartedAt    *time.Time `json:"startedAt,omitempty"`
	FinishedAt   *time.Time `json:"finishedAt,omitempty"`
	CreatedAt    time.Time  `json:"createdAt"`
	Steps        []stepView `json:"steps,omitempty"`
}

type stepView struct {
	ID        int64  `json:"id"`
	RunID     int64  `json:"runId"`
	StepIndex int    `json:"stepIndex"`
	Name      string `json:"name"`
	Status    string `json:"status"`
	LogPath   string `json:"logPath,omitempty"`
	ExitCode  *int   `json:"exitCode,omitempty"`
}

type artifactView struct {
	ID          int64     `json:"id"`
	RunID       int64     `json:"runId"`
	Name        string    `json:"name"`
	ObjectKey   string    `json:"objectKey"`
	SizeBytes   int64     `json:"sizeBytes"`
	ContentType string    `json:"contentType"`
	CreatedAt   time.Time `json:"createdAt"`
	DownloadURL string    `json:"downloadUrl,omitempty"`
}

func toPipelineView(p interfaces.Pipeline) pipelineView {
	return pipelineView{
		ID: p.ID, ProjectID: p.ProjectID, RepoID: p.RepoID, RepoName: p.RepoName,
		Name: p.Name, YAMLPath: p.YAMLPath, DefaultBranch: p.DefaultBranch, YAMLPreview: p.YAMLPreview,
	}
}

func toPipelineViews(items []interfaces.Pipeline) []pipelineView {
	out := make([]pipelineView, 0, len(items))
	for _, p := range items {
		out = append(out, toPipelineView(p))
	}
	return out
}

func toRunView(r interfaces.Run) runView {
	v := runView{
		ID: r.ID, PipelineID: r.PipelineID, PipelineName: r.PipelineName, Status: r.Status,
		Trigger: r.Trigger, CommitSHA: r.CommitSHA, Branch: r.Branch,
		AgentID: r.AgentID, StartedAt: r.StartedAt, FinishedAt: r.FinishedAt, CreatedAt: r.CreatedAt,
	}
	if r.Steps != nil {
		v.Steps = make([]stepView, 0, len(r.Steps))
		for _, st := range r.Steps {
			v.Steps = append(v.Steps, stepView{
				ID: st.ID, RunID: st.RunID, StepIndex: st.StepIndex, Name: st.Name,
				Status: st.Status, LogPath: st.LogPath, ExitCode: st.ExitCode,
			})
		}
	}
	return v
}

func toRunViews(items []interfaces.Run) []runView {
	out := make([]runView, 0, len(items))
	for _, r := range items {
		out = append(out, toRunView(r))
	}
	return out
}

func toArtifactView(a interfaces.Artifact) artifactView {
	return artifactView{
		ID: a.ID, RunID: a.RunID, Name: a.Name, ObjectKey: a.ObjectKey,
		SizeBytes: a.SizeBytes, ContentType: a.ContentType, CreatedAt: a.CreatedAt,
		DownloadURL: a.DownloadURL,
	}
}

func toArtifactViews(items []interfaces.Artifact) []artifactView {
	out := make([]artifactView, 0, len(items))
	for _, a := range items {
		out = append(out, toArtifactView(a))
	}
	return out
}
