package steps

// TODO: check if this used or not, else remove
func GetOutputByStepname(stepType string, output []*StepOutput) *StepOutput {
	for _, step := range output {
		if step.StepType == stepType {
			return step
		}
	}
	return nil
}
