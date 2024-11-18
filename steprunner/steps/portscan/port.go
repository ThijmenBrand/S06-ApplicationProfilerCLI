package portscan

import (
	"sue.com/application-profiler/commands"
	"sue.com/application-profiler/commands/commandbuilder"
	"sue.com/application-profiler/utils"
)

type PortStepFormat struct {
	File string
}

func ExecutePort(args map[string]interface{}, sudoClient commands.SudoClient) (string, error) {
	scanArgs := &ScanStepFormat{}
	err := utils.FillStruct(args, scanArgs)
	if err != nil {
		return "", err
	}

	command := BuildPortcommand(scanArgs.File)
	output, err := sudoClient.RunCommand(command)
	if err != nil {
		return "", err
	}

	return output, nil
}

func BuildPortcommand(file string) string {
	commandBuilder := commandbuilder.GetCommandBuilder()
	commandBuilder.SetCommand("ss")
	commandBuilder.AddParameter("-tulnp")
	//pipe waiting for merge
	//commandBuilder.AddPipe()

	//use output of other command to get PID
	//commandBuilder.AddParameter("grep '%s'", pid)

	return commandBuilder.Build()
}
