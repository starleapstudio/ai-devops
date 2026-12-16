package projects

import (
	domainprojects "github.com/starleapstudio/ai-devops/internal/api/projects/domain"
	projapp "github.com/starleapstudio/ai-devops/internal/api/projects/application"
)

// Re-export domain types so other inbound adapters can reference them without
// importing the outbound store. The Store type is intentionally NOT exposed:
// handlers must depend on the application service only.
type (
	Project = domainprojects.Project
	Member  = domainprojects.Member
	Role    = domainprojects.Role
)

const (
	RoleAdmin     = domainprojects.RoleAdmin
	RoleDeveloper = domainprojects.RoleDeveloper
	RoleReader    = domainprojects.RoleReader
)

var (
	ValidRole = domainprojects.ValidRole
	CanRead   = domainprojects.CanRead
	CanWrite  = domainprojects.CanWrite

	// NewService re-exports the application service constructor for wiring.
	NewService = projapp.NewProjectsService
)
