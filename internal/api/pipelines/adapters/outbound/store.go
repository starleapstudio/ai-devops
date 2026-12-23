package store

import (
	domainpipe "github.com/starleapstudio/ai-devops/internal/api/pipelines/domain"
	"github.com/starleapstudio/ai-devops/internal/api/shared/domain"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/starleapstudio/ai-devops/internal/api/repos/adapters/outbound/gitstore"
)

type Store struct {
	db           *sql.DB
	artifactRoot string
	gitDataDir   string
}

func NewStore(db *sql.DB, artifactRoot, gitDataDir string) *Store {
	return &Store{db: db, artifactRoot: artifactRoot, gitDataDir: gitDataDir}
}

func (s *Store) listPipelines(ctx context.Context, projectID int64) ([]Pipeline, error) {
	rows, err := s.db.QueryContext(ctx, `
SELECT p.id, p.project_id, p.repo_id, r.name, p.name, p.yaml_path, p.default_branch
FROM pipelines p
JOIN repositories r ON r.id = p.repo_id
WHERE p.project_id = ? ORDER BY p.id DESC`, projectID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Pipeline
	for rows.Next() {
		var p Pipeline
		if err := rows.Scan(&p.ID, &p.ProjectID, &p.RepoID, &p.RepoName, &p.Name, &p.YAMLPath, &p.DefaultBranch); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	if out == nil {
		out = []Pipeline{}
	}
	return out, rows.Err()
}

func (s *Store) getPipeline(ctx context.Context, projectID, id int64) (Pipeline, error) {
	var p Pipeline
	var diskPath string
	err := s.db.QueryRowContext(ctx, `
SELECT p.id, p.project_id, p.repo_id, r.name, p.name, p.yaml_path, p.default_branch, r.disk_path
FROM pipelines p
JOIN repositories r ON r.id = p.repo_id
WHERE p.project_id = ? AND p.id = ?`, projectID, id).Scan(
		&p.ID, &p.ProjectID, &p.RepoID, &p.RepoName, &p.Name, &p.YAMLPath, &p.DefaultBranch, &diskPath,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return Pipeline{}, domain.ErrNotFound
	}
	if err != nil {
		return Pipeline{}, err
	}
	raw, _ := s.readYAML(diskPath, p.DefaultBranch, p.YAMLPath)
	if len(raw) == 0 {
		raw = []byte(domainpipe.DefaultPipelineYAML)
	}
	p.YAMLPreview = string(raw)
	return p, nil
}

func (s *Store) createPipeline(ctx context.Context, projectID, repoID int64, name, yamlPath, defaultBranch string) (Pipeline, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return Pipeline{}, domain.ErrInvalidInput
	}
	if yamlPath == "" {
		yamlPath = "pipeline.yml"
	}
	if defaultBranch == "" {
		defaultBranch = "main"
	}
	var exists int
	err := s.db.QueryRowContext(ctx, `
SELECT COUNT(*) FROM repositories WHERE id = ? AND project_id = ?`, repoID, projectID).Scan(&exists)
	if err != nil {
		return Pipeline{}, err
	}
	if exists == 0 {
		return Pipeline{}, domain.ErrNotFound
	}
	res, err := s.db.ExecContext(ctx, `
INSERT INTO pipelines (project_id, repo_id, name, yaml_path, default_branch)
VALUES (?, ?, ?, ?, ?)`, projectID, repoID, name, yamlPath, defaultBranch)
	if err != nil {
		if strings.Contains(err.Error(), "Duplicate") || strings.Contains(err.Error(), "1062") {
			return Pipeline{}, domain.ErrConflict
		}
		return Pipeline{}, err
	}
	id, _ := res.LastInsertId()
	return s.getPipeline(ctx, projectID, id)
}

func (s *Store) readYAML(diskPath, branch, yamlPath string) ([]byte, error) {
	abs := gitstore.AbsPath(s.gitDataDir, diskPath)
	blob, err := gitstore.ReadBlob(abs, branch, yamlPath)
	if err != nil {
		return nil, err
	}
	if blob.TooLarge || blob.IsBinary {
		return nil, fmt.Errorf("invalid yaml blob")
	}
	return []byte(blob.Content), nil
}

func (s *Store) ResolveCommit(diskPath, branch string) (string, error) {
	abs := gitstore.AbsPath(s.gitDataDir, diskPath)
	commits, err := gitstore.ListCommits(abs, branch, 1)
	if err != nil {
		return "", err
	}
	if len(commits) == 0 {
		return "", fmt.Errorf("%w: no commits on %s", domain.ErrInvalidInput, branch)
	}
	return commits[0].SHA, nil
}

func (s *Store) repoDisk(ctx context.Context, repoID int64) (name, diskPath, projectKey string, err error) {
	err = s.db.QueryRowContext(ctx, `
SELECT r.name, r.disk_path, p.`+"`key`"+`
FROM repositories r JOIN projects p ON p.id = r.project_id
WHERE r.id = ?`, repoID).Scan(&name, &diskPath, &projectKey)
	if errors.Is(err, sql.ErrNoRows) {
		return "", "", "", domain.ErrNotFound
	}
	return name, diskPath, projectKey, err
}

type CreateRunResult struct {
	Run       Run
	FlatSteps []domainpipe.FlatStep
	Env       map[string]string
	Labels    []string
	DiskPath  string
	RepoName  string
}

func (s *Store) createManualRun(ctx context.Context, projectID, pipelineID int64, branch string) (CreateRunResult, error) {
	return s.createTriggeredRun(ctx, projectID, pipelineID, "manual", branch, "")
}

func (s *Store) listPipelinesByRepo(ctx context.Context, projectID, repoID int64) ([]Pipeline, error) {
	rows, err := s.db.QueryContext(ctx, `
SELECT p.id, p.project_id, p.repo_id, r.name, p.name, p.yaml_path, p.default_branch
FROM pipelines p
JOIN repositories r ON r.id = p.repo_id
WHERE p.project_id = ? AND p.repo_id = ?
ORDER BY p.id DESC`, projectID, repoID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Pipeline
	for rows.Next() {
		var p Pipeline
		if err := rows.Scan(&p.ID, &p.ProjectID, &p.RepoID, &p.RepoName, &p.Name, &p.YAMLPath, &p.DefaultBranch); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	if out == nil {
		out = []Pipeline{}
	}
	return out, rows.Err()
}

func (s *Store) listRunsByCommit(ctx context.Context, projectID, repoID int64, commitSHA string) ([]Run, error) {
	commitSHA = strings.TrimSpace(commitSHA)
	if commitSHA == "" {
		return []Run{}, nil
	}
	rows, err := s.db.QueryContext(ctx, `
SELECT r.id, r.pipeline_id, p.name, r.status, r.`+"`trigger`"+`, r.commit_sha, r.branch,
       r.agent_id, r.started_at, r.finished_at, r.created_at
FROM pipeline_runs r
JOIN pipelines p ON p.id = r.pipeline_id
WHERE p.project_id = ? AND p.repo_id = ? AND r.commit_sha = ?
ORDER BY r.id DESC LIMIT 50`, projectID, repoID, commitSHA)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Run
	for rows.Next() {
		run, err := scanRun(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, run)
	}
	if out == nil {
		out = []Run{}
	}
	return out, rows.Err()
}

func (s *Store) createTriggeredRun(ctx context.Context, projectID, pipelineID int64, trigger, branch, commitSHA string) (CreateRunResult, error) {
	trigger = strings.TrimSpace(trigger)
	if trigger == "" {
		trigger = "manual"
	}
	switch trigger {
	case "manual", "push", "pr":
	default:
		return CreateRunResult{}, domain.ErrInvalidInput
	}
	p, err := s.getPipeline(ctx, projectID, pipelineID)
	if err != nil {
		return CreateRunResult{}, err
	}
	if branch == "" {
		branch = p.DefaultBranch
	}
	_, diskPath, _, err := s.repoDisk(ctx, p.RepoID)
	if err != nil {
		return CreateRunResult{}, err
	}
	sha := strings.TrimSpace(commitSHA)
	if sha == "" {
		sha, err = s.ResolveCommit(diskPath, branch)
		if err != nil {
			return CreateRunResult{}, err
		}
	}
	raw, err := s.readYAML(diskPath, branch, p.YAMLPath)
	if err != nil || len(raw) == 0 {
		raw = []byte(domainpipe.DefaultPipelineYAML)
	}
	doc, flat, err := domainpipe.ParseYAML(raw)
	if err != nil {
		return CreateRunResult{}, fmt.Errorf("%w: %v", domain.ErrInvalidInput, err)
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return CreateRunResult{}, err
	}
	defer func() { _ = tx.Rollback() }()

	res, err := tx.ExecContext(ctx, `
INSERT INTO pipeline_runs (pipeline_id, status, `+"`trigger`"+`, commit_sha, branch)
VALUES (?, 'queued', ?, ?, ?)`, pipelineID, trigger, sha, branch)
	if err != nil {
		return CreateRunResult{}, err
	}
	runID, _ := res.LastInsertId()
	for _, st := range flat {
		if _, err := tx.ExecContext(ctx, `
INSERT INTO pipeline_steps (run_id, step_index, name, status) VALUES (?, ?, ?, 'pending')`,
			runID, st.Index, st.Name); err != nil {
			return CreateRunResult{}, err
		}
	}
	if err := tx.Commit(); err != nil {
		return CreateRunResult{}, err
	}
	run, err := s.getRun(ctx, projectID, runID)
	if err != nil {
		return CreateRunResult{}, err
	}
	return CreateRunResult{
		Run: run, FlatSteps: flat, Env: doc.Env, Labels: doc.Agent.Labels,
		DiskPath: diskPath, RepoName: p.RepoName,
	}, nil
}

func (s *Store) listRuns(ctx context.Context, projectID int64, recent bool) ([]Run, error) {
	limit := 200
	if recent {
		limit = 20
	}
	rows, err := s.db.QueryContext(ctx, `
SELECT r.id, r.pipeline_id, p.name, r.status, r.`+"`trigger`"+`, r.commit_sha, r.branch,
       r.agent_id, r.started_at, r.finished_at, r.created_at
FROM pipeline_runs r
JOIN pipelines p ON p.id = r.pipeline_id
WHERE p.project_id = ?
ORDER BY r.id DESC LIMIT ?`, projectID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Run
	for rows.Next() {
		run, err := scanRun(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, run)
	}
	if out == nil {
		out = []Run{}
	}
	return out, rows.Err()
}

func (s *Store) getRun(ctx context.Context, projectID, runID int64) (Run, error) {
	row := s.db.QueryRowContext(ctx, `
SELECT r.id, r.pipeline_id, p.name, r.status, r.`+"`trigger`"+`, r.commit_sha, r.branch,
       r.agent_id, r.started_at, r.finished_at, r.created_at
FROM pipeline_runs r
JOIN pipelines p ON p.id = r.pipeline_id
WHERE p.project_id = ? AND r.id = ?`, projectID, runID)
	run, err := scanRun(row)
	if errors.Is(err, sql.ErrNoRows) {
		return Run{}, domain.ErrNotFound
	}
	if err != nil {
		return Run{}, err
	}
	steps, err := s.listSteps(ctx, runID)
	if err != nil {
		return Run{}, err
	}
	run.Steps = steps
	return run, nil
}

func (s *Store) getRunByID(ctx context.Context, runID int64) (Run, int64, error) {
	var projectID int64
	row := s.db.QueryRowContext(ctx, `
SELECT r.id, r.pipeline_id, p.name, r.status, r.`+"`trigger`"+`, r.commit_sha, r.branch,
       r.agent_id, r.started_at, r.finished_at, r.created_at, p.project_id
FROM pipeline_runs r
JOIN pipelines p ON p.id = r.pipeline_id
WHERE r.id = ?`, runID)
	var run Run
	var agentID sql.NullInt64
	var started, finished sql.NullTime
	err := row.Scan(&run.ID, &run.PipelineID, &run.PipelineName, &run.Status, &run.Trigger, &run.CommitSHA, &run.Branch,
		&agentID, &started, &finished, &run.CreatedAt, &projectID)
	if errors.Is(err, sql.ErrNoRows) {
		return Run{}, 0, domain.ErrNotFound
	}
	if err != nil {
		return Run{}, 0, err
	}
	if agentID.Valid {
		v := agentID.Int64
		run.AgentID = &v
	}
	if started.Valid {
		t := started.Time
		run.StartedAt = &t
	}
	if finished.Valid {
		t := finished.Time
		run.FinishedAt = &t
	}
	return run, projectID, nil
}

func (s *Store) listSteps(ctx context.Context, runID int64) ([]Step, error) {
	rows, err := s.db.QueryContext(ctx, `
SELECT id, run_id, step_index, name, status, COALESCE(log_path,''), exit_code
FROM pipeline_steps WHERE run_id = ? ORDER BY step_index`, runID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Step
	for rows.Next() {
		var st Step
		var exit sql.NullInt64
		if err := rows.Scan(&st.ID, &st.RunID, &st.StepIndex, &st.Name, &st.Status, &st.LogPath, &exit); err != nil {
			return nil, err
		}
		if exit.Valid {
			v := int(exit.Int64)
			st.ExitCode = &v
		}
		out = append(out, st)
	}
	if out == nil {
		out = []Step{}
	}
	return out, rows.Err()
}

func labelsMatch(required, have []string) bool {
	if len(required) == 0 {
		return true
	}
	set := map[string]struct{}{}
	for _, l := range have {
		set[strings.TrimSpace(l)] = struct{}{}
	}
	for _, r := range required {
		r = strings.TrimSpace(r)
		if r == "" {
			continue
		}
		if _, ok := set[r]; !ok {
			return false
		}
	}
	return true
}

// ClaimQueuedRun claims the oldest queued run whose YAML labels are satisfied by agentLabels.
func (s *Store) claimQueuedRun(ctx context.Context, agentID int64, agentLabels []string) (runID int64, ok bool, err error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, false, err
	}
	defer func() { _ = tx.Rollback() }()

	rows, err := tx.QueryContext(ctx, `
SELECT id FROM pipeline_runs WHERE status = 'queued' ORDER BY id ASC LIMIT 20 FOR UPDATE`)
	if err != nil {
		return 0, false, err
	}
	var candidates []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return 0, false, err
		}
		candidates = append(candidates, id)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return 0, false, err
	}

	for _, id := range candidates {
		_, labels, _, _, _, loadErr := s.LoadFlatStepsForRun(ctx, id)
		if loadErr != nil {
			continue
		}
		// LoadFlatSteps returns env as second; we need labels — re-load properly below
		_ = labels
		reqLabels, lerr := s.runRequiredLabels(ctx, id)
		if lerr != nil {
			continue
		}
		if !labelsMatch(reqLabels, agentLabels) {
			continue
		}
		now := time.Now()
		res, err := tx.ExecContext(ctx, `
UPDATE pipeline_runs SET status='running', agent_id=?, started_at=? WHERE id=? AND status='queued'`,
			agentID, now, id)
		if err != nil {
			return 0, false, err
		}
		n, _ := res.RowsAffected()
		if n == 0 {
			continue
		}
		if err := tx.Commit(); err != nil {
			return 0, false, err
		}
		return id, true, nil
	}
	return 0, false, nil
}

func (s *Store) runRequiredLabels(ctx context.Context, runID int64) ([]string, error) {
	_, _, labels, _, _, err := s.LoadFlatStepsForRun(ctx, runID)
	return labels, err
}

func (s *Store) appendStepLog(ctx context.Context, runID int64, stepIndex int, chunk string) error {
	dir := filepath.Join(s.artifactRoot, "logs", fmt.Sprintf("%d", runID))
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	logPath := filepath.Join(dir, fmt.Sprintf("%d.log", stepIndex))
	rel := filepath.ToSlash(filepath.Join("logs", fmt.Sprintf("%d", runID), fmt.Sprintf("%d.log", stepIndex)))
	f, err := os.OpenFile(logPath, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	defer f.Close()
	if _, err := f.WriteString(chunk); err != nil {
		return err
	}
	_, err = s.db.ExecContext(ctx, `
UPDATE pipeline_steps SET log_path=?, status=IF(status='pending','running',status)
WHERE run_id=? AND step_index=?`, rel, runID, stepIndex)
	return err
}

func (s *Store) readStepLog(ctx context.Context, runID int64, stepIndex int) (string, error) {
	var logPath sql.NullString
	err := s.db.QueryRowContext(ctx, `
SELECT log_path FROM pipeline_steps WHERE run_id=? AND step_index=?`, runID, stepIndex).Scan(&logPath)
	if errors.Is(err, sql.ErrNoRows) {
		return "", domain.ErrNotFound
	}
	if err != nil || !logPath.Valid || logPath.String == "" {
		return "", nil
	}
	b, err := os.ReadFile(filepath.Join(s.artifactRoot, filepath.FromSlash(logPath.String)))
	if err != nil {
		if os.IsNotExist(err) {
			return "", nil
		}
		return "", err
	}
	return string(b), nil
}

func (s *Store) completeStep(ctx context.Context, runID int64, stepIndex int, exitCode int) error {
	var cur string
	err := s.db.QueryRowContext(ctx, `
SELECT status FROM pipeline_steps WHERE run_id=? AND step_index=?`, runID, stepIndex).Scan(&cur)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.ErrNotFound
	}
	if err != nil {
		return err
	}
	if cur == "succeeded" || cur == "failed" || cur == "skipped" {
		return nil // idempotent
	}
	status := "succeeded"
	if exitCode != 0 {
		status = "failed"
	}
	_, err = s.db.ExecContext(ctx, `
UPDATE pipeline_steps SET status=?, exit_code=? WHERE run_id=? AND step_index=?`,
		status, exitCode, runID, stepIndex)
	return err
}

func (s *Store) cancelRun(ctx context.Context, projectID, runID int64) (Run, error) {
	run, err := s.getRun(ctx, projectID, runID)
	if err != nil {
		return Run{}, err
	}
	if run.Status != "queued" && run.Status != "running" {
		return Run{}, domain.ErrConflict
	}
	now := time.Now()
	res, err := s.db.ExecContext(ctx, `
UPDATE pipeline_runs SET status='canceled', finished_at=? WHERE id=? AND status IN ('queued','running')`, now, runID)
	if err != nil {
		return Run{}, err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return Run{}, domain.ErrConflict
	}
	_, _ = s.db.ExecContext(ctx, `
UPDATE pipeline_steps SET status='skipped' WHERE run_id=? AND status IN ('pending','running')`, runID)
	return s.getRun(ctx, projectID, runID)
}

func (s *Store) expireArtifacts(ctx context.Context, ttlDays int) (int, error) {
	if ttlDays <= 0 {
		return 0, nil
	}
	rows, err := s.db.QueryContext(ctx, `
SELECT id, object_key FROM artifacts
WHERE created_at < (UTC_TIMESTAMP(3) - INTERVAL ? DAY)`, ttlDays)
	if err != nil {
		return 0, err
	}
	defer rows.Close()
	type row struct {
		id  int64
		key string
	}
	var items []row
	for rows.Next() {
		var r row
		if err := rows.Scan(&r.id, &r.key); err != nil {
			return 0, err
		}
		items = append(items, r)
	}
	if err := rows.Err(); err != nil {
		return 0, err
	}
	n := 0
	for _, it := range items {
		abs := filepath.Join(s.artifactRoot, filepath.FromSlash(it.key))
		_ = os.Remove(abs)
		if _, err := s.db.ExecContext(ctx, `DELETE FROM artifacts WHERE id=?`, it.id); err != nil {
			return n, err
		}
		n++
	}
	return n, nil
}

func (s *Store) requeueRunsForStaleAgents(ctx context.Context, timeoutSec int) (int, error) {
	if timeoutSec <= 0 {
		timeoutSec = 90
	}
	res, err := s.db.ExecContext(ctx, `
UPDATE pipeline_runs r
JOIN agents a ON a.id = r.agent_id
SET r.status='queued', r.agent_id=NULL, r.started_at=NULL
WHERE r.status='running'
  AND (a.last_heartbeat_at IS NULL OR a.last_heartbeat_at < (UTC_TIMESTAMP(3) - INTERVAL ? SECOND))`, timeoutSec)
	if err != nil {
		return 0, err
	}
	n, _ := res.RowsAffected()
	if n > 0 {
		_, _ = s.db.ExecContext(ctx, `
UPDATE pipeline_steps s
JOIN pipeline_runs r ON r.id = s.run_id
SET s.status='pending', s.exit_code=NULL
WHERE r.status='queued' AND s.status IN ('running','failed')`)
	}
	return int(n), nil
}

func (s *Store) completeRun(ctx context.Context, runID int64, status string) error {
	if status != "succeeded" && status != "failed" && status != "canceled" {
		status = "failed"
	}
	var cur string
	err := s.db.QueryRowContext(ctx, `SELECT status FROM pipeline_runs WHERE id=?`, runID).Scan(&cur)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.ErrNotFound
	}
	if err != nil {
		return err
	}
	if cur == "succeeded" || cur == "failed" || cur == "canceled" {
		return nil // idempotent
	}
	now := time.Now()
	_, err = s.db.ExecContext(ctx, `
UPDATE pipeline_runs SET status=?, finished_at=? WHERE id=? AND status IN ('queued','running')`,
		status, now, runID)
	return err
}

func (s *Store) saveArtifact(ctx context.Context, runID int64, name string, data []byte, contentType string) (Artifact, error) {
	if contentType == "" {
		contentType = "application/octet-stream"
	}
	name = strings.TrimSpace(name)
	if name == "" {
		return Artifact{}, domain.ErrInvalidInput
	}
	dir := filepath.Join(s.artifactRoot, "runs", fmt.Sprintf("%d", runID))
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return Artifact{}, err
	}
	safe := strings.ReplaceAll(name, "/", "_")
	objectKey := filepath.ToSlash(filepath.Join("runs", fmt.Sprintf("%d", runID), safe))
	abs := filepath.Join(s.artifactRoot, filepath.FromSlash(objectKey))
	if err := os.WriteFile(abs, data, 0o644); err != nil {
		return Artifact{}, err
	}
	res, err := s.db.ExecContext(ctx, `
INSERT INTO artifacts (run_id, name, object_key, size_bytes, content_type)
VALUES (?, ?, ?, ?, ?)`, runID, name, objectKey, len(data), contentType)
	if err != nil {
		return Artifact{}, err
	}
	id, _ := res.LastInsertId()
	return Artifact{
		ID: id, RunID: runID, Name: name, ObjectKey: objectKey,
		SizeBytes: int64(len(data)), ContentType: contentType, CreatedAt: time.Now(),
	}, nil
}

func (s *Store) listArtifacts(ctx context.Context, runID int64) ([]Artifact, error) {
	rows, err := s.db.QueryContext(ctx, `
SELECT id, run_id, name, object_key, size_bytes, content_type, created_at
FROM artifacts WHERE run_id=? ORDER BY id`, runID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Artifact
	for rows.Next() {
		var a Artifact
		if err := rows.Scan(&a.ID, &a.RunID, &a.Name, &a.ObjectKey, &a.SizeBytes, &a.ContentType, &a.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	if out == nil {
		out = []Artifact{}
	}
	return out, rows.Err()
}

func (s *Store) getArtifact(ctx context.Context, projectID, artifactID int64) (Artifact, string, error) {
	var a Artifact
	err := s.db.QueryRowContext(ctx, `
SELECT a.id, a.run_id, a.name, a.object_key, a.size_bytes, a.content_type, a.created_at
FROM artifacts a
JOIN pipeline_runs r ON r.id = a.run_id
JOIN pipelines p ON p.id = r.pipeline_id
WHERE p.project_id=? AND a.id=?`, projectID, artifactID).Scan(
		&a.ID, &a.RunID, &a.Name, &a.ObjectKey, &a.SizeBytes, &a.ContentType, &a.CreatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return Artifact{}, "", domain.ErrNotFound
	}
	if err != nil {
		return Artifact{}, "", err
	}
	abs := filepath.Join(s.artifactRoot, filepath.FromSlash(a.ObjectKey))
	return a, abs, nil
}

func (s *Store) LoadFlatStepsForRun(ctx context.Context, runID int64) ([]domainpipe.FlatStep, map[string]string, []string, string, string, error) {
	var pipelineID int64
	var branch string
	var projectID int64
	err := s.db.QueryRowContext(ctx, `
SELECT r.pipeline_id, r.branch, p.project_id
FROM pipeline_runs r JOIN pipelines p ON p.id = r.pipeline_id WHERE r.id=?`, runID).
		Scan(&pipelineID, &branch, &projectID)
	if err != nil {
		return nil, nil, nil, "", "", err
	}
	pipe, err := s.getPipeline(ctx, projectID, pipelineID)
	if err != nil {
		return nil, nil, nil, "", "", err
	}
	repoName, diskPath, projectKey, err := s.repoDisk(ctx, pipe.RepoID)
	if err != nil {
		return nil, nil, nil, "", "", err
	}
	raw, err := s.readYAML(diskPath, branch, pipe.YAMLPath)
	if err != nil || len(raw) == 0 {
		raw = []byte(domainpipe.DefaultPipelineYAML)
	}
	doc, flat, err := domainpipe.ParseYAML(raw)
	if err != nil {
		return nil, nil, nil, "", "", err
	}
	_ = projectKey
	return flat, doc.Env, doc.Agent.Labels, diskPath, repoName, nil
}

// JobMeta returns clone-related metadata for an agent job.
func (s *Store) JobMeta(ctx context.Context, runID int64) (projectKey, repoName, diskPath, branch, commitSHA string, err error) {
	var pipelineID, projectID int64
	err = s.db.QueryRowContext(ctx, `
SELECT r.pipeline_id, r.branch, r.commit_sha, p.project_id, proj.`+"`key`"+`
FROM pipeline_runs r
JOIN pipelines p ON p.id = r.pipeline_id
JOIN projects proj ON proj.id = p.project_id
WHERE r.id=?`, runID).Scan(&pipelineID, &branch, &commitSHA, &projectID, &projectKey)
	if err != nil {
		return "", "", "", "", "", err
	}
	pipe, err := s.getPipeline(ctx, projectID, pipelineID)
	if err != nil {
		return "", "", "", "", "", err
	}
	repoName, diskPath, _, err = s.repoDisk(ctx, pipe.RepoID)
	return projectKey, repoName, diskPath, branch, commitSHA, err
}

// ParseLabelsJSON helper for agentcoord.
func ParseLabelsJSON(raw string) ([]string, error) {
	var labels []string
	if err := json.Unmarshal([]byte(raw), &labels); err != nil {
		return nil, err
	}
	return labels, nil
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanRun(row rowScanner) (Run, error) {
	var run Run
	var agentID sql.NullInt64
	var started, finished sql.NullTime
	err := row.Scan(&run.ID, &run.PipelineID, &run.PipelineName, &run.Status, &run.Trigger, &run.CommitSHA, &run.Branch,
		&agentID, &started, &finished, &run.CreatedAt)
	if err != nil {
		return Run{}, err
	}
	if agentID.Valid {
		v := agentID.Int64
		run.AgentID = &v
	}
	if started.Valid {
		t := started.Time
		run.StartedAt = &t
	}
	if finished.Valid {
		t := finished.Time
		run.FinishedAt = &t
	}
	return run, nil
}
