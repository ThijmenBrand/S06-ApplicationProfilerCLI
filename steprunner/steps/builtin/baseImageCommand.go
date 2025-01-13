package builtin

import (
	"fmt"
	"strings"

	"sue.com/application-profiler/commandbuilder"
	"sue.com/application-profiler/configurationmodule"
	"sue.com/application-profiler/connectionmodule"
	step_utils "sue.com/application-profiler/steprunner/steps/utils"
	"sue.com/application-profiler/utils"
)

type baseImageParams struct {
	Language string
}

type baseImageOutput struct {
	Version     string
	DockerImage string
}

func ExecuteGetBaseImageCommand(args map[string]interface{}, sudoClient connectionmodule.SudoClient, config map[string]interface{}) (*step_utils.CommandOutput, error) {
	cmdOutput, baseImageArgs, ok := step_utils.ParseStepArguments[baseImageParams](args)
	if !ok {
		return cmdOutput, nil
	}

	// get the preconfigured language config. fails if not supported/available
	languageConfig, err := configurationmodule.GetLanguageConfig(baseImageArgs.Language)
	if err != nil {
		return step_utils.GetEmptyCommandOutput(), fmt.Errorf("could not get language config for %s", baseImageArgs.Language)
	}

	command, err := buildLanguageCommand(languageConfig)
	if err != nil {
		return step_utils.GetEmptyCommandOutput(), err
	}

	output, err := sudoClient.RunCommand(command)
	if err != nil {
		return step_utils.GetEmptyCommandOutput(), err
	}

	// regex out the version number needed for the base image
	version, err := utils.RunRegex(output, languageConfig.VersionRegex)
	version = strings.Split(version, ".")[0]
	if err != nil {
		return step_utils.GetEmptyCommandOutput(), fmt.Errorf("could not find version in output")
	}

	return step_utils.CreateCommandOutput(output, &baseImageOutput{
		Version:     version,
		DockerImage: languageConfig.BaseImageProvider,
	}, ""), nil
}

// get the version for the expected base image
// e.g. -> java --version
func buildLanguageCommand(langConf configurationmodule.LanguageConfig) (string, error) {
	builder := commandbuilder.GetCommandBuilder()
	builder.SetCommandName(langConf.Language + " base image")

	builder.SetCommand(langConf.Language)
	builder.AddParameter(langConf.VersionFlag)

	return builder.Build(), nil
}
