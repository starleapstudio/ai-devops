package repos

import "github.com/starleapstudio/ai-devops/internal/api/domain/projects"

// CanRead: any project member.
func CanRead(role projects.Role) bool {
	return projects.CanRead(role)
}

// CanWrite: admin or developer.
func CanWrite(role projects.Role) bool {
	return projects.CanWrite(role)
}
