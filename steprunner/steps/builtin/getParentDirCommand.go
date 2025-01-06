package builtin

import (
	"path/filepath"
	"strings"

	"sue.com/application-profiler/connectionmodule"
	ct "sue.com/application-profiler/steprunner/steps/commandtypes"
	"sue.com/application-profiler/utils"
)

type getParentStepFormat struct {
	PathsInput string
	Row        int
}

type getParentOutput struct {
	ParentPath string
}

func ExecuteGetPathParent(args map[string]interface{}, client connectionmodule.SudoClient, config map[string]interface{}) (*ct.CommandOutput, error) {
	cmdOutput, getParentStepArgs, ok := utils.ParseStepArguments[getParentStepFormat](args)
	if !ok {
		return cmdOutput, nil
	}

	paths := strings.Split(getParentStepArgs.PathsInput, "\n")
	output := ""
	for index, path := range paths {
		if getParentStepArgs.Row == index || getParentStepArgs.Row <= -1 {
			path = utils.WindowsToLinuxFilePath(filepath.Dir(path))
		}
		if output != "." {
			output += path + "\n"
		}
	}

	return &ct.CommandOutput{
		RawOutput: output,
		OutputObject: &getParentOutput{
			ParentPath: output,
		},
	}, nil
}
