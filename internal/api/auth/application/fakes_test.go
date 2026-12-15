package application

import (
	"context"
	"sync"
	"time"

	"github.com/starleapstudio/ai-devops/internal/api/shared/domain"
	domainauth "github.com/starleapstudio/ai-devops/internal/api/auth/domain"
)

type fakeHasher struct{}

func (fakeHasher) Hash(password string) (string, error) { return "hash:" + password, nil }
func (fakeHasher) Check(hash, password string) bool     { return hash == "hash:"+password }

type fakeTokens struct{ n int }

func (t *fakeTokens) Hash(plaintext string) string { return "h:" + plaintext }
func (t *fakeTokens) NewPAT() (string, string, string, error) {
	t.n++
	p := "aidp_testtoken" + string(rune('0'+t.n))
	return p, "h:" + p, p[:12], nil
}
func (t *fakeTokens) NewAgentToken(prefix string) (string, string, string, error) {
	p := prefix + "agenttoken"
	return p, "h:" + p, p[:12], nil
}

type fakeUsers struct {
	mu      sync.Mutex
	users   map[int64]domainauth.User
	byLogin map[string]int64
	pats    map[int64]domainauth.PAT
	patHash map[string]int64
	next    int64
	nextPAT int64
}

func newFakeUsers() *fakeUsers {
	return &fakeUsers{
		users: map[int64]domainauth.User{}, byLogin: map[string]int64{},
		pats: map[int64]domainauth.PAT{}, patHash: map[string]int64{},
	}
}

func (f *fakeUsers) CreateUser(_ context.Context, username, email, displayName, passwordHash string) (domainauth.User, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if _, ok := f.byLogin[username]; ok {
		return domainauth.User{}, domain.ErrConflict
	}
	f.next++
	u := domainauth.User{ID: f.next, Username: username, Email: email, DisplayName: displayName, PasswordHash: passwordHash, CreatedAt: time.Now(), UpdatedAt: time.Now()}
	f.users[u.ID] = u
	f.byLogin[username] = u.ID
	f.byLogin[email] = u.ID
	return u, nil
}

func (f *fakeUsers) GetUserByID(_ context.Context, id int64) (domainauth.User, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	u, ok := f.users[id]
	if !ok {
		return domainauth.User{}, domain.ErrNotFound
	}
	return u, nil
}

func (f *fakeUsers) GetUserByLogin(_ context.Context, login string) (domainauth.User, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	id, ok := f.byLogin[login]
	if !ok {
		return domainauth.User{}, domain.ErrNotFound
	}
	return f.users[id], nil
}

func (f *fakeUsers) UpdateUser(ctx context.Context, id int64, displayName, email string) (domainauth.User, error) {
	u, err := f.GetUserByID(ctx, id)
	if err != nil {
		return domainauth.User{}, err
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if displayName != "" {
		u.DisplayName = displayName
	}
	if email != "" {
		u.Email = email
	}
	f.users[id] = u
	return u, nil
}

func (f *fakeUsers) CreatePAT(_ context.Context, userID int64, name, tokenHash, tokenPrefix string, scopes []string, expiresAt *time.Time) (domainauth.PAT, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.nextPAT++
	p := domainauth.PAT{ID: f.nextPAT, Name: name, TokenPrefix: tokenPrefix, Scopes: scopes, ExpiresAt: expiresAt, CreatedAt: time.Now()}
	f.pats[p.ID] = p
	f.patHash[tokenHash] = p.ID
	_ = userID
	return p, nil
}

func (f *fakeUsers) ListPATs(_ context.Context, userID int64) ([]domainauth.PAT, error) {
	_ = userID
	f.mu.Lock()
	defer f.mu.Unlock()
	var out []domainauth.PAT
	for _, p := range f.pats {
		out = append(out, p)
	}
	return out, nil
}

func (f *fakeUsers) GetPAT(_ context.Context, userID, id int64) (domainauth.PAT, error) {
	_ = userID
	f.mu.Lock()
	defer f.mu.Unlock()
	p, ok := f.pats[id]
	if !ok {
		return domainauth.PAT{}, domain.ErrNotFound
	}
	return p, nil
}

func (f *fakeUsers) DeletePAT(_ context.Context, userID, id int64) error {
	_ = userID
	f.mu.Lock()
	defer f.mu.Unlock()
	if _, ok := f.pats[id]; !ok {
		return domain.ErrNotFound
	}
	delete(f.pats, id)
	return nil
}

func (f *fakeUsers) FindUserByPAT(_ context.Context, tokenHash string) (domainauth.User, domainauth.PAT, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	pid, ok := f.patHash[tokenHash]
	if !ok {
		return domainauth.User{}, domainauth.PAT{}, domain.ErrNotFound
	}
	p := f.pats[pid]
	for _, u := range f.users {
		return u, p, nil
	}
	return domainauth.User{}, domainauth.PAT{}, domain.ErrNotFound
}

