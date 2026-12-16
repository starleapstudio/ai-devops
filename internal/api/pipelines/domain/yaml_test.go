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

func TestPushTriggerParsing(t *testing.T) {
	doc, _, err := ParseYAML([]byte(DefaultPipelineYAML))
	if err != nil {
		t.Fatal(err)
	}
	br, ok := PushTriggerEnabled(doc.On)
	if !ok || len(br) != 1 || br[0] != "main" {
		t.Fatalf("default push: %v %v", br, ok)
	}
	if !MatchesPushBranch(br, "main") || MatchesPushBranch(br, "dev") {
		t.Fatal("match")
	}
	br, ok = PushTriggerEnabled(map[string]any{"push": true})
	if !ok || br != nil {
		t.Fatal(br, ok)
	}
	br, ok = PushTriggerEnabled(map[string]any{"push": false})
	if ok || br != nil {
		t.Fatal("disabled", br, ok)
	}
	if !MatchesPushBranch(nil, "any") {
		t.Fatal("any")
	}
	br, ok = PushTriggerEnabled(map[string]any{"push": map[string]any{"branches": []any{"a", "b"}}})
	if !ok || len(br) != 2 {
		t.Fatal(br, ok)
	}
	br, ok = PushTriggerEnabled(map[string]any{"push": map[string]any{"branches": "develop"}})
	if !ok || len(br) != 1 || br[0] != "develop" {
		t.Fatal(br, ok)
	}
	br, ok = PushTriggerEnabled(map[string]any{"push": map[string]any{"branches": []string{"x", " ", "y"}}})
	if !ok || len(br) != 2 {
		t.Fatal(br, ok)
	}
	br, ok = PushTriggerEnabled(map[string]any{"push": map[string]any{}})
	if !ok || br != nil {
		t.Fatal("push map no branches", br, ok)
	}
	br, ok = PushTriggerEnabled(map[string]any{"push": map[any]any{"branches": []any{"z"}}})
	if !ok || len(br) != 1 || br[0] != "z" {
		t.Fatal("map[any]", br, ok)
	}
	if _, ok := PushTriggerEnabled(nil); ok {
		t.Fatal("nil on")
	}
	if _, ok := PushTriggerEnabled(map[string]any{"manual": true}); ok {
		t.Fatal("push absent")
	}
	if _, ok := PushTriggerEnabled(map[string]any{"push": 123}); ok {
		t.Fatal("bad type")
	}
	if MatchesPushBranch([]string{"main"}, "") {
		t.Fatal("empty branch")
	}
	if len(normalizeBranchList(42)) != 0 || len(normalizeBranchList("")) != 0 {
		t.Fatal("normalize junk")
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
