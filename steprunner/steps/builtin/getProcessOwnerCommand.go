package builtin

import (
	"strings"

	"sue.com/application-profiler/commandbuilder"
	"sue.com/application-profiler/connectionmodule"
	step_utils "sue.com/application-profiler/steprunner/steps/utils"
)

type userInfoStepFormat struct {
	StartupCommand string `yaml:"startupCommand"`
}

func ExecuteGetProcessUserCommand(args map[string]interface{}, sudoClient connectionmodule.SudoClient, config map[string]interface{}) (*step_utils.CommandOutput, error) {
	cmdOutput, userInfoArgs, ok := step_utils.ParseStepArguments[userInfoStepFormat](args)
	if !ok {
		return cmdOutput, nil
	}

	command := BuildUserProcessCommand(userInfoArgs.StartupCommand)
	user, err := sudoClient.RunCommand(command)
	if err != nil {
		return &step_utils.CommandOutput{}, err
	}

	return step_utils.CreateCommandOutput(user, user, ""), nil
}

// build the process owner command
// -> ps axo user:20,commmand } grep -i -E '[Statrup Command]' | grep -v grep | awk '{print $1}'
func BuildUserProcessCommand(startupCommand string) string {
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
