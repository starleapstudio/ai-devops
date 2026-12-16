package repos

import (
	domainprojects "github.com/starleapstudio/ai-devops/internal/api/projects/domain"
)

// CanRead: any project member.
func CanRead(role domainprojects.Role) bool {
	return domainprojects.CanRead(role)
}

// CanWrite: admin or developer.
func CanWrite(role domainprojects.Role) bool {
	return domainprojects.CanWrite(role)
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
