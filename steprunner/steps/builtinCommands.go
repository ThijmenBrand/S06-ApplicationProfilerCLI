package steps

import (
	"fmt"

	"sue.com/application-profiler/commands"
	base_image "sue.com/application-profiler/steprunner/steps/baseImage"
	"sue.com/application-profiler/steprunner/steps/cat"
	"sue.com/application-profiler/steprunner/steps/extract"
	"sue.com/application-profiler/steprunner/steps/find"
	get_parent "sue.com/application-profiler/steprunner/steps/getPathParent"
	userinfo "sue.com/application-profiler/steprunner/steps/userInfo"
)

type StepStatus uint32

const SuccessStatus StepStatus = 0
const SomeFailureStatus StepStatus = 1
const FailureStatus StepStatus = 2

type StepOutput struct {
	StepName       string
	StepType       string
	StepStatus     StepStatus
	Output         string
	FailureSummary string
}

type StepFunc func(map[string]interface{}, commands.SudoClient) (string, string, error)

var NameCommandMap = map[string]StepFunc{
	"builtin.steps.cat":             cat.ExecuteCatCommand,
	"builtin.steps.base_image":      base_image.ExecuteGetBaseImageCommand,
	"builtin.steps.find":            find.ExecuteFindCommand,
	"builtin.steps.get_path_parent": get_parent.ExecuteGetPathParent,
	"builtin.steps.extract":         extract.ExecuteExtractStep,
	"builtin.steps.userinfo":        userinfo.ExecuteGetProcessUserCommand,
	"builtin.steps.userid":          userinfo.ExecuteGetUserIdCommand,
}

func RunBuiltinCommand(stepName string, stepType string, vars map[string]interface{}, config map[string]interface{}, client commands.SudoClient) (*StepOutput, error) {
	stepFunc, ok := NameCommandMap[stepType]
	if !ok {
		return nil, fmt.Errorf("could not find step type %s", stepType)
	}

	funcResult, failureSummary, err := stepFunc(vars, client)
	if err != nil {
		return nil, err
	}

	stepStatus := SuccessStatus
	if funcResult == "" {
		stepStatus = FailureStatus
		failureSummary = "no output made. see logs for details."
	} else if failureSummary != "" {
		stepStatus = SomeFailureStatus
	} else {
		failureSummary = "sucessful"
	}

	return &StepOutput{
		StepName:       stepName,
		StepType:       stepType,
		StepStatus:     stepStatus,
		Output:         funcResult,
		FailureSummary: failureSummary,
	}, nil
}
