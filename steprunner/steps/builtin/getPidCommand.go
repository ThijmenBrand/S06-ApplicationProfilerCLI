package builtin

import (
	"fmt"

	"sue.com/application-profiler/commandbuilder"
	"sue.com/application-profiler/configurationmodule"
	"sue.com/application-profiler/connectionmodule"
	step_utils "sue.com/application-profiler/steprunner/steps/utils"
)

type pidStepFormat struct {
	Language string `yaml:"language"`
}

func ExecuteGetPidCommand(args map[string]interface{}, sudoClient connectionmodule.SudoClient, config map[string]interface{}) (*step_utils.CommandOutput, error) {
	cmdOutput, pidArgs, ok := step_utils.ParseStepArguments[pidStepFormat](args)
	if !ok {
		return cmdOutput, nil
	}

	// get the preconfigured language config. fails if not supported/available
	languageConfig, err := configurationmodule.GetLanguageConfig(pidArgs.Language)
	if err != nil {
		return step_utils.GetEmptyCommandOutput(), fmt.Errorf("could not get language config for %s", pidArgs.Language)
	}

	command := BuildScanCommand(languageConfig)
	output, err := sudoClient.RunCommand(command)
	if err != nil {
		return step_utils.GetEmptyCommandOutput(), err
	}

	return step_utils.CreateCommandOutput(output, output, ""), nil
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
