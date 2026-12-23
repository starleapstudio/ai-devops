package application

import (
	"context"
	"errors"
	"fmt"
	"testing"

	projapp "github.com/starleapstudio/ai-devops/internal/api/projects/application"
	"github.com/starleapstudio/ai-devops/internal/api/shared/domain"
	"github.com/starleapstudio/ai-devops/internal/api/shared/fakes"
	"github.com/starleapstudio/ai-devops/internal/api/shared/ports"
)

type fakeRepos struct {
	repos  map[string]ports.Repository // key: projectKey/name
	perms       map[string]string // key: repoID/userID → level
	commitLinks map[string][]int64
	next        int64
	absCfg      string
}

func newFakeRepos() *fakeRepos {
	return &fakeRepos{repos: map[string]ports.Repository{}, perms: map[string]string{}}
}

func (f *fakeRepos) List(_ context.Context, projectID int64, projectKey string) ([]ports.Repository, error) {
	var out []ports.Repository
	for _, r := range f.repos {
		if r.ProjectID == projectID {
			out = append(out, r)
		}
	}
	return out, nil
}

func (f *fakeRepos) GetByName(_ context.Context, projectID int64, projectKey, name string) (ports.Repository, error) {
	r, ok := f.repos[projectKey+"/"+name]
	if !ok || r.ProjectID != projectID {
		return ports.Repository{}, domain.ErrNotFound
	}
	return r, nil
}

func (f *fakeRepos) GetByProjectKeyAndName(_ context.Context, projectKey, name string) (ports.Repository, error) {
	r, ok := f.repos[projectKey+"/"+name]
	if !ok {
		return ports.Repository{}, domain.ErrNotFound
	}
	return r, nil
}

func (f *fakeRepos) Create(_ context.Context, projectID int64, projectKey, name, defaultBranch string) (ports.Repository, error) {
	key := projectKey + "/" + name
	if _, ok := f.repos[key]; ok {
		return ports.Repository{}, domain.ErrConflict
	}
	f.next++
	r := ports.Repository{ID: f.next, ProjectID: projectID, ProjectKey: projectKey, Name: name, DefaultBranch: defaultBranch, DiskPath: key + ".git", CloneURL: "http://x/git/" + key + ".git"}
	f.repos[key] = r
	return r, nil
}

func (f *fakeRepos) AbsPath(diskPath string) string { return "/srv/git/" + diskPath }

func (f *fakeRepos) GetRepoPermission(_ context.Context, repoID, userID int64) (string, bool, error) {
	lvl, ok := f.perms[permKey(repoID, userID)]
	return lvl, ok, nil
}

func (f *fakeRepos) ListRepoPermissions(_ context.Context, repoID int64) ([]ports.RepoPermission, error) {
	var out []ports.RepoPermission
	prefix := permKey(repoID, 0)[:len(permKey(repoID, 0))-1] // unused; iterate map
	_ = prefix
	for k, lvl := range f.perms {
		var rid, uid int64
		if _, err := fmt.Sscanf(k, "%d/%d", &rid, &uid); err != nil || rid != repoID {
			continue
		}
		out = append(out, ports.RepoPermission{RepoID: rid, UserID: uid, Username: "u", Level: lvl})
	}
	return out, nil
}

func (f *fakeRepos) SetRepoPermission(_ context.Context, repoID, userID int64, level string) error {
	f.perms[permKey(repoID, userID)] = level
	return nil
}

func (f *fakeRepos) DeleteRepoPermission(_ context.Context, repoID, userID int64) error {
	k := permKey(repoID, userID)
	if _, ok := f.perms[k]; !ok {
		return domain.ErrNotFound
	}
	delete(f.perms, k)
	return nil
}

func (f *fakeRepos) SyncCommitWorkItemLinks(_ context.Context, projectID, repoID int64, sha string, workItemIDs []int64) error {
	if f.commitLinks == nil {
		f.commitLinks = map[string][]int64{}
	}
	f.commitLinks[fmt.Sprintf("%d:%s", repoID, sha)] = append([]int64{}, workItemIDs...)
	return nil
}

func permKey(repoID, userID int64) string {
	return fmt.Sprintf("%d/%d", repoID, userID)
}

type fakeGit struct {
	trees     map[string][]ports.TreeEntry
	blobs     map[string]ports.BlobResult
	commits   map[string][]ports.CommitInfo
	branches  map[string][]ports.BranchInfo
	bySHA     map[string]ports.CommitInfo
	diffs     map[string]string
	notFoundF bool
}

func newFakeGit() *fakeGit {
	return &fakeGit{
		trees:    map[string][]ports.TreeEntry{},
		blobs:    map[string]ports.BlobResult{},
		commits:  map[string][]ports.CommitInfo{},
		branches: map[string][]ports.BranchInfo{},
		bySHA:    map[string]ports.CommitInfo{},
		diffs:    map[string]string{},
	}
}

func (f *fakeGit) ListTree(absPath, ref, dirPath string) ([]ports.TreeEntry, error) {
	t, ok := f.trees[absPath+ref+dirPath]
	if !ok {
		return nil, errors.New("not found: " + dirPath)
	}
	return t, nil
}

func (f *fakeGit) ReadBlob(absPath, ref, filePath string) (ports.BlobResult, error) {
	b, ok := f.blobs[absPath+ref+filePath]
	if !ok {
		return ports.BlobResult{}, errors.New("not found: " + filePath)
	}
	return b, nil
}

func (f *fakeGit) ListCommits(absPath, ref string, limit int) ([]ports.CommitInfo, error) {
	return f.commits[absPath+ref], nil
}

func (f *fakeGit) ListBranches(absPath string) ([]ports.BranchInfo, error) {
	return f.branches[absPath], nil
}

func (f *fakeGit) GetCommit(absPath, sha string) (ports.CommitInfo, error) {
	for _, items := range f.commits {
		for _, c := range items {
			if c.SHA == sha {
				return c, nil
			}
		}
	}
	if c, ok := f.bySHA[sha]; ok {
		return c, nil
	}
	return ports.CommitInfo{}, errors.New("not found: " + sha)
}

func (f *fakeGit) CommitDiff(absPath, sha string) (string, error) {
	if d, ok := f.diffs[sha]; ok {
		return d, nil
	}
	if _, err := f.GetCommit(absPath, sha); err != nil {
		return "", err
	}
	return "diff --git a/x b/x\n", nil
}

func (f *fakeGit) NotFound(err error) bool { return err != nil && err.Error()[:9] == "not found" }

func newRepoTestService(t *testing.T) (*ReposService, *fakeRepos, *fakeGit) {
	t.Helper()
	prepo := fakes.NewFakeProjects()
	ps := projapp.NewProjectsService(prepo)
	if _, err := ps.Create(context.Background(), 1, "demo", "Demo", ""); err != nil {
		t.Fatal(err)
	}
	fr, fg := newFakeRepos(), newFakeGit()
	return NewReposService(fr, fg, ps), fr, fg
}

func TestReposService_CRUD(t *testing.T) {
	svc, fr, _ := newRepoTestService(t)

	r, err := svc.Create(context.Background(), "demo", 1, "api", "main")
	if err != nil || r.Name != "api" {
		t.Fatal(err, r)
	}
	list, err := svc.List(context.Background(), "demo", 1)
	if err != nil || len(list) != 1 {
		t.Fatal(err, list)
	}
	got, err := svc.GetByName(context.Background(), "demo", 1, "api")
	if err != nil || got.ID != r.ID {
		t.Fatal(err, got)
	}
	byKey, err := svc.GetByProjectKeyAndName(context.Background(), "demo", "api")
	if err != nil || byKey.ID != r.ID {
		t.Fatal(err, byKey)
	}
	if _, err := svc.Create(context.Background(), "demo", 1, "api", "main"); err != domain.ErrConflict {
		t.Fatal(err)
	}
	if _, err := svc.Create(context.Background(), "demo", 1, "  ", "main"); err != domain.ErrInvalidInput {
		t.Fatal(err)
	}
	_ = fr
}

func TestReposService_Browsing(t *testing.T) {
	svc, fr, fg := newRepoTestService(t)

	r, err := svc.Create(context.Background(), "demo", 1, "api", "main")
	if err != nil {
		t.Fatal(err)
	}
	abs := fr.AbsPath(r.DiskPath)
	fg.trees[abs+"main"] = []ports.TreeEntry{{Name: "a.go", Type: "blob"}}
	fg.blobs[abs+"maina.go"] = ports.BlobResult{Content: "hello"}
	fg.commits[abs+"main"] = []ports.CommitInfo{{SHA: "abc1234", Message: "init"}}
	fg.branches[abs] = []ports.BranchInfo{{Name: "main"}}

	// default ref resolution: empty ref -> repo default branch
	entries, ref, err := svc.Tree(context.Background(), "demo", 1, "api", "", "")
	if err != nil || ref != "main" || len(entries) != 1 {
		t.Fatal(err, ref, entries)
	}
	blob, ref, err := svc.Blob(context.Background(), "demo", 1, "api", "", "a.go")
	if err != nil || ref != "main" || blob.Content != "hello" {
		t.Fatal(err, ref, blob)
	}
	commits, ref, err := svc.Commits(context.Background(), "demo", 1, "api", "", 10)
	if err != nil || ref != "main" || len(commits) != 1 {
		t.Fatal(err, ref, commits)
	}
	brs, err := svc.Branches(context.Background(), "demo", 1, "api")
	if err != nil || len(brs) != 1 {
		t.Fatal(err, brs)
	}

	// missing path maps to ErrNotFound (404)
	if _, _, err := svc.Tree(context.Background(), "demo", 1, "api", "main", "missing/"); !errors.Is(err, domain.ErrNotFound) {
		t.Fatal(err)
	}
	if _, _, err := svc.Blob(context.Background(), "demo", 1, "api", "main", "missing.go"); !errors.Is(err, domain.ErrNotFound) {
		t.Fatal(err)
	}
}

func TestReposService_AuthErrors(t *testing.T) {
	svc, _, _ := newRepoTestService(t)
	if _, err := svc.List(context.Background(), "missing", 1); err != domain.ErrNotFound {
		t.Fatal(err)
	}
	if _, err := svc.Create(context.Background(), "missing", 1, "x", "main"); err != domain.ErrNotFound {
		t.Fatal(err)
	}
	if _, err := svc.GetByName(context.Background(), "missing", 1, "x"); err != domain.ErrNotFound {
		t.Fatal(err)
	}
	// reader cannot create
	prepo := fakes.NewFakeProjects()
	ps := projapp.NewProjectsService(prepo)
	p, _ := ps.Create(context.Background(), 1, "demo", "Demo", "")
	prepo.Members[p.ID][2] = "reader"
	svc2 := NewReposService(newFakeRepos(), newFakeGit(), ps)
	if _, err := svc2.Create(context.Background(), "demo", 2, "x", "main"); err != domain.ErrForbidden {
		t.Fatal(err)
	}
	if _, _, err := svc2.Tree(context.Background(), "missing", 2, "x", "", ""); err != domain.ErrNotFound {
		t.Fatal(err)
	}
}

func TestReposService_CommitDetailAndLinks(t *testing.T) {
	svc, fr, fg := newRepoTestService(t)
	r, err := svc.Create(context.Background(), "demo", 1, "api", "main")
	if err != nil {
		t.Fatal(err)
	}
	abs := fr.AbsPath(r.DiskPath)
	sha := "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	fg.bySHA[sha] = ports.CommitInfo{SHA: sha, Message: "fix #9"}
	fg.diffs[sha] = "diff --git a/a b/a\n"
	fg.commits[abs+sha] = []ports.CommitInfo{{SHA: sha, Message: "fix #9"}}

	got, err := svc.GetCommit(context.Background(), "demo", 1, "api", sha)
	if err != nil || got.SHA != sha {
		t.Fatal(err, got)
	}
	diff, info, err := svc.CommitDiff(context.Background(), "demo", 1, "api", sha)
	if err != nil || info.SHA != sha || diff == "" {
		t.Fatal(err, diff, info)
	}
	if _, err := svc.GetCommit(context.Background(), "demo", 1, "api", "missing"); !errors.Is(err, domain.ErrNotFound) {
		t.Fatal(err)
	}
	if err := svc.HandlePushedCommits(context.Background(), "demo", "api", map[string]string{"main": sha}); err != nil {
		t.Fatal(err)
	}
	if ids := fr.commitLinks[fmt.Sprintf("%d:%s", r.ID, sha)]; len(ids) != 1 || ids[0] != 9 {
		t.Fatal(fr.commitLinks)
	}
	if err := svc.HandlePushedCommits(context.Background(), "missing", "api", nil); err == nil {
		t.Fatal("expected missing repo")
	}
	if _, err := svc.GetCommit(context.Background(), "demo", 1, "missing", sha); !errors.Is(err, domain.ErrNotFound) {
		t.Fatal(err)
	}
	if _, _, err := svc.CommitDiff(context.Background(), "demo", 1, "api", "missing"); !errors.Is(err, domain.ErrNotFound) {
		t.Fatal(err)
	}
	if _, err := svc.Branches(context.Background(), "demo", 1, "missing"); !errors.Is(err, domain.ErrNotFound) {
		t.Fatal(err)
	}
	fg.branches[abs] = []ports.BranchInfo{{Name: "main", SHA: sha, IsHEAD: true}}
	br, err := svc.Branches(context.Background(), "demo", 1, "api")
	if err != nil || len(br) != 1 {
		t.Fatal(err, br)
	}

	plain := NewReposService(newFakeRepos(), newFakeGit(), svc.Projects)
	if plain.PRs != nil {
		t.Fatal("expected nil PRs")
	}
}
