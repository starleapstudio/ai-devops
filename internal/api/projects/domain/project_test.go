package projects

import (
	"testing"

	"github.com/starleapstudio/ai-devops/internal/api/shared/domain"
)

func TestValidateProject(t *testing.T) {
	if err := ValidateProjectCreate("demo", "Demo"); err != nil {
		t.Fatal(err)
	}
	if err := ValidateProjectKey("1bad"); err != domain.ErrInvalidInput {
		t.Fatal(err)
	}
	if err := ValidateProjectCreate("ok", "  "); err != domain.ErrInvalidInput {
		t.Fatal(err)
	}
	if !ValidRole("admin") || ValidRole("owner") {
		t.Fatal("role")
	}
	if !CanWrite(RoleDeveloper) || CanWrite(RoleReader) || !CanRead(RoleReader) {
		t.Fatal("perms")
	}
}
