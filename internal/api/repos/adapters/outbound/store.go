package store

import (
	"context"
	"database/sql"
	"errors"
	"github.com/starleapstudio/ai-devops/internal/api/shared/domain"
	"os"
	"strings"

	"github.com/starleapstudio/ai-devops/internal/api/repos/adapters/outbound/gitstore"
	domainrepos "github.com/starleapstudio/ai-devops/internal/api/repos/domain"
)

type Store struct {
	db         *sql.DB
	gitDataDir string
	baseURL    string
	sshHost    string
	sshPort    int
}

func NewStore(db *sql.DB, gitDataDir, baseURL string) *Store {
	return &Store{db: db, gitDataDir: gitDataDir, baseURL: strings.TrimRight(baseURL, "/"), sshPort: 2222}
}

// WithSSHClone sets the public host/port used to build SSH clone URLs.
func (s *Store) WithSSHClone(host string, port int) *Store {
	s.sshHost = strings.TrimSpace(host)
	if port > 0 {
		s.sshPort = port
	}
	return s
}

func (s *Store) absPath(rel string) string {
	return gitstore.AbsPath(s.gitDataDir, rel)
}

func (s *Store) cloneURL(projectKey, name string) string {
	return s.baseURL + "/git/" + projectKey + "/" + name + ".git"
}

func (s *Store) sshCloneURL(projectKey, name string) string {
	return domainrepos.SSHCloneURL(s.sshHost, s.sshPort, projectKey, name)
}

func (s *Store) list(ctx context.Context, projectID int64, projectKey string) ([]Repository, error) {
	rows, err := s.db.QueryContext(ctx, `
SELECT id, project_id, name, default_branch, disk_path, created_at
FROM repositories WHERE project_id = ? ORDER BY name`, projectID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []Repository
	for rows.Next() {
		r, err := scanRepo(rows)
		if err != nil {
			return nil, err
		}
		r.ProjectKey = projectKey
		r.CloneURL = s.cloneURL(projectKey, r.Name)
		r.SSHCloneURL = s.sshCloneURL(projectKey, r.Name)
		out = append(out, r)
	}
	if out == nil {
		out = []Repository{}
	}
	return out, rows.Err()
}

func (s *Store) getByName(ctx context.Context, projectID int64, projectKey, name string) (Repository, error) {
	row := s.db.QueryRowContext(ctx, `
SELECT id, project_id, name, default_branch, disk_path, created_at
FROM repositories WHERE project_id = ? AND name = ?`, projectID, name)
	r, err := scanRepo(row)
	if errors.Is(err, sql.ErrNoRows) {
		return Repository{}, domain.ErrNotFound
	}
	if err != nil {
		return Repository{}, err
	}
	r.ProjectKey = projectKey
	r.CloneURL = s.cloneURL(projectKey, r.Name)
	r.SSHCloneURL = s.sshCloneURL(projectKey, r.Name)
	return r, nil
}

func (s *Store) getByProjectKeyAndName(ctx context.Context, projectKey, name string) (Repository, error) {
	var r Repository
	err := s.db.QueryRowContext(ctx, `
SELECT r.id, r.project_id, r.name, r.default_branch, r.disk_path, r.created_at
FROM repositories r
JOIN projects p ON p.id = r.project_id
WHERE p.`+"`key`"+` = ? AND r.name = ?`, projectKey, name).Scan(
		&r.ID, &r.ProjectID, &r.Name, &r.DefaultBranch, &r.DiskPath, &r.CreatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return Repository{}, domain.ErrNotFound
	}
	if err != nil {
		return Repository{}, err
	}
	r.ProjectKey = projectKey
	r.CloneURL = s.cloneURL(projectKey, r.Name)
	r.SSHCloneURL = s.sshCloneURL(projectKey, r.Name)
	return r, nil
}

func (s *Store) create(ctx context.Context, projectID int64, projectKey, name, defaultBranch string) (Repository, error) {
	name = strings.TrimSpace(name)
	if !gitstore.ValidRepoName(name) {
		return Repository{}, domain.ErrInvalidInput
	}
	if defaultBranch == "" {
		defaultBranch = "main"
	}
	rel := gitstore.RelDiskPath(projectKey, name)
	abs := s.absPath(rel)

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return Repository{}, err
	}
	defer func() { _ = tx.Rollback() }()

	res, err := tx.ExecContext(ctx, `
INSERT INTO repositories (project_id, name, default_branch, disk_path)
VALUES (?, ?, ?, ?)`, projectID, name, defaultBranch, rel)
	if err != nil {
		if strings.Contains(err.Error(), "Duplicate") || strings.Contains(err.Error(), "1062") {
			return Repository{}, domain.ErrConflict
		}
		return Repository{}, err
	}
	if _, err := res.LastInsertId(); err != nil {
		return Repository{}, err
	}
	if err := gitstore.InitBare(abs); err != nil {
		return Repository{}, err
	}
	if err := tx.Commit(); err != nil {
		_ = os.RemoveAll(abs)
		return Repository{}, err
	}
	return s.getByName(ctx, projectID, projectKey, name)
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanRepo(row rowScanner) (Repository, error) {
	var r Repository
	err := row.Scan(&r.ID, &r.ProjectID, &r.Name, &r.DefaultBranch, &r.DiskPath, &r.CreatedAt)
	return r, err
}
