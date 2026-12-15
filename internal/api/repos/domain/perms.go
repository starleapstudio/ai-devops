package repos

import "github.com/starleapstudio/ai-devops/internal/api/projects/domain"

// CanRead: any project member.
func CanRead(role projects.Role) bool {
	return projects.CanRead(role)
}

// CanWrite: admin or developer.
func CanWrite(role projects.Role) bool {
	return projects.CanWrite(role)
}
