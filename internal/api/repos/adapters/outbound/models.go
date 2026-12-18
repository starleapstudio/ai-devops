package store

import (
	"time"
)

// Repository is the wire/DB row model kept for HTTP serialization compatibility.
type Repository struct {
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
