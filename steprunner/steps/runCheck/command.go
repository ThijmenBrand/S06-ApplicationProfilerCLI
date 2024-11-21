package runCheck

import (
	"fmt"
	"github.com/go-viper/mapstructure/v2"
	"strings"
	"sue.com/application-profiler/configuration"

	"sue.com/application-profiler/commands"
	"sue.com/application-profiler/commands/commandbuilder"
)

type runCheckStepFormat struct {
	Language       string
	StartupCommand string `yaml:"startupCommand"`
}

func ExecuteRunCheckCommand(args map[string]interface{}, sudoClient commands.SudoClient) (string, error) {
	runCheckArgs := &runCheckStepFormat{}
	err := mapstructure.Decode(args, runCheckArgs)
	if err != nil {
		return "", err
	}

	languageConfig, err := configuration.GetLanguageConfig(runCheckArgs.Language)
	if err != nil {
		return "", fmt.Errorf("could not get language config for %s", runCheckArgs.Language)
	}

	command, err := BuildCatCommand(languageConfig)
	output, err := sudoClient.RunCommand(command)
	if err != nil {
		return "", err
	}

	if compareProcess(runCheckArgs.StartupCommand, output) {
		return "", fmt.Errorf("unable to find expected process, please use the startcommand to run your application and then restart the profiler")
	}

	return output, nil
}

func BuildCatCommand(langConf configuration.LanguageConfig) (string, error) {
	commandBuilder := commandbuilder.GetCommandBuilder()
	commandBuilder.SetCommand("pgrep -af ")
	commandBuilder.AddParameter(langConf.Language)
	commandBuilder.AddPipe()
	commandBuilder.AddParameter("head -n 1")

	return commandBuilder.Build(), nil
}

func compareProcess(startupCommand string, outputProcess string) bool {
	startupCommand = strings.TrimSpace(startupCommand)
	outputParts := strings.Fields(outputProcess)
	outputProcess = strings.Join(outputParts[1:], " ")
	outputProcess = strings.TrimSpace(outputProcess)
	if strings.Compare(startupCommand, outputProcess) != 0 {
		return true
	}
	return false
}
