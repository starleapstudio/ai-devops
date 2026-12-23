package application

import (
	"context"
	"testing"

	domainprojects "github.com/starleapstudio/ai-devops/internal/api/projects/domain"
	domainrepos "github.com/starleapstudio/ai-devops/internal/api/repos/domain"
	projapp "github.com/starleapstudio/ai-devops/internal/api/projects/application"
	"github.com/starleapstudio/ai-devops/internal/api/shared/domain"
	"github.com/starleapstudio/ai-devops/internal/api/shared/fakes"
)

func TestRepoPermissionOverride(t *testing.T) {
	prepo := fakes.NewFakeProjects()
	ps := projapp.NewProjectsService(prepo)
	_, _ = ps.Create(context.Background(), 1, "demo", "Demo", "")
	_ = prepo.AddMember(context.Background(), 1, 2, domainprojects.RoleDeveloper)
	_ = prepo.AddMember(context.Background(), 1, 3, domainprojects.RoleReader)
	prepo.Users["dev"] = 2
	prepo.Users["reader"] = 3

	repos := newFakeRepos()
	svc := NewReposService(repos, newFakeGit(), ps)
	repo, err := svc.Create(context.Background(), "demo", 1, "app", "main")
	if err != nil {
		t.Fatal(err)
	}

	// Developer inherited write.
	if _, err := svc.RequireRepoAccess(context.Background(), "demo", "app", 2, true); err != nil {
		t.Fatal(err)
	}
	// Downgrade developer to read → cannot write.
	if err := svc.SetPermission(context.Background(), "demo", "app", 1, 2, "read"); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.RequireRepoAccess(context.Background(), "demo", "app", 2, true); err != domain.ErrForbidden {
		t.Fatal(err)
	}
	if _, err := svc.RequireRepoAccess(context.Background(), "demo", "app", 2, false); err != nil {
		t.Fatal(err)
	}
	level, _, err := svc.EffectiveRepoAccess(context.Background(), "demo", "app", 2)
	if err != nil || level != domainrepos.LevelRead {
		t.Fatal(level, err)
	}

	// Upgrade reader to write.
	if err := svc.SetPermissionByUsername(context.Background(), "demo", "app", 1, "reader", "write"); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.RequireRepoAccess(context.Background(), "demo", "app", 3, true); err != nil {
		t.Fatal(err)
	}

	all, err := svc.ListAllPermissions(context.Background(), "demo", 1)
	if err != nil || len(all) < 2 {
		t.Fatal(err, all)
	}
	_ = repo
	listed, err := svc.ListPermissions(context.Background(), "demo", "app", 1)
	if err != nil || len(listed) < 1 {
		t.Fatal(err, listed)
	}
	if err := svc.DeletePermission(context.Background(), "demo", "app", 1, 2); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.RequireRepoAccess(context.Background(), "demo", "app", 2, true); err != nil {
		t.Fatal("restored inherit", err)
	}

	if _, err := svc.ListPermissions(context.Background(), "demo", "missing", 1); err != domain.ErrNotFound {
		t.Fatal(err)
	}
	if err := svc.SetPermission(context.Background(), "demo", "app", 2, 3, "read"); err != domain.ErrForbidden {
		t.Fatal(err)
	}
	if err := svc.SetPermission(context.Background(), "demo", "app", 1, 2, "nope"); err == nil {
		t.Fatal("expected invalid level")
	}
	if err := svc.SetPermission(context.Background(), "demo", "app", 1, 99, "read"); err != domain.ErrNotFound {
		t.Fatal(err)
	}
	if err := svc.DeletePermission(context.Background(), "demo", "app", 2, 3); err != domain.ErrForbidden {
		t.Fatal(err)
	}
	if err := svc.SetPermissionByUsername(context.Background(), "demo", "app", 1, "  ", "read"); err != domain.ErrInvalidInput {
		t.Fatal(err)
	}
	if err := svc.SetPermissionByUsername(context.Background(), "demo", "app", 1, "ghost", "read"); err != domain.ErrNotFound {
		t.Fatal(err)
	}
}
