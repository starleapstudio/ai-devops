package auth

import (
	"strings"
	"time"
	"unicode"

	"github.com/starleapstudio/ai-devops/internal/api/shared/domain"
)

type User struct {
	ID           int64
	Username     string
	Email        string
	DisplayName  string
	CreatedAt    time.Time
	UpdatedAt    time.Time
	PasswordHash string
}

type PAT struct {
	ID          int64
	Name        string
	TokenPrefix string
	Scopes      []string
	ExpiresAt   *time.Time
	LastUsedAt  *time.Time
	CreatedAt   time.Time
}

type CreatedPAT struct {
	PAT
	Token string
}

var AllowedPATScopes = map[string]struct{}{
	"repo:read":     {},
	"repo:write":    {},
	"pipeline:run":  {},
	"project:read":  {},
	"project:write": {},
}

func NormalizeUsername(username string) string {
	return strings.TrimSpace(username)
}

func NormalizeEmail(email string) string {
	return strings.TrimSpace(strings.ToLower(email))
}

func NormalizeDisplayName(displayName, fallback string) string {
	displayName = strings.TrimSpace(displayName)
	if displayName == "" {
		return fallback
	}
	return displayName
}

func ValidateRegisterInput(username, email, password string) error {
	username = NormalizeUsername(username)
	email = NormalizeEmail(email)
	if username == "" || email == "" || password == "" {
		return domain.ErrInvalidInput
	}
	if !isValidUsername(username) {
		return domain.ErrInvalidInput
	}
	if !strings.Contains(email, "@") {
		return domain.ErrInvalidInput
	}
	if len(password) < 8 {
		return domain.ErrInvalidInput
	}
	return nil
}

func isValidUsername(s string) bool {
	if len(s) < 2 || len(s) > 64 {
		return false
	}
	for i, r := range s {
		if i == 0 && !unicode.IsLetter(r) {
			return false
		}
		if !(unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_' || r == '-') {
			return false
		}
	}
	return true
}

func ValidatePATScopes(scopes []string) error {
	for _, s := range scopes {
		if _, ok := AllowedPATScopes[s]; !ok {
			return domain.ErrInvalidInput
		}
	}
	return nil
}

func ScopeAllowsRead(scopes []string) bool {
	for _, s := range scopes {
		if s == "repo:read" || s == "repo:write" {
			return true
		}
	}
	return false
}

func ScopeAllowsWrite(scopes []string) bool {
	for _, s := range scopes {
		if s == "repo:write" {
			return true
		}
	}
	return false
}
