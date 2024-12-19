package userinfo

import (
	"strings"

	"github.com/go-viper/mapstructure/v2"

	"sue.com/application-profiler/commands"
	"sue.com/application-profiler/commands/commandbuilder"
	ct "sue.com/application-profiler/steprunner/steps/commandtypes"
)

type UserInfoOutput struct {
	Username string
}

type UserInfoStepFormat struct {
	StartupCommand string `yaml:"startupCommand"`
}

func ExecuteGetProcessUserCommand(args map[string]interface{}, sudoClient commands.ISudoClient, config map[string]interface{}) (*ct.CommandOutput, error) {
	userInfoArgs := &UserInfoStepFormat{}
	err := mapstructure.Decode(args, userInfoArgs)
	if err != nil {
		return &ct.CommandOutput{}, err
	}

	command := createUserProcessCommand(userInfoArgs.StartupCommand)
	user, err := sudoClient.RunCommand(command)
	if err != nil {
		return &ct.CommandOutput{}, err
	}

	return &ct.CommandOutput{RawOutput: user, OutputObject: &UserInfoOutput{Username: user}}, nil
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
