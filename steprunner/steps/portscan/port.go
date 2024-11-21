package portscan

import (
	"github.com/go-viper/mapstructure/v2"
	"strings"
	"sue.com/application-profiler/commands"
	"sue.com/application-profiler/commands/commandbuilder"
)

type PortStepFormat struct {
	Pid string `yaml:"PID"`
}

func ExecuteGetPortCommand(args map[string]interface{}, sudoClient commands.SudoClient) (string, error) {
	portArgs := &PortStepFormat{}
	err := mapstructure.Decode(args, portArgs)
	if err != nil {
		return "", err
	}

	command := BuildPortcommand(strings.TrimSpace(portArgs.Pid))
	output, err := sudoClient.RunCommand(command)
	if err != nil {
		return "", err
	}

	return output, nil
}

func BuildPortcommand(pid string) string {
	commandBuilder := commandbuilder.GetCommandBuilder()
	commandBuilder.SetCommand("ss -tulnp")
	commandBuilder.AddPipe()
	commandBuilder.AddParameter("grep '%s'", pid)
	commandBuilder.AddPipe()
	commandBuilder.AddParameter("awk '{print $5}'")
	commandBuilder.AddPipe()
	commandBuilder.AddParameter("awk -F':' '{print $NF}'")

	return commandBuilder.Build()
}
