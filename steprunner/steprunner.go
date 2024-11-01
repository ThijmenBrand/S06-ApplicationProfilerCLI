package steprunner

import (
	"fmt"
	"os"

	"github.com/melbahja/goph"
	"gopkg.in/yaml.v3"
	"sue.com/application-profiler/steprunner/steps"
)

func ParseYamlFile(filePath string, stepFile *steps.StepFile) {
	yamlFile, err := os.ReadFile(filePath)
	if err != nil {
		panic("Could not read file on path: " + filePath)
	}

	err = yaml.Unmarshal(yamlFile, stepFile)
	if err != nil {
		panic("Could not parse yaml")
	}
}

func ParseSteps(client *goph.Client) {
	var stepFile steps.StepFile
	ParseYamlFile("ubuntu.yml", &stepFile)

	for _, step := range stepFile.Steps {
		err := RunStep(step, client)
		if err != nil {
			fmt.Println(err)
		}
	}
}

func RunStep(step steps.BaseStepDefinition, client *goph.Client) error {
	for stepType, stepContent := range step.Step {
		vars, ok := stepContent.(map[string]interface{})
		if !ok {
			return fmt.Errorf("could not parse step")
		}

		stepFunc, ok := steps.NameCommandMap[stepType]
		if !ok {
			return fmt.Errorf("no such step exists %s", stepType)
		}

		_, err := stepFunc(vars, client)
		if err != nil {
			return err
		}
	}

	return nil
}
