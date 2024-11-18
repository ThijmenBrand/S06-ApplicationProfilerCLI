package portscan

import (
	"sue.com/application-profiler/commands"
	"sue.com/application-profiler/commands/commandbuilder"
	"sue.com/application-profiler/utils"
)

type ScanStepFormat struct {
	File string
}

func ExecutePid(args map[string]interface{}, sudoClient commands.SudoClient) (string, error) {
	scanArgs := &ScanStepFormat{}
	err := utils.FillStruct(args, scanArgs)
	if err != nil {
		return "", err
	}

	command := BuildScanCommand(scanArgs.File)
	output, err := sudoClient.RunCommand(command)
	if err != nil {
		return "", err
	}

	return output, nil
}

func BuildScanCommand(file string) string {
	commandBuilder := commandbuilder.GetCommandBuilder()
	commandBuilder.SetCommand("ps aux")
	//pipe waiting for merge
	//commandBuilder.AddPipe()

	//use linux.yml to get language artifact for command
	//commandBuilder.AddParameter("grep -i -E '%s'", escapedPartialMatch)

	//commandBuilder.AddPipe()
	//commandBuilder.AddParameter("grep -v grep")
	return commandBuilder.Build()
}
