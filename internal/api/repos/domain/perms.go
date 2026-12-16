package repos

import (
	"strings"

	"github.com/starleapstudio/ai-devops/internal/api/projects/domain"
	shareddomain "github.com/starleapstudio/ai-devops/internal/api/shared/domain"
)

// Level is a repository ACL level (override or inherited).
type Level string

const (
	LevelRead  Level = "read"
	LevelWrite Level = "write"
	LevelAdmin Level = "admin"
)

// CanRead: any project member (legacy helpers kept for callers).
func CanRead(role projects.Role) bool {
	return projects.CanRead(role)
}

// CanWrite: admin or developer.
func CanWrite(role projects.Role) bool {
	return projects.CanWrite(role)
}

// ValidLevel reports whether s is a known permission level.
func ValidLevel(s string) bool {
	switch Level(strings.TrimSpace(s)) {
	case LevelRead, LevelWrite, LevelAdmin:
		return true
	default:
		return false
	}
}

// InheritLevel maps a project role to the default repo ACL level.
func InheritLevel(role projects.Role) Level {
	switch role {
	case projects.RoleAdmin:
		return LevelAdmin
	case projects.RoleDeveloper:
		return LevelWrite
	default:
		return LevelRead
	}
}

// EffectiveLevel returns the override when present, otherwise the inherited level.
func EffectiveLevel(role projects.Role, override *Level) Level {
	if override != nil && ValidLevel(string(*override)) {
		return *override
	}
	return InheritLevel(role)
}

// LevelAllowsRead is true for any valid level.
func LevelAllowsRead(l Level) bool {
	return l == LevelRead || l == LevelWrite || l == LevelAdmin
}

// LevelAllowsWrite is true for write or admin.
func LevelAllowsWrite(l Level) bool {
	return l == LevelWrite || l == LevelAdmin
}

// RoleFromLevel maps an ACL level back to a project Role so existing
// CanRead/CanWrite checks (e.g. git HTTP) keep working.
func RoleFromLevel(l Level) projects.Role {
	switch l {
	case LevelAdmin:
		return projects.RoleAdmin
	case LevelWrite:
		return projects.RoleDeveloper
	default:
		return projects.RoleReader
	}
}

// ParseLevel validates and returns a Level.
func ParseLevel(s string) (Level, error) {
	s = strings.TrimSpace(s)
	if !ValidLevel(s) {
		return "", shareddomain.ErrInvalidInput
	}
	return Level(s), nil
}
