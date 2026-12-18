package application

import (
	"context"
	"errors"
	"strings"
	"time"

	domainauth "github.com/starleapstudio/ai-devops/internal/api/auth/domain"
	"github.com/starleapstudio/ai-devops/internal/api/shared/domain"
	interfaces "github.com/starleapstudio/ai-devops/internal/api/shared/ports"
)

type AuthService struct {
	Users  interfaces.UserRepository
	Hasher interfaces.PasswordHasher
	Tokens interfaces.TokenHasher
}

func NewAuthService(users interfaces.UserRepository, hasher interfaces.PasswordHasher, tokens interfaces.TokenHasher) *AuthService {
	return &AuthService{Users: users, Hasher: hasher, Tokens: tokens}
}

func (s *AuthService) Register(ctx context.Context, username, email, displayName, password string) (domainauth.User, error) {
	if err := domainauth.ValidateRegisterInput(username, email, password); err != nil {
		return domainauth.User{}, err
	}
	username = domainauth.NormalizeUsername(username)
	email = domainauth.NormalizeEmail(email)
	displayName = domainauth.NormalizeDisplayName(displayName, username)
	hash, err := s.Hasher.Hash(password)
	if err != nil {
		return domainauth.User{}, err
	}
	u, err := s.Users.CreateUser(ctx, username, email, displayName, hash)
	if err != nil {
		return domainauth.User{}, err
	}
	u.PasswordHash = ""
	return u, nil
}

func (s *AuthService) Login(ctx context.Context, login, password string) (domainauth.User, error) {
	login = domainauth.NormalizeUsername(login)
	if login == "" || password == "" {
		return domainauth.User{}, domain.ErrInvalidCreds
	}
	u, err := s.Users.GetUserByLogin(ctx, login)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return domainauth.User{}, domain.ErrInvalidCreds
		}
		return domainauth.User{}, err
	}
	if !s.Hasher.Check(u.PasswordHash, password) {
		return domainauth.User{}, domain.ErrInvalidCreds
	}
	u.PasswordHash = ""
	return u, nil
}

func (s *AuthService) GetMe(ctx context.Context, userID int64) (domainauth.User, error) {
	u, err := s.Users.GetUserByID(ctx, userID)
	if err != nil {
		return domainauth.User{}, err
	}
	u.PasswordHash = ""
	return u, nil
}

func (s *AuthService) UpdateMe(ctx context.Context, userID int64, displayName, email string) (domainauth.User, error) {
	u, err := s.Users.UpdateUser(ctx, userID, displayName, email)
	if err != nil {
		return domainauth.User{}, err
	}
	u.PasswordHash = ""
	return u, nil
}

func (s *AuthService) CreatePAT(ctx context.Context, userID int64, name string, scopes []string, expiresAt *time.Time) (domainauth.CreatedPAT, error) {
	name = domainauth.NormalizeUsername(name) // trim
	if name == "" {
		return domainauth.CreatedPAT{}, domain.ErrInvalidInput
	}
	if err := domainauth.ValidatePATScopes(scopes); err != nil {
		return domainauth.CreatedPAT{}, err
	}
	plain, hash, prefix, err := s.Tokens.NewPAT()
	if err != nil {
		return domainauth.CreatedPAT{}, err
	}
	p, err := s.Users.CreatePAT(ctx, userID, name, hash, prefix, scopes, expiresAt)
	if err != nil {
		return domainauth.CreatedPAT{}, err
	}
	return domainauth.CreatedPAT{PAT: p, Token: plain}, nil
}

func (s *AuthService) ListPATs(ctx context.Context, userID int64) ([]domainauth.PAT, error) {
	return s.Users.ListPATs(ctx, userID)
}

func (s *AuthService) DeletePAT(ctx context.Context, userID, id int64) error {
	return s.Users.DeletePAT(ctx, userID, id)
}

func (s *AuthService) AuthenticatePAT(ctx context.Context, plaintext string) (domainauth.User, domainauth.PAT, error) {
	if plaintext == "" {
		return domainauth.User{}, domainauth.PAT{}, domain.ErrUnauthorized
	}
	u, p, err := s.Users.FindUserByPAT(ctx, s.Tokens.Hash(plaintext))
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return domainauth.User{}, domainauth.PAT{}, domain.ErrUnauthorized
		}
		return domainauth.User{}, domainauth.PAT{}, err
	}
	u.PasswordHash = ""
	return u, p, nil
}

func (s *AuthService) ListSSHKeys(ctx context.Context, userID int64) ([]domainauth.SSHKey, error) {
	return s.Users.ListSSHKeys(ctx, userID)
}

func (s *AuthService) CreateSSHKey(ctx context.Context, userID int64, title, publicKey string) (domainauth.SSHKey, error) {
	norm, err := domainauth.NormalizeSSHPublicKey(publicKey)
	if err != nil {
		return domainauth.SSHKey{}, err
	}
	fp, err := domainauth.FingerprintSHA256(norm)
	if err != nil {
		return domainauth.SSHKey{}, err
	}
	title = domainauth.NormalizeSSHTitle(title)
	return s.Users.CreateSSHKey(ctx, userID, title, norm, fp)
}

func (s *AuthService) DeleteSSHKey(ctx context.Context, userID, id int64) error {
	return s.Users.DeleteSSHKey(ctx, userID, id)
}

// AuthenticateSSHFingerprint resolves a registered public-key fingerprint to its owner.
func (s *AuthService) AuthenticateSSHFingerprint(ctx context.Context, fingerprint string) (domainauth.User, error) {
	fingerprint = strings.TrimSpace(fingerprint)
	if fingerprint == "" {
		return domainauth.User{}, domain.ErrUnauthorized
	}
	u, err := s.Users.FindUserBySSHFingerprint(ctx, fingerprint)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return domainauth.User{}, domain.ErrUnauthorized
		}
		return domainauth.User{}, err
	}
	u.PasswordHash = ""
	return u, nil
}
