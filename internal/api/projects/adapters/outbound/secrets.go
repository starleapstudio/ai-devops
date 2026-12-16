package store

import (
	"context"
	"strings"

	domainprojects "github.com/starleapstudio/ai-devops/internal/api/projects/domain"
	"github.com/starleapstudio/ai-devops/internal/api/shared/domain"
)

func (s *Store) ListSecrets(ctx context.Context, projectID int64) ([]domainprojects.SecretMeta, error) {
	rows, err := s.db.QueryContext(ctx, `
SELECT id, project_id, name, created_at
FROM project_secrets WHERE project_id = ? ORDER BY name`, projectID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []domainprojects.SecretMeta
	for rows.Next() {
		var m domainprojects.SecretMeta
		if err := rows.Scan(&m.ID, &m.ProjectID, &m.Name, &m.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	if out == nil {
		out = []domainprojects.SecretMeta{}
	}
	return out, rows.Err()
}

func (s *Store) UpsertSecret(ctx context.Context, projectID int64, name string, valueEnc []byte) (domainprojects.SecretMeta, error) {
	name = strings.TrimSpace(name)
	_, err := s.db.ExecContext(ctx, `
INSERT INTO project_secrets (project_id, name, value_enc) VALUES (?, ?, ?)
ON DUPLICATE KEY UPDATE value_enc = VALUES(value_enc)`, projectID, name, valueEnc)
	if err != nil {
		return domainprojects.SecretMeta{}, err
	}
	var m domainprojects.SecretMeta
	err = s.db.QueryRowContext(ctx, `
SELECT id, project_id, name, created_at FROM project_secrets
WHERE project_id = ? AND name = ?`, projectID, name).Scan(&m.ID, &m.ProjectID, &m.Name, &m.CreatedAt)
	if err != nil {
		return domainprojects.SecretMeta{}, err
	}
	return m, nil
}

func (s *Store) DeleteSecret(ctx context.Context, projectID int64, name string) error {
	res, err := s.db.ExecContext(ctx, `
DELETE FROM project_secrets WHERE project_id = ? AND name = ?`, projectID, strings.TrimSpace(name))
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (s *Store) ListSecretCiphertexts(ctx context.Context, projectID int64) (map[string][]byte, error) {
	rows, err := s.db.QueryContext(ctx, `
SELECT name, value_enc FROM project_secrets WHERE project_id = ?`, projectID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string][]byte{}
	for rows.Next() {
		var name string
		var enc []byte
		if err := rows.Scan(&name, &enc); err != nil {
			return nil, err
		}
		out[name] = enc
	}
	return out, rows.Err()
}
