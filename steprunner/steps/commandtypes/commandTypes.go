package commandtypes

type CommandOutput struct {
	RawOutput      string
	OutputObject   interface{}
	FailureMessage string
}

func GetEmptyCommandOutput() *CommandOutput {
	return &CommandOutput{
		RawOutput:      "",
		OutputObject:   struct{}{},
		FailureMessage: "",
	}
}
