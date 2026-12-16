package application

import (
	"context"
	"testing"

	"github.com/starleapstudio/ai-devops/internal/api/shared/domain"
	domainprojects "github.com/starleapstudio/ai-devops/internal/api/projects/domain"
)

func TestProjectsService(t *testing.T) {
	prepo := newFakeProjects()
	ps := NewProjectsService(prepo)

	_, err := ps.Create(context.Background(), 9, "1x", "n", "")
	if err != domain.ErrInvalidInput {
		t.Fatal(err)
	}
	p, err := ps.Create(context.Background(), 9, "demo", "Demo", "")
	if err != nil || p.MyRole != domainprojects.RoleAdmin {
		t.Fatal(err)
	}
	list, err := ps.List(context.Background(), 9)
	if err != nil || len(list) != 1 {
		t.Fatal(err)
	}

	prepo.members[p.ID][2] = domainprojects.RoleReader
	if _, err := ps.RequireRole(context.Background(), "demo", 2, true); err != domain.ErrForbidden {
		t.Fatal(err)
	}
	if _, err := ps.RequireAdmin(context.Background(), "demo", 2); err != domain.ErrForbidden {
		t.Fatal(err)
	}
	if _, err := ps.Update(context.Background(), "demo", 2, strp("n"), nil); err != domain.ErrForbidden {
		t.Fatal(err)
	}
	if _, err := ps.Update(context.Background(), "demo", 9, strp(" "), nil); err != domain.ErrInvalidInput {
		t.Fatal(err)
	}
	upd, err := ps.Update(context.Background(), "demo", 9, strp("Demo2"), nil)
	if err != nil || upd.Name != "Demo2" || upd.MyRole != domainprojects.RoleAdmin {
		t.Fatal(err, upd)
	}
	if err := ps.UpdateMemberRole(context.Background(), "demo", 2, 1, "developer"); err != domain.ErrForbidden {
		t.Fatal(err)
	}
	if err := ps.UpdateMemberRole(context.Background(), "demo", 9, 1, "developer"); err != nil {
		t.Fatal(err)
	}
	if err := ps.RemoveMember(context.Background(), "demo", 2, 1); err != domain.ErrForbidden {
		t.Fatal(err)
	}
	if err := ps.RemoveMember(context.Background(), "demo", 9, 1); err != nil {
		t.Fatal(err)
	}
	m, err := ps.AddMember(context.Background(), "demo", 9, "alice", "developer")
	if err != nil || m.UserID != 1 || m.Role != domainprojects.RoleDeveloper {
		t.Fatal(err, m)
	}
	mems, err := ps.ListMembers(context.Background(), "demo", 9)
	if err != nil || len(mems) == 0 {
		t.Fatal(err)
	}
	if _, err := ps.AddMember(context.Background(), "demo", 9, "missing", "developer"); err != domain.ErrNotFound {
		t.Fatal(err)
	}
	if _, err := ps.AddMember(context.Background(), "demo", 9, "alice", "owner"); err != domain.ErrInvalidInput {
		t.Fatal(err)
	}
	if _, err := ps.RequireRole(context.Background(), "missing", 9, true); err != domain.ErrNotFound {
		t.Fatal(err)
	}
	if _, err := ps.RequireAdmin(context.Background(), "missing", 9); err != domain.ErrNotFound {
		t.Fatal(err)
	}
	if _, err := ps.ListMembers(context.Background(), "missing", 9); err != domain.ErrNotFound {
		t.Fatal(err)
	}
	if _, err := ps.GetForUser(context.Background(), "demo", 9); err != nil {
		t.Fatal(err)
	}
}

func strp(s string) *string { return &s }
