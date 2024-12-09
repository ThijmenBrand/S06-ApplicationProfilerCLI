package layers

import (
	"sue.com/application-profiler/configuration"
	"sue.com/application-profiler/steprunner/steps"
)

type BaseLayerOptions struct {
	BaseImage string
	Version   string
}

type IBaseLayerBuilder interface {
	ILayerBuilder[BaseLayerOptions]
	addBaseImage(baseImage string)
	addVersion(version string)
}

func baseLayerBuilder() *Layer[BaseLayerOptions] {
	return LayerBuilder[BaseLayerOptions]()
}

func (b *Layer[BaseLayerOptions]) CreateLayer() *Layer[BaseLayerOptions] {
	builder := baseLayerBuilder()

	builder.LayerName = "FROM"

	apl := b.Test

	builder.addBaseImage(apl.BaseImage)
	builder.addVersion(apl.Version)

	return builder
}

func (b *Layer[BaseLayerOptions]) TestRequirements(stepOutput []*steps.StepOutput, languageConfiguration configuration.LanguageConfig) bool {
	baseImageStep := steps.GetOutputByStepname(steps.BaseImageCommand, stepOutput)
	if baseImageStep == nil {
		return false
	}

	if languageConfiguration.BaseImageProvider == "" || baseImageStep.Output.RawOutput == "" {
		return false
	}
	b.Test = BaseLayerOptions{
		BaseImage: baseImageStep.Output.RawOutput,
		Version:   languageConfiguration.BaseImageProvider,
	}

	b.requirementsMet = true
	return b.requirementsMet
}

func (b *Layer[BaseLayerOptions]) addBaseImage(baseImage string) {
	b.result = baseImage
}

func (b *Layer[BaseLayerOptions]) addVersion(version string) {
	b.result += ":" + version
}
