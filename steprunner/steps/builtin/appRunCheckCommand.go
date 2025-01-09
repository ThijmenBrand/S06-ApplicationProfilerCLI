package builtin

import (
	"fmt"
	"strings"

	"sue.com/application-profiler/commandbuilder"
	"sue.com/application-profiler/connectionmodule"
	ct "sue.com/application-profiler/steprunner/steps/commandtypes"
	"sue.com/application-profiler/utils"
)

type runCheckStepFormat struct {
	StartupCommand string `yaml:"startupCommand"`
}

type runCheckOutput struct {
	Pid string
}

func ExecuteRunCheckCommand(args map[string]interface{}, sudoClient connectionmodule.SudoClient, config map[string]interface{}) (*ct.CommandOutput, error) {
	cmdOutput, runCheckargs, ok := utils.ParseStepArguments[runCheckStepFormat](args)
	if !ok {
		return cmdOutput, nil
	}

	command := buildRunCheckCommand(runCheckargs.StartupCommand)
	process, err := sudoClient.RunCommand(command)
	// check if the ran command provides and output and no error
	if err != nil {
		return ct.GetEmptyCommandOutput(), err
	}
	if process == "" {
		return ct.GetEmptyCommandOutput(), fmt.Errorf("process not found")
	}

	//get Pid from the command output
	output, err := getPid(process)
	if err != nil {
		return ct.GetEmptyCommandOutput(), err
	}

	return &ct.CommandOutput{
		RawOutput: output,
		OutputObject: &runCheckOutput{
			Pid: output,
		},
	}, nil
}

// generates the run check command in bash
// -> pgrep -af [startup command] | grep -v grep | head -n 1
// checks for processes that is started up using the mentioned startup command
func buildRunCheckCommand(startupCommand string) string {
	escapedPartialMatch := strings.ReplaceAll(startupCommand, " ", ".*")
	commandBuilder := commandbuilder.GetCommandBuilder()
	commandBuilder.SetCommand("pgrep -af ")
	commandBuilder.AddParameter(escapedPartialMatch)
	commandBuilder.AddPipe()
	commandBuilder.AddParameter("grep -v grep")
	commandBuilder.AddPipe()
	commandBuilder.AddParameter("head -n 1")

	return commandBuilder.Build()
}

func getPid(commandResult string) (string, error) {
	// fails if output is empty
	if len(strings.TrimSpace(commandResult)) == 0 {
		return "", fmt.Errorf("unable to find expected process, please use the startcommand to run your application and then restart the profiler")
	}

	// extract the PID section from the output
	resultParts := strings.Fields(commandResult)
	if len(resultParts) > 0 {
		pid := resultParts[0]
		return pid, nil
	} else {
		return "", fmt.Errorf("process found but no PID, remove running process step and restart profiler")
	}
}
