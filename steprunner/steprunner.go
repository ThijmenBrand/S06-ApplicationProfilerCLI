package steprunner

import (
	"fmt"
	"strings"
	"time"

	"github.com/briandowns/spinner"
	"github.com/fatih/color"
	"github.com/fatih/structs"
	log "github.com/sirupsen/logrus"

	"sue.com/application-profiler/configurationmodule"
	"sue.com/application-profiler/connectionmodule"
	"sue.com/application-profiler/steprunner/steps"
	step_utils "sue.com/application-profiler/steprunner/steps/utils"
	"sue.com/application-profiler/utils"
)

func ParseSteps(client connectionmodule.SudoClient, configPath string) {
	// load the userdefined configuration file
	config := configurationmodule.ParseConfiguration[map[string]interface{}](configPath)

	// load the preconfigured steps configurtion
	stepFilePath := DetermineStepFile(config["application"].(map[string]interface{})["type"].(string))
	stepFile := configurationmodule.ParseConfiguration[steps.StepFile](stepFilePath)

	var stepOutput []*steps.StepOutput

	// declare the spinner for display
	sp := spinner.New(spinner.CharSets[11], 100*time.Millisecond)
	sp.Color("fgHiCyan")

	for _, step := range stepFile.Steps {
		// display the current step's name to the spinner
		fmt.Printf("\r                                                                \r")
		sp.Suffix = " Running '" + step.Name + "'"
		sp.Start()

		// substitutes the variables with {{ }} with their values
		err := utils.SubstituteStepVariables[steps.BaseStepDefinition](&step, config)
		if err != nil {
			sp.Stop()
			log.Errorf("error substituting variables: %s\n", err)
			break
		}

		// Checks for the 'conditional' field defined in the preconfigured steps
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

	// stop spinner once all steps are finished
	sp.Stop()
	color.Green("[✓] finished running steps")

	steps.BuildSummary(stepOutput)
}

func RunStep(step *steps.BaseStepDefinition, client connectionmodule.SudoClient, config map[string]interface{}) (*steps.StepOutput, error) {
	// run through the builtin commands defined within that step
	for stepType, stepContent := range step.Step {
		vars, ok := stepContent.(map[string]interface{}) // get the defined variables for the builtin commands
		if !ok {
			vars = nil
		}

		// run the builtin command
		output, err := steps.RunBuiltinCommand(step.Name, stepType, vars, config, client)
		if err != nil && step.FailOnError {
			log.Fatal(err)
		} else if err != nil {
			return nil, err
		}
		output.StepId = stepType

		appendToConfig(config, "output."+stepType, output.Output.OutputObject)

		// use default output if no Output is defined and expected in the step config
		if step.Output != "" {
			config[step.Output] = output.Output.OutputObject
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

// template stepOutput for when a step is skipped due to not passing conditional.
func getSkippedStepOutput(parsedStep *steps.BaseStepDefinition) *steps.StepOutput {
	return &steps.StepOutput{
		StepName:   parsedStep.Name,
		StepType:   "-",
		StepStatus: steps.SomeFailureStatus,
		Output:     step_utils.CommandOutput{FailureMessage: "step skipped. conditional not passing."},
	}
}

// appends and format the builtin commands in the step config into a map
// e.g. builtin.steps.test -> builtin[steps[test]]
func appendToConfig(config map[string]interface{}, key string, value any) {
	if strings.Contains(key, ".") {
		keys := strings.Split(key, ".")
		for i := 0; i < len(keys)-1; i++ {
			if _, ok := config[keys[i]]; !ok {
				config[keys[i]] = make(map[string]interface{})
			}
			config = config[keys[i]].(map[string]interface{})
		}

		// set the value into the deepest child (i.e last key from the split)
		key = keys[len(keys)-1]
		config[key] = value

		return
	}

	// fallback if does not contain dots.
	config[key] = structs.Map(value)
}
