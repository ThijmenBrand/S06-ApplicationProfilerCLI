package base_image

import (
	"fmt"
	"strings"

	"github.com/go-viper/mapstructure/v2"

	"sue.com/application-profiler/commands"
	"sue.com/application-profiler/commands/commandbuilder"
	"sue.com/application-profiler/configuration"
	ct "sue.com/application-profiler/steprunner/steps/commandtypes"
	"sue.com/application-profiler/utils"
)

type BaseImageParams struct {
	Language string
}


type BaseImageOutput struct {
	Version     string
	DockerImage string
}

func ExecuteGetBaseImageCommand(args map[string]interface{}, sudoClient commands.ISudoClient, config map[string]interface{}) (*ct.CommandOutput, error) {
	baseImageArgs := &BaseImageParams{}
	err := mapstructure.Decode(args, baseImageArgs)
	if err != nil {
		return ct.GetEmptyCommandOutput(), err
	}

	languageConfig, err := configuration.GetLanguageConfig(baseImageArgs.Language)
	if err != nil {
		return ct.GetEmptyCommandOutput(), fmt.Errorf("could not get language config for %s", baseImageArgs.Language)
	}

	command, err := BuildCommand(languageConfig)
	if err != nil {
		return ct.GetEmptyCommandOutput(), err
	}

	output, err := sudoClient.RunCommand(command)
	if err != nil {
		return ct.GetEmptyCommandOutput(), err
	}
	//TODO: use fallback version if version is not found
	version, err := utils.RunRegex(output, languageConfig.VersionRegex)
	version = strings.Split(version, ".")[0]
	if err != nil {
		return ct.GetEmptyCommandOutput(), fmt.Errorf("could not find version in output")
	}

	return &ct.CommandOutput{
		RawOutput: version,
		OutputObject: &BaseImageOutput{
			Version:     version,
			DockerImage: languageConfig.BaseImageProvider,
		},
	}, nil
}

func BuildCommand(langConf configuration.LanguageConfig) (string, error) {
	builder := commandbuilder.GetCommandBuilder()
	builder.SetCommandName(langConf.Language + " base image")

	builder.SetCommand(langConf.Language)
	builder.AddParameter(langConf.VersionFlag)

	return builder.Build(), nil
}
