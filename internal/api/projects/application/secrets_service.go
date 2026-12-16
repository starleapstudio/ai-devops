package application

import (
	"context"
	"strings"

	domainprojects "github.com/starleapstudio/ai-devops/internal/api/projects/domain"
	"github.com/starleapstudio/ai-devops/internal/api/shared/domain"
	interfaces "github.com/starleapstudio/ai-devops/internal/api/shared/ports"
)

// SecretsService manages project-level secrets (admin CRUD; decrypt for agents).
type SecretsService struct {
	Projects *ProjectsService
	Store    interfaces.SecretRepository
	Cipher   interfaces.SecretCipher
}

func NewSecretsService(projects *ProjectsService, store interfaces.SecretRepository, cipher interfaces.SecretCipher) *SecretsService {
	return &SecretsService{Projects: projects, Store: store, Cipher: cipher}
}

func (s *SecretsService) List(ctx context.Context, projectKey string, userID int64) ([]domainprojects.SecretMeta, error) {
	p, err := s.Projects.GetForUser(ctx, projectKey, userID)
	if err != nil {
		return nil, err
	}
	return s.Store.ListSecrets(ctx, p.ID)
}

func (s *SecretsService) Upsert(ctx context.Context, projectKey string, userID int64, name, value string) (domainprojects.SecretMeta, error) {
	p, err := s.Projects.RequireAdmin(ctx, projectKey, userID)
	if err != nil {
		return domainprojects.SecretMeta{}, err
	}
	name = strings.TrimSpace(name)
	if err := domainprojects.ValidateSecretName(name); err != nil {
		return domainprojects.SecretMeta{}, err
	}
	if err := domainprojects.ValidateSecretValue(value); err != nil {
		return domainprojects.SecretMeta{}, err
	}
	enc, err := s.Cipher.EncryptString(value)
	if err != nil {
		return domainprojects.SecretMeta{}, err
	}
	return s.Store.UpsertSecret(ctx, p.ID, name, enc)
}

func (s *SecretsService) Delete(ctx context.Context, projectKey string, userID int64, name string) error {
	p, err := s.Projects.RequireAdmin(ctx, projectKey, userID)
	if err != nil {
		return err
	}
	return s.Store.DeleteSecret(ctx, p.ID, strings.TrimSpace(name))
}

// PlaintextMap decrypts all secrets for a project (agent inject / log redact).
func (s *SecretsService) PlaintextMap(ctx context.Context, projectID int64) (map[string]string, error) {
	if s == nil || s.Store == nil || s.Cipher == nil {
		return map[string]string{}, nil
	}
	cts, err := s.Store.ListSecretCiphertexts(ctx, projectID)
	if err != nil {
		return nil, err
	}
	out := make(map[string]string, len(cts))
	for name, enc := range cts {
		pt, err := s.Cipher.DecryptString(enc)
		if err != nil {
			return nil, err
		}
		out[name] = pt
	}
	return out, nil
}

// PlaintextValues returns just the secret values for redaction.
func (s *SecretsService) PlaintextValues(ctx context.Context, projectID int64) ([]string, error) {
	m, err := s.PlaintextMap(ctx, projectID)
	if err != nil {
		return nil, err
	}
	vals := make([]string, 0, len(m))
	for _, v := range m {
		if strings.TrimSpace(v) != "" {
			vals = append(vals, v)
		}
	}
	return vals, nil
}

// ResolveProjectID looks up a project by key (for agent paths without membership).
func (s *SecretsService) ResolveProjectID(ctx context.Context, projectKey string) (int64, error) {
	if s == nil || s.Projects == nil {
		return 0, domain.ErrNotFound
	}
	p, err := s.Projects.Projects.GetByKey(ctx, projectKey)
	if err != nil {
		return 0, err
	}
	return p.ID, nil
}
