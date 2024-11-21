package docker

import (
	"fmt"

	"sue.com/application-profiler/steprunner/steps"
)

func BuildImage(output []*steps.StepOutput) error {
	fmt.Println()
	fmt.Println("---- [ Printing Step Outputs ] ----")
	for _, step := range output {
		fmt.Println(step.StepName, step.Output)
	}

	return nil
}
