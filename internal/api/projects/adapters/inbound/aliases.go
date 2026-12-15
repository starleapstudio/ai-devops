package projects

import (
	"github.com/starleapstudio/ai-devops/internal/api/projects/adapters/outbound"
)

type (
	Project = store.Project
	Member  = store.Member
	Role    = store.Role
	Store   = store.Store
)

const (
	RoleAdmin     = store.RoleAdmin
	RoleDeveloper = store.RoleDeveloper
	RoleReader    = store.RoleReader
)

var (
	NewStore  = store.NewStore
	ValidRole = store.ValidRole
)
