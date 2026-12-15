package crypto

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
)

type TokenHasher struct{}

func NewTokenHasher() *TokenHasher { return &TokenHasher{} }

func (TokenHasher) Hash(plaintext string) string {
	sum := sha256.Sum256([]byte(plaintext))
	return hex.EncodeToString(sum[:])
}

func (TokenHasher) NewPAT() (plaintext, hash, prefix string, err error) {
	var raw [24]byte
	if _, err = rand.Read(raw[:]); err != nil {
		return "", "", "", err
	}
	plaintext = "aidp_" + hex.EncodeToString(raw[:])
	hash = TokenHasher{}.Hash(plaintext)
	prefix = plaintext
	if len(prefix) > 12 {
		prefix = prefix[:12]
	}
	return plaintext, hash, prefix, nil
}

func (TokenHasher) NewAgentToken(pfx string) (plaintext, hash, displayPrefix string, err error) {
	var raw [24]byte
	if _, err = rand.Read(raw[:]); err != nil {
		return "", "", "", err
	}
	plaintext = pfx + hex.EncodeToString(raw[:])
	hash = TokenHasher{}.Hash(plaintext)
	displayPrefix = plaintext
	if len(displayPrefix) > 12 {
		displayPrefix = displayPrefix[:12]
	}
	return plaintext, hash, displayPrefix, nil
}
