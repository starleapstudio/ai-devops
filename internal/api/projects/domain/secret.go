package projects

import (
	"regexp"
	"strings"
	"time"

	"github.com/starleapstudio/ai-devops/internal/api/shared/domain"
)

// SecretMeta is the list/detail view — never includes plaintext.
type SecretMeta struct {
	ID        int64
	ProjectID int64
	Name      string
	CreatedAt time.Time
}

var secretNamePattern = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]{0,127}$`)

// ValidateSecretName enforces env-var-like names.
func ValidateSecretName(name string) error {
	name = strings.TrimSpace(name)
	if !secretNamePattern.MatchString(name) {
		return domain.ErrInvalidInput
	}
	return nil
}

// ValidateSecretValue rejects empty values and oversized plaintext
// (ciphertext must fit VARBINARY(4096) with GCM overhead).
func ValidateSecretValue(value string) error {
	if strings.TrimSpace(value) == "" {
		return domain.ErrInvalidInput
	}
	if len(value) > 3500 {
		return domain.ErrInvalidInput
	}
	return nil
}
