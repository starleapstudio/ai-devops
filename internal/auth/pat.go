package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
)

func NewPATToken() (plaintext string, hash string, prefix string, err error) {
	var raw [24]byte
	if _, err = rand.Read(raw[:]); err != nil {
		return "", "", "", err
	}
	plaintext = "aidp_" + hex.EncodeToString(raw[:])
	sum := sha256.Sum256([]byte(plaintext))
	hash = hex.EncodeToString(sum[:])
	prefix = plaintext
	if len(prefix) > 12 {
		prefix = prefix[:12]
	}
	return plaintext, hash, prefix, nil
}

func HashPAT(plaintext string) string {
	sum := sha256.Sum256([]byte(plaintext))
	return hex.EncodeToString(sum[:])
}

func ValidatePATScopes(scopes []string) error {
	allowed := map[string]struct{}{
		"repo:read":     {},
		"repo:write":    {},
		"pipeline:run":  {},
		"project:read":  {},
		"project:write": {},
	}
	for _, s := range scopes {
		if _, ok := allowed[s]; !ok {
			return fmt.Errorf("%w: unknown scope %q", ErrInvalidInput, s)
		}
	}
	return nil
}
