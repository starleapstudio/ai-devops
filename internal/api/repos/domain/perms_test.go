package repos

import (
	"testing"

	"github.com/starleapstudio/ai-devops/internal/api/projects/domain"
)

func TestPerms(t *testing.T) {
	if !CanRead(projects.RoleReader) || !CanWrite(projects.RoleAdmin) || CanWrite(projects.RoleReader) {
		t.Fatal("perms")
	}
}
