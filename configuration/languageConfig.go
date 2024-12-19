package configuration

import (
	log "github.com/sirupsen/logrus"

	"sue.com/application-profiler/utils"
)

type LanguageConfig struct {
	Language          string `yaml:"language"`
	VersionFlag       string `yaml:"version_flag"`
	VersionRegex      string `yaml:"version_regex"`
	BaseImageProvider string `yaml:"base_image_provider"`
	ArtifactType      string `yaml:"artifact_type"`
}

type GetLanguageConfigFunc func(language string) (LanguageConfig, error)

func GetLanguageConfig(language string) (LanguageConfig, error) {
	filePath := "configuration/langs/" + language + ".yml"
	err := utils.FindFile(filePath)
	if err != nil {
		return LanguageConfig{}, err
	}

	log.Infof("Found language config file: %s\n", filePath)

	var languageConfig LanguageConfig
	utils.ParseYamlFromFile(filePath, &languageConfig)

	return languageConfig, nil
}
