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

	var config map[string]interface{}
	utils.ParseYamlFromFile("config.yaml", &config)

	for _, step := range stepFile.Steps {
		parsedStep, err := steps.SubstituteStepVariables(step, config)
		if err != nil {
			fmt.Println("Error substituting variables:", err)
			break
		}

		if parsedStep.Condition != "" {
			result, err := utils.EvaluateExpression(parsedStep.Condition)
			if err != nil {
				fmt.Println("Error evaluating expression:", err)
				break
			}

			if !result {
				continue
			}
		}

		output, err := RunStep(parsedStep, client, config)
		if err != nil {
			fmt.Println("Fatal error occured:", err)
			break
		}

		fmt.Println(output.StepName, output.Output)

		stepOutput = append(stepOutput, output)
	}

	docker.BuildImage(stepOutput)
}

func RunStep(step steps.BaseStepDefinition, client commands.SudoClient, config map[string]interface{}) (*steps.StepOutput, error) {
	for stepType, stepContent := range step.Step {
		vars, ok := stepContent.(map[string]interface{})
		if !ok {
			vars = nil
		}

		output, err := steps.RunBuiltinCommand(stepType, vars, config, client)
		if err != nil {
			return nil, err
		}

		if step.Output != "" {
			config[step.Output] = output.Output
		}

		return output, nil
	}

	return nil, nil
}
