package steprunner

import (
	"fmt"
	"strings"
	"time"

	"github.com/briandowns/spinner"
	"github.com/fatih/color"
	"github.com/fatih/structs"
	log "github.com/sirupsen/logrus"

	"sue.com/application-profiler/connectionmodule"
	"sue.com/application-profiler/steprunner/steps"
	ct "sue.com/application-profiler/steprunner/steps/commandtypes"
	"sue.com/application-profiler/utils"
)

func ParseSteps(client connectionmodule.SudoClient) {
	var stepFile steps.StepFile
	utils.ParseYamlFromFile("config/steps/linux.yml", &stepFile)

	var stepOutput []*steps.StepOutput

	var config map[string]interface{}
	utils.ParseYamlFromFile("config.yaml", &config)

	sp := spinner.New(spinner.CharSets[11], 100*time.Millisecond)
	sp.Color("fgHiCyan")
	for _, step := range stepFile.Steps {
		// add name to the spinner to the current step
		fmt.Printf("\r                                                                \r")
		sp.Suffix = " Running '" + step.Name + "'"
		sp.Start()

		// substitutes the variables with {{ }} with their values.
		err := utils.SubstituteStepVariables[steps.BaseStepDefinition](&step, config)
		if err != nil {
			sp.Stop()
			log.Errorf("error substituting variables: %s\n", err)
			break
		}

		// Checks for the 'conditional' field.
		conditionPass, err := checkStepCondition(step.Condition)
		if err != nil {
			sp.Stop()
			log.Errorf("error evaluating expression: %s\n", err)
			break
		} else if !conditionPass {
			sp.Stop()
			log.Infof("skipping step '%s' as conditional not passing.", step.Name)
			stepOutput = append(stepOutput, getSkippedStepOutput(&step))
			continue
		}

		// run and execute the step.
		output, err := RunStep(&step, client, config)
		if err != nil {
			sp.Stop()
			log.Errorf("error running step %s: %s\n", step.Name, err)
			break
		}

		// append output of the step to the list
		stepOutput = append(stepOutput, output)
	}
	sp.Stop()
	color.Green("[✓] finished running steps")

	steps.BuildSummary(stepOutput)
}

func RunStep(step *steps.BaseStepDefinition, client connectionmodule.SudoClient, config map[string]interface{}) (*steps.StepOutput, error) {
	for stepType, stepContent := range step.Step {
		vars, ok := stepContent.(map[string]interface{})
		if !ok {
			vars = nil
		}

		output, err := steps.RunBuiltinCommand(step.Name, stepType, vars, config, client)
		if err != nil && step.FailOnError {
			log.Fatal(err)
		} else if err != nil {
			return nil, err
		}
		output.StepId = stepType

		appendToConfig(config, "output."+stepType, output.Output.OutputObject)

		if step.Output != "" {
			config[step.Output] = output.Output.RawOutput
		}

		return output, nil
	}

	return nil, nil
}

func checkStepCondition(checkStepCondition string) (bool, error) {
	// Conditional field not filled in or available.
	if checkStepCondition == "" {
		return true, nil
	}

	result, err := utils.EvaluateExpression(checkStepCondition)

	// Expression error.
	if err != nil {
		return false, err
	}
	// Condition does not pass.
	if !result {
		return false, nil
	}
	// Condition passes.
	return true, nil
}

func getSkippedStepOutput(parsedStep *steps.BaseStepDefinition) *steps.StepOutput {
	return &steps.StepOutput{
		StepName:   parsedStep.Name,
		StepType:   "-",
		StepStatus: steps.SomeFailureStatus,
		Output:     ct.CommandOutput{FailureMessage: "step skipped. conditional not passing."},
	}
}

func appendToConfig(config map[string]interface{}, key string, value interface{}) {
	if strings.Contains(key, ".") {
		keys := strings.Split(key, ".")
		for i := 0; i < len(keys)-1; i++ {
			if _, ok := config[keys[i]]; !ok {
				config[keys[i]] = make(map[string]interface{})
			}
			config = config[keys[i]].(map[string]interface{})
		}
		key = keys[len(keys)-1]
		config[key] = structs.Map(value)

		return
	}

	config[key] = structs.Map(value)
}
