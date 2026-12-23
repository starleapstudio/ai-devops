package application

import (
	"context"
	"strings"

	domainboards "github.com/starleapstudio/ai-devops/internal/api/boards/domain"
	"github.com/starleapstudio/ai-devops/internal/api/shared/domain"
	domainrepos "github.com/starleapstudio/ai-devops/internal/api/repos/domain"
	interfaces "github.com/starleapstudio/ai-devops/internal/api/shared/ports"
)

// Pull lifecycle methods live on ReposService (create / review / abandon / rebase+FF merge).

func (s *ReposService) requirePRs() error {
	if s.PRs == nil {
		return domain.ErrInternal
	}
	return nil
}

func (s *ReposService) ListPulls(ctx context.Context, projectKey string, userID int64, repoName, filter string) ([]interfaces.PullRequest, error) {
	if err := s.requirePRs(); err != nil {
		return nil, err
	}
	filter, err := domainrepos.NormalizePRFilter(filter)
	if err != nil {
		return nil, err
	}
	repo, err := s.GetByName(ctx, projectKey, userID, repoName)
	if err != nil {
		return nil, err
	}
	return s.PRs.ListPRs(ctx, repo.ID, filter, userID)
}

func (s *ReposService) GetPull(ctx context.Context, projectKey string, userID int64, repoName string, number int) (interfaces.PullRequest, error) {
	if err := s.requirePRs(); err != nil {
		return interfaces.PullRequest{}, err
	}
	repo, err := s.GetByName(ctx, projectKey, userID, repoName)
	if err != nil {
		return interfaces.PullRequest{}, err
	}
	return s.PRs.GetPR(ctx, repo.ID, number)
}

func (s *ReposService) CreatePull(ctx context.Context, projectKey string, userID int64, repoName, title, description, source, target string, assigneeIDs []int64) (interfaces.PullRequest, error) {
	if err := s.requirePRs(); err != nil {
		return interfaces.PullRequest{}, err
	}
	repo, err := s.RequireRepoAccess(ctx, projectKey, repoName, userID, true)
	if err != nil {
		return interfaces.PullRequest{}, err
	}
	p, err := s.Projects.GetForUser(ctx, projectKey, userID)
	if err != nil {
		return interfaces.PullRequest{}, err
	}
	title, source, target, err = domainrepos.NormalizeCreatePR(title, source, target)
	if err != nil {
		return interfaces.PullRequest{}, err
	}
	abs := s.Repos.AbsPath(repo.DiskPath)
	if s.Merge == nil {
		return interfaces.PullRequest{}, domain.ErrInternal
	}
	ok, err := s.Merge.BranchExists(abs, source)
	if err != nil {
		return interfaces.PullRequest{}, err
	}
	if !ok {
		return interfaces.PullRequest{}, domain.ErrInvalidInput
	}
	ok, err = s.Merge.BranchExists(abs, target)
	if err != nil {
		return interfaces.PullRequest{}, err
	}
	if !ok {
		return interfaces.PullRequest{}, domain.ErrInvalidInput
	}

	pr, err := s.PRs.CreatePR(ctx, repo.ID, userID, title, description, source, target, assigneeIDs)
	if err != nil {
		return interfaces.PullRequest{}, err
	}
	_ = s.syncPRLinks(ctx, p.ID, repo.ID, pr.Number, description)
	return pr, nil
}

func (s *ReposService) UpdatePull(ctx context.Context, projectKey string, userID int64, repoName string, number int, title, description *string, assigneeIDs *[]int64) (interfaces.PullRequest, error) {
	repo, err := s.RequireRepoAccess(ctx, projectKey, repoName, userID, true)
	if err != nil {
		return interfaces.PullRequest{}, err
	}
	p, err := s.Projects.GetForUser(ctx, projectKey, userID)
	if err != nil {
		return interfaces.PullRequest{}, err
	}
	existing, err := s.PRs.GetPR(ctx, repo.ID, number)
	if err != nil {
		return interfaces.PullRequest{}, err
	}
	if existing.Status != domainrepos.PRStatusActive {
		return interfaces.PullRequest{}, domainrepos.ErrPRNotActive
	}
	if title != nil {
		t := strings.TrimSpace(*title)
		if t == "" {
			return interfaces.PullRequest{}, domain.ErrInvalidInput
		}
		title = &t
	}
	pr, err := s.PRs.UpdatePR(ctx, repo.ID, number, title, description, assigneeIDs)
	if err != nil {
		if err == domain.ErrConflict {
			return interfaces.PullRequest{}, domainrepos.ErrPRNotActive
		}
		return interfaces.PullRequest{}, err
	}
	if description != nil {
		_ = s.syncPRLinks(ctx, p.ID, repo.ID, pr.Number, *description)
	}
	return pr, nil
}

func (s *ReposService) AbandonPull(ctx context.Context, projectKey string, userID int64, repoName string, number int) (interfaces.PullRequest, error) {
	repo, err := s.RequireRepoAccess(ctx, projectKey, repoName, userID, true)
	if err != nil {
		return interfaces.PullRequest{}, err
	}
	pr, err := s.PRs.AbandonPR(ctx, repo.ID, number)
	if err != nil {
		if err == domain.ErrConflict {
			return interfaces.PullRequest{}, domainrepos.ErrPRNotActive
		}
		return interfaces.PullRequest{}, err
	}
	return pr, nil
}

func (s *ReposService) AddReview(ctx context.Context, projectKey string, userID int64, repoName string, number int, state, body string) (interfaces.PullRequestReview, error) {
	repo, err := s.RequireRepoAccess(ctx, projectKey, repoName, userID, true)
	if err != nil {
		return interfaces.PullRequestReview{}, err
	}
	state, err = domainrepos.NormalizeReviewState(state)
	if err != nil {
		return interfaces.PullRequestReview{}, err
	}
	pr, err := s.PRs.GetPR(ctx, repo.ID, number)
	if err != nil {
		return interfaces.PullRequestReview{}, err
	}
	if pr.Status != domainrepos.PRStatusActive {
		return interfaces.PullRequestReview{}, domainrepos.ErrPRNotActive
	}
	return s.PRs.AddReview(ctx, pr.ID, userID, state, body)
}

func (s *ReposService) ListReviews(ctx context.Context, projectKey string, userID int64, repoName string, number int) ([]interfaces.PullRequestReview, error) {
	pr, err := s.GetPull(ctx, projectKey, userID, repoName, number)
	if err != nil {
		return nil, err
	}
	return s.PRs.ListReviews(ctx, pr.ID)
}

func (s *ReposService) PullDiff(ctx context.Context, projectKey string, userID int64, repoName string, number int) (string, error) {
	repo, err := s.GetByName(ctx, projectKey, userID, repoName)
	if err != nil {
		return "", err
	}
	pr, err := s.PRs.GetPR(ctx, repo.ID, number)
	if err != nil {
		return "", err
	}
	if s.Merge == nil {
		return "", domain.ErrInternal
	}
	return s.Merge.UnifiedDiff(s.Repos.AbsPath(repo.DiskPath), pr.SourceBranch, pr.TargetBranch)
}

func (s *ReposService) ListPullLinks(ctx context.Context, projectKey string, userID int64, repoName string, number int) ([]interfaces.PRWorkItemLink, error) {
	p, err := s.Projects.GetForUser(ctx, projectKey, userID)
	if err != nil {
		return nil, err
	}
	repo, err := s.GetByName(ctx, projectKey, userID, repoName)
	if err != nil {
		return nil, err
	}
	if _, err := s.PRs.GetPR(ctx, repo.ID, number); err != nil {
		return nil, err
	}
	return s.PRs.ListPRWorkItemLinks(ctx, p.ID, repo.ID, number)
}

// MergePull performs rebase + fast-forward merge (frozen strategy).
func (s *ReposService) MergePull(ctx context.Context, projectKey string, userID int64, repoName string, number int) (interfaces.PullRequest, error) {
	repo, err := s.RequireRepoAccess(ctx, projectKey, repoName, userID, true)
	if err != nil {
		return interfaces.PullRequest{}, err
	}
	p, err := s.Projects.GetForUser(ctx, projectKey, userID)
	if err != nil {
		return interfaces.PullRequest{}, err
	}
	pr, err := s.PRs.GetPR(ctx, repo.ID, number)
	if err != nil {
		return interfaces.PullRequest{}, err
	}
	if pr.Status != domainrepos.PRStatusActive {
		return interfaces.PullRequest{}, domainrepos.ErrPRNotActive
	}
	if s.Merge == nil {
		return interfaces.PullRequest{}, domain.ErrInternal
	}
	abs := s.Repos.AbsPath(repo.DiskPath)
	tip, err := s.Merge.RebaseAndFastForward(abs, pr.SourceBranch, pr.TargetBranch)
	if err != nil {
		if s.Merge.IsRebaseConflict(err) {
			return interfaces.PullRequest{}, domainrepos.ErrMergeConflict
		}
		if s.Merge.IsNotFound(err) {
			return interfaces.PullRequest{}, domain.ErrNotFound.Wrap(err)
		}
		return interfaces.PullRequest{}, domain.ErrInternal.Wrap(err)
	}
	completed, err := s.PRs.CompletePR(ctx, repo.ID, number, tip)
	if err != nil {
		return interfaces.PullRequest{}, err
	}
	// Re-scan description + merge tip message is not available; re-sync description refs only.
	_ = s.syncPRLinks(ctx, p.ID, repo.ID, completed.Number, completed.Description)
	_ = s.HandlePushedCommits(ctx, projectKey, repoName, map[string]string{pr.TargetBranch: tip})
	return completed, nil
}

func (s *ReposService) syncPRLinks(ctx context.Context, projectID, repoID int64, prNumber int, text string) error {
	ids := domainboards.ParseHashIDs(text)
	return s.PRs.SyncPRWorkItemLinks(ctx, projectID, repoID, prNumber, ids)
}

// PullChecks returns pipeline runs for the PR source branch tip (simple check status).
func (s *ReposService) PullChecks(ctx context.Context, projectKey string, userID int64, repoName string, number int) ([]interfaces.Run, string, error) {
	if s.Checks == nil {
		return []interfaces.Run{}, "", nil
	}
	repo, err := s.GetByName(ctx, projectKey, userID, repoName)
	if err != nil {
		return nil, "", err
	}
	pr, err := s.PRs.GetPR(ctx, repo.ID, number)
	if err != nil {
		return nil, "", err
	}
	sha := ""
	if s.Merge != nil {
		if tip, err := s.Merge.TipSHA(s.Repos.AbsPath(repo.DiskPath), pr.SourceBranch); err == nil {
			sha = tip
		}
	}
	if sha == "" {
		return []interfaces.Run{}, "", nil
	}
	runs, err := s.Checks.ChecksForCommit(ctx, projectKey, userID, repo.ID, sha)
	return runs, sha, err
}

// PullCheckSummary returns a compact status for PR list dots: failed|running|succeeded|none.
func (s *ReposService) PullCheckSummary(ctx context.Context, projectKey string, userID int64, repoName string, number int) string {
	runs, _, err := s.PullChecks(ctx, projectKey, userID, repoName, number)
	if err != nil || len(runs) == 0 {
		return "none"
	}
	hasRunning := false
	hasFailed := false
	allOK := true
	for _, run := range runs {
		switch run.Status {
		case "failed", "canceled":
			hasFailed = true
			allOK = false
		case "queued", "running":
			hasRunning = true
			allOK = false
		case "succeeded":
		default:
			allOK = false
		}
	}
	if hasFailed {
		return "failed"
	}
	if hasRunning {
		return "running"
	}
	if allOK {
		return "succeeded"
	}
	return "none"
}
