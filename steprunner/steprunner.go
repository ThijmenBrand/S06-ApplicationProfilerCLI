package steprunner

import (
	log "github.com/sirupsen/logrus"

	"sue.com/application-profiler/commands"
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
			log.Errorf("Error substituting variables: %s\n", err)
			break
		}

		if parsedStep.Condition != "" {
			result, err := utils.EvaluateExpression(parsedStep.Condition)
			if err != nil {
				log.Errorf("Error evaluating expression: %s\n", err)
				break
			}

			if !result {
				stepOutput = append(stepOutput, &steps.StepOutput{
					StepName:       parsedStep.Name,
					StepType:       "-",
					StepStatus:     steps.SomeFailureStatus,
					Output:         "-",
					FailureSummary: "step skipped. conditional not passing.",
				})
				continue
			}
		}

		output, err := RunStep(parsedStep, client, config)
		if err != nil {
			log.Errorf("Error running step %s: %s\n", step.Name, err)
			break
		}
		stepOutput = append(stepOutput, output)
	}

	steps.BuildSummary(stepOutput)

	// docker.BuildImage(stepOutput)
}

func RunStep(step steps.BaseStepDefinition, client commands.SudoClient, config map[string]interface{}) (*steps.StepOutput, error) {
	for stepType, stepContent := range step.Step {
		vars, ok := stepContent.(map[string]interface{})
		if !ok {
			vars = nil
		}

		output, err := steps.RunBuiltinCommand(step.Name, stepType, vars, config, client)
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
