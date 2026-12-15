package projects

import "time"

type Role string

const (
	RoleAdmin     Role = "admin"
	RoleDeveloper Role = "developer"
	RoleReader    Role = "reader"
)

func ValidRole(r string) bool {
	switch Role(r) {
	case RoleAdmin, RoleDeveloper, RoleReader:
		return true
	default:
		return false
	}
}

type Project struct {
	ID          int64     `json:"id"`
	Key         string    `json:"key"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	CreatedAt   time.Time `json:"createdAt"`
	MyRole      Role      `json:"myRole,omitempty"`
}

type Member struct {
	UserID      int64  `json:"userId"`
	Username    string `json:"username"`
	DisplayName string `json:"displayName"`
	Email       string `json:"email"`
	Role        Role   `json:"role"`
}
