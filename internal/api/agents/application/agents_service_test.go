package application

import (
	"context"
	"testing"
	"time"

	projapp "github.com/starleapstudio/ai-devops/internal/api/projects/application"
	"github.com/starleapstudio/ai-devops/internal/api/shared/crypto"
	"github.com/starleapstudio/ai-devops/internal/api/shared/domain"
	"github.com/starleapstudio/ai-devops/internal/api/shared/fakes"
)

func newTestService(pollWait time.Duration) *AgentsService {
	prepo := fakes.NewFakeProjects()
	ps := projapp.NewProjectsService(prepo)
	_, _ = ps.Create(context.Background(), 1, "demo", "Demo", "")
	svc := NewAgentsService(fakes.NewFakeAgents(), fakes.NewFakePipes(), ps, "http://x", &fakes.FakeTokens{})
	svc.PollWait = pollWait
	return svc
}

func TestAgentsService_RegisterAndPollTimeout(t *testing.T) {
	svc := newTestService(50 * time.Millisecond)
	a, tok, err := svc.RegisterAgent(context.Background(), "reg_ok", "b", []string{"linux"})
	if err != nil {
		t.Fatal(err)
	}
	if a.Status != "online" {
		t.Fatal(a.Status)
	}
	_ = tok

	// Poll with no queued runs: long-poll times out, returns nil job.
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	job, err := svc.PollJob(ctx, a.ID)
	if err != nil || job != nil {
		t.Fatal(err, job)
	}
}

func TestAgentsService_AuthErrors(t *testing.T) {
	svc := newTestService(50 * time.Millisecond)
	if _, err := svc.Authenticate(context.Background(), "bad"); err != domain.ErrUnauthorized {
		t.Fatal(err)
	}
	// Unknown run: ownership check surfaces ErrNotFound.
	if err := svc.AppendLog(context.Background(), 1, 1, 0, "x"); err != domain.ErrNotFound {
		t.Fatal(err)
	}
	if err := svc.CompleteStep(context.Background(), 1, 1, 0, 1); err != domain.ErrNotFound {
		t.Fatal(err)
	}
	if err := svc.CompleteJob(context.Background(), 1, 1, "succeeded"); err != domain.ErrNotFound {
		t.Fatal(err)
	}
	if _, err := svc.UploadArtifact(context.Background(), 1, 1, "a", nil, ""); err != domain.ErrNotFound {
		t.Fatal(err)
	}
}

func TestAgentsService_JobLifecycle(t *testing.T) {
	svc := newTestService(50 * time.Millisecond)

	// Enqueue a run through the pipelines repository directly.
	pipes := svc.Pipelines
	pipe, err := pipes.CreatePipeline(context.Background(), 1, 9, "hello", "pipeline.yml", "main")
	if err != nil {
		t.Fatal(err)
	}
	run, err := pipes.CreateManualRun(context.Background(), 1, pipe.ID, "main")
	if err != nil {
		t.Fatal(err)
	}

	a, _, err := svc.RegisterAgent(context.Background(), "reg_ok", "b", []string{"linux"})
	if err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	job, err := svc.PollJob(ctx, a.ID)
	if err != nil || job == nil {
		t.Fatal(err, job)
	}
	if job.JobID != run.ID {
		t.Fatal(job.JobID, run.ID)
	}
	if job.CloneURL == "" {
		t.Fatal("clone URL must be filled from AppBase")
	}

	if err := svc.AppendLog(ctx, a.ID, run.ID, 0, "hi"); err != nil {
		t.Fatal(err)
	}
	if err := svc.CompleteStep(ctx, a.ID, run.ID, 0, 0); err != nil {
		t.Fatal(err)
	}
	art, err := svc.UploadArtifact(ctx, a.ID, run.ID, "out.txt", []byte("x"), "text/plain")
	if err != nil {
		t.Fatal(err)
	}
	if art.Name != "out.txt" {
		t.Fatal(art.Name)
	}
	if err := svc.CompleteJob(ctx, a.ID, run.ID, "succeeded"); err != nil {
		t.Fatal(err)
	}
	got, err := pipes.GetRun(ctx, 1, run.ID)
	if err != nil || got.Status != "succeeded" {
		t.Fatal(err, got.Status)
	}
}

func TestAgentsService_RunOwnedByOtherAgent(t *testing.T) {
	svc := newTestService(50 * time.Millisecond)
	pipes := svc.Pipelines
	pipe, err := pipes.CreatePipeline(context.Background(), 1, 9, "hello", "pipeline.yml", "main")
	if err != nil {
		t.Fatal(err)
	}
	run, err := pipes.CreateManualRun(context.Background(), 1, pipe.ID, "main")
	if err != nil {
		t.Fatal(err)
	}
	// Agent 1 claims the run.
	owner, _, err := svc.RegisterAgent(context.Background(), "reg_ok", "owner", []string{"linux"})
	if err != nil {
		t.Fatal(err)
	}
	claimed, ok, err := pipes.ClaimQueuedRun(context.Background(), owner.ID, []string{"linux"})
	if err != nil || !ok || claimed != run.ID {
		t.Fatal(err, ok, claimed, run.ID)
	}
	// Agent 2 tries to report on it: forbidden. Mint a fresh registration
	// token first (the fake only pre-seeds "reg_ok", already consumed by owner).
	created, err := svc.CreateRegToken(context.Background(), "demo", 1)
	if err != nil {
		t.Fatal(err)
	}
	other, _, err := svc.RegisterAgent(context.Background(), created.Token, "other", []string{"linux"})
	if err != nil {
		t.Fatal(err)
	}
	if err := svc.AppendLog(context.Background(), other.ID, run.ID, 0, "x"); err != domain.ErrForbidden {
		t.Fatal(err)
	}
	if err := svc.CompleteStep(context.Background(), other.ID, run.ID, 0, 1); err != domain.ErrForbidden {
		t.Fatal(err)
	}
	if err := svc.CompleteJob(context.Background(), other.ID, run.ID, "failed"); err != domain.ErrForbidden {
		t.Fatal(err)
	}
	if _, err := svc.UploadArtifact(context.Background(), other.ID, run.ID, "a", nil, ""); err != domain.ErrForbidden {
		t.Fatal(err)
	}
}

func TestAgentsService_RegistrationTokenErrors(t *testing.T) {
	svc := newTestService(50 * time.Millisecond)
	if _, _, err := svc.RegisterAgent(context.Background(), "nope", "b", nil); err != domain.ErrUnauthorized {
		t.Fatal(err)
	}
	// reuse token -> conflict
	if _, _, err := svc.RegisterAgent(context.Background(), "reg_ok", "b", nil); err != nil {
		t.Fatal(err)
	}
	if _, _, err := svc.RegisterAgent(context.Background(), "reg_ok", "b2", nil); err != domain.ErrConflict {
		t.Fatal(err)
	}
}

func TestAgentsService_ProjectScopedUI(t *testing.T) {
	svc := newTestService(50 * time.Millisecond)
	if _, err := svc.ListAgents(context.Background(), "demo", 1); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.ListAgents(context.Background(), "missing", 1); err != domain.ErrNotFound {
		t.Fatal(err)
	}
	if _, err := svc.CreateRegToken(context.Background(), "demo", 1); err != nil {
		t.Fatal(err)
	}
}

func TestAgentsService_InjectSecretsAndRedactLogs(t *testing.T) {
	prepo := fakes.NewFakeProjects()
	ps := projapp.NewProjectsService(prepo)
	_, _ = ps.Create(context.Background(), 1, "demo", "Demo", "")
	box, err := crypto.NewSecretBox("agent-test-key")
	if err != nil {
		t.Fatal(err)
	}
	secrets := projapp.NewSecretsService(ps, prepo, box)
	if _, err := secrets.Upsert(context.Background(), "demo", 1, "API_TOKEN", "super-secret-value"); err != nil {
		t.Fatal(err)
	}
	svc := NewAgentsService(fakes.NewFakeAgents(), fakes.NewFakePipes(), ps, "http://x", &fakes.FakeTokens{}).WithSecrets(secrets)
	svc.PollWait = 50 * time.Millisecond

	pipe, err := svc.Pipelines.CreatePipeline(context.Background(), 1, 9, "hello", "pipeline.yml", "main")
	if err != nil {
		t.Fatal(err)
	}
	run, err := svc.Pipelines.CreateManualRun(context.Background(), 1, pipe.ID, "main")
	if err != nil {
		t.Fatal(err)
	}
	a, _, err := svc.RegisterAgent(context.Background(), "reg_ok", "b", []string{"linux"})
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	job, err := svc.PollJob(ctx, a.ID)
	if err != nil || job == nil {
		t.Fatal(err, job)
	}
	if job.Env["API_TOKEN"] != "super-secret-value" {
		t.Fatalf("secret not injected: %#v", job.Env)
	}
	if err := svc.AppendLog(ctx, a.ID, run.ID, 0, "token=super-secret-value ok"); err != nil {
		t.Fatal(err)
	}
	got, err := svc.Pipelines.ReadStepLog(ctx, run.ID, 0)
	if err != nil {
		t.Fatal(err)
	}
	if got != "token=*** ok" {
		t.Fatalf("redact: %q", got)
	}
}

func TestAgentsService_HeartbeatAndPool(t *testing.T) {
	svc := newTestService(50 * time.Millisecond)
	a, _, err := svc.RegisterAgent(context.Background(), "reg_ok", "b", []string{"linux"})
	if err != nil {
		t.Fatal(err)
	}
	if err := svc.Heartbeat(context.Background(), a.ID, ""); err != nil {
		t.Fatal(err)
	}
	if err := svc.Heartbeat(context.Background(), a.ID, "busy"); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.EnsureDefaultPool(context.Background()); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.CreateRegToken(context.Background(), "demo", 99); err != domain.ErrNotFound && err != domain.ErrForbidden {
		t.Fatal(err)
	}
}

func TestAgentsService_ReclaimStale(t *testing.T) {
	svc := newTestService(50 * time.Millisecond)
	pipe, err := svc.Pipelines.CreatePipeline(context.Background(), 1, 9, "hello", "pipeline.yml", "main")
	if err != nil {
		t.Fatal(err)
	}
	run, err := svc.Pipelines.CreateManualRun(context.Background(), 1, pipe.ID, "main")
	if err != nil {
		t.Fatal(err)
	}
	a, _, err := svc.RegisterAgent(context.Background(), "reg_ok", "b", []string{"linux"})
	if err != nil {
		t.Fatal(err)
	}
	claimed, ok, err := svc.Pipelines.ClaimQueuedRun(context.Background(), a.ID, []string{"linux"})
	if err != nil || !ok || claimed != run.ID {
		t.Fatal(err, ok, claimed)
	}
	n, err := svc.ReclaimStale(context.Background(), 90)
	if err != nil || n != 1 {
		t.Fatal(err, n)
	}
	got, err := svc.Pipelines.GetRun(context.Background(), 1, run.ID)
	if err != nil || got.Status != "queued" {
		t.Fatal(err, got)
	}
	if _, err := svc.ReclaimStale(context.Background(), 0); err != nil {
		t.Fatal(err)
	}
}
