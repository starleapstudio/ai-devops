package application

import (
	"context"
	"testing"

	projapp "github.com/starleapstudio/ai-devops/internal/api/projects/application"
	domainprojects "github.com/starleapstudio/ai-devops/internal/api/projects/domain"
	"github.com/starleapstudio/ai-devops/internal/api/shared/domain"
	"github.com/starleapstudio/ai-devops/internal/api/shared/fakes"
)

func TestAuthorizeGitSSH(t *testing.T) {
	prepo := fakes.NewFakeProjects()
	ps := projapp.NewProjectsService(prepo)
	_, _ = ps.Create(context.Background(), 1, "demo", "Demo", "")
	_ = prepo.AddMember(context.Background(), 1, 2, domainprojects.RoleDeveloper)
	_ = prepo.AddMember(context.Background(), 1, 3, domainprojects.RoleReader)

	repos := newFakeRepos()
	svc := NewReposService(repos, newFakeGit(), ps)
	repo, err := svc.Create(context.Background(), "demo", 1, "app", "main")
	if err != nil {
		t.Fatal(err)
	}

	abs, err := svc.AuthorizeGitSSH(context.Background(), 2, "demo", "app", false)
	if err != nil || abs != repos.AbsPath(repo.DiskPath) {
		t.Fatal(err, abs)
	}
	if _, err := svc.AuthorizeGitSSH(context.Background(), 2, "demo", "app", true); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.AuthorizeGitSSH(context.Background(), 3, "demo", "app", false); err != nil {
		t.Fatal("reader clone", err)
	}
	if _, err := svc.AuthorizeGitSSH(context.Background(), 3, "demo", "app", true); err != domain.ErrForbidden {
		t.Fatal("reader push", err)
	}
	if _, err := svc.AuthorizeGitSSH(context.Background(), 99, "demo", "app", false); err == nil {
		t.Fatal("stranger")
	}

	if err := svc.SetPermission(context.Background(), "demo", "app", 1, 2, "read"); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.AuthorizeGitSSH(context.Background(), 2, "demo", "app", true); err != domain.ErrForbidden {
		t.Fatal("override read blocks push", err)
	}
	if _, err := svc.AuthorizeGitSSH(context.Background(), 2, "demo", "app", false); err != nil {
		t.Fatal(err)
	}
}
