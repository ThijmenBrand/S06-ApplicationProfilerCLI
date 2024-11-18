package userinfo

import (
	"fmt"
	"strings"

	"sue.com/application-profiler/commands"
	"sue.com/application-profiler/commands/commandbuilder"
	"sue.com/application-profiler/utils"
)

type UserInfoStepFormat struct {
	StartupCommand string `yaml:"startupCommand"`
}

func ExecuteGetProcessUserCommand(args map[string]interface{}, sudoClient commands.SudoClient) (string, error) {
	userInfoArgs := &UserInfoStepFormat{}
	err := utils.FillStruct(args, userInfoArgs)
	if err != nil {
		return "", err
	}

	//based on startup command, find user
	command := createCommand(userInfoArgs.StartupCommand)
	fmt.Println("Command: ", command)
	user, err := sudoClient.RunCommand(command)
	if err != nil {
		return "", err
	}

	return user, nil

	//get user and group from /etc/passwd

	//get group from /etc/group
}

func createCommand(startupCommand string) string {
	escapedPartialMatch := strings.ReplaceAll(startupCommand, " ", ".*")

	commandBuilder := commandbuilder.GetCommandBuilder()
	commandBuilder.SetCommand("ps aux")
	commandBuilder.AddPipe()
	commandBuilder.AddParameter("grep -i -E '%s'", escapedPartialMatch)
	commandBuilder.AddPipe()
	commandBuilder.AddParameter("grep -v grep")
	commandBuilder.AddPipe()
	commandBuilder.AddParameter("awk '{print $1}'")

	return commandBuilder.Build()
}
