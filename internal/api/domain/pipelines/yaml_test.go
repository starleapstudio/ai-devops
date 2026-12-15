package pipelines

import "testing"

func TestParseYAML_hello(t *testing.T) {
	doc, flat, err := ParseYAML([]byte(DefaultPipelineYAML))
	if err != nil {
		t.Fatal(err)
	}
	if doc.Name != "hello" || len(flat) != 2 {
		t.Fatalf("%+v %#v", doc, flat)
	}
	if flat[0].Kind != "run" || flat[1].Kind != "publish" {
		t.Fatalf("kinds %#v", flat)
	}
}

func TestParseYAML_checkoutAndErrors(t *testing.T) {
	raw := []byte(`
name: x
stages:
  - name: s
    steps:
      - name: c
        run: checkout
`)
	_, flat, err := ParseYAML(raw)
	if err != nil || flat[0].Kind != "checkout" {
		t.Fatalf("%v %#v", err, flat)
	}
	if _, _, err := ParseYAML([]byte(`name: x`)); err == nil {
		t.Fatal("expected stages error")
	}
	if _, _, err := ParseYAML([]byte(`stages: [{name: s, steps: [{name: e}]}]`)); err == nil {
		t.Fatal("expected empty step error")
	}
}

func TestLabelsAndRunHelpers(t *testing.T) {
	if !LabelsMatch(nil, []string{"a"}) || !LabelsMatch([]string{"linux"}, []string{"linux", "docker"}) {
		t.Fatal("match")
	}
	if LabelsMatch([]string{"linux"}, []string{"windows"}) {
		t.Fatal("should fail")
	}
	if NormalizeRunStatus("nope") != "failed" || StepStatusFromExit(1) != "failed" || StepStatusFromExit(0) != "succeeded" {
		t.Fatal("status")
	}
	if !IsTerminalRunStatus("succeeded") || !IsTerminalStepStatus("skipped") {
		t.Fatal("terminal")
	}
	if ValidateArtifactName("  ") == nil || ValidateArtifactName("a") != nil {
		t.Fatal("artifact")
	}
}
