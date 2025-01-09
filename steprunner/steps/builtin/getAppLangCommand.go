package builtin

import (
	"fmt"

	"sue.com/application-profiler/connectionmodule"
	ct "sue.com/application-profiler/steprunner/steps/commandtypes"
	"sue.com/application-profiler/utils"
)

type determineLanguageParams struct {
	Language string
}

type determineLanguageOutput struct {
	Language string
}

// TODO: Replace this with language check in steprunner
// Get the substituted variable as the output (basically check if the user has defined the language or not)
func DetermineLanguageCommand(args map[string]interface{}, sudoClient connectionmodule.SudoClient, config map[string]interface{}) (*ct.CommandOutput, error) {
	cmdOutput, parameters, ok := utils.ParseStepArguments[determineLanguageParams](args)
	if !ok {
		return cmdOutput, nil
	}

	if parameters.Language == "" {
		return ct.GetEmptyCommandOutput(), fmt.Errorf("language is required")
	}

	return &ct.CommandOutput{
		RawOutput: parameters.Language,
		OutputObject: &determineLanguageOutput{
			Language: parameters.Language,
		},
	}, nil
}
