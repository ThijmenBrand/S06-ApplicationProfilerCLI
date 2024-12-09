package steps

import (
	"fmt"

	"sue.com/application-profiler/steprunner/steps/checkPid"

	"sue.com/application-profiler/commands"
	base_image "sue.com/application-profiler/steprunner/steps/baseImage"
	"sue.com/application-profiler/steprunner/steps/cat"
	"sue.com/application-profiler/steprunner/steps/extract"
	"sue.com/application-profiler/steprunner/steps/find"
	get_parent "sue.com/application-profiler/steprunner/steps/getPathParent"
	"sue.com/application-profiler/steprunner/steps/portscan"
	userinfo "sue.com/application-profiler/steprunner/steps/userInfo"

	ct "sue.com/application-profiler/steprunner/steps/commandtypes"
)

type RunStatus int

const (
	SuccessStatus     RunStatus = 0
	SomeFailureStatus RunStatus = 1
	FailureStatus     RunStatus = 2
)

type StepOutput struct {
	StepName   string
	StepType   string
	StepStatus RunStatus
	Output     ct.CommandOutput
}

type StepFunc func(map[string]interface{}, commands.ISudoClient) (*ct.CommandOutput, error)

var NameCommandMap = map[string]StepFunc{
	"builtin.steps.cat":             cat.ExecuteCatCommand,
	"builtin.steps.base_image":      base_image.ExecuteGetBaseImageCommand,
	"builtin.steps.find":            find.ExecuteFindCommand,
	"builtin.steps.get_path_parent": get_parent.ExecuteGetPathParent,
	"builtin.steps.extract":         extract.ExecuteExtractStep,
	"builtin.steps.userinfo":        userinfo.ExecuteGetProcessUserCommand,
	"builtin.steps.userid":          userinfo.ExecuteGetUserIdCommand,
	"builtin.steps.runcheck":        checkPid.ExecuteRunCheckCommand,
	"builtin.steps.pidscan":         portscan.ExecuteGetPidCommand,
	"builtin.steps.portscan":        portscan.ExecuteGetPortCommand,
}

func RunBuiltinCommand(stepName string, stepType string, vars map[string]interface{}, config map[string]interface{}, client commands.ISudoClient) (*StepOutput, error) {
	stepFunc, ok := NameCommandMap[stepType]
	if !ok {
		return nil, fmt.Errorf("could not find step type %s", stepType)
	}

	output, err := stepFunc(vars, client)
	if err != nil {
		return nil, err
	}

	stepStatus := SuccessStatus
	if output.RawOutput == "" {
		stepStatus = FailureStatus
		output.FailureMessage = "no output made. see logs for details."
	} else if output.FailureMessage != "" {
		stepStatus = SomeFailureStatus
	}

	return &StepOutput{
		StepName:   stepName,
		StepType:   stepType,
		StepStatus: stepStatus,
		Output:     *output,
	}, nil
}
