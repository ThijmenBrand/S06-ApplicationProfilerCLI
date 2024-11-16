package userinfo

import (
	"sue.com/application-profiler/commands"
	"sue.com/application-profiler/utils"
)

type UserInfoStepFormat struct {
	StartupCommand string `yaml:"startupCommand"`
}

func Execute(args map[string]interface{}, sudoClient commands.SudoClient) (string, error) {
	userInfoArgs := &UserInfoStepFormat{}
	err := utils.FillStruct(args, userInfoArgs)
	if err != nil {
		return "", err
	}

	//based on startup command, find user
	users, err := sudoClient.RunCommand("ps aux | grep ' " + userInfoArgs.StartupCommand + "' | grep -v grep | awk '{print $1}'")
	if err != nil {
		return "", err
	}

	return users, nil

	//get user and group from /etc/passwd

	//get group from /etc/group
}
