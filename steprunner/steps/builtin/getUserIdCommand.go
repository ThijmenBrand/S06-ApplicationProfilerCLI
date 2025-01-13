package builtin

import (
	"sue.com/application-profiler/commandbuilder"
	"sue.com/application-profiler/connectionmodule"
	step_utils "sue.com/application-profiler/steprunner/steps/utils"
)

type userIdStepFormat struct {
	Username string `yaml:"username"`
}

func ExecuteGetUserIdCommand(args map[string]interface{}, sudoClient connectionmodule.SudoClient, config map[string]interface{}) (*step_utils.CommandOutput, error) {
	cmdOutput, userIdArgs, ok := step_utils.ParseStepArguments[userIdStepFormat](args)
	if !ok {
		return cmdOutput, nil
	}

	command := buildUserIdCommand(userIdArgs.Username)
	userId, err := sudoClient.RunCommand(command)
	if err != nil {
		return step_utils.GetEmptyCommandOutput(), err
	}

	return step_utils.CreateCommandOutput(userId, userId, ""), nil
}

// build user id search command
// -> id -u [username]
func buildUserIdCommand(username string) string {
	commandBuilder := commandbuilder.GetCommandBuilder()
	commandBuilder.SetCommand("id")
	commandBuilder.AddParameter("-u")
	commandBuilder.AddParameter(username)

	return commandBuilder.Build()
}
