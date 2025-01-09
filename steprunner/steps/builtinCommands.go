package steps

import (
	"fmt"

	"sue.com/application-profiler/connectionmodule"
	"sue.com/application-profiler/steprunner/steps/builtin"
	"sue.com/application-profiler/steprunner/steps/builtin/docker"
	"sue.com/application-profiler/steprunner/steps/builtin/extract"
	ct "sue.com/application-profiler/steprunner/steps/commandtypes"
)

type StepFunc func(map[string]interface{}, connectionmodule.SudoClient, map[string]interface{}) (*ct.CommandOutput, error)

const (
	DetermineLanguageCommand = "builtin.steps.detect_language"
	CatCommand               = "builtin.steps.cat"
	BaseImageCommand         = "builtin.steps.base_image"
	FindCommand              = "builtin.steps.find"
	GetParentCommand         = "builtin.steps.get_path_parent"
	ExtractCommand           = "builtin.steps.extract"
	UserInfoCommand          = "builtin.steps.userinfo"
	GetUserIdCommand         = "builtin.steps.userid"
	RunCheckCommand          = "builtin.steps.runcheck"
	PortScanCommand          = "builtin.steps.portscan"
	PidScanCommand           = "builtin.steps.pidscan"
	ConstructDockferfile     = "builtin.steps.dockerfile"
)

var NameCommandMap = map[string]StepFunc{
	DetermineLanguageCommand: builtin.DetermineLanguageCommand,
	CatCommand:               builtin.ExecuteCatCommand,
	BaseImageCommand:         builtin.ExecuteGetBaseImageCommand,
	FindCommand:              builtin.ExecuteFindCommand,
	GetParentCommand:         builtin.ExecuteGetPathParent,
	ExtractCommand:           extract.ExecuteExtractStep,
	UserInfoCommand:          builtin.ExecuteGetProcessUserCommand,
	GetUserIdCommand:         builtin.ExecuteGetUserIdCommand,
	RunCheckCommand:          builtin.ExecuteRunCheckCommand,
	PidScanCommand:           builtin.ExecuteGetPidCommand,
	PortScanCommand:          builtin.ExecuteGetPortCommand,
	ConstructDockferfile:     docker.BuildDockerfileCommand,
}

func RunBuiltinCommand(stepName string, stepType string, vars map[string]interface{}, config map[string]interface{}, client connectionmodule.SudoClient) (*StepOutput, error) {
	stepFunc, ok := NameCommandMap[stepType]
	if !ok {
		return nil, fmt.Errorf("could not find step type %s", stepType)
	}

	output, err := stepFunc(vars, client, config)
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
