package builtin

import (
	"fmt"

	"sue.com/application-profiler/commandbuilder"
	"sue.com/application-profiler/configurationmodule"
	"sue.com/application-profiler/connectionmodule"
	ct "sue.com/application-profiler/steprunner/steps/commandtypes"
	"sue.com/application-profiler/utils"
)

type pidStepFormat struct {
	Language string `yaml:"language"`
}

type pidOutput struct {
	Pid string
}

func ExecuteGetPidCommand(args map[string]interface{}, sudoClient connectionmodule.SudoClient, config map[string]interface{}) (*ct.CommandOutput, error) {
	cmdOutput, pidArgs, ok := utils.ParseStepArguments[pidStepFormat](args)
	if !ok {
		return cmdOutput, nil
	}

	// get the preconfigured language config. fails if not supported/available
	languageConfig, err := configurationmodule.GetLanguageConfig(pidArgs.Language)
	if err != nil {
		return ct.GetEmptyCommandOutput(), fmt.Errorf("could not get language config for %s", pidArgs.Language)
	}

	command := BuildScanCommand(languageConfig)
	output, err := sudoClient.RunCommand(command)
	if err != nil {
		return ct.GetEmptyCommandOutput(), err
	}

	return &ct.CommandOutput{
		RawOutput: output,
		OutputObject: &pidOutput{
			Pid: output,
		},
	}, nil
}

// build the pid scanner command
// -> ps axo pid,command | grep -i -E '[Artifact Type]' | grep -v grep | awk '{print $1}'
func BuildScanCommand(langConf configurationmodule.LanguageConfig) string {
	commandBuilder := commandbuilder.GetCommandBuilder()
	commandBuilder.SetCommand("ps axo pid,command")
	commandBuilder.AddPipe()
	commandBuilder.AddParameter("grep -i -E '%s'", langConf.ArtifactType)
	commandBuilder.AddPipe()
	commandBuilder.AddParameter("grep -v grep")
	commandBuilder.AddPipe()
	commandBuilder.AddParameter("awk '{print $1}'")
	return commandBuilder.Build()
}
