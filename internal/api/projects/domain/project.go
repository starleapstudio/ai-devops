package projects

import (
	"regexp"
	"strings"
	"time"

	"github.com/starleapstudio/ai-devops/internal/api/shared/domain"
)

type Role string

const (
	RoleAdmin     Role = "admin"
	RoleDeveloper Role = "developer"
	RoleReader    Role = "reader"
)

type Project struct {
	ID          int64
	Key         string
	Name        string
	Description string
	CreatedAt   time.Time
	MyRole      Role
}

type Member struct {
	UserID      int64
	Username    string
	DisplayName string
	Email       string
	Role        Role
}

var keyPattern = regexp.MustCompile(`^[a-zA-Z][a-zA-Z0-9_-]{1,31}$`)

func ValidRole(r string) bool {
	switch Role(r) {
	case RoleAdmin, RoleDeveloper, RoleReader:
		return true
	default:
		return false
	}
}

func CanRead(role Role) bool {
	return role == RoleAdmin || role == RoleDeveloper || role == RoleReader
}

func CanWrite(role Role) bool {
	return role == RoleAdmin || role == RoleDeveloper
}

func ValidateProjectKey(key string) error {
	key = strings.TrimSpace(key)
	if !keyPattern.MatchString(key) {
		return domain.ErrInvalidInput
	}
	return nil
}

func ValidateProjectCreate(key, name string) error {
	if err := ValidateProjectKey(key); err != nil {
		return err
	}
	if strings.TrimSpace(name) == "" {
		return domain.ErrInvalidInput
	}
	return nil
}
