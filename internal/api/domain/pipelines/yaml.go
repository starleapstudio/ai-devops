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
