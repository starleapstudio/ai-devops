package auth

import (
	domainauth "github.com/starleapstudio/ai-devops/internal/api/auth/domain"
	"github.com/starleapstudio/ai-devops/internal/api/shared/crypto"
)

func NewPATToken() (plaintext string, hash string, prefix string, err error) {
	return crypto.NewTokenHasher().NewPAT()
}

func HashPAT(plaintext string) string {
	return crypto.NewTokenHasher().Hash(plaintext)
}

func ValidatePATScopes(scopes []string) error {
	return domainauth.ValidatePATScopes(scopes)
}
