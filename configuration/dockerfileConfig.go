package configuration

import "sue.com/application-profiler/utils"

type DockerfileTemplate struct {
	Layers []map[string]map[string]interface{} `yaml:"layers"`
}

func LoadDockerfileTemplate(language string) (DockerfileTemplate, error) {
	var dockerfile DockerfileTemplate
	utils.ParseYamlFromFile("configuration/dockerfile/"+language+".dockerfile.yaml", &dockerfile)

	return dockerfile, nil
}
