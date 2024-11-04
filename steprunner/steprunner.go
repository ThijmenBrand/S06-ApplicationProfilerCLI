package steprunner

import (
	"fmt"

	"github.com/melbahja/goph"
	"sue.com/application-profiler/steprunner/steps"
	"sue.com/application-profiler/utils"
)

func ParseSteps(client *goph.Client) {
	var stepFile steps.StepFile
	utils.ParseYamlFromFile("configuration/steps/ubuntu.yml", &stepFile)

	for _, step := range stepFile.Steps {
		err := RunStep(step, client)
		if err != nil {
			fmt.Println(err)
		}
	}
}

func RunStep(step steps.BaseStepDefinition, client *goph.Client) error {
	var config map[string]interface{}
	utils.ParseYamlFromFile("config.yaml", &config)

	for stepType, stepContent := range step.Step {
		vars, ok := stepContent.(map[string]interface{})
		if !ok {
			return fmt.Errorf("could not parse step")
		}

		_, err := steps.RunBuiltinCommand(stepType, vars, config, client)
		if err != nil {
			return err
		}
	}

	return nil
}
