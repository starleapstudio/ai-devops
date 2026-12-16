package projects

import (
	"testing"

	"github.com/starleapstudio/ai-devops/internal/api/shared/domain"
)

func TestValidateSecretName(t *testing.T) {
	if err := ValidateSecretName("API_TOKEN"); err != nil {
		t.Fatal(err)
	}
	if err := ValidateSecretName("_x"); err != nil {
		t.Fatal(err)
	}
	if err := ValidateSecretName("1bad"); err != domain.ErrInvalidInput {
		t.Fatal(err)
	}
	if err := ValidateSecretName("has-dash"); err != domain.ErrInvalidInput {
		t.Fatal(err)
	}
	if err := ValidateSecretName(""); err != domain.ErrInvalidInput {
		t.Fatal(err)
	}
}

func TestValidateSecretValue(t *testing.T) {
	if err := ValidateSecretValue("s3cret"); err != nil {
		t.Fatal(err)
	}
	if err := ValidateSecretValue("  "); err != domain.ErrInvalidInput {
		t.Fatal(err)
	}
	big := make([]byte, 4000)
	for i := range big {
		big[i] = 'a'
	}
	if err := ValidateSecretValue(string(big)); err != domain.ErrInvalidInput {
		t.Fatal(err)
	}
}
