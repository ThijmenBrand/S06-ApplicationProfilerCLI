package userinfo

import (
	"strings"

	"github.com/go-viper/mapstructure/v2"

	"sue.com/application-profiler/commands"
	"sue.com/application-profiler/commands/commandbuilder"
)

type UserInfoStepFormat struct {
	StartupCommand string `yaml:"startupCommand"`
}

func ExecuteGetProcessUserCommand(args map[string]interface{}, sudoClient commands.SudoClient) (string, string, error) {
	userInfoArgs := &UserInfoStepFormat{}
	err := mapstructure.Decode(args, userInfoArgs)
	if err != nil {
		return "", "", err
	}

	command := createUserProcessCommand(userInfoArgs.StartupCommand)
	user, err := sudoClient.RunCommand(command)
	if err != nil {
		return "", "", err
	}

	return user, "", nil
}

func createUserProcessCommand(startupCommand string) string {
	escapedPartialMatch := strings.ReplaceAll(startupCommand, " ", ".*")

	commandBuilder := commandbuilder.GetCommandBuilder()
	commandBuilder.SetCommand("ps axo user:20,command")
	commandBuilder.AddPipe()
	commandBuilder.AddParameter("grep -i -E '%s'", escapedPartialMatch)
	commandBuilder.AddPipe()
	commandBuilder.AddParameter("grep -v grep")
	commandBuilder.AddPipe()
	commandBuilder.AddParameter("awk '{print $1}'")

	return commandBuilder.Build()
}
