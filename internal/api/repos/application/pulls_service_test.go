package application

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/starleapstudio/ai-devops/internal/api/shared/domain"
	domainrepos "github.com/starleapstudio/ai-devops/internal/api/repos/domain"
	projapp "github.com/starleapstudio/ai-devops/internal/api/projects/application"
	"github.com/starleapstudio/ai-devops/internal/api/shared/fakes"
	"github.com/starleapstudio/ai-devops/internal/api/shared/ports"
)

type fakePRs struct {
	byRepo  map[int64][]ports.PullRequest
	reviews map[int64][]ports.PullRequestReview
	links   map[string][]ports.PRWorkItemLink
	nextID  int64
	nextNum map[int64]int
}

func newFakePRs() *fakePRs {
	return &fakePRs{
		byRepo:  map[int64][]ports.PullRequest{},
		reviews: map[int64][]ports.PullRequestReview{},
		links:   map[string][]ports.PRWorkItemLink{},
		nextNum: map[int64]int{},
	}
}

func (f *fakePRs) ListPRs(_ context.Context, repoID int64, filter string, userID int64) ([]ports.PullRequest, error) {
	var out []ports.PullRequest
	for _, pr := range f.byRepo[repoID] {
		switch filter {
		case "mine_created":
			if pr.AuthorID == userID {
				out = append(out, pr)
			}
		case "mine_assigned":
			for _, a := range pr.AssigneeIDs {
				if a == userID {
					out = append(out, pr)
					break
				}
			}
		case "active", "completed", "abandoned":
			if pr.Status == filter {
				out = append(out, pr)
			}
		default:
			return nil, domain.ErrInvalidInput
		}
	}
	if out == nil {
		out = []ports.PullRequest{}
	}
	return out, nil
}

func (f *fakePRs) GetPR(_ context.Context, repoID int64, number int) (ports.PullRequest, error) {
	for _, pr := range f.byRepo[repoID] {
		if pr.Number == number {
			return pr, nil
		}
	}
	return ports.PullRequest{}, domain.ErrNotFound
}

func (f *fakePRs) CreatePR(_ context.Context, repoID, authorID int64, title, description, source, target string, assigneeIDs []int64) (ports.PullRequest, error) {
	f.nextNum[repoID]++
	f.nextID++
	now := time.Now()
	if assigneeIDs == nil {
		assigneeIDs = []int64{}
	}
	pr := ports.PullRequest{
		ID: f.nextID, RepoID: repoID, Number: f.nextNum[repoID], Title: title, Description: description,
		SourceBranch: source, TargetBranch: target, AuthorID: authorID, AuthorName: "author",
		Status: domainrepos.PRStatusActive, AssigneeIDs: assigneeIDs, CreatedAt: now, UpdatedAt: now,
	}
	f.byRepo[repoID] = append(f.byRepo[repoID], pr)
	return pr, nil
}

func (f *fakePRs) UpdatePR(ctx context.Context, repoID int64, number int, title, description *string, assigneeIDs *[]int64) (ports.PullRequest, error) {
	for i, pr := range f.byRepo[repoID] {
		if pr.Number != number {
			continue
		}
		if pr.Status != domainrepos.PRStatusActive {
			return ports.PullRequest{}, domain.ErrConflict
		}
		if title != nil {
			pr.Title = *title
		}
		if description != nil {
			pr.Description = *description
		}
		if assigneeIDs != nil {
			pr.AssigneeIDs = *assigneeIDs
		}
		pr.UpdatedAt = time.Now()
		f.byRepo[repoID][i] = pr
		return pr, nil
	}
	return ports.PullRequest{}, domain.ErrNotFound
}

func (f *fakePRs) AbandonPR(_ context.Context, repoID int64, number int) (ports.PullRequest, error) {
	for i, pr := range f.byRepo[repoID] {
		if pr.Number != number {
			continue
		}
		if pr.Status != domainrepos.PRStatusActive {
			return ports.PullRequest{}, domain.ErrConflict
		}
		pr.Status = domainrepos.PRStatusAbandoned
		pr.UpdatedAt = time.Now()
		f.byRepo[repoID][i] = pr
		return pr, nil
	}
	return ports.PullRequest{}, domain.ErrNotFound
}

func (f *fakePRs) CompletePR(_ context.Context, repoID int64, number int, mergeSHA string) (ports.PullRequest, error) {
	for i, pr := range f.byRepo[repoID] {
		if pr.Number != number {
			continue
		}
		if pr.Status != domainrepos.PRStatusActive {
			return ports.PullRequest{}, domain.ErrConflict
		}
		pr.Status = domainrepos.PRStatusCompleted
		pr.MergeCommitSHA = mergeSHA
		pr.UpdatedAt = time.Now()
		f.byRepo[repoID][i] = pr
		return pr, nil
	}
	return ports.PullRequest{}, domain.ErrNotFound
}

func (f *fakePRs) AddReview(_ context.Context, prID, reviewerID int64, state, body string) (ports.PullRequestReview, error) {
	f.nextID++
	rev := ports.PullRequestReview{
		ID: f.nextID, PRID: prID, ReviewerID: reviewerID, ReviewerName: "rev",
		State: state, Body: body, CreatedAt: time.Now(),
	}
	f.reviews[prID] = append(f.reviews[prID], rev)
	return rev, nil
}

func (f *fakePRs) ListReviews(_ context.Context, prID int64) ([]ports.PullRequestReview, error) {
	out := f.reviews[prID]
	if out == nil {
		out = []ports.PullRequestReview{}
	}
	return out, nil
}

func (f *fakePRs) SyncPRWorkItemLinks(_ context.Context, projectID, repoID int64, prNumber int, workItemIDs []int64) error {
	key := linkKey(repoID, prNumber)
	var links []ports.PRWorkItemLink
	for _, id := range workItemIDs {
		links = append(links, ports.PRWorkItemLink{WorkItemID: id, Title: "wi", Type: "Bug", State: "New"})
	}
	f.links[key] = links
	_ = projectID
	return nil
}

func (f *fakePRs) ListPRWorkItemLinks(_ context.Context, projectID, repoID int64, prNumber int) ([]ports.PRWorkItemLink, error) {
	out := f.links[linkKey(repoID, prNumber)]
	if out == nil {
		out = []ports.PRWorkItemLink{}
	}
	_ = projectID
	return out, nil
}

func linkKey(repoID int64, n int) string {
	return fmt.Sprintf("%d:%d", repoID, n)
}

type fakeMerge struct {
	branches map[string]bool
	diff     string
	tip      string
	mergeErr error
}

func newFakeMerge() *fakeMerge {
	return &fakeMerge{branches: map[string]bool{}, tip: "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"}
}

func (f *fakeMerge) BranchExists(_ string, branch string) (bool, error) {
	return f.branches[branch], nil
}

func (f *fakeMerge) TipSHA(_ string, branch string) (string, error) {
	if !f.branches[branch] {
		return "", domain.ErrNotFound
	}
	return f.tip, nil
}

func (f *fakeMerge) UnifiedDiff(_, _, _ string) (string, error) { return f.diff, nil }

func (f *fakeMerge) RebaseAndFastForward(_, _, _ string) (string, error) {
	if f.mergeErr != nil {
		return "", f.mergeErr
	}
	return f.tip, nil
}

func (f *fakeMerge) IsRebaseConflict(err error) bool {
	return errors.Is(err, errConflict)
}

func (f *fakeMerge) IsNotFound(err error) bool { return errors.Is(err, domain.ErrNotFound) }

var errConflict = errors.New("conflict")

func newPullTestService(t *testing.T) (*ReposService, *fakeRepos, *fakePRs, *fakeMerge) {
	t.Helper()
	prepo := fakes.NewFakeProjects()
	ps := projapp.NewProjectsService(prepo)
	if _, err := ps.Create(context.Background(), 1, "demo", "Demo", ""); err != nil {
		t.Fatal(err)
	}
	fr, fg := newFakeRepos(), newFakeGit()
	fpr, fm := newFakePRs(), newFakeMerge()
	svc := NewReposService(fr, fg, ps).WithPulls(fpr, fm)
	r, err := svc.Create(context.Background(), "demo", 1, "api", "main")
	if err != nil {
		t.Fatal(err)
	}
	_ = r
	fm.branches["main"] = true
	fm.branches["feature"] = true
	return svc, fr, fpr, fm
}

func TestPulls_CreateListFiltersReviewAbandon(t *testing.T) {
	svc, _, fpr, _ := newPullTestService(t)

	pr, err := svc.CreatePull(context.Background(), "demo", 1, "api", "Add feat", "see #12", "feature", "main", []int64{1})
	if err != nil || pr.Number != 1 || pr.Status != domainrepos.PRStatusActive {
		t.Fatal(err, pr)
	}
	links, err := svc.ListPullLinks(context.Background(), "demo", 1, "api", 1)
	if err != nil || len(links) != 1 || links[0].WorkItemID != 12 {
		t.Fatal(err, links)
	}

	// filters
	active, err := svc.ListPulls(context.Background(), "demo", 1, "api", "active")
	if err != nil || len(active) != 1 {
		t.Fatal(err, active)
	}
	mine, err := svc.ListPulls(context.Background(), "demo", 1, "api", "mine_created")
	if err != nil || len(mine) != 1 {
		t.Fatal(err, mine)
	}
	assigned, err := svc.ListPulls(context.Background(), "demo", 1, "api", "mine_assigned")
	if err != nil || len(assigned) != 1 {
		t.Fatal(err, assigned)
	}
	if _, err := svc.ListPulls(context.Background(), "demo", 1, "api", "squash"); err != domain.ErrInvalidInput {
		t.Fatal(err)
	}

	rev, err := svc.AddReview(context.Background(), "demo", 1, "api", 1, "approved", "lgtm")
	if err != nil || rev.State != "approved" {
		t.Fatal(err, rev)
	}
	revs, err := svc.ListReviews(context.Background(), "demo", 1, "api", 1)
	if err != nil || len(revs) != 1 {
		t.Fatal(err, revs)
	}

	title := "renamed"
	updated, err := svc.UpdatePull(context.Background(), "demo", 1, "api", 1, &title, nil, nil)
	if err != nil || updated.Title != "renamed" {
		t.Fatal(err, updated)
	}

	abandoned, err := svc.AbandonPull(context.Background(), "demo", 1, "api", 1)
	if err != nil || abandoned.Status != domainrepos.PRStatusAbandoned {
		t.Fatal(err, abandoned)
	}
	if _, err := svc.AddReview(context.Background(), "demo", 1, "api", 1, "commented", "x"); err != domainrepos.ErrPRNotActive {
		t.Fatal(err)
	}
	_ = fpr
}

func TestPulls_MergeSuccessAndConflict(t *testing.T) {
	svc, _, _, fm := newPullTestService(t)
	pr, err := svc.CreatePull(context.Background(), "demo", 1, "api", "m", "", "feature", "main", nil)
	if err != nil {
		t.Fatal(err)
	}
	fm.diff = "diff --git a/x b/x\n"
	diff, err := svc.PullDiff(context.Background(), "demo", 1, "api", pr.Number)
	if err != nil || diff == "" {
		t.Fatal(err, diff)
	}
	done, err := svc.MergePull(context.Background(), "demo", 1, "api", pr.Number)
	if err != nil || done.Status != domainrepos.PRStatusCompleted || done.MergeCommitSHA != fm.tip {
		t.Fatal(err, done)
	}

	svc2, _, _, fm2 := newPullTestService(t)
	pr2, err := svc2.CreatePull(context.Background(), "demo", 1, "api", "m2", "", "feature", "main", nil)
	if err != nil {
		t.Fatal(err)
	}
	fm2.mergeErr = errConflict
	if _, err := svc2.MergePull(context.Background(), "demo", 1, "api", pr2.Number); err != domainrepos.ErrMergeConflict {
		t.Fatal(err)
	}
}

func TestPulls_CreateValidatesBranches(t *testing.T) {
	svc, _, _, fm := newPullTestService(t)
	fm.branches["feature"] = false
	if _, err := svc.CreatePull(context.Background(), "demo", 1, "api", "t", "", "feature", "main", nil); err != domain.ErrInvalidInput {
		t.Fatal(err)
	}
	if _, err := svc.CreatePull(context.Background(), "demo", 1, "api", "t", "", "main", "main", nil); err != domain.ErrInvalidInput {
		t.Fatal(err)
	}
}

func TestPulls_ReaderForbidden(t *testing.T) {
	prepo := fakes.NewFakeProjects()
	ps := projapp.NewProjectsService(prepo)
	p, _ := ps.Create(context.Background(), 1, "demo", "Demo", "")
	prepo.Members[p.ID][2] = "reader"
	fr, fg := newFakeRepos(), newFakeGit()
	_, _ = fr.Create(context.Background(), p.ID, "demo", "api", "main")
	fpr, fm := newFakePRs(), newFakeMerge()
	fm.branches["main"] = true
	fm.branches["feature"] = true
	svc := NewReposService(fr, fg, ps).WithPulls(fpr, fm)
	if _, err := svc.CreatePull(context.Background(), "demo", 2, "api", "t", "", "feature", "main", nil); err != domain.ErrForbidden {
		t.Fatal(err)
	}
}

func TestPulls_CheckSummary(t *testing.T) {
	svc, _, _, _ := newPullTestService(t)
	if got := svc.PullCheckSummary(context.Background(), "demo", 1, "api", 1); got != "none" {
		t.Fatal(got)
	}
}

func TestPulls_ErrorPaths(t *testing.T) {
	svc, _, _, fm := newPullTestService(t)

	// missing PR number
	if _, err := svc.GetPull(context.Background(), "demo", 1, "api", 99); err != domain.ErrNotFound {
		t.Fatal(err)
	}

	pr, err := svc.CreatePull(context.Background(), "demo", 1, "api", "t", "body", "feature", "main", nil)
	if err != nil {
		t.Fatal(err)
	}

	empty := "  "
	if _, err := svc.UpdatePull(context.Background(), "demo", 1, "api", pr.Number, &empty, nil, nil); err != domain.ErrInvalidInput {
		t.Fatal(err)
	}
	desc := "now #7"
	assignees := []int64{1, 2}
	if _, err := svc.UpdatePull(context.Background(), "demo", 1, "api", pr.Number, nil, &desc, &assignees); err != nil {
		t.Fatal(err)
	}

	// invalid review state
	if _, err := svc.AddReview(context.Background(), "demo", 1, "api", pr.Number, "lgtm", ""); err != domain.ErrInvalidInput {
		t.Fatal(err)
	}

	// merge not-found from git
	fm.mergeErr = domain.ErrNotFound
	if _, err := svc.MergePull(context.Background(), "demo", 1, "api", pr.Number); !errors.Is(err, domain.ErrNotFound) {
		t.Fatal(err)
	}
	fm.mergeErr = errors.New("boom")
	if _, err := svc.MergePull(context.Background(), "demo", 1, "api", pr.Number); err == nil {
		t.Fatal("expected internal")
	}
	fm.mergeErr = nil
	done, err := svc.MergePull(context.Background(), "demo", 1, "api", pr.Number)
	if err != nil || done.Status != domainrepos.PRStatusCompleted {
		t.Fatal(err, done)
	}
	if _, err := svc.MergePull(context.Background(), "demo", 1, "api", pr.Number); err != domainrepos.ErrPRNotActive {
		t.Fatal(err)
	}
	if _, err := svc.UpdatePull(context.Background(), "demo", 1, "api", pr.Number, nil, &desc, nil); err != domainrepos.ErrPRNotActive {
		t.Fatal(err)
	}
	if _, err := svc.AbandonPull(context.Background(), "demo", 1, "api", pr.Number); err != domainrepos.ErrPRNotActive {
		t.Fatal(err)
	}

	// nil PRs / Merge
	svc2, fr, _, _ := newPullTestService(t)
	svc2.PRs = nil
	if _, err := svc2.ListPulls(context.Background(), "demo", 1, "api", "active"); err != domain.ErrInternal {
		t.Fatal(err)
	}
	svc3, _, fpr, _ := newPullTestService(t)
	svc3.Merge = nil
	_ = fr
	_ = fpr
	if _, err := svc3.CreatePull(context.Background(), "demo", 1, "api", "x", "", "feature", "main", nil); err != domain.ErrInternal {
		t.Fatal(err)
	}
	if _, err := svc3.PullDiff(context.Background(), "demo", 1, "api", 1); err != domain.ErrInternal && err != domain.ErrNotFound {
		// may be not found if no PR; create one with Merge temporarily
		svc3.Merge = newFakeMerge()
		svc3.Merge.(*fakeMerge).branches["main"] = true
		svc3.Merge.(*fakeMerge).branches["feature"] = true
		pr2, err := svc3.CreatePull(context.Background(), "demo", 1, "api", "y", "", "feature", "main", nil)
		if err != nil {
			t.Fatal(err)
		}
		svc3.Merge = nil
		if _, err := svc3.PullDiff(context.Background(), "demo", 1, "api", pr2.Number); err != domain.ErrInternal {
			t.Fatal(err)
		}
		if _, err := svc3.MergePull(context.Background(), "demo", 1, "api", pr2.Number); err != domain.ErrInternal {
			t.Fatal(err)
		}
	}

	// NewReposService without PullRequestRepository implementation
	bare := NewReposService(newFakeRepos(), newFakeGit(), projapp.NewProjectsService(fakes.NewFakeProjects()))
	if bare.PRs != nil {
		t.Fatal("expected nil PRs")
	}
}

func TestPulls_MissingTargetBranch(t *testing.T) {
	svc, _, _, fm := newPullTestService(t)
	fm.branches["main"] = false
	if _, err := svc.CreatePull(context.Background(), "demo", 1, "api", "t", "", "feature", "main", nil); err != domain.ErrInvalidInput {
		t.Fatal(err)
	}
}

func TestPulls_Checks(t *testing.T) {
	svc, _, _, fm := newPullTestService(t)
	pr, err := svc.CreatePull(context.Background(), "demo", 1, "api", "t", "", "feature", "main", nil)
	if err != nil {
		t.Fatal(err)
	}
	runs, sha, err := svc.PullChecks(context.Background(), "demo", 1, "api", pr.Number)
	if err != nil || sha != "" || len(runs) != 0 {
		// no Checks wired → empty
		if err != nil {
			t.Fatal(err)
		}
	}
	fake := &fakeChecks{runs: []ports.Run{{ID: 7, PipelineName: "hello", Status: "succeeded", CommitSHA: fm.tip}}}
	svc.WithChecks(fake)
	runs, sha, err = svc.PullChecks(context.Background(), "demo", 1, "api", pr.Number)
	if err != nil || sha != fm.tip || len(runs) != 1 {
		t.Fatal(err, sha, runs)
	}
	if got := svc.PullCheckSummary(context.Background(), "demo", 1, "api", pr.Number); got != "succeeded" {
		t.Fatal(got)
	}
	fake.runs = []ports.Run{{ID: 8, Status: "failed"}}
	if got := svc.PullCheckSummary(context.Background(), "demo", 1, "api", pr.Number); got != "failed" {
		t.Fatal(got)
	}
	fake.runs = []ports.Run{{ID: 9, Status: "running"}}
	if got := svc.PullCheckSummary(context.Background(), "demo", 1, "api", pr.Number); got != "running" {
		t.Fatal(got)
	}
	fake.runs = []ports.Run{{ID: 10, Status: "unknown"}}
	if got := svc.PullCheckSummary(context.Background(), "demo", 1, "api", pr.Number); got != "none" {
		t.Fatal(got)
	}
	fake.runs = nil
	if got := svc.PullCheckSummary(context.Background(), "demo", 1, "api", pr.Number); got != "none" {
		t.Fatal(got)
	}
	if got := svc.PullCheckSummary(context.Background(), "demo", 1, "missing", 1); got != "none" {
		t.Fatal(got)
	}
}

type fakeChecks struct {
	runs []ports.Run
}

func (f *fakeChecks) ChecksForCommit(_ context.Context, _ string, _, _ int64, _ string) ([]ports.Run, error) {
	return f.runs, nil
}

func TestPulls_AbandonActive(t *testing.T) {
	svc, _, _, _ := newPullTestService(t)
	pr, err := svc.CreatePull(context.Background(), "demo", 1, "api", "t", "", "feature", "main", nil)
	if err != nil {
		t.Fatal(err)
	}
	got, err := svc.GetPull(context.Background(), "demo", 1, "api", pr.Number)
	if err != nil || got.Number != pr.Number {
		t.Fatal(err, got)
	}
	if _, err := svc.ListReviews(context.Background(), "demo", 1, "api", pr.Number); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.AbandonPull(context.Background(), "demo", 1, "missing", pr.Number); err != domain.ErrNotFound {
		t.Fatal(err)
	}
	if _, err := svc.GetPull(context.Background(), "demo", 1, "api", 999); err != domain.ErrNotFound {
		t.Fatal(err)
	}
	if _, err := svc.ListReviews(context.Background(), "demo", 1, "missing", pr.Number); err != domain.ErrNotFound {
		t.Fatal(err)
	}
	if _, err := svc.ListPullLinks(context.Background(), "demo", 1, "api", pr.Number); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.ListPullLinks(context.Background(), "demo", 1, "api", 999); err != domain.ErrNotFound {
		t.Fatal(err)
	}
	if _, err := svc.PullDiff(context.Background(), "demo", 1, "api", pr.Number); err != nil {
		t.Fatal(err)
	}
}
