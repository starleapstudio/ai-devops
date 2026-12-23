package pipelines

import (
	"strings"

	"github.com/starleapstudio/ai-devops/internal/api/shared/domain"
)

func NormalizeRunStatus(status string) string {
	switch status {
	case "succeeded", "failed", "canceled":
		return status
	default:
		return "failed"
	}
}

func StepStatusFromExit(exitCode int) string {
	if exitCode != 0 {
		return "failed"
	}
	return "succeeded"
}

func IsTerminalRunStatus(status string) bool {
	return status == "succeeded" || status == "failed" || status == "canceled"
}

// CanCancelRun reports whether a run can still be canceled by a user.
func CanCancelRun(status string) bool {
	return status == "queued" || status == "running"
}

func IsTerminalStepStatus(status string) bool {
	return status == "succeeded" || status == "failed" || status == "skipped"
}

func ValidateArtifactName(name string) error {
	if strings.TrimSpace(name) == "" {
		return domain.ErrInvalidInput
	}
	return nil
}
