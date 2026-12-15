package boards

import (
	"testing"

	"github.com/starleapstudio/ai-devops/internal/api/shared/domain"
)

func TestNormalizeNewWorkItem(t *testing.T) {
	typ, title, state, pri, err := NormalizeNewWorkItem("Bug", "  fix  ", "", -1)
	if err != nil || typ != TypeBug || title != "fix" || state != StateNew || pri != 0 {
		t.Fatalf("%v %v %v %v %v", typ, title, state, pri, err)
	}
	if _, _, _, _, err := NormalizeNewWorkItem("Nope", "t", "New", 1); err != domain.ErrInvalidInput {
		t.Fatal(err)
	}
	if !ValidState("Closed") || ValidState("Nope") || !ValidType("Feature") {
		t.Fatal("valid helpers")
	}
}
