package get_parent

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/go-viper/mapstructure/v2"
	"sue.com/application-profiler/commands"
	"sue.com/application-profiler/utils"
)

type GetParentStepFormat struct {
	PathsInput string
	Row        int
}

func ExecuteGetParent(args map[string]interface{}, client commands.SudoClient) (string, error) {
	// Client is 'nil-ed' since is not used.
	_ = client

	getParentStepArgs := &GetParentStepFormat{}
	err := mapstructure.Decode(args, getParentStepArgs)
	if err != nil {
		return "", err
	}

	paths := strings.Split(getParentStepArgs.PathsInput, "\n")
	output := ""
	for index, path := range paths {
		fmt.Println(path)
		if getParentStepArgs.Row == index || getParentStepArgs.Row <= -1 {
			path = utils.WindowsToLinuxFilePath(filepath.Dir(path))
		}
		if output != "." {
			output += path + "\n"
		}
	}

	fmt.Println(output)

	return output, nil
}
