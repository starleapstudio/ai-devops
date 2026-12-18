package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"

	"github.com/starleapstudio/ai-devops/internal/api/shared/domain"
	"strings"
	"time"
)

var (
	ErrNotFound     = domain.ErrNotFound
	ErrConflict     = domain.ErrConflict
	ErrInvalidCreds = domain.ErrInvalidCreds
	ErrInvalidInput = domain.ErrInvalidInput
	ErrUnauthorized = domain.ErrUnauthorized
	ErrForbidden    = domain.ErrForbidden
)

type Store struct {
	db *sql.DB
}

func NewStore(db *sql.DB) *Store {
	return &Store{db: db}
}

func (s *Store) CreateUser(ctx context.Context, username, email, displayName, passwordHash string) (User, error) {
	username = strings.TrimSpace(username)
	email = strings.TrimSpace(strings.ToLower(email))
	displayName = strings.TrimSpace(displayName)
	if username == "" || email == "" || passwordHash == "" {
		return User{}, ErrInvalidInput
	}
	if displayName == "" {
		displayName = username
	}

	res, err := s.db.ExecContext(ctx, `
INSERT INTO users (username, email, password_hash, display_name)
VALUES (?, ?, ?, ?)`, username, email, passwordHash, displayName)
	if err != nil {
		if isDuplicate(err) {
			return User{}, ErrConflict
		}
		return User{}, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return User{}, err
	}
	return s.GetUserByID(ctx, id)
}

func (s *Store) GetUserByID(ctx context.Context, id int64) (User, error) {
	var u User
	err := s.db.QueryRowContext(ctx, `
SELECT id, username, email, password_hash, display_name, created_at, updated_at
FROM users WHERE id = ?`, id).Scan(
		&u.ID, &u.Username, &u.Email, &u.PasswordHash, &u.DisplayName, &u.CreatedAt, &u.UpdatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return User{}, ErrNotFound
	}
	return u, err
}

func (s *Store) GetUserByLogin(ctx context.Context, login string) (User, error) {
	login = strings.TrimSpace(login)
	var u User
	err := s.db.QueryRowContext(ctx, `
SELECT id, username, email, password_hash, display_name, created_at, updated_at
FROM users WHERE username = ? OR email = ?`, login, strings.ToLower(login)).Scan(
		&u.ID, &u.Username, &u.Email, &u.PasswordHash, &u.DisplayName, &u.CreatedAt, &u.UpdatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return User{}, ErrNotFound
	}
	return u, err
}

func (s *Store) UpdateUser(ctx context.Context, id int64, displayName, email string) (User, error) {
	displayName = strings.TrimSpace(displayName)
	email = strings.TrimSpace(strings.ToLower(email))
	if displayName == "" && email == "" {
		return s.GetUserByID(ctx, id)
	}

	u, err := s.GetUserByID(ctx, id)
	if err != nil {
		return User{}, err
	}
	if displayName == "" {
		displayName = u.DisplayName
	}
	if email == "" {
		email = u.Email
	}
	_, err = s.db.ExecContext(ctx, `
UPDATE users SET display_name = ?, email = ? WHERE id = ?`, displayName, email, id)
	if err != nil {
		if isDuplicate(err) {
			return User{}, ErrConflict
		}
		return User{}, err
	}
	return s.GetUserByID(ctx, id)
}

func (s *Store) CreatePAT(ctx context.Context, userID int64, name, tokenHash, tokenPrefix string, scopes []string, expiresAt *time.Time) (PAT, error) {
	name = strings.TrimSpace(name)
	if name == "" || tokenHash == "" || tokenPrefix == "" {
		return PAT{}, ErrInvalidInput
	}
	if scopes == nil {
		scopes = []string{}
	}
	scopesJSON, err := json.Marshal(scopes)
	if err != nil {
		return PAT{}, err
	}
	res, err := s.db.ExecContext(ctx, `
INSERT INTO pats (user_id, name, token_hash, token_prefix, scopes, expires_at)
VALUES (?, ?, ?, ?, ?, ?)`, userID, name, tokenHash, tokenPrefix, scopesJSON, expiresAt)
	if err != nil {
		return PAT{}, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return PAT{}, err
	}
	return s.GetPAT(ctx, userID, id)
}

func (s *Store) ListPATs(ctx context.Context, userID int64) ([]PAT, error) {
	rows, err := s.db.QueryContext(ctx, `
SELECT id, name, token_prefix, scopes, expires_at, last_used_at, created_at
FROM pats WHERE user_id = ? ORDER BY id DESC`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []PAT
	for rows.Next() {
		p, err := scanPAT(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	if out == nil {
		out = []PAT{}
	}
	return out, rows.Err()
}

func (s *Store) GetPAT(ctx context.Context, userID, id int64) (PAT, error) {
	row := s.db.QueryRowContext(ctx, `
SELECT id, name, token_prefix, scopes, expires_at, last_used_at, created_at
FROM pats WHERE user_id = ? AND id = ?`, userID, id)
	p, err := scanPAT(row)
	if errors.Is(err, sql.ErrNoRows) {
		return PAT{}, ErrNotFound
	}
	return p, err
}

func (s *Store) DeletePAT(ctx context.Context, userID, id int64) error {
	res, err := s.db.ExecContext(ctx, `DELETE FROM pats WHERE user_id = ? AND id = ?`, userID, id)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *Store) FindUserByPAT(ctx context.Context, tokenHash string) (User, PAT, error) {
	var (
		u      User
		p      PAT
		scopes []byte
	)
	err := s.db.QueryRowContext(ctx, `
SELECT u.id, u.username, u.email, u.password_hash, u.display_name, u.created_at, u.updated_at,
       p.id, p.name, p.token_prefix, p.scopes, p.expires_at, p.last_used_at, p.created_at
FROM pats p
JOIN users u ON u.id = p.user_id
WHERE p.token_hash = ?`, tokenHash).Scan(
		&u.ID, &u.Username, &u.Email, &u.PasswordHash, &u.DisplayName, &u.CreatedAt, &u.UpdatedAt,
		&p.ID, &p.Name, &p.TokenPrefix, &scopes, &p.ExpiresAt, &p.LastUsedAt, &p.CreatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return User{}, PAT{}, ErrNotFound
	}
	if err != nil {
		return User{}, PAT{}, err
	}
	_ = json.Unmarshal(scopes, &p.Scopes)
	if p.Scopes == nil {
		p.Scopes = []string{}
	}
	if p.ExpiresAt != nil && p.ExpiresAt.Before(time.Now()) {
		return User{}, PAT{}, ErrUnauthorized
	}
	_, _ = s.db.ExecContext(ctx, `UPDATE pats SET last_used_at = CURRENT_TIMESTAMP(3) WHERE id = ?`, p.ID)
	return u, p, nil
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanPAT(row rowScanner) (PAT, error) {
	var (
		p      PAT
		scopes []byte
	)
	err := row.Scan(&p.ID, &p.Name, &p.TokenPrefix, &scopes, &p.ExpiresAt, &p.LastUsedAt, &p.CreatedAt)
	if err != nil {
		return PAT{}, err
	}
	_ = json.Unmarshal(scopes, &p.Scopes)
	if p.Scopes == nil {
		p.Scopes = []string{}
	}
	return p, nil
}

func isDuplicate(err error) bool {
	if err == nil {
		return false
	}
	msg := err.Error()
	return strings.Contains(msg, "Duplicate") || strings.Contains(msg, "1062")
}

type SSHKey struct {
	ID          int64
	Title       string
	PublicKey   string
	Fingerprint string
	CreatedAt   time.Time
}

func (s *Store) ListSSHKeys(ctx context.Context, userID int64) ([]SSHKey, error) {
	rows, err := s.db.QueryContext(ctx, `
SELECT id, title, public_key, fingerprint, created_at
FROM ssh_keys WHERE user_id = ? ORDER BY id DESC`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []SSHKey
	for rows.Next() {
		var k SSHKey
		if err := rows.Scan(&k.ID, &k.Title, &k.PublicKey, &k.Fingerprint, &k.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, k)
	}
	if out == nil {
		out = []SSHKey{}
	}
	return out, rows.Err()
}

func (s *Store) CreateSSHKey(ctx context.Context, userID int64, title, publicKey, fingerprint string) (SSHKey, error) {
	res, err := s.db.ExecContext(ctx, `
INSERT INTO ssh_keys (user_id, title, public_key, fingerprint)
VALUES (?, ?, ?, ?)`, userID, title, publicKey, fingerprint)
	if err != nil {
		if isDuplicate(err) {
			return SSHKey{}, ErrConflict
		}
		return SSHKey{}, err
	}
	id, _ := res.LastInsertId()
	row := s.db.QueryRowContext(ctx, `
SELECT id, title, public_key, fingerprint, created_at FROM ssh_keys WHERE id = ? AND user_id = ?`, id, userID)
	var k SSHKey
	if err := row.Scan(&k.ID, &k.Title, &k.PublicKey, &k.Fingerprint, &k.CreatedAt); err != nil {
		return SSHKey{}, err
	}
	return k, nil
}

func (s *Store) DeleteSSHKey(ctx context.Context, userID, id int64) error {
	res, err := s.db.ExecContext(ctx, `DELETE FROM ssh_keys WHERE id = ? AND user_id = ?`, id, userID)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *Store) FindUserBySSHFingerprint(ctx context.Context, fingerprint string) (User, error) {
	var userID int64
	err := s.db.QueryRowContext(ctx, `SELECT user_id FROM ssh_keys WHERE fingerprint = ?`, fingerprint).Scan(&userID)
	if errors.Is(err, sql.ErrNoRows) {
		return User{}, ErrNotFound
	}
	if err != nil {
		return User{}, err
	}
	return s.GetUserByID(ctx, userID)
}
