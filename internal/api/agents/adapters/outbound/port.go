package store

import (
	"context"
	"time"

	"github.com/starleapstudio/ai-devops/internal/api/shared/domain"
	interfaces "github.com/starleapstudio/ai-devops/internal/api/shared/ports"
)

// Compile-time proof: the outbound Store implements the AgentRepository port.
var _ interfaces.AgentRepository = (*Store)(nil)

// EnsureDefaultPool implements the port.
func (s *Store) EnsureDefaultPool(ctx context.Context) (interfaces.Pool, error) {
	p, err := s.ensureDefaultPool(ctx)
	return interfaces.Pool{ID: p.ID, Name: p.Name}, err
}

// CreateRegistrationToken implements the port.
func (s *Store) CreateRegistrationToken(ctx context.Context, poolID int64, ttl time.Duration) (interfaces.CreatedRegistrationToken, error) {
	tok, err := s.createRegistrationToken(ctx, poolID, ttl)
	if err != nil {
		return interfaces.CreatedRegistrationToken{}, err
	}
	return interfaces.CreatedRegistrationToken{
		RegistrationToken: interfaces.RegistrationToken{
			ID: tok.ID, PoolID: tok.PoolID, TokenPrefix: tok.TokenPrefix,
			ExpiresAt: tok.ExpiresAt, UsedAt: tok.UsedAt, CreatedAt: tok.CreatedAt,
		},
		Token: tok.Token,
	}, nil
}

// ListAgents implements the port.
func (s *Store) ListAgents(ctx context.Context) ([]interfaces.Agent, error) {
	list, err := s.listAgents(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]interfaces.Agent, 0, len(list))
	for _, a := range list {
		out = append(out, toPortAgent(a))
	}
	return out, nil
}

// Register implements the port.
func (s *Store) Register(ctx context.Context, regToken, name string, labels []string) (agent interfaces.Agent, token string, err error) {
	a, tok, err := s.register(ctx, regToken, name, labels)
	if err != nil {
		return interfaces.Agent{}, "", err
	}
	return toPortAgent(a), tok, nil
}

// GetAgent implements the port.
func (s *Store) GetAgent(ctx context.Context, id int64) (interfaces.Agent, error) {
	a, err := s.getAgent(ctx, id)
	if err != nil {
		return interfaces.Agent{}, err
	}
	return toPortAgent(a), nil
}

// FindByTokenHash implements the port.
func (s *Store) FindByTokenHash(ctx context.Context, hash string) (interfaces.Agent, error) {
	a, err := s.findByTokenHash(ctx, hash)
	if err != nil {
		return interfaces.Agent{}, err
	}
	return toPortAgent(a), nil
}

// Heartbeat implements the port.
func (s *Store) Heartbeat(ctx context.Context, agentID int64, status string) error {
	return s.heartbeat(ctx, agentID, status)
}

// MarkOfflineStale implements the port.
func (s *Store) MarkOfflineStale(ctx context.Context, timeoutSec int) error {
	return s.markOfflineStale(ctx, timeoutSec)
}

func toPortAgent(a Agent) interfaces.Agent {
	return interfaces.Agent{
		ID: a.ID, PoolID: a.PoolID, Name: a.Name, Labels: a.Labels,
		Status: a.Status, LastHeartbeatAt: a.LastHeartbeatAt, CreatedAt: a.CreatedAt,
	}
}

var _ = domain.ErrNotFound
