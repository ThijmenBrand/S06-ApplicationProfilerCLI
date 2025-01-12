package builtin

import (
	"strings"

	"sue.com/application-profiler/commandbuilder"
	"sue.com/application-profiler/connectionmodule"
	ct "sue.com/application-profiler/steprunner/steps/commandtypes"
	"sue.com/application-profiler/utils"
)

type portStepFormat struct {
	Pid string `yaml:"PID"`
}

type portOutput struct {
	Port string
}

func ExecuteGetPortCommand(args map[string]interface{}, sudoClient connectionmodule.SudoClient, config map[string]interface{}) (*ct.CommandOutput, error) {
	cmdOutput, portArgs, ok := utils.ParseStepArguments[portStepFormat](args)
	if !ok {
		return cmdOutput, nil
	}

	// execute command with the inputted PID
	command := buildPortcommand(strings.TrimSpace(portArgs.Pid))
	output, err := sudoClient.RunCommand(command)
	if err != nil {
		return ct.GetEmptyCommandOutput(), err
	}

	return &ct.CommandOutput{
		RawOutput: output,
		OutputObject: &portOutput{
			Port: output,
		},
	}, nil
}

// build the port detection command
// -> ss -tulnp | grep '[PID]' | awk '{print $5}" | awk -F':' '{print $NF}'"
func buildPortcommand(pid string) string {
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
