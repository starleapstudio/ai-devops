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

func TestEffectiveLevel(t *testing.T) {
	if InheritLevel(projects.RoleAdmin) != LevelAdmin {
		t.Fatal("admin inherit")
	}
	if InheritLevel(projects.RoleDeveloper) != LevelWrite {
		t.Fatal("dev inherit")
	}
	if InheritLevel(projects.RoleReader) != LevelRead {
		t.Fatal("reader inherit")
	}
	ov := LevelRead
	if EffectiveLevel(projects.RoleDeveloper, &ov) != LevelRead {
		t.Fatal("downgrade")
	}
	up := LevelWrite
	if EffectiveLevel(projects.RoleReader, &up) != LevelWrite {
		t.Fatal("upgrade")
	}
	if EffectiveLevel(projects.RoleDeveloper, nil) != LevelWrite {
		t.Fatal("nil override")
	}
	if !LevelAllowsWrite(LevelWrite) || LevelAllowsWrite(LevelRead) || !LevelAllowsRead(LevelRead) {
		t.Fatal("level allows")
	}
	if RoleFromLevel(LevelAdmin) != projects.RoleAdmin || RoleFromLevel(LevelWrite) != projects.RoleDeveloper {
		t.Fatal("role from level")
	}
	if !ValidLevel("admin") || ValidLevel("owner") {
		t.Fatal("valid")
	}
	if _, err := ParseLevel("bad"); err == nil {
		t.Fatal("parse")
	}
	if l, err := ParseLevel(" write "); err != nil || l != LevelWrite {
		t.Fatal(l, err)
	}
}
