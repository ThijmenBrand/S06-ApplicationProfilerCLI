package userinfo

import (
	"github.com/go-viper/mapstructure/v2"

	"sue.com/application-profiler/commands"
	"sue.com/application-profiler/commands/commandbuilder"
	ct "sue.com/application-profiler/steprunner/steps/commandtypes"
)

type UserIdStepFormat struct {
	Username string `yaml:"username"`
}

func ExecuteGetUserIdCommand(args map[string]interface{}, sudoClient commands.ISudoClient) (*ct.CommandOutput, error) {
	userIdArgs := &UserIdStepFormat{}
	err := mapstructure.Decode(args, userIdArgs)
	if err != nil {
		return ct.GetEmptyCommandOutput(), err
	}

	command := createUserIdCommand(userIdArgs.Username)
	userId, err := sudoClient.RunCommand(command)
	if err != nil {
		return ct.GetEmptyCommandOutput(), err
	}

	return &ct.CommandOutput{RawOutput: userId}, nil
}

func createUserIdCommand(username string) string {
	commandBuilder := commandbuilder.GetCommandBuilder()
	commandBuilder.SetCommand("id")
	commandBuilder.AddParameter("-u")
	commandBuilder.AddParameter(username)

	return commandBuilder.Build()
}
