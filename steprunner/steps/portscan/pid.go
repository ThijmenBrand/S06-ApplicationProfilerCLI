package portscan

import (
	"fmt"

	"github.com/go-viper/mapstructure/v2"
	"sue.com/application-profiler/commands"
	"sue.com/application-profiler/commands/commandbuilder"
	"sue.com/application-profiler/configuration"
	ct "sue.com/application-profiler/steprunner/steps/commandtypes"
)

type PidStepFormat struct {
	Language string `yaml:"language"`
}

type PidOutput struct {
	Pid string
}

func ExecuteGetPidCommand(args map[string]interface{}, sudoClient commands.ISudoClient, config map[string]interface{}) (*ct.CommandOutput, error) {
	pidArgs := &PidStepFormat{}
	err := mapstructure.Decode(args, pidArgs)
	if err != nil {
		return ct.GetEmptyCommandOutput(), err
	}

	languageConfig, err := configuration.GetLanguageConfig(pidArgs.Language)
	if err != nil {
		return ct.GetEmptyCommandOutput(), fmt.Errorf("could not get language config for %s", pidArgs.Language)
	}

	command, err := BuildScanCommand(languageConfig)
	output, err := sudoClient.RunCommand(command)
	if err != nil {
		return ct.GetEmptyCommandOutput(), err
	}

	return &ct.CommandOutput{
		RawOutput: output,
		OutputObject: &PidOutput{
			Pid: output,
		},
	}, nil
}

func BuildScanCommand(langConf configuration.LanguageConfig) (string, error) {
	commandBuilder := commandbuilder.GetCommandBuilder()
	commandBuilder.SetCommand("ps axo pid,command")
	commandBuilder.AddPipe()
	commandBuilder.AddParameter("grep -i -E '%s'", langConf.ArtifactType)
	commandBuilder.AddPipe()
	commandBuilder.AddParameter("grep -v grep")
	commandBuilder.AddPipe()
	commandBuilder.AddParameter("awk '{print $1}'")
	return commandBuilder.Build(), nil
}
