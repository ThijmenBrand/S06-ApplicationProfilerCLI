package get_parent

import (
	"path/filepath"
	"strings"

	"github.com/go-viper/mapstructure/v2"
	"sue.com/application-profiler/commands"
	ct "sue.com/application-profiler/steprunner/steps/commandtypes"
	"sue.com/application-profiler/utils"
)

type GetParentStepFormat struct {
	PathsInput string
	Row        int
}

type GetParentOutput struct {
	ParentPath string
}

func ExecuteGetPathParent(args map[string]interface{}, client commands.ISudoClient, config map[string]interface{}) (*ct.CommandOutput, error) {
	// Client is 'nil-ed' since is not used.
	_ = client

	getParentStepArgs := &GetParentStepFormat{}
	err := mapstructure.Decode(args, getParentStepArgs)
	if err != nil {
		return ct.GetEmptyCommandOutput(), err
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
		OutputObject: &GetParentOutput{
			ParentPath: output,
		},
	}, nil
}
