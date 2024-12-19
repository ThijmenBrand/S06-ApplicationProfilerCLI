package determinelangue

import (
	"fmt"

	"github.com/mitchellh/mapstructure"
	"sue.com/application-profiler/commands"
	ct "sue.com/application-profiler/steprunner/steps/commandtypes"
)

type determineLanguageParams struct {
	Language string
}

type DetermineLanguageOutput struct {
	Language string
}

func DetermineLanguageCommand(args map[string]interface{}, sudoClient commands.ISudoClient, config map[string]interface{}) (*ct.CommandOutput, error) {
	parameters := &determineLanguageParams{}
	err := mapstructure.Decode(args, parameters)
	if err != nil {
		return ct.GetEmptyCommandOutput(), err
	}

	if parameters.Language == "" {
		return ct.GetEmptyCommandOutput(), fmt.Errorf("language is required")
	}

	return &ct.CommandOutput{
		RawOutput: parameters.Language,
		OutputObject: &DetermineLanguageOutput{
			Language: parameters.Language,
		},
	}, nil
}
