package steprunner

import (
	"fmt"

	"sue.com/application-profiler/commands"
	"sue.com/application-profiler/steprunner/steps"
	"sue.com/application-profiler/utils"
)

func ParseSteps(sudoClient commands.SudoClient) {
	var stepFile steps.StepFile
	utils.ParseYamlFromFile("configuration/steps/ubuntu.yml", &stepFile)

	for _, step := range stepFile.Steps {
		err := RunStep(step, sudoClient)
		if err != nil {
			fmt.Println(err)
		}
	}
}

func RunStep(step steps.BaseStepDefinition, sudoClient commands.SudoClient) error {
	var config map[string]interface{}
	utils.ParseYamlFromFile("config.yaml", &config)

	for stepType, stepContent := range step.Step {
		vars, ok := stepContent.(map[string]interface{})
		if !ok {
			return fmt.Errorf("could not parse step")
		}

		_, err := steps.RunBuiltinCommand(stepType, vars, config, sudoClient)
		if err != nil {
			return err
		}
	}

	return nil
}
