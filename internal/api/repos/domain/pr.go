package repos

import (
	"net/http"
	"strings"

	"github.com/starleapstudio/ai-devops/internal/api/shared/domain"
)

// PR status values (DB ENUM).
const (
	PRStatusActive     = "active"
	PRStatusCompleted  = "completed"
	PRStatusAbandoned  = "abandoned"
)

// Review states (DB ENUM).
const (
	ReviewApproved  = "approved"
	ReviewCommented = "commented"
	ReviewRejected  = "rejected"
)

// List filter query values (API ?filter=).
const (
	FilterMineCreated  = "mine_created"
	FilterMineAssigned = "mine_assigned"
	FilterActive       = "active"
	FilterCompleted    = "completed"
	FilterAbandoned    = "abandoned"
)

// ErrMergeConflict is returned when rebase hits conflicts (HTTP 409).
var ErrMergeConflict = domain.NewError(
	"Git.MergeConflict",
	http.StatusConflict,
	"无法快进：变基存在冲突。请在本地变基到目标分支并推送源分支后重试。",
)

// ErrPRNotActive is returned when merge/abandon/review targets a non-active PR.
var ErrPRNotActive = domain.NewError(
	"PR.NotActive",
	http.StatusConflict,
	"拉取请求不处于活动状态",
)

// ValidPRStatus reports whether s is a stored PR status.
func ValidPRStatus(s string) bool {
	switch s {
	case PRStatusActive, PRStatusCompleted, PRStatusAbandoned:
		return true
	default:
		return false
	}
}

// ValidReviewState reports whether s is a stored review state.
func ValidReviewState(s string) bool {
	switch s {
	case ReviewApproved, ReviewCommented, ReviewRejected:
		return true
	default:
		return false
	}
}

// NormalizePRFilter maps empty filter to "active" and validates known values.
func NormalizePRFilter(filter string) (string, error) {
	filter = strings.TrimSpace(filter)
	if filter == "" {
		return FilterActive, nil
	}
	switch filter {
	case FilterMineCreated, FilterMineAssigned, FilterActive, FilterCompleted, FilterAbandoned:
		return filter, nil
	default:
		return "", domain.ErrInvalidInput
	}
}

// NormalizeCreatePR validates title and branches for create.
func NormalizeCreatePR(title, source, target string) (string, string, string, error) {
	title = strings.TrimSpace(title)
	source = strings.TrimSpace(source)
	target = strings.TrimSpace(target)
	if title == "" || source == "" || target == "" {
		return "", "", "", domain.ErrInvalidInput
	}
	if source == target {
		return "", "", "", domain.ErrInvalidInput
	}
	return title, source, target, nil
}

// NormalizeReviewState validates review state; empty defaults to commented.
func NormalizeReviewState(state string) (string, error) {
	state = strings.TrimSpace(state)
	if state == "" {
		return ReviewCommented, nil
	}
	if !ValidReviewState(state) {
		return "", domain.ErrInvalidInput
	}
	return state, nil
}
