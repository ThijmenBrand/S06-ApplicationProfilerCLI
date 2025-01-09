package builtin

import (
	"sue.com/application-profiler/commandbuilder"
	"sue.com/application-profiler/connectionmodule"
	ct "sue.com/application-profiler/steprunner/steps/commandtypes"
	"sue.com/application-profiler/utils"
)

type userIdStepFormat struct {
	Username string `yaml:"username"`
}

type userIdOutput struct {
	UserId string
}

func ExecuteGetUserIdCommand(args map[string]interface{}, sudoClient connectionmodule.SudoClient, config map[string]interface{}) (*ct.CommandOutput, error) {
	cmdOutput, userIdArgs, ok := utils.ParseStepArguments[userIdStepFormat](args)
	if !ok {
		return cmdOutput, nil
	}

	command := buildUserIdCommand(userIdArgs.Username)
	userId, err := sudoClient.RunCommand(command)
	if err != nil {
		return ct.GetEmptyCommandOutput(), err
	}

	return &ct.CommandOutput{
		RawOutput: userId,
		OutputObject: &userIdOutput{
			UserId: userId,
		},
	}, nil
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
