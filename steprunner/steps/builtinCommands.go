package steps

import (
	"fmt"

	"sue.com/application-profiler/connectionmodule"
	"sue.com/application-profiler/steprunner/steps/builtin"
	"sue.com/application-profiler/steprunner/steps/builtin/docker"
	"sue.com/application-profiler/steprunner/steps/builtin/extract"
	step_utils "sue.com/application-profiler/steprunner/steps/utils"
)

type StepFunc func(map[string]interface{}, connectionmodule.SudoClient, map[string]interface{}) (*step_utils.CommandOutput, error)

// aet builtin commands 'paths' as const to abbreviate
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
	OsVersionCommand         = "builtin.steps.os_version"
)

// associate builtin commands 'paths' with their respective modules/functions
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
	OsVersionCommand:         builtin.ExecuteGetOsVersionCommand,
}

func RunBuiltinCommand(stepName string, stepType string, vars map[string]interface{}, config map[string]interface{}, client connectionmodule.SudoClient) (*StepOutput, error) {
	// check and get function of the associated builtin command 'path'
	stepFunc, ok := NameCommandMap[stepType]
	if !ok {
		return nil, fmt.Errorf("could not find step type %s", stepType)
	}

	// run the built-in command function
	output, err := stepFunc(vars, client, config)
	if err != nil {
		return nil, err
	}

	// determine the status of this run
	stepStatus := SuccessStatus
	if output.RawOutput == "" { // automatically fail if no output is made
		stepStatus = FailureStatus
		output.FailureMessage = "no output made. see logs for details."
	} else if output.FailureMessage != "" { // warn if FailureMessage is not empty
		stepStatus = SomeFailureStatus
	}

	//return the formatted StepOutput
	return &StepOutput{
		StepName:   stepName,
		StepType:   stepType,
		StepStatus: stepStatus,
		Output:     *output,
	}, nil
}
