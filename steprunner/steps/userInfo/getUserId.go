package userinfo

import (
	"github.com/go-viper/mapstructure/v2"

	"sue.com/application-profiler/commands"
	"sue.com/application-profiler/commands/commandbuilder"
)

type UserIdStepFormat struct {
	Username string `yaml:"username"`
}

func ExecuteGetUserIdCommand(args map[string]interface{}, sudoClient commands.SudoClient) (string, string, error) {
	userIdArgs := &UserIdStepFormat{}
	err := mapstructure.Decode(args, userIdArgs)
	if err != nil {
		return "", "", err
	}

	command := createUserIdCommand(userIdArgs.Username)
	userId, err := sudoClient.RunCommand(command)
	if err != nil {
		return "", "", err
	}

	return userId, "", nil
}

func createUserIdCommand(username string) string {
	commandBuilder := commandbuilder.GetCommandBuilder()
	commandBuilder.SetCommand("id")
	commandBuilder.AddParameter("-u")
	commandBuilder.AddParameter(username)

	return commandBuilder.Build()
}
