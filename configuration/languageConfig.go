package configuration

import (
	"fmt"

	"sue.com/application-profiler/utils"
)

type LanguageConfig struct {
	Language          string `yaml:"language"`
	VersionFlag       string `yaml:"version_flag"`
	VersionRegex      string `yaml:"version_regex"`
	BaseImageProvider string `yaml:"base_image_provider"`
}

func GetLanguageConfig(language string) (LanguageConfig, error) {
	filePath := "configuration/langs/" + language + ".yml"
	err := utils.FindFile(filePath)
	if err != nil {
		return LanguageConfig{}, err
	}

	fmt.Println("Found language config file: " + filePath)

	var languageConfig LanguageConfig
	utils.ParseYamlFromFile(filePath, &languageConfig)

	return languageConfig, nil
}
