package mysql

import (
	"context"
	"database/sql"
	"time"

	auth "github.com/starleapstudio/ai-devops/internal/api/auth/adapters/outbound"
	domainauth "github.com/starleapstudio/ai-devops/internal/api/auth/domain"
)

// UserRepository adapts the legacy auth.Store to the hexagonal UserRepository port.
type UserRepository struct {
	Store *auth.Store
}

func NewUserRepository(db *sql.DB) *UserRepository {
	return &UserRepository{Store: auth.NewStore(db)}
}

func (r *UserRepository) CreateUser(ctx context.Context, username, email, displayName, passwordHash string) (domainauth.User, error) {
	u, err := r.Store.CreateUser(ctx, username, email, displayName, passwordHash)
	return toDomainUser(u), err
}

func (r *UserRepository) GetUserByID(ctx context.Context, id int64) (domainauth.User, error) {
	u, err := r.Store.GetUserByID(ctx, id)
	return toDomainUser(u), err
}

func (r *UserRepository) GetUserByLogin(ctx context.Context, login string) (domainauth.User, error) {
	u, err := r.Store.GetUserByLogin(ctx, login)
	return toDomainUser(u), err
}

func (r *UserRepository) UpdateUser(ctx context.Context, id int64, displayName, email string) (domainauth.User, error) {
	u, err := r.Store.UpdateUser(ctx, id, displayName, email)
	return toDomainUser(u), err
}

func (r *UserRepository) CreatePAT(ctx context.Context, userID int64, name, tokenHash, tokenPrefix string, scopes []string, expiresAt *time.Time) (domainauth.PAT, error) {
	p, err := r.Store.CreatePAT(ctx, userID, name, tokenHash, tokenPrefix, scopes, expiresAt)
	return toDomainPAT(p), err
}

func (r *UserRepository) ListPATs(ctx context.Context, userID int64) ([]domainauth.PAT, error) {
	list, err := r.Store.ListPATs(ctx, userID)
	if err != nil {
		return nil, err
	}
	out := make([]domainauth.PAT, 0, len(list))
	for _, p := range list {
		out = append(out, toDomainPAT(p))
	}
	return out, nil
}

func (r *UserRepository) GetPAT(ctx context.Context, userID, id int64) (domainauth.PAT, error) {
	p, err := r.Store.GetPAT(ctx, userID, id)
	return toDomainPAT(p), err
}

func (r *UserRepository) DeletePAT(ctx context.Context, userID, id int64) error {
	return r.Store.DeletePAT(ctx, userID, id)
}

func (r *UserRepository) FindUserByPAT(ctx context.Context, tokenHash string) (domainauth.User, domainauth.PAT, error) {
	u, p, err := r.Store.FindUserByPAT(ctx, tokenHash)
	return toDomainUser(u), toDomainPAT(p), err
}

func (r *UserRepository) ListSSHKeys(ctx context.Context, userID int64) ([]domainauth.SSHKey, error) {
	list, err := r.Store.ListSSHKeys(ctx, userID)
	if err != nil {
		return nil, err
	}
	out := make([]domainauth.SSHKey, 0, len(list))
	for _, k := range list {
		out = append(out, domainauth.SSHKey{
			ID: k.ID, Title: k.Title, PublicKey: k.PublicKey, Fingerprint: k.Fingerprint, CreatedAt: k.CreatedAt,
		})
	}
	return out, nil
}

func (r *UserRepository) CreateSSHKey(ctx context.Context, userID int64, title, publicKey, fingerprint string) (domainauth.SSHKey, error) {
	k, err := r.Store.CreateSSHKey(ctx, userID, title, publicKey, fingerprint)
	if err != nil {
		return domainauth.SSHKey{}, err
	}
	return domainauth.SSHKey{
		ID: k.ID, Title: k.Title, PublicKey: k.PublicKey, Fingerprint: k.Fingerprint, CreatedAt: k.CreatedAt,
	}, nil
}

func (r *UserRepository) DeleteSSHKey(ctx context.Context, userID, id int64) error {
	return r.Store.DeleteSSHKey(ctx, userID, id)
}

func (r *UserRepository) FindUserBySSHFingerprint(ctx context.Context, fingerprint string) (domainauth.User, error) {
	u, err := r.Store.FindUserBySSHFingerprint(ctx, fingerprint)
	return toDomainUser(u), err
}

func toDomainUser(u auth.User) domainauth.User {
	return domainauth.User{
		ID: u.ID, Username: u.Username, Email: u.Email, DisplayName: u.DisplayName,
		CreatedAt: u.CreatedAt, UpdatedAt: u.UpdatedAt, PasswordHash: u.PasswordHash,
	}
}

func toDomainPAT(p auth.PAT) domainauth.PAT {
	return domainauth.PAT{
		ID: p.ID, Name: p.Name, TokenPrefix: p.TokenPrefix, Scopes: p.Scopes,
		ExpiresAt: p.ExpiresAt, LastUsedAt: p.LastUsedAt, CreatedAt: p.CreatedAt,
	}
}
