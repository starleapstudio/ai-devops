package auth

import (
	"testing"

	"github.com/starleapstudio/ai-devops/internal/api/shared/domain"
)

func TestValidateRegisterInput(t *testing.T) {
	cases := []struct {
		name, user, email, pass string
		wantErr                 bool
	}{
		{"ok", "alice", "a@b.com", "Password1", false},
		{"short user", "a", "a@b.com", "Password1", true},
		{"bad email", "alice", "nope", "Password1", true},
		{"short pass", "alice", "a@b.com", "short", true},
		{"empty", "", "", "", true},
		{"bad username chars", "alice!", "a@b.com", "Password1", true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := ValidateRegisterInput(tc.user, tc.email, tc.pass)
			if tc.wantErr && err == nil {
				t.Fatalf("expected error")
			}
			if !tc.wantErr && err != nil {
				t.Fatalf("unexpected: %v", err)
			}
		})
	}
}

func TestValidatePATScopes(t *testing.T) {
	if err := ValidatePATScopes([]string{"repo:read", "pipeline:run"}); err != nil {
		t.Fatal(err)
	}
	if err := ValidatePATScopes([]string{"nope"}); err != domain.ErrInvalidInput {
		t.Fatalf("got %v", err)
	}
}

func TestScopeAllows(t *testing.T) {
	if !ScopeAllowsRead([]string{"repo:read"}) || !ScopeAllowsRead([]string{"repo:write"}) {
		t.Fatal("read")
	}
	if ScopeAllowsRead([]string{"pipeline:run"}) {
		t.Fatal("should not read")
	}
	if !ScopeAllowsWrite([]string{"repo:write"}) || ScopeAllowsWrite([]string{"repo:read"}) {
		t.Fatal("write")
	}
}

func TestNormalize(t *testing.T) {
	if NormalizeEmail("  A@B.COM ") != "a@b.com" {
		t.Fatal("email")
	}
	if NormalizeDisplayName("", "alice") != "alice" {
		t.Fatal("display")
	}
}
