package portscan

import (
	"strings"

	"github.com/go-viper/mapstructure/v2"
	"sue.com/application-profiler/commands"
	"sue.com/application-profiler/commands/commandbuilder"
	ct "sue.com/application-profiler/steprunner/steps/commandtypes"
)

type PortStepFormat struct {
	Pid string `yaml:"PID"`
}

type PortOutput struct {
	Port string
}

func ExecuteGetPortCommand(args map[string]interface{}, sudoClient commands.ISudoClient, config map[string]interface{}) (*ct.CommandOutput, error) {
	portArgs := &PortStepFormat{}
	err := mapstructure.Decode(args, portArgs)
	if err != nil {
		return ct.GetEmptyCommandOutput(), err
	}

	command := BuildPortcommand(strings.TrimSpace(portArgs.Pid))
	output, err := sudoClient.RunCommand(command)
	if err != nil {
		return ct.GetEmptyCommandOutput(), err
	}

	return &ct.CommandOutput{
		RawOutput: output,
		OutputObject: &PortOutput{
			Port: output,
		},
	}, nil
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
