package steps

import (
	"fmt"

	"sue.com/application-profiler/commands"
	base_image "sue.com/application-profiler/steprunner/steps/baseImage"
	"sue.com/application-profiler/steprunner/steps/cat"
	osversion "sue.com/application-profiler/steprunner/steps/osVersion"
	packagemanager "sue.com/application-profiler/steprunner/steps/packageManager"
)

type StepOutput struct {
	StepName string
	Output   string
}

type StepFunc func(map[string]interface{}, commands.SudoClient) (string, error)

var NameCommandMap = map[string]StepFunc{
	"builtin.steps.cat":             cat.Execute,
	"builtin.steps.base_image":      base_image.Execute,
	"builtin.steps.os_version":      osversion.Execute,
	"builtin.steps.package_manager": packagemanager.Execute,
}

func RunBuiltinCommand(stepType string, vars map[string]interface{}, config map[string]interface{}, client commands.SudoClient) (*StepOutput, error) {
	err := SubstituteVariables(vars, config)
	if err != nil {
		return nil, err
	}

	stepFunc, ok := NameCommandMap[stepType]
	if !ok {
		return nil, fmt.Errorf("could not find step type %s", stepType)
	}

	funcResult, err := stepFunc(vars, client)
	if err != nil {
		return nil, err
	}

	return &StepOutput{
		StepName: stepType,
		Output:   funcResult,
	}, nil
}
