package portscan

import (
	"fmt"
	"sue.com/application-profiler/commands"
	"sue.com/application-profiler/commands/commandbuilder"
	"sue.com/application-profiler/configuration"
	"sue.com/application-profiler/utils"
)

type PidStepFormat struct {
	Language string `yaml:"language"`
}

func ExecuteGetPidCommand(args map[string]interface{}, sudoClient commands.SudoClient) (string, error) {
	pidArgs := &PidStepFormat{}
	err := utils.FillStruct(args, pidArgs)
	if err != nil {
		return "", err
	}

	languageConfig, err := configuration.GetLanguageConfig(pidArgs.Language)
	if err != nil {
		return "", fmt.Errorf("could not get language config for %s", pidArgs.Language)
	}

	command, err := BuildScanCommand(languageConfig)
	output, err := sudoClient.RunCommand(command)
	if err != nil {
		return "", err
	}

	return output, nil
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
