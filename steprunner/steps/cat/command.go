package cat

import (
	"github.com/go-viper/mapstructure/v2"

	"sue.com/application-profiler/commands"
	"sue.com/application-profiler/commands/commandbuilder"
	ct "sue.com/application-profiler/steprunner/steps/commandtypes"
)

type CatStepFormat struct {
	File string
}


type CatStepOutput struct {
	FileContent string
}

func ExecuteCatCommand(args map[string]interface{}, sudoClient commands.ISudoClient, config map[string]interface{}) (*ct.CommandOutput, error) {

	catArgs := &CatStepFormat{}
	err := mapstructure.Decode(args, catArgs)
	if err != nil {
		return ct.GetEmptyCommandOutput(), err
	}

	command := BuildCatCommand(catArgs.File)
	output, err := sudoClient.RunCommand(command)
	if err != nil {
		return ct.GetEmptyCommandOutput(), err
	}

	return &ct.CommandOutput{
		RawOutput: output,
		OutputObject: &CatStepOutput{
			FileContent: output,
		},
	}, nil
}

func BuildCatCommand(file string) string {
	commandBuilder := commandbuilder.GetCommandBuilder()
	commandBuilder.SetCommand("cat")
	commandBuilder.AddParameter(file)
	return commandBuilder.Build()
}
