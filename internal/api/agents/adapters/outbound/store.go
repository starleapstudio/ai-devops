package store

import (
	"github.com/starleapstudio/ai-devops/internal/api/shared/crypto"
	"github.com/starleapstudio/ai-devops/internal/api/shared/domain"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"strings"
	"time"

)

type Store struct {
	db *sql.DB
}

func NewStore(db *sql.DB) *Store {
	return &Store{db: db}
}

type Pool struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

type Agent struct {
	ID              int64      `json:"id"`
	PoolID          int64      `json:"poolId"`
	Name            string     `json:"name"`
	Labels          []string   `json:"labels"`
	Status          string     `json:"status"`
	LastHeartbeatAt *time.Time `json:"lastHeartbeatAt,omitempty"`
	CreatedAt       time.Time  `json:"createdAt"`
}

type RegistrationToken struct {
	ID          int64      `json:"id"`
	PoolID      int64      `json:"poolId"`
	TokenPrefix string     `json:"tokenPrefix"`
	ExpiresAt   *time.Time `json:"expiresAt,omitempty"`
	UsedAt      *time.Time `json:"usedAt,omitempty"`
	CreatedAt   time.Time  `json:"createdAt"`
}

type CreatedRegistrationToken struct {
	RegistrationToken
	Token string `json:"token"`
}

func (s *Store) ensureDefaultPool(ctx context.Context) (Pool, error) {
	var p Pool
	err := s.db.QueryRowContext(ctx, `SELECT id, name FROM agent_pools WHERE name='default'`).Scan(&p.ID, &p.Name)
	if err == nil {
		return p, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return Pool{}, err
	}
	res, err := s.db.ExecContext(ctx, `INSERT INTO agent_pools (name) VALUES ('default')`)
	if err != nil {
		// race: another inserter
		err2 := s.db.QueryRowContext(ctx, `SELECT id, name FROM agent_pools WHERE name='default'`).Scan(&p.ID, &p.Name)
		return p, err2
	}
	id, _ := res.LastInsertId()
	return Pool{ID: id, Name: "default"}, nil
}

func (s *Store) createRegistrationToken(ctx context.Context, poolID int64, ttl time.Duration) (CreatedRegistrationToken, error) {
	plaintext, hash, prefix, err := NewAgentToken("reg_")
	if err != nil {
		return CreatedRegistrationToken{}, err
	}
	var expires any
	var expPtr *time.Time
	if ttl > 0 {
		t := time.Now().Add(ttl)
		expPtr = &t
		expires = t
	}
	res, err := s.db.ExecContext(ctx, `
INSERT INTO agent_registration_tokens (pool_id, token_hash, token_prefix, expires_at)
VALUES (?, ?, ?, ?)`, poolID, hash, prefix, expires)
	if err != nil {
		return CreatedRegistrationToken{}, err
	}
	id, _ := res.LastInsertId()
	return CreatedRegistrationToken{
		RegistrationToken: RegistrationToken{
			ID: id, PoolID: poolID, TokenPrefix: prefix, ExpiresAt: expPtr, CreatedAt: time.Now(),
		},
		Token: plaintext,
	}, nil
}

func (s *Store) listAgents(ctx context.Context) ([]Agent, error) {
	rows, err := s.db.QueryContext(ctx, `
SELECT id, pool_id, name, labels, status, last_heartbeat_at, created_at
FROM agents ORDER BY id DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Agent
	for rows.Next() {
		a, err := scanAgent(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	if out == nil {
		out = []Agent{}
	}
	return out, rows.Err()
}

func (s *Store) register(ctx context.Context, regToken, name string, labels []string) (Agent, string, error) {
	name = strings.TrimSpace(name)
	if name == "" || regToken == "" {
		return Agent{}, "", domain.ErrInvalidInput
	}
	if labels == nil {
		labels = []string{}
	}
	hash := crypto.NewTokenHasher().Hash(regToken)
	var tokID, poolID int64
	var usedAt sql.NullTime
	var expires sql.NullTime
	err := s.db.QueryRowContext(ctx, `
SELECT id, pool_id, used_at, expires_at FROM agent_registration_tokens WHERE token_hash=?`, hash).
		Scan(&tokID, &poolID, &usedAt, &expires)
	if errors.Is(err, sql.ErrNoRows) {
		return Agent{}, "", domain.ErrUnauthorized
	}
	if err != nil {
		return Agent{}, "", err
	}
	if usedAt.Valid {
		return Agent{}, "", domain.ErrConflict
	}
	if expires.Valid && time.Now().After(expires.Time) {
		return Agent{}, "", domain.ErrUnauthorized
	}

	agentPlain, agentHash, _, err := NewAgentToken("agnt_")
	if err != nil {
		return Agent{}, "", err
	}
	labelsJSON, _ := json.Marshal(labels)

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return Agent{}, "", err
	}
	defer func() { _ = tx.Rollback() }()

	res, err := tx.ExecContext(ctx, `
UPDATE agent_registration_tokens SET used_at=CURRENT_TIMESTAMP(3)
WHERE id=? AND used_at IS NULL`, tokID)
	if err != nil {
		return Agent{}, "", err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return Agent{}, "", domain.ErrConflict
	}

	ares, err := tx.ExecContext(ctx, `
INSERT INTO agents (pool_id, name, labels, status, token_hash, last_heartbeat_at)
VALUES (?, ?, ?, 'offline', ?, NULL)`, poolID, name, string(labelsJSON), agentHash)
	if err != nil {
		return Agent{}, "", err
	}
	aid, _ := ares.LastInsertId()
	if err := tx.Commit(); err != nil {
		return Agent{}, "", err
	}
	a, err := s.getAgent(ctx, aid)
	return a, agentPlain, err
}

func (s *Store) getAgent(ctx context.Context, id int64) (Agent, error) {
	row := s.db.QueryRowContext(ctx, `
SELECT id, pool_id, name, labels, status, last_heartbeat_at, created_at
FROM agents WHERE id=?`, id)
	return scanAgent(row)
}

func (s *Store) findByTokenHash(ctx context.Context, hash string) (Agent, error) {
	row := s.db.QueryRowContext(ctx, `
SELECT id, pool_id, name, labels, status, last_heartbeat_at, created_at
FROM agents WHERE token_hash=?`, hash)
	a, err := scanAgent(row)
	if errors.Is(err, sql.ErrNoRows) {
		return Agent{}, domain.ErrUnauthorized
	}
	return a, err
}

func (s *Store) heartbeat(ctx context.Context, agentID int64, status string) error {
	if status != "online" && status != "busy" && status != "offline" {
		status = "online"
	}
	_, err := s.db.ExecContext(ctx, `
UPDATE agents SET status=?, last_heartbeat_at=CURRENT_TIMESTAMP(3) WHERE id=?`, status, agentID)
	return err
}

func (s *Store) markOfflineStale(ctx context.Context, timeoutSec int) error {
	_, err := s.db.ExecContext(ctx, `
UPDATE agents SET status='offline'
WHERE status IN ('online','busy')
  AND (last_heartbeat_at IS NULL OR last_heartbeat_at < (UTC_TIMESTAMP(3) - INTERVAL ? SECOND))`, timeoutSec)
	return err
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanAgent(row rowScanner) (Agent, error) {
	var a Agent
	var labelsRaw []byte
	var hb sql.NullTime
	err := row.Scan(&a.ID, &a.PoolID, &a.Name, &labelsRaw, &a.Status, &hb, &a.CreatedAt)
	if err != nil {
		return Agent{}, err
	}
	_ = json.Unmarshal(labelsRaw, &a.Labels)
	if a.Labels == nil {
		a.Labels = []string{}
	}
	if hb.Valid {
		t := hb.Time
		a.LastHeartbeatAt = &t
	}
	return a, nil
}
