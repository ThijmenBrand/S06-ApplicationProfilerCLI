package steps

import (
	"github.com/melbahja/goph"
	base_image "sue.com/application-profiler/steprunner/steps/baseImage"
	"sue.com/application-profiler/steprunner/steps/cat"
)

type StepFunc func(map[string]interface{}, *goph.Client) (string, error)

var NameCommandMap = map[string]StepFunc{
	"builtin.steps.cat":        cat.Execute,
	"builtin.steps.base_image": base_image.Execute,
}

func RunBuiltinCommand(stepType string, vars map[string]interface{}, config map[string]interface{}, client *goph.Client) (string, error) {
	err := SubstituteVariables(vars, config)
	if err != nil {
		return "", err
	}

	stepFunc, ok := NameCommandMap[stepType]
	if !ok {
		return "", nil
	}

	return stepFunc(vars, client)
}
