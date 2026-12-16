package projects

import (
	"time"

	domainprojects "github.com/starleapstudio/ai-devops/internal/api/projects/domain"
)

// projectView is the HTTP response DTO (json tags live only here).
// Domain/application structs stay presentation-free.
type projectView struct {
	ID          int64     `json:"id"`
	Key         string    `json:"key"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	CreatedAt   time.Time `json:"createdAt"`
	MyRole      string    `json:"myRole,omitempty"`
}

type memberView struct {
	UserID      int64  `json:"userId"`
	Username    string `json:"username"`
	DisplayName string `json:"displayName"`
	Email       string `json:"email"`
	Role        string `json:"role"`
}

func toProjectView(p domainprojects.Project, withRole bool) projectView {
	v := projectView{
		ID: p.ID, Key: p.Key, Name: p.Name, Description: p.Description, CreatedAt: p.CreatedAt,
	}
	if withRole {
		v.MyRole = string(p.MyRole)
	}
	return v
}

func toProjectViews(items []domainprojects.Project) []projectView {
	out := make([]projectView, 0, len(items))
	for _, p := range items {
		out = append(out, toProjectView(p, true))
	}
	return out
}

func toMemberView(m domainprojects.Member) memberView {
	return memberView{
		UserID: m.UserID, Username: m.Username, DisplayName: m.DisplayName, Email: m.Email, Role: string(m.Role),
	}
}

func toMemberViews(items []domainprojects.Member) []memberView {
	out := make([]memberView, 0, len(items))
	for _, m := range items {
		out = append(out, toMemberView(m))
	}
	return out
}
