package commandtypes

type CommandOutput struct {
	RawOutput      string
	OutputObject   interface{}
	FailureMessage string
}

// template for empty command output
func GetEmptyCommandOutput() *CommandOutput {
	return &CommandOutput{
		RawOutput:      "",
		OutputObject:   struct{}{},
		FailureMessage: "",
	}
}
