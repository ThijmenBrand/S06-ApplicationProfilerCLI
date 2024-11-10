package steprunner

import (
	"fmt"

	"sue.com/application-profiler/commands"
	"sue.com/application-profiler/docker"
	"sue.com/application-profiler/steprunner/steps"
	"sue.com/application-profiler/utils"
)

func ParseSteps(client commands.SudoClient) {
	var stepFile steps.StepFile
	utils.ParseYamlFromFile("configuration/steps/linux.yml", &stepFile)

	var stepOutput []*steps.StepOutput

	for _, step := range stepFile.Steps {
		output, err := RunStep(step, client)
		if err != nil {
			fmt.Println(err)
		}

		stepOutput = append(stepOutput, output)
	}

	docker.BuildImage(stepOutput)
}

func RunStep(step steps.BaseStepDefinition, client commands.SudoClient) (*steps.StepOutput, error) {
	var config map[string]interface{}
	utils.ParseYamlFromFile("config.yaml", &config)

	for stepType, stepContent := range step.Step {
		vars, ok := stepContent.(map[string]interface{})
		if !ok {
			return nil, fmt.Errorf("could not parse step")
		}

		output, err := steps.RunBuiltinCommand(stepType, vars, config, client)
		if err != nil {
			return nil, err
		}

		return output, nil
	}

	return nil, nil
}
