package application

import (
	"context"
	"testing"

	"github.com/starleapstudio/ai-devops/internal/api/shared/domain"
)

func TestAuthErrorPaths(t *testing.T) {
	svc := NewAuthService(newFakeUsers(), fakeHasher{}, &fakeTokens{})
	if _, err := svc.Login(context.Background(), "", ""); err != domain.ErrInvalidCreds {
		t.Fatal(err)
	}
	if _, err := svc.Login(context.Background(), "missing", "x"); err != domain.ErrInvalidCreds {
		t.Fatal(err)
	}
	if _, err := svc.CreatePAT(context.Background(), 1, " ", nil, nil); err != domain.ErrInvalidInput {
		t.Fatal(err)
	}
	if _, _, err := svc.AuthenticatePAT(context.Background(), "nope"); err != domain.ErrUnauthorized {
		t.Fatal(err)
	}
	if _, err := svc.AuthenticateSSHFingerprint(context.Background(), " "); err != domain.ErrUnauthorized {
		t.Fatal(err)
	}
}
