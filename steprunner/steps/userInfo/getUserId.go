package userinfo

import (
	"sue.com/application-profiler/commands"
	"sue.com/application-profiler/commands/commandbuilder"
	"sue.com/application-profiler/utils"
)

type UserIdStepFormat struct {
	Username string `yaml:"username"`
}

func ExecuteGetUserIdCommand(args map[string]interface{}, sudoClient commands.SudoClient) (string, error) {
	userIdArgs := &UserIdStepFormat{}
	err := utils.FillStruct(args, userIdArgs)
	if err != nil {
		return "", err
	}

	// based on username, find user
	command := createUserIdCommand(userIdArgs.Username)
	userId, err := sudoClient.RunCommand(command)
	if err != nil {
		return "", err
	}

	return userId, nil
}

func createUserIdCommand(username string) string {
	commandBuilder := commandbuilder.GetCommandBuilder()
	commandBuilder.SetCommand("id")
	commandBuilder.AddParameter("-u")
	commandBuilder.AddParameter(username)

	return commandBuilder.Build()
}
