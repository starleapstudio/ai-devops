package application

import (
	"context"
	"log"

	domainpipe "github.com/starleapstudio/ai-devops/internal/api/pipelines/domain"
	interfaces "github.com/starleapstudio/ai-devops/internal/api/shared/ports"
)

// HandlePush enqueues pipeline runs for matching on.push.branches definitions.
// Called after a successful git-receive-pack (no user session). Errors for
// individual pipelines are logged and skipped so one bad YAML does not block others.
func (s *PipelinesService) HandlePush(ctx context.Context, projectID, repoID int64, branch, commitSHA string) ([]interfaces.Run, error) {
	pipes, err := s.Pipelines.ListPipelinesByRepo(ctx, projectID, repoID)
	if err != nil {
		return nil, err
	}
	var created []interfaces.Run
	for _, p := range pipes {
		raw, err := s.Pipelines.ReadPipelineYAML(ctx, projectID, p.ID, branch)
		if err != nil {
			log.Printf("push trigger: read yaml pipeline=%d: %v", p.ID, err)
			continue
		}
		doc, _, err := domainpipe.ParseYAML(raw)
		if err != nil {
			log.Printf("push trigger: parse yaml pipeline=%d: %v", p.ID, err)
			continue
		}
		want, enabled := domainpipe.PushTriggerEnabled(doc.On)
		if !enabled {
			continue
		}
		// push: true with no branches → only default branch (Phase 1 scale)
		if len(want) == 0 {
			want = []string{p.DefaultBranch}
		}
		if !domainpipe.MatchesPushBranch(want, branch) {
			continue
		}
		run, err := s.Pipelines.CreateTriggeredRun(ctx, projectID, p.ID, "push", branch, commitSHA)
		if err != nil {
			log.Printf("push trigger: create run pipeline=%d: %v", p.ID, err)
			continue
		}
		created = append(created, run)
	}
	if created == nil {
		created = []interfaces.Run{}
	}
	return created, nil
}

// ChecksForCommit returns pipeline runs for a commit (used by PR checks tab).
func (s *PipelinesService) ChecksForCommit(ctx context.Context, projectKey string, userID, repoID int64, commitSHA string) ([]interfaces.Run, error) {
	p, err := s.Projects.GetForUser(ctx, projectKey, userID)
	if err != nil {
		return nil, err
	}
	return s.Pipelines.ListRunsByCommit(ctx, p.ID, repoID, commitSHA)
}
