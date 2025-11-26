package builtin

import (
	"strings"

	"sue.com/application-profiler/commandbuilder"
	"sue.com/application-profiler/connectionmodule"
	step_utils "sue.com/application-profiler/steprunner/steps/utils"
)

type portStepFormat struct {
	Pid string `yaml:"PID"`
}

func ExecuteGetPortCommand(args map[string]interface{}, sudoClient connectionmodule.SudoClient, config map[string]interface{}) (*step_utils.CommandOutput, error) {
	cmdOutput, portArgs, ok := step_utils.ParseStepArguments[portStepFormat](args)
	if !ok {
		return cmdOutput, nil
	}

	// execute command with the inputted PID
	command := buildPortcommand(strings.TrimSpace(portArgs.Pid))
	output, err := sudoClient.RunCommand(command)
	if err != nil {
		return step_utils.GetEmptyCommandOutput(), err
	}

	return step_utils.CreateCommandOutput(output, output, ""), nil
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
