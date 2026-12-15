package auth

import "github.com/starleapstudio/ai-devops/internal/api/adapters/outbound/crypto"

func HashPassword(password string) (string, error) {
	return crypto.NewPasswordHasher().Hash(password)
}

func CheckPassword(hash, password string) bool {
	return crypto.NewPasswordHasher().Check(hash, password)
}
