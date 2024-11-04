package base_image

import (
	"fmt"

	"github.com/melbahja/goph"
	"sue.com/application-profiler/commands"
	"sue.com/application-profiler/commands/commandbuilder"
	"sue.com/application-profiler/configuration"
	"sue.com/application-profiler/utils"
)

type BaseImageParams struct {
	Language string
	Test     map[string]string
}

func Execute(args map[string]interface{}, client *goph.Client) (string, error) {
	baseImageArgs := &BaseImageParams{}
	err := utils.FillStruct(args, baseImageArgs)
	if err != nil {
		return "", err
	}

	command, err := BuildCommand(baseImageArgs.Language)
	if err != nil {
		return "", err
	}

	output, err := commands.RunCommand(client, command)
	if err != nil {
		return "", err
	}

	fmt.Println(output)

	return "", nil
}

func BuildCommand(language string) (string, error) {
	builder := commandbuilder.GetCommandBuilder()
	builder.SetCommandName(language + " base image")

	languageConfig, err := configuration.GetLanguageConfig(language)
	if err != nil {
		return "", fmt.Errorf("could not get language config for %s", language)
	}

	builder.SetCommand(language)
	builder.AddParameter(languageConfig.VersionFlag)

	return builder.Build(), nil
}
