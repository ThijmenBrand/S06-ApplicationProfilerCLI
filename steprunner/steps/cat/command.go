package cat

import (
	"fmt"

	"github.com/melbahja/goph"
	"sue.com/application-profiler/commands"
	"sue.com/application-profiler/commands/commandbuilder"
	"sue.com/application-profiler/utils"
)

type CatStepFormat struct {
	File string
}

func Execute(args map[string]interface{}, client *goph.Client) (string, error) {
	catArgs := &CatStepFormat{}
	err := utils.FillStruct(args, catArgs)
	if err != nil {
		return "", err
	}

	command := BuildCatCommand(catArgs.File)
	output, err := commands.RunCommand(client, command)
	if err != nil {
		return "", err
	}

	fmt.Println(output)

	return "", nil
}

func BuildCatCommand(file string) string {
	commandBuilder := commandbuilder.GetCommandBuilder()
	commandBuilder.SetCommand("cat")
	commandBuilder.AddParameter(file)
	return commandBuilder.Build()
}
