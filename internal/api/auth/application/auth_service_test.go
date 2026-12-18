package application

import (
	"context"
	"testing"

	"github.com/starleapstudio/ai-devops/internal/api/shared/domain"
)

func TestAuthService_RegisterLoginPAT(t *testing.T) {
	users := newFakeUsers()
	svc := NewAuthService(users, fakeHasher{}, &fakeTokens{})

	_, err := svc.Register(context.Background(), "bad!", "x", "", "Password1")
	if err != domain.ErrInvalidInput {
		t.Fatalf("expected invalid input, got %v", err)
	}

	u, err := svc.Register(context.Background(), "alice", "a@b.com", "", "Password1")
	if err != nil || u.ID == 0 || u.PasswordHash != "" {
		t.Fatalf("%+v %v", u, err)
	}

	_, err = svc.Register(context.Background(), "alice", "a2@b.com", "", "Password1")
	if err != domain.ErrConflict {
		t.Fatalf("conflict: %v", err)
	}

	_, err = svc.Login(context.Background(), "alice", "wrong")
	if err != domain.ErrInvalidCreds {
		t.Fatal(err)
	}
	u2, err := svc.Login(context.Background(), "alice", "Password1")
	if err != nil || u2.Username != "alice" {
		t.Fatal(err)
	}

	me, err := svc.GetMe(context.Background(), u.ID)
	if err != nil || me.Email != "a@b.com" {
		t.Fatal(err)
	}
	me, err = svc.UpdateMe(context.Background(), u.ID, "Alice", "a@b.com")
	if err != nil || me.DisplayName != "Alice" {
		t.Fatal(err)
	}

	pat, err := svc.CreatePAT(context.Background(), u.ID, "ci", []string{"repo:read"}, nil)
	if err != nil || pat.Token == "" {
		t.Fatal(err)
	}
	_, err = svc.CreatePAT(context.Background(), u.ID, "x", []string{"bad"}, nil)
	if err != domain.ErrInvalidInput {
		t.Fatal(err)
	}
	key := "ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAIC4o1fiJ9x2ubtOmFE8vQBYjsEmraehMiYFtcQLk6QdY test@ai-devops"
	ssh, err := svc.CreateSSHKey(context.Background(), u.ID, "laptop", key)
	if err != nil || ssh.Fingerprint == "" {
		t.Fatal(err, ssh)
	}
	keys, err := svc.ListSSHKeys(context.Background(), u.ID)
	if err != nil || len(keys) != 1 {
		t.Fatal(err, keys)
	}
	if err := svc.DeleteSSHKey(context.Background(), u.ID, ssh.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.CreateSSHKey(context.Background(), u.ID, "bad", "not-a-key"); err != domain.ErrInvalidInput {
		t.Fatal(err)
	}
	ssh2, err := svc.CreateSSHKey(context.Background(), u.ID, "ci", key)
	if err != nil {
		t.Fatal(err)
	}
	got, err := svc.AuthenticateSSHFingerprint(context.Background(), ssh2.Fingerprint)
	if err != nil || got.ID != u.ID || got.PasswordHash != "" {
		t.Fatal(err, got)
	}
	if _, err := svc.AuthenticateSSHFingerprint(context.Background(), ""); err != domain.ErrUnauthorized {
		t.Fatal(err)
	}
	if _, err := svc.AuthenticateSSHFingerprint(context.Background(), "SHA256:missing"); err != domain.ErrUnauthorized {
		t.Fatal(err)
	}

	list, err := svc.ListPATs(context.Background(), u.ID)
	if err != nil || len(list) == 0 {
		t.Fatal(err)
	}
	au, ap, err := svc.AuthenticatePAT(context.Background(), pat.Token)
	if err != nil || au.ID != u.ID || ap.ID == 0 {
		t.Fatal(err)
	}
	if _, _, err := svc.AuthenticatePAT(context.Background(), ""); err != domain.ErrUnauthorized {
		t.Fatal(err)
	}
	if err := svc.DeletePAT(context.Background(), u.ID, pat.ID); err != nil {
		t.Fatal(err)
	}
}
