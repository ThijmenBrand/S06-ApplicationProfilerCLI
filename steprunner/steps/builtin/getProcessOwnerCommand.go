package builtin

import (
	"strings"

	"sue.com/application-profiler/commandbuilder"
	"sue.com/application-profiler/connectionmodule"
	ct "sue.com/application-profiler/steprunner/steps/commandtypes"
	"sue.com/application-profiler/utils"
)

type userInfoStepFormat struct {
	StartupCommand string `yaml:"startupCommand"`
}

type userInfoOutput struct {
	Username string
}

func ExecuteGetProcessUserCommand(args map[string]interface{}, sudoClient connectionmodule.SudoClient, config map[string]interface{}) (*ct.CommandOutput, error) {
	cmdOutput, userInfoArgs, ok := utils.ParseStepArguments[userInfoStepFormat](args)
	if !ok {
		return cmdOutput, nil
	}

	command := BuildUserProcessCommand(userInfoArgs.StartupCommand)
	user, err := sudoClient.RunCommand(command)
	if err != nil {
		return &ct.CommandOutput{}, err
	}

	return &ct.CommandOutput{RawOutput: user, OutputObject: &userInfoOutput{Username: user}}, nil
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
