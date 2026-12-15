package repos

import (
	"github.com/starleapstudio/ai-devops/internal/api/projects/adapters/inbound"
)

// CanRead: any project member.
func CanRead(role projects.Role) bool {
	return role == projects.RoleAdmin || role == projects.RoleDeveloper || role == projects.RoleReader
}

// CanWrite: admin or developer.
func CanWrite(role projects.Role) bool {
	return role == projects.RoleAdmin || role == projects.RoleDeveloper
}

func ScopeAllowsRead(scopes []string) bool {
	for _, s := range scopes {
		if s == "repo:read" || s == "repo:write" {
			return true
		}
	}
	return false
}

func ScopeAllowsWrite(scopes []string) bool {
	for _, s := range scopes {
		if s == "repo:write" {
			return true
		}
	}
	return false
}
