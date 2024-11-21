package base_image

import (
	"fmt"

	"github.com/go-viper/mapstructure/v2"

	"sue.com/application-profiler/commands"
	"sue.com/application-profiler/commands/commandbuilder"
	"sue.com/application-profiler/configuration"
	"sue.com/application-profiler/utils"
)

type BaseImageParams struct {
	Language string
	Test     map[string]string
}

func ExecuteGetBaseImageCommand(args map[string]interface{}, sudoClient commands.SudoClient) (string, string, error) {
	baseImageArgs := &BaseImageParams{}
	err := mapstructure.Decode(args, baseImageArgs)
	if err != nil {
		return "", "", err
	}

	languageConfig, err := configuration.GetLanguageConfig(baseImageArgs.Language)
	if err != nil {
		return "", "", fmt.Errorf("could not get language config for %s", baseImageArgs.Language)
	}

	command, err := BuildCommand(languageConfig)
	if err != nil {
		return "", "", err
	}

	output, err := sudoClient.RunCommand(command)
	if err != nil {
		return "", "", err
	}
	//TODO: use fallback version if version is not found
	version, err := utils.RunRegex(output, languageConfig.VersionRegex)
	if err != nil {
		return "", "", fmt.Errorf("could not find version in output")
	}

	return version, "", nil
}

func BuildCommand(langConf configuration.LanguageConfig) (string, error) {
	builder := commandbuilder.GetCommandBuilder()
	builder.SetCommandName(langConf.Language + " base image")

	builder.SetCommand(langConf.Language)
	builder.AddParameter(langConf.VersionFlag)

	return builder.Build(), nil
}
