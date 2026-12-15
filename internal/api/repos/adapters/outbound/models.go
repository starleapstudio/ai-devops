package store

import "time"

type Repository struct {
	ID            int64     `json:"id"`
	ProjectID     int64     `json:"projectId"`
	ProjectKey    string    `json:"projectKey"`
	Name          string    `json:"name"`
	DefaultBranch string    `json:"defaultBranch"`
	DiskPath      string    `json:"diskPath"`
	CloneURL      string    `json:"cloneUrl,omitempty"`
	CreatedAt     time.Time `json:"createdAt"`
}
