package builtin

import (
	"fmt"
	"strings"

	"sue.com/application-profiler/connectionmodule"
	step_utils "sue.com/application-profiler/steprunner/steps/utils"
	"sue.com/application-profiler/utils"
)

type getOsVersionOutput struct {
	Name    string
	Version string
}

func ExecuteGetOsVersionCommand(args map[string]interface{}, sudoClient connectionmodule.SudoClient, config map[string]interface{}) (*step_utils.CommandOutput, error) {
	catArgs := map[string]interface{}{"file": "/etc/os-release"}
	commandOutput, err := ExecuteCatCommand(catArgs, sudoClient, config)
	if err != nil {
		return step_utils.GetEmptyCommandOutput(), err
	}

	osName, err := utils.RunRegex(fmt.Sprint(commandOutput.RawOutput), `(?m)^NAME="([^"]*)"`)
	if err != nil {
		return step_utils.GetEmptyCommandOutput(), err
	}
	osVersion, err := utils.RunRegex(fmt.Sprint(commandOutput.RawOutput), `(?m)^VERSION_ID="([^"]*)"`)
	if err != nil {
		return step_utils.GetEmptyCommandOutput(), err
	}

	return step_utils.CreateCommandOutput(fmt.Sprintf("%s %s", osName, osVersion), getOsVersionOutput{
		Name:    strings.ToLower(osName),
		Version: osVersion,
	}, ""), nil
}
