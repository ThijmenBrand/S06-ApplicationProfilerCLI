package layers

import (
	"sue.com/application-profiler/configuration"
	"sue.com/application-profiler/steprunner/steps"
)

type ILayerBuilder[T any] interface {
	TestRequirements([]*steps.StepOutput, configuration.LanguageConfig) bool
	CreateLayer() *Layer[T]
	Build() string
	addArguments(args []string)
	addArgument(arg string)
	addOptions(options []string)
	addOption(option string)
}

type Layer[T any] struct {
	LayerRequired   bool
	LayerName       string
	Test            T
	requirementsMet bool
	result          string
	arguments       []string
	options         []string
}
