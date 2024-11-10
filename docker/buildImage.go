package docker

import (
	"fmt"

	"sue.com/application-profiler/steprunner/steps"
)

func BuildImage(output []*steps.StepOutput) error {
	for _, step := range output {
		fmt.Println(step.StepName, step.Output)
	}

	return nil
}
