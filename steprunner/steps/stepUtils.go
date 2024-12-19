package steps

func GetOutputByStepname(stepType string, output []*StepOutput) *StepOutput {
	for _, step := range output {
		if step.StepType == stepType {
			return step
		}
	}
	return nil
}
