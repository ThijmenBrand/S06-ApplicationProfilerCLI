package commandtypes

type CommandOutput struct {
	RawOutput      string
	FailureMessage string
}

func GetEmptyCommandOutput() *CommandOutput {
	return &CommandOutput{
		RawOutput:      "",
		FailureMessage: "",
	}
}
