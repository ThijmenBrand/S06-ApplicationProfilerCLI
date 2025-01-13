package builtin

import (
	"sue.com/application-profiler/commandbuilder"
	"sue.com/application-profiler/connectionmodule"
	step_utils "sue.com/application-profiler/steprunner/steps/utils"
)

type catStepFormat struct {
	File string
}

func ExecuteCatCommand(args map[string]interface{}, sudoClient connectionmodule.SudoClient, config map[string]interface{}) (*step_utils.CommandOutput, error) {
	cmdOutput, catArgs, ok := step_utils.ParseStepArguments[catStepFormat](args)
	if !ok {
		return cmdOutput, nil
	}

	command := buildCatCommand(catArgs.File)
	output, err := sudoClient.RunCommand(command)
	if err != nil {
		return step_utils.GetEmptyCommandOutput(), err
	}

	return step_utils.CreateCommandOutput(output, output, ""), nil
}

// build cat command
// -> cat [filename]
func buildCatCommand(file string) string {
	commandBuilder := commandbuilder.GetCommandBuilder()
	commandBuilder.SetCommand("cat")
	commandBuilder.AddParameter(file)
	return commandBuilder.Build()
}
