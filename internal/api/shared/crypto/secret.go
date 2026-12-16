package crypto

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"strings"
)

// SecretBox encrypts/decrypts project secret values with AES-256-GCM.
// The key is derived via SHA-256 of SecretsKey (any length string OK).
type SecretBox struct {
	gcm cipher.AEAD
}

// NewSecretBox builds a SecretBox from a passphrase or raw key material.
// Empty key is rejected so secrets are never stored with a silent zero key.
func NewSecretBox(secretsKey string) (*SecretBox, error) {
	secretsKey = strings.TrimSpace(secretsKey)
	if secretsKey == "" {
		return nil, errors.New("SECRETS_KEY is required")
	}
	sum := sha256.Sum256([]byte(secretsKey))
	block, err := aes.NewCipher(sum[:])
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	return &SecretBox{gcm: gcm}, nil
}

// Encrypt returns nonce||ciphertext suitable for VARBINARY storage.
func (b *SecretBox) Encrypt(plaintext []byte) ([]byte, error) {
	if b == nil || b.gcm == nil {
		return nil, errors.New("secret box not initialized")
	}
	nonce := make([]byte, b.gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, err
	}
	return b.gcm.Seal(nonce, nonce, plaintext, nil), nil
}

// Decrypt reverses Encrypt.
func (b *SecretBox) Decrypt(blob []byte) ([]byte, error) {
	if b == nil || b.gcm == nil {
		return nil, errors.New("secret box not initialized")
	}
	ns := b.gcm.NonceSize()
	if len(blob) < ns {
		return nil, fmt.Errorf("ciphertext too short")
	}
	nonce, ct := blob[:ns], blob[ns:]
	return b.gcm.Open(nil, nonce, ct, nil)
}

// EncryptString is a convenience wrapper.
func (b *SecretBox) EncryptString(s string) ([]byte, error) {
	return b.Encrypt([]byte(s))
}

// DecryptString is a convenience wrapper.
func (b *SecretBox) DecryptString(blob []byte) (string, error) {
	pt, err := b.Decrypt(blob)
	if err != nil {
		return "", err
	}
	return string(pt), nil
}

// KeyFingerprint returns a short non-secret identifier for ops/debug (not for auth).
func KeyFingerprint(secretsKey string) string {
	sum := sha256.Sum256([]byte(strings.TrimSpace(secretsKey)))
	return base64.RawURLEncoding.EncodeToString(sum[:8])
}
