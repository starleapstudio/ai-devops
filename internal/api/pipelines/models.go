package pipelines

import "time"

type Pipeline struct {
	ID            int64     `json:"id"`
	ProjectID     int64     `json:"projectId"`
	RepoID        int64     `json:"repoId"`
	RepoName      string    `json:"repoName,omitempty"`
	Name          string    `json:"name"`
	YAMLPath      string    `json:"yamlPath"`
	DefaultBranch string    `json:"defaultBranch"`
	YAMLPreview   string    `json:"yamlPreview,omitempty"`
}

type Run struct {
	ID         int64      `json:"id"`
	PipelineID int64      `json:"pipelineId"`
	PipelineName string   `json:"pipelineName,omitempty"`
	Status     string     `json:"status"`
	Trigger    string     `json:"trigger"`
	CommitSHA  string     `json:"commitSha"`
	Branch     string     `json:"branch"`
	AgentID    *int64     `json:"agentId,omitempty"`
	StartedAt  *time.Time `json:"startedAt,omitempty"`
	FinishedAt *time.Time `json:"finishedAt,omitempty"`
	CreatedAt  time.Time  `json:"createdAt"`
	Steps      []Step     `json:"steps,omitempty"`
}

type Step struct {
	ID        int64  `json:"id"`
	RunID     int64  `json:"runId"`
	StepIndex int    `json:"stepIndex"`
	Name      string `json:"name"`
	Status    string `json:"status"`
	LogPath   string `json:"logPath,omitempty"`
	ExitCode  *int   `json:"exitCode,omitempty"`
}

type Artifact struct {
	ID          int64     `json:"id"`
	RunID       int64     `json:"runId"`
	Name        string    `json:"name"`
	ObjectKey   string    `json:"objectKey"`
	SizeBytes   int64     `json:"sizeBytes"`
	ContentType string    `json:"contentType"`
	CreatedAt   time.Time `json:"createdAt"`
	DownloadURL string    `json:"downloadUrl,omitempty"`
}
