package steps

import (
	"fmt"


	base_image "sue.com/application-profiler/steprunner/steps/baseImage"
	"sue.com/application-profiler/steprunner/steps/cat"
	"sue.com/application-profiler/steprunner/steps/checkPid"
	ct "sue.com/application-profiler/steprunner/steps/commandtypes"
	determinelangue "sue.com/application-profiler/steprunner/steps/determineLangue"
	"sue.com/application-profiler/steprunner/steps/docker"
	"sue.com/application-profiler/steprunner/steps/find"

	"sue.com/application-profiler/commands"
	"sue.com/application-profiler/steprunner/steps/extract"
	get_parent "sue.com/application-profiler/steprunner/steps/getPathParent"
	"sue.com/application-profiler/steprunner/steps/portscan"
	userinfo "sue.com/application-profiler/steprunner/steps/userInfo"
)

const (
	DetermineLanguageCommand = "builtin.steps.detect_language"
	CatCommand               = "builtin.steps.cat"
	BaseImageCommand         = "builtin.steps.base_image"
	FindCommand              = "builtin.steps.find"
	GetParentCommand         = "builtin.steps.get_path_parent"
	ExtractCommand           = "builtin.steps.extract"
	UserInfoCommand          = "builtin.steps.userinfo"
	GetUserIdCommand         = "builtin.steps.userid"
	CheckPidCommand          = "builtin.steps.runcheck"
	PortScanCommand          = "builtin.steps.portscan"
	PidScanCommand           = "builtin.steps.pidscan"
	ConstructDockferfile     = "builtin.steps.dockerfile"
)


type StepOutput struct {
	StepName   string
	StepType   string
	StepStatus RunStatus
	Output     ct.CommandOutput
}

type StepFunc func(map[string]interface{}, commands.ISudoClient, map[string]interface{}) (*ct.CommandOutput, error)


var NameCommandMap = map[string]StepFunc{
	DetermineLanguageCommand: determinelangue.DetermineLanguageCommand,
	CatCommand:               cat.ExecuteCatCommand,
	BaseImageCommand:         base_image.ExecuteGetBaseImageCommand,
	FindCommand:              find.ExecuteFindCommand,
	GetParentCommand:         get_parent.ExecuteGetPathParent,
	ExtractCommand:           extract.ExecuteExtractStep,
	UserInfoCommand:          userinfo.ExecuteGetProcessUserCommand,
	GetUserIdCommand:         userinfo.ExecuteGetUserIdCommand,
	CheckPidCommand:          checkPid.ExecuteRunCheckCommand,
	PidScanCommand:           portscan.ExecuteGetPidCommand,
	PortScanCommand:          portscan.ExecuteGetPortCommand,
	ConstructDockferfile:     docker.BuildDockerfileCommand,
}

func RunBuiltinCommand(stepName string, stepType string, vars map[string]interface{}, config map[string]interface{}, client commands.ISudoClient) (*StepOutput, error) {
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
