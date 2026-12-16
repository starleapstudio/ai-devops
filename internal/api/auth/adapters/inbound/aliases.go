package auth

import (
	"time"

	domainauth "github.com/starleapstudio/ai-devops/internal/api/auth/domain"
)

// User is the HTTP wire DTO for the authenticated user (json tags only here).
type User struct {
	ID           int64     `json:"id"`
	Username     string    `json:"username"`
	Email        string    `json:"email"`
	DisplayName  string    `json:"displayName"`
	CreatedAt    time.Time `json:"createdAt"`
	UpdatedAt    time.Time `json:"updatedAt"`
}

// PAT is the HTTP wire DTO for a personal access token.
type PAT struct {
	ID          int64      `json:"id"`
	Name        string     `json:"name"`
	TokenPrefix string     `json:"tokenPrefix"`
	Scopes      []string   `json:"scopes"`
	ExpiresAt   *time.Time `json:"expiresAt,omitempty"`
	LastUsedAt  *time.Time `json:"lastUsedAt,omitempty"`
	CreatedAt   time.Time  `json:"createdAt"`
}

// CreatedPAT is the HTTP wire DTO for a freshly minted PAT (token shown once).
type CreatedPAT struct {
	PAT
	Token string `json:"token"`
}

func toWireUser(u domainauth.User) User {
	return User{
		ID: u.ID, Username: u.Username, Email: u.Email, DisplayName: u.DisplayName,
		CreatedAt: u.CreatedAt, UpdatedAt: u.UpdatedAt,
	}
}

func toWirePAT(p domainauth.PAT) PAT {
	return PAT{
		ID: p.ID, Name: p.Name, TokenPrefix: p.TokenPrefix, Scopes: p.Scopes,
		ExpiresAt: p.ExpiresAt, LastUsedAt: p.LastUsedAt, CreatedAt: p.CreatedAt,
	}
}

func toWireCreatedPAT(p domainauth.CreatedPAT) CreatedPAT {
	return CreatedPAT{PAT: toWirePAT(p.PAT), Token: p.Token}
}

// SSHKey is the HTTP wire DTO for a stored SSH public key.
type SSHKey struct {
	ID          int64     `json:"id"`
	Title       string    `json:"title"`
	PublicKey   string    `json:"publicKey"`
	Fingerprint string    `json:"fingerprint"`
	CreatedAt   time.Time `json:"createdAt"`
}

func toWireSSHKey(k domainauth.SSHKey) SSHKey {
	return SSHKey{
		ID: k.ID, Title: k.Title, PublicKey: k.PublicKey, Fingerprint: k.Fingerprint, CreatedAt: k.CreatedAt,
	}
}

func toWireUsers(items []domainauth.User) []User {
	out := make([]User, 0, len(items))
	for _, u := range items {
		out = append(out, toWireUser(u))
	}
	return out
}
