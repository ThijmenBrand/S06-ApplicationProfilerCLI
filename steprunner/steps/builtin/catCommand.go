package builtin

import (
	"sue.com/application-profiler/commandbuilder"
	"sue.com/application-profiler/connectionmodule"
	ct "sue.com/application-profiler/steprunner/steps/commandtypes"
	"sue.com/application-profiler/utils"
)

type catStepFormat struct {
	File string
}

type catStepOutput struct {
	FileContent string
}

func ExecuteCatCommand(args map[string]interface{}, sudoClient connectionmodule.SudoClient, config map[string]interface{}) (*ct.CommandOutput, error) {
	cmdOutput, catArgs, ok := utils.ParseStepArguments[catStepFormat](args)
	if !ok {
		return cmdOutput, nil
	}

	command := buildCatCommand(catArgs.File)
	output, err := sudoClient.RunCommand(command)
	if err != nil {
		return ct.GetEmptyCommandOutput(), err
	}

	return &ct.CommandOutput{
		RawOutput: output,
		OutputObject: &catStepOutput{
			FileContent: output,
		},
	}, nil
}

// build cat command
// -> cat [filename]
func buildCatCommand(file string) string {
	commandBuilder := commandbuilder.GetCommandBuilder()
	commandBuilder.SetCommand("cat")
	commandBuilder.AddParameter(file)
	return commandBuilder.Build()
}
