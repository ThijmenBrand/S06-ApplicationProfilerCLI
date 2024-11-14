package userinfo

import "sue.com/application-profiler/commands"

type UserInfoStepFormat struct {
}

func Execute(args map[string]interface{}, sudoClient commands.SudoClient) (string, error) {
	return sudoClient.RunCommand("whoami")
}
