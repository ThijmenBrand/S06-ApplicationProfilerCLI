package portscan

import (
	"sue.com/application-profiler/commands"
	"sue.com/application-profiler/commands/commandbuilder"
	"sue.com/application-profiler/utils"
)

type PortStepFormat struct {
	Pid string `yaml:"PID"`
}

func ExecuteGetPortCommand(args map[string]interface{}, sudoClient commands.SudoClient) (string, error) {
	portArgs := &PortStepFormat{}
	err := utils.FillStruct(args, portArgs)
	if err != nil {
		return "", err
	}

	command := BuildPortcommand(portArgs.Pid)
	output, err := sudoClient.RunCommand(command)
	if err != nil {
		return "", err
	}

	return output, nil
}

func BuildPortcommand(pid string) string {
	commandBuilder := commandbuilder.GetCommandBuilder()
	commandBuilder.SetCommand("ss")
	commandBuilder.AddParameter("-tulnp")
	commandBuilder.AddPipe()
	//use output of other command to get PID
	commandBuilder.AddParameter("grep '%s'", pid)

	return commandBuilder.Build()
}
