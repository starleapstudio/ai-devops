package store

import (
	"context"
	"database/sql"
	"errors"
	"strings"

	"github.com/starleapstudio/ai-devops/internal/api/shared/domain"
	interfaces "github.com/starleapstudio/ai-devops/internal/api/shared/ports"
)

func (s *Store) GetRepoPermission(ctx context.Context, repoID, userID int64) (level string, ok bool, err error) {
	var lvl string
	err = s.db.QueryRowContext(ctx, `
SELECT level FROM repo_permissions WHERE repo_id = ? AND user_id = ?`, repoID, userID).Scan(&lvl)
	if errors.Is(err, sql.ErrNoRows) {
		return "", false, nil
	}
	if err != nil {
		return "", false, err
	}
	return lvl, true, nil
}

func (s *Store) ListRepoPermissions(ctx context.Context, repoID int64) ([]interfaces.RepoPermission, error) {
	rows, err := s.db.QueryContext(ctx, `
SELECT rp.repo_id, rp.user_id, u.username, COALESCE(u.display_name,''), rp.level
FROM repo_permissions rp
JOIN users u ON u.id = rp.user_id
WHERE rp.repo_id = ?
ORDER BY u.username`, repoID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []interfaces.RepoPermission
	for rows.Next() {
		var p interfaces.RepoPermission
		if err := rows.Scan(&p.RepoID, &p.UserID, &p.Username, &p.DisplayName, &p.Level); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	if out == nil {
		out = []interfaces.RepoPermission{}
	}
	return out, rows.Err()
}

func (s *Store) SetRepoPermission(ctx context.Context, repoID, userID int64, level string) error {
	level = strings.TrimSpace(level)
	_, err := s.db.ExecContext(ctx, `
INSERT INTO repo_permissions (repo_id, user_id, level) VALUES (?, ?, ?)
ON DUPLICATE KEY UPDATE level = VALUES(level)`, repoID, userID, level)
	return err
}

func (s *Store) DeleteRepoPermission(ctx context.Context, repoID, userID int64) error {
	res, err := s.db.ExecContext(ctx, `
DELETE FROM repo_permissions WHERE repo_id = ? AND user_id = ?`, repoID, userID)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return domain.ErrNotFound
	}
	return nil
}
