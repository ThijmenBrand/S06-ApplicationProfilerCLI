package checkPid

import (
	"fmt"
	"strings"

	"github.com/go-viper/mapstructure/v2"
	"sue.com/application-profiler/commands"
	"sue.com/application-profiler/commands/commandbuilder"
	ct "sue.com/application-profiler/steprunner/steps/commandtypes"
)

type runCheckStepFormat struct {
	StartupCommand string `yaml:"startupCommand"`
}


type RunCheckOutput struct {
	Pid string
}

func ExecuteRunCheckCommand(args map[string]interface{}, sudoClient commands.ISudoClient, config map[string]interface{}) (*ct.CommandOutput, error) {

	runCheckArgs := &runCheckStepFormat{}
	err := mapstructure.Decode(args, runCheckArgs)
	if err != nil {
		return ct.GetEmptyCommandOutput(), err
	}

	command := BuildCatCommand(runCheckArgs.StartupCommand)
	process, err := sudoClient.RunCommand(command)
	if err != nil {
		return ct.GetEmptyCommandOutput(), err
	}

	output, err := getPid(process)
	if err != nil {
		return ct.GetEmptyCommandOutput(), err
	}

	return &ct.CommandOutput{
		RawOutput: output,
		OutputObject: &RunCheckOutput{
			Pid: output,
		},
	}, nil
}

func BuildCatCommand(startupCommand string) string {
	escapedPartialMatch := strings.ReplaceAll(startupCommand, " ", ".*")
	commandBuilder := commandbuilder.GetCommandBuilder()
	commandBuilder.SetCommand("pgrep -af")
	commandBuilder.AddParameter(escapedPartialMatch)
	commandBuilder.AddPipe()
	commandBuilder.AddParameter("grep -v grep")
	commandBuilder.AddPipe()
	commandBuilder.AddParameter("head -n 1")

	return commandBuilder.Build()
}

func getPid(commandResult string) (string, error) {
	if len(strings.TrimSpace(commandResult)) == 0 {
		return "", fmt.Errorf("unable to find expected process, please use the startcommand to run your application and then restart the profiler")
	}

	resultParts := strings.Fields(commandResult)
	if len(resultParts) > 0 {
		pid := resultParts[0]
		return pid, nil
	} else {
		return "", fmt.Errorf("process found but no PID, remove running process step and restart profiler")
	}
}
