package mysql

import (
	"testing"
	"time"

	auth "github.com/starleapstudio/ai-devops/internal/api/auth/adapters/outbound"
)

func TestToDomainHelpers(t *testing.T) {
	now := time.Now()
	u := toDomainUser(auth.User{ID: 1, Username: "a", Email: "e", DisplayName: "d", CreatedAt: now, UpdatedAt: now, PasswordHash: "h"})
	if u.ID != 1 || u.PasswordHash != "h" {
		t.Fatal(u)
	}
	p := toDomainPAT(auth.PAT{ID: 2, Name: "n", TokenPrefix: "aidp_", Scopes: []string{"repo:read"}, CreatedAt: now})
	if p.ID != 2 || len(p.Scopes) != 1 {
		t.Fatal(p)
	}
}
