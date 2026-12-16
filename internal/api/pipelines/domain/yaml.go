package pipelines

import (
	"fmt"
	"strings"

	"gopkg.in/yaml.v3"
)

type PipelineYAML struct {
	Name  string            `yaml:"name"`
	On    map[string]any    `yaml:"on"`
	Agent AgentSpec         `yaml:"agent"`
	Env   map[string]string `yaml:"env"`
	Stages []StageSpec      `yaml:"stages"`
}

type AgentSpec struct {
	Labels []string `yaml:"labels"`
}

type StageSpec struct {
	Name  string     `yaml:"name"`
	Steps []StepSpec `yaml:"steps"`
}

type StepSpec struct {
	Name    string        `yaml:"name"`
	Run     string        `yaml:"run"`
	Publish []PublishSpec `yaml:"publish"`
}

type PublishSpec struct {
	Path string `yaml:"path"`
	Name string `yaml:"name"`
}

type FlatStep struct {
	Index   int           `json:"index"`
	Name    string        `json:"name"`
	Kind    string        `json:"kind"` // checkout | run | publish
	Script  string        `json:"script,omitempty"`
	Publish []PublishSpec `json:"publish,omitempty"`
}

// PushBranches extracts branch names from on.push.branches.
// Supported shapes:
//
//	on: { push: true }                         → nil (caller uses default branch)
//	on: { push: { branches: [main, develop] } }
//	on: { push: { branches: main } }
//
// Returns (nil, false) when push trigger is disabled / absent.
func PushTriggerEnabled(on map[string]any) (branches []string, enabled bool) {
	if on == nil {
		return nil, false
	}
	raw, ok := on["push"]
	if !ok || raw == nil {
		return nil, false
	}
	switch v := raw.(type) {
	case bool:
		return nil, v
	case map[string]any:
		br, ok := v["branches"]
		if !ok {
			return nil, true
		}
		return normalizeBranchList(br), true
	case map[any]any:
		// yaml.v3 may decode to map[string]any already; keep defensive path
		if br, ok := v["branches"]; ok {
			return normalizeBranchList(br), true
		}
		return nil, true
	default:
		return nil, false
	}
}

// MatchesPushBranch reports whether branch should trigger a push run.
// empty wantBranches means "any branch" (caller may still restrict to default).
func MatchesPushBranch(wantBranches []string, branch string) bool {
	branch = strings.TrimSpace(branch)
	if branch == "" {
		return false
	}
	if len(wantBranches) == 0 {
		return true
	}
	for _, b := range wantBranches {
		if strings.TrimSpace(b) == branch {
			return true
		}
	}
	return false
}

func normalizeBranchList(br any) []string {
	switch x := br.(type) {
	case string:
		x = strings.TrimSpace(x)
		if x == "" {
			return nil
		}
		return []string{x}
	case []any:
		var out []string
		for _, item := range x {
			s, ok := item.(string)
			if !ok {
				continue
			}
			s = strings.TrimSpace(s)
			if s != "" {
				out = append(out, s)
			}
		}
		return out
	case []string:
		var out []string
		for _, s := range x {
			s = strings.TrimSpace(s)
			if s != "" {
				out = append(out, s)
			}
		}
		return out
	default:
		return nil
	}
}

func ParseYAML(raw []byte) (PipelineYAML, []FlatStep, error) {
	var doc PipelineYAML
	if err := yaml.Unmarshal(raw, &doc); err != nil {
		return PipelineYAML{}, nil, fmt.Errorf("yaml: %w", err)
	}
	if len(doc.Stages) == 0 {
		return PipelineYAML{}, nil, fmt.Errorf("yaml: stages required")
	}
	var flat []FlatStep
	idx := 0
	for _, st := range doc.Stages {
		for _, step := range st.Steps {
			name := step.Name
			if name == "" {
				name = fmt.Sprintf("step-%d", idx)
			}
			fs := FlatStep{Index: idx, Name: name}
			run := strings.TrimSpace(step.Run)
			if len(step.Publish) > 0 {
				fs.Kind = "publish"
				fs.Publish = step.Publish
				if run != "" {
					fs.Script = run
				}
			} else if run == "checkout" {
				fs.Kind = "checkout"
			} else if run != "" {
				fs.Kind = "run"
				fs.Script = run
			} else {
				return PipelineYAML{}, nil, fmt.Errorf("yaml: step %q needs run or publish", name)
			}
			flat = append(flat, fs)
			idx++
		}
	}
	if len(flat) == 0 {
		return PipelineYAML{}, nil, fmt.Errorf("yaml: no steps")
	}
	if doc.Env == nil {
		doc.Env = map[string]string{}
	}
	return doc, flat, nil
}

const DefaultPipelineYAML = `name: hello
on:
  manual: true
  push:
    branches: [main]
agent:
  labels: [linux]
env:
  DEMO: "1"
stages:
  - name: build
    steps:
      - name: hello
        run: |
          echo "hello from pipeline"
          mkdir -p dist
          echo ok > dist/out.txt
      - name: upload
        publish:
          - path: dist/out.txt
            name: out-txt
`
