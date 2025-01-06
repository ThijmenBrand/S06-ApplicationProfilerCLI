package configurationmodule

import "sue.com/application-profiler/utils"

type DockerfileTemplate struct {
	Layers []map[string]map[string]interface{} `yaml:"layers"`
}

func LoadDockerfileTemplate(language string) (DockerfileTemplate, error) {
	var dockerfile DockerfileTemplate
	utils.ParseYamlFromFile("config/dockerfile/"+language+".dockerfile.yaml", &dockerfile)

	return dockerfile, nil
}
