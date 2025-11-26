package builtin

import (
	"fmt"

	"sue.com/application-profiler/connectionmodule"
	step_utils "sue.com/application-profiler/steprunner/steps/utils"
)

type determineLanguageParams struct {
	Language string
}

// Get the substituted variable as the output (basically check if the user has defined the language or not)
func DetermineLanguageCommand(args map[string]interface{}, sudoClient connectionmodule.SudoClient, config map[string]interface{}) (*step_utils.CommandOutput, error) {
	cmdOutput, parameters, ok := step_utils.ParseStepArguments[determineLanguageParams](args)
	if !ok {
		return cmdOutput, nil
	}

	if parameters.Language == "" {
		return step_utils.GetEmptyCommandOutput(), fmt.Errorf("language is required")
	}

	return step_utils.CreateCommandOutput(parameters.Language, parameters.Language, ""), nil
}
