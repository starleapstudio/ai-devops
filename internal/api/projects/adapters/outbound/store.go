package store

import (
	"github.com/starleapstudio/ai-devops/internal/api/shared/domain"
	"context"
	"database/sql"
	"errors"
	"regexp"
	"strings"

	interfaces "github.com/starleapstudio/ai-devops/internal/api/shared/ports"
)

var keyPattern = regexp.MustCompile(`^[a-zA-Z][a-zA-Z0-9_-]{1,31}$`)

// Store implements interfaces.ProjectRepository (MySQL outbound adapter).
// Compile-time proof that the outbound adapter only depends on the port.
var _ interfaces.ProjectRepository = (*Store)(nil)

type Store struct {
	db *sql.DB
}

func NewStore(db *sql.DB) *Store {
	return &Store{db: db}
}

func (s *Store) ListForUser(ctx context.Context, userID int64) ([]Project, error) {
	rows, err := s.db.QueryContext(ctx, `
SELECT p.id, p.`+"`key`"+`, p.name, COALESCE(p.description,''), p.created_at, m.role
FROM projects p
JOIN memberships m ON m.project_id = p.id
WHERE m.user_id = ?
ORDER BY p.id DESC`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []Project
	for rows.Next() {
		var p Project
		var role string
		if err := rows.Scan(&p.ID, &p.Key, &p.Name, &p.Description, &p.CreatedAt, &role); err != nil {
			return nil, err
		}
		p.MyRole = Role(role)
		out = append(out, p)
	}
	if out == nil {
		out = []Project{}
	}
	return out, rows.Err()
}

func (s *Store) Create(ctx context.Context, userID int64, key, name, description string) (Project, error) {
	key = strings.TrimSpace(key)
	name = strings.TrimSpace(name)
	description = strings.TrimSpace(description)
	if !keyPattern.MatchString(key) {
		return Project{}, domain.ErrInvalidInput
	}
	if name == "" {
		return Project{}, domain.ErrInvalidInput
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return Project{}, err
	}
	defer func() { _ = tx.Rollback() }()

	res, err := tx.ExecContext(ctx, `
INSERT INTO projects (`+"`key`"+`, name, description) VALUES (?, ?, ?)`, key, name, nullIfEmpty(description))
	if err != nil {
		if strings.Contains(err.Error(), "Duplicate") || strings.Contains(err.Error(), "1062") {
			return Project{}, domain.ErrConflict
		}
		return Project{}, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return Project{}, err
	}
	if _, err := tx.ExecContext(ctx, `
INSERT INTO memberships (project_id, user_id, role) VALUES (?, ?, 'admin')`, id, userID); err != nil {
		return Project{}, err
	}
	if err := tx.Commit(); err != nil {
		return Project{}, err
	}
	return s.GetByKeyForUser(ctx, key, userID)
}

func (s *Store) GetByKeyForUser(ctx context.Context, key string, userID int64) (Project, error) {
	var p Project
	var role string
	err := s.db.QueryRowContext(ctx, `
SELECT p.id, p.`+"`key`"+`, p.name, COALESCE(p.description,''), p.created_at, m.role
FROM projects p
JOIN memberships m ON m.project_id = p.id AND m.user_id = ?
WHERE p.`+"`key`"+` = ?`, userID, key).Scan(
		&p.ID, &p.Key, &p.Name, &p.Description, &p.CreatedAt, &role,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return Project{}, domain.ErrNotFound
	}
	if err != nil {
		return Project{}, err
	}
	p.MyRole = Role(role)
	return p, nil
}

func (s *Store) GetByKey(ctx context.Context, key string) (Project, error) {
	var p Project
	err := s.db.QueryRowContext(ctx, `
SELECT id, `+"`key`"+`, name, COALESCE(description,''), created_at
FROM projects WHERE `+"`key`"+` = ?`, key).Scan(
		&p.ID, &p.Key, &p.Name, &p.Description, &p.CreatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return Project{}, domain.ErrNotFound
	}
	return p, err
}

func (s *Store) Update(ctx context.Context, key string, name, description *string) (Project, error) {
	if name == nil && description == nil {
		return s.GetByKey(ctx, key)
	}
	n := ""
	if name != nil {
		n = strings.TrimSpace(*name)
	}
	d := ""
	if description != nil {
		d = strings.TrimSpace(*description)
	}
	if n == "" {
		return Project{}, domain.ErrInvalidInput
	}
	res, err := s.db.ExecContext(ctx, `
UPDATE projects SET name = ?, description = ? WHERE `+"`key`"+` = ?`, n, nullIfEmpty(d), key)
	if err != nil {
		return Project{}, err
	}
	rows, _ := res.RowsAffected()
	if rows == 0 {
		return Project{}, domain.ErrNotFound
	}
	return s.GetByKey(ctx, key)
}

func (s *Store) RoleOf(ctx context.Context, projectID, userID int64) (Role, error) {
	var role string
	err := s.db.QueryRowContext(ctx, `
SELECT role FROM memberships WHERE project_id = ? AND user_id = ?`, projectID, userID).Scan(&role)
	if errors.Is(err, sql.ErrNoRows) {
		return "", domain.ErrForbidden
	}
	return Role(role), err
}

func (s *Store) ListMembers(ctx context.Context, projectID int64) ([]Member, error) {
	rows, err := s.db.QueryContext(ctx, `
SELECT u.id, u.username, u.display_name, u.email, m.role
FROM memberships m
JOIN users u ON u.id = m.user_id
WHERE m.project_id = ?
ORDER BY m.role, u.username`, projectID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []Member
	for rows.Next() {
		var m Member
		var role string
		if err := rows.Scan(&m.UserID, &m.Username, &m.DisplayName, &m.Email, &role); err != nil {
			return nil, err
		}
		m.Role = Role(role)
		out = append(out, m)
	}
	if out == nil {
		out = []Member{}
	}
	return out, rows.Err()
}

func (s *Store) AddMember(ctx context.Context, projectID, userID int64, role Role) error {
	if !ValidRole(string(role)) {
		return domain.ErrInvalidInput
	}
	_, err := s.db.ExecContext(ctx, `
INSERT INTO memberships (project_id, user_id, role) VALUES (?, ?, ?)
ON DUPLICATE KEY UPDATE role = VALUES(role)`, projectID, userID, role)
	return err
}

func (s *Store) UpdateMemberRole(ctx context.Context, projectID, userID int64, role Role) error {
	if !ValidRole(string(role)) {
		return domain.ErrInvalidInput
	}
	res, err := s.db.ExecContext(ctx, `
UPDATE memberships SET role = ? WHERE project_id = ? AND user_id = ?`, role, projectID, userID)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (s *Store) RemoveMember(ctx context.Context, projectID, userID int64) error {
	// Prevent removing the last admin.
	var admins int
	_ = s.db.QueryRowContext(ctx, `
SELECT COUNT(1) FROM memberships WHERE project_id = ? AND role = 'admin'`, projectID).Scan(&admins)

	var role string
	err := s.db.QueryRowContext(ctx, `
SELECT role FROM memberships WHERE project_id = ? AND user_id = ?`, projectID, userID).Scan(&role)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.ErrNotFound
	}
	if err != nil {
		return err
	}
	if role == string(RoleAdmin) && admins <= 1 {
		return domain.ErrInvalidInput
	}

	res, err := s.db.ExecContext(ctx, `
DELETE FROM memberships WHERE project_id = ? AND user_id = ?`, projectID, userID)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (s *Store) FindUserIDByUsernameOrEmail(ctx context.Context, login string) (int64, error) {
	login = strings.TrimSpace(login)
	var id int64
	err := s.db.QueryRowContext(ctx, `
SELECT id FROM users WHERE username = ? OR email = ?`, login, strings.ToLower(login)).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, domain.ErrNotFound
	}
	return id, err
}

// FindUserIDByUsername resolves a username to its user id.
func (s *Store) FindUserIDByUsername(ctx context.Context, username string) (int64, error) {
	username = strings.TrimSpace(username)
	var id int64
	err := s.db.QueryRowContext(ctx, `SELECT id FROM users WHERE username = ?`, username).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, domain.ErrNotFound
	}
	return id, err
}

func nullIfEmpty(s string) any {
	if s == "" {
		return nil
	}
	return s
}
