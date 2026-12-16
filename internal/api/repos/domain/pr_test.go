package repos

import (
	"testing"

	"github.com/starleapstudio/ai-devops/internal/api/shared/domain"
)

func TestNormalizePRFilter(t *testing.T) {
	got, err := NormalizePRFilter("")
	if err != nil || got != FilterActive {
		t.Fatalf("empty: %v %q", err, got)
	}
	for _, f := range []string{FilterMineCreated, FilterMineAssigned, FilterActive, FilterCompleted, FilterAbandoned} {
		got, err := NormalizePRFilter(f)
		if err != nil || got != f {
			t.Fatalf("%s: %v %q", f, err, got)
		}
	}
	if _, err := NormalizePRFilter("squash"); err != domain.ErrInvalidInput {
		t.Fatal(err)
	}
}

func TestNormalizeCreatePR(t *testing.T) {
	title, src, tgt, err := NormalizeCreatePR("  hello ", "feat", "main")
	if err != nil || title != "hello" || src != "feat" || tgt != "main" {
		t.Fatal(err, title, src, tgt)
	}
	if _, _, _, err := NormalizeCreatePR("", "a", "b"); err != domain.ErrInvalidInput {
		t.Fatal(err)
	}
	if _, _, _, err := NormalizeCreatePR("t", "main", "main"); err != domain.ErrInvalidInput {
		t.Fatal(err)
	}
}

func TestNormalizeReviewState(t *testing.T) {
	got, err := NormalizeReviewState("")
	if err != nil || got != ReviewCommented {
		t.Fatal(err, got)
	}
	got, err = NormalizeReviewState(ReviewApproved)
	if err != nil || got != ReviewApproved {
		t.Fatal(err, got)
	}
	if _, err := NormalizeReviewState("lgtm"); err != domain.ErrInvalidInput {
		t.Fatal(err)
	}
}

func TestValidPRStatusAndReview(t *testing.T) {
	if !ValidPRStatus(PRStatusActive) || ValidPRStatus("open") {
		t.Fatal("status")
	}
	if !ValidReviewState(ReviewRejected) || ValidReviewState("changes") {
		t.Fatal("review")
	}
}

func TestMergeConflictHTTP(t *testing.T) {
	if ErrMergeConflict.HTTPStatus != 409 {
		t.Fatal(ErrMergeConflict.HTTPStatus)
	}
	if ErrPRNotActive.HTTPStatus != 409 {
		t.Fatal(ErrPRNotActive.HTTPStatus)
	}
}
