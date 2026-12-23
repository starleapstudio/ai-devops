package pipelines

import "testing"

func TestCanCancelAndTerminal(t *testing.T) {
	if !CanCancelRun("queued") || !CanCancelRun("running") {
		t.Fatal("queued/running must be cancelable")
	}
	if CanCancelRun("succeeded") || CanCancelRun("failed") || CanCancelRun("canceled") {
		t.Fatal("terminal runs must not be cancelable")
	}
	if !IsTerminalRunStatus("canceled") || IsTerminalRunStatus("running") {
		t.Fatal("terminal mismatch")
	}
	if NormalizeRunStatus("canceled") != "canceled" || NormalizeRunStatus("nope") != "failed" {
		t.Fatal("normalize")
	}
	if StepStatusFromExit(0) != "succeeded" || StepStatusFromExit(1) != "failed" {
		t.Fatal("step status")
	}
	if !IsTerminalStepStatus("skipped") || IsTerminalStepStatus("pending") {
		t.Fatal("step terminal")
	}
	if err := ValidateArtifactName(" "); err == nil {
		t.Fatal("empty artifact name")
	}
	if err := ValidateArtifactName("out"); err != nil {
		t.Fatal(err)
	}
}
