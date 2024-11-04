package utils

import (
	"os"

	"gopkg.in/yaml.v3"
)

func ParseYamlFromFile(filePath string, targetStruct interface{}) {
	yamlFile, err := os.ReadFile(filePath)
	if err != nil {
		panic("Could not read file on path: " + filePath)
	}

	err = yaml.Unmarshal(yamlFile, targetStruct)
	if err != nil {
		panic("Could not parse yaml")
	}
}
