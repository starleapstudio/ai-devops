package store

import (
	"time"

	domainprojects "github.com/starleapstudio/ai-devops/internal/api/projects/domain"
)

// Role and related symbols are re-exports of the domain package: the outbound
// adapter returns domain types, it does not redefine them.
type (
	Role    = domainprojects.Role
	Project = domainprojects.Project
	Member  = domainprojects.Member
)

const (
	RoleAdmin     = domainprojects.RoleAdmin
	RoleDeveloper = domainprojects.RoleDeveloper
	RoleReader    = domainprojects.RoleReader
)

var ValidRole = domainprojects.ValidRole

// projectModel is the DB row model (persisted columns only).
type projectModel struct {
	ID          int64
	Key         string
	Name        string
	Description string
	CreatedAt   time.Time
}
