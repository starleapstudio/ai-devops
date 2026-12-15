package pipelines

import domainpipe "github.com/starleapstudio/ai-devops/internal/api/pipelines/domain"

type PipelineYAML = domainpipe.PipelineYAML
type AgentSpec = domainpipe.AgentSpec
type StageSpec = domainpipe.StageSpec
type StepSpec = domainpipe.StepSpec
type PublishSpec = domainpipe.PublishSpec
type FlatStep = domainpipe.FlatStep

func ParseYAML(raw []byte) (PipelineYAML, []FlatStep, error) {
	return domainpipe.ParseYAML(raw)
}

const DefaultPipelineYAML = domainpipe.DefaultPipelineYAML
