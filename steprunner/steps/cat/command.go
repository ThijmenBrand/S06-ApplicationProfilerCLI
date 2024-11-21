package cat

import (
	"github.com/go-viper/mapstructure/v2"

	"sue.com/application-profiler/commands"
	"sue.com/application-profiler/commands/commandbuilder"
)

type CatStepFormat struct {
	File string
}

func ExecuteCatCommand(args map[string]interface{}, sudoClient commands.SudoClient) (string, string, error) {
	catArgs := &CatStepFormat{}
	err := mapstructure.Decode(args, catArgs)
	if err != nil {
		return "", "", err
	}

	command := BuildCatCommand(catArgs.File)
	output, err := sudoClient.RunCommand(command)
	if err != nil {
		return "", "", err
	}

	return output, "", nil
}

func BuildCatCommand(file string) string {
	commandBuilder := commandbuilder.GetCommandBuilder()
	commandBuilder.SetCommand("cat")
	commandBuilder.AddParameter(file)
	return commandBuilder.Build()
}
